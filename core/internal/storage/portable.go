package storage

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"

	"hostnow/core/internal/config"
	"hostnow/core/internal/manifest"
)

// Logical backups carry history, never SQL, live credentials, request replay
// keys or per-session throttles. They work with either SQLite driver.
type historyItem struct {
	Type       string `json:"type"`
	Sequence   int64  `json:"seq,omitempty"`
	ID         string `json:"id,omitempty"`
	Collection string `json:"collection,omitempty"`
	Run        string `json:"run,omitempty"`
	Owner      string `json:"owner,omitempty"`
	Created    string `json:"created,omitempty"`
	Updated    string `json:"updated,omitempty"`
	Body       []byte `json:"body,omitempty"`
}

// One SQLite read transaction gives live backups a consistent view of all
// tables, including counters, without blocking guest writes in WAL mode.
func WriteHistory(ctx context.Context, paths *config.Paths, id string, w io.Writer) error {
	path, err := databasePath(paths, id, false)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	db, err := openReader(path)
	if err != nil {
		return err
	}
	defer db.Close()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	enc := json.NewEncoder(w)
	for _, table := range []struct{ kind, query string }{
		{"run", "SELECT sequence,id,started_at FROM hostnow_runs ORDER BY sequence"},
		{"policy", "SELECT name,policy FROM hostnow_catalog ORDER BY name"},
		{"counter", "SELECT collection,last_number FROM hostnow_ticket_counters ORDER BY collection"},
		{"record", "SELECT collection," + recordColumns + " FROM hostnow_records ORDER BY sequence"},
	} {
		if table.kind == "counter" {
			var found int
			if err = tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM sqlite_schema WHERE type='table' AND name='hostnow_ticket_counters'").Scan(&found); err != nil {
				return err
			}
			if found == 0 {
				continue
			}
		}
		rows, err := tx.QueryContext(ctx, table.query)
		if err != nil {
			return err
		}
		for rows.Next() {
			h := historyItem{Type: table.kind}
			switch h.Type {
			case "run":
				err = rows.Scan(&h.Sequence, &h.ID, &h.Created)
			case "policy":
				err = rows.Scan(&h.Collection, &h.Body)
			case "counter":
				err = rows.Scan(&h.Collection, &h.Sequence)
			case "record":
				err = rows.Scan(&h.Collection, &h.Sequence, &h.ID, &h.Run, &h.Owner, &h.Body, &h.Created, &h.Updated)
			}
			if err == nil {
				err = enc.Encode(h)
			}
			if err != nil {
				rows.Close()
				return err
			}
		}
		if err := errors.Join(rows.Err(), rows.Close()); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// RestoreHistory writes only to a fresh normalized staging directory.
// No untrusted database file, table name or SQL statement is imported.
func RestoreHistory(ctx context.Context, stage string, src io.Reader) (int, error) {
	scan := bufio.NewScanner(src)
	scan.Buffer(make([]byte, 128<<10), 4<<20)
	if !scan.Scan() {
		return 0, scan.Err()
	}
	dir := filepath.Join(stage, "data")
	if err := os.Mkdir(dir, 0700); err != nil {
		return 0, err
	}
	db, err := openDatabase(filepath.Join(dir, "store.db"), url.Values{
		"mode": {"rwc"}, "_pragma": {"trusted_schema(OFF)", "page_size(4096)", fmt.Sprintf("max_page_count(%d)", manifest.HardMaxDBSizeMB*256)},
	}, 1)
	if err != nil {
		return 0, err
	}
	defer db.Close()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, storeSchema); err != nil {
		return 0, err
	}
	count := 0
	for {
		var h historyItem
		if err = json.Unmarshal(scan.Bytes(), &h); err != nil {
			return 0, err
		}
		if h.Type != "run" && manifest.ValidateCollectionName(h.Collection) != nil {
			return 0, ErrBadRequest
		}
		switch h.Type {
		case "run":
			if h.Sequence <= 0 || h.ID == "" || h.Created == "" {
				return 0, ErrBadRequest
			}
			_, err = tx.ExecContext(ctx, "INSERT INTO hostnow_runs(sequence,id,started_at) VALUES(?,?,?)", h.Sequence, h.ID, h.Created)
		case "policy":
			var p manifest.CollectionPolicy
			if json.Unmarshal(h.Body, &p) != nil || p.Scope == "" {
				return 0, ErrBadRequest
			}
			_, err = tx.ExecContext(ctx, "INSERT INTO hostnow_catalog(name,policy) VALUES(?,?)", h.Collection, h.Body)
		case "counter":
			if h.Sequence < 1 {
				return 0, ErrBadRequest
			}
			_, err = tx.ExecContext(ctx, "INSERT INTO hostnow_ticket_counters(collection,last_number) VALUES(?,?)", h.Collection, h.Sequence)
		case "record":
			if h.Sequence <= 0 || h.ID == "" || h.Run == "" || h.Owner == "" || len(h.Body) > manifest.HardMaxPayloadKB*1024 || !json.Valid(h.Body) {
				return 0, ErrBadRequest
			}
			_, err = tx.ExecContext(ctx, "INSERT INTO hostnow_records(collection,"+recordColumns+") VALUES(?,?,?,?,?,?,?,?)", h.Collection, h.Sequence, h.ID, h.Run, h.Owner, h.Body, h.Created, h.Updated)
			count++
		default:
			return 0, ErrBadRequest
		}
		if err != nil {
			return 0, err
		}
		if !scan.Scan() {
			break
		}
	}
	if err = scan.Err(); err != nil {
		return 0, err
	}
	if err = tx.Commit(); err != nil {
		return 0, err
	}
	return count, db.Close()
}
