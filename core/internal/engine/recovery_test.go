package engine

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"hostnow/core/internal/auth"
	"hostnow/core/internal/config"
	"hostnow/core/internal/importer"
	"hostnow/core/internal/registry"
	"hostnow/core/internal/storage"

	"github.com/google/uuid"
)

type rotatingTunnel struct {
	mu    sync.Mutex
	start int
	done  chan struct{}
}

func (p *rotatingTunnel) Name() string        { return "test-tunnel" }
func (p *rotatingTunnel) UsedPublicDNS() bool { return false }
func (p *rotatingTunnel) Done() <-chan struct{} {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.done
}
func (p *rotatingTunnel) Start(ctx context.Context, _ int) (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return "", err
	}
	p.start++
	p.done = make(chan struct{})
	if p.start == 1 {
		return "https://old-test.trycloudflare.com", nil
	}
	return "https://next-test.trycloudflare.com", nil
}
func (p *rotatingTunnel) Stop() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.done != nil {
		select {
		case <-p.done:
		default:
			close(p.done)
		}
	}
	return nil
}

func TestTunnelRecoveryKeepsRunAndStore(t *testing.T) {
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
	preview, err := im.Stage(filepath.Join("..", "..", "..", "examples", "event-survey"))
	if err != nil {
		t.Fatal(err)
	}
	if err := im.Commit(preview, false); err != nil {
		t.Fatal(err)
	}
	provider := new(rotatingTunnel)
	engine := New(paths, reg)
	engine.tunnelFactory = func() managedTunnel { return provider }
	run, err := engine.StartSite(context.Background(), "event-survey", ModeTunnel, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := engine.StopSite(ctx); err != nil {
			t.Error(err)
		}
	}()
	// Model Cloudflare's loopback proxy using two hostnames and real HTTP requests.
	client := &http.Client{Timeout: 4 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	exchange := func(method, publicURL, body string, cookies []*http.Cookie, want int) []*http.Cookie {
		t.Helper()
		remote, err := url.Parse(publicURL)
		if err != nil {
			t.Fatal(err)
		}
		local := run.LocalURL + remote.RequestURI()
		request, err := http.NewRequest(method, local, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		request.Host = remote.Host
		request.Header.Set("X-Forwarded-Proto", "https")
		request.Header.Set("CF-Connecting-IP", "192.0.2.2")
		for _, cookie := range cookies {
			request.AddCookie(cookie)
			if cookie.Name == auth.CookieCSRFName {
				request.Header.Set(auth.HeaderCSRFName, cookie.Value)
			}
		}
		if body != "" {
			request.Header.Set("Content-Type", "application/json")
			request.Header.Set(storage.HeaderIdempotency, uuid.NewString())
		}
		response, err := client.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		if response.StatusCode != want {
			t.Fatalf("expected status %d, got %d", want, response.StatusCode)
		}
		return response.Cookies()
	}
	cookies := exchange("GET", run.JoinURL, "", nil, 302)
	if len(cookies) != 2 || !cookies[0].Secure {
		t.Fatal("HTTPS guests must get secure room cookies")
	}
	exchange("POST", run.BaseURL+storage.GuestPath+"responses", `{"rating":5,"comment":"before recovery"}`, cookies, 201)
	_ = provider.Stop()
	waitForHost(t, engine, func(state State) bool {
		return state.HostStatus == hostTunnelDown && state.Active.JoinURL == ""
	})
	exchange("GET", run.BaseURL+"/_hostnow/api/session", "", cookies, 403)
	recovered := waitForHost(t, engine, func(state State) bool {
		return state.HostStatus == HostOnline && state.Active.BaseURL != run.BaseURL
	})
	if recovered.RunID != run.RunID || recovered.QRRevision != run.QRRevision+1 || recovered.ActiveGuests != 0 {
		t.Fatalf("unexpected recovered state: run=%s revision=%d guests=%d", recovered.RunID, recovered.QRRevision, recovered.ActiveGuests)
	}
	exchange("GET", recovered.JoinURL, "", nil, 302)
	data, err := engine.active.store.List(context.Background(), storage.Identity{System: true, RunID: run.RunID, SessionID: "admin"}, "responses", storage.Filter{RunID: run.RunID})
	if err != nil || len(data.Records) != 1 || !json.Valid(data.Records[0].Data) || !strings.Contains(string(data.Records[0].Data), "before recovery") {
		t.Fatalf("the recovered run lost its response: %v", err)
	}
}

func waitForHost(t *testing.T, engine *Engine, matches func(State) bool) *ActiveHostInfo {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		state := engine.Snapshot()
		if matches(state) {
			return state.Active
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("host did not reach the expected recovery state")
	return nil
}

func TestLANRecoveryRebindsWithoutRestarting(t *testing.T) {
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
	p, err := im.Stage(filepath.Join("..", "..", "..", "examples", "event-survey"))
	if err != nil {
		t.Fatal(err)
	}
	if err := im.Commit(p, false); err != nil {
		t.Fatal(err)
	}
	e := New(paths, reg)
	initial, err := e.StartSite(t.Context(), "event-survey", ModeLAN, 0, "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	defer e.StopSite(context.Background())
	a := e.active
	if initial.AutoLAN || a.cancelWatch != nil {
		t.Fatal("explicit preview must never follow a network")
	}
	// Exercise the listener changes on two loopback aliases instead of a real NIC.
	cl := &http.Client{Transport: &http.Transport{}, Timeout: 3 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	defer cl.CloseIdleConnections()
	join := func(link string) {
		resp, err := cl.Get(link)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != 302 {
			t.Fatal(resp.StatusCode)
		}
	}
	join(initial.LocalJoinURL)
	e.refreshLAN(a, "127.0.0.2", 0)
	first := e.Status()
	if first.LocalOnly || first.QRRevision != 2 {
		t.Fatalf("could not bind first address")
	}
	join(first.JoinURL)
	if e.ActiveGuests() != 2 {
		t.Fatal("guest counts")
	}
	if _, err = e.SetFrozen(true); err != nil {
		t.Fatal(err)
	}
	e.refreshLAN(a, "", 0)
	lost := e.Snapshot()
	if lost.HostStatus != hostLANDown || lost.Active.JoinURL != "" || lost.Active.ActiveGuests != 1 {
		t.Fatal("failed to retire disconnected origin")
	}
	if _, err = e.RotateQR(); err == nil {
		t.Fatal("rotated while offline")
	}
	e.refreshLAN(a, "127.0.0.3", 0)
	next := e.Status()
	if next.QRRevision != 3 || next.RunID != initial.RunID || next.LocalURL != initial.LocalURL || !next.Frozen || next.LocalJoinURL == initial.LocalJoinURL || next.LocalOnly {
		t.Fatal("room or QR state lost")
	}
	join(next.JoinURL)
	e.refreshLAN(a, "127.0.0.3", 0)
	if e.Status().QRRevision != 3 {
		t.Fatal("unnecessary QR change")
	}
	if err = e.StopSite(t.Context()); err != nil {
		t.Fatal(err)
	}
	e.refreshLAN(a, "127.0.0.2", 0)
	if e.Status() != nil {
		t.Fatal("stopped room resurrected")
	}
}
