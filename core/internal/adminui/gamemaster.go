package adminui

import (
	"net"
	"net/http"
	"strconv"
)

func (s *Server) handleOpenGameMaster(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RunID   string `json:"run_id"`
		Approve bool   `json:"approve"`
	}
	if err := decodeJSON(w, r, &req); err != nil || req.RunID == "" || !req.Approve {
		writeJSONError(w, http.StatusBadRequest, "Approve the Game Master permissions for this run")
		return
	}
	url, err := s.eng.OpenGameMaster(req.RunID, strconv.Itoa(s.listener.Addr().(*net.TCPAddr).Port))
	if err != nil {
		writeJSONError(w, http.StatusConflict, err.Error())
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]string{"url": url})
}
