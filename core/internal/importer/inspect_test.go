package importer

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInspector(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "public"), 0700); err != nil {
		t.Fatal(err)
	}
	for file, src := range map[string]string{
		"index.html": `<html><script src="app.js"></script><script>alert(42)</script><img src="404.jpg"><link rel="stylesheet" href="https://example.invalid/css"><button onclick="x()">X</button></html>`,
		"app.js":     "HostNow.store.get('test');\nconst = 3;",
	} {
		if err := os.WriteFile(filepath.Join(dir, "public", file), []byte(src), 0600); err != nil {
			t.Fatal(err)
		}
	}
	r := Inspect(&ImportPreview{TempDir: dir})
	codes := map[string]bool{}
	for _, f := range r.Findings {
		codes[f.Code] = true
		if f.Code == "syntax" && f.Line != 2 {
			t.Fatal(f)
		}
	}
	for _, code := range []string{"sdk", "missing_asset", "inline", "external", "viewport", "syntax"} {
		if !codes[code] {
			t.Fatalf("missing %s %+v", code, r)
		}
	}
}
func TestExampleInspection(t *testing.T) {
	for _, name := range []string{"hello-site", "live-presence", "moon-village", "survey-studio", "../docs/mini-app/example"} {
		r := Inspect(&ImportPreview{TempDir: filepath.Join("..", "..", "..", "examples", name)})
		if r.Partial || r.Pages == 0 || !r.SDK || len(r.Findings) > 0 {
			t.Errorf("%s %+v", name, r)
		}
	}
}

func TestInspectorPartialAndReferences(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "public"), 0700); err != nil {
		t.Fatal(err)
	}
	for name, src := range map[string]string{
		"index.html": `<meta name="viewport" content="height=device-width"><img src="/_hostnow/sdk.js"><a href="//example.invalid">check</a>`,
		"app.js":     `import "https://example.invalid/file.js"; HostNow.session()`,
		"big.js":     string(make([]byte, 512<<10+1)),
	} {
		if err := os.WriteFile(filepath.Join(dir, "public", name), []byte(src), 0600); err != nil {
			t.Fatal(err)
		}
	}
	report := Inspect(&ImportPreview{TempDir: dir, DefaultManifest: true})
	if report.SDK || !report.Partial || !report.DefaultManifest {
		t.Fatal(report)
	}
	counts := map[string]int{}
	for _, f := range report.Findings {
		counts[f.Code]++
	}
	if counts["external"] != 2 || counts["viewport"] != 1 || counts["sdk"] != 1 || counts["skipped"] != 1 {
		t.Fatal(counts)
	}
}
