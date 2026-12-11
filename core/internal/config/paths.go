package config

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
)

var validSiteIDRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)

// Paths manages the mandatory sandboxed directory layout under PrivateRoot:
//
//	<PrivateRoot>/
//	├── system/hostnow.db
//	├── staging/
//	└── apps/<site_id>/
//	    ├── manifest.json
//	    ├── public/
//	    └── data/store.db
type Paths struct {
	Root string
}

// DefaultRoot returns the OS-appropriate permanent HostNow data directory.
// On Windows this is %LocalAppData%\HostNow; on macOS/Linux this uses permanent app data
// directories rather than UserCacheDir so event databases survive cache cleanups.
func DefaultRoot() (string, error) {
	var target string
	switch runtime.GOOS {
	case "windows":
		if base, err := os.UserCacheDir(); err == nil && base != "" {
			target = filepath.Join(base, "HostNow")
		}
	case "darwin":
		if base, err := os.UserConfigDir(); err == nil && base != "" {
			target = filepath.Join(base, "HostNow")
		}
	default:
		if xdg := os.Getenv("XDG_DATA_HOME"); xdg != "" {
			target = filepath.Join(xdg, "HostNow")
		} else if home, err := os.UserHomeDir(); err == nil && home != "" {
			target = filepath.Join(home, ".local", "share", "HostNow")
		}
	}
	if target == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("resolve default data dir: %w", err)
		}
		target = filepath.Join(home, ".hostnow")
	}

	// Preserve compatibility if an older macOS/Linux installation already wrote to UserCacheDir.
	if runtime.GOOS != "windows" {
		if _, err := os.Stat(filepath.Join(target, "system", "hostnow.db")); os.IsNotExist(err) {
			if cacheBase, cerr := os.UserCacheDir(); cerr == nil && cacheBase != "" {
				legacy := filepath.Join(cacheBase, "HostNow")
				if _, lerr := os.Stat(filepath.Join(legacy, "system", "hostnow.db")); lerr == nil {
					return legacy, nil
				}
			}
		}
	}
	return target, nil
}

// ResolvePaths resolves the data directory without creating files or directories.
func ResolvePaths(root string) (*Paths, error) {
	if root == "" {
		var err error
		root, err = DefaultRoot()
		if err != nil {
			return nil, err
		}
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("abs root: %w", err)
	}
	return &Paths{Root: absRoot}, nil
}

// NewPaths initializes the top-level sandbox directory structure.
func NewPaths(root string) (*Paths, error) {
	p, err := ResolvePaths(root)
	if err != nil {
		return nil, err
	}
	for _, dir := range []string{p.SystemDir(), p.StagingDir(), p.BackupsDir(), p.AppsDir()} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return nil, fmt.Errorf("create dir %s: %w", dir, err)
		}
		info, err := os.Lstat(dir)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			return nil, fmt.Errorf("HostNow directory must be a regular directory: %s", dir)
		}
	}
	return p, nil
}

// ValidateSiteID ensures site_id is safe for filesystem paths.
func ValidateSiteID(siteID string) error {
	if !validSiteIDRe.MatchString(siteID) || !filepath.IsLocal(siteID) {
		return fmt.Errorf("invalid site_id %q: must match %s", siteID, validSiteIDRe.String())
	}
	return nil
}

func (p *Paths) SystemDir() string    { return filepath.Join(p.Root, "system") }
func (p *Paths) RegistryDB() string   { return filepath.Join(p.SystemDir(), "hostnow.db") }
func (p *Paths) WriterLockDB() string { return filepath.Join(p.SystemDir(), "writer-lock.db") }
func (p *Paths) StagingDir() string   { return filepath.Join(p.Root, "staging") }
func (p *Paths) BackupsDir() string   { return filepath.Join(p.Root, "backups") }
func (p *Paths) AppsDir() string      { return filepath.Join(p.Root, "apps") }

func (p *Paths) SiteDir(siteID string) string {
	return filepath.Join(p.AppsDir(), siteID)
}

func (p *Paths) SiteManifest(siteID string) string {
	return filepath.Join(p.SiteDir(siteID), "manifest.json")
}

func (p *Paths) SitePublicDir(siteID string) string {
	return filepath.Join(p.SiteDir(siteID), "public")
}

func (p *Paths) SiteAdminDir(siteID string) string {
	return filepath.Join(p.SiteDir(siteID), "admin")
}

func (p *Paths) SiteDataDir(siteID string) string {
	return filepath.Join(p.SiteDir(siteID), "data")
}

func (p *Paths) SiteStoreDB(siteID string) string {
	return filepath.Join(p.SiteDataDir(siteID), "store.db")
}
