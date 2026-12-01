package registry_test

import (
	"os"
	"path/filepath"
	"testing"

	"hostnow/core/internal/config"
	"hostnow/core/internal/registry"
)

func TestReconcile_PreservesStoreDBAndRecoversStates(t *testing.T) {
	paths, err := config.NewPaths(t.TempDir())
	if err != nil {
		t.Fatalf("NewPaths: %v", err)
	}
	reg, err := registry.Open(paths.RegistryDB())
	if err != nil {
		t.Fatalf("Open registry: %v", err)
	}
	defer reg.Close()

	// 1. Leftover staging file should be purged
	if err := os.MkdirAll(filepath.Join(paths.StagingDir(), "leftover-1"), 0o700); err != nil {
		t.Fatal(err)
	}

	// 2. Interrupted installing WITHOUT store.db should be deleted
	if err := reg.BeginInstall("empty-install", "Empty", "1.0.0"); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(paths.SitePublicDir("empty-install"), 0o700); err != nil {
		t.Fatal(err)
	}

	// 3. Unregistered orphan folder WITH store.db MUST be quarantined (needs_recovery), NEVER deleted
	orphanStore := paths.SiteStoreDB("survey-orphan")
	if err := os.MkdirAll(filepath.Dir(orphanStore), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(orphanStore, []byte("precious-survey-data"), 0o600); err != nil {
		t.Fatal(err)
	}

	// 4. Interrupted updating should rollback public/ & manifest.json while keeping store.db
	if err := reg.BeginInstall("upd-site", "Old Site", "1.0.0"); err != nil {
		t.Fatal(err)
	}
	if err := reg.MarkReady("upd-site", "Old Site", "1.0.0"); err != nil {
		t.Fatal(err)
	}
	updStore := paths.SiteStoreDB("upd-site")
	if err := os.MkdirAll(filepath.Dir(updStore), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(updStore, []byte("existing-db"), 0o600); err != nil {
		t.Fatal(err)
	}
	// Place backup outside staging (or test backup dir) - note: backup in apps/.bak or temp
	backupDir := filepath.Join(paths.Root, "bak-upd-site")
	if err := os.MkdirAll(filepath.Join(backupDir, "public"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(backupDir, "public", "index.html"), []byte("<h1>v1</h1>"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(backupDir, "manifest.json"), []byte(`{"id":"upd-site","name":"Old Site","version":"1.0.0"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := reg.BeginUpdate("upd-site", "New Site", "2.0.0", backupDir); err != nil {
		t.Fatal(err)
	}

	report, err := registry.Reconcile(paths, reg)
	if err != nil {
		t.Fatalf("Reconcile failed: %v", err)
	}

	if report.StagingPurged != 1 {
		t.Errorf("expected 1 staging entry purged, got %d", report.StagingPurged)
	}

	// Verify empty-install was removed
	if _, err := os.Stat(paths.SiteDir("empty-install")); !os.IsNotExist(err) {
		t.Errorf("expected empty-install directory to be deleted")
	}
	if rec, _ := reg.GetSite("empty-install"); rec != nil {
		t.Errorf("expected empty-install record to be deleted")
	}

	// Verify survey-orphan store.db was PRESERVED and quarantined
	if data, err := os.ReadFile(orphanStore); err != nil || string(data) != "precious-survey-data" {
		t.Fatalf("CRITICAL: orphan store.db was lost or modified: %v", err)
	}
	orphanRec, err := reg.GetSite("survey-orphan")
	if err != nil || orphanRec == nil || orphanRec.Status != registry.StatusNeedsRecovery {
		t.Fatalf("expected survey-orphan status=%s, got %+v", registry.StatusNeedsRecovery, orphanRec)
	}

	// Verify upd-site rolled back to v1 and preserved store.db
	updRec, err := reg.GetSite("upd-site")
	if err != nil || updRec == nil || updRec.Status != registry.StatusReady || updRec.Version != "1.0.0" {
		t.Fatalf("expected upd-site rolled back to ready v1.0.0, got %+v", updRec)
	}
	if data, err := os.ReadFile(updStore); err != nil || string(data) != "existing-db" {
		t.Fatalf("expected upd-site store.db intact, got err=%v", err)
	}
}

func TestReconcilePreservesBackupAndRetriesRecovery(t *testing.T) {
	paths, err := config.NewPaths(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	reg, err := registry.Open(paths.RegistryDB())
	if err != nil {
		t.Fatal(err)
	}
	defer reg.Close()
	const site = "repair-site"
	if err := reg.BeginInstall(site, "Repair Fixture", "1.0.0"); err != nil {
		t.Fatal(err)
	}
	if err := reg.MarkReady(site, "Repair Fixture", "1.0.0"); err != nil {
		t.Fatal(err)
	}
	backup, err := os.MkdirTemp(paths.BackupsDir(), "bak-repair-site-")
	if err != nil {
		t.Fatal(err)
	}
	manifest := []byte(`{"id":"repair-site","name":"Repair Fixture","version":"1.0.0"}`)
	if err := os.WriteFile(filepath.Join(backup, "manifest.json"), manifest, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := reg.BeginUpdate(site, "Repair Fixture", "2.0.0", backup); err != nil {
		t.Fatal(err)
	}

	report, err := registry.Reconcile(paths, reg)
	if err != nil || len(report.RecoveryFailures) != 1 {
		t.Fatalf("expected rollback failure in the report, got %+v, %v", report, err)
	}
	rec, err := reg.GetSite(site)
	if err != nil || rec == nil || rec.Status != registry.StatusNeedsRecovery || rec.BackupPath != backup {
		t.Fatalf("expected needs_recovery with the original backup path, got %+v, %v", rec, err)
	}
	if data, err := os.ReadFile(filepath.Join(backup, "manifest.json")); err != nil || string(data) != string(manifest) {
		t.Fatalf("could not read original backup: %v", err)
	}

	public := filepath.Join(backup, "public")
	if err := os.Mkdir(public, 0o700); err != nil {
		t.Fatal(err)
	}
	const oldHTML = "<h1>Previous version</h1>"
	if err := os.WriteFile(filepath.Join(public, "index.html"), []byte(oldHTML), 0o600); err != nil {
		t.Fatal(err)
	}
	report, err = registry.Reconcile(paths, reg)
	if err != nil || len(report.UpdatesRolledBack) != 1 {
		t.Fatalf("expected startup to retry the rollback, got %+v, %v", report, err)
	}
	rec, err = reg.GetSite(site)
	if err != nil || rec == nil || rec.Status != registry.StatusReady || rec.Version != "1.0.0" || rec.BackupPath != "" {
		t.Fatalf("expected the previous version to be ready, got %+v, %v", rec, err)
	}
	if html, err := os.ReadFile(filepath.Join(paths.SitePublicDir(site), "index.html")); err != nil || string(html) != oldHTML {
		t.Fatalf("previous site files were not restored: %q, %v", html, err)
	}
}
