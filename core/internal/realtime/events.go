package realtime

import (
	"encoding/json"
	"slices"

	"hostnow/core/internal/auth"

	"github.com/gorilla/websocket"
)

type eventFrame struct {
	Type      string          `json:"type"`
	Name      string          `json:"name"`
	Payload   json.RawMessage `json:"payload"`
	SessionID string          `json:"session_id,omitempty"`
}

type eventError struct {
	Type string `json:"type"`
	Code string `json:"code"`
}

func (h *Hub) routeEvent(sender *peer, kind int, data []byte) {
	var event eventFrame
	if kind != websocket.TextMessage || json.Unmarshal(data, &event) != nil || event.Type != "event" || event.Name == "" {
		sender.enqueue(eventError{Type: "error", Code: "invalid_event"})
		return
	}
	if h.room != nil && event.Name == "live_room" {
		h.room.handle(h, sender, event)
		return
	}
	if h.moon != nil {
		h.moon.handle(h, sender, event)
		return
	}
	switch sender.session.Role {
	case auth.RoleGuest:
		if event.SessionID != "" || !slices.Contains(h.commands.GuestEvents, event.Name) {
			sender.enqueue(eventError{Type: "error", Code: "forbidden_event"})
			return
		}
		if _, ok := h.auth.ValidateSession(sender.session.Token); !ok {
			return
		}
		event.SessionID = sender.session.ID
		if !h.broadcast(auth.RoleGameMaster, "", event) {
			sender.enqueue(eventError{Type: "error", Code: "gm_offline"})
		}
	case auth.RoleGameMaster:
		target := event.SessionID
		allowed := h.commands.BroadcastEvents
		if target != "" {
			allowed = h.commands.SessionEvents
		}
		if !slices.Contains(allowed, event.Name) {
			sender.enqueue(eventError{Type: "error", Code: "forbidden_event"})
			return
		}
		event.SessionID = ""
		if !h.broadcast(auth.RoleGuest, target, event) && target != "" {
			sender.enqueue(eventError{Type: "error", Code: "guest_offline"})
		}
	}
}

// An event for the whole room is immutable. Encode it once before taking
// the room lock and share the same bytes across bounded writer queues.
type encodedEvent []byte

func (h *Hub) broadcast(role, target string, event eventFrame) bool {
	var message any = event
	if role == auth.RoleGuest && target == "" {
		data, err := json.Marshal(event)
		if err != nil {
			return false
		}
		message = encodedEvent(data)
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if target != "" {
		return sendToPeers(h.peers[target], role, message)
	}
	delivered := false
	for _, tabs := range h.peers {
		if sendToPeers(tabs, role, message) {
			delivered = true
		}
	}
	return delivered
}

func sendToPeers(peers map[*peer]struct{}, role string, event any) bool {
	delivered := false
	for client := range peers {
		if !client.connected || client.session.Role != role {
			continue
		}
		select {
		case <-client.session.Done():
		default:
			client.enqueue(event)
			delivered = true
		}
	}
	return delivered
}
