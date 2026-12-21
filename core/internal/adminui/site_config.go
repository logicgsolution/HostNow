package adminui

import (
	"errors"
	"io"
	"net/http"
	"os"

	"hostnow/core/internal/config"
	"hostnow/core/internal/engine"
	"hostnow/core/internal/importer"
)

func (s *Server) handleSiteConfig(w http.ResponseWriter, r *http.Request) {
	siteID := r.PathValue("site")
	if err := config.ValidateSiteID(siteID); err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	snapshot, err := s.im.LoadSiteConfig(siteID)
	if err != nil {
		writeConfigError(w, err, http.StatusInternalServerError)
		return
	}
	w.Header().Set("ETag", snapshot.Revision)
	writeJSON(w, http.StatusOK, map[string]any{
		"manifest":    snapshot.Manifest,
		"revision":    snapshot.Revision,
		"game_master": engine.DescribeGameMaster(snapshot.Manifest),
	})
}

func (s *Server) stageSiteConfig(w http.ResponseWriter, r *http.Request, siteID string) *importer.ImportPreview {
	revision := r.Header.Get("If-Match")
	if revision == "" {
		writeJSONError(w, http.StatusBadRequest, "load the installed config before editing")
		return nil
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, importer.MaxTotalBytes))
	if err != nil {
		var sizeError *http.MaxBytesError
		if errors.As(err, &sizeError) {
			writeJSONError(w, http.StatusRequestEntityTooLarge, "manifest.json exceeds the package size limit")
		} else {
			writeJSONError(w, http.StatusBadRequest, "could not read manifest.json")
		}
		return nil
	}
	preview, err := s.im.StageConfig(siteID, revision, data)
	if err != nil {
		writeConfigError(w, err, http.StatusBadRequest)
		return nil
	}
	return preview
}

func writeConfigError(w http.ResponseWriter, err error, defaultStatus int) {
	switch {
	case errors.Is(err, os.ErrNotExist):
		writeJSONError(w, http.StatusNotFound, "installed Mini App config not found")
	case errors.Is(err, importer.ErrPreviewStale):
		writeJSONError(w, http.StatusConflict, "Mini App settings changed, reopen the config editor and try again")
	default:
		writeJSONError(w, defaultStatus, err.Error())
	}
}
