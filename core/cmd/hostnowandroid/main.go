//go:build android && cgo

package main

import "C"

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"

	"hostnow/core/internal/adminui"
	"hostnow/core/internal/config"
	"hostnow/core/internal/engine"
	"hostnow/core/internal/importer"
	"hostnow/core/internal/registry"
)

type launchInfo struct {
	URL         string `json:"url,omitempty"`
	AppKey      string `json:"app_key,omitempty"`
	SystemToken string `json:"system_token,omitempty"`
	Language    string `json:"language,omitempty"`
	Error       string `json:"error,omitempty"`
}

type localHost struct {
	ui      *adminui.Server
	engine  *engine.Engine
	reg     *registry.Registry
	release func() error
}

var androidHost struct {
	sync.Mutex
	running *localHost
}

func startHost(dataDir, example, cloudflared string) (_ *localHost, err error) {
	paths, err := config.NewPaths(dataDir)
	if err != nil {
		return nil, err
	}
	release, err := registry.AcquireWriter(paths.WriterLockDB())
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			_ = release()
		}
	}()

	reg, err := registry.Open(paths.RegistryDB())
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			_ = reg.Close()
		}
	}()
	if _, err = registry.Reconcile(paths, reg); err != nil {
		return nil, err
	}

	if err = installExample(paths, reg, example); err != nil {
		return nil, err
	}

	eng := engine.NewWithCloudflared(paths, reg, cloudflared)
	ui, err := adminui.NewAndroidServer(paths, reg, eng)
	if err != nil {
		return nil, err
	}
	ui.Start()
	return &localHost{ui: ui, engine: eng, reg: reg, release: release}, nil
}

func installExample(paths *config.Paths, reg *registry.Registry, example string) error {
	marker := filepath.Join(paths.SystemDir(), "android-example-installed")
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		return err
	}
	sites, err := reg.ListSites()
	if err != nil {
		return err
	}
	if len(sites) == 0 {
		installer := importer.New(paths, reg)
		preview, err := installer.Stage(example)
		if err != nil {
			return err
		}
		defer installer.Abort(preview)
		if err := installer.Commit(preview, false); err != nil {
			return err
		}
	}
	return os.WriteFile(marker, nil, 0o600)
}

//export StartHostNowAndroid
func StartHostNowAndroid(dataDir, example, cloudflared *C.char) *C.char {
	androidHost.Lock()
	defer androidHost.Unlock()
	var response launchInfo
	if androidHost.running == nil {
		local, err := startHost(C.GoString(dataDir), C.GoString(example), C.GoString(cloudflared))
		if err != nil {
			response.Error = err.Error()
		} else {
			androidHost.running = local
		}
	}
	if host := androidHost.running; host != nil {
		response.URL = host.ui.URL()
		response.AppKey = host.ui.AppKey()
		response.SystemToken = host.ui.SystemToken()
		response.Language, _ = host.reg.UILanguage(context.Background())
	}
	payload, _ := json.Marshal(response)
	return C.CString(string(payload))
}

//export StopHostNowAndroid
func StopHostNowAndroid() *C.char {
	androidHost.Lock()
	defer androidHost.Unlock()
	host := androidHost.running
	if host == nil {
		return C.CString("")
	}
	uiCtx, cancelUI := context.WithTimeout(context.Background(), 5*time.Second)
	uiErr := host.ui.Shutdown(uiCtx)
	cancelUI()
	runCtx, cancelRun := context.WithTimeout(context.Background(), 5*time.Second)
	runErr := host.engine.StopSite(runCtx)
	cancelRun()
	err := errors.Join(uiErr, runErr, host.reg.Close(), host.release())
	androidHost.running = nil
	if err != nil {
		return C.CString(err.Error())
	}
	return C.CString("")
}

func main() {}
