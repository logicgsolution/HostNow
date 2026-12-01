package importer_test

import (
	"archive/zip"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"

	"hostnow/core/internal/config"
	"hostnow/core/internal/importer"
	"hostnow/core/internal/registry"
	"hostnow/core/internal/storage"
)

func TestRestoredCollectionRequiresScopeConsent(t *testing.T) {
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
	stage := func(version, collections string) *importer.ImportPreview {
		t.Helper()
		packageFile := createZip(t, map[string]string{
			"index.html":    "<main>Survey</main>",
			"manifest.json": fmt.Sprintf(`{"id":"archive-test","name":"Archive","version":%q,"collections":%s}`, version, collections),
		}, nil)
		preview, err := im.Stage(packageFile)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { im.Abort(preview) })
		return preview
	}
	first := stage("1.0.0", `{"responses":{"scope":"append_only"}}`)
	if err := im.Commit(first, false); err != nil {
		t.Fatal(err)
	}
	db, err := storage.Open(t.Context(), paths, first.Manifest)
	if err != nil {
		t.Fatal(err)
	}
	_, writeErr := db.Write(t.Context(), storage.Identity{RunID: "old-run", SessionID: "guest"}, "responses",
		storage.Mutation{Operation: storage.Insert, Key: uuid.NewString(), Payload: []byte(`{"score":5}`)})
	if err := errors.Join(writeErr, db.Close()); err != nil {
		t.Fatal(err)
	}

	removed := stage("2.0.0", "{}")
	if err := im.Commit(removed, false); err != nil {
		t.Fatal(err)
	}
	db, err = storage.Open(t.Context(), paths, removed.Manifest)
	if err != nil {
		t.Fatal(err)
	}
	collections := db.Collections()
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	if len(collections) != 1 || !collections[0].Archived || !collections[0].Exportable {
		t.Fatalf("removed responses did not become an exportable archive: %+v", collections)
	}

	restored := stage("3.0.0", `{"responses":{"scope":"host_only"}}`)
	if len(restored.ScopeWideningWarnings) != 1 || restored.ScopeWideningWarnings[0].Collection != "responses" {
		t.Fatalf("restoring archived responses must warn about broadened guest access: %+v", restored.ScopeWideningWarnings)
	}
	if err := im.Commit(restored, false); !errors.Is(err, importer.ErrAcknowledgeScope) {
		t.Fatalf("expected update without acknowledgment to fail: %v", err)
	}
}

func createZip(t *testing.T, files map[string]string, symlinks []string) string {
	t.Helper()
	zipPath := filepath.Join(t.TempDir(), "pkg.zip")
	f, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	for name, content := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	for _, sym := range symlinks {
		hdr := &zip.FileHeader{Name: sym}
		hdr.SetMode(os.ModeSymlink | 0o777)
		w, err := zw.CreateHeader(hdr)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte("/etc/passwd"))
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()
	return zipPath
}

func TestSafeImport_AutoUnwrapAndSecurityGuards(t *testing.T) {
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

	// 1. Valid zip wrapped in 1 top-level folder -> auto-unwraps and installs cleanly
	validZip := createZip(t, map[string]string{
		"my-wrapped-site/index.html":    "<h1>Hello</h1>",
		"my-wrapped-site/manifest.json": `{"id":"demo-app","name":"Demo","version":"1.0.0"}`,
	}, nil)
	prev, err := im.Stage(validZip)
	if err != nil {
		t.Fatalf("Stage valid zip failed: %v", err)
	}
	if err := im.Commit(prev, false); err != nil {
		t.Fatalf("Commit valid zip failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(paths.SitePublicDir("demo-app"), "index.html")); err != nil {
		t.Fatalf("expected index.html installed: %v", err)
	}

	// 2. Zip Slip blocked
	slipZip := createZip(t, map[string]string{
		"../evil.txt": "pwn",
		"index.html":  "<h1>x</h1>",
	}, nil)
	if _, err := im.Stage(slipZip); err == nil || !strings.Contains(err.Error(), "traversal") {
		t.Errorf("expected zip slip rejection, got: %v", err)
	}

	// 3. Symlink blocked
	symZip := createZip(t, map[string]string{
		"index.html": "<h1>x</h1>",
	}, []string{"link.html"})
	if _, err := im.Stage(symZip); err == nil || !strings.Contains(err.Error(), "symlink") {
		t.Errorf("expected symlink rejection, got: %v", err)
	}

	// 4. Blocked executable extension (.exe)
	exeZip := createZip(t, map[string]string{
		"index.html":  "<h1>x</h1>",
		"payload.exe": "MZ...",
	}, nil)
	if _, err := im.Stage(exeZip); err == nil || !strings.Contains(err.Error(), "blocked file extension") {
		t.Errorf("expected .exe rejection, got: %v", err)
	}

	// 5. File count guard (> 1,000 files)
	tooMany := make(map[string]string, importer.MaxFileCount+2)
	tooMany["index.html"] = "<h1>x</h1>"
	for i := 0; i < importer.MaxFileCount+1; i++ {
		tooMany[fmt.Sprintf("assets/f_%04d.txt", i)] = "a"
	}
	manyZip := createZip(t, tooMany, nil)
	if _, err := im.Stage(manyZip); err == nil || !strings.Contains(err.Error(), "exceeds maximum") {
		t.Errorf("expected file count guard rejection, got: %v", err)
	}
}

func TestSafeUpdate_PreservesStoreDBAndDetectsScopeWidening(t *testing.T) {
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

	// Install v1 with append_only responses
	v1Zip := createZip(t, map[string]string{
		"index.html": "<h1>v1</h1>",
		"manifest.json": `{
			"id":"survey-1","name":"Survey","version":"1.0.0",
			"collections":{"responses":{"scope":"append_only"}}
		}`,
	}, nil)
	p1, err := im.Stage(v1Zip)
	if err != nil {
		t.Fatal(err)
	}
	if err := im.Commit(p1, false); err != nil {
		t.Fatal(err)
	}

	// Simulate existing data/store.db
	storePath := paths.SiteStoreDB("survey-1")
	if err := os.MkdirAll(filepath.Dir(storePath), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(storePath, []byte("survey-rows-v1"), 0o600); err != nil {
		t.Fatal(err)
	}

	// Update to v2 widening responses from append_only -> room_shared
	v2Zip := createZip(t, map[string]string{
		"index.html": "<h1>v2</h1>",
		"manifest.json": `{
			"id":"survey-1","name":"Survey","version":"2.0.0",
			"collections":{"responses":{"scope":"room_shared"}}
		}`,
	}, nil)
	p2, err := im.Stage(v2Zip)
	if err != nil {
		t.Fatal(err)
	}
	if !p2.IsUpdate {
		t.Fatalf("expected IsUpdate=true")
	}
	if len(p2.ScopeWideningWarnings) != 1 || p2.ScopeWideningWarnings[0].Collection != "responses" {
		t.Fatalf("expected ScopeWideningWarning for responses, got %+v", p2.ScopeWideningWarnings)
	}

	stale, err := im.Stage(v2Zip)
	if err != nil {
		t.Fatal(err)
	}
	defer im.Abort(stale)
	if err := im.Commit(p2, false); !errors.Is(err, importer.ErrAcknowledgeScope) {
		t.Fatalf("expected acknowledgement to be required, got %v", err)
	}
	if err := im.Commit(p2, true); err != nil {
		t.Fatalf("Safe Update commit failed: %v", err)
	}
	if err := im.Commit(stale, true); !errors.Is(err, importer.ErrPreviewStale) {
		t.Fatalf("expected stale preview to be rejected, got %v", err)
	}

	// Verify store.db was preserved intact and index.html updated to v2
	if data, err := os.ReadFile(storePath); err != nil || string(data) != "survey-rows-v1" {
		t.Fatalf("store.db was not preserved during Safe Update: %v", err)
	}
	if html, err := os.ReadFile(filepath.Join(paths.SitePublicDir("survey-1"), "index.html")); err != nil || string(html) != "<h1>v2</h1>" {
		t.Fatalf("expected updated index.html v2, got %q (err=%v)", string(html), err)
	}
}
