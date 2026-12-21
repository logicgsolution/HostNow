package adminui

import (
	"context"
	"errors"
	"net/http"
	"time"

	"hostnow/core/internal/engine"
)

func backupSpaceError(w http.ResponseWriter, err error) bool {
	if !errors.Is(err, engine.ErrVerificationSpace) {
		return false
	}
	writeJSON(w, http.StatusInsufficientStorage, map[string]string{"code": "verify_space", "error": "Free up disk space for the restore check."})
	return true
}

func (s *Server) handleVerifyBackup(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Minute)
	defer cancel()
	n, err := s.eng.VerifyBackup(ctx, r.PathValue("site"), r.PathValue("point"))
	if err != nil {
		if !backupSpaceError(w, err) {
			writeJSONError(w, http.StatusUnprocessableEntity, "could not verify this copy")
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"records": n})
}

func (s *Server) handleDismiss(w http.ResponseWriter, r *http.Request) {
	var req struct {
		SiteID string `json:"site_id"`
		RunID  string `json:"run_id"`
	}
	if decodeJSON(w, r, &req) != nil || req.SiteID == "" || req.RunID == "" {
		writeJSONError(w, 400, "missing site or run")
		return
	}
	if err := s.eng.DismissRun(r.Context(), req.SiteID, req.RunID); err != nil {
		writeJSONError(w, 409, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleBackup(w http.ResponseWriter, r *http.Request) {
	site := r.PathValue("site")
	var err error
	switch r.Method {
	case http.MethodPut:
		var req struct {
			Minutes *int `json:"minutes"`
			Keep    *int `json:"keep"`
		}
		if decodeJSON(w, r, &req) != nil || req.Minutes == nil || req.Keep == nil {
			writeJSONError(w, 400, "invalid schedule")
			return
		}
		err = s.eng.ConfigureBackup(r.Context(), site, *req.Minutes, *req.Keep)
	case http.MethodPost:
		err = s.eng.BackupNow(r.Context(), site)
	case http.MethodDelete:
		err = s.eng.RemoveBackup(site, r.PathValue("point"))
	case http.MethodGet:
	default:
		writeJSONError(w, 405, "unsupported method")
		return
	}
	if err != nil {
		if !backupSpaceError(w, err) {
			writeJSONError(w, 400, "local backup action failed")
		}
		return
	}
	h, err := s.eng.BackupHistory(r.Context(), site)
	if err != nil {
		writeJSONError(w, 400, "local backup history unavailable")
		return
	}
	writeJSON(w, 200, h)
}
