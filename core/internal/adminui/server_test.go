package adminui_test

import (
	"bytes"
	"context"
	"encoding/json"
	"image/png"
	"net/http"
	"net/url"
	"path/filepath"
	"testing"
	"time"

	"hostnow/core/internal/adminui"
	"hostnow/core/internal/config"
	"hostnow/core/internal/engine"
	"hostnow/core/internal/importer"
	"hostnow/core/internal/registry"
)

func TestAdminUI_TokenGuardAndLifecycleAPI(t *testing.T) {
	paths, err := config.NewPaths(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	reg, err := registry.Open(paths.RegistryDB())
	if err != nil {
		t.Fatal(err)
	}
	defer reg.Close()

	// Import sample site
	im := importer.New(paths, reg)
	prev, err := im.Stage(filepath.Join("..", "..", "..", "examples", "hello-site"))
	if err != nil {
		t.Fatal(err)
	}
	if err := im.Commit(prev, false); err != nil {
		t.Fatal(err)
	}

	eng := engine.New(paths, reg)
	srv, err := adminui.NewServer(paths, reg, eng, 0)
	if err != nil {
		t.Fatal(err)
	}
	srv.Start()
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = eng.StopSite(ctx)
		_ = srv.Shutdown(ctx)
	}()

	// 1. DNS Rebinding protection: non-loopback Host header must return 403
	reqRebind, _ := http.NewRequest(http.MethodGet, srv.URL()+"/", nil)
	reqRebind.Host = "evil.example.com:7070"
	resRebind, err := http.DefaultClient.Do(reqRebind)
	if err != nil {
		t.Fatal(err)
	}
	resRebind.Body.Close()
	if resRebind.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 on DNS rebinding Host header, got %d", resRebind.StatusCode)
	}

	// 2. Admin API without System Control Token must return 403
	resNoTok, err := http.Get(srv.URL() + "/api/admin/state")
	if err != nil {
		t.Fatal(err)
	}
	resNoTok.Body.Close()
	if resNoTok.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 without system token, got %d", resNoTok.StatusCode)
	}

	for _, route := range []struct{ method, path string }{
		{"GET", "state?view=summary"}, {"GET", "brand/smart-cafe"}, {"PUT", "brand/smart-cafe"}, {"DELETE", "brand/smart-cafe"},
		{"PUT", "pin/smart-cafe"}, {"POST", "shortcut/smart-cafe"},
		{"GET", "backup/smart-cafe"}, {"POST", "backup/smart-cafe"},
		{"PUT", "backup/smart-cafe"}, {"DELETE", "backup/smart-cafe/1"},
		{"POST", "backup/smart-cafe/1/restore"}, {"POST", "recovery/dismiss"},
	} {
		req, err := http.NewRequest(route.method, srv.URL()+"/api/admin/"+route.path, nil)
		if err != nil {
			t.Fatal(err)
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != http.StatusForbidden {
			t.Fatalf("%s %s must require a token, got %d", route.method, route.path, res.StatusCode)
		}
	}
	// 2. Start site via Admin API with valid System Control Token
	reqStart, _ := http.NewRequest(http.MethodPost, srv.URL()+"/api/admin/start",
		bytes.NewBufferString(`{"site_id":"smart-cafe","mode":"lan"}`))
	reqStart.Header.Set(adminui.HeaderSystemToken, srv.SystemToken())
	reqStart.Header.Set("Content-Type", "application/json")
	resStart, err := http.DefaultClient.Do(reqStart)
	if err != nil {
		t.Fatal(err)
	}
	var startBody map[string]any
	_ = json.NewDecoder(resStart.Body).Decode(&startBody)
	resStart.Body.Close()
	if resStart.StatusCode != http.StatusOK || startBody["site_id"] != "smart-cafe" {
		t.Fatalf("unexpected start response: code=%d body=%+v", resStart.StatusCode, startBody)
	}

	for _, view := range []string{"?view=summary", ""} {
		var state struct {
			engine.State
			Process *struct {
				RAM *uint64 `json:"ram_bytes"`
			} `json:"process"`
		}
		headers := map[string]string{adminui.HeaderSystemToken: srv.SystemToken()}
		readJSON(t, expectStatus(t, exchange(&http.Client{Timeout: 5 * time.Second}, http.MethodGet, srv.URL()+"/api/admin/state"+view, "", headers), http.StatusOK), &state)
		if state.Process == nil || state.Active == nil || state.Active.ReceivedBytes != 0 || state.Active.SentBytes != 0 {
			t.Fatal("control polling must not count as guest traffic")
		}
		if state.Active == nil || state.Active.RunID != startBody["run_id"] || (len(state.Logs) == 0) != (view != "") || (view != "" && state.Sessions != nil) {
			t.Fatal("unexpected dashboard detail level", view)
		}
	}

	// 3. QR PNG requires a token in the header and the current run/revision.
	const qrPath = "/api/admin/qr.png"
	legacy, err := http.Get(srv.URL() + qrPath + "?token=" + srv.SystemToken())
	if err != nil {
		t.Fatal(err)
	}
	legacy.Body.Close()
	if legacy.StatusCode != http.StatusForbidden {
		t.Fatalf("expected the old QR query form to be rejected, got %d", legacy.StatusCode)
	}
	reqQR, _ := http.NewRequest(http.MethodGet, srv.URL()+qrPath+"?run_id="+url.QueryEscape(startBody["run_id"].(string))+"&revision=1", nil)
	reqQR.Header.Set(adminui.HeaderSystemToken, srv.SystemToken())
	resQR, err := http.DefaultClient.Do(reqQR)
	if err != nil {
		t.Fatal(err)
	}
	_, decodeErr := png.Decode(resQR.Body)
	resQR.Body.Close()
	if resQR.StatusCode != http.StatusOK || resQR.Header.Get("Cache-Control") != "no-store" || decodeErr != nil {
		t.Fatalf("expected uncached PNG, got status %d and decode error %v", resQR.StatusCode, decodeErr)
	}

	// 4. Freeze & Stop
	reqFreeze, _ := http.NewRequest(http.MethodPost, srv.URL()+"/api/admin/freeze", bytes.NewBufferString(`{"frozen":true}`))
	reqFreeze.Header.Set(adminui.HeaderSystemToken, srv.SystemToken())
	resFreeze, err := http.DefaultClient.Do(reqFreeze)
	if err != nil || resFreeze.StatusCode != http.StatusOK {
		t.Fatalf("freeze failed: err=%v", err)
	}
	resFreeze.Body.Close()

	for body, want := range map[string]int{`{}`: 400, `{"run_id":"previous"}`: 409} {
		stale, _ := http.NewRequest(http.MethodPost, srv.URL()+"/api/admin/stop", bytes.NewBufferString(body))
		stale.Header.Set(adminui.HeaderSystemToken, srv.SystemToken())
		response, err := http.DefaultClient.Do(stale)
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		if response.StatusCode != want || eng.Status() == nil {
			t.Fatal("unguarded stop", response.StatusCode)
		}
	}
	stopBody, _ := json.Marshal(map[string]any{"run_id": startBody["run_id"]})
	reqStop, _ := http.NewRequest(http.MethodPost, srv.URL()+"/api/admin/stop", bytes.NewReader(stopBody))
	reqStop.Header.Set(adminui.HeaderSystemToken, srv.SystemToken())
	resStop, err := http.DefaultClient.Do(reqStop)
	if err != nil || resStop.StatusCode != http.StatusOK {
		t.Fatalf("stop failed: err=%v", err)
	}
	resStop.Body.Close()
}
