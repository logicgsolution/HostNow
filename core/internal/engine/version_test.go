package engine

import (
	"hostnow/core/internal/manifest"
	"os"
	"path/filepath"
	"testing"
)

func TestVersionRecovery(t *testing.T) {
	e, im, id := isolatedHost(t)
	ctx := t.Context()
	m, err := manifest.LoadFile(e.paths.SiteManifest(id))
	if err != nil {
		t.Fatal(err)
	}
	original := m.Version
	p, err := im.Stage(filepath.Join("..", "..", "..", "examples", "event-survey"))
	if err != nil {
		t.Fatal(err)
	}
	defer im.Abort(p)
	p.Manifest.Version = "2.3.4"
	if err = p.Manifest.WriteFile(filepath.Join(p.TempDir, "manifest.json")); err != nil {
		t.Fatal(err)
	}
	d := filepath.Join(e.paths.SystemDir(), "snapshots-"+id)
	if err = os.WriteFile(d, []byte("occupied"), 0600); err != nil {
		t.Fatal(err)
	}
	if err = e.InstallSite(ctx, im, p, false); err == nil {
		t.Fatal("failed backup must stop update")
	}
	if got, _ := manifest.LoadFile(e.paths.SiteManifest(id)); got.Version != original {
		t.Fatal("version changed")
	}
	if err = os.Remove(d); err != nil {
		t.Fatal(err)
	}
	if err = e.InstallSite(ctx, im, p, false); err != nil {
		t.Fatal(err)
	}
	h, err := e.BackupHistory(ctx, id)
	if err != nil || len(h.Points) != 1 || !h.Points[0].PreUpdate || h.Minutes != -1 {
		t.Fatal(h, err)
	}
	if _, err = e.StartSite(ctx, id, ModeLAN, 0, "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	addTestResponse(t, e)
	if _, err = e.PreviewRollback(ctx, id, h.Points[0].ID, im); err == nil {
		t.Fatal("live rollback")
	}
	if err = e.StopSite(ctx); err != nil {
		t.Fatal(err)
	}
	revert, err := e.PreviewRollback(ctx, id, h.Points[0].ID, im)
	if err != nil {
		t.Fatal(err)
	}
	defer im.Abort(revert)
	if !revert.Rollback || revert.Manifest.Version != original || revert.PreviousVersion != "2.3.4" {
		t.Fatal("unexpected version")
	}
	if err = e.InstallSite(ctx, im, revert, false); err != nil {
		t.Fatal(err)
	}
	if err = e.BackupNow(ctx, id); err != nil {
		t.Fatal(err)
	}
	h, err = e.BackupHistory(ctx, id)
	if err != nil || len(h.Points) != 3 || h.Points[0].PreUpdate {
		t.Fatal(h, err)
	}
	for i, want := range []int{1, 1, 0} {
		n, err := e.VerifyBackup(ctx, id, h.Points[i].ID)
		if err != nil || n != want {
			t.Fatal(i, n, err)
		}
	}
}
