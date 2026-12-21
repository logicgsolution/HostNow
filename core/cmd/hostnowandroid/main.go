//go:build android && cgo

package main

import "C"

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"time"

	"hostnow/core/internal/adminui"
	"hostnow/core/internal/config"
	"hostnow/core/internal/engine"
	"hostnow/core/internal/registry"
	"hostnow/core/internal/starter"
	"hostnow/core/internal/tunnel"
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

func startHost(dataDir, cloudflared string) (_ *localHost, err error) {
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

	if err = starter.Seed(paths, reg); err != nil {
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

//export HostNowBackgroundState
func HostNowBackgroundState() C.int {
	androidHost.Lock()
	defer androidHost.Unlock()
	if androidHost.running == nil {
		return 0
	}
	state := androidHost.running.engine.Summary()
	if state.Active == nil {
		return 0
	}
	if state.HostStatus != engine.HostOnline {
		return 2
	}
	return 1
}

//export SetHostNowLAN
func SetHostNowLAN(ips *C.char) {
	tunnel.SetMobileLAN(C.GoString(ips))
}

//export StartHostNowAndroid
func StartHostNowAndroid(dataDir, cloudflared *C.char) *C.char {
	androidHost.Lock()
	defer androidHost.Unlock()
	var response launchInfo
	if androidHost.running == nil {
		local, err := startHost(C.GoString(dataDir), C.GoString(cloudflared))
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
