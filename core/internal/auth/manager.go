package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"
)

const (
	CookieSessionName = "hn_session"
	CookieCSRFName    = "hn_csrf"
	HeaderCSRFName    = "X-HostNow-CSRF"

	RoleGuest      = "GUEST"
	RoleGameMaster = "GM"

	DefaultIdleTTL   = 30 * time.Minute
	DefaultJoinLimit = 30 // join attempts per IP per minute
)

var (
	ErrInvalidRoomToken = errors.New("invalid room token")
	ErrRateLimited      = errors.New("join rate limit exceeded")
	ErrRoomFull         = errors.New("room is full")
)

type Session struct {
	ID        string
	Token     string
	CSRFToken string
	Role      string
	RunID     string
	ClientIP  string
	CreatedAt time.Time
	LastSeen  time.Time
	done      chan struct{}
	origin    string
}

// Done is closed when the manager revokes or expires this session.
func (s *Session) Done() <-chan struct{} { return s.done }

// SessionSummary is a safe read-only view of an active guest session (never exposes raw tokens).
type SessionSummary struct {
	ID        string    `json:"session_id"`
	Role      string    `json:"role"`
	ClientIP  string    `json:"client_ip"`
	IsLocal   bool      `json:"is_local"`
	JoinedAt  string    `json:"joined_at"`
	LastSeen  string    `json:"last_seen"`
	CreatedAt time.Time `json:"-"`
}

// Manager owns runtime room tokens, active guest sessions, CSRF tokens,
// idle TTL eviction, and active Origin allowlist (D3 in-memory store).
type Manager struct {
	mu               sync.RWMutex
	siteID           string
	siteName         string
	runID            string
	roomToken        string
	maxSessions      int
	idleTTL          time.Duration
	sessions         map[string]*Session // keyed by session token
	allowedOrigin    map[string]bool
	trustedProxyHost string
	joinLimiter      *IPRateLimiter
	nowFunc          func() time.Time
}

func NewManager(siteID, siteName string, maxSessions int, idleTTL time.Duration) *Manager {
	if maxSessions <= 0 {
		maxSessions = 100
	}
	if idleTTL <= 0 {
		idleTTL = DefaultIdleTTL
	}
	return &Manager{
		siteID:        siteID,
		siteName:      siteName,
		runID:         newRunID(),
		roomToken:     randomToken(32), // 256-bit cryptographically secure random
		maxSessions:   maxSessions,
		idleTTL:       idleTTL,
		sessions:      make(map[string]*Session),
		allowedOrigin: make(map[string]bool),
		joinLimiter:   NewIPRateLimiter(DefaultJoinLimit, time.Minute),
		nowFunc:       time.Now,
	}
}

// ResumeManager keeps only the logical round ID. All credentials and sessions
// are newly allocated, just as for a new host.
func ResumeManager(siteID, siteName string, maxSessions int, idleTTL time.Duration, runID string) *Manager {
	m := NewManager(siteID, siteName, maxSessions, idleTTL)
	m.runID = runID
	return m
}

// SetJoinRateLimit overrides the default IP join rate limiter (useful in tests).
func (m *Manager) SetJoinRateLimit(limit int, window time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.joinLimiter = NewIPRateLimiter(limit, window)
}

// SetClock overrides the clock (useful in tests).
func (m *Manager) SetClock(fn func() time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nowFunc = fn
}

func (m *Manager) RunID() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.runID
}

func (m *Manager) SiteName() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.siteName
}

func (m *Manager) RoomToken() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.roomToken
}

// RotateRoomToken issues a fresh 256-bit room token without kicking active sessions (SPEC §3.3).
func (m *Manager) RotateRoomToken() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.roomToken = randomToken(32)
	return m.roomToken
}

// SetAllowedOrigins replaces the active Origin allowlist (Tunnel / Active LAN / 127.0.0.1).
func (m *Manager) SetAllowedOrigins(rawURLs ...string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.allowedOrigin = make(map[string]bool, len(rawURLs))
	for _, raw := range rawURLs {
		if origin := normalizeOrigin(raw); origin != "" {
			m.allowedOrigin[origin] = true
		}
	}
}

// IsOriginAllowed checks whether an Origin header matches the active allowlist (for WS CSWSH guard).
func (m *Manager) IsOriginAllowed(origin string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.allowedOrigin[normalizeOrigin(origin)]
}

// SetTrustedProxy enables forwarded request metadata only for the HTTPS host
// assigned to the current tunnel.
func (m *Manager) SetTrustedProxy(rawURL string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.trustedProxyHost = ""
	if u, err := url.Parse(rawURL); err == nil && u.Scheme == "https" {
		m.trustedProxyHost = u.Host
	}
}

// Join validates IP rate limit, room token, and max_sessions, then creates a new GUEST session.
// If existingToken belongs to an active session in the current run, it reuses that session instead
// of creating a duplicate (preventing session count inflation when the same device scans/opens again).
func (m *Manager) Join(clientIP, candidateToken string, existingToken ...string) (*Session, error) {
	token := ""
	if len(existingToken) > 0 {
		token = existingToken[0]
	}
	return m.join(clientIP, candidateToken, token, "")
}

func (m *Manager) join(clientIP, candidateToken, existingToken, origin string) (*Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := m.nowFunc()
	if !m.joinLimiter.Allow(clientIP, now) {
		return nil, ErrRateLimited
	}

	if subtle.ConstantTimeCompare([]byte(candidateToken), []byte(m.roomToken)) != 1 {
		return nil, ErrInvalidRoomToken
	}

	// Evict idle sessions before checking reuse or capacity
	m.evictIdleLocked(now)

	// Reuse existing valid session for the same browser/device in this run
	if existingToken != "" {
		if existing, ok := m.sessions[existingToken]; ok && existing.RunID == m.runID && existing.origin == origin {
			existing.LastSeen = now
			if clientIP != "" {
				existing.ClientIP = clientIP
			}
			cp := *existing
			return &cp, nil
		}
	}

	if len(m.sessions) >= m.maxSessions {
		return nil, ErrRoomFull
	}

	sess := &Session{
		ID:        "sess_" + randomHex(8),
		Token:     randomToken(32),
		CSRFToken: randomToken(24),
		Role:      RoleGuest,
		RunID:     m.runID,
		ClientIP:  clientIP,
		CreatedAt: now,
		LastSeen:  now,
		done:      make(chan struct{}),
		origin:    origin,
	}
	m.sessions[sess.Token] = sess
	cp := *sess
	return &cp, nil
}

// RetireTunnelOrigin revokes sessions that cannot carry their cookies to a new hostname.
func (m *Manager) RetireTunnelOrigin(publicURL, localURL string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	oldOrigin := normalizeOrigin(publicURL)
	for token, sess := range m.sessions {
		if sess.origin == oldOrigin {
			m.removeSessionLocked(token, sess)
		}
	}
	m.trustedProxyHost = ""
	m.allowedOrigin = map[string]bool{normalizeOrigin(localURL): true}
	m.roomToken = randomToken(32)
}

// HasGuest checks that a target session belongs to the active room.
func (m *Manager) HasGuest(id string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.evictIdleLocked(m.nowFunc())
	for _, sess := range m.sessions {
		if sess.ID == id {
			return true
		}
	}
	return false
}

// ListSessions returns all active non-expired sessions sorted oldest-first (without exposing secret tokens).
func (m *Manager) ListSessions() []SessionSummary {
	m.mu.Lock()

	m.evictIdleLocked(m.nowFunc())
	out := make([]SessionSummary, 0, len(m.sessions))
	for _, s := range m.sessions {
		isLocal := s.ClientIP == "127.0.0.1" || s.ClientIP == "::1" || s.ClientIP == "localhost"
		out = append(out, SessionSummary{
			ID:        s.ID,
			Role:      s.Role,
			ClientIP:  s.ClientIP,
			IsLocal:   isLocal,
			JoinedAt:  s.CreatedAt.Format("15:04:05"),
			LastSeen:  s.LastSeen.Format("15:04:05"),
			CreatedAt: s.CreatedAt,
		})
	}
	m.mu.Unlock()
	slices.SortFunc(out, func(a, b SessionSummary) int {
		if order := a.CreatedAt.Compare(b.CreatedAt); order != 0 {
			return order
		}
		return strings.Compare(a.ID, b.ID)
	})
	return out
}

// KickSession immediately revokes an active session by its public session ID (sess_...).
func (m *Manager) KickSession(sessionID string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	for tok, s := range m.sessions {
		if s.ID == sessionID {
			m.removeSessionLocked(tok, s)
			return true
		}
	}
	return false
}

// ValidateSession checks the session token, enforces Idle TTL, and refreshes LastSeen.
func (m *Manager) ValidateSession(sessionToken string) (*Session, bool) {
	if sessionToken == "" {
		return nil, false
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	now := m.nowFunc()
	sess, ok := m.sessions[sessionToken]
	if !ok {
		return nil, false
	}
	if now.Sub(sess.LastSeen) > m.idleTTL {
		m.removeSessionLocked(sessionToken, sess)
		return nil, false
	}
	sess.LastSeen = now
	copySess := *sess
	return &copySess, true
}

// ValidateCSRF checks that the X-HostNow-CSRF header matches the session's CSRF token.
func ValidateCSRF(sess *Session, headerToken string) bool {
	if sess == nil || headerToken == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(headerToken), []byte(sess.CSRFToken)) == 1
}

// ActiveCount returns the number of non-expired guest sessions.
func (m *Manager) ActiveCount() int {
	total, _ := m.SessionCounts()
	return total
}

// SessionCounts distinguishes valid sessions from guests active in the
// last minute. Recent HTTP activity does not prove a browser is connected.
func (m *Manager) SessionCounts() (total, recent int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	recent = m.evictIdleLocked(m.nowFunc())
	return len(m.sessions), recent
}

// Reset wipes all active sessions and rate limits immediately (called on Stop Host).
func (m *Manager) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for tok, sess := range m.sessions {
		m.removeSessionLocked(tok, sess)
	}
	m.allowedOrigin = make(map[string]bool)
	m.trustedProxyHost = ""
	m.joinLimiter.Reset()
}

func (m *Manager) evictIdleLocked(now time.Time) (recent int) {
	for tok, sess := range m.sessions {
		if age := now.Sub(sess.LastSeen); age > m.idleTTL {
			m.removeSessionLocked(tok, sess)
		} else if age <= time.Minute {
			recent++
		}
	}
	return recent
}

func (m *Manager) removeSessionLocked(token string, sess *Session) {
	delete(m.sessions, token)
	close(sess.done)
}

func normalizeOrigin(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme == "" || u.Host == "" {
		return ""
	}
	return strings.ToLower(u.Scheme) + "://" + strings.ToLower(u.Host)
}

func randomToken(nBytes int) string {
	b := make([]byte, nBytes)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func randomHex(nBytes int) string {
	b := make([]byte, nBytes)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func newRunID() string {
	return "run_" + randomHex(8)
}
