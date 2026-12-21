package adminui_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"hostnow/core/internal/adminui"
	"hostnow/core/internal/config"
	"hostnow/core/internal/registry"
)

func TestDashboardLanguagePersistsAcrossServers(t *testing.T) {
	paths, err := config.NewPaths(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Timeout: 5 * time.Second}
	withDashboard := func(expected string, check func(*adminui.Server)) {
		reg, err := registry.Open(paths.RegistryDB())
		if err != nil {
			t.Fatal(err)
		}
		defer reg.Close()
		admin, err := adminui.NewServer(paths, reg, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		admin.Start()
		defer func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := admin.Shutdown(ctx); err != nil {
				t.Error(err)
			}
		}()
		expectStatus(t, exchange(client, http.MethodGet, admin.URL(), "", nil), http.StatusForbidden)
		page := expectStatus(t, exchange(client, http.MethodGet, admin.URL(), "", map[string]string{"X-HostNow-Launch-Key": admin.LaunchKey()}), http.StatusOK)
		if !strings.Contains(string(page.body), `window.__HOSTNOW_LANGUAGE__ = "`+expected+`"`) {
			t.Fatalf("expected the dashboard to start in %s", expected)
		}
		first := "true"
		if expected == "th" {
			first = "false"
		}
		if !strings.Contains(string(page.body), "window.hostNowFirstLaunch = "+first+";") {
			t.Fatal("unexpected introduction state", first)
		}
		check(admin)
	}
	withDashboard("en", func(admin *adminui.Server) {
		intro := admin.URL() + "/api/admin/introduction"
		expectStatus(t, exchange(client, http.MethodPut, intro, "", nil), http.StatusForbidden)
		for range 2 {
			expectStatus(t, exchange(client, http.MethodPut, intro, "", map[string]string{adminui.HeaderSystemToken: admin.SystemToken()}), http.StatusNoContent)
		}
		url := admin.URL() + "/api/admin/language"
		expectStatus(t, exchange(client, http.MethodPut, url, `{"language":"th"}`, nil), http.StatusForbidden)
		headers := map[string]string{adminui.HeaderSystemToken: admin.SystemToken()}
		expectStatus(t, exchange(client, http.MethodPut, url, `{"language":"fr"}`, headers), http.StatusBadRequest)
		expectStatus(t, exchange(client, http.MethodPut, url, `{"language":"th"}`, headers), http.StatusOK)
	})
	withDashboard("th", func(*adminui.Server) {})
}
