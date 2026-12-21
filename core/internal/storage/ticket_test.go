package storage

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/google/uuid"
	"hostnow/core/internal/config"
	"hostnow/core/internal/manifest"
)

func TestCafeConcurrentTicketsAndRecovery(t *testing.T) {
	ctx := t.Context()
	m, err := manifest.LoadFile(filepath.Join("..", "..", "..", "examples", "hello-site", "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	paths, err := config.NewPaths(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err = os.Mkdir(paths.SiteDir(m.ID), 0700); err != nil {
		t.Fatal(err)
	}
	s, err := Open(ctx, paths, m)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if s != nil {
			s.Close()
		}
	}()
	if err = s.BeginRun(ctx, "day1"); err != nil {
		t.Fatal(err)
	}
	guest := func(i int) Identity { return Identity{RunID: "day1", SessionID: fmt.Sprintf("guest-%d", i)} }
	const order = `{"customer_name":"ทดสอบ","table_no":"1","items":[{"id":"latte","quantity":1}],"total":65}`
	insert := func(body string) Mutation {
		return Mutation{Operation: Insert, Key: uuid.NewString(), Payload: []byte(body)}
	}
	for _, bad := range []string{
		`{"customer_name":"A","table_no":"1","items":[{"id":"latte","quantity":1}],"total":1}`,
		`{"customer_name":"A","table_no":"1","items":[{"id":"missing","quantity":1}],"total":65}`,
		`{"customer_name":"A","table_no":"1","items":[{"id":"latte","quantity":1}],"total":65,"queue_no":"123"}`,
		`{"customer_name":"","table_no":"1","items":[{"id":"latte","quantity":1}],"total":65}`,
	} {
		if _, err := s.Write(ctx, guest(0), "orders", insert(bad)); !errors.Is(err, ErrBadRequest) {
			t.Fatalf("accepted invalid order or unexpected error: %v", err)
		}
	}

	const count = 101
	var wg sync.WaitGroup
	for i := range count {
		wg.Add(1)
		go func() {
			defer wg.Done()
			change := insert(order)
			receipt, err := s.Write(ctx, guest(i), "orders", change)
			if err != nil {
				t.Error(err)
				return
			}
			replay, err := s.Write(ctx, guest(i), "orders", change)
			if err != nil || !replay.Replayed || replay.RecordID != receipt.RecordID {
				t.Errorf("invalid receipt %v, %v", replay, err)
			}
			page, err := s.List(ctx, guest(i), "orders", Filter{})
			if err != nil || len(page.Records) != 1 || page.Records[0].ID != receipt.RecordID {
				t.Errorf("wrong owner %d, %v", i, err)
			}
		}()
	}
	wg.Wait()
	if t.Failed() {
		return
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(ctx, paths, m)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.BeginRun(ctx, "day2"); err != nil {
		t.Fatal(err)
	}
	gm := Identity{RunID: "day2", SessionID: "admin", GameMaster: true}
	today := Identity{RunID: "day2", SessionID: "guest-0"}
	if page, err := s.List(ctx, today, "orders", Filter{}); err != nil || len(page.Records) != 0 {
		t.Fatalf("new run leaked old records: %v", err)
	}
	initial, err := s.List(ctx, gm, "orders", Filter{})
	if err != nil || initial.Revision == 0 {
		t.Fatal("missing revision", err)
	}
	idle, err := s.List(ctx, gm, "orders", Filter{Since: initial.Revision})
	if err != nil || !idle.Unchanged || len(idle.Records) != 0 {
		t.Fatal("unnecessary refresh", err)
	}
	var all []Record
	var cursor int64
	for _, n := range []int{50, 50, 1} {
		page, err := s.List(ctx, gm, "orders", Filter{After: cursor, Limit: 50})
		if err != nil || len(page.Records) != n {
			t.Fatalf("page %d: %d rows %v", cursor, len(page.Records), err)
		}
		all = append(all, page.Records...)
		cursor = page.NextCursor
	}
	for i, row := range all {
		var data struct {
			Queue   string `json:"queue_no"`
			Summary string `json:"items_summary"`
		}
		if err = json.Unmarshal(row.Data, &data); err != nil || data.Queue != fmt.Sprintf("#A%03d", i+1) || data.Summary != "ลาเต้เย็น x1" {
			t.Fatalf("ticket %d = %s err %v", i, row.Data, err)
		}
	}
	update := func(id, body string) Mutation {
		return Mutation{RecordID: id, Key: uuid.NewString(), Operation: Replace, Payload: []byte(body)}
	}
	const cancel = `{"from":"waiting","status":"cancelled"}`
	if _, err := s.Write(ctx, today, "orders", update(all[0].ID, cancel)); !errors.Is(err, ErrForbidden) {
		t.Fatal("guest changed order", err)
	}
	for _, row := range all[1:35] {
		if _, err := s.Write(ctx, gm, "orders", update(row.ID, cancel)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.Write(ctx, gm, "orders", update(all[1].ID, cancel)); !errors.Is(err, ErrTicketState) {
		t.Fatal("stale status", err)
	}
	if _, err := s.Write(ctx, gm, "orders", update(all[0].ID, `{"from":"waiting","status":"done","total":1}`)); !errors.Is(err, ErrBadRequest) {
		t.Fatal("admin modified order", err)
	}
	changed, err := s.List(ctx, gm, "orders", Filter{Since: initial.Revision})
	if err != nil || changed.Unchanged || changed.Revision == initial.Revision {
		t.Fatal("status change not delivered", err)
	}
	var output bytes.Buffer
	if err = s.Export(ctx, &output, "orders", "", "json"); err != nil {
		t.Fatal(err)
	}
	var rows []Record
	if err = json.Unmarshal(output.Bytes(), &rows); err != nil || len(rows) != count || !bytes.Contains(rows[0].Data, []byte("waiting")) || !bytes.Contains(rows[1].Data, []byte("cancelled")) {
		t.Fatal("export not consistent", err)
	}
	page, err := s.List(ctx, gm, "store_config", Filter{})
	if err != nil || len(page.Records) != 1 {
		t.Fatal("seed is not unique", err)
	}
	settings := page.Records[0]
	for _, field := range []string{"paused", "sold_out"} {
		body := bytes.Replace(settings.Data, []byte(`"`+field+`":false`), []byte(`"`+field+`":true`), 1)
		if _, err := s.Write(ctx, gm, "store_config", update(settings.ID, string(body))); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Write(ctx, today, "orders", insert(order)); !errors.Is(err, ErrBadRequest) {
			t.Errorf("ignored %s: %v", field, err)
		}
	}
	if _, err := s.Write(ctx, gm, "store_config", update(settings.ID, string(settings.Data))); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Write(ctx, today, "orders", insert(order)); err != nil {
		t.Fatal(err)
	}
	current, err := s.List(ctx, today, "orders", Filter{})
	if err != nil || len(current.Records) != 1 || !bytes.Contains(current.Records[0].Data, []byte("#A102")) {
		t.Fatal("lost counter", err)
	}
}

func TestEventTicketsWithoutCatalog(t *testing.T) {
	store := testStore(t, `{"desk":{"scope":"ticket","max_writes_per_session":1,"ticket":{"prefix":"D","states":["waiting","called"]}}}`)
	who := Identity{RunID: "meetup", SessionID: "guest"}
	change := Mutation{Operation: Insert, Key: uuid.NewString(), Payload: []byte(`{"name":"pair"}`)}
	if _, err := store.Write(t.Context(), who, "desk", change); err != nil {
		t.Fatal(err)
	}
	change.Key = uuid.NewString()
	if _, err := store.Write(t.Context(), who, "desk", change); !errors.Is(err, ErrQuota) {
		t.Fatal(err)
	}
}

func TestWidenedClearRollsBackAllCollections(t *testing.T) {
	s := testStore(t, `{"a":{"scope":"host_only"},"b":{"scope":"host_only"}}`)
	ctx := t.Context()
	host := Identity{System: true, RunID: "run", SessionID: "system"}
	for _, name := range []string{"a", "b"} {
		if _, err := s.Write(ctx, host, name, Mutation{Operation: Insert, Payload: []byte("{}"), Key: uuid.NewString()}); err != nil {
			t.Fatal(err)
		}
	}
	warnings := []manifest.ScopeWideningWarning{{Collection: "a", NewScope: "host_only"}, {Collection: "b", NewScope: "room_shared"}}
	if err := s.ClearForUpdate(ctx, warnings); !errors.Is(err, ErrBadRequest) {
		t.Fatal(err)
	}
	for _, name := range []string{"a", "b"} {
		page, err := s.List(ctx, host, name, Filter{})
		if err != nil || len(page.Records) != 1 {
			t.Fatalf("partial clear of %q: %v", name, err)
		}
	}
}
