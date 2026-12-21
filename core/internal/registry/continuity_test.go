package registry

import (
	"path/filepath"
	"testing"
	"time"
)

func TestRecoveryDurabilityAndReopen(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "registry.db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var sync int
	if err = db.db.QueryRowContext(ctx, "PRAGMA synchronous").Scan(&sync); err != nil || sync < 2 {
		t.Fatalf("recovery commits must use FULL, got %d (%v)", sync, err)
	}
	const app = "test-app"
	if err = db.BeginInstall(app, app, "1.0.0"); err != nil {
		t.Fatal(err)
	}
	if err = db.MarkReady(app, app, "1.0.0"); err != nil {
		t.Fatal(err)
	}
	if err = db.SaveBackupPlan(ctx, app, 15, 5); err != nil {
		t.Fatal(err)
	}
	if err = db.MarkRunning(ctx, OpenRun{SiteID: app, RunID: "round", StartedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if err = db.MarkStoreFull(ctx, app, "round"); err != nil {
		t.Fatal(err)
	}
	// Verify visibility from a different handle before any orderly close.
	reader, err := OpenReadOnly(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	run, err := reader.OpenRun(ctx, app)
	if err != nil || run == nil || !run.StoreFull || !run.Frozen || run.RunID != "round" {
		t.Fatal("missing persisted run", err)
	}
	plan, err := reader.BackupPlan(ctx, app)
	if err != nil || plan.Minutes != 15 || len(plan.Secret) != 64 {
		t.Fatal("incomplete saved backup plan", err)
	}
}
