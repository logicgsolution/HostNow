package adminui

import (
	"errors"
	"io"
	"net/http"
	"os"
	"time"

	"hostnow/core/internal/importer"
	"hostnow/core/internal/transfer"
)

type pendingDownload struct {
	path, name string
	expiry     *time.Timer
}

func (s *Server) takeDownload(id string) *pendingDownload {
	s.mu.Lock()
	defer s.mu.Unlock()
	d := s.downloads[id]
	if d != nil {
		delete(s.downloads, id)
		d.expiry.Stop()
	}
	return d
}

func (s *Server) handleTransfer(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Kind     string `json:"kind"`
		Password string `json:"password"`
	}
	if err := decodeJSON(w, r, &req); err != nil || (req.Kind != "app" && req.Kind != "backup") {
		writeJSONError(w, 400, "choose app or backup")
		return
	}
	select {
	case s.transferSlots <- struct{}{}:
	default:
		writeJSONError(w, 429, "finish the pending downloads first")
		return
	}
	keep := false
	defer func() {
		if !keep {
			<-s.transferSlots
		}
	}()
	f, err := os.CreateTemp(s.paths.StagingDir(), "transfer-*")
	if err != nil {
		writeJSONError(w, 500, "could not prepare a local file")
		return
	}
	defer func() {
		if !keep {
			_ = os.Remove(f.Name())
		}
	}()
	id := r.PathValue("site")
	backup := req.Kind == "backup"
	err = s.eng.ExportSite(r.Context(), id, backup, req.Password, f)
	if err = errors.Join(err, f.Close()); err != nil {
		writeJSONError(w, 400, err.Error())
		return
	}
	filename := id + ".hnapp"
	if backup {
		filename = id + "-" + time.Now().Format("20060102-150405") + ".hnbak"
	}
	// A one-time download ticket lets Android use the system document picker
	// without ever putting the password or dashboard token in a URL.
	ticket := randomHex(16)
	s.mu.Lock()
	if s.closing || r.Context().Err() != nil {
		s.mu.Unlock()
		return
	}
	d := &pendingDownload{path: f.Name(), name: filename}
	d.expiry = time.AfterFunc(importPreviewTTL, func() {
		if pending := s.takeDownload(ticket); pending != nil {
			_ = os.Remove(pending.path)
			<-s.transferSlots
		}
	})
	s.downloads[ticket] = d
	keep = true
	s.mu.Unlock()
	writeJSON(w, 200, map[string]string{"ticket": ticket, "filename": filename})
}

func (s *Server) handleDownload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodDelete {
		writeJSONError(w, 405, "GET only")
		return
	}
	d := s.takeDownload(r.PathValue("ticket"))
	if d == nil {
		writeJSONError(w, 404, "download expired")
		return
	}
	defer func() { _ = os.Remove(d.path); <-s.transferSlots }()
	if r.Method == http.MethodDelete {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	f, err := os.Open(d.path)
	if err != nil {
		writeJSONError(w, 500, "download unavailable")
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", "attachment; filename=\""+d.name+"\"")
	w.Header().Set("Cache-Control", "no-store")
	http.ServeContent(w, r, d.name, time.Time{}, f)
}

func (s *Server) stageRestore(w http.ResponseWriter, r *http.Request) *importer.ImportPreview {
	r.Body = http.MaxBytesReader(w, r.Body, transfer.MaxBackup+(1<<20))
	mp, err := r.MultipartReader()
	if err != nil {
		writeJSONError(w, 400, "expected a password and backup")
		return nil
	}
	pw, err := mp.NextPart()
	if err != nil || pw.FormName() != "password" {
		writeJSONError(w, 400, "missing password")
		return nil
	}
	b, err := io.ReadAll(io.LimitReader(pw, 513))
	if err != nil || len(b) > 512 {
		writeJSONError(w, 400, "invalid password")
		return nil
	}
	part, err := mp.NextPart()
	if err != nil || part.FormName() != "backup" {
		writeJSONError(w, 400, "missing backup")
		return nil
	}
	p, err := transfer.Restore(r.Context(), s.paths, s.im, part, string(b))
	if err != nil {
		if errors.Is(err, transfer.ErrUnlock) {
			// An incorrect password can be detected before the browser finishes
			// uploading. Drain the size- and time-limited body so a connection
			// reset does not hide the actionable error or prevent a retry.
			_, _ = io.Copy(io.Discard, r.Body)
			writeJSONError(w, 400, transfer.ErrUnlock.Error())
		} else {
			writeJSONError(w, 400, "cannot restore this backup: "+err.Error())
		}
		return nil
	}
	return p
}
