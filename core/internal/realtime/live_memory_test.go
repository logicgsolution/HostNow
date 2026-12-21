package realtime

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"hostnow/core/internal/auth"
	"hostnow/core/internal/config"
	"hostnow/core/internal/manifest"
	"hostnow/core/internal/storage"
)

func TestPersistentRoomPrivacy(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "examples", "live-presence", "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{`"admin_can_read":true`, `"admin_can_write":true`, `"exportable":true`, `"gm_can_read":true`} {
		raw := strings.Replace(string(data), `"chat": {`, `"chat": {`+bad+",", 1)
		if _, err := manifest.Parse([]byte(raw)); err == nil {
			t.Fatalf("permitted %s", bad)
		}
	}
	if _, err := manifest.Parse([]byte(`{"id":"test","realtime":{"persistent_room":true}}`)); err == nil {
		t.Fatal("accepted without live game")
	}
}

func TestSavedChatAndRoomScores(t *testing.T) {
	ctx := t.Context()
	m, err := manifest.LoadFile(filepath.Join("..", "..", "..", "examples", "live-presence", "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	paths, err := config.NewPaths(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(paths.SiteDataDir(m.ID), 0700); err != nil {
		t.Fatal(err)
	}
	db, err := storage.Open(ctx, paths, m)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var h *Hub
	var r *liveRoom
	var guest, host *peer
	open := func() {
		t.Helper()
		if h != nil {
			h.Shutdown(ctx)
		}
		mgr := auth.NewManager(m.ID, m.Name, 100, time.Minute)
		if err := db.BeginRun(ctx, mgr.RunID()); err != nil {
			t.Fatal(err)
		}
		h = NewHub(mgr, m.Realtime, db)
		r = h.room
		sess, err := mgr.Join("127.0.0.1", mgr.RoomToken())
		if err != nil {
			t.Fatal(err)
		}
		guest = &peer{session: sess, messages: make(chan any, 64)}
		host = &peer{session: &auth.Session{ID: "gm_saved", RunID: mgr.RunID(), Role: auth.RoleGameMaster}, messages: make(chan any, 64)}
	}
	open()
	defer func() { h.Shutdown(ctx) }()
	act := func(p *peer, action roomAction) {
		raw, _ := json.Marshal(action)
		r.handle(h, p, eventFrame{Name: "live_room", Payload: raw})
	}
	freeze := func(value bool) {
		t.Helper()
		if err := db.SetFrozen(ctx, value); err != nil {
			t.Fatal(err)
		}
	}
	check := func(points, attempts int) {
		t.Helper()
		got := r.totals()
		if attempts == 0 && len(got) == 0 {
			return
		}
		if len(got) != 1 || got[0].Points != points || got[0].Attempts != attempts {
			t.Fatalf("wanted %d / %d, got %+v", points, attempts, got)
		}
	}
	act(guest, roomAction{Op: "join", Name: "ใบชา", Avatar: 1})
	code := r.users[guest.session.ID].code
	claim := roomAction{Op: "return", Code: code}
	act(guest, roomAction{Op: "chat", Text: "first"})
	first := r.chat[0].Seq
	act(host, roomAction{Op: "chat", Text: "second"})
	for _, gm := range []bool{true, false} {
		who := storage.Identity{SessionID: "reader", RunID: r.game.run, GameMaster: gm}
		if _, err := db.List(ctx, who, "chat", storage.Filter{}); !errors.Is(err, storage.ErrForbidden) {
			t.Fatal("chat readable from a Mini App")
		}
		if _, _, err := db.LiveChatPage(ctx, who, 0, 10); !errors.Is(err, storage.ErrForbidden) {
			t.Fatal("raw transcript accessible")
		}
	}
	right, wrong := 0, 1
	ask := roomAction{Op: "ask", Question: "One?", Choices: []string{"yes", "no"}, Seconds: 120, Correct: &right}
	act(host, ask)
	q := r.round.ID
	act(guest, roomAction{Op: "answer", Round: q, Choice: &wrong})
	act(guest, roomAction{Op: "answer", Round: q, Choice: &right})
	check(0, 0)
	act(host, roomAction{Op: "clear_scores", Round: q})
	if r.round == nil || r.round.Count != 1 {
		t.Fatal("cleared during play")
	}
	open()
	act(guest, claim)
	if len(r.chat) != 2 || r.round == nil || !r.round.Paused || r.round.Count != 1 {
		t.Fatal("restart did not restore the paused question and chat")
	}
	check(0, 0)
	act(host, roomAction{Op: "finish", Round: q})
	check(10, 1)
	act(host, ask)
	q = r.round.ID
	act(guest, roomAction{Op: "answer", Round: q, Choice: &wrong})
	act(host, roomAction{Op: "finish", Round: q})
	check(20, 2)
	for _, p := range []*peer{guest, host} {
		if p == host {
			freeze(true)
		}
		for _, op := range []string{"remove", "clear_chat", "clear_scores", "end_room"} {
			act(p, roomAction{Op: op, Seq: first, Round: q})
		}
		if len(r.chat) != 2 || r.game.Phase != "reveal" {
			t.Fatal("unauthorized/frozen room change")
		}
		check(20, 2)
	}
	act(host, roomAction{Op: "chat", Text: "blocked"})
	if len(r.chat) != 2 {
		t.Fatal("acknowledged uncommitted message")
	}
	freeze(false)
	act(host, roomAction{Op: "remove", Seq: first})
	open()
	act(guest, claim)
	if len(r.chat) != 1 || r.chat[0].Text != "second" {
		t.Fatal("deleted line restored")
	}
	check(20, 2)
	act(host, roomAction{Op: "end_room", Round: q})
	open()
	act(guest, claim)
	if len(r.chat) != 0 || r.game.Phase != "closed" || r.users[guest.session.ID] != nil {
		t.Fatal("room did not stay closed")
	}
	check(20, 2)
	act(host, roomAction{Op: "reopen_room"})
	act(guest, claim)
	act(guest, roomAction{Op: "chat", Text: "keep this"})
	act(host, roomAction{Op: "clear_scores"})
	open()
	act(guest, claim)
	check(0, 0)
	if len(r.chat) != 1 || r.chat[0].Text != "keep this" || r.round != nil {
		t.Fatal("incorrect score-only clear")
	}
	act(host, roomAction{Op: "clear_chat"})
	open()
	act(guest, claim)
	if len(r.chat) != 0 || r.older {
		t.Fatal("cleared chat reappeared")
	}
}
