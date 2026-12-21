package registry

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"time"

	"hostnow/core/internal/locale"
	"hostnow/core/internal/sqlitedb"
)

const (
	StatusInstalling    = "installing"
	StatusUpdating      = "updating"
	StatusReady         = "ready"
	StatusNeedsRecovery = "needs_recovery"
)

type SiteRecord struct {
	SiteID     string
	Name       string
	Version    string
	Status     string
	BackupPath string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type Registry struct {
	db *sql.DB
}

var ErrDataDirInUse = errors.New("HostNow is already using this data directory")

// AcquireWriter holds an independent SQLite write transaction for the lifetime
// of the process that owns installation, recovery and hosting in this directory.
func AcquireWriter(lockPath string) (release func() error, err error) {
	db, err := openSQLite(lockPath, url.Values{
		"_pragma": {"busy_timeout(0)"},
		"_txlock": {"immediate"},
	})
	if err != nil {
		return nil, err
	}
	tx, err := db.Begin()
	if err != nil {
		_ = db.Close()
		switch sqlitedb.ErrorCode(err) {
		case sqlitedb.Busy, sqlitedb.Locked:
			return nil, ErrDataDirInUse
		}
		return nil, fmt.Errorf("lock HostNow data directory: %w", err)
	}
	return func() error {
		return errors.Join(tx.Rollback(), db.Close())
	}, nil
}

func openSQLite(dbPath string, params url.Values) (*sql.DB, error) {
	db, err := sqlitedb.Open(dbPath, params)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	return db, nil
}

// OpenReadOnly queries the existing registry without creating or recovering it.
func OpenReadOnly(dbPath string) (*Registry, error) {
	db, err := openSQLite(dbPath, url.Values{
		"mode":    {"ro"},
		"_pragma": {"busy_timeout(5000)"},
	})
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("open registry read-only: %w", err)
	}
	return &Registry{db: db}, nil
}

// Open initializes system/hostnow.db with WAL. Sync each registry commit,
// including the recovery marker and local backup keys, before returning.
func Open(dbPath string) (*Registry, error) {
	db, err := openSQLite(dbPath, url.Values{
		"_pragma": {"busy_timeout(5000)", "journal_mode(WAL)", "synchronous(FULL)", "foreign_keys(ON)"},
	})
	if err != nil {
		return nil, fmt.Errorf("open registry db: %w", err)
	}
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping registry db: %w", err)
	}

	const schema = `
CREATE TABLE IF NOT EXISTS sites (
	site_id     TEXT PRIMARY KEY,
	name        TEXT NOT NULL,
	version     TEXT NOT NULL,
	status      TEXT NOT NULL,
	backup_path TEXT NOT NULL DEFAULT '',
	created_at  TEXT NOT NULL,
	updated_at  TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS last_host (
	id INTEGER PRIMARY KEY CHECK (id = 1),
	site_id TEXT NOT NULL REFERENCES sites(site_id) ON DELETE CASCADE
);
CREATE TABLE IF NOT EXISTS ui_language (
	id INTEGER PRIMARY KEY CHECK (id = 1),
	language TEXT NOT NULL CHECK (language IN ('en', 'th'))
);
CREATE TABLE IF NOT EXISTS host_profiles (
    site_id TEXT PRIMARY KEY REFERENCES sites(site_id) ON DELETE CASCADE,
    pinned INTEGER NOT NULL DEFAULT 0,
    mode TEXT NOT NULL DEFAULT 'lan', lan_ip TEXT NOT NULL DEFAULT '',
    last_used TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS host_brands (
    site_id TEXT PRIMARY KEY REFERENCES sites(site_id) ON DELETE CASCADE,
    revision TEXT NOT NULL,
    settings BLOB NOT NULL,
    logo BLOB, cover BLOB
);
CREATE TABLE IF NOT EXISTS open_runs (
    site_id TEXT PRIMARY KEY REFERENCES sites(site_id) ON DELETE CASCADE,
    run_id TEXT NOT NULL, started_at TEXT NOT NULL, frozen INTEGER NOT NULL, store_full INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS introduction (id INTEGER PRIMARY KEY CHECK(id=1));
CREATE TABLE IF NOT EXISTS backup_plans (
    site_id TEXT PRIMARY KEY REFERENCES sites(site_id) ON DELETE CASCADE,
    minutes INTEGER NOT NULL, keep INTEGER NOT NULL, secret TEXT NOT NULL,
    failed INTEGER NOT NULL DEFAULT 0
);`
	if _, err := db.Exec(schema); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("init registry schema: %w", err)
	}

	return &Registry{db: db}, nil
}

// Returning hosts never need to dismiss the introduction after upgrading.
func (r *Registry) NeedsIntroduction(ctx context.Context) bool {
	var first bool
	err := r.db.QueryRowContext(ctx, "SELECT NOT EXISTS (SELECT 1 FROM introduction) AND NOT EXISTS (SELECT 1 FROM last_host)").Scan(&first)
	return err == nil && first
}
func (r *Registry) DismissIntroduction(ctx context.Context) error {
	_, err := r.db.ExecContext(ctx, "INSERT OR IGNORE INTO introduction(id) VALUES(1)")
	return err
}

func (r *Registry) LastHost(ctx context.Context) string {
	var id string
	_ = r.db.QueryRowContext(ctx, "SELECT site_id FROM last_host WHERE id = 1").Scan(&id)
	return id
}

func (r *Registry) RememberHost(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx, "INSERT INTO last_host(id,site_id) VALUES(1,?) ON CONFLICT(id) DO UPDATE SET site_id=excluded.site_id", id)
	return err
}

func (r *Registry) UILanguage(ctx context.Context) (string, error) {
	var language string
	err := r.db.QueryRowContext(ctx, `SELECT language FROM ui_language WHERE id = 1`).Scan(&language)
	if errors.Is(err, sql.ErrNoRows) {
		return locale.English, nil
	}
	return language, err
}

func (r *Registry) SetUILanguage(ctx context.Context, language string) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO ui_language (id, language) VALUES (1, ?)
		ON CONFLICT(id) DO UPDATE SET language = excluded.language`, language)
	return err
}

func (r *Registry) Close() error {
	if r == nil || r.db == nil {
		return nil
	}
	return r.db.Close()
}

func (r *Registry) BeginInstall(siteID, name, version string) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	_, err := r.db.Exec(
		`INSERT INTO sites (site_id, name, version, status, backup_path, created_at, updated_at)
		 VALUES (?, ?, ?, ?, '', ?, ?)`,
		siteID, name, version, StatusInstalling, now, now,
	)
	return err
}

func (r *Registry) BeginUpdate(siteID, name, version, backupPath string) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	result, err := r.db.Exec(
		`UPDATE sites SET name = ?, version = ?, status = ?, backup_path = ?, updated_at = ?
		 WHERE site_id = ? AND status = ?`,
		name, version, StatusUpdating, backupPath, now, siteID, StatusReady,
	)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err == nil && count != 1 {
		return fmt.Errorf("site %q is no longer ready for update", siteID)
	}
	return err
}

func (r *Registry) MarkReady(siteID, name, version string) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	result, err := r.db.Exec(
		`UPDATE sites SET name = ?, version = ?, status = ?, backup_path = '', updated_at = ?
		 WHERE site_id = ?`,
		name, version, StatusReady, now, siteID,
	)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err == nil && count != 1 {
		return fmt.Errorf("site %q is missing from the registry", siteID)
	}
	return err
}

func (r *Registry) MarkNeedsRecovery(siteID string) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	_, err := r.db.Exec(
		`INSERT INTO sites (site_id, name, version, status, backup_path, created_at, updated_at)
		 VALUES (?, ?, 'unknown', ?, '', ?, ?)
		 ON CONFLICT(site_id) DO UPDATE SET
		   status = excluded.status,
		   updated_at = excluded.updated_at`,
		siteID, siteID, StatusNeedsRecovery, now, now,
	)
	return err
}

func (r *Registry) DeleteSite(siteID string) error {
	_, err := r.db.Exec(`DELETE FROM sites WHERE site_id = ?`, siteID)
	return err
}

func (r *Registry) GetSite(siteID string) (*SiteRecord, error) {
	row := r.db.QueryRow(
		`SELECT site_id, name, version, status, backup_path, created_at, updated_at
		 FROM sites WHERE site_id = ?`, siteID,
	)
	rec, err := scanSite(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return rec, err
}

func (r *Registry) ListSites() ([]SiteRecord, error) {
	rows, err := r.db.Query(
		`SELECT site_id, name, version, status, backup_path, created_at, updated_at
		 FROM sites ORDER BY created_at ASC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []SiteRecord
	for rows.Next() {
		rec, err := scanSite(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *rec)
	}
	return list, rows.Err()
}

type scanner interface {
	Scan(dest ...any) error
}

func scanSite(s scanner) (*SiteRecord, error) {
	var rec SiteRecord
	var createdStr, updatedStr string
	if err := s.Scan(&rec.SiteID, &rec.Name, &rec.Version, &rec.Status, &rec.BackupPath, &createdStr, &updatedStr); err != nil {
		return nil, err
	}
	rec.CreatedAt, _ = time.Parse(time.RFC3339Nano, createdStr)
	rec.UpdatedAt, _ = time.Parse(time.RFC3339Nano, updatedStr)
	return &rec, nil
}
