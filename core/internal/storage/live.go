package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// Only the Live Room controller may read the transcript or change the room
// lifecycle. Never turn a client-supplied collection name into a bulk delete.
func (s *Store) persistentRoom(who Identity) bool {
	return who.System && who.valid() && s.manifest.Realtime.PersistentRoom
}

type LiveLine struct {
	Sequence int64
	Data     json.RawMessage
}

// The SQLite cursor survives deletions, backup and restore. Fetch the newest
// window only, including one extra row to detect older history.
func (s *Store) LiveChatPage(ctx context.Context, who Identity, before int64, limit int) ([]LiveLine, bool, error) {
	if !s.persistentRoom(who) {
		return nil, false, ErrForbidden
	}
	if before < 0 || limit < 1 || limit > 150 {
		return nil, false, ErrBadRequest
	}
	query := "SELECT sequence,payload FROM hostnow_records WHERE collection='chat'"
	args := []any{}
	if before > 0 {
		query += " AND sequence<?"
		args = append(args, before)
	}
	rows, err := s.reader.QueryContext(ctx, query+" ORDER BY sequence DESC LIMIT ?", append(args, limit+1)...)
	if err != nil {
		return nil, false, classifySQLite(err)
	}
	defer rows.Close()
	page := make([]LiveLine, 0, limit)
	for rows.Next() {
		if len(page) == limit {
			return page, true, nil
		}
		var v LiveLine
		if err := rows.Scan(&v.Sequence, &v.Data); err != nil {
			return nil, false, classifySQLite(err)
		}
		page = append(page, v)
	}
	return page, false, classifySQLite(rows.Err())
}

func (s *Store) liveTransaction(ctx context.Context, who Identity, growing bool, fn func(*sql.Tx) error) error {
	if !s.persistentRoom(who) {
		return ErrForbidden
	}
	if err := s.lock(ctx); err != nil {
		return err
	}
	defer s.unlock()
	if s.frozen {
		return ErrFrozen
	}
	return s.transaction(ctx, growing, fn)
}

// These inserts are private, serialized server events. They do not need the
// public HTTP retry ledger and share its data format and quota.
func (s *Store) insertLive(ctx context.Context, tx *sql.Tx, who Identity, collection, id string, raw []byte) (int64, error) {
	if len(raw) > s.manifest.Limits.MaxPayloadKB*1024 {
		return 0, ErrPayloadTooLarge
	}
	fields, payload, err := decodeObject(raw)
	if err != nil {
		return 0, err
	}
	if err := s.manifest.ValidateRecord(collection, fields); err != nil {
		return 0, ErrBadRequest
	}
	policy, err := json.Marshal(s.manifest.Collections[collection])
	if err != nil {
		return 0, err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO hostnow_catalog(name,policy) VALUES(?,?)
 ON CONFLICT(name) DO UPDATE SET policy=excluded.policy WHERE policy<>excluded.policy`, collection, policy); err != nil {
		return 0, err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	res, err := tx.ExecContext(ctx, `INSERT INTO hostnow_records
 (id,collection,run_id,session_id,payload,created_at,updated_at) VALUES(?,?,?,?,?,?,?)`,
		id, collection, who.RunID, who.SessionID, payload, now, now)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) AppendLiveChat(ctx context.Context, who Identity, raw []byte) (int64, error) {
	var seq int64
	err := s.liveTransaction(ctx, who, true, func(tx *sql.Tx) error {
		var err error
		seq, err = s.insertLive(ctx, tx, who, "chat", uuid.NewString(), raw)
		return err
	})
	return seq, err
}

// Clearing the ledger must also retire its checkpoint. Ending a room commits
// the closed checkpoint and chat removal together, including on power loss.
func (s *Store) ClearLiveData(ctx context.Context, who Identity, action string, seq int64, checkpointID string, checkpoint []byte) error {
	return s.liveTransaction(ctx, who, false, func(tx *sql.Tx) error {
		switch action {
		case "remove":
			if seq <= 0 {
				return ErrBadRequest
			}
			_, err := tx.ExecContext(ctx, "DELETE FROM hostnow_records WHERE collection='chat' AND sequence=?", seq)
			return err
		case "clear_chat":
			_, err := tx.ExecContext(ctx, "DELETE FROM hostnow_records WHERE collection='chat'")
			return err
		case "end_room", "clear_scores":
			col := "chat"
			if action == "clear_scores" {
				col = "scores"
			}
			if _, err := tx.ExecContext(ctx, "DELETE FROM hostnow_records WHERE collection IN ('game_state',?)", col); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "DELETE FROM hostnow_idempotency WHERE collection IN ('game_state',?)", col); err != nil {
				return err
			}
			_, err := s.insertLive(ctx, tx, who, "game_state", checkpointID, checkpoint)
			return err
		default:
			return ErrBadRequest
		}
	})
}
