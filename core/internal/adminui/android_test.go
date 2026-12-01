package adminui_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"hostnow/core/internal/adminui"
	"hostnow/core/internal/config"
)

func TestAndroidDashboardRequiresAppKey(t *testing.T) {
	paths, err := config.NewPaths(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	admin, err := adminui.NewAndroidServer(paths, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	admin.Start()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := admin.Shutdown(ctx); err != nil {
			t.Error(err)
		}
	})
	client := &http.Client{Timeout: 5 * time.Second}
	appHeaders := map[string]string{"X-HostNow-App-Key": admin.AppKey()}
	denied := expectStatus(t, exchange(client, "GET", admin.URL(), "", nil), http.StatusForbidden)
	if strings.Contains(string(denied.body), admin.SystemToken()) {
		t.Fatal("unauthenticated dashboard response contains the system token")
	}
	allowed := expectStatus(t, exchange(client, "GET", admin.URL(), "", appHeaders), http.StatusOK)
	if !strings.Contains(string(allowed.body), `window.__HOSTNOW_APP_MODE__ = "android"`) ||
		!strings.Contains(string(allowed.body), admin.SystemToken()) ||
		!strings.Contains(allowed.header.Get("Content-Security-Policy"), "'nonce-") {
		t.Fatal("Android dashboard is missing its mode, token, or script nonce")
	}
	start := admin.URL() + "/api/admin/start"
	request := `{"site_id":"test","mode":"tunnel"}`
	expectStatus(t, exchange(client, "POST", start, request, appHeaders), http.StatusForbidden)
}
