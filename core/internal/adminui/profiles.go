package adminui

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"hostnow/core/internal/brand"
	"hostnow/core/internal/config"
	"hostnow/core/internal/engine"
	"hostnow/core/internal/registry"
)

func (s *Server) handleProfile(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("site")
	if config.ValidateSiteID(id) != nil {
		writeJSONError(w, 400, "invalid app")
		return
	}
	rec, err := s.reg.GetSite(id)
	if err != nil || rec == nil || rec.Status != registry.StatusReady {
		writeJSONError(w, 404, "app unavailable")
		return
	}
	ctx := r.Context()
	switch {
	case strings.HasPrefix(r.Pattern, "POST /api/admin/shortcut/"):
		err = createShortcut(s.paths, id)
	case strings.HasPrefix(r.Pattern, "PUT /api/admin/pin/"):
		var pin struct {
			Pinned *bool `json:"pinned"`
		}
		if decodeJSON(w, r, &pin) != nil || pin.Pinned == nil {
			writeJSONError(w, 400, "missing pinned")
			return
		}
		err = s.reg.Pin(ctx, id, *pin.Pinned)
	case r.Method == http.MethodGet || r.Method == http.MethodHead:
		var b *brand.Brand
		b, err = s.reg.Brand(ctx, id)
		if err == nil {
			writeJSON(w, 200, b)
			return
		}
	case r.Method == http.MethodDelete:
		err = s.eng.SaveBrand(ctx, id, nil)
	case r.Method == http.MethodPut:
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<20))
		dec.DisallowUnknownFields()
		var b brand.Brand
		if dec.Decode(&b) != nil || dec.Decode(new(any)) != io.EOF {
			writeJSONError(w, 400, "invalid brand data")
			return
		}
		err = s.eng.SaveBrand(ctx, id, &b)
	default:
		writeJSONError(w, 405, "invalid method")
		return
	}
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, engine.ErrSiteActive) {
			status = http.StatusConflict
		}
		writeJSONError(w, status, err.Error())
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}
