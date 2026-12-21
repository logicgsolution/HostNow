// Package starter makes the same offline library available on every host.
package starter

import (
	"embed"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"hostnow/core/internal/config"
	"hostnow/core/internal/importer"
	"hostnow/core/internal/manifest"
	"hostnow/core/internal/registry"
)

// Embed only reviewed packages, even in a checkout with older ZIP files.
//
//go:embed assets/hostnow-demo.zip assets/live-presence.zip assets/survey-studio.zip assets/moon-village.zip
var packages embed.FS

// Package IDs are an allowlist. Never resolve a user-supplied archive path.
var filenames = map[string]string{
	"smart-cafe":    "hostnow-demo.zip",
	"live-presence": "live-presence.zip",
	"survey-studio": "survey-studio.zip",
	"moon-village":  "moon-village.zip",
}

func Stage(paths *config.Paths, im *importer.Importer, id string) (*importer.ImportPreview, error) {
	name, ok := filenames[id]
	if !ok {
		return nil, errors.New("unknown starter app")
	}
	raw, err := packages.ReadFile("assets/" + name)
	if err != nil {
		return nil, err
	}
	f, err := os.CreateTemp(paths.StagingDir(), "starter-*.zip")
	if err != nil {
		return nil, err
	}
	defer os.Remove(f.Name())
	_, writeErr := f.Write(raw)
	if err := errors.Join(writeErr, f.Close()); err != nil {
		return nil, err
	}
	p, err := im.Stage(f.Name())
	if err != nil {
		return nil, err
	}
	// Only explicitly reviewed upgrades of known starters may replace an install.
	upgrade := false
	if p.IsUpdate && ((id == "smart-cafe" && p.Manifest.Version == "4.0.0") ||
		(id == "moon-village" && p.Manifest.Version == "1.2.0") ||
		(id == "live-presence" && p.Manifest.Version == "3.1.0")) {
		old, loadErr := manifest.LoadFile(filepath.Join(paths.SiteDir(id), "manifest.json"))
		upgrade = loadErr == nil && ((id == "smart-cafe" && strings.HasPrefix(old.Version, "3.")) ||
			(id == "moon-village" && (old.Version == "1.0.0" || old.Version == "1.1.0")) ||
			(id == "live-presence" && (old.Version == "1.0.0" || old.Version == "2.0.0" || old.Version == "3.0.0")))
	}
	if p.Manifest.ID != id || (p.IsUpdate && !upgrade) {
		im.Abort(p)
		return nil, fmt.Errorf("cannot install starter %q over an existing site", id)
	}
	return p, nil
}

// Seed runs under the data-directory writer lock. Only the first launch of a
// fresh library gets starter apps. Deleting the last site must remain permanent.
func Seed(paths *config.Paths, reg *registry.Registry) error {
	marker := filepath.Join(paths.SystemDir(), "starters-initialized")
	for _, file := range []string{marker, filepath.Join(paths.SystemDir(), "android-example-installed")} {
		if _, err := os.Lstat(file); err == nil {
			return nil
		} else if !os.IsNotExist(err) {
			return err
		}
	}
	sites, err := reg.ListSites()
	if err != nil {
		return err
	}
	if len(sites) == 0 {
		im := importer.New(paths, reg)
		for _, id := range slices.Sorted(maps.Keys(filenames)) {
			p, err := Stage(paths, im, id)
			if err != nil {
				return err
			}
			err = im.Commit(p, false)
			im.Abort(p)
			if err != nil {
				return err
			}
		}
	}
	return os.WriteFile(marker, nil, 0600)
}
