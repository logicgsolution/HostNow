package adminui_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/google/uuid"

	"hostnow/core/internal/adminui"
	"hostnow/core/internal/config"
	"hostnow/core/internal/engine"
	"hostnow/core/internal/importer"
	"hostnow/core/internal/manifest"
	"hostnow/core/internal/registry"
	"hostnow/core/internal/storage"
)

func TestInstalledConfigKeepsPackageAndData(t *testing.T) {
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
	initial, err := im.Stage(filepath.Join("..", "..", "..", "examples", "event-survey"))
	if err != nil {
		t.Fatal(err)
	}
	if err := im.Commit(initial, false); err != nil {
		t.Fatal(err)
	}
	const siteID = "event-survey"
	entry := filepath.Join(paths.SitePublicDir(siteID), "index.html")
	before, err := os.ReadFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	data, err := storage.Open(t.Context(), paths, initial.Manifest)
	if err != nil {
		t.Fatal(err)
	}
	guest := storage.Identity{RunID: uuid.NewString(), SessionID: uuid.NewString()}
	if err := data.BeginRun(t.Context(), guest.RunID); err != nil {
		_ = data.Close()
		t.Fatal(err)
	}
	receipt, err := data.Write(t.Context(), guest, "responses", storage.Mutation{
		Operation: storage.Insert, Key: uuid.NewString(), Payload: []byte(`{"rating":5,"comment":"pilot"}`),
	})
	closeErr := data.Close()
	if err != nil || closeErr != nil {
		t.Fatalf("write initial response: %v / %v", err, closeErr)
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
	client := &http.Client{Timeout: 5 * time.Second}
	url := admin.URL() + "/api/admin"
	path := url + "/sites/" + siteID + "/config"
	token := map[string]string{adminui.HeaderSystemToken: admin.SystemToken()}
	expectStatus(t, exchange(client, "GET", path, "", nil), http.StatusForbidden)
	var snapshot importer.SiteConfig
	res := expectStatus(t, exchange(client, "GET", path, "", token), http.StatusOK)
	readJSON(t, res, &snapshot)
	if snapshot.Revision == "" || res.header.Get("ETag") != snapshot.Revision || snapshot.Manifest.ID != siteID {
		t.Fatal("installed configuration did not include the matching revision and manifest")
	}

	stage := func(body string, code int) response {
		t.Helper()
		return expectStatus(t, exchange(client, "POST", path+"/preview", body, map[string]string{
			adminui.HeaderSystemToken: admin.SystemToken(),
			"If-Match":                snapshot.Revision,
		}), code)
	}
	expectStatus(t, exchange(client, "POST", path+"/preview", `{}`, nil), http.StatusForbidden)
	stage(`{"id":"another-site","name":"Invalid edit"}`, http.StatusBadRequest)
	stage(`{"id":"event-survey","collections":{"responses":{"scope":"unknown"}}}`, http.StatusBadRequest)
	stage(`{"id":"event-survey","collections":{"responses":{"scope":"append_only","schema":{"type":"invalid"}}}}`, http.StatusBadRequest)
	newM := snapshot.Manifest
	newM.Name = "Survey with new settings"
	newM.Limits.MaxSessions = manifest.HardMaxSessions + 1
	policy := newM.Collections["responses"]
	policy.Scope = manifest.ScopeHostOnly
	newM.Collections["responses"] = policy
	body, err := json.Marshal(newM)
	if err != nil {
		t.Fatal(err)
	}
	var preview struct {
		ID       string                          `json:"preview_id"`
		Only     bool                            `json:"config_only"`
		Manifest *manifest.Manifest              `json:"manifest"`
		Warnings []manifest.ScopeWideningWarning `json:"scope_widening_warnings"`
	}
	previewResponse := stage(string(body), http.StatusOK)
	readJSON(t, previewResponse, &preview)
	if !preview.Only || len(preview.Warnings) != 1 || preview.Manifest.Limits.MaxSessions != manifest.HardMaxSessions {
		t.Fatalf("unexpected config review: %+v", preview)
	}
	var second struct {
		ID string `json:"preview_id"`
	}
	readJSON(t, stage(string(body), http.StatusOK), &second)
	commit := func(id string, agree bool, code int) {
		t.Helper()
		request := `{"preview_id":` + strconv.Quote(id) + `,"acknowledge_scope_widening":` + strconv.FormatBool(agree) + "}"
		expectStatus(t, exchange(client, "POST", url+"/import/commit", request, token), code)
	}
	commit(preview.ID, false, http.StatusConflict)
	commit(preview.ID, true, http.StatusOK)
	commit(second.ID, true, http.StatusConflict)
	stage(string(body), http.StatusConflict)

	var updated importer.SiteConfig
	readJSON(t, expectStatus(t, exchange(client, "GET", path, "", token), http.StatusOK), &updated)
	if updated.Revision == snapshot.Revision || updated.Manifest.Name != newM.Name {
		t.Fatal("installed config had the wrong revision or name")
	}
	if after, err := os.ReadFile(entry); err != nil || !bytes.Equal(before, after) {
		t.Fatalf("web entry changed during config update: %v", err)
	}
	data, err = storage.Open(t.Context(), paths, updated.Manifest)
	if err != nil {
		t.Fatal(err)
	}
	defer data.Close()
	page, err := data.List(t.Context(), guest, "responses", storage.Filter{})
	if err != nil || len(page.Records) != 1 || page.Records[0].ID != receipt.RecordID {
		t.Fatalf("saved response missing after config update: %+v (%v)", page, err)
	}
}
