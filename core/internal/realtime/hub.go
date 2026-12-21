package realtime

import (
	"context"
	"net/http"
	"sync"
	"time"

	"hostnow/core/internal/auth"
	"hostnow/core/internal/manifest"
	"hostnow/core/internal/storage"

	"github.com/gorilla/websocket"
)

const (
	GuestPath = "/_hostnow/ws"

	closeSessionEnded = 4001
	maxTabsPerSession = 4
	writeTimeout      = 2 * time.Second
	closeAckTimeout   = time.Second
	pingInterval      = 25 * time.Second
	pongTimeout       = 60 * time.Second
)

type peer struct {
	moonSynced bool // guarded by moonTable.mu
	display    bool // guarded by Hub.mu
	session    *auth.Session
	connected  bool
	updates    chan struct{}
	messages   chan any
	overload   chan struct{}
}

func (p *peer) enqueue(message any) {
	select {
	case p.messages <- message:
	default:
		select {
		case p.overload <- struct{}{}:
		default:
		}
	}
}

type presence struct {
	Type  string `json:"type"`
	Count int    `json:"count"`
}

// Hub tracks the WebSocket connections for one hosting run.
type Hub struct {
	moon          *moonTable
	room          *liveRoom
	auth          *auth.Manager
	readLimit     int64
	commands      *manifest.GameMasterConfig
	rate          *auth.IPRateLimiter
	mu            sync.Mutex
	peers         map[string]map[*peer]struct{}
	online        int
	presenceTimer *time.Timer
	writeBuffers  sync.Pool
	workers       sync.WaitGroup
	stopOnce      sync.Once
	stopped       chan struct{}
	drained       chan struct{}
}

func NewHub(authMgr *auth.Manager, cfg manifest.RealtimeConfig, store ...*storage.Store) *Hub {
	h := &Hub{
		auth:      authMgr,
		readLimit: int64(cfg.MaxWSMessageKB) * 1024,
		commands:  cfg.GameMaster,
		rate:      auth.NewIPRateLimiter(cfg.MaxWSMsgPerSec, time.Second),
		peers:     make(map[string]map[*peer]struct{}),
		stopped:   make(chan struct{}),
		drained:   make(chan struct{}),
	}
	if cfg.LiveRoom && len(store) > 0 && store[0] != nil {
		h.room = newLiveRoom(store[0])
		h.room.persistent = cfg.PersistentRoom
		if cfg.LiveGame {
			h.room.game = &liveGame{run: authMgr.RunID(), roster: make(map[string]bool)}
		}
	}
	if cfg.MoonVillage {
		h.moon = newMoonTable()
	}
	h.workers.Go(h.expireIdleSessions)
	return h
}

func (h *Hub) Handler() http.Handler {
	guestHandler := h.auth.RequireGuestSession(http.HandlerFunc(h.serveGuest))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		origin := h.auth.ActiveRequestOrigin(r)
		origins := r.Header.Values("Origin")
		if origin == "" || len(origins) != 1 || origins[0] != origin {
			http.Error(w, "Forbidden Origin", http.StatusForbidden)
			return
		}
		guestHandler.ServeHTTP(w, r)
	})
}

func (h *Hub) serveGuest(w http.ResponseWriter, r *http.Request) {
	sess, ok := auth.SessionFromContext(r.Context())
	if !ok {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	h.serveSocket(w, r, sess, nil)
}

func (h *Hub) GameMasterHandler(gm *auth.GameMaster) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		sess, ok := gm.AuthorizeSocket(r, websocket.Subprotocols(r))
		if !ok {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		// Only the fixed protocol name is echoed to the browser.
		h.serveSocket(w, r, sess, []string{auth.GameMasterWS})
	}
}

func (h *Hub) serveSocket(w http.ResponseWriter, r *http.Request, sess *auth.Session, protocols []string) {
	client, status := h.reserve(sess)
	if client == nil {
		http.Error(w, http.StatusText(status), status)
		return
	}
	defer h.remove(sess.ID, client)

	upgrader := websocket.Upgrader{HandshakeTimeout: writeTimeout, Subprotocols: protocols, WriteBufferPool: &h.writeBuffers}
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	select {
	case <-h.stopped:
		_ = closePeer(conn, websocket.CloseGoingAway, "Host stopped")
		_ = conn.Close()
		return
	case <-sess.Done():
		_ = closePeer(conn, closeSessionEnded, "Session ended")
		_ = conn.Close()
		return
	default:
	}
	h.connect(sess.ID, client)

	readDone := make(chan struct{})
	go func() {
		defer close(readDone)
		h.readPeer(conn, client)
	}()
	h.writePeer(conn, client, readDone)
	_ = conn.Close()
	<-readDone
}

func (h *Hub) readPeer(conn *websocket.Conn, client *peer) {
	conn.SetReadLimit(h.readLimit)
	if err := conn.SetReadDeadline(time.Now().Add(pongTimeout)); err != nil {
		return
	}
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(pongTimeout))
	})
	var lastRateNotice time.Time
	for {
		kind, data, err := conn.ReadMessage()
		if err != nil {
			return
		}
		if h.commands == nil {
			_ = closePeer(conn, websocket.ClosePolicyViolation, "Presence is read-only")
			return
		}
		now := time.Now()
		if !h.rate.Allow(client.session.ID, now) {
			if now.Sub(lastRateNotice) >= time.Second {
				lastRateNotice = now
				client.enqueue(eventError{Type: "error", Code: "rate_limited"})
			}
			continue
		}
		h.routeEvent(client, kind, data)
	}
}

func (h *Hub) writePeer(conn *websocket.Conn, client *peer, readDone <-chan struct{}) {
	ping := time.NewTicker(pingInterval)
	defer ping.Stop()
	for {
		select {
		case <-h.stopped:
			finishPeer(conn, readDone, websocket.CloseGoingAway, "Host stopped")
			return
		case <-client.session.Done():
			finishPeer(conn, readDone, closeSessionEnded, "Session ended")
			return
		case <-readDone:
			return
		case <-client.overload:
			finishPeer(conn, readDone, websocket.CloseTryAgainLater, "Please reconnect")
			return
		case <-client.updates:
			if err := sendJSON(conn, presence{Type: "presence", Count: h.OnlineCount()}); err != nil {
				return
			}
		case message := <-client.messages:
			if err := sendJSON(conn, message); err != nil {
				return
			}
		case <-ping.C:
			if err := conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(writeTimeout)); err != nil {
				return
			}
		}
	}
}

func sendJSON(conn *websocket.Conn, message any) error {
	if err := conn.SetWriteDeadline(time.Now().Add(writeTimeout)); err != nil {
		return err
	}
	if data, ok := message.(encodedEvent); ok {
		return conn.WriteMessage(websocket.TextMessage, data)
	}
	return conn.WriteJSON(message)
}

func closePeer(conn *websocket.Conn, code int, reason string) error {
	return conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(code, reason), time.Now().Add(writeTimeout))
}

func finishPeer(conn *websocket.Conn, readDone <-chan struct{}, code int, reason string) {
	if err := closePeer(conn, code, reason); err != nil {
		return
	}
	// Keep the connection available briefly so the close frame can cross the tunnel.
	timer := time.NewTimer(closeAckTimeout)
	defer timer.Stop()
	select {
	case <-readDone:
	case <-timer.C:
	}
}

func (h *Hub) reserve(session *auth.Session) (*peer, int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	select {
	case <-h.stopped:
		return nil, http.StatusServiceUnavailable
	default:
	}
	tabs := h.peers[session.ID]
	if len(tabs) >= maxTabsPerSession {
		return nil, http.StatusTooManyRequests
	}
	if tabs == nil {
		tabs = make(map[*peer]struct{})
		h.peers[session.ID] = tabs
	}
	client := &peer{
		session: session, updates: make(chan struct{}, 1),
		messages: make(chan any, 16), overload: make(chan struct{}, 1),
	}
	tabs[client] = struct{}{}
	h.workers.Add(1)
	return client, 0
}

func (h *Hub) connect(sessionID string, client *peer) {
	h.mu.Lock()
	defer h.mu.Unlock()
	alreadyOnline := isOnline(h.peers[sessionID])
	client.connected = true
	if alreadyOnline || client.session.Role != auth.RoleGuest {
		client.notify()
		return
	}
	h.online++
	h.schedulePresenceLocked()
}

func (h *Hub) remove(sessionID string, client *peer) {
	h.mu.Lock()
	tabs := h.peers[sessionID]
	delete(tabs, client)
	if len(tabs) == 0 {
		delete(h.peers, sessionID)
	}
	last := client.session.Role == auth.RoleGuest && client.connected && !client.display && !isOnline(tabs)
	if last {
		h.online--
		h.schedulePresenceLocked()
	}
	h.mu.Unlock()
	if last && h.room != nil {
		h.room.departed(h, sessionID)
	}
	if h.moon != nil && client.connected {
		h.moon.disconnect(h, client)
	}
	h.workers.Done()
}

// OnlineCount counts each connected session once, even when it has several tabs.
func (h *Hub) OnlineCount() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.online
}

func isOnline(tabs map[*peer]struct{}) bool {
	for client := range tabs {
		if client.connected && !client.display {
			return true
		}
	}
	return false
}

// A burst of joins should produce one presence update for the room, not
// one update per arrival per existing socket. Events use a separate queue.
func (h *Hub) schedulePresenceLocked() {
	if h.presenceTimer != nil {
		return
	}
	select {
	case <-h.stopped:
		return
	default:
	}
	h.presenceTimer = time.AfterFunc(40*time.Millisecond, h.publishPresence)
}

func (h *Hub) publishPresence() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.presenceTimer = nil
	select {
	case <-h.stopped:
		return
	default:
	}
	for _, tabs := range h.peers {
		for client := range tabs {
			if client.connected {
				client.notify()
			}
		}
	}
}

func (client *peer) notify() {
	select {
	case client.updates <- struct{}{}:
	default:
		// A pending notification reads the latest count when written.
	}
}

func (h *Hub) expireIdleSessions() {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-h.stopped:
			return
		case <-ticker.C:
			h.auth.ActiveCount()
		}
	}
}

func (h *Hub) Shutdown(ctx context.Context) error {
	h.stopOnce.Do(func() {
		h.mu.Lock()
		close(h.stopped)
		if h.presenceTimer != nil {
			h.presenceTimer.Stop()
		}
		h.mu.Unlock()
		if h.room != nil {
			h.room.close()
		}
		if h.moon != nil {
			h.moon.close()
		}
		go func() {
			h.workers.Wait()
			close(h.drained)
		}()
	})
	select {
	case <-h.drained:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
