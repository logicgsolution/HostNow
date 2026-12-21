package realtime

import (
	"context"
	"encoding/json"
	"slices"
	"time"

	"github.com/google/uuid"
)

// Only revealed answers enter either leaderboard. The persisted receipts are
// cumulative within a match, so each receipt contributes exactly once.
func addScore(sum *roomScore, part roomScore) {
	sum.Points += part.Points
	sum.Attempts += part.Attempts
	sum.Correct += part.Correct
	sum.Millis += part.Millis
}

func (r *liveRoom) totals() []roomScore {
	list := make([]roomScore, 0, len(r.users))
	for _, u := range r.users {
		v := u.banked
		v.roomProfile = u.roomProfile
		addScore(&v, u.published)
		if v.Attempts > 0 {
			list = append(list, v)
		}
	}
	return list
}

func (r *liveRoom) chatPage(before int64, limit int) ([]roomLine, bool, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	rows, more, err := r.store.LiveChatPage(ctx, r.system(), before, limit)
	if err != nil {
		return nil, false, false
	}
	lines := make([]roomLine, len(rows))
	for i, row := range rows {
		line := &lines[len(rows)-1-i]
		if json.Unmarshal(row.Data, line) != nil {
			return nil, false, false
		}
		line.Seq = row.Sequence
	}
	return lines, more, true
}

func (r *liveRoom) reloadChat() bool {
	lines, more, ok := r.chatPage(0, recentMessages)
	if !ok {
		return false
	}
	r.chat, r.older = lines, more
	if len(lines) > 0 {
		r.seq = lines[len(lines)-1].Seq
	}
	return true
}

// Called with the room lock and an authenticated App Admin. Commit first so
// that a freeze, disk error or interruption never produces a false success.
func (r *liveRoom) manageRoom(h *Hub, a roomAction) string {
	g := r.game
	if a.Op == "reopen_room" {
		if g.Phase != "closed" {
			return "busy"
		}
		if !r.saveGame(checkpoint{Theme: g.Theme}) {
			return "save"
		}
		r.publish(h)
		return ""
	}
	if a.Op == "end_room" || a.Op == "clear_scores" {
		if a.Match != g.ID || a.Round != g.QuestionID {
			return "late"
		}
	}
	if a.Op == "clear_scores" && (r.round != nil && !r.round.Closed || g.ID != "" && g.Phase != "final") {
		return "active_game"
	}
	if a.Op == "remove" && a.Seq <= 0 {
		return "invalid"
	}
	next := checkpoint{Persistent: true, Theme: g.Theme}
	if a.Op == "end_room" || g.Phase == "closed" {
		next.Phase = "closed"
	}
	data, err := json.Marshal(next)
	if err != nil {
		return "save"
	}
	id := uuid.NewString()
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	if err := r.store.ClearLiveData(ctx, r.system(), a.Op, a.Seq, id, data); err != nil {
		return "save"
	}
	switch a.Op {
	case "remove":
		r.chat = slices.DeleteFunc(r.chat, func(l roomLine) bool { return l.Seq == a.Seq })
		if r.older && len(r.chat) == 0 && !r.reloadChat() {
			g.loaded = false
		}
		r.send(h, "", roomPacket{"op": "remove", "seq": a.Seq})
		return ""
	case "clear_chat", "end_room":
		r.chat = nil
		r.older = false
		r.send(h, "", roomPacket{"op": "clear_chat"})
		if a.Op == "clear_chat" {
			return ""
		}
	}
	g.cancel()
	if r.deadline != nil {
		r.deadline.Stop()
	}
	if r.progress != nil {
		r.progress.Stop()
		r.progress = nil
	}
	r.round = nil
	g.checkpoint = next
	g.record = id
	g.roster = make(map[string]bool)
	if a.Op == "clear_scores" {
		for _, u := range r.users {
			u.roomScore = roomScore{roomProfile: u.roomProfile}
			u.published = u.roomScore
			u.banked = roomScore{}
			u.recordID = ""
		}
		r.send(h, "", roomPacket{"op": "clear_scores"})
	} else {
		// Detach browsers when the host explicitly ends a room. The same private
		// player code can later recover the player's points in the reopened room.
		if !r.restoreScores() {
			g.loaded = false
		}
	}
	r.publish(h)
	if a.Op == "end_room" {
		saved := make(map[string]*participant, len(r.users))
		for _, u := range r.users {
			u.code = ""
			saved["saved/"+u.ID] = u
		}
		r.users = saved
	}
	return ""
}
