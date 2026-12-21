package realtime

import (
	"encoding/json"
	"fmt"
	"slices"
	"testing"
)

func TestMoonSurplus(t *testing.T) {
	for n := 4; n <= 24; n++ {
		majority := n/2 + 1
		decks := []map[string]int{
			{"wolf": 1, "villager": 47},
			{"wolf": 48 - majority, "villager": majority},
			{"alpha": 1, "wolf": 12, "minion": 1, "doctor": 1, "seer": 1, "villager": 32},
		}
		for _, pool := range decks {
			g := newMoonGame()
			for i := 0; i < n; i++ {
				key := fmt.Sprint("s", i)
				if g.join(key, false, moonCommand{Name: key}) != "" {
					t.Fatal("join")
				}
			}
			if err := g.command(moonHost, true, moonCommand{Op: "deal", Turn: g.turn, Mode: "classic", Seconds: 30, Deck: pool}); err != "" {
				t.Fatalf("deal %d seats: %s", n, err)
			}
			pick := func(owner string, slot int) string {
				return g.command(owner, false, moonCommand{Op: "pick", Turn: g.turn, Target: slot})
			}
			if len(g.deck) != n || len(g.taken) != 48 || pick("s0", 49) != "card" || pick("s0", 48) != "" || pick("s0", 1) != "card" || pick("s1", 48) != "card" {
				t.Fatal("exactly one valid pick per player and per position")
			}
			v := g.view("s1", nil)
			if v["drawn"] != 1 || !v["pile"].([]bool)[47] || g.canInspect(moonHost) {
				t.Fatal("draw view")
			}
			checkMoonHidden(t, v)
			g.advance() // Timeout deals to unserved seats only.
			if g.phase != "classic" || g.deck != nil || g.taken != nil || g.seats[0].card != 48 {
				t.Fatal("surplus kept the game in draw or changed a claimed position")
			}
			if !g.canInspect(moonHost) || g.canInspect("s0") {
				t.Fatal("narrator access")
			}
			actual := map[string]int{}
			seen := map[int]bool{}
			for _, s := range g.assignments() {
				actual[s.Role]++
				if actual[s.Role] > pool[s.Role] || s.Card < 1 || s.Card > 48 || seen[s.Card] {
					t.Fatal("invalid assignment")
				}
				seen[s.Card] = true
			}
			wolves := actual["wolf"] + actual["alpha"]
			if len(seen) != n || wolves < 1 || 2*(wolves+actual["minion"]) >= n {
				t.Fatal("unplayable hand")
			}
			inPlay := g.view(moonHost, nil)["inPlay"].(map[string]int)
			for role := range pool {
				if inPlay[role] != actual[role] {
					t.Fatal("narrator called a spare role")
				}
			}
		}
	}
	for _, bad := range []map[string]int{
		{"wolf": 1, "villager": 48}, {"villager": 2, "wolf": 1}, {"villager": 48},
		{"wolf": 4, "minion": 1, "villager": 2}, {"wolf": 1, "villager": 3, "seer": 2},
	} {
		if _, err := moonCards(bad, 4); err == "" {
			t.Fatal("invalid recipe accepted")
		}
	}
}

func checkMoonHidden(t *testing.T, v map[string]any) {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var wire struct {
		Seats []map[string]any
		Me    map[string]any
	}
	if err = json.Unmarshal(raw, &wire); err != nil {
		t.Fatal(err)
	}
	for _, s := range wire.Seats {
		for field := range s {
			if !slices.Contains([]string{"id", "name", "avatar", "alive", "online"}, field) {
				t.Fatalf("public seat exposes %s", field)
			}
		}
	}
	for _, key := range []string{"wolves", "lover", "clue", "target", "second", "shooter", "exiled", "inPlay"} {
		if wire.Me[key] != nil || v[key] != nil {
			t.Fatalf("private relationship exposed via %s", key)
		}
	}
}

func TestMoonPrivacyThroughResult(t *testing.T) {
	for _, mode := range []string{"classic", "auto"} {
		g := moonFixture("wolf", "seer", "villager", "hunter")
		g.mode = mode
		for _, s := range g.seats {
			s.card = 10 + s.id
		}
		if mode == "classic" {
			g.change("classic")
		}
		check := func() {
			t.Helper()
			for _, viewer := range []string{"spectator", g.seat(1).owner, g.seat(4).owner, moonHost} {
				me := g.player(viewer)
				can := viewer == moonHost && me == nil && g.phase != "lobby"
				if g.canInspect(viewer) != can {
					t.Fatalf("access %s %s", mode, g.phase)
				}
				v := g.view(viewer, nil)
				if can && g.phase == "classic" {
					continue
				}
				checkMoonHidden(t, v)
				if me == nil && v["me"] != nil {
					t.Fatal("unseated user received a hand")
				}
				if me != nil {
					own := v["me"].(map[string]any)
					if own["role"] != me.role || own["card"] != me.card {
						t.Fatal("private card lost")
					}
				}
				if g.phase == "over" && !can {
					seats := v["seats"].([]moonPublicSeat)
					if me == nil && len(seats) != 0 || me != nil && (len(seats) != 1 || seats[0].ID != me.id) {
						t.Fatal("recap exposed another seat")
					}
				}
			}
		}
		check()
		if mode == "auto" {
			g.seat(3).owner = moonHost
			check()
			g.eliminate(4)
			g.settle("discuss")
			if g.view(g.seat(2).owner, nil)["phase"] != "resolve" {
				t.Fatal("named role in public phase")
			}
			check()
		}
		g.end("town")
		check()
		if g.command(moonHost, true, moonCommand{Op: "reset", Turn: g.turn}) != "" {
			t.Fatal("reset")
		}
		check()
		for _, p := range g.seats {
			if p.role != "" || p.card != 0 {
				t.Fatal("card carried into next round")
			}
		}
	}
}

func TestMoonPrivateChoices(t *testing.T) {
	g := moonFixture("wolf", "alpha", "seer", "minion", "cupid", "villager", "villager", "villager")
	options := g.view(g.seat(2).owner, nil)["me"].(map[string]any)["options"].(map[string][]int)
	for _, move := range []string{"hunt", "turn"} {
		if !slices.Equal(options[move], []int{1, 3, 4, 5, 6, 7, 8}) {
			t.Fatal("pack identifiable by missing targets")
		}
	}
	for _, pair := range [][2]int{{1, 0}, {1, 1}, {1, 3}, {3, 2}} {
		if g.legal(g.seat(3), moonCommand{Move: "see", Target: pair[0], Second: pair[1]}) {
			t.Fatal("invalid pair")
		}
	}
	moonDo(t, g, 2, "hunt", 1)
	for _, a := range []struct {
		id   int
		move string
		a, b int
	}{{3, "see", 2, 6}, {5, "link", 6, 7}} {
		if g.command(g.seat(a.id).owner, false, moonCommand{Turn: g.turn, Op: "act", Move: a.move, Target: a.a, Second: a.b}) != "" {
			t.Fatal("pair action")
		}
	}
	g.advance()
	if g.living() != 8 {
		t.Fatal("friendly hunt should miss")
	}
	for _, p := range g.seats {
		v := g.view(p.owner, nil)
		checkMoonHidden(t, v)
		me := v["me"].(map[string]any)
		if (me["trace"] == true) != (p.id == 3) || (me["bonded"] == true) != (p.id == 6 || p.id == 7) || (me["packSize"] == 2) != (p.id == 4) {
			t.Fatal("wrong private clue")
		}
	}
}
