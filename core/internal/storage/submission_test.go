package storage

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"

	"hostnow/core/internal/config"
	"hostnow/core/internal/manifest"
)

func TestSubmissionLifecycle(t *testing.T) {
	ctx := t.Context()
	m, err := manifest.LoadFile(filepath.Join("..", "..", "..", "examples", "survey-studio", "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	paths, err := config.NewPaths(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err = os.MkdirAll(paths.SiteDataDir(m.ID), 0o700); err != nil {
		t.Fatal(err)
	}
	s, err := Open(ctx, paths, m)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err = s.BeginRun(ctx, "first"); err != nil {
		t.Fatal(err)
	}
	admin := Identity{RunID: "first", SessionID: "admin", GameMaster: true}
	guest := Identity{RunID: "first", SessionID: "guest"}
	pub, err := s.List(ctx, admin, "publication", Filter{})
	if err != nil || len(pub.Records) != 1 {
		t.Fatalf("initial publication: %v, %d records", err, len(pub.Records))
	}
	publish := func(data string) {
		t.Helper()
		_, err := s.Write(ctx, admin, "publication", Mutation{Operation: Replace, RecordID: pub.Records[0].ID, Key: uuid.NewString(), Payload: []byte(data)})
		if err != nil {
			t.Fatal(err)
		}
	}
	const open = `{"key":"one","open":true,"form":{},"schema":{"type":"object","properties":{"answers":{"type":"object","required":["q1"],"additionalProperties":false,"properties":{"q1":{"type":"integer","minimum":0,"maximum":10}}}}}}`
	const valid = `{"key":"one","answers":{"q1":0}}`
	send := func(who Identity, key, data string, want error) WriteResult {
		t.Helper()
		result, err := s.Write(ctx, who, "responses", Mutation{Operation: Insert, Key: key, Payload: []byte(data)})
		if !errors.Is(err, want) {
			t.Fatalf("submit error: got %v, want %v", err, want)
		}
		return result
	}
	for _, collection := range []string{"forms", "responses"} {
		if _, err := s.List(ctx, guest, collection, Filter{}); !errors.Is(err, ErrForbidden) {
			t.Fatalf("guest read %s: %v", collection, err)
		}
	}
	if _, err := s.Write(ctx, guest, "publication", Mutation{Operation: Insert, Key: uuid.NewString(), Payload: []byte(open)}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("guest publication: %v", err)
	}
	send(guest, uuid.NewString(), valid, ErrPublication)
	publish(`{"key":"one","open":true,"form":{},"schema":{"$ref":"https://example.invalid/unavailable"}}`)
	send(guest, uuid.NewString(), valid, ErrPublication)
	publish(open)
	send(admin, uuid.NewString(), valid, ErrForbidden)
	send(guest, uuid.NewString(), `{"key":"one","answers":{}}`, ErrBadRequest)
	send(guest, uuid.NewString(), `{"key":"one","answers":{"q1":11}}`, ErrBadRequest)
	send(guest, uuid.NewString(), `{"key":"two","answers":{"q1":0}}`, ErrPublication)
	if err = s.SetFrozen(ctx, true); err != nil {
		t.Fatal(err)
	}
	send(guest, uuid.NewString(), valid, ErrFrozen)
	if err = s.SetFrozen(ctx, false); err != nil {
		t.Fatal(err)
	}
	key := uuid.NewString()
	receipt := send(guest, key, valid, nil)
	send(guest, uuid.NewString(), valid, ErrQuota)
	for _, who := range []Identity{admin, guest, {System: true, RunID: "first", SessionID: "system"}} {
		for _, op := range []Operation{Replace, Delete} {
			if _, err := s.Write(ctx, who, "responses", Mutation{Operation: op, Key: uuid.NewString(), RecordID: receipt.RecordID, Payload: []byte(valid)}); !errors.Is(err, ErrForbidden) {
				t.Fatalf("mutable result: %v", err)
			}
		}
	}
	publish(`{"open":false,"key":"one"}`)
	send(guest, uuid.NewString(), valid, ErrPublication)
	if replay := send(guest, key, valid, nil); !replay.Replayed || replay.RecordID != receipt.RecordID {
		t.Fatal("lost receipt after close")
	}
	publish(strings.ReplaceAll(open, "one", "two"))
	send(guest, uuid.NewString(), valid, ErrPublication)
	two := strings.ReplaceAll(valid, "one", "two")
	send(guest, uuid.NewString(), two, nil)
	for i := 0; i < 50; i++ {
		send(Identity{RunID: "first", SessionID: fmt.Sprintf("guest-%d", i)}, uuid.NewString(), two, nil)
	}
	if err = s.BeginRun(ctx, "second"); err != nil {
		t.Fatal(err)
	}
	admin.RunID = "second"
	guest.RunID = "second"
	send(guest, uuid.NewString(), two, nil)
	first, err := s.List(ctx, admin, "responses", Filter{Limit: 50})
	if err != nil || len(first.Records) != 50 || first.NextCursor == 0 {
		t.Fatalf("first page: %v, %d records", err, len(first.Records))
	}
	last, err := s.List(ctx, admin, "responses", Filter{Limit: 50, After: first.NextCursor})
	if err != nil || len(last.Records) != 3 || last.NextCursor != 0 || last.Records[2].RunID != "second" {
		t.Fatalf("retention: %v, %d records", err, len(last.Records))
	}
}

func TestSubmissionPolicyRejectsUnsafeCombinations(t *testing.T) {
	const doc = `{"id":"test-site","realtime":{"enabled":true,"admin":{"entry":"admin/index.html"}},"collections":{"source":{"scope":"host_only","admin_can_read":true,"admin_can_write":true},"items":{"scope":"submission","submission_source":"source"}}}`
	if _, err := manifest.Parse([]byte(doc)); err != nil {
		t.Fatal(err)
	}
	for _, pair := range [][2]string{
		{"admin/index.html", "public/index.html"}, {"host_only", "host_private"}, {"host_only", "room_shared"},
		{`"admin_can_write":true`, `"admin_can_write":false`}, {`"submission"`, `"append_only"`},
		{`,"submission_source":"source"`, ""}, {`"submission"`, `"submission","admin_can_write":true`},
		{`"submission"`, `"submission","retention":"per_run"`},
	} {
		if _, err := manifest.Parse([]byte(strings.Replace(doc, pair[0], pair[1], 1))); err == nil {
			t.Errorf("accepted %v", pair)
		}
	}
}
