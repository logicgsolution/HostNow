package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"hostnow/core/internal/storage"
)

func TestBackupWhileWritingAndReplaying(t *testing.T) {
	e, _, id := isolatedHost(t)
	ctx := t.Context()
	run, err := e.StartSite(ctx, id, ModeLAN, 0, "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	const guests = 100
	s := e.active.store
	ready := make(chan struct{})
	writes := make(chan error, guests)
	for i := range guests {
		go func() {
			who := storage.Identity{RunID: run.RunID, SessionID: fmt.Sprintf("test-%d", i)}
			input := storage.Mutation{Key: uuid.NewString(), Operation: storage.Insert, Payload: []byte(`{"rating":5,"comment":"trial"}`)}
			<-ready
			first, err := s.Write(ctx, who, "responses", input)
			if err == nil {
				var again storage.WriteResult
				again, err = s.Write(ctx, who, "responses", input)
				if err == nil && (first.Replayed || !again.Replayed || first.RecordID != again.RecordID) {
					err = errors.New("bad replay")
				}
			}
			writes <- err
		}()
	}
	close(ready)
	err = e.BackupNow(ctx, id)
	for range guests {
		if failed := <-writes; failed != nil {
			t.Error(failed)
		}
	}
	if err != nil {
		t.Fatal(err)
	}
	if err = e.BackupNow(ctx, id); err != nil {
		t.Fatal(err)
	}
	h, err := e.BackupHistory(ctx, id)
	if err != nil || len(h.Points) != 2 {
		t.Fatal(err)
	}
	if _, err = e.VerifyBackup(ctx, id, h.Points[1].ID); err != nil {
		t.Fatal(err)
	}
	if n, err := e.VerifyBackup(ctx, id, h.Points[0].ID); err != nil || n != guests {
		t.Fatal("confirmed count", n, err)
	}
}

func TestBackupVerificationLeavesRunningStoreAlone(t *testing.T) {
	e, _, id := isolatedHost(t)
	ctx := t.Context()
	s, err := e.StartSite(ctx, id, ModeLAN, 0, "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	addTestResponse(t, e)
	if err := e.BackupNow(ctx, id); err != nil {
		t.Fatal(err)
	}
	h, err := e.BackupHistory(ctx, id)
	if err != nil || len(h.Points) != 1 {
		t.Fatal("no snapshot", err)
	}
	point := h.Points[0].ID
	if count, err := e.VerifyBackup(ctx, id, point); err != nil || count != 1 {
		t.Fatal(count, err)
	}
	if _, err := e.VerifyBackup(ctx, id, "missing"); err == nil {
		t.Fatal("verified missing copy")
	}
	dir := filepath.Join(e.paths.SystemDir(), "snapshots-"+id)
	f, err := os.OpenFile(filepath.Join(dir, point+".hnbak"), os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.WriteAt([]byte("corrupt"), 36); err != nil {
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := e.VerifyBackup(ctx, id, point); err == nil {
		t.Fatal("verified corrupt copy")
	}
	if got := e.Status(); got == nil || got.RunID != s.RunID || got.JoinURL != s.JoinURL {
		t.Fatal("changed live room")
	}
	staged, err := os.ReadDir(e.paths.StagingDir())
	if err != nil || len(staged) != 0 {
		t.Fatal("left temporary restore", err)
	}
	items, err := e.reg.ListSites()
	if err != nil || len(items) != 1 {
		t.Fatal("installed a copy", err)
	}
	p, err := e.active.store.List(ctx, storage.Identity{RunID: s.RunID, SessionID: "host", System: true}, "responses", storage.Filter{})
	if err != nil || len(p.Records) != 1 {
		t.Fatal("live response lost", err)
	}
}

func TestUnrestorableSnapshotDoesNotTrimGoodCopies(t *testing.T) {
	e, _, id := isolatedHost(t)
	ctx := t.Context()
	if err := e.ConfigureBackup(ctx, id, -1, 3); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		if err := e.BackupNow(ctx, id); err != nil {
			t.Fatal(err)
		}
	}
	before, err := e.BackupHistory(ctx, id)
	if err != nil || len(before.Points) != 3 {
		t.Fatal(err)
	}
	// Archive creation still succeeds, but the app itself is incomplete.
	if err = os.Remove(filepath.Join(e.paths.SitePublicDir(id), "index.html")); err != nil {
		t.Fatal(err)
	}
	if err = e.BackupNow(ctx, id); err == nil {
		t.Fatal("unrestorable backup published")
	}
	after, err := e.BackupHistory(ctx, id)
	if err != nil || !after.Failed || len(after.Points) != 3 {
		t.Fatal("missing warning or retention", err)
	}
	for i, p := range before.Points {
		if p.ID != after.Points[i].ID {
			t.Fatal("lost good snapshot")
		}
	}
	if _, err = e.VerifyBackup(ctx, id, before.Points[2].ID); err != nil {
		t.Fatal(err)
	}
}

func TestReplayAndStaleStopAcrossRestarts(t *testing.T) {
	e, _, id := isolatedHost(t)
	ctx := t.Context()
	before := runtime.NumGoroutine()
	var old string
	for i := 0; i < 25; i++ {
		run, err := e.StartSite(ctx, id, ModeLAN, 0, "127.0.0.1")
		if err != nil {
			t.Fatal(err)
		}
		if err = e.StopRun(ctx, old); !errors.Is(err, ErrRunChanged) {
			t.Fatal("stale stop accepted")
		}
		if e.Status().RunID != run.RunID {
			t.Fatal("lost round")
		}
		actor := storage.Identity{RunID: run.RunID, SessionID: "synthetic-guest"}
		change := storage.Mutation{Key: uuid.NewString(), Operation: storage.Insert, Payload: []byte(`{"rating":4,"comment":"private-response"}`)}
		first, err := e.active.store.Write(ctx, actor, "responses", change)
		if err != nil {
			t.Fatal(err)
		}
		second, err := e.active.store.Write(ctx, actor, "responses", change)
		if err != nil || !second.Replayed || first.RecordID != second.RecordID {
			t.Fatal("duplicate on retry", err)
		}
		if err = e.StopRun(ctx, run.RunID); err != nil {
			t.Fatal(err)
		}
		old = run.RunID
	}
	if runs, err := e.reg.OpenRuns(ctx); err != nil || len(runs) != 0 {
		t.Fatal("stale recovery prompt", err)
	}
	d := e.Diagnostics()
	b, _ := json.Marshal(d)
	if len(d.Events) != 32 || d.Events[31].Code != "stopped" || d.Status != "offline" {
		t.Fatal("diagnostics not bounded")
	}
	for _, private := range []string{id, old, "127.0.0.1", "http", "private-response", "synthetic-guest", e.paths.Root} {
		if strings.Contains(string(b), private) {
			t.Fatal("private data in report")
		}
	}
	t.Logf("cycles=25 unique submissions=25 replays=25 goroutines before=%d after=%d", before, runtime.NumGoroutine())
}

func TestStopWhileReconnecting(t *testing.T) {
	e, _, id := isolatedHost(t)
	tunnel := new(rotatingTunnel)
	e.tunnelFactory = func() managedTunnel { return tunnel }
	s, err := e.StartSite(t.Context(), id, ModeTunnel, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err = tunnel.Stop(); err != nil {
		t.Fatal(err)
	}
	waitForHost(t, e, func(s State) bool { return s.HostStatus == hostTunnelDown })
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	if err = e.StopRun(ctx, s.RunID); err != nil {
		t.Fatal(err)
	}
	tunnel.mu.Lock()
	defer tunnel.mu.Unlock()
	if tunnel.start != 1 || e.Status() != nil {
		t.Fatal("tunnel reopened after stop")
	}
}
