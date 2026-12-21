package starter

import (
	"archive/zip"
	"bytes"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"hostnow/core/internal/config"
	"hostnow/core/internal/importer"
	"hostnow/core/internal/registry"
)

func TestOnlyFourBuiltInApps(t *testing.T) {
	want := []string{"live-presence", "moon-village", "smart-cafe", "survey-studio"}
	if got := slices.Sorted(maps.Keys(filenames)); !slices.Equal(got, want) {
		t.Fatalf("built-in IDs %v", got)
	}
	entries, err := packages.ReadDir("assets")
	if err != nil || len(entries) != len(want) {
		t.Fatalf("embedded assets %v: %v", entries, err)
	}
	for _, id := range []string{"event-survey", "party-quiz-battle"} {
		if _, err := Stage(nil, nil, id); err == nil {
			t.Fatalf("%s should be unavailable", id)
		}
	}
}

func TestBundledStartersMatchSources(t *testing.T) {
	for _, name := range filenames {
		embedded, err := packages.ReadFile("assets/" + name)
		if err != nil {
			t.Fatal(err)
		}
		root := filepath.Join("..", "..", "..", "examples")
		zipFile, err := os.ReadFile(filepath.Join(root, name))
		if err != nil || !bytes.Equal(embedded, zipFile) {
			t.Fatalf("stale package %s, run scripts/package-examples.ps1", name)
		}
		r, err := zip.NewReader(bytes.NewReader(embedded), int64(len(embedded)))
		if err != nil {
			t.Fatal(err)
		}
		dir := name[:len(name)-len(".zip")]
		if dir == "hostnow-demo" {
			dir = "hello-site"
		}
		source := os.DirFS(filepath.Join(root, dir))
		seen := make(map[string]bool)
		for _, f := range r.File {
			if f.FileInfo().IsDir() {
				continue
			}
			if seen[f.Name] {
				t.Fatalf("duplicate entry in %s: %s", name, f.Name)
			}
			seen[f.Name] = true
			file, err := f.Open()
			if err != nil {
				t.Fatal(err)
			}
			got, err := io.ReadAll(file)
			file.Close()
			if err != nil {
				t.Fatal(err)
			}
			want, err := fs.ReadFile(source, f.Name)
			switch strings.ToLower(filepath.Ext(f.Name)) {
			case ".js", ".css", ".html", ".json", ".svg":
				// Windows checkouts may use CRLF while the ZIP uses LF or vice versa.
				got = bytes.ReplaceAll(got, []byte("\r\n"), []byte("\n"))
				want = bytes.ReplaceAll(want, []byte("\r\n"), []byte("\n"))
			}
			if err != nil || !bytes.Equal(got, want) {
				t.Errorf("repackage %s (%s)", name, f.Name)
			}
		}
		if err := fs.WalkDir(source, ".", func(path string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() && !seen[path] {
				t.Errorf("file missing from %s: %s", name, path)
			}
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
}

func TestSeedOnlyOnceAndNeverReplace(t *testing.T) {
	for _, custom := range []bool{true, false} {
		paths, err := config.NewPaths(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		reg, err := registry.Open(paths.RegistryDB())
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { reg.Close() })
		im := importer.New(paths, reg)
		if custom {
			if err = reg.BeginInstall("hello-site", "Custom", "9.0"); err != nil {
				t.Fatal(err)
			}
			if err = reg.MarkReady("hello-site", "Custom", "9.0"); err != nil {
				t.Fatal(err)
			}
		}
		if err = Seed(paths, reg); err != nil {
			t.Fatal(err)
		}
		sites, err := reg.ListSites()
		if err != nil {
			t.Fatal(err)
		}
		if custom {
			if len(sites) != 1 || sites[0].Name != "Custom" || sites[0].Version != "9.0" {
				t.Fatal(sites)
			}
			continue
		}
		if len(sites) != len(filenames) {
			t.Fatal(sites)
		}
		for _, site := range sites {
			if _, ok := filenames[site.SiteID]; !ok || site.Status != "ready" {
				t.Fatal(site)
			}
			if _, err = Stage(paths, im, site.SiteID); err == nil {
				t.Fatal("starter overwrote a site")
			}
			if err = reg.DeleteSite(site.SiteID); err != nil {
				t.Fatal(err)
			}
		}
		if err = Seed(paths, reg); err != nil {
			t.Fatal(err)
		}
		sites, err = reg.ListSites()
		if err != nil || len(sites) != 0 {
			t.Fatal("starters reappeared", err)
		}
	}
}
