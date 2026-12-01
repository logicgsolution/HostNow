package engine

import (
	"context"
	"errors"
	"fmt"
	"os"

	"hostnow/core/internal/config"
	"hostnow/core/internal/manifest"
	"hostnow/core/internal/registry"
	"hostnow/core/internal/storage"
)

func (e *Engine) readyManifest(siteID string) (*manifest.Manifest, error) {
	rec, err := e.reg.GetSite(siteID)
	if err != nil {
		return nil, fmt.Errorf("lookup site: %w", err)
	}
	if rec == nil {
		return nil, fmt.Errorf("site %q: %w", siteID, storage.ErrNotFound)
	}
	if rec.Status != registry.StatusReady {
		return nil, fmt.Errorf("%w: site %q is %s", storage.ErrBadRequest, siteID, rec.Status)
	}
	dir, err := os.Lstat(e.paths.SiteDir(siteID))
	if err != nil || !dir.IsDir() {
		return nil, fmt.Errorf("site %q has an invalid package directory", siteID)
	}
	root, err := os.OpenRoot(e.paths.SiteDir(siteID))
	if err != nil {
		return nil, err
	}
	defer root.Close()
	data, err := root.ReadFile("manifest.json")
	if err != nil {
		return nil, fmt.Errorf("load site manifest: %w", err)
	}
	m, err := manifest.Parse(data)
	if err != nil {
		return nil, fmt.Errorf("load site manifest: %w", err)
	}
	if m.ID != siteID {
		return nil, fmt.Errorf("manifest ID %q must match the installed site %q", m.ID, siteID)
	}
	return m, nil
}

func (e *Engine) storeManifest(siteID string) (*manifest.Manifest, error) {
	rec, err := e.reg.GetSite(siteID)
	if err != nil {
		return nil, fmt.Errorf("lookup site: %w", err)
	}
	if rec == nil {
		return nil, fmt.Errorf("site %q: %w", siteID, storage.ErrNotFound)
	}
	if rec.Status == registry.StatusReady {
		return e.readyManifest(siteID)
	}
	if rec.Status != registry.StatusNeedsRecovery {
		return nil, fmt.Errorf("%w: site %q is %s", storage.ErrBadRequest, siteID, rec.Status)
	}
	// Allow inspecting and exporting preserved store.db for quarantined needs_recovery sites.
	if _, err := os.Lstat(e.paths.SiteStoreDB(siteID)); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, storage.ErrNotFound
		}
		return nil, err
	}
	if root, err := os.OpenRoot(e.paths.SiteDir(siteID)); err == nil {
		defer root.Close()
		if data, rerr := root.ReadFile("manifest.json"); rerr == nil {
			if m, perr := manifest.Parse(data); perr == nil && m.ID == siteID {
				return m, nil
			}
		}
	}
	return manifest.DefaultStaticManifest(siteID, rec.Name), nil
}

// WithSiteStore gives the loopback Admin API access to a site's data while
// preventing stop, update and delete from invalidating the store.
func (e *Engine) WithSiteStore(ctx context.Context, siteID string, use func(*storage.Store, string) error) error {
	if err := config.ValidateSiteID(siteID); err != nil {
		return fmt.Errorf("%w: %v", storage.ErrBadRequest, err)
	}
	e.mutations.Lock()
	defer e.mutations.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	e.mu.Lock()
	active := e.active
	e.mu.Unlock()
	if active != nil && active.info.SiteID == siteID && active.store != nil {
		return use(active.store, active.info.RunID)
	}
	m, err := e.storeManifest(siteID)
	if err != nil {
		return err
	}
	if len(m.Collections) == 0 {
		if _, err := os.Lstat(e.paths.SiteStoreDB(siteID)); errors.Is(err, os.ErrNotExist) {
			return storage.ErrNotFound
		} else if err != nil {
			return err
		}
	}
	dataStore, err := storage.Open(ctx, e.paths, m)
	if err != nil {
		return err
	}
	defer dataStore.Close()
	return use(dataStore, "")
}
