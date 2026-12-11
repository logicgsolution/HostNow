package main

import (
	"embed"
	"os"

	"hostnow/core/internal/config"
	"hostnow/core/internal/importer"
	"hostnow/core/internal/registry"
)

//go:embed assets/hostnow-demo.zip
var bundledDemoFS embed.FS

// seedBundledDemo installs HostNow Interactive Demo v2.0.0 on first launch (when no sites exist)
// and upgrades legacy "hello-site" v1.0.0 (Phase 1 Demo) automatically.
func seedBundledDemo(paths *config.Paths, reg *registry.Registry) {
	sites, err := reg.ListSites()
	if err != nil {
		return
	}
	shouldInstall := len(sites) == 0
	if !shouldInstall {
		for _, s := range sites {
			if s.SiteID == "hello-site" && (s.Version == "1.0.0" || s.Version == "2.0.0" || s.Version == "2.1.0") && s.Status == registry.StatusReady {
				shouldInstall = true
				break
			}
		}
	}
	if !shouldInstall {
		return
	}

	raw, err := bundledDemoFS.ReadFile("assets/hostnow-demo.zip")
	if err != nil || len(raw) == 0 {
		return
	}
	tmp, err := os.CreateTemp(paths.StagingDir(), "bundled-demo-*.zip")
	if err != nil {
		return
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)
	if _, err := tmp.Write(raw); err != nil {
		_ = tmp.Close()
		return
	}
	if err := tmp.Close(); err != nil {
		return
	}

	im := importer.New(paths, reg)
	preview, err := im.Stage(tmpPath)
	if err != nil {
		return
	}
	if err := im.Commit(preview, true); err != nil {
		im.Abort(preview)
	}
}
