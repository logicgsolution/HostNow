package realtime

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"hostnow/core/internal/auth"
	"hostnow/core/internal/manifest"
)

func TestLiveGameRules(t *testing.T) {
	correct := 0
	now := time.Now()
	r := &liveRoom{game: &liveGame{}}
	c := checkpoint{gameSet: gameSet{Mode: "speed", Deck: []gameItem{{Question: "Pick one", Choices: []string{"A", "B"}, Seconds: 20, Correct: &correct}}}}
	q := r.itemQuestion(c, now)
	if q == nil || q.Seconds != 5 {
		t.Fatal("sprint clock")
	}
	u := &participant{roomScore: roomScore{roomProfile: roomProfile{ID: "player"}, Streak: 8}}
	q.seen[u.ID] = 150 * time.Millisecond
	pts, ms := r.gamePoints(q, u, 0, now.Add(2600*time.Millisecond))
	if pts != 125 || ms != 2450 {
		t.Fatalf("speed points %d after %d", pts, ms)
	}
	r.game.NoSpeed = true
	r.game.Streak = true
	q.Double = true
	if pts, _ = r.gamePoints(q, u, 0, now); pts != 250 {
		t.Fatal("streak cap and double", pts)
	}
	if pts, _ = r.gamePoints(q, u, 1, now); pts != 20 {
		t.Fatal("double attempt", pts)
	}
	correct = -1
	poll := r.itemQuestion(c, now)
	if pts, _ = r.gamePoints(poll, u, 0, now); pts != 0 {
		t.Fatal("poll", pts)
	}
	r.round = q
	u.Out = true
	choice := 0
	if r.answer(nil, &auth.Session{}, u, roomAction{Choice: &choice, Round: q.ID}, now) != "out" {
		t.Fatal("eliminated player answered")
	}
	u.Out = false
	q.Paused = true
	if r.answer(nil, &auth.Session{}, u, roomAction{Choice: &choice, Round: q.ID}, now) != "paused" {
		t.Fatal("pause")
	}
	q.Paused = false
	if r.answer(nil, &auth.Session{}, u, roomAction{Choice: &choice, Round: q.ID}, q.until) != "late" {
		t.Fatal("receipt extended deadline")
	}
}

func TestLiveGameProjectionAndCode(t *testing.T) {
	r := &liveRoom{game: &liveGame{checkpoint: checkpoint{gameSet: gameSet{Deck: []gameItem{{Question: "unpublished"}}}, Phase: "lobby"}, roster: map[string]bool{}}, users: make(map[string]*participant)}
	private := "ABCD-0123-A123"
	u := &participant{roomScore: roomScore{roomProfile: roomProfile{ID: "P1", Name: "Blue"}}, code: private, digest: digestCode(private)}
	r.users["old"] = u
	r.game.roster[u.ID] = true
	if u.digest != digestCode("abcd0123a123") || u.digest == private {
		t.Fatal("return code digest")
	}
	visible, _ := json.Marshal(r.view())
	if strings.Contains(string(visible), private) || strings.Contains(string(visible), u.digest) || strings.Contains(string(visible), "unpublished") {
		t.Fatal("private roster contents")
	}
	player := &peer{session: &auth.Session{ID: "old", Role: auth.RoleGuest}, connected: true, messages: make(chan any, 3)}
	screen := &peer{session: player.session, display: true, connected: true, messages: make(chan any, 3)}
	h := &Hub{peers: map[string]map[*peer]struct{}{"old": {screen: {}, player: {}}}}
	r.send(h, "old", r.state("old", time.Now()))
	r.send(h, "", roomPacket{"op": "chat"})
	if len(screen.messages) != 0 || len(player.messages) != 2 {
		t.Fatal("display received private event")
	}
	if r.returnPlayer(h, "other", "not-the-code") != "pass" || r.returnPlayer(h, "other", private) != "online" {
		t.Fatal("return to active profile")
	}
	delete(h.peers["old"], player)
	if isOnline(h.peers["old"]) {
		t.Fatal("display counted as player")
	}
	if r.returnPlayer(h, "other", private) != "" || r.users["other"] != u || r.users["old"] != nil {
		t.Fatal("identity transfer")
	}
	if r.gameAction(h, player.session, u, roomAction{Op: "setup"}, false) != "forbidden" {
		t.Fatal("guest controlled game")
	}
}

func TestLiveGameManifestProtectsState(t *testing.T) {
	base := `{"id":"room3","realtime":{"enabled":true,"live_room":true,"live_game":true,"admin":{"entry":"admin/index.html"}},"collections":{"players":{"scope":"host_private","retention":"per_run"},"game_state":{"scope":"host_private","retention":"per_run"},"scores":{"scope":"host_private","admin_can_read":true,"admin_can_write":true},"game_sets":{"scope":"host_private","admin_can_read":true,"admin_can_write":true}}}`
	if _, err := manifest.Parse([]byte(base)); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{`"retention":"persistent"`, `"retention":"per_run","exportable":true`, `"retention":"per_run","admin_can_read":true`} {
		if _, err := manifest.Parse([]byte(strings.Replace(base, `"retention":"per_run"`, bad, 1))); err == nil {
			t.Fatal("accepted exposed state")
		}
	}
}
