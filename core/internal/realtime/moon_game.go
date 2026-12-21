package realtime

import (
	"crypto/rand"
	"math/big"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The table lives only for this hosting run. None of these internal structs
// is a network message. The serializer in moon_table.go projects a single seat.
type moonSeat struct {
	id                           int
	owner, name                  string
	avatar                       int
	role                         string
	card                         int
	alive                        bool
	lover, guarded               int
	healUsed, poisonUsed, turned bool
	checkedPair, packTrace       bool
}
type moonCommand struct {
	Op      string         `json:"op"`
	Turn    int            `json:"turn"`
	Name    string         `json:"name"`
	Avatar  int            `json:"avatar"`
	Mode    string         `json:"mode"`
	Deck    map[string]int `json:"deck"`
	Seconds int            `json:"seconds"`
	Move    string         `json:"move"`
	Target  int            `json:"target"`
	Second  int            `json:"second"`
}
type moonGame struct {
	seats                             []*moonSeat
	nextID, turn, round, day, seconds int
	phase, mode, winner               string
	deck                              []string
	taken                             []bool
	counts                            map[string]int
	decisions                         map[int]moonCommand
	fallen                            []int
	exiled, shooter                   int
	afterShot                         string
}

func newMoonGame() moonGame {
	return moonGame{phase: "lobby", mode: "classic", round: 1, turn: 1, seconds: 60}
}
func (g *moonGame) seat(id int) *moonSeat {
	for _, p := range g.seats {
		if p.id == id {
			return p
		}
	}
	return nil
}
func (g *moonGame) player(key string) *moonSeat {
	for _, p := range g.seats {
		if p.owner == key {
			return p
		}
	}
	return nil
}
func isWolf(r string) bool { return r == "wolf" || r == "alpha" }
func pack(r string) bool   { return isWolf(r) || r == "minion" }

func (g *moonGame) change(phase string) {
	g.turn++
	g.phase = phase
	g.decisions = make(map[int]moonCommand)
}
func (g *moonGame) join(key string, admin bool, c moonCommand) string {
	if g.phase != "lobby" || g.player(key) != nil || admin && g.mode != "auto" {
		return "seat"
	}
	if len(g.seats) >= 24 {
		return "full"
	}
	name := strings.Join(strings.Fields(c.Name), " ")
	if name == "" || utf8.RuneCountInString(name) > 20 || strings.IndexFunc(name, func(r rune) bool { return unicode.IsControl(r) || unicode.In(r, unicode.Bidi_Control) }) >= 0 || c.Avatar < 0 || c.Avatar >= 12 {
		return "name"
	}
	for _, p := range g.seats {
		if strings.EqualFold(name, p.name) {
			return "taken"
		}
	}
	g.nextID++
	g.seats = append(g.seats, &moonSeat{id: g.nextID, name: name, owner: key, avatar: c.Avatar, alive: true})
	return ""
}
func (g *moonGame) remove(id int) string {
	for i, p := range g.seats {
		if p.id == id {
			g.seats = append(g.seats[:i], g.seats[i+1:]...)
			return ""
		}
	}
	return "seat"
}

const moonDeckLimit = 48

// Count physical subsets of a 48-card pool. Even C(48,24) fits in int64.
func moonWays(n, k int) int64 {
	if k < 0 || k > n {
		return 0
	}
	return new(big.Int).Binomial(int64(n), int64(k)).Int64()
}
func moonShuffle(cards []string) bool {
	for i := len(cards) - 1; i > 0; i-- {
		j, err := rand.Int(rand.Reader, big.NewInt(int64(i+1)))
		if err != nil {
			return false
		}
		cards[i], cards[j.Int64()] = cards[j.Int64()], cards[i]
	}
	return true
}

// Sample a playable hand without replacement. Weight each possible number of
// wolves and minions by its number of physical subsets. This avoids both
// repeatedly reshuffling an unlikely deck and biasing the last player.
func moonCards(counts map[string]int, total int) ([]string, string) {
	if total < 4 || total > 24 {
		return nil, "size"
	}
	var wolves, others []string
	size := 0
	for role, n := range counts {
		switch role {
		case "villager", "wolf":
		case "seer", "doctor", "guard", "hunter", "witch", "cupid", "alpha", "minion", "jester", "killer":
			if n > 1 {
				return nil, "deck"
			}
		default:
			return nil, "deck"
		}
		if n < 0 || n > moonDeckLimit-size {
			return nil, "size"
		}
		size += n
		for range n {
			if isWolf(role) {
				wolves = append(wolves, role)
			} else if role != "minion" {
				others = append(others, role)
			}
		}
	}
	if size < total {
		return nil, "size"
	}
	type mix struct {
		wolves, minion int
		end            int64
	}
	var mixes []mix
	var ways int64
	for m := 0; m <= counts["minion"]; m++ {
		for w := 1; w <= len(wolves) && 2*(w+m) < total; w++ {
			k := moonWays(len(wolves), w) * moonWays(len(others), total-w-m)
			if k > 0 {
				ways += k
				mixes = append(mixes, mix{w, m, ways})
			}
		}
	}
	if ways == 0 {
		return nil, "balance"
	}
	roll, err := rand.Int(rand.Reader, big.NewInt(ways))
	if err != nil || !moonShuffle(wolves) || !moonShuffle(others) {
		return nil, "shuffle"
	}
	for _, m := range mixes {
		if roll.Int64() >= m.end {
			continue
		}
		hand := make([]string, 0, total)
		hand = append(hand, wolves[:m.wolves]...)
		if m.minion == 1 {
			hand = append(hand, "minion")
		}
		hand = append(hand, others[:total-m.wolves-m.minion]...)
		if !moonShuffle(hand) {
			return nil, "shuffle"
		}
		return hand, ""
	}
	return nil, "balance"
}
func (g *moonGame) command(key string, admin bool, c moonCommand) string {
	if c.Turn != g.turn {
		return "stale"
	}
	p := g.player(key)
	switch c.Op {
	case "join":
		return g.join(key, admin, c)
	case "leave":
		if g.phase != "lobby" || p == nil {
			return "seat"
		}
		return g.remove(p.id)
	case "pick":
		if g.phase != "draw" || p == nil || p.card != 0 || c.Target < 1 || c.Target > len(g.taken) || g.taken[c.Target-1] {
			return "card"
		}
		g.give(p, c.Target)
		if len(g.deck) == 0 {
			g.begin()
		}
		return ""
	case "act":
		if p == nil || g.mode != "auto" || !g.legal(p, c) {
			return "move"
		}
		g.decisions[p.id] = moonCommand{Move: c.Move, Target: c.Target, Second: c.Second}
		if g.phase == "shot" || len(g.decisions) == g.living() {
			g.advance()
		}
		return ""
	}
	if !admin {
		return "denied"
	}
	switch c.Op {
	case "mode":
		if g.phase != "lobby" || p != nil || c.Mode != "auto" && c.Mode != "classic" {
			return "mode"
		}
		if g.mode != c.Mode {
			g.mode = c.Mode
			g.change("lobby")
		}
	case "kick":
		if g.phase != "lobby" {
			return "seat"
		}
		return g.remove(c.Target)
	case "deal":
		if g.phase != "lobby" || c.Mode != g.mode || c.Seconds != 30 && c.Seconds != 60 && c.Seconds != 90 && c.Seconds != 120 {
			return "mode"
		}
		deck, err := moonCards(c.Deck, len(g.seats))
		if err != "" {
			return err
		}
		g.seconds = c.Seconds
		g.counts = c.Deck
		g.deck = deck
		size := 0
		for _, n := range c.Deck {
			size += n
		}
		g.taken = make([]bool, size)
		g.change("draw")
	case "fill":
		if g.phase != "draw" {
			return "stale"
		}
		g.advance()
	case "discussed":
		if g.phase != "discuss" {
			return "stale"
		}
		g.advance()
	case "mark":
		if g.phase != "classic" || g.mode != "classic" {
			return "denied"
		}
		q := g.seat(c.Target)
		if q == nil {
			return "seat"
		}
		q.alive = !q.alive
	case "finish":
		if g.phase != "classic" || g.mode != "classic" {
			return "denied"
		}
		switch c.Move {
		case "town", "pack", "killer", "jester", "draw":
			g.end(c.Move)
		default:
			return "move"
		}
	case "reset":
		if g.phase == "lobby" {
			return "stale"
		}
		next := newMoonGame()
		next.nextID = g.nextID
		next.mode = g.mode
		next.turn = g.turn + 1
		next.round = g.round + 1
		next.seconds = g.seconds
		for _, s := range g.seats {
			next.seats = append(next.seats, &moonSeat{id: s.id, name: s.name, avatar: s.avatar, owner: s.owner, alive: true})
		}
		*g = next
	default:
		return "denied"
	}
	return ""
}
func (g *moonGame) give(p *moonSeat, n int) {
	// Positions are anonymous claims on the shared pile. Bind a position
	// to a hidden role only when chosen, even for positions beyond seat count.
	i := (n - 1) % len(g.deck)
	p.role, p.card = g.deck[i], n
	g.taken[n-1] = true
	g.deck[i] = g.deck[len(g.deck)-1]
	g.deck = g.deck[:len(g.deck)-1]
}
func (g *moonGame) begin() {
	g.deck = nil
	g.taken = nil
	if g.mode == "classic" {
		g.change("classic")
		return
	}
	g.day = 1
	g.change("night")
}
func (g *moonGame) living() int {
	n := 0
	for _, p := range g.seats {
		if p.alive {
			n++
		}
	}
	return n
}
func (g *moonGame) end(team string) {
	g.winner = team
	g.change("over")
}
func (g *moonGame) advance() {
	switch g.phase {
	case "draw":
		i := 0
		for _, p := range g.seats {
			if p.card != 0 {
				continue
			}
			for g.taken[i] {
				i++
			}
			g.give(p, i+1)
		}
		g.begin()
	case "night":
		g.dawn()
	case "discuss":
		g.change("vote")
	case "vote":
		g.fallen = nil
		g.exiled = g.tally("vote")
		if p := g.seat(g.exiled); p != nil {
			g.eliminate(p.id)
			if p.role == "jester" {
				g.end("jester")
				return
			}
		}
		g.settle("night")
	case "shot":
		g.eliminate(g.decisions[g.shooter].Target)
		g.shooter = 0
		g.settle(g.afterShot)
	}
}
