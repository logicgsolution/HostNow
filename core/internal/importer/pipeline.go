package importer

import (
	"archive/zip"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"hostnow/core/internal/config"
	"hostnow/core/internal/manifest"
	"hostnow/core/internal/registry"
	"hostnow/core/internal/sitefiles"
	"hostnow/core/internal/storage"
)

const (
	MaxTotalBytes     int64 = 100 * 1024 * 1024
	MaxPackageBytes   int64 = 110 * 1024 * 1024
	MaxFileCount            = 1000
	MaxPackageEntries       = 4 * MaxFileCount
)

var nonSlugRe = regexp.MustCompile(`[^a-z0-9_-]+`)

var (
	ErrPreviewStale     = errors.New("site changed after preview; inspect the package again")
	ErrAcknowledgeScope = errors.New("acknowledge the expanded access before installing")
)

// ImportPreview holds the staged package and permission summary for Step 5 Consent UI.
type ImportPreview struct {
	DefaultManifest       bool
	TempDir               string
	Manifest              *manifest.Manifest
	FileCount             int
	TotalBytes            int64
	PublishedFiles        []string
	IsUpdate              bool
	ConfigOnly            bool
	Rollback              bool
	PreviousVersion       string
	Restore               *RestoreSummary
	ScopeWideningWarnings []manifest.ScopeWideningWarning
	StoreOverNewQuota     bool
	previous              *registry.SiteRecord
	configRevision        string
}

type RestoreSummary struct {
	OriginalID string `json:"original_id"`
	Records    int    `json:"records"`
}

// Importer executes the 6-Step Safe Import Pipeline (SPEC §4.1 & DFD 2A).
type Importer struct {
	paths *config.Paths
	reg   *registry.Registry
}

func New(paths *config.Paths, reg *registry.Registry) *Importer {
	return &Importer{paths: paths, reg: reg}
}

// Stage inspects and extracts a .zip/.hnapp archive or directory into staging/ (Steps 1-4).
func (im *Importer) Stage(sourcePath string) (*ImportPreview, error) {
	return im.stage(sourcePath, false)
}

// StageRestore never replaces an installed site, even on a fresh device
// which has already installed its starter apps.
func (im *Importer) StageRestore(sourcePath string) (*ImportPreview, error) {
	return im.stage(sourcePath, true)
}

func (im *Importer) stage(sourcePath string, restore bool) (*ImportPreview, error) {
	info, err := os.Lstat(sourcePath)
	if err != nil {
		return nil, fmt.Errorf("stat source: %w", err)
	}

	if !info.IsDir() && (!info.Mode().IsRegular() || info.Size() > MaxPackageBytes) {
		return nil, errors.New("package must be a regular archive no larger than 110 MiB")
	}
	rawDir, err := os.MkdirTemp(im.paths.StagingDir(), "raw-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(rawDir)

	var fileCount int
	var totalBytes int64

	if info.IsDir() {
		fileCount, totalBytes, err = extractFolder(sourcePath, rawDir)
	} else {
		fileCount, totalBytes, err = extractZip(sourcePath, rawDir)
	}
	if err != nil {
		return nil, err
	}

	// Step 4: Structure & Manifest Guard (auto-unwrap 1 top-level folder)
	contentRoot, err := unwrapSingleRoot(rawDir)
	if err != nil {
		return nil, err
	}

	defaultSiteID := slugify(strings.TrimSuffix(filepath.Base(sourcePath), filepath.Ext(sourcePath)))
	_, manifestErr := os.Stat(filepath.Join(contentRoot, "manifest.json"))
	m, publicSrc, adminSrc, err := resolveManifestAndDirs(contentRoot, defaultSiteID)
	if err != nil {
		return nil, err
	}
	originalID := m.ID
	if restore {
		rec, err := im.reg.GetSite(m.ID)
		if err != nil {
			return nil, err
		}
		if rec != nil {
			suffix := make([]byte, 4)
			if _, err := rand.Read(suffix); err != nil {
				return nil, err
			}
			m.ID = m.ID[:min(50, len(m.ID))] + "-copy-" + hex.EncodeToString(suffix)
			m.Name += " (copy)"
		}
	}
	if err := m.Realtime.CheckGameMasterEntry(publicSrc, adminSrc); err != nil {
		return nil, err
	}
	if err := m.CompileSchemas(); err != nil {
		return nil, err
	}

	// Build normalized package in normDir/{manifest.json, public/, [admin/]}
	normDir, err := os.MkdirTemp(im.paths.StagingDir(), "pkg-")
	if err != nil {
		return nil, err
	}
	if err := os.Rename(publicSrc, filepath.Join(normDir, "public")); err != nil {
		_ = os.RemoveAll(normDir)
		return nil, fmt.Errorf("stage normalized public dir: %w", err)
	}
	if adminSrc != "" {
		if err := os.Rename(adminSrc, filepath.Join(normDir, "admin")); err != nil {
			_ = os.RemoveAll(normDir)
			return nil, fmt.Errorf("stage normalized admin dir: %w", err)
		}
	}
	if err := m.WriteFile(filepath.Join(normDir, "manifest.json")); err != nil {
		_ = os.RemoveAll(normDir)
		return nil, fmt.Errorf("write normalized manifest: %w", err)
	}

	preview := &ImportPreview{
		DefaultManifest: os.IsNotExist(manifestErr),
		TempDir:         normDir,
		Manifest:        m,
		FileCount:       fileCount,
		TotalBytes:      totalBytes,
		PublishedFiles:  listRelativeFiles(filepath.Join(normDir, "public"), MaxFileCount),
	}

	// Check if this is an update to an existing site and compute Scope Widening diff
	existing, err := im.reg.GetSite(m.ID)
	if err != nil {
		_ = os.RemoveAll(normDir)
		return nil, err
	}
	if restore {
		if existing != nil {
			im.Abort(preview)
			return nil, ErrPreviewStale
		}
		preview.Restore = &RestoreSummary{OriginalID: originalID}
	}
	if existing != nil {
		if existing.Status != registry.StatusReady {
			_ = os.RemoveAll(normDir)
			return nil, fmt.Errorf("site %q needs recovery before update", m.ID)
		}
		oldM, err := manifest.LoadFile(im.paths.SiteManifest(m.ID))
		if err != nil {
			_ = os.RemoveAll(normDir)
			return nil, fmt.Errorf("read previous manifest: %w", err)
		}
		if err := im.prepareUpdate(preview, existing, oldM); err != nil {
			_ = os.RemoveAll(normDir)
			return nil, err
		}
	}

	return preview, nil
}

func (im *Importer) prepareUpdate(preview *ImportPreview, existing *registry.SiteRecord, oldM *manifest.Manifest) error {
	newM := preview.Manifest
	warnings, err := im.scopeWarnings(oldM, newM)
	if err != nil {
		return err
	}
	preview.IsUpdate = true
	preview.previous = existing
	preview.PreviousVersion = oldM.Version
	preview.ScopeWideningWarnings = warnings
	if newM.Limits.MaxDBSizeMB < oldM.Limits.MaxDBSizeMB {
		if db, err := os.Lstat(im.paths.SiteStoreDB(newM.ID)); err == nil && db.Mode().IsRegular() {
			preview.StoreOverNewQuota = db.Size() > int64(newM.Limits.MaxDBSizeMB)*(1<<20)
		}
	}
	return nil
}

func (im *Importer) scopeWarnings(oldM, newM *manifest.Manifest) ([]manifest.ScopeWideningWarning, error) {
	for name := range newM.Collections {
		if _, exists := oldM.Collections[name]; exists {
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		archived, err := storage.StoredPolicies(ctx, im.paths, oldM.ID)
		if err != nil {
			return nil, fmt.Errorf("read archived collection permissions: %w", err)
		}
		if oldM.Collections == nil {
			oldM.Collections = make(map[string]manifest.CollectionPolicy)
		}
		for name, policy := range archived {
			if _, active := oldM.Collections[name]; !active {
				oldM.Collections[name] = policy
			}
		}
		break
	}
	return manifest.DetectScopeWidening(oldM, newM), nil
}

// Abort removes staged files if the user declines consent or cancels.
func (im *Importer) Abort(preview *ImportPreview) {
	if preview != nil && preview.TempDir != "" {
		_ = os.RemoveAll(preview.TempDir)
	}
}

// Commit performs Step 6 Crash-Safe Atomic Install or Backup-Swap Update.
func (im *Importer) Commit(preview *ImportPreview, acknowledgeScopeWidening bool) error {
	return im.commit(context.Background(), preview, acknowledgeScopeWidening, false)
}

// CommitClearingWidened leaves the registry in updating state until the
// approved clear commits. A crash before MarkReady restores the previous
// package on startup, so the broader permissions cannot see old data.
func (im *Importer) CommitClearingWidened(ctx context.Context, preview *ImportPreview) error {
	return im.commit(ctx, preview, true, true)
}

// CheckCurrent prevents a stale preview from consuming a protected snapshot slot.
func (im *Importer) CheckCurrent(preview *ImportPreview) error {
	existing, err := im.reg.GetSite(preview.Manifest.ID)
	if err != nil {
		return err
	}
	if !sameSiteVersion(preview.previous, existing) {
		return ErrPreviewStale
	}
	return nil
}

func (im *Importer) commit(ctx context.Context, preview *ImportPreview, acknowledgeScopeWidening, clear bool) error {
	if preview == nil || preview.Manifest == nil {
		return errors.New("nil import preview")
	}
	m := preview.Manifest
	if err := config.ValidateSiteID(m.ID); err != nil {
		return err
	}
	siteDir := im.paths.SiteDir(m.ID)
	existing, err := im.reg.GetSite(m.ID)
	if err != nil {
		return err
	}
	if !sameSiteVersion(preview.previous, existing) {
		return ErrPreviewStale
	}
	if preview.ConfigOnly {
		current, err := im.readSiteConfig(m.ID)
		if err != nil {
			return err
		}
		if current.Revision != preview.configRevision {
			return ErrPreviewStale
		}
	}
	if len(preview.ScopeWideningWarnings) != 0 && !acknowledgeScopeWidening {
		return ErrAcknowledgeScope
	}

	if !preview.IsUpdate {
		// New install: 1. Mark installing -> 2. Atomic Move -> 3. Mark ready
		if _, err := os.Lstat(siteDir); !os.IsNotExist(err) {
			if err != nil {
				return err
			}
			return ErrPreviewStale
		}
		if err := im.reg.BeginInstall(m.ID, m.Name, m.Version); err != nil {
			return fmt.Errorf("begin install: %w", err)
		}
		if err := os.Rename(preview.TempDir, siteDir); err != nil {
			return errors.Join(fmt.Errorf("atomic install move: %w", err), im.reg.DeleteSite(m.ID))
		}
		if err := im.reg.MarkReady(m.ID, m.Name, m.Version); err != nil {
			return fmt.Errorf("mark site ready: %w", err)
		}
		return nil
	}

	backupDir, err := os.MkdirTemp(im.paths.BackupsDir(), "bak-"+m.ID+"-")
	if err != nil {
		return fmt.Errorf("create update backup dir: %w", err)
	}
	if err := backupPackage(siteDir, backupDir); err != nil {
		_ = os.RemoveAll(backupDir)
		return fmt.Errorf("back up current package: %w", err)
	}
	if err := im.reg.BeginUpdate(m.ID, m.Name, m.Version, backupDir); err != nil {
		_ = os.RemoveAll(backupDir)
		return fmt.Errorf("begin update: %w", err)
	}

	if preview.ConfigOnly {
		err = os.Rename(filepath.Join(preview.TempDir, "manifest.json"), im.paths.SiteManifest(m.ID))
	} else {
		err = sitefiles.ReplacePackage(siteDir, preview.TempDir)
	}
	if err == nil && clear && len(preview.ScopeWideningWarnings) != 0 {
		if _, statErr := os.Lstat(im.paths.SiteStoreDB(m.ID)); statErr == nil {
			var store *storage.Store
			store, err = storage.Open(ctx, im.paths, m)
			if err == nil {
				err = errors.Join(store.ClearForUpdate(ctx, preview.ScopeWideningWarnings), store.Close())
			}
		} else if !os.IsNotExist(statErr) {
			err = statErr
		}
	}
	if err == nil {
		err = im.reg.MarkReady(m.ID, m.Name, m.Version)
	}
	if err != nil {
		rec := registry.SiteRecord{SiteID: m.ID, BackupPath: backupDir}
		if restoreErr := im.reg.RollbackUpdate(im.paths, rec); restoreErr != nil {
			return errors.Join(err, fmt.Errorf("rollback failed: %w", restoreErr), im.reg.MarkNeedsRecovery(m.ID))
		}
		return err
	}
	_ = os.RemoveAll(preview.TempDir)
	_ = os.RemoveAll(backupDir)
	return nil
}

func sameSiteVersion(before, now *registry.SiteRecord) bool {
	if before == nil || now == nil {
		return before == nil && now == nil
	}
	return now.Status == registry.StatusReady && before.Status == now.Status &&
		before.Version == now.Version && before.CreatedAt.Equal(now.CreatedAt) &&
		before.UpdatedAt.Equal(now.UpdatedAt)
}

func backupPackage(sourceDir, targetDir string) error {
	info, err := os.Lstat(sourceDir)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return errors.New("installed site directory is invalid")
	}
	root, err := os.OpenRoot(sourceDir)
	if err != nil {
		return err
	}
	defer root.Close()
	return sitefiles.CopyPackage(root, targetDir)
}

func extractZip(zipPath, dstDir string) (int, int64, error) {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return 0, 0, fmt.Errorf("open zip: %w", err)
	}
	defer zr.Close()
	if len(zr.File) > MaxPackageEntries {
		return 0, 0, fmt.Errorf("archive exceeds maximum %d entries", MaxPackageEntries)
	}
	destination, err := os.OpenRoot(dstDir)
	if err != nil {
		return 0, 0, err
	}
	defer destination.Close()

	seen := make(map[string]string)
	var count int
	var total int64
	for _, entry := range zr.File {
		mode := entry.Mode()
		if mode&os.ModeSymlink != 0 {
			return 0, 0, fmt.Errorf("symlink detected in archive: %s", entry.Name)
		}
		if !mode.IsRegular() && !mode.IsDir() {
			return 0, 0, fmt.Errorf("unsupported archive entry: %s", entry.Name)
		}
		relative, err := sanitizeArchivePath(entry.Name)
		if err != nil {
			return 0, 0, err
		}
		if relative == "." || isIgnoredMetaPath(relative) {
			continue
		}
		if err := trackPath(seen, relative); err != nil {
			return 0, 0, err
		}
		if mode.IsDir() {
			if err := destination.MkdirAll(relative, 0o700); err != nil {
				return 0, 0, err
			}
			continue
		}
		count++
		if count > MaxFileCount {
			return 0, 0, fmt.Errorf("size/count guard: exceeds maximum %d files", MaxFileCount)
		}
		if !IsAllowedExtension(relative) {
			return 0, 0, fmt.Errorf("blocked file extension: %s", relative)
		}
		input, err := entry.Open()
		if err != nil {
			return 0, 0, err
		}
		written, copyErr := writeLimitedFile(destination, relative, input, MaxTotalBytes-total)
		_ = input.Close()
		if copyErr != nil {
			return 0, 0, copyErr
		}
		total += written
	}
	return count, total, nil
}

func extractFolder(srcDir, dstDir string) (int, int64, error) {
	source, err := os.OpenRoot(srcDir)
	if err != nil {
		return 0, 0, err
	}
	defer source.Close()
	destination, err := os.OpenRoot(dstDir)
	if err != nil {
		return 0, 0, err
	}
	defer destination.Close()

	seen := make(map[string]string)
	var count, entries int
	var total int64
	err = fs.WalkDir(source.FS(), ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || name == "." {
			return err
		}
		entries++
		if entries > MaxPackageEntries {
			return fmt.Errorf("folder exceeds maximum %d entries", MaxPackageEntries)
		}
		if entry.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("symlink detected in folder: %s", name)
		}
		if isIgnoredMetaPath(name) {
			if entry.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		relative, err := sanitizeArchivePath(name)
		if err != nil {
			return err
		}
		if err := trackPath(seen, relative); err != nil {
			return err
		}
		if entry.IsDir() {
			return destination.MkdirAll(relative, 0o700)
		}
		if !entry.Type().IsRegular() {
			return fmt.Errorf("unsupported folder entry: %s", name)
		}
		count++
		if count > MaxFileCount {
			return fmt.Errorf("size/count guard: exceeds maximum %d files", MaxFileCount)
		}
		if !IsAllowedExtension(relative) {
			return fmt.Errorf("blocked file extension: %s", relative)
		}
		input, err := source.Open(relative)
		if err != nil {
			return err
		}
		defer input.Close()
		info, err := input.Stat()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("unsupported folder entry: %s", name)
		}
		written, err := writeLimitedFile(destination, relative, input, MaxTotalBytes-total)
		total += written
		return err
	})
	return count, total, err
}

func writeLimitedFile(destination *os.Root, name string, source io.Reader, remaining int64) (int64, error) {
	if err := destination.MkdirAll(filepath.Dir(name), 0o700); err != nil {
		return 0, err
	}
	file, err := destination.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o600)
	if err != nil {
		return 0, fmt.Errorf("create staged file %q: %w", name, err)
	}
	written, copyErr := io.Copy(file, io.LimitReader(source, remaining+1))
	if err := errors.Join(copyErr, file.Close()); err != nil {
		return 0, err
	}
	if written > remaining {
		return 0, fmt.Errorf("size/count guard: exceeds maximum %d bytes", MaxTotalBytes)
	}
	return written, nil
}

func sanitizeArchivePath(raw string) (string, error) {
	normalized := strings.ReplaceAll(raw, "\\", "/")
	if strings.HasPrefix(normalized, "/") || strings.Contains(normalized, ":") {
		return "", fmt.Errorf("absolute or drive path in package: %s", raw)
	}
	for _, segment := range strings.Split(normalized, "/") {
		if segment == ".." {
			return "", fmt.Errorf("path traversal in package: %s", raw)
		}
		if segment != "." && strings.TrimRight(segment, " .") != segment {
			return "", fmt.Errorf("ambiguous file name in package: %s", raw)
		}
	}
	clean := filepath.Clean(filepath.FromSlash(normalized))
	if !filepath.IsLocal(clean) {
		return "", fmt.Errorf("unsafe path in package: %s", raw)
	}
	return clean, nil
}

// Keep spelling consistent across files and their implied directories so
// packages install the same way on case-sensitive and insensitive filesystems.
func trackPath(seen map[string]string, relative string) error {
	for name := relative; name != "."; name = filepath.Dir(name) {
		key := strings.ToLower(name)
		if previous, ok := seen[key]; ok && previous != name {
			return fmt.Errorf("conflicting package paths: %q and %q", previous, name)
		}
		seen[key] = name
	}
	return nil
}

func isIgnoredMetaPath(rel string) bool {
	norm := strings.ReplaceAll(rel, "\\", "/")
	return norm == "__MACOSX" || strings.HasPrefix(norm, "__MACOSX/") || filepath.Base(norm) == ".DS_Store"
}

// unwrapSingleRoot unwraps a single top-level wrapper folder if present (Step 4).
func unwrapSingleRoot(dir string) (string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	if len(entries) == 1 && entries[0].IsDir() && entries[0].Name() != "public" {
		return filepath.Join(dir, entries[0].Name()), nil
	}
	return dir, nil
}

// resolveManifestAndDirs finds manifest.json (or Safe Default), validates public/index.html,
// and detects the optional isolated admin/ directory.
func resolveManifestAndDirs(rootDir, defaultSiteID string) (*manifest.Manifest, string, string, error) {
	var m *manifest.Manifest
	manifestPath := filepath.Join(rootDir, "manifest.json")
	if _, err := os.Stat(manifestPath); err == nil {
		m, err = manifest.LoadFile(manifestPath)
		if err != nil {
			return nil, "", "", fmt.Errorf("invalid manifest.json: %w", err)
		}
	} else {
		m = manifest.DefaultStaticManifest(defaultSiteID, defaultSiteID)
	}

	adminDir := ""
	candAdmin := filepath.Join(rootDir, "admin")
	if info, err := os.Lstat(candAdmin); err == nil && info.IsDir() {
		adminDir = candAdmin
	}

	// Support either <root>/public/index.html or <root>/index.html
	publicDir := filepath.Join(rootDir, "public")
	if info, err := os.Stat(publicDir); err == nil && info.IsDir() {
		if index, err := os.Lstat(filepath.Join(publicDir, "index.html")); err != nil || !index.Mode().IsRegular() {
			return nil, "", "", errors.New("structure guard: public/index.html must be a regular file")
		}
		return m, publicDir, adminDir, nil
	}

	if index, err := os.Lstat(filepath.Join(rootDir, "index.html")); err != nil || !index.Mode().IsRegular() {
		return nil, "", "", errors.New("structure guard: index.html must be a regular file")
	}

	// Move root web files into a dedicated public/ subfolder (excluding manifest.json and optional admin/)
	if err := os.MkdirAll(publicDir, 0o700); err != nil {
		return nil, "", "", err
	}
	entries, err := os.ReadDir(rootDir)
	if err != nil {
		return nil, "", "", err
	}
	for _, entry := range entries {
		name := entry.Name()
		if name == "public" || name == "admin" || name == "manifest.json" {
			continue
		}
		if err := os.Rename(filepath.Join(rootDir, name), filepath.Join(publicDir, name)); err != nil {
			return nil, "", "", err
		}
	}
	return m, publicDir, adminDir, nil
}

func listRelativeFiles(root string, limit int) []string {
	var files []string
	_ = filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if len(files) >= limit {
			return filepath.SkipAll
		}
		if rel, rerr := filepath.Rel(root, p); rerr == nil {
			files = append(files, filepath.ToSlash(rel))
		}
		return nil
	})
	return files
}

func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = nonSlugRe.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-_")
	if s == "" {
		return "site-" + randomHex(4)
	}
	if len(s) > 48 {
		s = s[:48]
	}
	return s
}

func randomHex(nBytes int) string {
	b := make([]byte, nBytes)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
