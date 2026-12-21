package engine_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"hostnow/core/internal/config"
	"hostnow/core/internal/engine"
	"hostnow/core/internal/importer"
	"hostnow/core/internal/realtime"
	"hostnow/core/internal/registry"

	"github.com/gorilla/websocket"
)

func TestLivePresenceRun(t *testing.T) {
	paths, err := config.NewPaths(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	reg, err := registry.Open(paths.RegistryDB())
	if err != nil {
		t.Fatal(err)
	}
	defer reg.Close()
	im := importer.New(paths, reg)
	preview, err := im.Stage(filepath.Join("..", "..", "..", "examples", "live-presence"))
	if err != nil {
		t.Fatal(err)
	}
	if err := im.Commit(preview, false); err != nil {
		t.Fatal(err)
	}
	eng := engine.New(paths, reg)
	info, err := eng.StartSite(context.Background(), "live-presence", engine.ModeLAN, 0, "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	stop := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := eng.StopSite(ctx); err != nil {
			t.Error(err)
		}
	}
	defer stop()
	socketOrigin := "ws" + strings.TrimPrefix(info.LocalURL, "http")
	socketURL := socketOrigin + realtime.GuestPath
	first, _ := joinPresenceRoom(t, info.LocalJoinURL, socketOrigin, info.LocalURL)
	dialer := websocket.Dialer{Jar: first.Jar, HandshakeTimeout: 3 * time.Second}
	for _, origin := range []http.Header{nil, {"Origin": {"https://example.invalid"}}, {"Origin": {info.LocalURL + "/"}}, {"Origin": {info.LocalURL, info.LocalURL}}} {
		expectHandshakeStatus(t, dialer, socketURL, origin, http.StatusForbidden)
	}
	validOrigin := http.Header{"Origin": {info.LocalURL}}
	expectHandshakeStatus(t, websocket.Dialer{HandshakeTimeout: 3 * time.Second}, socketURL, validOrigin, http.StatusForbidden)
	firstSocket := dialPresence(t, dialer, socketURL, validOrigin)
	readPresence(t, firstSocket, 1)
	before := eng.Summary().Active
	if before.ReceivedBytes == 0 || before.SentBytes == 0 || before.RecentGuests != 1 {
		t.Fatal("missing guest traffic")
	}
	if err := firstSocket.WriteControl(websocket.PingMessage, []byte("traffic"), time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for {
		current := eng.Summary().Active
		if current.ReceivedBytes > before.ReceivedBytes && current.SentBytes > before.SentBytes {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("upgraded socket traffic did not increase")
		}
		time.Sleep(10 * time.Millisecond)
	}
	for range 3 {
		readPresence(t, dialPresence(t, dialer, socketURL, validOrigin), 1)
	}
	expectHandshakeStatus(t, dialer, socketURL, validOrigin, http.StatusTooManyRequests)

	second, secondID := joinPresenceRoom(t, info.LocalJoinURL, socketOrigin, info.LocalURL)
	secondSocket := dialPresence(t, websocket.Dialer{Jar: second.Jar, HandshakeTimeout: 3 * time.Second}, socketURL, validOrigin)
	readPresence(t, secondSocket, 2)
	readPresence(t, firstSocket, 2)
	if active := eng.Snapshot().Active; active.OnlineGuests == nil || *active.OnlineGuests != 2 || active.ActiveGuests != 2 {
		t.Fatalf("unexpected dashboard state: %+v", active)
	}
	if err := eng.KickSession(secondID); err != nil {
		t.Fatal(err)
	}
	expectSocketClose(t, secondSocket, 4001)
	readPresence(t, firstSocket, 1)
	stop()
	expectSocketClose(t, firstSocket, websocket.CloseGoingAway)
}

func joinPresenceRoom(t *testing.T, joinURL, socketOrigin, baseURL string) (*http.Client, string) {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Jar: jar, Timeout: 3 * time.Second}
	response, err := client.Get(joinURL)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusOK || !strings.Contains(response.Header.Get("Content-Security-Policy"), "connect-src 'self' "+socketOrigin) {
		t.Fatalf("guest join/CSP: status=%d policy=%q", response.StatusCode, response.Header.Get("Content-Security-Policy"))
	}
	response, err = client.Get(baseURL + "/_hostnow/api/session")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var session struct {
		ID string `json:"session_id"`
	}
	if err := json.NewDecoder(response.Body).Decode(&session); err != nil || session.ID == "" {
		t.Fatalf("missing guest session ID: %v", err)
	}
	return client, session.ID
}

func expectHandshakeStatus(t *testing.T, dialer websocket.Dialer, url string, header http.Header, want int) {
	t.Helper()
	socket, response, err := dialer.Dial(url, header)
	if socket != nil {
		_ = socket.Close()
	}
	if response == nil {
		t.Fatalf("expected failed handshake %d, got no HTTP response: %v", want, err)
	}
	defer response.Body.Close()
	if err == nil || response.StatusCode != want {
		t.Fatalf("handshake status %d, want %d (%v)", response.StatusCode, want, err)
	}
}

func dialPresence(t *testing.T, dialer websocket.Dialer, url string, header http.Header) *websocket.Conn {
	t.Helper()
	socket, _, err := dialer.Dial(url, header)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = socket.Close() })
	return socket
}

func readPresence(t *testing.T, socket *websocket.Conn, want int) {
	t.Helper()
	_ = socket.SetReadDeadline(time.Now().Add(3 * time.Second))
	var update struct {
		Type  string `json:"type"`
		Count int    `json:"count"`
	}
	if err := socket.ReadJSON(&update); err != nil || update.Type != "presence" || update.Count != want {
		t.Fatalf("presence = %+v, want %d (%v)", update, want, err)
	}
}

func expectSocketClose(t *testing.T, socket *websocket.Conn, code int) {
	t.Helper()
	_ = socket.SetReadDeadline(time.Now().Add(3 * time.Second))
	if _, _, err := socket.ReadMessage(); !websocket.IsCloseError(err, code) {
		t.Fatalf("expected close code %d, got %v", code, err)
	}
}
