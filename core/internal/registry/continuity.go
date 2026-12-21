package registry

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"time"
)

// OpenRun is deliberately limited to the logical round. Never persist guest
// sessions, join tokens, network addresses or permission to publish a tunnel.
type OpenRun struct {
	SiteID    string    `json:"site_id"`
	RunID     string    `json:"run_id"`
	StartedAt time.Time `json:"started_at"`
	Frozen    bool      `json:"frozen"`
	StoreFull bool      `json:"store_full,omitempty"`
}

func (r *Registry) OpenRuns(ctx context.Context) ([]OpenRun, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT o.site_id, run_id, started_at, frozen, store_full FROM open_runs o
        JOIN sites s ON s.site_id=o.site_id WHERE s.status=? ORDER BY started_at DESC`, StatusReady)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var runs []OpenRun
	for rows.Next() {
		var run OpenRun
		var started string
		if err := rows.Scan(&run.SiteID, &run.RunID, &started, &run.Frozen, &run.StoreFull); err != nil {
			return nil, err
		}
		run.StartedAt, err = time.Parse(time.RFC3339Nano, started)
		if err != nil {
			return nil, err
		}
		runs = append(runs, run)
	}
	return runs, rows.Err()
}

func (r *Registry) OpenRun(ctx context.Context, id string) (*OpenRun, error) {
	var run OpenRun
	var started string
	err := r.db.QueryRowContext(ctx, "SELECT site_id,run_id,started_at,frozen,store_full FROM open_runs WHERE site_id=?", id).
		Scan(&run.SiteID, &run.RunID, &started, &run.Frozen, &run.StoreFull)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	run.StartedAt, err = time.Parse(time.RFC3339Nano, started)
	return &run, err
}

func (r *Registry) MarkRunning(ctx context.Context, run OpenRun) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO open_runs(site_id,run_id,started_at,frozen) VALUES(?,?,?,?)`,
		run.SiteID, run.RunID, run.StartedAt.UTC().Format(time.RFC3339Nano), run.Frozen)
	return err
}

// If BeginRun could not allocate a row, there is no new store round to
// match on restart. Retain the same read-only state on explicit recovery.
func (r *Registry) MarkStoreFull(ctx context.Context, id, run string) error {
	_, err := r.db.ExecContext(ctx, "UPDATE open_runs SET frozen=1,store_full=1 WHERE site_id=? AND run_id=?", id, run)
	return err
}

func (r *Registry) SetRunFrozen(ctx context.Context, id, run string, frozen bool) error {
	_, err := r.db.ExecContext(ctx, "UPDATE open_runs SET frozen=? WHERE site_id=? AND run_id=?", frozen, id, run)
	return err
}

func (r *Registry) CloseRun(ctx context.Context, id, run string) error {
	res, err := r.db.ExecContext(ctx, "DELETE FROM open_runs WHERE site_id=? AND run_id=?", id, run)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err == nil && n != 1 {
		return errors.New("this recovery is no longer available")
	}
	return err
}

// Negative minutes disable the schedule. Zero means on stop only.
// The device-local encryption key never goes into a JSON response or export.
type BackupPlan struct {
	Minutes int    `json:"minutes"`
	Keep    int    `json:"keep"`
	Secret  string `json:"-"`
	Failed  bool   `json:"failed"`
}

func (r *Registry) BackupPlan(ctx context.Context, site string) (BackupPlan, error) {
	var p BackupPlan
	err := r.db.QueryRowContext(ctx, "SELECT minutes,keep,secret,failed FROM backup_plans WHERE site_id=?", site).
		Scan(&p.Minutes, &p.Keep, &p.Secret, &p.Failed)
	if errors.Is(err, sql.ErrNoRows) {
		return BackupPlan{Minutes: -1, Keep: 5}, nil
	}
	return p, err
}

// BackupStatuses returns only display fields for dashboard polling.
func (r *Registry) BackupStatuses(ctx context.Context) (map[string]BackupPlan, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT site_id,minutes,keep,failed FROM backup_plans")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	plans := make(map[string]BackupPlan)
	for rows.Next() {
		var p BackupPlan
		var id string
		if err := rows.Scan(&id, &p.Minutes, &p.Keep, &p.Failed); err != nil {
			return nil, err
		}
		plans[id] = p
	}
	return plans, rows.Err()
}

func (r *Registry) SaveBackupPlan(ctx context.Context, site string, minutes, keep int) error {
	if (minutes != -1 && minutes != 0 && minutes != 5 && minutes != 15 && minutes != 60) ||
		(keep != 3 && keep != 5 && keep != 10) {
		return errors.New("invalid backup schedule")
	}
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return err
	}
	_, err := r.db.ExecContext(ctx, `INSERT INTO backup_plans(site_id,minutes,keep,secret) VALUES(?,?,?,?)
        ON CONFLICT(site_id) DO UPDATE SET minutes=excluded.minutes,keep=excluded.keep`, site, minutes, keep, hex.EncodeToString(key))
	return err
}

func (r *Registry) SetBackupFailed(ctx context.Context, id string, failed bool) error {
	_, err := r.db.ExecContext(ctx, "UPDATE backup_plans SET failed=? WHERE site_id=?", failed, id)
	return err
}
