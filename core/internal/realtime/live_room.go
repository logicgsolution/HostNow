package realtime

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"hostnow/core/internal/auth"
	"hostnow/core/internal/storage"

	"github.com/google/uuid"
)

// This is the in-memory window. Rooms opting into persistence can page back
// through the host's private store. Legacy rooms keep their transient chat.
const recentMessages = 150
const maxPlayersPerRoom = 500

type roomProfile struct {
	Team   int    `json:"team,omitempty"`
	ID     string `json:"id"`
	Name   string `json:"name"`
	Avatar int    `json:"avatar"`
}
type roomScore struct {
	Millis int64 `json:"millis,omitempty"`
	Streak int   `json:"streak,omitempty"`
	Out    bool  `json:"out,omitempty"`
	roomProfile
	Points   int `json:"points"`
	Attempts int `json:"attempts"`
	Correct  int `json:"correct"`
}
type participant struct {
	passID, digest, code string
	muted                bool
	lastReact            time.Time
	roomScore
	published roomScore
	banked    roomScore // completed games, excluding the currently displayed ledger
	recordID  string
	lastChat  time.Time
}
type roomLine struct {
	User roomProfile `json:"user"`
	Text string      `json:"text"`
	At   int64       `json:"at"`
	Seq  int64       `json:"seq,omitempty"`
}
type roomAction struct {
	SetID    string   `json:"set_id"`
	Code     string   `json:"code"`
	Theme    string   `json:"theme"`
	Flag     bool     `json:"flag"`
	Target   string   `json:"target"`
	Match    string   `json:"match"`
	Seq      int64    `json:"seq"`
	Face     int      `json:"face"`
	Op       string   `json:"op"`
	Name     string   `json:"name"`
	Avatar   int      `json:"avatar"`
	Text     string   `json:"text"`
	Question string   `json:"question"`
	Choices  []string `json:"choices"`
	Seconds  int      `json:"seconds"`
	Correct  *int     `json:"correct"`
	Choice   *int     `json:"choice"`
	Round    string   `json:"round"`
}

type selection struct {
	Choice int `json:"choice"`
	Points int `json:"points"`
}
type roomQuestion struct {
	Paused    bool  `json:"paused,omitempty"`
	Remaining int64 `json:"-"`
	Double    bool  `json:"double,omitempty"`
	seen      map[string]time.Duration
	ID        string   `json:"id"`
	Question  string   `json:"question"`
	Choices   []string `json:"choices"`
	Seconds   int      `json:"seconds"`
	Poll      bool     `json:"poll"`
	Count     int      `json:"count"`
	Closed    bool     `json:"closed"`
	// The private fields are never marshalled as part of an open question.
	correct int
	until   time.Time
	votes   []int
	answers map[string]selection
	owner   storage.Identity
}
type liveRoom struct {
	game       *liveGame
	mu         sync.Mutex
	store      *storage.Store
	users      map[string]*participant
	chat       []roomLine
	seq        int64
	persistent bool
	older      bool
	round      *roomQuestion
	progress   *time.Timer
	deadline   *time.Timer
	stopped    bool
}

type roomPacket map[string]any

func newLiveRoom(db *storage.Store) *liveRoom {
	return &liveRoom{store: db, users: make(map[string]*participant)}
}

func (r *liveRoom) close() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.stopped = true
	if r.game != nil {
		r.game.cancel()
		r.game = nil
	}
	if r.progress != nil {
		r.progress.Stop()
	}
	if r.deadline != nil {
		r.deadline.Stop()
	}
	r.users = nil
	r.chat = nil
	r.round = nil
}

func roomEvent(packet roomPacket) encodedEvent {
	data, _ := json.Marshal(packet)
	frame, _ := json.Marshal(eventFrame{Type: "event", Name: "live_room", Payload: data})
	return encodedEvent(frame)
}

// Send the immutable frame only to joined guests and approved controllers.
// Lock order is room -> hub. No store work runs while holding the hub lock.
func (r *liveRoom) send(h *Hub, target string, packet roomPacket) {
	data := roomEvent(packet)
	h.mu.Lock()
	defer h.mu.Unlock()
	for id, tabs := range h.peers {
		if target != "" && id != target {
			continue
		}
		for tab := range tabs {
			if !tab.connected {
				continue
			}
			if tab.display {
				if target != "" {
					continue
				}
				switch packet["op"] {
				case "game", "round", "ready", "result", "progress", "dismiss", "theme":
				default:
					continue
				}
			} else if tab.session.Role != auth.RoleGameMaster && r.users[id] == nil {
				continue
			}
			select {
			case <-tab.session.Done():
			default:
				tab.enqueue(data)
			}
		}
	}
}

func roomText(raw string, limit int) (string, bool) {
	v := strings.TrimSpace(raw)
	if v == "" || utf8.RuneCountInString(v) > limit {
		return "", false
	}
	visible := false
	for _, c := range v {
		if unicode.IsControl(c) || unicode.In(c, unicode.Bidi_Control) {
			return "", false
		}
		if !unicode.IsSpace(c) && !unicode.In(c, unicode.Cf, unicode.Mn, unicode.Me) {
			visible = true
		}
	}
	return v, visible
}

func (r *liveRoom) publishedScores() []roomScore {
	scores := make([]roomScore, 0, len(r.users))
	for _, u := range r.users {
		if u.published.Attempts > 0 {
			scores = append(scores, u.published)
		}
	}
	return scores
}

func (r *liveRoom) state(id string, now time.Time) roomPacket {
	packet := roomPacket{"op": "state", "chat": r.chat, "scores": r.publishedScores(), "round": r.round}
	playerID := ""
	if r.game != nil {
		packet["match"] = r.view()
		if r.persistent {
			packet["totals"] = r.totals()
			packet["older"] = r.older
		}
	}
	if user := r.users[id]; user != nil {
		playerID = user.ID
		packet["me"] = user.roomProfile
		if r.game != nil {
			packet["pass"] = user.code
			packet["muted"] = user.muted
			packet["ready"] = r.game.roster[user.ID]
		}
	} else if r.game != nil {
		muted := make([]roomProfile, 0)
		for _, u := range r.users {
			if u.muted {
				muted = append(muted, u.roomProfile)
			}
		}
		packet["blocked"] = muted
	}
	if q := r.round; q != nil {
		packet["left"] = q.left(now)
		if a, ok := q.answers[playerID]; ok {
			packet["choice"] = a.Choice
			if q.Closed {
				packet["earned"] = a.Points
			}
		}
		if q.Closed {
			packet["correct"] = q.correct
			packet["votes"] = q.votes
		}
	}
	return packet
}

func (r *liveRoom) handle(h *Hub, sender *peer, ev eventFrame) {
	received := time.Now()
	s := sender.session
	admin := s.Role == auth.RoleGameMaster
	if !admin {
		if s.Role != auth.RoleGuest {
			return
		}
		if _, ok := h.auth.ValidateSession(s.Token); !ok {
			return
		}
	}
	fail := func(code string) { sender.enqueue(roomEvent(roomPacket{"op": "error", "code": code})) }
	var a roomAction
	if ev.SessionID != "" || json.Unmarshal(ev.Payload, &a) != nil {
		fail("invalid")
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.stopped {
		return
	}
	select {
	case <-s.Done():
		return
	default:
	}
	if r.game != nil {
		if !r.restoreGame() {
			fail("save")
			return
		}
		if !admin && a.Op == "watch" {
			h.mu.Lock()
			if !sender.display {
				sender.display = true
				if sender.connected && !isOnline(h.peers[s.ID]) {
					h.online--
					h.schedulePresenceLocked()
				}
			}
			h.mu.Unlock()
			p := r.state("", time.Now())
			delete(p, "chat")
			delete(p, "older")
			delete(p, "blocked")
			sender.enqueue(roomEvent(p))
			return
		}
		if sender.display {
			fail("forbidden")
			return
		}
		if r.persistent && r.game.Phase == "closed" {
			if !admin {
				sender.enqueue(roomEvent(roomPacket{"op": "welcome", "v3": true, "closed": true}))
				return
			}
			if a.Op != "sync" && a.Op != "reopen_room" && a.Op != "clear_scores" {
				fail("closed")
				return
			}
		}
		if a.Op == "return" && !admin {
			if code := r.returnPlayer(h, s.ID, a.Code); code != "" {
				fail(code)
			}
			return
		}
	}
	user := r.users[s.ID]
	if !admin && user == nil && a.Op != "join" && a.Op != "sync" {
		fail("join")
		return
	}
	if r.persistent {
		switch a.Op {
		case "older":
			if a.Seq <= 0 {
				fail("invalid")
				return
			}
			lines, more, ok := r.chatPage(a.Seq, 50)
			if !ok {
				fail("save")
				return
			}
			sender.enqueue(roomEvent(roomPacket{"op": "older", "chat": lines, "older": more, "before": a.Seq}))
			return
		case "remove", "clear_chat", "clear_scores", "end_room", "reopen_room":
			if !admin {
				fail("forbidden")
				return
			}
			if code := r.manageRoom(h, a); code != "" {
				fail(code)
			}
			return
		}
	}
	switch a.Op {
	case "sync":
		if !admin && user == nil {
			sender.enqueue(roomEvent(roomPacket{"op": "welcome", "v3": r.game != nil}))
			return
		}
		if !admin {
			r.present(h, user)
		}
		sender.enqueue(roomEvent(r.state(s.ID, time.Now())))
	case "join":
		if admin {
			fail("invalid")
			return
		}
		if user == nil {
			name, ok := roomText(a.Name, 24)
			if !ok || a.Avatar < 0 || a.Avatar >= 24 {
				fail("profile")
				return
			}
			for id, other := range r.users {
				if strings.EqualFold(name, other.Name) && (r.game != nil || h.auth.HasGuest(id)) {
					fail("taken")
					return
				}
				if r.game == nil && len(r.users) >= maxPlayersPerRoom && other.Attempts == 0 && !h.auth.HasGuest(id) {
					delete(r.users, id)
				}
			}
			if len(r.users) >= maxPlayersPerRoom {
				fail("full")
				return
			}
			newPlayer := &participant{roomScore: roomScore{roomProfile: roomProfile{ID: uuid.NewString(), Name: name, Avatar: a.Avatar}}}
			if r.game != nil {
				newPlayer.Team = len(r.users)%2 + 1
				newPlayer.code = strings.ToUpper(strings.ReplaceAll(uuid.NewString(), "-", "")[:12])
				newPlayer.digest = digestCode(newPlayer.code)
				if !r.savePass(newPlayer) {
					fail("save")
					return
				}
			}
			r.users[s.ID] = newPlayer
		}
		r.present(h, r.users[s.ID])
		r.send(h, s.ID, r.state(s.ID, time.Now()))
	case "chat":
		body, ok := roomText(a.Text, 350)
		if !ok {
			fail("message")
			return
		}
		profile := roomProfile{ID: "host", Name: "Host", Avatar: -1}
		if !admin {
			if user.muted {
				fail("muted")
				return
			}
			if received.Sub(user.lastChat) < 450*time.Millisecond {
				fail("slow")
				return
			}
			user.lastChat = received
			profile = user.roomProfile
		}
		line := roomLine{User: profile, Text: body, At: received.UnixMilli(), Seq: r.seq + 1}
		if r.persistent {
			// SQLite assigns the definitive cursor after the insert succeeds.
			line.Seq = 0
			payload, _ := json.Marshal(line)
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			seq, err := r.store.AppendLiveChat(ctx, r.system(), payload)
			if err != nil {
				fail("save")
				return
			}
			line.Seq = seq
		}
		r.seq = line.Seq
		if len(r.chat) == recentMessages {
			r.older = r.persistent
			copy(r.chat, r.chat[1:])
			r.chat = r.chat[:recentMessages-1]
		}
		r.chat = append(r.chat, line)
		r.send(h, "", roomPacket{"op": "chat", "line": line})
	case "ask":
		if !admin {
			fail("forbidden")
			return
		}
		if r.round != nil && !r.round.Closed {
			fail("busy")
			return
		}
		q := makeQuestion(a, s, received)
		if q == nil {
			fail("question")
			return
		}
		if r.game != nil {
			if r.game.ID != "" {
				fail("busy")
				return
			}
			c := checkpoint{Theme: r.game.Theme, gameSet: gameSet{Deck: []gameItem{{Question: q.Question, Choices: q.Choices, Correct: a.Correct, Seconds: q.Seconds}}}}
			if !r.openItem(h, c) {
				fail("save")
			}
			return
		}
		r.round = q
		r.arm(h, q)
		r.send(h, "", roomPacket{"op": "round", "round": q, "left": time.Until(q.until).Milliseconds()})
	case "finish", "dismiss":
		if !admin || r.round == nil || r.round.ID != a.Round {
			fail("invalid")
			return
		}
		if a.Op == "finish" {
			r.finish(h)
		} else if r.round.Closed {
			if r.game != nil {
				if r.game.ID != "" {
					fail("busy")
					return
				}
				if !r.saveGame(checkpoint{Theme: r.game.Theme}) {
					fail("save")
					return
				}
			}
			r.round = nil
			r.send(h, "", roomPacket{"op": "dismiss"})
		} else {
			fail("busy")
		}
	case "answer":
		if admin || a.Choice == nil {
			fail("invalid")
			return
		}
		if code := r.answer(h, s, user, a, received); code != "" {
			fail(code)
		}
	default:
		if r.game != nil {
			if code := r.gameAction(h, s, user, a, admin); code != "" {
				fail(code)
			}
		} else {
			fail("invalid")
		}
	}
}

func makeQuestion(a roomAction, s *auth.Session, now time.Time) *roomQuestion {
	prompt, ok := roomText(a.Question, 220)
	if !ok || len(a.Choices) < 2 || len(a.Choices) > 4 || a.Seconds < 5 || a.Seconds > 120 ||
		a.Correct == nil || *a.Correct < -1 || *a.Correct >= len(a.Choices) {
		return nil
	}
	for i, v := range a.Choices {
		text, ok := roomText(v, 80)
		if !ok {
			return nil
		}
		for _, prev := range a.Choices[:i] {
			if strings.EqualFold(prev, text) {
				return nil
			}
		}
		a.Choices[i] = text
	}
	return &roomQuestion{ID: uuid.NewString(), Question: prompt, Choices: a.Choices, Seconds: a.Seconds, Poll: *a.Correct == -1,
		correct: *a.Correct, until: now.Add(time.Duration(a.Seconds) * time.Second), votes: make([]int, len(a.Choices)),
		answers: make(map[string]selection), owner: storage.Identity{SessionID: s.ID, RunID: s.RunID, GameMaster: true}}
}

func (q *roomQuestion) points(choice int, at time.Time) int {
	if q.Poll {
		return 0
	}
	if choice != q.correct {
		return 10
	}
	remaining := min(time.Duration(q.Seconds)*time.Second, max(time.Duration(0), q.until.Sub(at)))
	return 100 + int((50*remaining+time.Duration(q.Seconds)*time.Second/2)/(time.Duration(q.Seconds)*time.Second))
}

// Always use the authenticated session and host receive time. Acknowledging an
// answer means its cumulative score has already committed, even if Stop follows.
func (r *liveRoom) answer(h *Hub, s *auth.Session, u *participant, a roomAction, received time.Time) string {
	q := r.round
	if q != nil && q.Paused {
		return "paused"
	}
	if u.Out {
		return "out"
	}
	if q == nil || q.ID != a.Round || q.Closed || !received.Before(q.until) {
		return "late"
	}
	choice := *a.Choice
	if choice < 0 || choice >= len(q.Choices) {
		return "invalid"
	}
	if saved, ok := q.answers[u.ID]; ok {
		r.send(h, s.ID, roomPacket{"op": "accepted", "round": q.ID, "choice": saved.Choice})
		return ""
	}
	pts := q.points(choice, received)
	if !q.Poll {
		next := u.roomScore
		var elapsed int64
		if r.game != nil {
			pts, elapsed = r.gamePoints(q, u, choice, received)
			next.Millis += elapsed
			if choice == q.correct {
				next.Streak++
			} else {
				next.Streak = 0
				next.Out = r.game.Mode == "survival"
			}
		}
		next.Attempts++
		next.Points += pts
		if choice == q.correct {
			next.Correct++
		}
		payload, _ := json.Marshal(next)
		if r.game != nil {
			payload, _ = json.Marshal(receipt{roomScore: next, Persistent: r.persistent, GameID: r.matchID(), GameTitle: r.game.Title, Last: q.ID, Pick: choice, Award: pts, Elapsed: elapsed, PrevStreak: u.Streak})
		}
		change := storage.Mutation{Operation: storage.Insert, Key: uuid.NewString(), Payload: payload}
		if u.recordID != "" {
			change.Operation = storage.Replace
			change.RecordID = u.recordID
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		result, err := r.store.Write(ctx, q.owner, "scores", change)
		if err != nil {
			return "save"
		}
		u.recordID = result.RecordID
		u.roomScore = next
	}
	q.answers[u.ID] = selection{Choice: choice, Points: pts}
	q.votes[choice]++
	q.Count++
	r.send(h, s.ID, roomPacket{"op": "accepted", "round": q.ID, "choice": choice})
	if r.progress == nil {
		r.progress = time.AfterFunc(150*time.Millisecond, func() {
			r.mu.Lock()
			defer r.mu.Unlock()
			r.progress = nil
			if r.round != nil && !r.round.Closed && !r.stopped {
				r.send(h, "", roomPacket{"op": "progress", "round": r.round.ID, "count": r.round.Count})
			}
		})
	}
	return ""
}

func (r *liveRoom) finish(h *Hub) {
	q := r.round
	if q == nil || q.Closed {
		return
	}
	if r.deadline != nil {
		r.deadline.Stop()
	}
	if r.game != nil && !r.closeItem(h, q) {
		return
	}
	q.Closed = true
	q.Paused = false
	earned := make(map[string]int)
	for _, u := range r.users {
		if a, ok := q.answers[u.ID]; ok {
			u.published = u.roomScore
			earned[u.ID] = a.Points
		}
	}
	p := roomPacket{"op": "result", "round": q, "correct": q.correct, "votes": q.votes, "scores": r.publishedScores(), "earned": earned}
	if r.game != nil {
		p["match"] = r.view()
		if r.persistent {
			p["totals"] = r.totals()
		}
	}
	r.send(h, "", p)
}
