package engine_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"

	"hostnow/core/internal/config"
	"hostnow/core/internal/engine"
	"hostnow/core/internal/importer"
	"hostnow/core/internal/manifest"
	"hostnow/core/internal/registry"
	"hostnow/core/internal/server"
	"hostnow/core/internal/storage"
)

func TestSafeUpdateStalePreviewPreservesStoreData(t *testing.T) {
	ctx := context.Background()
	paths, err := config.NewPaths(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	reg, err := registry.Open(paths.RegistryDB())
	if err != nil {
		t.Fatal(err)
	}
	defer reg.Close()

	eng := engine.New(paths, reg)
	im := importer.New(paths, reg)

	writePkg := func(version, scope string) string {
		dir := t.TempDir()
		if err := os.MkdirAll(filepath.Join(dir, "public"), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "public", "index.html"), []byte("<h1>"+version+"</h1>"), 0o600); err != nil {
			t.Fatal(err)
		}
		m := &manifest.Manifest{
			ID:      "safe-clear-test",
			Name:    "Safe Clear Test",
			Version: version,
			Type:    "event",
			Collections: map[string]manifest.CollectionPolicy{
				"entries": {Scope: scope},
			},
		}
		if err := m.WriteFile(filepath.Join(dir, "manifest.json")); err != nil {
			t.Fatal(err)
		}
		return dir
	}

	// 1. Install v1.0.0 with append_only scope and write a record.
	p1, err := im.Stage(writePkg("1.0.0", manifest.ScopeAppendOnly))
	if err != nil {
		t.Fatal(err)
	}
	if err := eng.InstallSite(ctx, im, p1, false); err != nil {
		t.Fatal(err)
	}
	m1, err := manifest.LoadFile(paths.SiteManifest("safe-clear-test"))
	if err != nil {
		t.Fatal(err)
	}
	st, err := storage.Open(ctx, paths, m1)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.BeginRun(ctx, "run_1"); err != nil {
		t.Fatal(err)
	}
	_, err = st.Write(ctx, storage.Identity{RunID: "run_1", SessionID: "s1"}, "entries", storage.Mutation{
		Operation: storage.Insert,
		Key:       uuid.NewString(),
		Payload:   json.RawMessage(`{"answer":"keep-me"}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	_ = st.Close()

	// 2. Stage widening update v2.0.0 (room_shared), then install an intermediate v1.1.0 so v2.0.0 preview is stale.
	stalePreview, err := im.Stage(writePkg("2.0.0", manifest.ScopeRoomShared))
	if err != nil {
		t.Fatal(err)
	}
	if len(stalePreview.ScopeWideningWarnings) == 0 {
		t.Fatal("expected scope widening warning")
	}
	p11, err := im.Stage(writePkg("1.1.0", manifest.ScopeAppendOnly))
	if err != nil {
		t.Fatal(err)
	}
	if err := eng.InstallSite(ctx, im, p11, false); err != nil {
		t.Fatal(err)
	}

	// 3. Attempt to install stale preview with clearWidened=true -> must fail with ErrPreviewStale AND keep existing row!
	err = eng.InstallSite(ctx, im, stalePreview, true, true)
	if !errors.Is(err, importer.ErrPreviewStale) {
		t.Fatalf("expected ErrPreviewStale, got %v", err)
	}

	m11, err := manifest.LoadFile(paths.SiteManifest("safe-clear-test"))
	if err != nil {
		t.Fatal(err)
	}
	st2, err := storage.Open(ctx, paths, m11)
	if err != nil {
		t.Fatal(err)
	}
	defer st2.Close()
	page, err := st2.List(ctx, storage.Identity{RunID: "run_1", SessionID: "host", System: true}, "entries", storage.Filter{RunID: "run_1"})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Records) != 1 {
		t.Fatalf("expected existing row to be preserved after failed stale update, got %d rows", len(page.Records))
	}
}

func TestStaticHandlerDisablesDirectoryListing(t *testing.T) {
	pub := t.TempDir()
	if err := os.WriteFile(filepath.Join(pub, "index.html"), []byte("<h1>ok</h1>"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(pub, "assets"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pub, "assets", "secret.js.map"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}

	h, err := server.NewStaticHandler(pub)
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/assets/", nil)
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for directory without index.html, got %d", rec.Code)
	}
}

func TestUniquePerSessionFieldEnforcesOneAnswerPerRound(t *testing.T) {
	ctx := context.Background()
	paths, err := config.NewPaths(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	m := &manifest.Manifest{
		ID:      "quiz-unique",
		Name:    "Quiz Unique",
		Version: "1.0.0",
		Type:    "party_game",
		Collections: map[string]manifest.CollectionPolicy{
			"answers": {
				Scope:                 manifest.ScopeAppendOnly,
				UniquePerSessionField: "round_id",
			},
		},
	}
	mPath := filepath.Join(t.TempDir(), "manifest.json")
	if err := m.WriteFile(mPath); err != nil {
		t.Fatal(err)
	}
	m, err = manifest.LoadFile(mPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(paths.SiteDir("quiz-unique"), 0o700); err != nil {
		t.Fatal(err)
	}
	st, err := storage.Open(ctx, paths, m)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if err := st.BeginRun(ctx, "run_q"); err != nil {
		t.Fatal(err)
	}

	who := storage.Identity{RunID: "run_q", SessionID: "player1"}
	// First answer for r1 succeeds
	if _, err := st.Write(ctx, who, "answers", storage.Mutation{
		Operation: storage.Insert,
		Key:       uuid.NewString(),
		Payload:   json.RawMessage(`{"round_id":"r1","choice":0}`),
	}); err != nil {
		t.Fatalf("first answer failed: %v", err)
	}
	// Duplicate answer for r1 with new idempotency key must fail with ErrConflict
	if _, err := st.Write(ctx, who, "answers", storage.Mutation{
		Operation: storage.Insert,
		Key:       uuid.NewString(),
		Payload:   json.RawMessage(`{"round_id":"r1","choice":2}`),
	}); !errors.Is(err, storage.ErrConflict) {
		t.Fatalf("expected ErrConflict for duplicate round_id, got %v", err)
	}
	// Answer for r2 succeeds
	if _, err := st.Write(ctx, who, "answers", storage.Mutation{
		Operation: storage.Insert,
		Key:       uuid.NewString(),
		Payload:   json.RawMessage(`{"round_id":"r2","choice":1}`),
	}); err != nil {
		t.Fatalf("second round answer failed: %v", err)
	}
}
