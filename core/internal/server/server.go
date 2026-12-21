package server

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"hostnow/core/internal/adminui/ui"
	"hostnow/core/internal/auth"
	"hostnow/core/internal/brand"
	"hostnow/core/internal/manifest"
	"hostnow/core/internal/realtime"
	"hostnow/core/internal/storage"
)

// HostServer wraps the embedded HTTP server for a single active site.
type HostServer struct {
	httpServer    *http.Server
	listener      net.Listener
	localListener net.Listener
	lanListener   net.Listener // owned by the engine under its session lock
	addr          string
	port          int
	localPort     int
	static        *StaticHandler
	realtime      *realtime.Hub
	traffic       trafficCounters
}

// NewHostServer creates the file server and the site enabled Guest APIs.
func NewHostServer(publicDir string, authMgr *auth.Manager, bindHost string, port int, dataStore *storage.Store, realtimeConfig manifest.RealtimeConfig, identity ...*brand.Brand) (*HostServer, error) {
	staticHandler, err := NewStaticHandler(publicDir)
	if err != nil {
		return nil, fmt.Errorf("init static handler: %w", err)
	}
	listenAddr := fmt.Sprintf("%s:%d", bindHost, port)
	ln, err := net.Listen("tcp", listenAddr)
	if err != nil {
		_ = staticHandler.Close()
		return nil, fmt.Errorf("listen %s: %w", listenAddr, err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc(SDKPath, serveSDK)
	ui.RegisterTypeface(mux)
	if realtimeConfig.LiveGame {
		mux.HandleFunc("/_hostnow/screen", authMgr.HandleScreenJoin)
	}
	if len(identity) > 0 && identity[0] != nil && identity[0].Welcome {
		mountWelcome(mux, authMgr, identity[0])
	} else {
		mux.HandleFunc("/join", authMgr.HandleJoin)
	}
	mux.Handle("/_hostnow/api/session", authMgr.RequireGuestSession(http.HandlerFunc(authMgr.HandleSessionInfo)))
	if dataStore != nil {
		mux.Handle(storage.GuestPath, dataStore.GuestHandler(authMgr))
	}
	var hub *realtime.Hub
	var socketOrigin func(*http.Request) string
	if realtimeConfig.Enabled {
		hub = realtime.NewHub(authMgr, realtimeConfig, dataStore)
		mux.Handle(realtime.GuestPath, hub.Handler())
		socketOrigin = authMgr.ActiveRequestOrigin
	}
	mux.Handle("/", authMgr.RequireGuestSession(staticHandler))

	tcpAddr := ln.Addr().(*net.TCPAddr)
	localPort := tcpAddr.Port
	var localLn net.Listener
	if bindHost != "" && bindHost != "127.0.0.1" && bindHost != "0.0.0.0" {
		localLn, err = net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			_ = ln.Close()
			_ = staticHandler.Close()
			return nil, fmt.Errorf("listen loopback preview: %w", err)
		}
		localPort = localLn.Addr().(*net.TCPAddr).Port
	}

	srv := &http.Server{
		Handler:           withSecurityHeaders(mux, socketOrigin),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	var lan net.Listener
	if localLn != nil {
		lan = ln
	}
	return &HostServer{
		lanListener:   lan,
		httpServer:    srv,
		listener:      ln,
		localListener: localLn,
		addr:          ln.Addr().String(),
		port:          tcpAddr.Port,
		localPort:     localPort,
		static:        staticHandler,
		realtime:      hub,
	}, nil
}

func (s *HostServer) Port() int      { return s.port }
func (s *HostServer) LocalPort() int { return s.localPort }
func (s *HostServer) Addr() string   { return s.addr }

// OnlineGuests returns nil for sites that did not enable realtime.
func (s *HostServer) OnlineGuests() *int {
	if s.realtime == nil {
		return nil
	}
	count := s.realtime.OnlineCount()
	return &count
}

// OpenGameMaster starts a separate loopback listener sharing this run's hub.
func (s *HostServer) OpenGameMaster(publicDir, adminDir string, manager *auth.Manager, store *storage.Store, m *manifest.Manifest, dashboardPort string) (*GameMasterServer, error) {
	return newGameMasterServer(publicDir, adminDir, manager, store, m, s.realtime, dashboardPort)
}

// Start begins serving HTTP requests in a background goroutine.
func (s *HostServer) Start() {
	go func() {
		_ = s.httpServer.Serve(meteredListener{s.listener, &s.traffic})
	}()
	if s.localListener != nil {
		go func() {
			_ = s.httpServer.Serve(meteredListener{s.localListener, &s.traffic})
		}()
	}
}

// DropLAN releases only the network-facing socket. Local previews, the hub,
// the admin page and the store keep the same lifetime as the hosting run.
func (s *HostServer) DropLAN() {
	if s.lanListener != nil {
		_ = s.lanListener.Close()
		s.lanListener = nil
	}
}

// AttachLAN binds one selected IP, never all interfaces. The caller updates
// the room's origin list before distributing the new invite.
func (s *HostServer) AttachLAN(ip string, port int) (string, error) {
	addr := net.ParseIP(ip)
	if addr == nil || addr.To4() == nil || addr.IsUnspecified() || s.lanListener != nil {
		return "", errors.New("invalid LAN binding")
	}
	ln, err := net.Listen("tcp4", fmt.Sprintf("%s:%d", ip, port))
	if err != nil {
		return "", err
	}
	s.lanListener = ln
	go func() { _ = s.httpServer.Serve(meteredListener{ln, &s.traffic}) }()
	return "http://" + ln.Addr().String(), nil
}

const httpShutdownGrace = 1500 * time.Millisecond

// Shutdown gracefully stops the HTTP server within a short grace period and forces close
// if browsers keep lingering connections open, without reporting a false timeout error.
func (s *HostServer) Shutdown(ctx context.Context) error {
	s.httpServer.SetKeepAlivesEnabled(false)
	var socketErr error
	if s.realtime != nil {
		socketErr = s.realtime.Shutdown(ctx)
	}
	graceCtx, cancel := context.WithTimeout(ctx, httpShutdownGrace)
	defer cancel()
	err := s.httpServer.Shutdown(graceCtx)
	if err != nil {
		closeErr := s.httpServer.Close()
		// A graceful-window timeout is expected when browsers hold lingering connections;
		// once Close() succeeds, treat the server stop as clean unless the parent ctx expired.
		if errors.Is(err, context.DeadlineExceeded) && ctx.Err() == nil {
			err = closeErr
		} else {
			err = errors.Join(err, closeErr)
		}
	}
	return errors.Join(socketErr, err, s.static.Close())
}

// withSecurityHeaders attaches mandatory security headers to every response (SPEC §3.1).
func withSecurityHeaders(next http.Handler, socketOrigin func(*http.Request) string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		policy := "default-src 'self'; style-src 'self' 'unsafe-inline'; frame-ancestors 'self' http://127.0.0.1:*"
		if socketOrigin != nil {
			// Include the exact WebSocket origin for browsers that do not match it against 'self'.
			if origin := socketOrigin(r); origin != "" {
				policy += "; connect-src 'self' ws" + strings.TrimPrefix(origin, "http")
			}
		}
		w.Header().Set("Content-Security-Policy", policy)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}
