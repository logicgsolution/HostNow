package realtime

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"hostnow/core/internal/auth"
	"hostnow/core/internal/manifest"

	"github.com/gorilla/websocket"
)

func TestIdleSessionExpiresWithoutHTTPActivity(t *testing.T) {
	manager := auth.NewManager("test", "Test", 1, time.Minute)
	var advance atomic.Bool
	start := time.Now()
	manager.SetClock(func() time.Time {
		if advance.Load() {
			return start.Add(2 * time.Minute)
		}
		return start
	})
	sess, err := manager.Join("127.0.0.1", manager.RoomToken())
	if err != nil {
		t.Fatal(err)
	}
	hub := NewHub(manager, manifest.RealtimeConfig{MaxWSMessageKB: 1})
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := hub.Shutdown(ctx); err != nil {
			t.Error(err)
		}
	}()
	server := httptest.NewServer(hub.Handler())
	defer server.Close()
	manager.SetAllowedOrigins(server.URL)
	headers := http.Header{
		"Origin": {server.URL},
		"Cookie": {auth.CookieSessionName + "=" + sess.Token},
	}
	socket, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http"), headers)
	if err != nil {
		t.Fatal(err)
	}
	defer socket.Close()
	_ = socket.SetReadDeadline(time.Now().Add(3 * time.Second))
	var update presence
	if err := socket.ReadJSON(&update); err != nil || update.Count != 1 {
		t.Fatalf("initial presence %+v: %v", update, err)
	}
	advance.Store(true)
	if _, _, err := socket.ReadMessage(); !websocket.IsCloseError(err, closeSessionEnded) {
		t.Fatalf("expected expired session to close: %v", err)
	}
}

func TestEventRateIsSharedAcrossTabs(t *testing.T) {
	manager := auth.NewManager("test", "Test", 2, time.Minute)
	session, err := manager.Join("192.0.2.10", manager.RoomToken())
	if err != nil {
		t.Fatal(err)
	}
	hub := NewHub(manager, manifest.RealtimeConfig{
		MaxWSMessageKB: 1, MaxWSMsgPerSec: 1,
		GameMaster: &manifest.GameMasterConfig{GuestEvents: []string{"tap"}},
	})
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := hub.Shutdown(ctx); err != nil {
			t.Error(err)
		}
	}()
	server := httptest.NewServer(hub.Handler())
	defer server.Close()
	manager.SetAllowedOrigins(server.URL)
	open := func() *websocket.Conn {
		t.Helper()
		socket, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http"), http.Header{
			"Origin": {server.URL}, "Cookie": {auth.CookieSessionName + "=" + session.Token},
		})
		if err != nil {
			t.Fatal(err)
		}
		return socket
	}
	first, second := open(), open()
	defer first.Close()
	defer second.Close()
	send := func(socket *websocket.Conn, want string) {
		t.Helper()
		if err := socket.WriteMessage(websocket.TextMessage, []byte(`{"type":"event","name":"tap","payload":{}}`)); err != nil {
			t.Fatal(err)
		}
		_ = socket.SetReadDeadline(time.Now().Add(3 * time.Second))
		for {
			var response eventError
			if err := socket.ReadJSON(&response); err != nil {
				t.Fatal(err)
			}
			if response.Type != "presence" {
				if response.Type != "error" || response.Code != want {
					t.Fatalf("event response = %+v, want %s", response, want)
				}
				return
			}
		}
	}
	send(first, "gm_offline")
	send(second, "rate_limited")
	if err := second.WriteMessage(websocket.TextMessage, []byte(strings.Repeat(" ", 1025))); err != nil {
		t.Fatal(err)
	}
	if _, _, err := second.ReadMessage(); !websocket.IsCloseError(err, websocket.CloseMessageTooBig) {
		t.Fatalf("expected frame above 1 KiB to close with 1009: %v", err)
	}
}
