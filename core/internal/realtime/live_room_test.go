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

func TestLiveRoomScoringAndChoices(t *testing.T) {
	now := time.Now()
	correct := 1
	action := roomAction{Question: "Pick one", Choices: []string{"A", "B"}, Correct: &correct, Seconds: 20}
	q := makeQuestion(action, &auth.Session{}, now)
	if q == nil || q.points(1, now) != 150 || q.points(1, now.Add(10*time.Second)) != 125 || q.points(1, q.until) != 100 || q.points(0, now) != 10 {
		t.Fatal("unexpected scoring")
	}
	correct = -1
	if poll := makeQuestion(action, &auth.Session{}, now); poll == nil || poll.points(1, now) != 0 {
		t.Fatal("poll awarded points")
	}
	for _, bad := range [][]string{{"A"}, {"A", "a"}, {"A", " "}, {"A", "B", "C", "D", "E"}} {
		action.Choices = bad
		if makeQuestion(action, &auth.Session{}, now) != nil {
			t.Fatal("bad choices accepted", bad)
		}
	}
	if _, valid := roomText("\u200b", 24); valid {
		t.Fatal("invisible name")
	}
}

func TestLiveRoomConsent(t *testing.T) {
	for _, s := range []string{
		`{"id":"x","realtime":{"live_room":true}}`,
		`{"id":"x","realtime":{"enabled":true,"live_room":true,"admin":{"entry":"admin/index.html"}},"collections":{"scores":{"scope":"room_shared","admin_can_read":true,"admin_can_write":true}}}`,
	} {
		if _, err := manifest.Parse([]byte(s)); err == nil {
			t.Fatal("accepted an unsafe room configuration")
		}
	}
}

func TestLiveRoomLifecycle(t *testing.T) {
	m, err := manifest.LoadFile(filepath.Join("..", "..", "..", "examples", "live-presence", "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	paths, err := config.NewPaths(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err = os.MkdirAll(paths.SiteDataDir(m.ID), 0700); err != nil {
		t.Fatal(err)
	}
	db, err := storage.Open(t.Context(), paths, m)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	manager := auth.NewManager(m.ID, m.Name, 100, time.Minute)
	if err = db.BeginRun(t.Context(), manager.RunID()); err != nil {
		t.Fatal(err)
	}
	hub := NewHub(manager, m.Realtime, db)
	defer hub.Shutdown(t.Context())
	r := hub.room
	guest, err := manager.Join("127.0.0.1", manager.RoomToken())
	if err != nil {
		t.Fatal(err)
	}
	player := &peer{session: guest, messages: make(chan any, 32)}
	host := &peer{session: &auth.Session{ID: "gm_demo", RunID: manager.RunID(), Role: auth.RoleGameMaster}, messages: make(chan any, 32)}
	act := func(p *peer, action roomAction) {
		raw, _ := json.Marshal(action)
		r.handle(hub, p, eventFrame{Name: "live_room", Payload: raw})
	}
	act(player, roomAction{Op: "join", Name: "ใบชา", Avatar: 2})
	act(player, roomAction{Op: "chat", Text: "stored chat"})
	if len(r.chat) != 1 || r.chat[0].User.Name != "ใบชา" {
		t.Fatal("chat")
	}
	first := r.seq
	for range recentMessages {
		act(host, roomAction{Op: "chat", Text: "announcement"})
	}
	if len(r.chat) != recentMessages || r.chat[0].Seq != first+1 || r.chat[recentMessages-1].Seq != first+recentMessages || !r.older {
		t.Fatal("chat window does not contain the most recent messages")
	}
	act(player, roomAction{Op: "chat", Text: strings.Repeat("ก", 351)})
	if r.seq != first+recentMessages {
		t.Fatal("accepted overlong chat")
	}
	correct := 1
	ask := roomAction{Op: "ask", Choices: []string{"blue", "green"}, Question: "Colour?", Correct: &correct, Seconds: 60}
	act(player, ask)
	if r.round != nil {
		t.Fatal("guest opened question")
	}
	act(host, ask)
	q := r.round
	if q == nil {
		t.Fatal("admin failed to open question")
	}
	public, _ := json.Marshal(r.state(guest.ID, time.Now()))
	if strings.Contains(string(public), "correct") || strings.Contains(string(public), "gm_demo") {
		t.Fatal("secret in snapshot")
	}
	u := r.users[guest.ID]
	choice := 1
	answer := roomAction{Op: "answer", Round: q.ID, Choice: &choice}
	if err = db.SetFrozen(t.Context(), true); err != nil {
		t.Fatal(err)
	}
	act(player, answer)
	if u.Attempts != 0 || q.Count != 0 {
		t.Fatal("uncommitted answer counted")
	}
	if err = db.SetFrozen(t.Context(), false); err != nil {
		t.Fatal(err)
	}
	act(player, answer)
	choice = 0
	act(player, answer)
	if q.Count != 1 || u.Attempts != 1 || u.Points < 100 || u.Correct != 1 || len(r.publishedScores()) != 0 {
		t.Fatal("duplicate or premature score", u)
	}
	act(player, roomAction{Op: "finish", Round: q.ID})
	if q.Closed {
		t.Fatal("guest finished question")
	}
	act(host, roomAction{Op: "finish", Round: q.ID})
	if !q.Closed || len(r.publishedScores()) != 1 {
		t.Fatal("result missing")
	}
	act(host, ask)
	act(player, answer)
	if r.round.Count != 0 {
		t.Fatal("stale answer")
	}
	answer.Round = r.round.ID
	act(player, answer)
	if u.Attempts != 2 || u.Points < 110 || u.Correct != 1 {
		t.Fatal("cumulative score", u)
	}
	act(host, roomAction{Op: "finish", Round: r.round.ID})
	correct = -1
	act(host, ask)
	answer.Round = r.round.ID
	act(player, answer)
	if u.Attempts != 2 || r.round.Count != 1 {
		t.Fatal("poll changed score")
	}
	if _, err = db.List(t.Context(), storage.Identity{RunID: manager.RunID(), SessionID: guest.ID}, "scores", storage.Filter{}); !errors.Is(err, storage.ErrForbidden) {
		t.Fatal("guest read private history")
	}
	r.close()
	if r.chat != nil || r.round != nil || r.users != nil {
		t.Fatal("room retained in memory")
	}
	if err = db.BeginRun(t.Context(), "next"); err != nil {
		t.Fatal(err)
	}
	rows, err := db.List(t.Context(), storage.Identity{RunID: "next", SessionID: "gm2", GameMaster: true}, "scores", storage.Filter{})
	if err != nil || len(rows.Records) != 1 {
		t.Fatalf("missing history %v %v", rows, err)
	}
	var got roomScore
	if json.Unmarshal(rows.Records[0].Data, &got) != nil || got.Attempts != 2 || got.Points != u.Points {
		t.Fatal("lost scores", got)
	}
}
