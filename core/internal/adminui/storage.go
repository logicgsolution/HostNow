package adminui

import (
	"context"
	"errors"
	"io"
	"mime"
	"net/http"
	"os"
	"strings"
	"time"

	"hostnow/core/internal/storage"
)

func (s *Server) handleDataCollections(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
	defer cancel()
	err := s.eng.WithSiteStore(ctx, r.PathValue("site"), func(data *storage.Store, activeRun string) error {
		latest, err := selectRun(ctx, data, activeRun, "latest")
		if err != nil {
			return err
		}
		writeJSON(w, http.StatusOK, map[string]any{"collections": data.Collections(), "latest_run_id": latest})
		return nil
	})
	if err != nil {
		storage.WriteError(w, err)
	}
}

func (s *Server) handleDataRecords(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
	defer cancel()
	err := s.eng.WithSiteStore(ctx, r.PathValue("site"), func(data *storage.Store, activeRun string) error {
		latest, err := selectRun(ctx, data, activeRun, "latest")
		if err != nil {
			return err
		}
		filter, err := selectRun(ctx, data, latest, r.URL.Query().Get("run"))
		if err != nil {
			return err
		}
		who := storage.Identity{System: true, RunID: latest, SessionID: "system"}
		data.ServeRecords(w, r.WithContext(ctx), who, filter)
		return nil
	})
	if err != nil {
		storage.WriteError(w, err)
	}
}

func (s *Server) handleDataClear(w http.ResponseWriter, r *http.Request) {
	scope := r.URL.Query().Get("run")
	if scope == "" {
		storage.WriteError(w, storage.ErrBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	err := s.eng.WithSiteStore(ctx, r.PathValue("site"), func(data *storage.Store, activeRun string) error {
		runID, err := selectRun(ctx, data, activeRun, scope)
		if err != nil {
			return err
		}
		if scope == "latest" && r.URL.Query().Get("expected_run_id") != runID {
			writeJSONError(w, http.StatusConflict, "the latest run changed; refresh before clearing data")
			return nil
		}
		result, err := data.Clear(ctx, r.PathValue("collection"), runID)
		if err != nil {
			return err
		}
		writeJSON(w, http.StatusOK, result)
		return nil
	})
	if err != nil {
		storage.WriteError(w, err)
	}
}

func (s *Server) handleDataExport(w http.ResponseWriter, r *http.Request) {
	format := r.URL.Query().Get("format")
	var contentType string
	switch format {
	case "csv":
		contentType = "text/csv; charset=utf-8"
	case "json":
		contentType = "application/json; charset=utf-8"
	default:
		storage.WriteError(w, storage.ErrBadRequest)
		return
	}
	// Finish database work before writing the download to the browser.
	file, err := os.CreateTemp(s.paths.StagingDir(), "export-*")
	if err != nil {
		storage.WriteError(w, err)
		return
	}
	defer func() {
		file.Close()
		os.Remove(file.Name())
	}()
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	collection := r.PathValue("collection")
	err = s.eng.WithSiteStore(ctx, r.PathValue("site"), func(data *storage.Store, activeRun string) error {
		runID, err := selectRun(ctx, data, activeRun, r.URL.Query().Get("run"))
		if err != nil {
			return err
		}
		if format == "csv" {
			if _, err := io.WriteString(file, "\ufeff"); err != nil {
				return err
			}
		}
		return data.Export(ctx, file, collection, runID, format)
	})
	if err != nil {
		storage.WriteError(w, err)
		return
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		storage.WriteError(w, err)
		return
	}
	name := r.PathValue("site") + "-" + safeFilePart(collection) + "." + format
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
	http.ServeContent(w, r, name, time.Time{}, file)
}

func selectRun(ctx context.Context, data *storage.Store, activeRun, requested string) (string, error) {
	switch requested {
	case "", "all":
		return "", nil
	case "latest":
		if activeRun != "" {
			return activeRun, nil
		}
		return data.LatestRun(ctx)
	default:
		return "", errors.Join(storage.ErrBadRequest, errors.New("run must be latest or all"))
	}
}

func safeFilePart(name string) string {
	return strings.Map(func(r rune) rune {
		if r == '-' || r == '_' || r >= '0' && r <= '9' || r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' {
			return r
		}
		return '_'
	}, name)
}
