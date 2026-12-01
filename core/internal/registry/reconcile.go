package registry

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"hostnow/core/internal/config"
	"hostnow/core/internal/manifest"
	"hostnow/core/internal/sitefiles"
)

type RecoveryFailure struct {
	SiteID string
	Err    error
}

// ReconcileReport summarizes actions taken during startup recovery.
type ReconcileReport struct {
	StagingPurged     int
	EmptyInstallsDrop []string
	UpdatesRolledBack []string
	QuarantinedSites  []string
	RecoveryFailures  []RecoveryFailure
}

// Reconcile runs while the caller holds the data directory writer lock.
func Reconcile(paths *config.Paths, reg *Registry) (*ReconcileReport, error) {
	report := &ReconcileReport{}
	stagingEntries, err := os.ReadDir(paths.StagingDir())
	if err != nil {
		return nil, fmt.Errorf("read staging dir: %w", err)
	}
	for _, entry := range stagingEntries {
		if err := os.RemoveAll(filepath.Join(paths.StagingDir(), entry.Name())); err != nil {
			return nil, fmt.Errorf("purge staging entry %s: %w", entry.Name(), err)
		}
		report.StagingPurged++
	}

	records, err := reg.ListSites()
	if err != nil {
		return nil, fmt.Errorf("list sites for reconciliation: %w", err)
	}
	known := make(map[string]bool, len(records))
	for _, rec := range records {
		known[rec.SiteID] = true
		if err := config.ValidateSiteID(rec.SiteID); err != nil {
			return nil, err
		}
		switch rec.Status {
		case StatusInstalling:
			if hasSiteFiles(paths.SiteDir(rec.SiteID)) {
				if err := reg.MarkNeedsRecovery(rec.SiteID); err != nil {
					return nil, err
				}
				report.QuarantinedSites = append(report.QuarantinedSites, rec.SiteID)
				continue
			}
			if err := os.RemoveAll(paths.SiteDir(rec.SiteID)); err != nil {
				return nil, err
			}
			if err := reg.DeleteSite(rec.SiteID); err != nil {
				return nil, err
			}
			delete(known, rec.SiteID)
			report.EmptyInstallsDrop = append(report.EmptyInstallsDrop, rec.SiteID)
		case StatusUpdating, StatusNeedsRecovery:
			if rec.Status == StatusNeedsRecovery && rec.BackupPath == "" {
				continue
			}
			if err := reg.RollbackUpdate(paths, rec); err != nil {
				if markErr := reg.MarkNeedsRecovery(rec.SiteID); markErr != nil {
					return nil, errors.Join(err, markErr)
				}
				report.QuarantinedSites = append(report.QuarantinedSites, rec.SiteID)
				report.RecoveryFailures = append(report.RecoveryFailures, RecoveryFailure{rec.SiteID, err})
				continue
			}
			report.UpdatesRolledBack = append(report.UpdatesRolledBack, rec.SiteID)
		}
	}

	appEntries, err := os.ReadDir(paths.AppsDir())
	if err != nil {
		return nil, fmt.Errorf("read apps dir: %w", err)
	}
	for _, entry := range appEntries {
		siteID := entry.Name()
		if !entry.IsDir() || known[siteID] || config.ValidateSiteID(siteID) != nil {
			continue
		}
		if hasSiteFiles(paths.SiteDir(siteID)) {
			if err := reg.MarkNeedsRecovery(siteID); err != nil {
				return nil, err
			}
			report.QuarantinedSites = append(report.QuarantinedSites, siteID)
			continue
		}
		if err := os.RemoveAll(paths.SiteDir(siteID)); err != nil {
			return nil, err
		}
		report.EmptyInstallsDrop = append(report.EmptyInstallsDrop, siteID)
	}

	return report, reg.cleanUnreferencedBackups(paths)
}

// RollbackUpdate stages a copy of the backup so another recovery attempt can
// still use it if a file is locked or marking the registry ready fails.
func (r *Registry) RollbackUpdate(paths *config.Paths, rec SiteRecord) error {
	if err := config.ValidateSiteID(rec.SiteID); err != nil {
		return err
	}
	backupRel, err := filepath.Rel(paths.Root, rec.BackupPath)
	if err != nil || !filepath.IsLocal(backupRel) || !strings.HasPrefix(filepath.Base(backupRel), "bak-") ||
		(filepath.Dir(backupRel) != "backups" && filepath.Dir(backupRel) != ".") {
		return fmt.Errorf("invalid backup path for %q", rec.SiteID)
	}
	root, err := os.OpenRoot(paths.Root)
	if err != nil {
		return err
	}
	defer root.Close()
	backupInfo, err := root.Lstat(backupRel)
	if err != nil {
		return fmt.Errorf("stat backup: %w", err)
	}
	if !backupInfo.IsDir() {
		return fmt.Errorf("backup directory is invalid for %q", rec.SiteID)
	}
	backup, err := root.OpenRoot(backupRel)
	if err != nil {
		return fmt.Errorf("open backup: %w", err)
	}
	defer backup.Close()
	data, err := backup.ReadFile("manifest.json")
	if err != nil {
		return fmt.Errorf("read backup manifest: %w", err)
	}
	m, err := manifest.Parse(data)
	if err != nil {
		return fmt.Errorf("validate backup manifest: %w", err)
	}
	if m.ID != rec.SiteID {
		return fmt.Errorf("backup manifest belongs to %q, expected %q", m.ID, rec.SiteID)
	}
	staged, err := os.MkdirTemp(paths.StagingDir(), "restore-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(staged)
	if err := sitefiles.CopyPackage(backup, staged); err != nil {
		return fmt.Errorf("stage backup: %w", err)
	}
	if _, err := os.Lstat(paths.SiteDir(rec.SiteID)); errors.Is(err, os.ErrNotExist) {
		if err := root.Mkdir(filepath.Join("apps", rec.SiteID), 0o700); err != nil {
			return fmt.Errorf("re-create site directory: %w", err)
		}
	}
	if err := sitefiles.ReplacePackage(paths.SiteDir(rec.SiteID), staged); err != nil {
		return err
	}
	if err := r.MarkReady(rec.SiteID, m.Name, m.Version); err != nil {
		return err
	}
	_ = backup.Close()
	_ = root.RemoveAll(backupRel)
	return nil
}

func (r *Registry) cleanUnreferencedBackups(paths *config.Paths) error {
	records, err := r.ListSites()
	if err != nil {
		return err
	}
	referenced := make(map[string]bool)
	for _, rec := range records {
		if rec.BackupPath != "" {
			referenced[strings.ToLower(filepath.Clean(rec.BackupPath))] = true
		}
	}
	entries, err := os.ReadDir(paths.BackupsDir())
	if err != nil {
		return err
	}
	for _, entry := range entries {
		path := filepath.Join(paths.BackupsDir(), entry.Name())
		if entry.IsDir() && strings.HasPrefix(entry.Name(), "bak-") && !referenced[strings.ToLower(path)] {
			if err := os.RemoveAll(path); err != nil {
				return err
			}
		}
	}
	return nil
}

func hasSiteFiles(siteDir string) bool {
	if _, err := os.Lstat(siteDir); errors.Is(err, os.ErrNotExist) {
		return false
	}
	var found bool
	err := filepath.WalkDir(siteDir, func(_ string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() {
			found = true
			return fs.SkipAll
		}
		return nil
	})
	return found || err != nil
}
