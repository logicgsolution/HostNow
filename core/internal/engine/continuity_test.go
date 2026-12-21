package engine

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"hostnow/core/internal/config"
	"hostnow/core/internal/importer"
	"hostnow/core/internal/registry"
	"hostnow/core/internal/storage"
)

func isolatedHost(t *testing.T) (*Engine, *importer.Importer, string) {
	t.Helper()
	paths, err := config.NewPaths(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	reg, err := registry.Open(paths.RegistryDB())
	if err != nil {
		t.Fatal(err)
	}
	e := New(paths, reg)
	t.Cleanup(func() { e.StopSite(context.Background()); reg.Close() })
	im := importer.New(paths, reg)
	p, err := im.Stage(filepath.Join("..", "..", "..", "examples", "event-survey"))
	if err != nil {
		t.Fatal(err)
	}
	if err = im.Commit(p, false); err != nil {
		t.Fatal(err)
	}
	return e, im, p.Manifest.ID
}

func TestLocalBackupLifecycle(t *testing.T) {
	e, im, id := isolatedHost(t)
	ctx := t.Context()
	if err := e.BackupNow(ctx, id); err != nil {
		t.Fatal(err)
	}
	p, err := e.BackupHistory(ctx, id)
	if err != nil || len(p.Points) != 1 || p.Minutes != -1 {
		t.Fatal("first manual copy", err)
	}
	if err = e.ConfigureBackup(ctx, id, 1, 3); err == nil {
		t.Fatal("accepted invalid interval")
	}
	if err = e.ConfigureBackup(ctx, id, 0, 3); err != nil {
		t.Fatal(err)
	}
	if _, err = e.StartSite(ctx, id, ModeLAN, 0, "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	addTestResponse(t, e)
	if err = e.BackupNow(ctx, id); err != nil {
		t.Fatal(err)
	}
	if err = e.StopSite(ctx); err != nil {
		t.Fatal(err)
	}
	if err = e.BackupNow(ctx, id); err != nil {
		t.Fatal(err)
	}
	h, err := e.BackupHistory(ctx, id)
	if err != nil || len(h.Points) != 3 || h.Points[2].ID == p.Points[0].ID || h.Failed {
		t.Fatal("retention", err)
	}
	b, _ := json.Marshal(h)
	if len(h.Secret) != 64 || strings.Contains(string(b), h.Secret) {
		t.Fatal("local key exposed")
	}
	if err = e.RemoveBackup(id, "../hostnow.db"); err == nil {
		t.Fatal("removed unknown file")
	}
	preview, err := e.PreviewBackup(ctx, id, h.Points[2].ID, im)
	if err != nil {
		t.Fatal(err)
	}
	defer im.Abort(preview)
	if preview.IsUpdate || preview.Manifest.ID == id || preview.Restore.Records != 1 {
		t.Fatal("invalid live restore copy")
	}
	if err = e.ConfigureBackup(ctx, id, -1, 5); err != nil {
		t.Fatal(err)
	}
	if err = e.RemoveBackup(id, h.Points[1].ID); err != nil {
		t.Fatal(err)
	}
	if err = e.DeleteSite(id); err != nil {
		t.Fatal(err)
	}
	if _, err = e.backupDirectory(id, false); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("left snapshots after delete")
	}
	plan, err := e.reg.BackupPlan(ctx, id)
	if err != nil || plan.Secret != "" {
		t.Fatal("plan was not cleared", err)
	}
}

func addTestResponse(t *testing.T, e *Engine) {
	t.Helper()
	_, err := e.active.store.Write(t.Context(), storage.Identity{RunID: e.active.info.RunID, SessionID: "trial"}, "responses",
		storage.Mutation{Operation: storage.Insert, Key: uuid.NewString(), Payload: []byte(`{"rating":5,"comment":"trial"}`)})
	if err != nil {
		t.Fatal(err)
	}
}

func TestBackupTimerAndFailedSnapshot(t *testing.T) {
	e, _, id := isolatedHost(t)
	ctx := t.Context()
	if _, err := e.StartSite(ctx, id, ModeLAN, 0, "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	if err := e.ConfigureBackup(ctx, id, 5, 3); err != nil {
		t.Fatal(err)
	}
	e.mutations.Lock()
	a := e.active
	if a.backupTimer == nil {
		e.mutations.Unlock()
		t.Fatal("timer missing")
	}
	a.backupTimer.Stop()
	e.armBackup(a, time.Millisecond)
	e.mutations.Unlock()
	deadline := time.Now().Add(6 * time.Second)
	for {
		h, err := e.BackupHistory(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		if len(h.Points) == 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("timer failed to write")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := e.ConfigureBackup(ctx, id, -1, 5); err != nil {
		t.Fatal(err)
	}
	if a.backupTimer != nil {
		t.Fatal("timer not cancelled")
	}
	if err := e.StopSite(ctx); err != nil {
		t.Fatal(err)
	}
	blocked := filepath.Join(e.paths.SystemDir(), "snapshots-"+id, "writing.tmp")
	if err := os.Mkdir(blocked, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(blocked, "block"), []byte("test"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := e.BackupNow(ctx, id); err == nil {
		t.Fatal("missed backup failure")
	}
	h, err := e.BackupHistory(ctx, id)
	if err != nil || len(h.Points) != 1 || !h.Failed {
		t.Fatal("last copy lost or missing failure status", err)
	}
}

func TestCrashRecoveryKeepsPerRunRecordsAndRotatesCredentials(t *testing.T) {
	e, im, id := isolatedHost(t)
	ctx := t.Context()
	// A fresh start of this collection prunes the previous round.
	path := e.paths.SiteManifest(id)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(path, []byte(strings.Replace(string(data), "append_only", "room_shared", 1)), 0600); err != nil {
		t.Fatal(err)
	}
	first, err := e.StartSite(ctx, id, ModeLAN, 0, "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	a := e.active
	if !a.manifest.Collections["responses"].PerRun() {
		t.Fatal("fixture must prune on restart")
	}
	guest, err := a.authMgr.Join("127.0.0.1", a.authMgr.RoomToken())
	if err != nil {
		t.Fatal(err)
	}
	addTestResponse(t, e)
	if _, err = e.SetFrozen(true); err != nil {
		t.Fatal(err)
	}
	if err = e.DismissRun(ctx, id, first.RunID); !errors.Is(err, ErrSiteActive) {
		t.Fatal("discarded active run")
	}
	// Simulate process loss without the normal end-of-round hook.
	if err = a.srv.Shutdown(ctx); err != nil {
		t.Fatal(err)
	}
	if err = a.store.Close(); err != nil {
		t.Fatal(err)
	}
	e.active = nil
	if err = e.reg.Close(); err != nil {
		t.Fatal(err)
	}
	e.reg, err = registry.Open(e.paths.RegistryDB())
	if err != nil {
		t.Fatal(err)
	}
	defer e.reg.Close()
	next := New(e.paths, e.reg)
	defer next.StopSite(context.Background())
	if _, err = next.StartSite(ctx, id, ModeLAN, 0, "127.0.0.1"); !errors.Is(err, ErrRecoveryPending) {
		t.Fatal("fresh start lost interrupted room", err)
	}
	if _, err = next.StartOrResume(ctx, id, ModeLAN, 0, "stale", "127.0.0.1"); err == nil {
		t.Fatal("accepted stale resume")
	}
	if err = next.DismissRun(ctx, id, "stale"); err == nil {
		t.Fatal("stale dismissal")
	}
	if _, err = next.StartOrResume(ctx, id, "invalid", 0, first.RunID); err == nil {
		t.Fatal("accepted invalid connection")
	}
	if run, err := e.reg.OpenRun(ctx, id); err != nil || run == nil || !run.Frozen {
		t.Fatal("lost recovery after failure", err)
	}
	if err := next.InstallSite(ctx, im, &importer.ImportPreview{Manifest: a.manifest}, false); !errors.Is(err, ErrRecoveryPending) {
		t.Fatal("updated an interrupted room", err)
	}
	saved, err := next.StartOrResume(ctx, id, ModeLAN, 0, first.RunID, "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	if !saved.Frozen || !saved.StartedAt.Equal(first.StartedAt) || saved.RunID != first.RunID || next.active.authMgr.RoomToken() == a.authMgr.RoomToken() {
		t.Fatal("invalid recovery state")
	}
	if _, ok := next.active.authMgr.ValidateSession(guest.Token); ok {
		t.Fatal("old guest authenticated")
	}
	if _, err = next.StartSite(ctx, id, ModeLAN, 0, "127.0.0.1"); err == nil {
		t.Fatal("started two rooms")
	}
	page, err := next.active.store.List(ctx, storage.Identity{RunID: saved.RunID, SessionID: "other"}, "responses", storage.Filter{})
	if err != nil || len(page.Records) != 1 {
		t.Fatal("lost per-round records", err)
	}
	if err = next.StopSite(ctx); err != nil {
		t.Fatal(err)
	}
	if runs, err := e.reg.OpenRuns(ctx); err != nil || len(runs) != 0 {
		t.Fatal("clean exit prompted recovery")
	}
	if err = e.reg.MarkRunning(ctx, registry.OpenRun{SiteID: id, RunID: first.RunID, StartedAt: first.StartedAt}); err != nil {
		t.Fatal(err)
	}
	if err = next.DismissRun(ctx, id, first.RunID); err != nil {
		t.Fatal(err)
	}
	if _, err = next.StartOrResume(ctx, id, ModeLAN, 0, first.RunID, "127.0.0.1"); err == nil {
		t.Fatal("resumed after dismiss")
	}
	if err = next.WithSiteStore(ctx, id, func(s *storage.Store, _ string) error {
		page, err := s.List(ctx, storage.Identity{RunID: saved.RunID, SessionID: "system", System: true}, "responses", storage.Filter{})
		if len(page.Records) != 1 {
			t.Fatal("dismiss erased saved records")
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
}

func TestHealthNeverSuggestsPublicInterface(t *testing.T) {
	e, _, _ := isolatedHost(t)
	e.cloudflaredExecutable = filepath.Join(t.TempDir(), "no-cloudflared")
	h := e.Health([]string{"203.0.113.10", "127.0.0.1", "169.254.1.1"})
	if h.PrivateIP != "" || h.TunnelAvailable {
		t.Fatal("unexpected network recommendation", h)
	}
	if h = e.Health([]string{"203.0.113.10", "192.168.79.2"}); h.PrivateIP != "192.168.79.2" {
		t.Fatal("private route ignored")
	}
	if h.FreeBytes == nil || *h.FreeBytes == 0 {
		t.Fatal("no disk measurement")
	}
}
