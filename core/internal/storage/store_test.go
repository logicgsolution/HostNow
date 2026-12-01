package storage

import (
	"bytes"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"

	"hostnow/core/internal/auth"
	"hostnow/core/internal/config"
	"hostnow/core/internal/manifest"
)

func TestGuestStoreRateLimitAlsoAppliesAcrossSessionsFromOneIP(t *testing.T) {
	s := testStore(t, `{"room":{"scope":"room_shared"}}`)
	s.manifest.Limits.RateLimitPerSec = 1
	manager := auth.NewManager("test-site", "Test", 10, 0)
	handler := s.GuestHandler(manager)
	for i, want := range []int{http.StatusOK, http.StatusTooManyRequests} {
		session, err := manager.Join("127.0.0.1", manager.RoomToken())
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodGet, GuestPath+"room", nil)
		req.RemoteAddr = "127.0.0.1:9000"
		req.AddCookie(&http.Cookie{Name: auth.CookieSessionName, Value: session.Token})
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != want || i == 1 && rec.Header().Get("Retry-After") == "" {
			t.Fatalf("request %d: expected %d, got %d and %v", i, want, rec.Code, rec.Header())
		}
	}
}

func TestStorePreservesLegacyTablesAndPageSize(t *testing.T) {
	ctx := t.Context()
	m, err := manifest.Parse([]byte(`{"id":"legacy-site","limits":{"max_db_size_mb":1},"collections":{"responses":{"scope":"append_only"}}}`))
	if err != nil {
		t.Fatal(err)
	}
	paths, err := config.NewPaths(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(paths.SiteDataDir(m.ID), 0o700); err != nil {
		t.Fatal(err)
	}
	legacy, err := openDatabase(paths.SiteStoreDB(m.ID), url.Values{"_pragma": {"page_size(8192)"}}, 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := legacy.ExecContext(ctx, "CREATE TABLE legacy_data(text TEXT); INSERT INTO legacy_data VALUES ('before Phase 2')"); err != nil {
		legacy.Close()
		t.Fatal(err)
	}
	if err := legacy.Close(); err != nil {
		t.Fatal(err)
	}
	s, err := Open(ctx, paths, m)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	var text string
	if err := s.reader.QueryRowContext(ctx, "SELECT text FROM legacy_data").Scan(&text); err != nil || text != "before Phase 2" {
		t.Fatalf("legacy table unavailable: %q, %v", text, err)
	}
	if s.maxPages != 128 {
		t.Fatalf("quota should use existing 8192-byte pages, got %d pages", s.maxPages)
	}
}

func testStore(t *testing.T, policies string) *Store {
	t.Helper()
	m, err := manifest.Parse([]byte(`{"id":"test-site","collections":` + policies + `}`))
	if err != nil {
		t.Fatal(err)
	}
	paths, err := config.NewPaths(filepath.Join(t.TempDir(), "data #survey%"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(paths.SiteDir(m.ID), 0o700); err != nil {
		t.Fatal(err)
	}
	s, err := Open(t.Context(), paths, m)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	})
	return s
}

func TestCollectionPermissionsAndRunRetention(t *testing.T) {
	s := testStore(t, `{
		"public":{"scope":"host_only"},
		"private":{"scope":"host_private"},
		"room":{"scope":"room_shared"},
		"board":{"scope":"room_shared","allow_shared_mutation":true,"retention":"persistent"},
		"seat":{"scope":"session_scoped"},
		"responses":{"scope":"append_only"}
	}`)
	ctx := t.Context()
	if err := s.BeginRun(ctx, "first"); err != nil {
		t.Fatal(err)
	}
	alice := Identity{RunID: "first", SessionID: "alice"}
	bob := Identity{RunID: "first", SessionID: "bob"}
	host := Identity{RunID: "first", SessionID: "system", System: true}
	insert := func(who Identity, collection string) string {
		t.Helper()
		record, err := s.Write(ctx, who, collection, Mutation{Operation: Insert, Key: uuid.NewString(), Payload: []byte(`{"value":"original"}`)})
		if err != nil {
			t.Fatal(err)
		}
		return record.RecordID
	}
	assertList := func(who Identity, collection string, want int) {
		t.Helper()
		page, err := s.List(ctx, who, collection, Filter{})
		if err != nil || len(page.Records) != want {
			t.Fatalf("%s / %s: got %d records and %v, want %d records", who.SessionID, collection, len(page.Records), err, want)
		}
	}
	replace := func(who Identity, collection, id string) error {
		_, err := s.Write(ctx, who, collection, Mutation{
			Operation: Replace, RecordID: id, Key: uuid.NewString(), Payload: []byte(`{"value":"updated"}`),
		})
		return err
	}

	insert(host, "public")
	insert(host, "private")
	assertList(alice, "public", 1)
	if _, err := s.List(ctx, alice, "private", Filter{}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("private data was readable: %v", err)
	}
	room := insert(alice, "room")
	board := insert(alice, "board")
	seat := insert(alice, "seat")
	response := insert(alice, "responses")
	assertList(bob, "room", 1)
	assertList(bob, "seat", 0)
	assertList(alice, "seat", 1)
	assertList(host, "responses", 1)
	if _, err := s.List(ctx, alice, "responses", Filter{}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("append-only data was readable: %v", err)
	}
	for _, item := range []struct{ collection, id string }{{"room", room}, {"seat", seat}, {"responses", response}} {
		if err := replace(bob, item.collection, item.id); !errors.Is(err, ErrForbidden) {
			t.Fatalf("guest update of %s should fail: %v", item.collection, err)
		}
	}
	if err := replace(bob, "board", board); err != nil {
		t.Fatalf("declared shared update should be allowed: %v", err)
	}
	if err := s.BeginRun(ctx, "second"); err != nil {
		t.Fatal(err)
	}
	alice.RunID = "second"
	assertList(alice, "public", 1)
	assertList(alice, "board", 0)
	assertList(host, "board", 1)
	assertList(host, "room", 0)
	assertList(host, "seat", 0)
	assertList(host, "responses", 1)
}

func TestConcurrentReplayWorksWithFreezeAndFullStorage(t *testing.T) {
	s := testStore(t, `{"responses":{"scope":"append_only","max_writes_per_session":1}}`)
	ctx := t.Context()
	who := Identity{RunID: "run", SessionID: "guest"}
	if err := s.BeginRun(ctx, who.RunID); err != nil {
		t.Fatal(err)
	}
	change := Mutation{Operation: Insert, Key: uuid.NewString(), Payload: []byte(`{"a":1,"b":"ok"}`)}
	type outcome struct {
		result WriteResult
		err    error
	}
	results := make(chan outcome, 6)
	for i := 0; i < cap(results); i++ {
		go func() {
			result, err := s.Write(ctx, who, "responses", change)
			results <- outcome{result, err}
		}()
	}
	id, created := "", 0
	for i := 0; i < cap(results); i++ {
		result := <-results
		if result.err != nil {
			t.Error(result.err)
			continue
		}
		if !result.result.Replayed {
			created++
		}
		if id != "" && id != result.result.RecordID {
			t.Errorf("duplicates returned distinct record IDs %s and %s", id, result.result.RecordID)
		}
		id = result.result.RecordID
	}
	if created != 1 {
		t.Fatalf("created %d records, want 1", created)
	}
	if _, err := s.Write(ctx, who, "responses", Mutation{Operation: Insert, Key: uuid.NewString(), Payload: change.Payload}); !errors.Is(err, ErrQuota) {
		t.Fatalf("session write count was not enforced: %v", err)
	}
	if err := s.SetFrozen(ctx, true); err != nil {
		t.Fatal(err)
	}
	replay := change
	replay.Payload = []byte(`{ "b": "ok", "a": 1 }`)
	assertReplay := func() {
		t.Helper()
		got, err := s.Write(ctx, who, "responses", replay)
		if err != nil || !got.Replayed || got.RecordID != id {
			t.Fatalf("could not replay original receipt: %+v, %v", got, err)
		}
	}
	assertReplay()
	mismatch := change
	mismatch.Payload = []byte(`{"a":2,"b":"ok"}`)
	if _, err := s.Write(ctx, who, "responses", mismatch); !errors.Is(err, ErrConflict) {
		t.Fatalf("expected conflicting payload to fail before Freeze: %v", err)
	}
	newGuest := Identity{RunID: "run", SessionID: "new"}
	if _, err := s.Write(ctx, newGuest, "responses", change); !errors.Is(err, ErrFrozen) {
		t.Fatalf("new write should be frozen: %v", err)
	}
	if err := s.SetFrozen(ctx, false); err != nil {
		t.Fatal(err)
	}
	var pages int
	if err := s.writer.QueryRowContext(ctx, "PRAGMA page_count").Scan(&pages); err != nil {
		t.Fatal(err)
	}
	s.maxPages = pages - 1
	assertReplay()
	if _, err := s.Write(ctx, newGuest, "responses", change); !errors.Is(err, ErrFull) {
		t.Fatalf("new write should respect the reduced quota: %v", err)
	}
}

func TestExportAppliesPolicyAndKeepsCSVCellsSafe(t *testing.T) {
	s := testStore(t, `{
		"private":{"scope":"host_private"},
		"responses":{"scope":"append_only","schema":{"type":"object","properties":{"comment":{"type":"string"}},"required":["comment"]}}
	}`)
	ctx := t.Context()
	who := Identity{RunID: "survey", SessionID: "first-guest"}
	if err := s.BeginRun(ctx, who.RunID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Write(ctx, who, "responses", Mutation{Operation: Insert, Key: uuid.NewString(), Payload: []byte(`{"comment":9}`)}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("schema should reject a non-string comment: %v", err)
	}
	record, err := s.Write(ctx, who, "responses", Mutation{Operation: Insert, Key: uuid.NewString(), Payload: []byte(`{"comment":" =1+1"}`)})
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := s.Export(ctx, &out, "private", "", "json"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("unexportable collection was exported: %v", err)
	}
	if err := s.Export(ctx, &out, "responses", who.RunID, "csv"); err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(&out).ReadAll()
	if err != nil || len(rows) != 2 || rows[0][6] != "data.comment" || rows[1][6] != "' =1+1" {
		t.Fatalf("unexpected CSV: %v, %v", rows, err)
	}
	out.Reset()
	if err := s.Export(ctx, &out, "responses", who.RunID, "json"); err != nil {
		t.Fatal(err)
	}
	var exported []Record
	if err := json.Unmarshal(out.Bytes(), &exported); err != nil || len(exported) != 1 || exported[0].ID != record.RecordID ||
		!strings.Contains(string(exported[0].Data), " =1+1") {
		t.Fatalf("unexpected exported JSON: %s, %v", out.String(), err)
	}
}

func TestBusyWALCanBeRetriedAfterReaderCloses(t *testing.T) {
	s := testStore(t, `{"responses":{"scope":"append_only"}}`)
	ctx := t.Context()
	if _, err := s.writer.ExecContext(ctx, "CREATE TABLE checkpoint_fixture(contents BLOB)"); err != nil {
		t.Fatal(err)
	}
	reader, err := s.reader.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Rollback()
	var count int
	if err := reader.QueryRowContext(ctx, "SELECT COUNT(*) FROM checkpoint_fixture").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if _, err := s.writer.ExecContext(ctx, "INSERT INTO checkpoint_fixture VALUES (zeroblob(?))", walBudget+(256<<10)); err != nil {
		t.Fatal(err)
	}
	who := Identity{RunID: "run", SessionID: "guest"}
	change := Mutation{Operation: Insert, Key: uuid.NewString(), Payload: []byte("{}")}
	if _, err := s.Write(ctx, who, "responses", change); !errors.Is(err, ErrBusy) {
		t.Fatalf("a pinned WAL beyond its budget should defer a new write: %v", err)
	}
	if err := reader.Rollback(); err != nil {
		t.Fatal(err)
	}
	if got, err := s.Write(ctx, who, "responses", change); err != nil || got.Replayed {
		t.Fatalf("retry should commit when the WAL can be truncated: %+v, %v", got, err)
	}
}
