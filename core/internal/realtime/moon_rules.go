package realtime

// These rules also generate the private set of choices in each seat view.
// During the night every living player can signal readiness, which avoids
// revealing how many special roles are still in play.
func (g *moonGame) moves(p *moonSeat) []string {
	if _, done := g.decisions[p.id]; done {
		return nil
	}
	if g.phase == "shot" && p.id == g.shooter {
		return []string{"shoot", "skip"}
	}
	if !p.alive {
		return nil
	}
	switch g.phase {
	case "vote":
		return []string{"vote", "skip"}
	case "night":
		switch p.role {
		case "wolf", "alpha":
			if p.role == "alpha" && !p.turned {
				return []string{"hunt", "turn", "skip"}
			}
			return []string{"hunt", "skip"}
		case "seer":
			if g.living() >= 3 {
				return []string{"see", "skip"}
			}
		case "doctor", "guard":
			return []string{"protect", "skip"}
		case "killer":
			return []string{"strike", "skip"}
		case "cupid":
			if g.day == 1 {
				return []string{"link", "skip"}
			}
		case "witch":
			moves := []string{}
			if !p.healUsed {
				moves = append(moves, "heal")
			}
			if !p.poisonUsed {
				moves = append(moves, "poison")
			}
			return append(moves, "skip")
		}
		return []string{"skip"}
	}
	return nil
}
func (g *moonGame) legal(p *moonSeat, c moonCommand) bool {
	for _, move := range g.moves(p) {
		if move != c.Move {
			continue
		}
		if move == "skip" || move == "heal" {
			return c.Target == 0 && c.Second == 0
		}
		q := g.seat(c.Target)
		if q == nil || !q.alive {
			return false
		}
		if move == "link" || move == "see" {
			second := g.seat(c.Second)
			return second != nil && second.alive && second != q && (move == "link" || p != q && p != second)
		}
		if c.Second != 0 {
			return false
		}
		if move == "protect" {
			return p.role != "guard" || q.id != p.guarded
		}
		// Do not leak team membership through selectable targets or rejections.
		// Resolve a friendly hunt silently at dawn.
		return p != q
	}
	return false
}

// A split ballot has no victim. The alpha's conversion counts as a pack vote.
func (g *moonGame) tally(kind string) int {
	counts := make(map[int]int)
	for _, a := range g.decisions {
		if a.Move == kind || kind == "hunt" && a.Move == "turn" {
			counts[a.Target]++
		}
	}
	top, winner := 0, 0
	for id, n := range counts {
		if n > top {
			top = n
			winner = id
		} else if n == top {
			winner = 0
		}
	}
	return winner
}

func (g *moonGame) dawn() {
	g.fallen = nil
	victim := g.tally("hunt")
	if q := g.seat(victim); q != nil && isWolf(q.role) {
		victim = 0
	}
	saved := map[int]bool{}
	var convert *moonSeat
	var attacks []int
	for _, p := range g.seats {
		if !p.alive {
			continue
		}
		a := g.decisions[p.id]
		if p.role == "guard" {
			p.guarded = 0
		}
		switch a.Move {
		case "protect":
			saved[a.Target] = true
			if p.role == "guard" {
				p.guarded = a.Target
			}
		case "heal":
			if victim != 0 {
				saved[victim] = true
				p.healUsed = true
			}
		case "poison", "strike":
			attacks = append(attacks, a.Target)
			if a.Move == "poison" {
				p.poisonUsed = true
			}
		case "turn":
			if victim == a.Target {
				convert = p
			}
		case "see":
			p.checkedPair = true
			p.packTrace = isWolf(g.seat(a.Target).role) || isWolf(g.seat(a.Second).role)
		case "link":
			g.seat(a.Target).lover = a.Second
			g.seat(a.Second).lover = a.Target
		}
	}
	// The pair clue uses the roles at the start of the night, before conversion.
	if victim != 0 && !saved[victim] {
		if convert != nil {
			g.seat(victim).role = "wolf"
			convert.turned = true
		} else {
			attacks = append(attacks, victim)
		}
	}
	for _, target := range attacks {
		if !saved[target] {
			g.eliminate(target)
		}
	}
	g.settle("discuss")
}
func (g *moonGame) eliminate(id int) {
	p := g.seat(id)
	if p == nil || !p.alive {
		return
	}
	p.alive = false
	g.fallen = append(g.fallen, id)
	if p.role == "hunter" {
		g.shooter = id
	}
	if p.lover != 0 {
		g.eliminate(p.lover)
	}
}
func (g *moonGame) settle(next string) {
	if g.shooter != 0 && g.living() > 0 {
		g.afterShot = next
		g.change("shot")
		return
	}
	alive, wolves, allies, killer := 0, 0, 0, false
	for _, p := range g.seats {
		if !p.alive {
			continue
		}
		alive++
		if isWolf(p.role) {
			wolves++
		}
		if pack(p.role) {
			allies++
		}
		if p.role == "killer" {
			killer = true
		}
	}
	switch {
	case alive == 0:
		g.end("draw")
	case killer && alive == 1:
		g.end("killer")
	case !killer && wolves == 0:
		g.end("town")
	case !killer && allies*2 >= alive:
		g.end("pack")
	case next == "night" && g.day >= 20:
		g.end("draw")
	default:
		if next == "night" {
			g.day++
		}
		g.change(next)
	}
}
