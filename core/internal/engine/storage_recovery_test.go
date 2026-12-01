package engine_test

import (
	"archive/zip"
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	"hostnow/core/internal/config"
	"hostnow/core/internal/engine"
	"hostnow/core/internal/importer"
	"hostnow/core/internal/manifest"
	"hostnow/core/internal/registry"
	"hostnow/core/internal/storage"
)

func buildTestZip(t *testing.T, files map[string]string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "site.zip")
	f, err := os.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	for name, body := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()
	return p
}

func TestWithSiteStore_AllowsNeedsRecoveryExportAndClearWidenedOnUpdate(t *testing.T) {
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
	im := importer.New(paths, reg)
	eng := engine.New(paths, reg)

	// 1. Install survey v1 with append_only responses
	v1 := buildTestZip(t, map[string]string{
		"index.html": "<h1>v1</h1>",
		"manifest.json": `{
			"id":"rescue-survey","name":"Rescue Survey","version":"1.0.0",
			"collections":{"responses":{"scope":"append_only"}}
		}`,
	})
	prev1, err := im.Stage(v1)
	if err != nil {
		t.Fatal(err)
	}
	if err := eng.InstallSite(ctx, im, prev1, false); err != nil {
		t.Fatal(err)
	}

	// Write a survey response into store.db
	m1, err := manifest.LoadFile(paths.SiteManifest("rescue-survey"))
	if err != nil {
		t.Fatal(err)
	}
	st, err := storage.Open(ctx, paths, m1)
	if err != nil {
		t.Fatal(err)
	}
	_, err = st.Write(ctx, storage.Identity{RunID: "run_1", SessionID: "sess_1"}, "responses", storage.Mutation{
		Operation: storage.Insert, Key: "11111111-1111-4111-8111-111111111111",
		Payload: []byte(`{"rating":5,"note":"keep me"}`),
	})
	_ = st.Close()
	if err != nil {
		t.Fatalf("seed response: %v", err)
	}

	// 2. Mark site as needs_recovery and verify WithSiteStore still exports preserved store.db
	if err := reg.MarkNeedsRecovery("rescue-survey"); err != nil {
		t.Fatal(err)
	}
	var exported bytes.Buffer
	err = eng.WithSiteStore(ctx, "rescue-survey", func(data *storage.Store, _ string) error {
		return data.Export(ctx, &exported, "responses", "", "json")
	})
	if err != nil {
		t.Fatalf("WithSiteStore on needs_recovery failed: %v", err)
	}
	if !bytes.Contains(exported.Bytes(), []byte("keep me")) {
		t.Fatalf("expected exported JSON to contain preserved record, got: %s", exported.String())
	}

	// 3. Restore to ready, then Safe Update widening responses -> room_shared with clearWidened=true
	if err := reg.MarkReady("rescue-survey", "Rescue Survey", "1.0.0"); err != nil {
		t.Fatal(err)
	}
	v2 := buildTestZip(t, map[string]string{
		"index.html": "<h1>v2</h1>",
		"manifest.json": `{
			"id":"rescue-survey","name":"Rescue Survey","version":"2.0.0",
			"collections":{"responses":{"scope":"room_shared"}}
		}`,
	})
	prev2, err := im.Stage(v2)
	if err != nil {
		t.Fatal(err)
	}
	if len(prev2.ScopeWideningWarnings) != 1 {
		t.Fatalf("expected 1 scope widening warning, got %d", len(prev2.ScopeWideningWarnings))
	}
	if err := eng.InstallSite(ctx, im, prev2, true, true); err != nil {
		t.Fatalf("InstallSite with clearWidened=true failed: %v", err)
	}

	// Remove unused encoding/json import
	err = eng.WithSiteStore(ctx, "rescue-survey", func(data *storage.Store, _ string) error {
		page, lerr := data.List(ctx, storage.Identity{System: true, RunID: "run_1", SessionID: "system"}, "responses", storage.Filter{Limit: 10})
		if lerr != nil {
			return lerr
		}
		if len(page.Records) != 0 {
			t.Fatalf("expected widened collection to be cleared, found %d items", len(page.Records))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
