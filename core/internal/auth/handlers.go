package auth

import (
	"context"
	"encoding/json"
	"errors"
	"html"
	"net"
	"net/http"
	"net/netip"
	"strings"

	"hostnow/core/internal/locale"
)

type ctxKey struct{}

// SessionFromContext extracts the verified Guest session from request context.
func SessionFromContext(ctx context.Context) (*Session, bool) {
	s, ok := ctx.Value(ctxKey{}).(*Session)
	return s, ok && s != nil
}

// HandleJoin processes GET /join?t=<room_token>, sets hn_session + hn_csrf cookies, and redirects to /.
func (m *Manager) HandleJoin(w http.ResponseWriter, r *http.Request) {
	m.finishJoin(w, r, "/")
}

// HandleScreenJoin uses the normal room invitation without dashboard privileges.
func (m *Manager) HandleScreenJoin(w http.ResponseWriter, r *http.Request) {
	language := "th"
	if r.URL.Query().Get("lang") == "en" {
		language = "en"
	}
	m.finishJoin(w, r, "/?view=screen&lang="+language)
}

// HandleWelcomeJoin shares the exact same authentication and cookie checks.
func (m *Manager) HandleWelcomeJoin(w http.ResponseWriter, r *http.Request) {
	m.finishJoin(w, r, "/_hostnow/welcome")
}

func (m *Manager) finishJoin(w http.ResponseWriter, r *http.Request, destination string) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	token := r.URL.Query().Get("t")
	clientIP, isHTTPS := m.requestIdentity(r)
	existingTok := ""
	if c, cerr := r.Cookie(CookieSessionName); cerr == nil {
		existingTok = c.Value
	}
	sess, err := m.join(clientIP, token, existingTok, requestOrigin(r, isHTTPS))
	if err != nil {
		switch {
		case errors.Is(err, ErrRateLimited):
			writeGuestError(w, r, http.StatusTooManyRequests, "Too Many Join Requests",
				"Please wait before joining again", "กรุณารอก่อนลองเข้าร่วมอีกครั้ง")
		case errors.Is(err, ErrRoomFull):
			writeGuestError(w, r, http.StatusTooManyRequests, "Room Full", "The room is full", "ห้องมีผู้เข้าร่วมเต็มแล้ว")
		default:
			writeGuestError(w, r, http.StatusForbidden, "Invalid or Expired Room Token",
				"This join link expired. Scan the current QR code.", "ลิงก์เข้าร่วมใช้ไม่ได้แล้ว กรุณาสแกน QR ปัจจุบัน")
		}
		return
	}

	// HttpOnly session cookie (SPEC §3.3)
	http.SetCookie(w, &http.Cookie{
		Name:     CookieSessionName,
		Value:    sess.Token,
		Path:     "/",
		HttpOnly: true,
		Secure:   isHTTPS,
		SameSite: http.SameSiteLaxMode,
	})
	// Non-HttpOnly CSRF cookie readable by window.HostNow SDK
	http.SetCookie(w, &http.Cookie{
		Name:     CookieCSRFName,
		Value:    sess.CSRFToken,
		Path:     "/",
		HttpOnly: false,
		Secure:   isHTTPS,
		SameSite: http.SameSiteLaxMode,
	})

	http.Redirect(w, r, destination, http.StatusFound)
}

// HandleSessionInfo returns verified session metadata at GET /_hostnow/api/session.
func (m *Manager) HandleSessionInfo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	sess, ok := SessionFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusForbidden)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"session_id":    sess.ID,
		"role":          sess.Role,
		"csrf_token":    sess.CSRFToken,
		"site_name":     m.SiteName(),
		"run_id":        sess.RunID,
		"active_guests": m.ActiveCount(),
	})
}

// RequireGuestSession verifies hn_session cookie and enforces X-HostNow-CSRF on HTTP write methods.
func (m *Manager) RequireGuestSession(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(CookieSessionName)
		if err != nil {
			writeGuestError(w, r, http.StatusForbidden, "Forbidden: please scan the HostNow QR code to join.",
				"Scan the HostNow QR code to join", "กรุณาสแกน QR ของ HostNow เพื่อเข้าร่วม")
			return
		}
		sess, ok := m.ValidateSession(cookie.Value)
		if !ok {
			writeGuestError(w, r, http.StatusForbidden, "Session Expired: please scan the HostNow QR code again.",
				"Your session expired. Scan the QR code again.", "เซสชันหมดอายุแล้ว กรุณาสแกน QR อีกครั้ง")
			return
		}

		// HTTP Write methods require X-HostNow-CSRF header (DFD 2B 3.4a)
		if isWriteMethod(r.Method) {
			csrfHeader := r.Header.Get(HeaderCSRFName)
			if !ValidateCSRF(sess, csrfHeader) {
				http.Error(w, "Forbidden: invalid CSRF token", http.StatusForbidden)
				return
			}
		}

		ctx := context.WithValue(r.Context(), ctxKey{}, sess)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func writeGuestError(w http.ResponseWriter, r *http.Request, status int, plainText, english, thai string) {
	w.Header().Set("Cache-Control", "no-store")
	if strings.Contains(r.Header.Get("Accept"), "text/html") && !strings.HasPrefix(r.URL.Path, "/_hostnow/") {
		language := locale.Text(r.URL.Query().Get("lang"), locale.English, locale.Thai)
		message := html.EscapeString(locale.Text(language, english, thai))
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`<!DOCTYPE html><html lang="` + language + `"><head><meta charset="UTF-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>HostNow</title><style>*{box-sizing:border-box}body{margin:0;min-height:100vh;display:flex;align-items:center;justify-content:center;padding:1.25rem;font-family:system-ui,-apple-system,sans-serif;background:#0f172a;color:#f8fafc}.box{max-width:400px;width:100%;background:#1e293b;border:1px solid #334155;border-radius:16px;padding:1.75rem;text-align:center}h1{font-size:1.25rem;margin:0 0 1rem}a{color:#7dd3fc;margin:0 .45rem}</style></head><body><main class="box"><h1>` + message + `</h1><nav><a href="/?lang=en" lang="en">English</a><a href="/?lang=th" lang="th">ไทย</a></nav></main></body></html>`))
		return
	}
	http.Error(w, plainText, status)
}

func isWriteMethod(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}

// ClientIP reports the current peer after applying the tunnel trust boundary.
func (m *Manager) ClientIP(r *http.Request) string {
	ip, _ := m.requestIdentity(r)
	return ip
}

// ActiveRequestOrigin returns the allowlisted origin for this request's host and transport.
func (m *Manager) ActiveRequestOrigin(r *http.Request) string {
	_, secure := m.requestIdentity(r)
	origin := requestOrigin(r, secure)
	m.mu.RLock()
	defer m.mu.RUnlock()
	if !m.allowedOrigin[origin] {
		return ""
	}
	return origin
}

func requestOrigin(r *http.Request, secure bool) string {
	scheme := "http://"
	if secure {
		scheme = "https://"
	}
	return scheme + strings.ToLower(r.Host)
}

func (m *Manager) requestIdentity(r *http.Request) (string, bool) {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	peer, err := netip.ParseAddr(host)
	if err != nil {
		return "unknown", r.TLS != nil
	}
	peer = peer.Unmap().WithZone("")
	m.mu.RLock()
	trusted := m.trustedProxyHost != "" && strings.EqualFold(r.Host, m.trustedProxyHost)
	m.mu.RUnlock()
	if peer.IsLoopback() && trusted {
		secure := r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
		if client, err := netip.ParseAddr(strings.TrimSpace(r.Header.Get("CF-Connecting-IP"))); err == nil {
			return client.Unmap().WithZone("").String(), secure
		}
		return peer.String(), secure
	}
	return peer.String(), r.TLS != nil
}
