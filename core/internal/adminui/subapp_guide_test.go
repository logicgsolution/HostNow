package adminui_test

import (
	"archive/zip"
	"bytes"
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"hostnow/core/internal/adminui"
	"hostnow/core/internal/config"
	"hostnow/core/internal/engine"
	"hostnow/core/internal/importer"
	"hostnow/core/internal/manifest"
	"hostnow/core/internal/registry"
)

func TestSubAppGuideManifestCanBeImported(t *testing.T) {
	paths, err := config.NewPaths(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	reg, err := registry.Open(paths.RegistryDB())
	if err != nil {
		t.Fatal(err)
	}
	defer reg.Close()
	admin, err := adminui.NewServer(paths, reg, engine.New(paths, reg), 0)
	if err != nil {
		t.Fatal(err)
	}
	admin.Start()
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := admin.Shutdown(ctx); err != nil {
			t.Error(err)
		}
	}()

	client := &http.Client{Timeout: 5 * time.Second}
	url := admin.URL() + "/api/admin/subapp-guide"
	expectStatus(t, exchange(client, http.MethodGet, url, "", nil), http.StatusForbidden)
	headers := map[string]string{adminui.HeaderSystemToken: admin.SystemToken()}
	var guide struct {
		PackageTree string `json:"package_tree"`
		Manifest    string `json:"manifest"`
		Prompt      string `json:"prompt"`
	}
	readJSON(t, expectStatus(t, exchange(client, http.MethodGet, url, "", headers), http.StatusOK), &guide)
	legacy := guide
	url = admin.URL() + "/api/admin/mini-app-guide"
	expectStatus(t, exchange(client, http.MethodGet, url, "", nil), http.StatusForbidden)
	readJSON(t, expectStatus(t, exchange(client, http.MethodGet, url, "", headers), http.StatusOK), &guide)
	if legacy != guide || !strings.Contains(guide.Prompt, "Mini App") {
		t.Fatal("both guide routes must serve the current Mini App format")
	}
	if !strings.Contains(guide.PackageTree, "public/") || !strings.Contains(guide.PackageTree, "index.html") ||
		!strings.Contains(guide.Prompt, "```text\n"+guide.PackageTree+"\n```") ||
		!strings.Contains(guide.Prompt, "```json\n"+guide.Manifest+"\n```") {
		t.Fatal("the copied prompt must include the displayed package tree and manifest")
	}

	for _, lang := range []string{"en", "th"} {
		var localized struct {
			Fields                  []struct{ Label, Hint string }
			Brief, Prompt, Manifest string
		}
		readJSON(t, expectStatus(t, exchange(client, http.MethodGet, url+"?lang="+lang, "", headers), http.StatusOK), &localized)
		if len(localized.Fields) != 4 || strings.Count(localized.Prompt, localized.Brief) != 1 {
			t.Fatalf("invalid editable brief for %s", lang)
		}
		for _, field := range localized.Fields {
			if field.Label == "" || field.Hint == "" || !strings.Contains(localized.Brief, field.Label+" — ["+field.Hint+"]") {
				t.Fatalf("missing fill-in field for %s", lang)
			}
		}
		for _, required := range []string{localized.Manifest, "/_hostnow/sdk.js", ".hnapp", "public/", "admin/"} {
			if !strings.Contains(localized.Prompt, required) {
				t.Errorf("missing %q in %s", required, lang)
			}
		}
	}

	var archive bytes.Buffer
	zw := zip.NewWriter(&archive)
	for name, content := range map[string]string{
		"manifest.json":     guide.Manifest,
		"public/index.html": "<h1>Survey</h1>",
	} {
		file, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := file.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	packagePath := filepath.Join(t.TempDir(), "my-event-survey.hnapp")
	if err := os.WriteFile(packagePath, archive.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}

	im := importer.New(paths, reg)
	preview, err := im.Stage(packagePath)
	if err != nil {
		t.Fatalf("guide example failed import validation: %v", err)
	}
	defer im.Abort(preview)
	responses := preview.Manifest.Collections["responses"]
	if preview.Manifest.ID != "my-event-survey" || responses.Scope != manifest.ScopeAppendOnly ||
		!responses.CanExport() || responses.MaxWritesPerSession != 1 {
		t.Fatalf("unexpected survey policy: %+v", responses)
	}
}
