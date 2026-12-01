package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"hostnow/core/internal/config"
	"hostnow/core/internal/registry"
)

func TestListLeavesAnActivePreviewAndSupportsSpecialPaths(t *testing.T) {
	dataDir := filepath.Join(t.TempDir(), "HostNow #100%")
	if err := run([]string{"--data-dir", dataDir, "list"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dataDir); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("list should leave a missing data directory alone, stat error = %v", err)
	}

	sample := filepath.Join("..", "..", "..", "examples", "hello-site")
	if err := run([]string{"--data-dir", dataDir, "import", "--yes", sample}); err != nil {
		t.Fatal(err)
	}
	paths, err := config.ResolvePaths(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(paths.RegistryDB()); err != nil {
		t.Fatalf("expected registry in %s: %v", dataDir, err)
	}
	release, err := registry.AcquireWriter(paths.WriterLockDB())
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	staged := filepath.Join(paths.StagingDir(), "pending-preview")
	if err := os.WriteFile(staged, []byte("pending"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := run([]string{"--data-dir", dataDir, "ui"}); !errors.Is(err, registry.ErrDataDirInUse) {
		t.Fatalf("expected a second writer to be refused, got %v", err)
	}
	if err := run([]string{"--data-dir", dataDir, "list"}); err != nil {
		t.Fatal(err)
	}
	if contents, err := os.ReadFile(staged); err != nil || string(contents) != "pending" {
		t.Fatalf("list changed a pending import: %q, %v", contents, err)
	}
}
