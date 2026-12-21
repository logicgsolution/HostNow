package adminui

import (
	"os"
	"sync"
	"time"

	"hostnow/core/internal/config"
	"hostnow/core/internal/manifest"
	"hostnow/core/internal/registry"
)

// Only cache display fields. Installation, launch and permission checks always
// load the real manifest. Store usage and registry fields are live on every poll.
type dashboardCatalog struct {
	mu    sync.Mutex
	items map[string]catalogItem
}

type catalogItem struct {
	modified, updated, expires time.Time
	size                       int64
	kind                       string
	maxSessions, limitMB       int
	hasStore                   bool
}

func (c *dashboardCatalog) invalidate(id string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.items, id)
}

func (c *dashboardCatalog) summaries(paths *config.Paths, recs []registry.SiteRecord) []SiteSummary {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := time.Now()
	next := make(map[string]catalogItem, len(recs))
	sites := make([]SiteSummary, 0, len(recs))
	for _, rec := range recs {
		id := rec.SiteID
		item := catalogItem{kind: "static", maxSessions: manifest.DefaultMaxSessions}
		path := paths.SiteManifest(id)
		if info, err := os.Lstat(path); err == nil && info.Mode().IsRegular() {
			cached, ok := c.items[id]
			if ok && cached.updated.Equal(rec.UpdatedAt) && cached.modified.Equal(info.ModTime()) &&
				cached.size == info.Size() && now.Before(cached.expires) {
				item = cached
			} else if m, err := manifest.LoadFile(path); err == nil {
				item = catalogItem{
					modified: info.ModTime(), updated: rec.UpdatedAt, size: info.Size(),
					// Bound stale display after a manual edit preserving file timestamps.
					expires: now.Add(time.Minute), kind: m.Type, maxSessions: m.Limits.MaxSessions,
					limitMB: m.Limits.MaxDBSizeMB, hasStore: len(m.Collections) > 0,
				}
			}
			if !item.expires.IsZero() {
				next[id] = item
			}
		}
		sum := SiteSummary{SiteID: id, Name: rec.Name, Version: rec.Version, Status: rec.Status,
			Type: item.kind, MaxSessions: item.maxSessions, StoreLimitMB: item.limitMB, HasStore: item.hasStore}
		if info, err := os.Lstat(paths.SiteStoreDB(id)); err == nil && info.Mode().IsRegular() {
			sum.StoreBytes = info.Size()
			sum.HasStore = true
		}
		sites = append(sites, sum)
	}
	c.items = next
	return sites
}
