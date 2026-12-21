package realtime

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"hostnow/core/internal/manifest"
)

func moonFixture(roles ...string) *moonGame {
	g := newMoonGame()
	g.mode = "auto"
	g.phase = "night"
	g.day = 1
	g.decisions = make(map[int]moonCommand)
	for i, r := range roles {
		g.seats = append(g.seats, &moonSeat{id: i + 1, owner: fmt.Sprintf("session-secret-%d", i), role: r, alive: true})
	}
	return &g
}
func moonDo(t *testing.T, g *moonGame, id int, move string, target int) {
	t.Helper()
	if msg := g.command(g.seat(id).owner, false, moonCommand{Op: "act", Move: move, Turn: g.turn, Target: target}); msg != "" {
		t.Fatalf("%s in %s: %s", move, g.phase, msg)
	}
}
func TestMoonDealAndPrivacy(t *testing.T) {
	for _, mode := range []string{"auto", "classic"} {
		g := newMoonGame()
		act := func(key, op string, c moonCommand, want string) {
			t.Helper()
			c.Op = op
			c.Turn = g.turn
			if err := g.command(key, key == moonHost, c); err != want {
				t.Fatalf("%s got %q want %q", op, err, want)
			}
		}
		act(moonHost, "mode", moonCommand{Mode: mode}, "")
		first := "first"
		if mode == "auto" {
			first = moonHost
		} else {
			act(moonHost, "join", moonCommand{Name: "Narrator"}, "seat")
		}
		owners := []string{first, "two", "three", "four"}
		for i, key := range owners {
			act(key, "join", moonCommand{Name: fmt.Sprint("Player", i)}, "")
		}
		act("two", "deal", moonCommand{}, "denied")
		act("two", "leave", moonCommand{}, "")
		act("two", "join", moonCommand{Name: "PLAYER3"}, "taken")
		act("two", "join", moonCommand{Name: "Player1"}, "")
		act(moonHost, "deal", moonCommand{Deck: map[string]int{"wolf": 2, "seer": 1, "villager": 1}, Mode: mode, Seconds: 30}, "balance")
		want := map[string]int{"wolf": 1, "villager": 1, "doctor": 1, "seer": 1}
		act(moonHost, "deal", moonCommand{Deck: want, Mode: mode, Seconds: 30}, "")
		act(first, "pick", moonCommand{Target: 2}, "")
		act("two", "pick", moonCommand{Target: 2}, "card")
		act(first, "pick", moonCommand{Target: 4}, "card")
		act("two", "pick", moonCommand{Target: 1}, "")
		g.advance()
		got := map[string]int{}
		for _, s := range g.seats {
			got[s.role]++
			if g.view(s.owner, nil)["me"].(map[string]any)["role"] != s.role {
				t.Fatal("missing card on sync")
			}
		}
		for r, n := range want {
			if got[r] != n {
				t.Fatal("deck mismatch")
			}
		}
		for _, key := range append(owners, moonHost, "unseated") {
			for _, s := range g.view(key, nil)["seats"].([]moonPublicSeat) {
				if (s.Role != "") != (key == moonHost && mode == "classic") {
					t.Fatalf("unexpected reveal for %s", key)
				}
			}
		}
		act(moonHost, "mode", moonCommand{Mode: "classic"}, "mode")
		if mode == "auto" {
			act(moonHost, "mark", moonCommand{Target: 1}, "denied")
			act(moonHost, "finish", moonCommand{Move: "town"}, "denied")
		} else {
			act(moonHost, "mark", moonCommand{Target: 1}, "")
			if g.seat(1).alive {
				t.Fatal("mark")
			}
			act(moonHost, "finish", moonCommand{Move: "town"}, "")
			if g.winner != "town" {
				t.Fatal("winner")
			}
		}
		old := g.turn
		act(moonHost, "reset", moonCommand{}, "")
		if g.phase != "lobby" || g.round != 2 || g.seat(1).role != "" || g.counts != nil || g.deck != nil {
			t.Fatal("old role after reset")
		}
		if g.command(moonHost, true, moonCommand{Op: "kick", Target: 1, Turn: old}) != "stale" {
			t.Fatal("stale command")
		}
	}
}
func TestMoonNightAndBallot(t *testing.T) {
	g := moonFixture("wolf", "doctor", "seer", "villager", "guard")
	moonDo(t, g, 1, "hunt", 3)
	moonDo(t, g, 2, "protect", 3)
	if g.command(g.seat(3).owner, false, moonCommand{Op: "act", Turn: g.turn, Move: "see", Target: 1, Second: 2}) != "" {
		t.Fatal("pair inspection")
	}
	moonDo(t, g, 5, "protect", 2)
	if g.legal(g.seat(1), moonCommand{Move: "hunt", Target: 4}) {
		t.Fatal("double action")
	}
	moonDo(t, g, 4, "skip", 0)
	if g.phase != "discuss" || g.living() != 5 || !g.seat(3).packTrace {
		t.Fatal("night")
	}
	g.advance()
	moonDo(t, g, 1, "vote", 2)
	moonDo(t, g, 2, "vote", 1)
	g.advance()
	if g.phase != "night" || g.exiled != 0 || g.day != 2 {
		t.Fatal("tie should spare everyone")
	}
	if g.legal(g.seat(5), moonCommand{Move: "protect", Target: 2}) {
		t.Fatal("guard on consecutive nights")
	}
	moonDo(t, g, 1, "hunt", 4)
	g.advance()
	g.advance()
	if g.seat(4).alive || g.legal(g.seat(4), moonCommand{Move: "vote", Target: 1}) {
		t.Fatal("eliminated player voted")
	}
	moonDo(t, g, 3, "vote", 1)
	g.advance()
	if g.winner != "town" {
		t.Fatal("expected town win")
	}
}
func TestMoonSpecialPowers(t *testing.T) {
	g := moonFixture("alpha", "minion", "witch", "villager", "villager", "seer", "doctor")
	moonDo(t, g, 1, "turn", 4)
	moonDo(t, g, 3, "heal", 0)
	g.advance()
	if g.seat(1).turned || g.seat(4).role == "wolf" || !g.seat(3).healUsed {
		t.Fatal("healing")
	}
	g.advance()
	g.advance()
	moonDo(t, g, 1, "turn", 4)
	moonDo(t, g, 3, "poison", 2)
	g.advance()
	if !g.seat(1).turned || g.seat(4).role != "wolf" || g.seat(2).alive || !g.seat(3).poisonUsed {
		t.Fatal("conversion and poison")
	}
	g = moonFixture("wolf", "cupid", "hunter", "villager", "villager")
	if g.command(g.seat(2).owner, false, moonCommand{Op: "act", Turn: g.turn, Move: "link", Target: 3, Second: 4}) != "" {
		t.Fatal("link")
	}
	moonDo(t, g, 1, "hunt", 4)
	g.advance()
	if g.phase != "shot" || g.seat(3).alive || g.seat(4).alive {
		t.Fatal("pair and hunter")
	}
	moonDo(t, g, 3, "shoot", 1)
	if g.winner != "town" {
		t.Fatal("hunter")
	}
	g = moonFixture("wolf", "jester", "doctor", "villager")
	g.advance()
	g.advance()
	moonDo(t, g, 3, "vote", 2)
	g.advance()
	if g.winner != "jester" {
		t.Fatal("jester")
	}
	g = moonFixture("wolf", "killer", "villager", "doctor")
	moonDo(t, g, 2, "strike", 1)
	moonDo(t, g, 1, "hunt", 3)
	g.advance()
	if g.phase != "discuss" {
		t.Fatal("killer still alive")
	}
	g.advance()
	g.advance()
	moonDo(t, g, 2, "strike", 4)
	g.advance()
	if g.winner != "killer" {
		t.Fatal("killer")
	}
	g = moonFixture("wolf", "minion", "villager", "doctor", "seer")
	moonDo(t, g, 1, "hunt", 3)
	g.advance()
	if g.winner != "pack" {
		t.Fatal("wolf parity")
	}
}
func TestMoonNoSecretOnWire(t *testing.T) {
	g := moonFixture("wolf", "seer", "villager", "witch")
	moonDo(t, g, 1, "hunt", 2)
	for _, viewer := range []string{"spectator", moonHost, g.seat(3).owner} {
		payload, _ := json.Marshal(g.view(viewer, nil))
		for _, secret := range []string{"session-secret-", `"wolf"`, `"seer"`, `"witch"`, "hunt", "target"} {
			if strings.Contains(string(payload), secret) {
				t.Fatal("private details in seat view")
			}
		}
	}
}
func TestMoonRoutingRequiresIsolation(t *testing.T) {
	for _, realtime := range []string{
		`{"moon_village":true}`,
		`{"enabled":true,"moon_village":true,"admin":{"entry":"public/admin.html"}}`,
		`{"enabled":true,"moon_village":true,"admin":{"entry":"admin/index.html","guest_events":["moon"]}}`,
	} {
		if _, err := manifest.Parse([]byte(`{"id":"moon-test","realtime":` + realtime + `}`)); err == nil {
			t.Fatal("bad routing allowed")
		}
	}
}
