package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"hostnow/core/internal/adminui/ui"
	"hostnow/core/internal/auth"
	"hostnow/core/internal/manifest"
	"hostnow/core/internal/realtime"
	"hostnow/core/internal/storage"
)

// GameMasterServer serves the scoped control page on a private port for one run.
type GameMasterServer struct {
	host      *HostServer
	authority *auth.GameMaster
	entry     string
}

func newGameMasterServer(publicDir, adminDir string, manager *auth.Manager, store *storage.Store, m *manifest.Manifest, hub *realtime.Hub, dashboardPort string) (*GameMasterServer, error) {
	if hub == nil || m.Realtime.GameMaster == nil {
		return nil, fmt.Errorf("this Mini App has no App Admin / GM view")
	}
	if err := m.Realtime.CheckGameMasterEntry(publicDir, adminDir); err != nil {
		return nil, err
	}
	serveDir := publicDir
	entry := m.Realtime.GameMaster.Entry
	if m.Realtime.UsesAdminDir() {
		serveDir = adminDir
		entry = strings.TrimPrefix(entry, "admin/")
	}
	static, err := NewStaticHandler(serveDir)
	if err != nil {
		return nil, err
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		_ = static.Close()
		return nil, err
	}
	address := listener.Addr().String()
	authority := auth.NewGameMaster(address, manager.RunID())
	game := &GameMasterServer{authority: authority, entry: entry}

	mux := http.NewServeMux()
	mux.HandleFunc(SDKPath, serveSDK)
	ui.RegisterTypeface(mux)
	mux.HandleFunc(realtime.GuestPath, hub.GameMasterHandler(authority))
	mux.HandleFunc("GET /_hostnow/api/session", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		session, ok := authority.Authorize(r, r.Header.Get(auth.HeaderGameMaster))
		if !ok {
			storage.WriteError(w, storage.ErrForbidden)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"session_id": session.ID, "role": session.Role, "run_id": session.RunID,
			"site_name": manager.SiteName(),
		})
	})
	if store != nil {
		limit := auth.NewIPRateLimiter(m.Limits.RateLimitPerSec, time.Second)
		serve := func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			session, ok := authority.Authorize(r, r.Header.Get(auth.HeaderGameMaster))
			if !ok {
				storage.WriteError(w, storage.ErrForbidden)
				return
			}
			if !limit.Allow(session.ID, time.Now()) {
				w.Header().Set("Retry-After", "1")
				storage.WriteError(w, storage.ErrQuota)
				return
			}
			target := r.URL.Query().Get("session_id")
			if target != "" && !manager.HasGuest(target) {
				storage.WriteError(w, storage.ErrForbidden)
				return
			}
			ctx, cancel := context.WithTimeout(r.Context(), 7*time.Second)
			defer cancel()
			store.ServeRecords(w, r.WithContext(ctx), storage.Identity{
				RunID: session.RunID, SessionID: session.ID, GameMaster: true, TargetSessionID: target,
			}, "")
		}
		mux.HandleFunc(storage.GuestPath+"{collection}", serve)
		mux.HandleFunc(storage.GuestPath+"{collection}/{record}", serve)
	}
	mux.Handle("/", static)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != address {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		policy := w.Header().Get("Content-Security-Policy")
		ancestors := "frame-ancestors 'self' http://127.0.0.1:" + dashboardPort + " http://localhost:" + dashboardPort
		policy = strings.Replace(policy, "frame-ancestors 'self' http://127.0.0.1:*", ancestors, 1)
		w.Header().Set("Content-Security-Policy", policy+"; form-action 'self'")
		mux.ServeHTTP(w, r)
	})
	game.host = &HostServer{
		httpServer: &http.Server{
			Handler:           withSecurityHeaders(handler, func(*http.Request) string { return authority.Origin() }),
			ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second,
			WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second,
		},
		listener: listener, addr: address, static: static,
	}
	game.host.Start()
	return game, nil
}

// LaunchURL passes the scoped capability in a fragment, outside HTTP requests.
func (g *GameMasterServer) LaunchURL() string {
	entry := "/" + g.entry
	if strings.HasSuffix(entry, "/index.html") {
		entry = strings.TrimSuffix(entry, "index.html")
	}
	location := url.URL{
		Scheme: "http", Host: g.host.Addr(), Path: entry,
		Fragment: "hostnow-gm=" + g.authority.Capability(),
	}
	return location.String()
}

func (g *GameMasterServer) Shutdown(ctx context.Context) error {
	g.authority.Revoke()
	return g.host.Shutdown(ctx)
}
