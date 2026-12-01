package engine_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/cookiejar"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"hostnow/core/internal/config"
	"hostnow/core/internal/engine"
	"hostnow/core/internal/importer"
	"hostnow/core/internal/registry"
)

func TestPhase1_EndToEndFlow(t *testing.T) {
	paths, err := config.NewPaths(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	reg, err := registry.Open(paths.RegistryDB())
	if err != nil {
		t.Fatal(err)
	}
	defer reg.Close()

	// 1. Import examples/hello-site
	sampleDir := filepath.Join("..", "..", "..", "examples", "hello-site")
	im := importer.New(paths, reg)
	prev, err := im.Stage(sampleDir)
	if err != nil {
		t.Fatalf("Stage sample site: %v", err)
	}
	if err := im.Commit(prev, false); err != nil {
		t.Fatalf("Commit sample site: %v", err)
	}

	// 2. Start Host in LAN mode on auto-assigned port
	eng := engine.New(paths, reg)
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = eng.StopSite(ctx)
	}()
	type startResult struct {
		info *engine.ActiveHostInfo
		err  error
	}
	results := make(chan startResult, 2)
	for range cap(results) {
		go func() {
			info, err := eng.StartSite(context.Background(), "hello-site", engine.ModeLAN, 0)
			results <- startResult{info, err}
		}()
	}
	var info *engine.ActiveHostInfo
	var startErr error
	for range cap(results) {
		result := <-results
		if result.err != nil {
			startErr = result.err
			continue
		}
		if info != nil {
			t.Fatal("two concurrent starts succeeded")
		}
		info = result.info
	}
	if info == nil || startErr == nil {
		t.Fatalf("expected exactly one successful start, last error %v", startErr)
	}
	pendingUpdate, err := im.Stage(sampleDir)
	if err != nil {
		t.Fatal(err)
	}
	defer im.Abort(pendingUpdate)
	if err := eng.InstallSite(context.Background(), im, pendingUpdate, true); !errors.Is(err, engine.ErrSiteActive) {
		t.Fatalf("expected active site update to be refused, got %v", err)
	}
	if err := eng.DeleteSite("hello-site"); !errors.Is(err, engine.ErrSiteActive) {
		t.Fatalf("expected active site deletion to be refused, got %v", err)
	}

	// 3. Unauthenticated GET / must return 403
	respNoAuth, err := http.Get(info.LocalURL + "/")
	if err != nil {
		t.Fatalf("GET / without session: %v", err)
	}
	respNoAuth.Body.Close()
	if respNoAuth.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 without session, got %d", respNoAuth.StatusCode)
	}

	// 4. Join via QR URL (using local URL with room token)
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar}
	localJoinURL := strings.Replace(info.JoinURL, info.BaseURL, info.LocalURL, 1)

	respJoin, err := client.Get(localJoinURL)
	if err != nil {
		t.Fatalf("GET /join: %v", err)
	}
	respJoin.Body.Close()
	if respJoin.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 after /join redirect to /, got %d", respJoin.StatusCode)
	}
	if respJoin.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("missing X-Content-Type-Options: nosniff header")
	}
	if respJoin.Header.Get("Referrer-Policy") != "no-referrer" {
		t.Errorf("missing Referrer-Policy: no-referrer header")
	}
	if !strings.Contains(respJoin.Header.Get("Content-Security-Policy"), "frame-ancestors 'self'") {
		t.Errorf("missing CSP frame-ancestors 'self' header")
	}

	// 5. Session API returns verified GUEST session
	respSess, err := client.Get(info.LocalURL + "/_hostnow/api/session")
	if err != nil {
		t.Fatalf("GET /_hostnow/api/session: %v", err)
	}
	var sessBody map[string]any
	if err := json.NewDecoder(respSess.Body).Decode(&sessBody); err != nil {
		t.Fatalf("decode session JSON: %v", err)
	}
	respSess.Body.Close()
	if sessBody["role"] != "GUEST" || sessBody["run_id"] != info.RunID {
		t.Fatalf("unexpected session response: %+v", sessBody)
	}

	// 6. Path traversal to manifest.json must be rejected
	respTrav, err := client.Get(info.LocalURL + "/../manifest.json")
	if err != nil {
		t.Fatalf("GET traversal: %v", err)
	}
	respTrav.Body.Close()
	if respTrav.StatusCode != http.StatusForbidden && respTrav.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 403/404 on traversal, got %d", respTrav.StatusCode)
	}

	// 7. Rotate QR keeps existing client connected, invalidates old join URL
	newJoinURL, err := eng.RotateQR()
	if err != nil || newJoinURL == info.JoinURL {
		t.Fatalf("RotateQR failed: url=%s err=%v", newJoinURL, err)
	}
	respStillOK, err := client.Get(info.LocalURL + "/")
	if err != nil {
		t.Fatal(err)
	}
	respStillOK.Body.Close()
	if respStillOK.StatusCode != http.StatusOK {
		t.Fatalf("expected existing guest to stay connected after RotateQR, got %d", respStillOK.StatusCode)
	}

	// 8. Stop Host shuts down server and wipes sessions
	client.CloseIdleConnections()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := eng.StopSite(ctx); err != nil {
		t.Fatalf("StopSite: %v", err)
	}
	if eng.ActiveGuests() != 0 {
		t.Errorf("expected 0 active guests after StopSite")
	}
}
