package adminui_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"hostnow/core/internal/adminui"
	"hostnow/core/internal/config"
	"hostnow/core/internal/engine"
	"hostnow/core/internal/importer"
	"hostnow/core/internal/registry"
	"hostnow/core/internal/storage"
)

type response struct {
	status int
	body   []byte
	header http.Header
	err    error
}

func exchange(client *http.Client, method, url, body string, headers map[string]string) response {
	req, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		return response{err: err}
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for name, value := range headers {
		req.Header.Set(name, value)
	}
	res, err := client.Do(req)
	if err != nil {
		return response{err: err}
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	return response{status: res.StatusCode, body: data, header: res.Header, err: err}
}

func expectStatus(t *testing.T, res response, want int) response {
	t.Helper()
	if res.err != nil || res.status != want {
		t.Fatalf("expected HTTP %d, got %d %s, %v", want, res.status, res.body, res.err)
	}
	return res
}

func readJSON(t *testing.T, res response, dest any) {
	t.Helper()
	if err := json.Unmarshal(res.body, dest); err != nil {
		t.Fatalf("invalid JSON %s: %v", res.body, err)
	}
}

func TestPhase2SurveyThroughGuestAndControlAPI(t *testing.T) {
	paths, err := config.NewPaths(filepath.Join(t.TempDir(), "Phase 2 #survey%"))
	if err != nil {
		t.Fatal(err)
	}
	reg, err := registry.Open(paths.RegistryDB())
	if err != nil {
		t.Fatal(err)
	}
	defer reg.Close()
	im := importer.New(paths, reg)
	sample := filepath.Join("..", "..", "..", "examples", "event-survey")
	preview, err := im.Stage(sample)
	if err != nil {
		t.Fatal(err)
	}
	if err := im.Commit(preview, false); err != nil {
		t.Fatal(err)
	}
	eng := engine.New(paths, reg)
	admin, err := adminui.NewServer(paths, reg, eng, 0)
	if err != nil {
		t.Fatal(err)
	}
	admin.Start()
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := eng.StopSite(ctx); err != nil {
			t.Error(err)
		}
		if err := admin.Shutdown(ctx); err != nil {
			t.Error(err)
		}
	}()

	hostClient := &http.Client{Timeout: 10 * time.Second}
	adminHeaders := map[string]string{adminui.HeaderSystemToken: admin.SystemToken()}
	host := func(method, path, body string) response {
		return exchange(hostClient, method, admin.URL()+"/api/admin"+path, body, adminHeaders)
	}
	const collection = "/data/event-survey/responses"
	expectStatus(t, exchange(hostClient, "GET", admin.URL()+"/api/admin"+collection+"/export?format=json", "", nil), 403)
	start := func() engine.ActiveHostInfo {
		var info engine.ActiveHostInfo
		readJSON(t, expectStatus(t, host("POST", "/start", `{"site_id":"event-survey","mode":"lan","lan_ip":"127.0.0.1"}`), 200), &info)
		if !info.HasStore || info.RunID == "" {
			t.Fatalf("survey did not start with a store: %+v", info)
		}
		return info
	}
	run := start()
	postURL := run.LocalURL + storage.GuestPath + "responses"
	expectStatus(t, exchange(hostClient, "GET", postURL, "", nil), 403)

	join := func(info engine.ActiveHostInfo) (*http.Client, string) {
		t.Helper()
		jar, err := cookiejar.New(nil)
		if err != nil {
			t.Fatal(err)
		}
		client := &http.Client{Timeout: 10 * time.Second, Jar: jar}
		opened := expectStatus(t, exchange(client, "GET", info.LocalJoinURL, "", nil), 200)
		if !strings.Contains(string(opened.body), "Event Feedback Survey") || !strings.Contains(string(opened.body), `<html lang="en">`) {
			t.Fatal("the survey page was not served in English by default")
		}
		var session struct {
			Token string `json:"csrf_token"`
		}
		readJSON(t, expectStatus(t, exchange(client, "GET", info.LocalURL+"/_hostnow/api/session", "", nil), 200), &session)
		if session.Token == "" {
			t.Fatal("guest did not receive its CSRF token")
		}
		return client, session.Token
	}
	alice, aliceCSRF := join(run)
	bob, bobCSRF := join(run)
	cara, caraCSRF := join(run)
	submit := func(client *http.Client, csrf, key, payload string) response {
		return exchange(client, "POST", postURL, payload, map[string]string{"X-HostNow-CSRF": csrf, storage.HeaderIdempotency: key})
	}
	originalKey := uuid.NewString()
	const original = `{"rating":5,"comment":"=1+1"}`
	expectStatus(t, submit(alice, "", originalKey, original), 403)
	expectStatus(t, submit(alice, aliceCSRF, originalKey, `{"rating":7,"comment":""}`), 400)
	expectStatus(t, submit(alice, aliceCSRF, originalKey, strings.Repeat(" ", 33<<10)), 413)
	var first storage.WriteResult
	readJSON(t, expectStatus(t, submit(alice, aliceCSRF, originalKey, original), 201), &first)
	expectStatus(t, exchange(alice, "GET", postURL, "", nil), 403)

	expectStatus(t, host("POST", "/freeze", `{"frozen":true}`), 200)
	var replay storage.WriteResult
	readJSON(t, expectStatus(t, submit(alice, aliceCSRF, originalKey, `{ "comment":"=1+1", "rating":5 }`), 200), &replay)
	if !replay.Replayed || replay.RecordID != first.RecordID {
		t.Fatalf("replay lost the first record ID: %+v, want %+v", replay, first)
	}
	expectStatus(t, submit(alice, aliceCSRF, originalKey, `{"rating":4,"comment":""}`), 409)
	bobKey := uuid.NewString()
	expectStatus(t, submit(bob, bobCSRF, bobKey, `{"rating":4,"comment":""}`), 423)
	exported := expectStatus(t, host("GET", collection+"/export?format=csv&run=latest", ""), 200)
	if !strings.Contains(string(exported.body), "'=1+1") || !strings.Contains(exported.header.Get("Content-Disposition"), "attachment") {
		t.Fatalf("expected a sanitized downloadable CSV: %s", exported.body)
	}

	expectStatus(t, host("POST", "/freeze", `{"frozen":false}`), 200)
	twoGuests := make(chan response, 2)
	go func() { twoGuests <- submit(bob, bobCSRF, bobKey, `{"rating":4,"comment":""}`) }()
	go func() { twoGuests <- submit(cara, caraCSRF, uuid.NewString(), `{"rating":3,"comment":""}`) }()
	expectStatus(t, <-twoGuests, 201)
	expectStatus(t, <-twoGuests, 201)
	expectStatus(t, submit(alice, aliceCSRF, uuid.NewString(), original), 429)
	expectStatus(t, host("POST", "/stop", `{"run_id":"`+run.RunID+`"}`), 200)

	verifyExport := func(scope string, count int) {
		t.Helper()
		var records []storage.Record
		readJSON(t, expectStatus(t, host("GET", collection+"/export?format=json&run="+scope, ""), 200), &records)
		if len(records) != count {
			t.Fatalf("wanted %d %s records, got %d", count, scope, len(records))
		}
	}
	verifyExport("all", 3)
	newRun := start()
	if newRun.RunID == run.RunID {
		t.Fatal("restarting should create a fresh run")
	}
	verifyExport("latest", 0)
	verifyExport("all", 3)
	expectStatus(t, host("POST", collection+"/clear?run=latest&expected_run_id="+run.RunID, ""), 409)
	verifyExport("all", 3)
	expectStatus(t, host("POST", "/stop", `{"run_id":"`+newRun.RunID+`"}`), 200)
	var metadata struct {
		Collections []storage.Collection `json:"collections"`
	}
	readJSON(t, expectStatus(t, host("GET", "/data/event-survey", ""), 200), &metadata)
	if len(metadata.Collections) != 1 || !metadata.Collections[0].Exportable {
		t.Fatalf("unexpected survey catalog: %+v", metadata)
	}
}
