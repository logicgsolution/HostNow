package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"sort"
	"sync/atomic"
	"syscall"
	"time"

	"hostnow/core/internal/config"
	"hostnow/core/internal/manifest"
	"hostnow/core/internal/sqlitedb"
)

const (
	walBudget = 16 << 20
	busyWait  = 5 * time.Second
)

var (
	ErrBadRequest      = errors.New("invalid store request")
	ErrForbidden       = errors.New("collection permission denied")
	ErrNotFound        = errors.New("collection or record not found")
	ErrFrozen          = errors.New("room is frozen")
	ErrFull            = errors.New("site storage is full")
	ErrBusy            = errors.New("site storage is busy")
	ErrQuota           = errors.New("session write quota reached")
	ErrConflict        = errors.New("idempotency key was already used for another request")
	ErrPayloadTooLarge = errors.New("payload exceeds the site limit")
)

// All write transactions and checkpoints use the same SQLite writer. The
// read-only pool releases each snapshot before the caller renders a response.
type Store struct {
	submission      *submissionRule // last compiled publication, protected by the writer gate
	path            string
	writer          *sql.DB
	reader          *sql.DB
	gate            chan struct{}
	frozen          bool // protected by gate
	maxPages        int
	manifest        *manifest.Manifest
	catalog         map[string]manifest.CollectionPolicy
	ticketRevisions map[string]*atomic.Uint64
}

const storeSchema = `
CREATE TABLE IF NOT EXISTS hostnow_ticket_counters (
    collection TEXT PRIMARY KEY,
    last_number INTEGER NOT NULL
) WITHOUT ROWID;
CREATE TABLE IF NOT EXISTS hostnow_runs (
    sequence INTEGER PRIMARY KEY,
    id TEXT NOT NULL UNIQUE,
    started_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS hostnow_catalog (
    name TEXT PRIMARY KEY,
    policy BLOB NOT NULL
) WITHOUT ROWID;
CREATE TABLE IF NOT EXISTS hostnow_records (
    sequence INTEGER PRIMARY KEY AUTOINCREMENT,
    id TEXT NOT NULL UNIQUE,
    collection TEXT NOT NULL,
    run_id TEXT NOT NULL,
    session_id TEXT NOT NULL,
    payload BLOB NOT NULL,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS hostnow_records_collection ON hostnow_records(collection, sequence);
CREATE INDEX IF NOT EXISTS hostnow_records_run ON hostnow_records(collection, run_id, session_id, sequence);
CREATE TABLE IF NOT EXISTS hostnow_idempotency (
    run_id TEXT NOT NULL,
    session_id TEXT NOT NULL,
    collection TEXT NOT NULL,
    key TEXT NOT NULL,
    request_hash BLOB NOT NULL,
    record_id TEXT NOT NULL,
    PRIMARY KEY (run_id, session_id, collection, key)
) WITHOUT ROWID;
CREATE TABLE IF NOT EXISTS hostnow_write_counts (
    run_id TEXT NOT NULL,
    session_id TEXT NOT NULL,
    collection TEXT NOT NULL,
    total INTEGER NOT NULL,
    PRIMARY KEY (run_id, session_id, collection)
) WITHOUT ROWID;
`

// Open initializes the store in an installed site's private data directory.
// Existing SQLite tables and records are kept.
func Open(ctx context.Context, paths *config.Paths, m *manifest.Manifest) (*Store, error) {
	if err := m.CompileSchemas(); err != nil {
		return nil, err
	}
	path, err := databasePath(paths, m.ID, true)
	if err != nil {
		return nil, err
	}
	writer, err := openDatabase(path, url.Values{
		"mode":    {"rwc"},
		"_txlock": {"immediate"},
		"_pragma": {
			"busy_timeout(5000)", "page_size(4096)", "synchronous(FULL)",
			"trusted_schema(OFF)", "journal_size_limit(16777216)", "wal_autocheckpoint(1000)",
		},
	}, 1)
	if err != nil {
		return nil, err
	}
	s := &Store{path: path, writer: writer, gate: make(chan struct{}, 1), manifest: m}
	// Each active run owns its store. Only the authorized admin sees these
	// per-collection revisions, never a guest watching another guest's writes.
	s.ticketRevisions = make(map[string]*atomic.Uint64)
	for name, policy := range m.Collections {
		if policy.Ticket != nil {
			v := new(atomic.Uint64)
			v.Store(1)
			s.ticketRevisions[name] = v
		}
	}
	if err := s.initialize(ctx); err != nil {
		_ = s.Close()
		return nil, classifySQLite(err)
	}
	return s, nil
}

func (s *Store) initialize(ctx context.Context) error {
	var journal string
	if err := s.writer.QueryRowContext(ctx, "PRAGMA journal_mode=WAL").Scan(&journal); err != nil {
		return err
	}
	if journal != "wal" {
		return fmt.Errorf("site storage requires SQLite WAL mode, got %q", journal)
	}
	var pageSize int
	if err := s.writer.QueryRowContext(ctx, "PRAGMA page_size").Scan(&pageSize); err != nil {
		return err
	}
	s.maxPages = s.manifest.Limits.MaxDBSizeMB * (1 << 20) / pageSize

	if err := s.transaction(ctx, false, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, storeSchema)
		return err
	}); err != nil {
		return err
	}
	reader, err := openReader(s.path)
	if err != nil {
		return err
	}
	s.reader = reader
	s.catalog, err = readCatalog(ctx, reader)
	return err
}

func (s *Store) Close() error {
	var err error
	if s.reader != nil {
		err = s.reader.Close()
	}
	return errors.Join(err, s.writer.Close())
}

func openDatabase(path string, params url.Values, connections int) (*sql.DB, error) {
	db, err := sqlitedb.Open(path, params)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(connections)
	db.SetMaxIdleConns(connections)
	return db, nil
}

func openReader(path string) (*sql.DB, error) {
	return openDatabase(path, url.Values{
		"mode":    {"ro"},
		"_pragma": {"busy_timeout(5000)", "query_only(ON)", "trusted_schema(OFF)"},
	}, 3)
}

func databasePath(paths *config.Paths, siteID string, create bool) (string, error) {
	if err := config.ValidateSiteID(siteID); err != nil {
		return "", fmt.Errorf("%w: %v", ErrBadRequest, err)
	}
	info, err := os.Lstat(paths.SiteDir(siteID))
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", errors.New("invalid site directory")
	}
	root, err := os.OpenRoot(paths.SiteDir(siteID))
	if err != nil {
		return "", err
	}
	defer root.Close()

	info, err = root.Lstat("data")
	if errors.Is(err, os.ErrNotExist) && create {
		if err := root.Mkdir("data", 0o700); err != nil {
			return "", err
		}
		info, err = root.Lstat("data")
	}
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", errors.New("invalid site data directory")
	}
	for _, name := range []string{"store.db", "store.db-wal", "store.db-shm", "store.db-journal"} {
		info, err := root.Lstat("data/" + name)
		if errors.Is(err, os.ErrNotExist) && (create || name != "store.db") {
			continue
		}
		if err != nil {
			return "", err
		}
		if !info.Mode().IsRegular() {
			return "", fmt.Errorf("invalid site database file %q", name)
		}
	}
	return paths.SiteStoreDB(siteID), nil
}

// StoredPolicies reads previously written collection policy for archives and
// safe updates. A pre-Phase-2 SQLite file may have no HostNow catalog.
func StoredPolicies(ctx context.Context, paths *config.Paths, siteID string) (map[string]manifest.CollectionPolicy, error) {
	path, err := databasePath(paths, siteID, false)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	reader, err := openReader(path)
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	catalog, err := readCatalog(ctx, reader)
	if sqlitedb.ErrorCode(err) == sqlitedb.NotADB {
		// Old packages can have unrelated data files named store.db.
		return nil, nil
	}
	return catalog, err
}

func readCatalog(ctx context.Context, reader *sql.DB) (map[string]manifest.CollectionPolicy, error) {
	catalog := make(map[string]manifest.CollectionPolicy)
	var present int
	err := reader.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM sqlite_schema WHERE type='table' AND name='hostnow_catalog')").Scan(&present)
	if err != nil || present == 0 {
		return catalog, classifySQLite(err)
	}
	rows, err := reader.QueryContext(ctx, "SELECT name, policy FROM hostnow_catalog")
	if err != nil {
		return nil, classifySQLite(err)
	}
	defer rows.Close()
	for rows.Next() {
		var name string
		var encoded []byte
		if err := rows.Scan(&name, &encoded); err != nil {
			return nil, err
		}
		var policy manifest.CollectionPolicy
		if err := json.Unmarshal(encoded, &policy); err != nil {
			return nil, err
		}
		catalog[name] = policy
	}
	return catalog, classifySQLite(rows.Err())
}

type Collection struct {
	Name       string `json:"name"`
	Scope      string `json:"scope"`
	Exportable bool   `json:"exportable"`
	Archived   bool   `json:"archived"`
}

// Collections returns the manifest and archived catalog for the local dashboard.
func (s *Store) Collections() []Collection {
	out := make([]Collection, 0, len(s.manifest.Collections)+len(s.catalog))
	for name, policy := range s.manifest.Collections {
		out = append(out, Collection{Name: name, Scope: policy.Scope, Exportable: policy.CanExport()})
	}
	for name, policy := range s.catalog {
		if _, active := s.manifest.Collections[name]; !active {
			out = append(out, Collection{Name: name, Scope: policy.Scope, Exportable: policy.CanExport(), Archived: true})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func (s *Store) policy(name string, system bool) (manifest.CollectionPolicy, bool, error) {
	if err := manifest.ValidateCollectionName(name); err != nil {
		return manifest.CollectionPolicy{}, false, ErrBadRequest
	}
	if policy, ok := s.manifest.Collections[name]; ok {
		return policy, false, nil
	}
	if policy, ok := s.catalog[name]; system && ok {
		return policy, true, nil
	}
	return manifest.CollectionPolicy{}, false, ErrNotFound
}

func (s *Store) lock(ctx context.Context) error {
	deadline, cancel := context.WithTimeout(ctx, busyWait)
	defer cancel()
	select {
	case s.gate <- struct{}{}:
		if err := deadline.Err(); err != nil {
			s.unlock()
			return classifySQLite(err)
		}
		return nil
	case <-deadline.Done():
		return classifySQLite(deadline.Err())
	}
}

func (s *Store) unlock() { <-s.gate }

// SetFrozen waits for a pending write to finish before switching policy.
func (s *Store) SetFrozen(ctx context.Context, frozen bool) error {
	if err := s.lock(ctx); err != nil {
		return err
	}
	defer s.unlock()
	s.frozen = frozen
	return nil
}

// transaction is called by the holder of the store gate, or during Open.
func (s *Store) transaction(ctx context.Context, enforceQuota bool, fn func(*sql.Tx) error) error {
	conn, err := s.writer.Conn(ctx)
	if err != nil {
		return classifySQLite(err)
	}
	defer conn.Close()
	var limit int
	if err := conn.QueryRowContext(ctx, fmt.Sprintf("PRAGMA max_page_count=%d", s.maxPages)).Scan(&limit); err != nil {
		return classifySQLite(err)
	}
	if enforceQuota && limit > s.maxPages {
		return ErrFull
	}
	if err := s.checkWAL(ctx, conn); err != nil {
		return err
	}
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return classifySQLite(err)
	}
	defer tx.Rollback()
	if err := fn(tx); err != nil {
		return classifySQLite(err)
	}
	return classifySQLite(tx.Commit())
}

func (s *Store) checkWAL(ctx context.Context, conn *sql.Conn) error {
	info, err := os.Stat(s.path + "-wal")
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if info.Size() <= walBudget {
		return nil
	}
	var busy, pages, checked int
	if err := conn.QueryRowContext(ctx, "PRAGMA wal_checkpoint(TRUNCATE)").Scan(&busy, &pages, &checked); err != nil {
		return classifySQLite(err)
	}
	if busy != 0 {
		return ErrBusy
	}
	return nil
}

func classifySQLite(err error) error {
	if err == nil {
		return nil
	}
	switch sqlitedb.ErrorCode(err) {
	case sqlitedb.Busy, sqlitedb.Locked:
		return ErrBusy
	case sqlitedb.Full:
		return ErrFull
	}
	if errors.Is(err, syscall.ENOSPC) {
		return ErrFull
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return ErrBusy
	}
	return err
}
