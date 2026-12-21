package storage

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/google/uuid"

	"hostnow/core/internal/manifest"
)

const (
	defaultPageSize = 20
	maxPageSize     = 50
	setupRun        = "setup"
)

// Identity is supplied by the authenticated request handler.
type Identity struct {
	RunID           string
	SessionID       string
	System          bool
	GameMaster      bool
	TargetSessionID string
}

func (a Identity) valid() bool { return a.RunID != "" && a.SessionID != "" }

type Record struct {
	ID        string          `json:"record_id"`
	RunID     string          `json:"run_id"`
	SessionID string          `json:"session_id"`
	Data      json.RawMessage `json:"data"`
	CreatedAt string          `json:"created_at"`
	UpdatedAt string          `json:"updated_at"`
	Ahead     *int            `json:"ahead,omitempty"`
	sequence  int64
}

type Filter struct {
	Since uint64
	After int64
	Limit int
	RunID string
	ID    string
}

type Page struct {
	Revision   uint64   `json:"revision,omitempty"`
	Unchanged  bool     `json:"unchanged,omitempty"`
	Records    []Record `json:"records"`
	NextCursor int64    `json:"next_cursor,omitempty"`
	RunID      string   `json:"run_id,omitempty"`
}

const recordColumns = "sequence, id, run_id, session_id, payload, created_at, updated_at"

// List checks read permission before querying and releases the read transaction
// before returning the page.
func (s *Store) List(ctx context.Context, who Identity, collection string, filter Filter) (Page, error) {
	policy, _, err := s.policy(collection, who.System)
	if err != nil {
		return Page{}, err
	}
	if !who.valid() {
		return Page{}, ErrForbidden
	}
	owner := ""
	runID := filter.RunID
	if who.GameMaster {
		if !policy.GMCanRead {
			return Page{}, ErrForbidden
		}
		runID, owner = who.RunID, who.TargetSessionID
		if policy.Scope == manifest.ScopeHostOnly || policy.Scope == manifest.ScopeHostPrivate || policy.Scope == manifest.ScopeTicket || policy.Scope == manifest.ScopeSubmission {
			runID = ""
		}
	} else if !who.System {
		switch policy.Scope {
		case manifest.ScopeHostOnly:
			runID = ""
		case manifest.ScopeRoomShared:
			runID = who.RunID
		case manifest.ScopeSessionScoped, manifest.ScopeTicket:
			runID, owner = who.RunID, who.SessionID
		default:
			return Page{}, ErrForbidden
		}
	}
	if who.GameMaster && policy.Ticket != nil && owner == "" && filter.After == 0 && filter.ID == "" {
		version := s.ticketRevisions[collection].Load()
		if filter.Since == version {
			return Page{Unchanged: true, Revision: version}, nil
		}
		page, err := s.readPage(ctx, collection, runID, owner, filter, 0)
		page.Revision = version
		return page, err
	}
	page, err := s.readPage(ctx, collection, runID, owner, filter, 0)
	if err == nil && !who.System && !who.GameMaster && policy.Ticket != nil && policy.Ticket.Retail {
		err = s.queueAhead(ctx, collection, page.Records)
	}
	return page, err
}

func (s *Store) readPage(ctx context.Context, collection, runID, owner string, filter Filter, upperBound int64) (Page, error) {
	if filter.After < 0 || filter.Limit < 0 || filter.Limit > maxPageSize {
		return Page{}, ErrBadRequest
	}
	if filter.Limit == 0 {
		filter.Limit = defaultPageSize
	}
	query := "SELECT " + recordColumns + " FROM hostnow_records WHERE collection=? AND sequence>?"
	args := []any{collection, filter.After}
	if runID != "" {
		query += " AND run_id=?"
		args = append(args, runID)
	}
	if owner != "" {
		query += " AND session_id=?"
		args = append(args, owner)
	}
	if filter.ID != "" {
		query += " AND id=?"
		args = append(args, filter.ID)
	}
	if upperBound > 0 {
		query += " AND sequence<=?"
		args = append(args, upperBound)
	}
	query += " ORDER BY sequence LIMIT ?"
	args = append(args, filter.Limit+1)
	rows, err := s.reader.QueryContext(ctx, query, args...)
	if err != nil {
		return Page{}, classifySQLite(err)
	}
	defer rows.Close()
	result := Page{Records: make([]Record, 0, filter.Limit), RunID: runID}
	for rows.Next() {
		var record Record
		var data []byte
		if err := rows.Scan(&record.sequence, &record.ID, &record.RunID, &record.SessionID, &data, &record.CreatedAt, &record.UpdatedAt); err != nil {
			return Page{}, classifySQLite(err)
		}
		if len(result.Records) == filter.Limit {
			result.NextCursor = result.Records[len(result.Records)-1].sequence
			break
		}
		record.Data = data
		result.Records = append(result.Records, record)
	}
	return result, classifySQLite(rows.Err())
}

type Operation string

const (
	Insert  Operation = "insert"
	Replace Operation = "replace"
	Delete  Operation = "delete"
)

type Mutation struct {
	Operation Operation
	RecordID  string
	Key       string
	Payload   []byte
}

type WriteResult struct {
	RecordID string `json:"record_id"`
	Replayed bool   `json:"replayed,omitempty"`
}

func (s *Store) Write(ctx context.Context, who Identity, collection string, change Mutation) (WriteResult, error) {
	policy, archived, err := s.policy(collection, who.System)
	if err != nil {
		return WriteResult{}, err
	}
	if !who.valid() || archived || !permitsWrite(who, policy, change.Operation) {
		return WriteResult{}, ErrForbidden
	}
	if who.GameMaster && change.Operation == Insert {
		if (policy.Scope == manifest.ScopeSessionScoped) != (who.TargetSessionID != "") {
			return WriteResult{}, fmt.Errorf("%w: supply a target session only for a session-scoped insert", ErrBadRequest)
		}
	}
	key, err := canonicalUUID(change.Key)
	if err != nil {
		return WriteResult{}, fmt.Errorf("%w: X-HostNow-Idempotency-Key must be a UUID", ErrBadRequest)
	}
	if change.Operation != Insert {
		change.RecordID, err = canonicalUUID(change.RecordID)
		if err != nil {
			return WriteResult{}, ErrBadRequest
		}
	}
	if len(change.Payload) > s.manifest.Limits.MaxPayloadKB*1024 {
		return WriteResult{}, ErrPayloadTooLarge
	}
	var payload []byte
	var data map[string]any
	if change.Operation != Delete {
		data, payload, err = decodeObject(change.Payload)
		if err != nil {
			return WriteResult{}, err
		}
	}
	hash := sha256.New()
	_, _ = io.WriteString(hash, string(change.Operation)+"\x00"+change.RecordID+"\x00")
	if who.GameMaster && who.TargetSessionID != "" {
		_, _ = io.WriteString(hash, who.TargetSessionID+"\x00")
	}
	_, _ = hash.Write(payload)
	digest := hash.Sum(nil)

	// A valid receipt remains readable even while the room is frozen or full.
	result, found, err := findReplay(ctx, s.reader, who, collection, key, digest)
	if found || err != nil {
		return result, err
	}
	if err := s.lock(ctx); err != nil {
		return WriteResult{}, err
	}
	defer s.unlock()
	result, found, err = findReplay(ctx, s.reader, who, collection, key, digest)
	if found || err != nil {
		return result, err
	}
	if s.frozen {
		return WriteResult{}, ErrFrozen
	}
	if data != nil && policy.Ticket == nil {
		if err := s.validateCatalog(collection, payload); err != nil {
			return WriteResult{}, err
		}
		if err := s.manifest.ValidateRecord(collection, data); err != nil {
			return WriteResult{}, fmt.Errorf("%w: data does not match the collection schema", ErrBadRequest)
		}
	}

	err = s.transaction(ctx, true, func(tx *sql.Tx) error {
		var err error
		result, found, err = findReplay(ctx, tx, who, collection, key, digest)
		if found || err != nil {
			return err
		}
		if policy.Scope == manifest.ScopeSubmission {
			if err := s.checkSubmission(ctx, tx, policy.SubmissionSource, data); err != nil {
				return err
			}
		}
		if !who.System && !(who.GameMaster && policy.Ticket != nil) && policy.MaxWritesPerSession > 0 {
			if err := countWrite(ctx, tx, who, collection, policy.MaxWritesPerSession); err != nil {
				return err
			}
		}
		if !who.System && change.Operation == Insert && policy.UniquePerSessionField != "" && data != nil {
			if err := checkUniquePerSessionField(ctx, tx, who, collection, policy.UniquePerSessionField, data); err != nil {
				// For submissions the session allowance is per publication.
				// Distinguish a consumed allowance from a closed publication.
				if policy.Scope == manifest.ScopeSubmission && errors.Is(err, ErrConflict) {
					return ErrQuota
				}
				return err
			}
		}
		if change.Operation == Replace && policy.Scope == manifest.ScopeHostOnly && s.retailCatalog(collection) {
			if err := checkCatalogVersion(ctx, tx, collection, change.RecordID, data); err != nil {
				return err
			}
		}
		if policy.Ticket != nil {
			payload, err = s.ticketPayload(ctx, tx, collection, policy.Ticket, change, data)
			if err != nil {
				return err
			}
		}
		id, err := applyMutation(ctx, tx, who, collection, policy, change, payload)
		if err != nil {
			return err
		}
		encoded, err := json.Marshal(policy)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO hostnow_catalog(name, policy) VALUES(?, ?)
			ON CONFLICT(name) DO UPDATE SET policy=excluded.policy WHERE policy<>excluded.policy`, collection, encoded); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO hostnow_idempotency
			(run_id, session_id, collection, key, request_hash, record_id) VALUES (?, ?, ?, ?, ?, ?)`,
			who.RunID, who.SessionID, collection, key, digest, id); err != nil {
			return err
		}
		result = WriteResult{RecordID: id}
		return nil
	})
	if err != nil {
		return WriteResult{}, err
	}
	if revision := s.ticketRevisions[collection]; revision != nil && !result.Replayed {
		revision.Add(1)
	}
	return result, nil
}

func permitsWrite(who Identity, policy manifest.CollectionPolicy, operation Operation) bool {
	switch operation {
	case Insert, Replace, Delete:
	default:
		return false
	}
	if policy.Scope == manifest.ScopeTicket {
		// Guests create their own immutable request. Only an approved
		// administrator may advance its state, including after a restart.
		if who.System || policy.Ticket == nil {
			return false
		}
		if who.GameMaster {
			return policy.CanGMWrite() && policy.GMCanRead && (operation == Replace || (operation == Insert && policy.Ticket.Retail))
		}
		return operation == Insert
	}
	if who.System {
		return policy.Scope != manifest.ScopeAppendOnly && policy.Scope != manifest.ScopeSubmission
	}
	if who.GameMaster {
		return policy.CanGMWrite()
	}
	switch policy.Scope {
	case manifest.ScopeRoomShared, manifest.ScopeSessionScoped:
		return true
	case manifest.ScopeAppendOnly, manifest.ScopeSubmission:
		return operation == Insert
	default:
		return false
	}
}

func decodeObject(raw []byte) (map[string]any, []byte, error) {
	if !json.Valid(raw) {
		return nil, nil, fmt.Errorf("%w: expected a JSON object", ErrBadRequest)
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var data map[string]any
	if err := decoder.Decode(&data); err != nil || data == nil {
		return nil, nil, fmt.Errorf("%w: expected a JSON object", ErrBadRequest)
	}
	canonical, err := json.Marshal(data)
	return data, canonical, err
}

func canonicalUUID(raw string) (string, error) {
	if len(raw) != 36 {
		return "", ErrBadRequest
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		return "", err
	}
	return id.String(), nil
}

type rowQuerier interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func findReplay(ctx context.Context, q rowQuerier, who Identity, collection, key string, digest []byte) (WriteResult, bool, error) {
	var id string
	var savedHash []byte
	err := q.QueryRowContext(ctx, `SELECT record_id, request_hash FROM hostnow_idempotency
		WHERE run_id=? AND session_id=? AND collection=? AND key=?`,
		who.RunID, who.SessionID, collection, key).Scan(&id, &savedHash)
	if errors.Is(err, sql.ErrNoRows) {
		return WriteResult{}, false, nil
	}
	if err != nil {
		return WriteResult{}, false, classifySQLite(err)
	}
	if !bytes.Equal(digest, savedHash) {
		return WriteResult{}, true, ErrConflict
	}
	return WriteResult{RecordID: id, Replayed: true}, true, nil
}

func countWrite(ctx context.Context, tx *sql.Tx, who Identity, collection string, maxWrites int) error {
	var total int
	err := tx.QueryRowContext(ctx, `SELECT total FROM hostnow_write_counts
		WHERE run_id=? AND session_id=? AND collection=?`, who.RunID, who.SessionID, collection).Scan(&total)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if total >= maxWrites {
		return ErrQuota
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO hostnow_write_counts(run_id, session_id, collection, total) VALUES(?, ?, ?, 1)
		ON CONFLICT(run_id, session_id, collection) DO UPDATE SET total=total+1`, who.RunID, who.SessionID, collection)
	return err
}

func applyMutation(ctx context.Context, tx *sql.Tx, who Identity, collection string, policy manifest.CollectionPolicy, change Mutation, payload []byte) (string, error) {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if change.Operation == Insert {
		id := uuid.NewString()
		owner := who.SessionID
		if who.GameMaster && policy.Scope == manifest.ScopeSessionScoped {
			owner = who.TargetSessionID
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO hostnow_records
			(id, collection, run_id, session_id, payload, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
			id, collection, who.RunID, owner, payload, now, now)
		return id, err
	}

	var query string
	var args []any
	if change.Operation == Replace {
		query, args = "UPDATE hostnow_records SET payload=?, updated_at=?", []any{payload, now}
	} else {
		query = "DELETE FROM hostnow_records"
	}
	query += " WHERE collection=? AND id=?"
	args = append(args, collection, change.RecordID)
	if who.GameMaster {
		if policy.Scope != manifest.ScopeHostOnly && policy.Scope != manifest.ScopeHostPrivate && policy.Scope != manifest.ScopeTicket {
			query += " AND run_id=?"
			args = append(args, who.RunID)
		}
		if who.TargetSessionID != "" {
			query += " AND session_id=?"
			args = append(args, who.TargetSessionID)
		}
	} else if !who.System {
		query += " AND run_id=?"
		args = append(args, who.RunID)
		if policy.Scope != manifest.ScopeRoomShared || !policy.AllowSharedMutation {
			query += " AND session_id=?"
			args = append(args, who.SessionID)
		}
	}
	result, err := tx.ExecContext(ctx, query, args...)
	if err != nil {
		return "", err
	}
	count, err := result.RowsAffected()
	if err == nil && count == 0 {
		if !who.System {
			return "", ErrForbidden
		}
		return "", ErrNotFound
	}
	return change.RecordID, err
}

// BeginRun retires per-run records and receipts. All other records stay in the
// private database and can be queried by the host.
func (s *Store) BeginRun(ctx context.Context, runID string) error {
	if err := s.lock(ctx); err != nil {
		return err
	}
	defer s.unlock()
	return s.transaction(ctx, false, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, "INSERT INTO hostnow_runs(id, started_at) VALUES (?, ?)",
			runID, time.Now().UTC().Format(time.RFC3339Nano))
		if err != nil {
			return err
		}
		for name, policy := range s.manifest.Collections {
			if len(policy.Initial) != 0 {
				if err := s.initializeRecord(ctx, tx, name, policy); err != nil {
					return err
				}
			}
			if policy.PerRun() {
				if _, err := tx.ExecContext(ctx, "DELETE FROM hostnow_records WHERE collection=? AND run_id<>?", name, runID); err != nil {
					return err
				}
			}
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM hostnow_idempotency WHERE run_id<>? AND run_id<>?", runID, setupRun); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, "DELETE FROM hostnow_write_counts WHERE run_id<>?", runID)
		return err
	})
}

// LatestRun resolves the offline dashboard's run filter.
func (s *Store) LatestRun(ctx context.Context) (string, error) {
	var runID string
	err := s.reader.QueryRowContext(ctx, "SELECT id FROM hostnow_runs ORDER BY sequence DESC LIMIT 1").Scan(&runID)
	if errors.Is(err, sql.ErrNoRows) {
		return setupRun, nil
	}
	return runID, classifySQLite(err)
}

func checkUniquePerSessionField(ctx context.Context, tx *sql.Tx, who Identity, collection, field string, data map[string]any) error {
	val, ok := data[field]
	if !ok {
		return nil
	}
	want, err := json.Marshal(val)
	if err != nil {
		return ErrBadRequest
	}
	rows, err := tx.QueryContext(ctx,
		"SELECT payload FROM hostnow_records WHERE collection=? AND run_id=? AND session_id=?",
		collection, who.RunID, who.SessionID)
	if err != nil {
		return classifySQLite(err)
	}
	defer rows.Close()
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return classifySQLite(err)
		}
		var existing map[string]any
		if json.Unmarshal(raw, &existing) != nil {
			continue
		}
		if prevVal, exists := existing[field]; exists {
			if prevBytes, merr := json.Marshal(prevVal); merr == nil && bytes.Equal(prevBytes, want) {
				return ErrConflict
			}
		}
	}
	return classifySQLite(rows.Err())
}
