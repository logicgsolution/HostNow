package adminui

import (
	"fmt"
	"os"
	"testing"
	"time"

	"hostnow/core/internal/config"
	"hostnow/core/internal/manifest"
	"hostnow/core/internal/registry"
)

func catalogFixture(t testing.TB, count int) (*config.Paths, []registry.SiteRecord) {
	t.Helper()
	paths, err := config.NewPaths(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	records := make([]registry.SiteRecord, count)
	for i := range count {
		id := fmt.Sprintf("site-%d", i)
		records[i] = registry.SiteRecord{SiteID: id, Status: "ready", Name: id, Version: "1"}
		if err := os.MkdirAll(paths.SiteDataDir(id), 0700); err != nil {
			t.Fatal(err)
		}
		writeLimit(t, paths, id, 42)
	}
	return paths, records
}

func writeLimit(t testing.TB, paths *config.Paths, id string, limit int) {
	t.Helper()
	raw := fmt.Sprintf(`{"id":"%s","limits":{"max_sessions":%d}}`, id, limit)
	if err := os.WriteFile(paths.SiteManifest(id), []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestDashboardCacheRefresh(t *testing.T) {
	paths, records := catalogFixture(t, 2)
	var catalog dashboardCatalog
	summary := func() SiteSummary { return catalog.summaries(paths, records)[0] }
	id := records[0].SiteID
	if s := summary(); s.MaxSessions != 42 || s.HasStore {
		t.Fatal(s)
	}
	entry := catalog.items[id]
	records[0].Name = "New name"
	if err := os.WriteFile(paths.SiteStoreDB(id), []byte("test"), 0600); err != nil {
		t.Fatal(err)
	}
	if s := summary(); s.Name != "New name" || !s.HasStore || s.StoreBytes != 4 || catalog.items[id] != entry {
		t.Fatal("cache hit should still use the current store size and app name", s)
	}
	writeLimit(t, paths, id, 6)
	if s := summary(); s.MaxSessions != 6 {
		t.Fatal("changed manifest", s)
	}
	writeLimit(t, paths, id, 7)
	records[0].UpdatedAt = time.Now()
	if s := summary(); s.MaxSessions != 7 {
		t.Fatal("new registry revision", s)
	}
	catalog.invalidate(id)
	if _, ok := catalog.items[id]; ok {
		t.Fatal("explicit invalidation retained entry")
	}
	if s := summary(); s.MaxSessions != 7 {
		t.Fatal(s)
	}
	if err := os.Remove(paths.SiteManifest(id)); err != nil {
		t.Fatal(err)
	}
	if s := summary(); s.MaxSessions != manifest.DefaultMaxSessions || len(catalog.items) != 1 {
		t.Fatal("missing file", s)
	}
	writeLimit(t, paths, id, 8)
	records = records[:1]
	if s := summary(); s.MaxSessions != 8 || len(catalog.items) != 1 {
		t.Fatal("new manifest or removed site", s)
	}
	if err := os.WriteFile(paths.SiteManifest(id), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if s := summary(); s.MaxSessions != manifest.DefaultMaxSessions || len(catalog.items) != 0 {
		t.Fatal("invalid file", s)
	}
}

func BenchmarkDashboardCatalog(b *testing.B) {
	for _, count := range []int{4, 50} {
		paths, records := catalogFixture(b, count)
		for _, warm := range []bool{false, true} {
			b.Run(fmt.Sprintf("sites_%d/warm_%t", count, warm), func(b *testing.B) {
				var c dashboardCatalog
				c.summaries(paths, records)
				b.ReportAllocs()
				for b.Loop() {
					if !warm {
						c.items = nil
					}
					if sites := c.summaries(paths, records); len(sites) != count || sites[0].MaxSessions != 42 {
						b.Fatal("incomplete summary")
					}
				}
			})
		}
	}
}
