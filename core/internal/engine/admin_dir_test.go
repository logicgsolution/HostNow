package engine_test

import (
	"context"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"testing"
	"time"

	"hostnow/core/internal/config"
	"hostnow/core/internal/engine"
	"hostnow/core/internal/importer"
	"hostnow/core/internal/registry"
)

func TestAppAdminDir_IsolatedFromGuestServerAndServedOnAdminPort(t *testing.T) {
	ctx := context.Background()
	paths, err := config.NewPaths(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	reg, err := registry.Open(paths.RegistryDB())
	if err != nil {
		t.Fatal(err)
	}
	defer reg.Close()

	pkg := buildTestZip(t, map[string]string{
		"manifest.json": `{
			"id": "queue-board",
			"name": "Queue Board",
			"version": "1.0.0",
			"type": "event",
			"realtime": {
				"enabled": true,
				"admin": {
					"entry": "admin/index.html",
					"broadcast_events": ["call_next"]
				}
			},
			"collections": {
				"queue_state": {
					"scope": "host_only",
					"admin_can_read": true,
					"admin_can_write": true
				}
			}
		}`,
		"public/index.html": "<h1>Guest Queue View</h1>",
		"admin/index.html":  "<h1>Secret App Admin Console</h1>",
	})

	im := importer.New(paths, reg)
	prev, err := im.Stage(pkg)
	if err != nil {
		t.Fatalf("Stage failed: %v", err)
	}
	eng := engine.New(paths, reg)
	if err := eng.InstallSite(ctx, im, prev, false); err != nil {
		t.Fatalf("InstallSite failed: %v", err)
	}

	info, err := eng.StartSite(ctx, "queue-board", engine.ModeLAN, 0, "127.0.0.1")
	if err != nil {
		t.Fatalf("StartSite failed: %v", err)
	}
	defer func() {
		shutCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = eng.StopSite(shutCtx)
	}()

	// 1. Guest joins and can read public/index.html, but CANNOT access /admin/index.html
	jar, _ := cookiejar.New(nil)
	guestClient := &http.Client{Jar: jar}
	resp, err := guestClient.Get(info.LocalJoinURL)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), "Guest Queue View") {
		t.Fatalf("expected guest view 200, got %d %q", resp.StatusCode, string(body))
	}

	respAdminOnGuest, err := guestClient.Get(info.LocalURL + "/admin/index.html")
	if err != nil {
		t.Fatal(err)
	}
	respAdminOnGuest.Body.Close()
	if respAdminOnGuest.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 when guest requests /admin/index.html on guest server, got %d", respAdminOnGuest.StatusCode)
	}

	// 2. Host opens App Admin -> served from isolated admin/ directory on separate localhost port
	launchURL, err := eng.OpenGameMaster(info.RunID, "7070")
	if err != nil {
		t.Fatalf("OpenGameMaster failed: %v", err)
	}
	parsed, err := url.Parse(launchURL)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(parsed.Fragment, "hostnow-gm=") {
		t.Fatalf("expected scoped capability in fragment, got %q", parsed.Fragment)
	}
	parsed.Fragment = ""
	adminResp, err := http.Get(parsed.String())
	if err != nil {
		t.Fatal(err)
	}
	adminBody, _ := io.ReadAll(adminResp.Body)
	adminResp.Body.Close()
	if adminResp.StatusCode != http.StatusOK || !strings.Contains(string(adminBody), "Secret App Admin Console") {
		t.Fatalf("expected isolated App Admin page 200, got %d %q", adminResp.StatusCode, string(adminBody))
	}
}
