package realtime

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"hostnow/core/internal/auth"
	"hostnow/core/internal/storage"
)

// Secrets, the unplayed deck and the private answer ledger never enter the
// public match view. All mutations are serialized by liveRoom.mu.
type gameItem struct {
	Question string   `json:"question"`
	Choices  []string `json:"choices"`
	Correct  *int     `json:"correct"`
	Seconds  int      `json:"seconds"`
	Double   bool     `json:"double,omitempty"`
}
type gameSet struct {
	Title   string     `json:"title"`
	Mode    string     `json:"mode"`
	Auto    bool       `json:"auto"`
	Streak  bool       `json:"streak"`
	NoSpeed bool       `json:"no_speed"`
	Deck    []gameItem `json:"deck"`
}
type checkpoint struct {
	gameSet
	Persistent bool   `json:"persistent,omitempty"`
	ID         string `json:"id"`
	Phase      string `json:"phase"`
	Index      int    `json:"index"`
	QuestionID string `json:"qid"`
	Remaining  int64  `json:"remaining"`
	Votes      []int  `json:"votes,omitempty"`
	Answered   int    `json:"answered,omitempty"`
	Theme      string `json:"theme"`
}
type liveGame struct {
	checkpoint
	loaded      bool
	run, record string
	transition  *time.Timer
	at          time.Time
	roster      map[string]bool
}
type playerPass struct {
	roomProfile
	Persistent bool   `json:"persistent,omitempty"`
	Digest     string `json:"digest"`
	Muted      bool   `json:"muted,omitempty"`
}
type receipt struct {
	roomScore
	Persistent bool   `json:"persistent,omitempty"`
	GameID     string `json:"game_id"`
	GameTitle  string `json:"game_title"`
	Last       string `json:"last_round"`
	Pick       int    `json:"last_choice"`
	Award      int    `json:"last_points"`
	Elapsed    int64  `json:"last_ms"`
	PrevStreak int    `json:"prior_streak"`
}

func digestCode(code string) string {
	b := sha256.Sum256([]byte(strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(code), "-", ""))))
	return hex.EncodeToString(b[:])
}
func (r *liveRoom) system() storage.Identity {
	return storage.Identity{System: true, SessionID: "live_game", RunID: r.game.run}
}
func (r *liveRoom) put(name, id string, v any) (string, bool) {
	data, err := json.Marshal(v)
	if err != nil {
		return id, false
	}
	m := storage.Mutation{Operation: storage.Insert, Key: uuid.NewString(), Payload: data}
	if id != "" {
		m.Operation = storage.Replace
		m.RecordID = id
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	res, err := r.store.Write(ctx, r.system(), name, m)
	if err != nil {
		return id, false
	}
	return res.RecordID, true
}
func (r *liveRoom) saveGame(c checkpoint) bool {
	c.Persistent = r.persistent
	id, ok := r.put("game_state", r.game.record, c)
	if ok {
		r.game.record = id
		r.game.checkpoint = c
	}
	return ok
}
func (r *liveRoom) savePass(u *participant) bool {
	id, ok := r.put("players", u.passID, playerPass{roomProfile: u.roomProfile, Persistent: r.persistent, Digest: u.digest, Muted: u.muted})
	if ok {
		u.passID = id
	}
	return ok
}
func (r *liveRoom) rows(name string, read func(storage.Record)) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	f := storage.Filter{RunID: r.game.run, Limit: 50}
	if r.persistent {
		f.RunID = ""
	}
	for {
		p, err := r.store.List(ctx, r.system(), name, f)
		if err != nil {
			return false
		}
		for _, row := range p.Records {
			read(row)
		}
		if p.NextCursor == 0 {
			return true
		}
		f.After = p.NextCursor
	}
}
func (r *liveRoom) matchID() string {
	if r.game == nil || r.game.ID == "" {
		return "free"
	}
	return r.game.ID
}
func (r *liveRoom) restoreScores() bool {
	byID := make(map[string]*participant)
	for _, u := range r.users {
		byID[u.ID] = u
		u.banked = roomScore{roomProfile: u.roomProfile}
	}
	scores := make(map[string]receipt)
	records := make(map[string]string)
	if !r.rows("scores", func(row storage.Record) {
		var v receipt
		if json.Unmarshal(row.Data, &v) != nil || v.Persistent != r.persistent || byID[v.ID] == nil {
			return
		}
		if v.GameID == r.matchID() {
			scores[v.ID] = v
			records[v.ID] = row.ID
		} else if r.persistent {
			addScore(&byID[v.ID].banked, v.roomScore)
		}
	}) {
		return false
	}
	for _, u := range r.users {
		v, ok := scores[u.ID]
		u.recordID = records[u.ID]
		u.roomScore = roomScore{roomProfile: u.roomProfile}
		if ok {
			v.roomProfile = u.roomProfile
			u.roomScore = v.roomScore
		}
		u.published = u.roomScore
		q := r.round
		if !ok || q == nil || v.Last != q.ID || q.Poll || v.Pick < 0 || v.Pick >= len(q.Choices) {
			continue
		}
		q.answers[u.ID] = selection{v.Pick, v.Award}
		if !q.Closed {
			q.Remaining = min(q.Remaining, max(1, int64(q.Seconds)*1000-v.Elapsed))
			q.votes[v.Pick]++
			q.Count++
			u.published.Attempts--
			u.published.Points -= v.Award
			u.published.Millis -= v.Elapsed
			u.published.Streak = v.PrevStreak
			u.published.Out = false
			if v.Pick == q.correct {
				u.published.Correct--
			}
		}
	}
	return true
}

// A legacy player's code was valid for a single run only. Never reactivate
// those credentials or publish their private history after an upgrade.
func (r *liveRoom) restoreGame() bool {
	g := r.game
	if g.loaded {
		return true
	}
	r.users = make(map[string]*participant)
	r.round = nil
	if !r.rows("players", func(row storage.Record) {
		var p playerPass
		if json.Unmarshal(row.Data, &p) == nil && p.Persistent == r.persistent && p.ID != "" && p.Digest != "" && len(r.users) < maxPlayersPerRoom {
			r.users["saved/"+p.ID] = &participant{roomScore: roomScore{roomProfile: p.roomProfile}, passID: row.ID, digest: p.Digest, muted: p.Muted}
		}
	}) {
		return false
	}
	var c checkpoint
	g.record = ""
	if !r.rows("game_state", func(row storage.Record) {
		var saved checkpoint
		if json.Unmarshal(row.Data, &saved) == nil && saved.Persistent == r.persistent {
			c = saved
			g.record = row.ID
		}
	}) {
		return false
	}
	g.checkpoint = c
	if g.Phase == "countdown" {
		g.Phase = "lobby"
	}
	if g.Phase == "playing" || g.Phase == "paused" || g.Phase == "reveal" {
		q := r.itemQuestion(c, time.Now())
		if q == nil || c.QuestionID == "" {
			return false
		}
		q.ID = c.QuestionID
		if c.Phase == "reveal" {
			q.Closed = true
			if len(c.Votes) == len(q.Choices) {
				q.votes = c.Votes
				q.Count = c.Answered
			}
			g.Auto = false // wait for the organizer before continuing
		} else {
			g.Phase = "paused"
			q.Paused = true
			q.Remaining = min(int64(q.Seconds*1000), max(int64(1), c.Remaining))
		}
		r.round = q
	}
	if r.persistent && !r.reloadChat() {
		return false
	}
	if !r.restoreScores() {
		return false
	}
	g.loaded = true
	return true
}
func (r *liveRoom) itemQuestion(c checkpoint, at time.Time) *roomQuestion {
	if c.Index < 0 || c.Index >= len(c.Deck) {
		return nil
	}
	it := c.Deck[c.Index]
	if c.Mode == "speed" {
		it.Seconds = 5
	}
	q := makeQuestion(roomAction{Question: it.Question, Choices: it.Choices, Correct: it.Correct, Seconds: it.Seconds}, &auth.Session{ID: "live_game", RunID: r.game.run}, at)
	if q != nil {
		q.Double = !q.Poll && it.Double
		q.seen = make(map[string]time.Duration)
	}
	return q
}
func (r *liveRoom) settings(id string) (gameSet, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	p, err := r.store.List(ctx, r.system(), "game_sets", storage.Filter{ID: id, Limit: 1})
	var set gameSet
	if id == "" || err != nil || len(p.Records) != 1 || json.Unmarshal(p.Records[0].Data, &set) != nil || len(set.Deck) == 0 || len(set.Deck) > 30 {
		return set, false
	}
	if title, ok := roomText(set.Title, 56); ok {
		set.Title = title
	} else {
		return set, false
	}
	switch set.Mode {
	case "classic", "speed", "survival", "team":
	default:
		return set, false
	}
	for i := range set.Deck {
		if r.itemQuestion(checkpoint{gameSet: set, Index: i}, time.Now()) == nil {
			return set, false
		}
	}
	return set, true
}
func (g *liveGame) cancel() {
	if g.transition != nil {
		g.transition.Stop()
		g.transition = nil
	}
	g.at = time.Time{}
}
func (r *liveRoom) schedule(h *Hub, delay time.Duration, action func() bool) {
	g := r.game
	g.cancel()
	g.at = time.Now().Add(delay)
	var task *time.Timer
	task = time.AfterFunc(delay, func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		if r.stopped || g.transition != task {
			return
		}
		g.cancel()
		if !action() {
			r.send(h, "", roomPacket{"op": "error", "code": "save"})
		}
	})
	g.transition = task
}

type lobbyPlayer struct {
	roomProfile
	Ready bool `json:"ready"`
}

func (r *liveRoom) lobbyPlayers() []lobbyPlayer {
	players := make([]lobbyPlayer, 0, len(r.game.roster))
	for _, u := range r.users {
		if ready, ok := r.game.roster[u.ID]; ok {
			players = append(players, lobbyPlayer{u.roomProfile, ready})
		}
	}
	slices.SortFunc(players, func(a, b lobbyPlayer) int { return strings.Compare(a.Name, b.Name) })
	return players
}

func (r *liveRoom) pushRoster(h *Hub, id string, ready bool) {
	v := r.view()
	r.send(h, "", roomPacket{"op": "ready", "player": id, "value": ready, "count": v["ready"], "players": v["players"]})
}

func (r *liveRoom) present(h *Hub, u *participant) {
	if u == nil || r.game == nil || r.game.Phase != "lobby" {
		return
	}
	if _, exists := r.game.roster[u.ID]; exists {
		return
	}
	r.game.roster[u.ID] = false
	r.pushRoster(h, u.ID, false)
}

func (r *liveRoom) departed(h *Hub, id string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	u := r.users[id]
	if u == nil || r.game == nil || r.game.Phase != "lobby" {
		return
	}
	h.mu.Lock()
	back := isOnline(h.peers[id])
	h.mu.Unlock()
	if back {
		return
	}
	delete(r.game.roster, u.ID)
	r.pushRoster(h, u.ID, false)
}

func (r *liveRoom) view() roomPacket {
	g := r.game
	ready := 0
	for _, ok := range g.roster {
		if ok {
			ready++
		}
	}
	out := roomPacket{"id": g.ID, "title": g.Title, "mode": g.Mode, "phase": g.Phase, "auto": g.Auto, "streak": g.Streak, "no_speed": g.NoSpeed, "index": g.Index, "total": len(g.Deck), "ready": ready, "theme": g.Theme}
	if g.Phase == "lobby" {
		out["players"] = r.lobbyPlayers()
	}
	if !g.at.IsZero() {
		out["delay"] = max(int64(0), time.Until(g.at).Milliseconds())
	}
	return out
}
func (r *liveRoom) publish(h *Hub) {
	p := roomPacket{"op": "game", "match": r.view(), "scores": r.publishedScores(), "round": r.round}
	if r.persistent {
		p["totals"] = r.totals()
	}
	if q := r.round; q != nil {
		p["left"] = q.left(time.Now())
		if q.Closed {
			p["correct"] = q.correct
			p["votes"] = q.votes
		}
	}
	r.send(h, "", p)
}
func (r *liveRoom) arm(h *Hub, q *roomQuestion) {
	if r.deadline != nil {
		r.deadline.Stop()
	}
	until := q.until
	r.deadline = time.AfterFunc(time.Until(until), func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		if !r.stopped && r.round == q && !q.Paused && q.until == until {
			r.finish(h)
		}
	})
}
func (q *roomQuestion) left(t time.Time) int64 {
	if q.Closed {
		return 0
	}
	if q.Paused {
		return q.Remaining
	}
	return max(int64(0), q.until.Sub(t).Milliseconds())
}

func (r *liveRoom) prepare(h *Hub, c checkpoint) bool {
	if !r.saveGame(c) {
		return false
	}
	g := r.game
	g.cancel()
	g.roster = make(map[string]bool)
	h.mu.Lock()
	for id, u := range r.users {
		if isOnline(h.peers[id]) {
			g.roster[u.ID] = false
		}
	}
	h.mu.Unlock()
	if r.deadline != nil {
		r.deadline.Stop()
	}
	r.round = nil
	for _, u := range r.users {
		if r.persistent {
			addScore(&u.banked, u.published)
		}
		u.roomScore = roomScore{roomProfile: u.roomProfile}
		u.recordID = ""
		u.published = u.roomScore
	}
	r.publish(h)
	return true
}
func (r *liveRoom) openItem(h *Hub, c checkpoint) bool {
	q := r.itemQuestion(c, time.Now())
	if q == nil {
		return false
	}
	c.Phase = "playing"
	c.QuestionID = q.ID
	c.Remaining = int64(q.Seconds * 1000)
	c.Votes = nil
	c.Answered = 0
	if !r.saveGame(c) {
		return false
	}
	r.game.cancel()
	q.until = time.Now().Add(time.Duration(q.Seconds) * time.Second)
	r.round = q
	r.arm(h, q)
	r.publish(h)
	return true
}
func (r *liveRoom) proceed(h *Hub) bool {
	g := r.game
	c := g.checkpoint
	if c.Index+1 < len(c.Deck) {
		c.Index++
		return r.openItem(h, c)
	}
	c.Phase = "final"
	c.QuestionID = ""
	if !r.saveGame(c) {
		return false
	}
	g.cancel()
	r.round = nil
	r.publish(h)
	return true
}
func (r *liveRoom) closeItem(h *Hub, q *roomQuestion) bool {
	g := r.game
	c := g.checkpoint
	c.Phase = "reveal"
	c.Votes = q.votes
	c.Answered = q.Count
	if !r.saveGame(c) {
		// An acknowledgement must survive Freeze. Do not silently move ahead
		// while a result cannot be committed. Retry from the host controls.
		q.Remaining = max(int64(1), q.left(time.Now()))
		q.Paused = true
		g.Phase = "paused"
		r.publish(h)
		r.send(h, "", roomPacket{"op": "error", "code": "save"})
		return false
	}
	if g.ID != "" && g.Auto {
		r.schedule(h, 5*time.Second, func() bool { return r.proceed(h) })
	}
	return true
}
func (r *liveRoom) controlGame(h *Hub, a roomAction) string {
	g := r.game
	c := g.checkpoint
	q := r.round
	if a.Match != g.ID {
		return "late"
	}
	switch a.Op {
	case "theme":
		if a.Theme != "paper" && a.Theme != "school" && a.Theme != "stage" {
			return "invalid"
		}
		c.Theme = a.Theme
		if !r.saveGame(c) {
			return "save"
		}
		r.send(h, "", roomPacket{"op": "theme", "theme": a.Theme})
	case "setup":
		if g.ID != "" && g.Phase != "final" || q != nil && !q.Closed {
			return "busy"
		}
		set, ok := r.settings(a.SetID)
		if !ok {
			return "question"
		}
		if !r.prepare(h, checkpoint{gameSet: set, ID: uuid.NewString(), Phase: "lobby", Theme: g.Theme}) {
			return "save"
		}
	case "replay":
		if g.ID == "" || g.Phase != "final" {
			return "busy"
		}
		if !r.prepare(h, checkpoint{gameSet: g.gameSet, ID: uuid.NewString(), Phase: "lobby", Theme: g.Theme}) {
			return "save"
		}
	case "leave_game":
		if g.ID == "" || (g.Phase != "lobby" && g.Phase != "final") {
			return "busy"
		}
		if !r.saveGame(checkpoint{Theme: g.Theme}) {
			return "save"
		}
		g.cancel()
		g.roster = make(map[string]bool)
		r.round = nil
		if !r.restoreScores() {
			g.loaded = false
			return "save"
		}
		r.publish(h)
	case "begin":
		if g.Phase != "lobby" || g.ID == "" {
			return "busy"
		}
		c.Phase = "countdown"
		if !r.saveGame(c) {
			return "save"
		}
		r.schedule(h, 3*time.Second, func() bool {
			if r.openItem(h, g.checkpoint) {
				return true
			}
			g.Phase = "lobby"
			r.publish(h)
			return false
		})
		r.publish(h)
	case "advance":
		if g.ID == "" || g.Phase != "reveal" || a.Round != g.QuestionID {
			return "late"
		}
		if !r.proceed(h) {
			return "save"
		}
	case "end_game":
		if g.ID == "" || g.Phase != "reveal" || a.Round != g.QuestionID {
			return "late"
		}
		c.Phase = "final"
		c.QuestionID = ""
		if !r.saveGame(c) {
			return "save"
		}
		g.cancel()
		r.round = nil
		r.publish(h)
	case "hold":
		if g.Phase != "reveal" || a.Round != g.QuestionID {
			return "late"
		}
		c.Auto = !c.Auto
		if !r.saveGame(c) {
			return "save"
		}
		g.cancel()
		if c.Auto {
			r.schedule(h, 5*time.Second, func() bool { return r.proceed(h) })
		}
		r.publish(h)
	case "pause", "resume":
		if q == nil || q.Closed || q.ID != a.Round || q.Paused != (a.Op == "resume") {
			return "late"
		}
		if a.Op == "pause" {
			c.Remaining = q.left(time.Now())
			if c.Remaining == 0 {
				return "late"
			}
			c.Phase = "paused"
			if !r.saveGame(c) {
				return "save"
			}
			r.deadline.Stop()
			q.Paused = true
			q.Remaining = c.Remaining
		} else {
			c.Phase = "playing"
			c.Remaining = q.Remaining
			if !r.saveGame(c) {
				return "save"
			}
			q.Paused = false
			q.until = time.Now().Add(time.Duration(c.Remaining) * time.Millisecond)
			r.arm(h, q)
		}
		r.publish(h)
	default:
		return "invalid"
	}
	return ""
}
func (r *liveRoom) returnPlayer(h *Hub, id, code string) string {
	if r.users[id] != nil || len(code) < 12 {
		return "pass"
	}
	digest := digestCode(code)
	for old, u := range r.users {
		if u.digest != digest {
			continue
		}
		// Transfer only after the previous browser's sockets are gone.
		h.mu.Lock()
		online := isOnline(h.peers[old])
		h.mu.Unlock()
		if online {
			return "online"
		}
		delete(r.users, old)
		r.users[id] = u
		u.code = strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(code), "-", ""))
		r.present(h, u)
		r.send(h, id, r.state(id, time.Now()))
		return ""
	}
	return "pass"
}
func (r *liveRoom) social(h *Hub, a roomAction, u *participant, admin bool, id string) string {
	switch a.Op {
	case "ready":
		if admin || r.game.Phase != "lobby" || a.Match != r.game.ID {
			return "busy"
		}
		r.game.roster[u.ID] = a.Flag
		r.pushRoster(h, u.ID, a.Flag)
	case "react":
		if admin || a.Face < 0 || a.Face > 3 || u.muted {
			return "invalid"
		}
		if time.Since(u.lastReact) < 2*time.Second {
			return "slow"
		}
		u.lastReact = time.Now()
		r.send(h, "", roomPacket{"op": "reaction", "face": a.Face, "user": u.roomProfile})
	case "remove":
		if !admin {
			return "forbidden"
		}
		for i, l := range r.chat {
			if l.Seq == a.Seq {
				r.chat = append(r.chat[:i], r.chat[i+1:]...)
				break
			}
		}
		r.send(h, "", roomPacket{"op": "remove", "seq": a.Seq})
	case "mute":
		if !admin {
			return "forbidden"
		}
		for _, p := range r.users {
			if p.ID == a.Target {
				old := p.muted
				p.muted = a.Flag
				if !r.savePass(p) {
					p.muted = old
					return "save"
				}
				r.send(h, "", roomPacket{"op": "mute", "target": p.ID, "value": p.muted, "user": p.roomProfile})
				return ""
			}
		}
		return "invalid"
	case "seen":
		q := r.round
		if !admin && q != nil && q.ID == a.Round && !q.Paused && !q.Closed {
			if _, ok := q.seen[u.ID]; !ok {
				elapsed := time.Duration(q.Seconds)*time.Second - time.Until(q.until)
				q.seen[u.ID] = min(max(0, elapsed/2), 150*time.Millisecond)
			}
		}
	default:
		return "invalid"
	}
	return ""
}
func (r *liveRoom) gamePoints(q *roomQuestion, u *participant, choice int, received time.Time) (int, int64) {
	full := time.Duration(q.Seconds) * time.Second
	elapsed := min(full, max(0, full-q.until.Sub(received)-q.seen[u.ID]))
	// The server alone sets the cutoff. Half-second bands absorb small jitter.
	band := (elapsed + 250*time.Millisecond) / (500 * time.Millisecond) * (500 * time.Millisecond)
	if r.game.NoSpeed {
		band = full
	}
	points := q.points(choice, q.until.Add(band-full))
	if choice == q.correct && r.game.Streak {
		points += min(u.Streak, 5) * 5
	}
	if q.Double {
		points *= 2
	}
	return points, elapsed.Milliseconds()
}
func (r *liveRoom) gameAction(h *Hub, s *auth.Session, u *participant, a roomAction, admin bool) string {
	switch a.Op {
	case "return":
		if admin {
			return "forbidden"
		}
		return r.returnPlayer(h, s.ID, a.Code)
	case "ready", "react", "mute", "remove", "seen":
		return r.social(h, a, u, admin, s.ID)
	}
	if !admin {
		return "forbidden"
	}
	return r.controlGame(h, a)
}
