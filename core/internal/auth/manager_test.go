package auth_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"hostnow/core/internal/auth"
)

func TestAuthManager_JoinRotateTTLAndCookies(t *testing.T) {
	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	mgr := auth.NewManager("demo", "Demo Site", 2, 10*time.Minute)
	mgr.SetClock(func() time.Time { return now })
	mgr.SetJoinRateLimit(5, time.Minute)
	mgr.SetTrustedProxy("https://guest.example.test")

	// 1. HTTPS through the configured tunnel sets Secure on both cookies.
	req := httptest.NewRequest(http.MethodGet, "http://guest.example.test/join?t="+mgr.RoomToken(), nil)
	req.Header.Set("X-Forwarded-Proto", "https")
	req.Header.Set("CF-Connecting-IP", "203.0.113.10")
	req.RemoteAddr = "127.0.0.1:12345"
	rec := httptest.NewRecorder()
	mgr.HandleJoin(rec, req)

	if rec.Code != http.StatusFound {
		t.Fatalf("expected 302 redirect on valid join, got %d", rec.Code)
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Error("join response with cookies must include Cache-Control: no-store")
	}
	cookies := rec.Result().Cookies()
	var sessCookie, csrfCookie *http.Cookie
	for _, c := range cookies {
		if c.Name == auth.CookieSessionName {
			sessCookie = c
		}
		if c.Name == auth.CookieCSRFName {
			csrfCookie = c
		}
	}
	if sessCookie == nil || !sessCookie.HttpOnly || !sessCookie.Secure {
		t.Fatalf("expected HttpOnly+Secure hn_session cookie over HTTPS, got %+v", sessCookie)
	}
	if csrfCookie == nil || csrfCookie.HttpOnly || !csrfCookie.Secure {
		t.Fatalf("expected non-HttpOnly+Secure hn_csrf cookie over HTTPS, got %+v", csrfCookie)
	}

	// 2. LAN HTTP keeps the peer IP and does not mark cookies Secure.
	reqLAN := httptest.NewRequest(http.MethodGet, "http://guest.example.test/join?t="+mgr.RoomToken(), nil)
	reqLAN.RemoteAddr = "192.168.1.50:5555"
	reqLAN.Header.Set("X-Forwarded-Proto", "https")
	reqLAN.Header.Set("CF-Connecting-IP", "203.0.113.11")
	recLAN := httptest.NewRecorder()
	mgr.HandleJoin(recLAN, reqLAN)
	if recLAN.Code != http.StatusFound {
		t.Fatalf("expected 302 on LAN join, got %d", recLAN.Code)
	}
	for _, c := range recLAN.Result().Cookies() {
		if c.Secure {
			t.Errorf("expected Secure=false on LAN HTTP cookie %s", c.Name)
		}
	}
	ips := make(map[string]bool)
	for _, session := range mgr.ListSessions() {
		ips[session.ClientIP] = true
	}
	if !ips["203.0.113.10"] || !ips["192.168.1.50"] {
		t.Errorf("unexpected client IPs: %v", ips)
	}

	// 3. Rotate QR invalidates old token for new joins, but keeps existing session valid
	oldToken := mgr.RoomToken()
	mgr.RotateRoomToken()
	if _, err := mgr.Join("198.51.100.1", oldToken); err != auth.ErrInvalidRoomToken {
		t.Errorf("expected ErrInvalidRoomToken after rotate, got %v", err)
	}
	if _, ok := mgr.ValidateSession(sessCookie.Value); !ok {
		t.Errorf("expected existing session to stay valid after RotateRoomToken")
	}

	// 4. Max sessions enforced (limit=2, currently 2 active)
	if _, err := mgr.Join("198.51.100.2", mgr.RoomToken()); err != auth.ErrRoomFull {
		t.Errorf("expected ErrRoomFull, got %v", err)
	}

	// 5. Idle TTL evicts inactive sessions and frees slots
	now = now.Add(11 * time.Minute)
	if _, ok := mgr.ValidateSession(sessCookie.Value); ok {
		t.Errorf("expected session to expire after idle TTL")
	}
	if _, err := mgr.Join("198.51.100.2", mgr.RoomToken()); err != nil {
		t.Errorf("expected join to succeed after idle sessions evicted, got %v", err)
	}
}

func TestAuthManager_ReuseSessionAndKick(t *testing.T) {
	mgr := auth.NewManager("demo", "Demo", 10, 10*time.Minute)

	// First join via HTTP
	req1 := httptest.NewRequest(http.MethodGet, "/join?t="+mgr.RoomToken(), nil)
	req1.RemoteAddr = "192.168.1.20:4000"
	rec1 := httptest.NewRecorder()
	mgr.HandleJoin(rec1, req1)
	if rec1.Code != http.StatusFound {
		t.Fatalf("expected 302 on first join, got %d", rec1.Code)
	}
	var sessCookie *http.Cookie
	for _, c := range rec1.Result().Cookies() {
		if c.Name == auth.CookieSessionName {
			sessCookie = c
		}
	}
	if mgr.ActiveCount() != 1 {
		t.Fatalf("expected 1 active session, got %d", mgr.ActiveCount())
	}

	// Second /join from SAME browser carrying existing hn_session cookie must REUSE session (count stays 1!)
	req2 := httptest.NewRequest(http.MethodGet, "/join?t="+mgr.RoomToken(), nil)
	req2.RemoteAddr = "192.168.1.20:4001"
	req2.AddCookie(sessCookie)
	rec2 := httptest.NewRecorder()
	mgr.HandleJoin(rec2, req2)
	if rec2.Code != http.StatusFound {
		t.Fatalf("expected 302 on repeat join, got %d", rec2.Code)
	}
	if mgr.ActiveCount() != 1 {
		t.Fatalf("expected session reuse (active count=1), got %d", mgr.ActiveCount())
	}

	// ListSessions & KickSession
	list := mgr.ListSessions()
	if len(list) != 1 || list[0].ClientIP != "192.168.1.20" {
		t.Fatalf("unexpected session list: %+v", list)
	}
	if !mgr.KickSession(list[0].ID) {
		t.Fatalf("expected KickSession to succeed")
	}
	if mgr.ActiveCount() != 0 {
		t.Fatalf("expected 0 active sessions after kick, got %d", mgr.ActiveCount())
	}
	if _, ok := mgr.ValidateSession(sessCookie.Value); ok {
		t.Fatalf("kicked session must no longer validate")
	}
}

func TestAuthManager_JoinRateLimitAndCSRF(t *testing.T) {
	mgr := auth.NewManager("demo", "Demo", 50, 10*time.Minute)
	mgr.SetJoinRateLimit(2, time.Minute)

	for i := 0; i < 2; i++ {
		_, err := mgr.Join("10.0.0.5", "wrong-token")
		if err != auth.ErrInvalidRoomToken {
			t.Fatalf("attempt %d: expected ErrInvalidRoomToken, got %v", i, err)
		}
	}
	if _, err := mgr.Join("10.0.0.5", mgr.RoomToken()); err != auth.ErrRateLimited {
		t.Fatalf("3rd attempt: expected ErrRateLimited, got %v", err)
	}

	// Verify CSRF guard blocks POST without X-HostNow-CSRF header
	sess, err := mgr.Join("10.0.0.9", mgr.RoomToken())
	if err != nil {
		t.Fatal(err)
	}
	protected := mgr.RequireGuestSession(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	postNoCSRF := httptest.NewRequest(http.MethodPost, "/api/write", nil)
	postNoCSRF.AddCookie(&http.Cookie{Name: auth.CookieSessionName, Value: sess.Token})
	rec1 := httptest.NewRecorder()
	protected.ServeHTTP(rec1, postNoCSRF)
	if rec1.Code != http.StatusForbidden {
		t.Errorf("expected 403 without CSRF header, got %d", rec1.Code)
	}

	postWithCSRF := httptest.NewRequest(http.MethodPost, "/api/write", nil)
	postWithCSRF.AddCookie(&http.Cookie{Name: auth.CookieSessionName, Value: sess.Token})
	postWithCSRF.Header.Set(auth.HeaderCSRFName, sess.CSRFToken)
	rec2 := httptest.NewRecorder()
	protected.ServeHTTP(rec2, postWithCSRF)
	if rec2.Code != http.StatusOK {
		t.Errorf("expected 200 with valid CSRF header, got %d", rec2.Code)
	}
}

func TestRecentGuests(t *testing.T) {
	now := time.Now()
	mgr := auth.NewManager("demo", "Demo", 2, 10*time.Minute)
	mgr.SetClock(func() time.Time { return now })
	if _, err := mgr.Join("192.168.1.12", mgr.RoomToken()); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		step          time.Duration
		total, recent int
	}{{time.Minute, 1, 1}, {time.Second, 1, 0}, {10 * time.Minute, 0, 0}} {
		now = now.Add(tc.step)
		if total, recent := mgr.SessionCounts(); total != tc.total || recent != tc.recent {
			t.Fatalf("total %d recent %d", total, recent)
		}
	}
}
