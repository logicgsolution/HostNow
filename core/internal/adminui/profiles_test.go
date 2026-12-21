package adminui_test

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/png"
	"net/http"
	"net/http/cookiejar"
	"strings"
	"testing"
	"time"

	"hostnow/core/internal/adminui"
	"hostnow/core/internal/brand"
	"hostnow/core/internal/config"
	"hostnow/core/internal/engine"
	"hostnow/core/internal/registry"
	"hostnow/core/internal/starter"
)

func TestDashboardBrandAndSingleHost(t *testing.T) {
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
	if err = starter.Seed(paths, reg); err != nil {
		t.Fatal(err)
	}
	eng := engine.New(paths, reg)
	srv, err := adminui.NewServer(paths, reg, eng, 0)
	if err != nil {
		t.Fatal(err)
	}
	srv.Start()
	defer func() { _ = eng.StopSite(ctx); _ = srv.Shutdown(ctx) }()
	client := &http.Client{Timeout: 8 * time.Second}
	admin := func(method, path, body string, code int) response {
		t.Helper()
		return expectStatus(t, exchange(client, method, srv.URL()+"/api/admin/"+path, body,
			map[string]string{adminui.HeaderSystemToken: srv.SystemToken()}), code)
	}
	const route = "brand/smart-cafe"
	admin("PUT", "pin/smart-cafe", `{"pinned":true}`, 200)
	admin("PUT", "pin/smart-cafe", `{}`, 400)
	admin("PUT", "pin/unknown", `{"pinned":true}`, 404)
	admin("PUT", route, `{"accent":"red"}`, 400)
	var pngData bytes.Buffer
	if err = png.Encode(&pngData, image.NewNRGBA(image.Rect(0, 0, 8, 6))); err != nil {
		t.Fatal(err)
	}
	b := brand.Brand{Name: "บ้านสวน & Coffee", Message: "<b>test</b>", Button: "เลือกเมนู", Accent: "#eeae45", Layout: "banner", Welcome: true, Logo: pngData.Bytes(), Cover: pngData.Bytes()}
	body, _ := json.Marshal(b)
	admin("PUT", route, string(body), 200)
	var got brand.Brand
	readJSON(t, admin("GET", route, "", 200), &got)
	if got.Name != b.Name || len(got.Logo) == 0 || !bytes.HasPrefix(got.Cover, []byte{0xff, 0xd8}) {
		t.Fatal("brand or converted images missing")
	}
	if string(admin("GET", "brand/survey-studio", "", 200).body) != "null\n" {
		t.Fatal("brand leaked across apps")
	}
	info, err := eng.StartSite(ctx, "smart-cafe", "lan", 0, "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = eng.StartSite(ctx, "survey-studio", "lan", 0, "127.0.0.1"); err == nil {
		t.Fatal("second host started")
	}
	admin("DELETE", route, "", 409)
	admin("PUT", route, string(body), 409)
	poll := admin("GET", "state", "", 200)
	var state struct {
		Profiles map[string]registry.Profile `json:"profiles"`
	}
	readJSON(t, poll, &state)
	p := state.Profiles["smart-cafe"]
	if !p.Pinned || p.LANIP != "127.0.0.1" || p.Mode != "lan" || p.LastUsed == "" || p.Revision == "" || p.Name != b.Name || state.Profiles["survey-studio"].Pinned {
		t.Fatalf("profile mismatch %+v", p)
	}
	if bytes.Contains(poll.body, []byte(`"logo":`)) || bytes.Contains(poll.body, []byte(`"cover":`)) {
		t.Fatal("poll contained media")
	}
	for _, suffix := range []string{"", "/logo", "/cover"} {
		expectStatus(t, exchange(client, "GET", info.LocalURL+"/_hostnow/welcome"+suffix, "", nil), 403)
	}
	jar, _ := cookiejar.New(nil)
	guest := &http.Client{Jar: jar, Timeout: 8 * time.Second}
	page := string(expectStatus(t, exchange(guest, "GET", info.LocalJoinURL, "", nil), 200).body)
	for _, s := range []string{"บ้านสวน &amp; Coffee", "&lt;b&gt;test&lt;/b&gt;", "--accent:#eeae45", "--ink:#000000", `href="/"`} {
		if !strings.Contains(page, s) {
			t.Fatalf("welcome missing %q", s)
		}
	}
	for _, suffix := range []string{"logo", "cover"} {
		asset := expectStatus(t, exchange(guest, "GET", info.LocalURL+"/_hostnow/welcome/"+suffix, "", nil), 200)
		if !strings.Contains(asset.header.Get("Cache-Control"), "no-store") || !strings.HasPrefix(asset.header.Get("Content-Type"), "image/") {
			t.Fatal("wrong media headers")
		}
	}
	if err = eng.StopSite(ctx); err != nil {
		t.Fatal(err)
	}
	admin("DELETE", route, "", 200)
	if string(admin("GET", route, "", 200).body) != "null\n" {
		t.Fatal("reset failed")
	}
	admin("PUT", route, string(body), 200)
	if err = eng.DeleteSite("smart-cafe"); err != nil {
		t.Fatal(err)
	}
	if old, err := reg.Brand(ctx, "smart-cafe"); err != nil || old != nil {
		t.Fatal("deleted app kept its artwork")
	}
}
