package realtime

import (
	"encoding/json"
	"sync"
	"time"

	"hostnow/core/internal/auth"
)

// Only this table owns the secret game. No role map, unclaimed card or
// ballot is copied into a Store collection, backup, or shared event.
type moonTable struct {
	mu       sync.Mutex
	game     moonGame
	deadline time.Time
	timer    *time.Timer
	stopped  bool
}

func newMoonTable() *moonTable { return &moonTable{game: newMoonGame()} }

const moonHost = ":organizer"

func moonIdentity(p *peer) string {
	// The control panel can be closed and reopened with a fresh GM capability.
	if p.session.Role == auth.RoleGameMaster {
		return moonHost
	}
	return p.session.ID
}
func (t *moonTable) close() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.stopped = true
	if t.timer != nil {
		t.timer.Stop()
	}
	t.game = moonGame{}
}
func (t *moonTable) disconnect(h *Hub, p *peer) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if !t.stopped && t.game.player(moonIdentity(p)) != nil {
		t.push(h, nil)
	}
}
func (t *moonTable) schedule(h *Hub) {
	if t.timer != nil {
		t.timer.Stop()
		t.timer = nil
	}
	g := &t.game
	seconds := g.seconds
	t.deadline = time.Time{}
	switch g.phase {
	case "draw":
		seconds = 60
	case "night", "discuss":
	case "vote", "shot":
		seconds = 30
	default:
		return
	}
	turn := g.turn
	delay := time.Duration(seconds) * time.Second
	t.deadline = time.Now().Add(delay)
	t.timer = time.AfterFunc(delay, func() {
		t.mu.Lock()
		defer t.mu.Unlock()
		if t.stopped || turn != t.game.turn {
			return
		}
		t.game.advance()
		t.schedule(h)
		t.push(h, nil)
	})
}
func (t *moonTable) handle(h *Hub, p *peer, event eventFrame) {
	if p.session.Role != auth.RoleGameMaster {
		if p.session.Role != auth.RoleGuest {
			return
		}
		if _, ok := h.auth.ValidateSession(p.session.Token); !ok {
			return
		}
	}
	var c moonCommand
	fail := func(code string) { p.enqueue(eventError{Type: "error", Code: code}) }
	if event.Name != "moon" || event.SessionID != "" || json.Unmarshal(event.Payload, &c) != nil {
		fail("denied")
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.stopped {
		return
	}
	select {
	case <-p.session.Done():
		return
	default:
	}
	g := &t.game
	if !t.deadline.IsZero() && !time.Now().Before(t.deadline) {
		g.advance()
		t.schedule(h)
		t.push(h, nil)
	}
	key := moonIdentity(p)
	if c.Op == "map" {
		// An unseated Auto organizer must explicitly open the private map.
		// The response belongs only to the tab that requested it.
		if !g.canInspect(key) || c.Turn != g.turn {
			fail("denied")
			return
		}
		data, err := json.Marshal(map[string]any{"turn": g.turn, "seats": g.assignments()})
		if err == nil {
			p.enqueue(eventFrame{Type: "event", Name: "moon_map", Payload: data})
		}
		return
	}
	if c.Op == "sync" {
		// A returning seat changes presence once. Further refreshes from the
		// same socket should not trigger a redraw on everybody's device.
		first := !p.moonSynced
		p.moonSynced = true
		if first && g.player(key) != nil {
			t.push(h, nil)
		} else {
			t.push(h, p)
		}
		return
	}
	if c.Op == "deal" && key == moonHost {
		_, online := moonPeers(h)
		for _, s := range g.seats {
			if !online[s.owner] {
				fail("offline")
				return
			}
		}
	}
	turn := g.turn
	if code := g.command(key, key == moonHost, c); code != "" {
		fail(code)
		t.push(h, p)
		return
	}
	if turn != g.turn {
		t.schedule(h)
	}
	t.push(h, nil)
}

func moonPeers(h *Hub) ([]*peer, map[string]bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	var list []*peer
	online := make(map[string]bool)
	for _, tabs := range h.peers {
		for p := range tabs {
			if !p.connected {
				continue
			}
			select {
			case <-p.session.Done():
				continue
			default:
			}
			list = append(list, p)
			online[moonIdentity(p)] = true
		}
	}
	return list, online
}
func (t *moonTable) push(h *Hub, only *peer) {
	tabs, online := moonPeers(h)
	for _, p := range tabs {
		if only != nil && only != p {
			continue
		}
		view := t.game.view(moonIdentity(p), online)
		if !t.deadline.IsZero() {
			view["remaining"] = max(0, time.Until(t.deadline).Milliseconds())
		}
		data, err := json.Marshal(view)
		if err == nil {
			p.enqueue(eventFrame{Type: "event", Name: "moon", Payload: data})
		}
	}
}

type moonPublicSeat struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Avatar int    `json:"avatar"`
	Online bool   `json:"online"`
	Alive  bool   `json:"alive"`
	Card   int    `json:"card,omitempty"`
	Role   string `json:"role,omitempty"`
}

func (g *moonGame) canInspect(key string) bool {
	return key == moonHost && g.player(key) == nil && g.phase != "lobby" && g.phase != "draw"
}
func (g *moonGame) assignments() []moonPublicSeat {
	out := make([]moonPublicSeat, 0, len(g.seats))
	for _, p := range g.seats {
		out = append(out, moonPublicSeat{ID: p.id, Name: p.name, Avatar: p.avatar, Alive: p.alive, Card: p.card, Role: p.role})
	}
	return out
}
func (g *moonGame) view(key string, online map[string]bool) map[string]any {
	me := g.player(key)
	admin := key == moonHost
	// Only the unseated organizer can inspect the role map. In particular
	// neither a playing host nor a returning guest gains access at game over.
	moderator := admin && me == nil
	phase := g.phase
	if phase == "shot" && !moderator {
		phase = "resolve"
	}
	roster := make([]moonPublicSeat, 0, len(g.seats))
	v := map[string]any{
		"protocol": 2, "admin": admin, "turn": g.turn, "round": g.round, "phase": phase, "mode": g.mode,
		"day": g.day, "seconds": g.seconds, "winner": g.winner, "ready": len(g.decisions),
		"players": len(g.seats),
	}
	if phase == "discuss" || phase == "night" {
		v["fallen"] = g.fallen
	}
	if admin {
		v["canMap"] = g.canInspect(key)
		v["counts"] = g.counts
	}
	if phase == "draw" {
		// Slot order is numerical, never player order. There is no join key
		// from a public seat to the face-down cards.
		v["pile"] = append([]bool(nil), g.taken...)
		v["drawn"] = len(g.seats) - len(g.deck)
	}
	active := map[string]int{}
	livingWolves := 0
	for _, p := range g.seats {
		s := moonPublicSeat{ID: p.id, Name: p.name, Avatar: p.avatar, Online: online[p.owner], Alive: p.alive}
		if p.alive && isWolf(p.role) {
			livingWolves++
		}
		if moderator && phase == "classic" {
			s.Card, s.Role = p.card, p.role
			active[p.role]++
		}
		if phase != "over" || moderator || p == me {
			roster = append(roster, s)
		}
	}
	if moderator && len(active) > 0 {
		v["inPlay"] = active
	}
	v["seats"] = roster
	if me != nil {
		_, done := g.decisions[me.id]
		self := map[string]any{"id": me.id, "role": me.role, "card": me.card, "alive": me.alive, "done": done}
		if g.mode == "auto" {
			if me.role == "minion" && phase != "draw" {
				self["packSize"] = livingWolves
			}
			if me.lover != 0 {
				self["bonded"] = true
			}
			if me.role == "seer" && me.checkedPair {
				self["trace"] = me.packTrace
			}
			options := make(map[string][]int)
			for _, move := range g.moves(me) {
				options[move] = []int{}
				if move == "skip" || move == "heal" {
					continue
				}
				for _, p := range g.seats {
					if (move == "link" && p.alive) || (move == "see" && p.alive && p != me) || g.legal(me, moonCommand{Move: move, Target: p.id}) {
						options[move] = append(options[move], p.id)
					}
				}
			}
			self["options"] = options
		}
		v["me"] = self
	}
	return v
}
