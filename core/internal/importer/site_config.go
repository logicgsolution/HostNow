package importer

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"

	"hostnow/core/internal/config"
	"hostnow/core/internal/manifest"
	"hostnow/core/internal/registry"
)

type SiteConfig struct {
	Manifest *manifest.Manifest `json:"manifest"`
	Revision string             `json:"revision"`
}

// LoadSiteConfig reads the effective manifest and its revision for the editor.
func (im *Importer) LoadSiteConfig(siteID string) (*SiteConfig, error) {
	if _, err := im.siteForConfig(siteID); err != nil {
		return nil, err
	}
	return im.readSiteConfig(siteID)
}

// StageConfig validates a replacement manifest against the installed revision.
// It uses the same consent and recovery path as a package update.
func (im *Importer) StageConfig(siteID, revision string, data []byte) (*ImportPreview, error) {
	existing, err := im.siteForConfig(siteID)
	if err != nil {
		return nil, err
	}
	current, err := im.readSiteConfig(siteID)
	if err != nil {
		return nil, err
	}
	if revision != current.Revision {
		return nil, ErrPreviewStale
	}
	m, err := manifest.Parse(data)
	if err != nil {
		return nil, err
	}
	if m.ID != siteID {
		return nil, fmt.Errorf("manifest ID must match the installed Mini App %q", siteID)
	}
	if err := m.Realtime.CheckGameMasterEntry(im.paths.SitePublicDir(siteID), im.paths.SiteAdminDir(siteID)); err != nil {
		return nil, err
	}
	if err := m.CompileSchemas(); err != nil {
		return nil, err
	}
	preview := &ImportPreview{Manifest: m, ConfigOnly: true, configRevision: revision}
	if err := im.prepareUpdate(preview, existing, current.Manifest); err != nil {
		return nil, err
	}
	preview.TempDir, err = os.MkdirTemp(im.paths.StagingDir(), "config-")
	if err != nil {
		return nil, err
	}
	if err := m.WriteFile(filepath.Join(preview.TempDir, "manifest.json")); err != nil {
		im.Abort(preview)
		return nil, err
	}
	return preview, nil
}

func (im *Importer) siteForConfig(siteID string) (*registry.SiteRecord, error) {
	if err := config.ValidateSiteID(siteID); err != nil {
		return nil, err
	}
	rec, err := im.reg.GetSite(siteID)
	if err != nil {
		return nil, err
	}
	if rec == nil {
		return nil, fmt.Errorf("Mini App %q: %w", siteID, os.ErrNotExist)
	}
	if rec.Status != registry.StatusReady {
		return nil, fmt.Errorf("%w: site %q is %s", ErrPreviewStale, siteID, rec.Status)
	}
	return rec, nil
}

func (im *Importer) readSiteConfig(siteID string) (*SiteConfig, error) {
	dir := im.paths.SiteDir(siteID)
	info, err := os.Lstat(dir)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("installed Mini App directory is invalid")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	file, err := root.Lstat("manifest.json")
	if err != nil {
		return nil, err
	}
	if !file.Mode().IsRegular() {
		return nil, fmt.Errorf("installed manifest.json is not a regular file")
	}
	data, err := root.ReadFile("manifest.json")
	if err != nil {
		return nil, err
	}
	m, err := manifest.Parse(data)
	if err != nil {
		return nil, err
	}
	if m.ID != siteID {
		return nil, fmt.Errorf("manifest ID must match the installed Mini App %q", siteID)
	}
	return &SiteConfig{Manifest: m, Revision: fmt.Sprintf(`"%x"`, sha256.Sum256(data))}, nil
}
