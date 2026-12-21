package engine

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"hostnow/core/internal/config"
	"hostnow/core/internal/importer"
	"hostnow/core/internal/manifest"
	"hostnow/core/internal/registry"
	"hostnow/core/internal/transfer"
)

type RestorePoint struct {
	PreUpdate bool      `json:"pre_update,omitempty"`
	ID        string    `json:"id"`
	Created   time.Time `json:"created"`
	Size      int64     `json:"bytes"`
}

type BackupHistory struct {
	registry.BackupPlan
	Points []RestorePoint `json:"points"`
}

// The scheduler belongs to the running engine, not a dashboard tab. Only
// mutations holders touch timers. A queued callback must still match the
// session and timer after acquiring that lock.
func (e *Engine) scheduleBackup(a *activeSession) {
	if a.backupTimer != nil {
		a.backupTimer.Stop()
		a.backupTimer = nil
	}
	plan, err := e.reg.BackupPlan(context.Background(), a.info.SiteID)
	if err != nil {
		e.backupWarning(a.info.SiteID)
		return
	}
	if plan.Minutes > 0 {
		e.armBackup(a, time.Duration(plan.Minutes)*time.Minute)
	}
}

func (e *Engine) armBackup(a *activeSession, after time.Duration) {
	var timer *time.Timer
	timer = time.AfterFunc(after, func() {
		e.mutations.Lock()
		defer e.mutations.Unlock()
		if e.active != a || a.backupTimer != timer {
			return
		}
		e.scheduledBackup(a.info.SiteID)
		e.scheduleBackup(a)
	})
	a.backupTimer = timer
}

func (e *Engine) scheduledBackup(id string) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	plan, err := e.reg.BackupPlan(ctx, id)
	if err != nil {
		e.backupWarning(id)
		return
	}
	if plan.Minutes >= 0 {
		_ = e.capture(ctx, id, plan)
	}
}

func (e *Engine) backupWarning(id string) {
	_ = e.reg.SetBackupFailed(context.Background(), id, true)
	e.mu.Lock()
	defer e.mu.Unlock()
	e.noteLocked("backup_failed")
	e.addLogLocked("Backup failed for "+id+". Check free space and retry.", "สำรอง "+id+" ไม่สำเร็จ ตรวจพื้นที่ว่างแล้วลองอีกครั้ง")
}

// Store archives outside app packages, staging and the importer's rollback
// folders. No path provided by a client is used to read or delete a file.
func (e *Engine) backupDirectory(id string, create bool) (*os.Root, error) {
	if err := config.ValidateSiteID(id); err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(e.paths.SystemDir())
	if err != nil {
		return nil, err
	}
	defer root.Close()
	name := "snapshots-" + id
	if create {
		if err := root.Mkdir(name, 0700); err != nil && !errors.Is(err, fs.ErrExist) {
			return nil, err
		}
	}
	info, err := root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, errors.New("invalid backup directory")
	}
	return root.OpenRoot(name)
}

func (e *Engine) removeBackupDirectory(id string) error {
	if err := config.ValidateSiteID(id); err != nil {
		return err
	}
	root, err := os.OpenRoot(e.paths.SystemDir())
	if err != nil {
		return err
	}
	defer root.Close()
	return root.RemoveAll("snapshots-" + id)
}

func listPoints(root *os.Root) ([]RestorePoint, error) {
	files, err := fs.ReadDir(root.FS(), ".")
	if err != nil {
		return nil, err
	}
	points := []RestorePoint{}
	// Unix nanoseconds sort lexicographically, newest first.
	for _, entry := range slices.Backward(files) {
		id, stamp, ok := pointStamp(entry)
		if !ok {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			return nil, err
		}
		points = append(points, RestorePoint{ID: id, PreUpdate: strings.HasSuffix(id, "-pre"), Created: time.Unix(0, stamp).UTC(), Size: info.Size()})
	}
	return points, nil
}

func pointStamp(entry fs.DirEntry) (string, int64, bool) {
	id, ok := strings.CutSuffix(entry.Name(), ".hnbak")
	digits := strings.TrimSuffix(id, "-pre")
	if !ok || len(digits) != 19 || !entry.Type().IsRegular() {
		return "", 0, false
	}
	stamp, err := strconv.ParseInt(digits, 10, 64)
	return id, stamp, err == nil && stamp > 0 && digits == strconv.FormatInt(stamp, 10)
}

// LastBackup is a lightweight read. Do not block dashboard polling while a
// new copy is being written or an obsolete copy is being retired.
func (e *Engine) LastBackup(id string) *time.Time {
	dir, err := e.backupDirectory(id, false)
	if err != nil {
		return nil
	}
	defer dir.Close()
	files, err := fs.ReadDir(dir.FS(), ".")
	if err != nil {
		return nil
	}
	for _, entry := range slices.Backward(files) {
		if _, stamp, ok := pointStamp(entry); ok {
			latest := time.Unix(0, stamp).UTC()
			return &latest
		}
	}
	return nil
}

func (e *Engine) BackupHistory(ctx context.Context, id string) (*BackupHistory, error) {
	e.mutations.Lock()
	defer e.mutations.Unlock()
	if _, err := e.storeManifest(id); err != nil {
		return nil, err
	}
	plan, err := e.reg.BackupPlan(ctx, id)
	if err != nil {
		return nil, err
	}
	history := &BackupHistory{BackupPlan: plan, Points: []RestorePoint{}}
	dir, err := e.backupDirectory(id, false)
	if errors.Is(err, fs.ErrNotExist) {
		return history, nil
	}
	if err != nil {
		return nil, err
	}
	defer dir.Close()
	history.Points, err = listPoints(dir)
	return history, err
}

func (e *Engine) ConfigureBackup(ctx context.Context, id string, minutes, keep int) error {
	e.mutations.Lock()
	defer e.mutations.Unlock()
	if _, err := e.readyManifest(id); err != nil {
		return err
	}
	if err := e.reg.SaveBackupPlan(ctx, id, minutes, keep); err != nil {
		return err
	}
	if e.siteIsActive(id) {
		e.scheduleBackup(e.active)
	}
	return nil
}

func (e *Engine) BackupNow(ctx context.Context, id string) error {
	e.mutations.Lock()
	defer e.mutations.Unlock()
	return e.savePoint(ctx, id, false)
}

func (e *Engine) savePoint(ctx context.Context, id string, pre bool) error {
	if _, err := e.readyManifest(id); err != nil {
		return err
	}
	plan, err := e.reg.BackupPlan(ctx, id)
	if err != nil {
		return err
	}
	if plan.Secret == "" {
		if err := e.reg.SaveBackupPlan(ctx, id, plan.Minutes, plan.Keep); err != nil {
			return err
		}
		plan, err = e.reg.BackupPlan(ctx, id)
		if err != nil {
			return err
		}
	}
	return e.capturePoint(ctx, id, plan, pre)
}

// Leave space for ongoing guest writes, even if a large snapshot is
// compressed less than expected. Never evict a previous copy for space.
type snapshotWriter struct {
	io.Writer
	remaining uint64
}

func (w *snapshotWriter) Write(p []byte) (int, error) {
	if uint64(len(p)) > w.remaining {
		return 0, errors.New("not enough free space for backup")
	}
	n, err := w.Writer.Write(p)
	w.remaining -= uint64(n)
	return n, err
}

func (e *Engine) capture(ctx context.Context, id string, plan registry.BackupPlan) error {
	return e.capturePoint(ctx, id, plan, false)
}
func (e *Engine) capturePoint(ctx context.Context, id string, plan registry.BackupPlan, pre bool) (err error) {
	defer func() {
		if err != nil {
			e.backupWarning(id)
		}
	}()
	if plan.Keep < 1 || len(plan.Secret) != 64 {
		return errors.New("invalid local backup settings")
	}
	budget := uint64(transfer.MaxBackup)
	const reserve = 32 << 20
	if available := freeSpace(e.paths.Root); available != nil {
		if *available <= reserve {
			return errors.New("not enough free space for backup")
		}
		budget = min(budget, *available-reserve)
	}
	if _, err := e.readyManifest(id); err != nil {
		return err
	}
	dir, err := e.backupDirectory(id, true)
	if err != nil {
		return err
	}
	defer dir.Close()
	points, err := listPoints(dir)
	if err != nil {
		return err
	}
	const tmp = "writing.tmp"
	// A previous interruption may have left a partial encrypted stream.
	if err := dir.Remove(tmp); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	f, err := dir.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer dir.Remove(tmp)
	err = transfer.Write(ctx, e.paths, id, true, plan.Secret, &snapshotWriter{Writer: f, remaining: budget})
	if err == nil {
		err = f.Sync()
	}
	if err = errors.Join(err, f.Close(), ctx.Err()); err != nil {
		return err
	}
	// Read the synced bytes back through the same import and SQLite path used
	// by Restore. A failed check must never publish the file or evict a copy.
	if _, err = e.checkSnapshot(ctx, dir, tmp, id, plan.Secret); err != nil {
		return err
	}
	now := time.Now()
	if len(points) > 0 && !now.After(points[0].Created) {
		now = points[0].Created.Add(time.Nanosecond)
	}
	suffix := ".hnbak"
	if pre {
		suffix = "-pre.hnbak"
	}
	name := fmt.Sprintf("%019d%s", now.UnixNano(), suffix)
	if runtime.GOOS == "windows" {
		// Root.Rename returns ERROR_INVALID_HANDLE on some Windows filesystems.
		// Use the same verified directory with two internal basenames.
		base := filepath.Join(e.paths.SystemDir(), "snapshots-"+id)
		err = os.Rename(filepath.Join(base, tmp), filepath.Join(base, name))
	} else {
		err = dir.Rename(tmp, name)
	}
	if err != nil {
		return err
	}
	// Trim only after a complete replacement exists. Reducing retention or
	// switching off the schedule never erases anything by itself.
	// Keep the last three pre-update versions independently of timed backups.
	keep := plan.Keep
	if pre {
		keep = 3
	}
	for i, p := range points {
		if p.PreUpdate != pre {
			continue
		}
		keep--
		if keep > 0 {
			continue
		}
		if err := dir.Remove(points[i].ID + ".hnbak"); err != nil {
			return err
		}
	}
	if err := e.reg.SetBackupFailed(context.Background(), id, false); err != nil {
		return err
	}
	e.mu.Lock()
	e.noteLocked("backup_saved")
	e.addLogLocked("Saved a local backup of "+id, "สำรอง "+id+" ไว้ในเครื่องแล้ว")
	e.mu.Unlock()
	return nil
}

var ErrUpdateBackup = errors.New("update cancelled because the backup could not be verified")

var ErrVerificationSpace = errors.New("insufficient temporary space to verify backup")

// checkSnapshot only works in staging. Never commit, run app code or replace
// the installed database. A verification can run while guests are writing.
func (e *Engine) checkSnapshot(ctx context.Context, dir *os.Root, name, id, secret string) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	f, err := dir.Open(name)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return 0, err
	}
	if !info.Mode().IsRegular() || info.Size() > transfer.MaxBackup {
		return 0, transfer.ErrUnlock
	}
	// The decrypted stream and inner archive each fit in the sealed size.
	// Allow for uncompressed app files, staged database and guest writes.
	need := 2*info.Size() + importer.MaxTotalBytes + ((manifest.HardMaxDBSizeMB + 32) << 20)
	if available := freeSpace(e.paths.Root); available != nil && *available < uint64(need) {
		return 0, ErrVerificationSpace
	}
	im := importer.New(e.paths, e.reg)
	preview, err := transfer.Restore(ctx, e.paths, im, f, secret)
	if err != nil {
		return 0, err
	}
	defer im.Abort(preview)
	if preview.Restore == nil || preview.Restore.OriginalID != id {
		return 0, transfer.ErrUnlock
	}
	return preview.Restore.Records, ctx.Err()
}

func (e *Engine) VerifyBackup(ctx context.Context, site, point string) (int, error) {
	var records int
	err := e.withPoint(site, point, func(dir *os.Root, name string) error {
		plan, err := e.reg.BackupPlan(ctx, site)
		if err != nil {
			return err
		}
		records, err = e.checkSnapshot(ctx, dir, name, site, plan.Secret)
		return err
	})
	e.mu.Lock()
	if err != nil {
		e.noteLocked("verify_failed")
	} else {
		e.noteLocked("verified")
	}
	e.mu.Unlock()
	return records, err
}

func (e *Engine) withPoint(site, point string, fn func(*os.Root, string) error) error {
	e.mutations.Lock()
	defer e.mutations.Unlock()
	dir, err := e.backupDirectory(site, false)
	if err != nil {
		return err
	}
	defer dir.Close()
	points, err := listPoints(dir)
	if err != nil {
		return err
	}
	for _, p := range points {
		if p.ID == point {
			return fn(dir, p.ID+".hnbak")
		}
	}
	return errors.New("backup not found")
}

func (e *Engine) RemoveBackup(site, point string) error {
	return e.withPoint(site, point, func(dir *os.Root, name string) error { return dir.Remove(name) })
}

func (e *Engine) PreviewRollback(ctx context.Context, site, point string, im *importer.Importer) (*importer.ImportPreview, error) {
	var preview *importer.ImportPreview
	err := e.withPoint(site, point, func(dir *os.Root, name string) error {
		if e.siteIsActive(site) {
			return ErrSiteActive
		}
		p, err := e.reg.BackupPlan(ctx, site)
		if err != nil {
			return err
		}
		f, err := dir.Open(name)
		if err != nil {
			return err
		}
		defer f.Close()
		preview, err = transfer.RevertPackage(ctx, e.paths, im, f, p.Secret, site)
		return err
	})
	return preview, err
}

func (e *Engine) PreviewBackup(ctx context.Context, site, point string, im *importer.Importer) (*importer.ImportPreview, error) {
	var preview *importer.ImportPreview
	err := e.withPoint(site, point, func(dir *os.Root, name string) error {
		p, err := e.reg.BackupPlan(ctx, site)
		if err != nil {
			return err
		}
		f, err := dir.Open(name)
		if err != nil {
			return err
		}
		defer f.Close()
		preview, err = transfer.Restore(ctx, e.paths, im, f, p.Secret)
		return err
	})
	return preview, err
}
