package engine

import (
	"context"
	"os/exec"

	"hostnow/core/internal/brand"
	"hostnow/core/internal/tunnel"
)

type Health struct {
	PrivateIP       string  `json:"private_ip,omitempty"`
	HasRoute        bool    `json:"has_route"`
	TunnelAvailable bool    `json:"tunnel_available"`
	FreeBytes       *uint64 `json:"free_bytes"`
	Battery         *int    `json:"battery"`
	OnPower         bool    `json:"on_power"`
}

func (e *Engine) Health(ips []string) Health {
	ip, route := tunnel.InspectRoutes(ips)
	if ip == "127.0.0.1" {
		ip = ""
	}
	binary := e.cloudflaredExecutable
	if binary == "" {
		binary = "cloudflared"
	}
	_, err := exec.LookPath(binary)
	pct, power := batteryStatus()
	return Health{PrivateIP: ip, HasRoute: route, TunnelAvailable: err == nil, FreeBytes: freeSpace(e.paths.Root), Battery: pct, OnPower: power}
}

// SaveBrand serializes changes with launch so guests see one identity per run.
func (e *Engine) SaveBrand(ctx context.Context, id string, b *brand.Brand) error {
	e.mutations.Lock()
	defer e.mutations.Unlock()
	if e.siteIsActive(id) {
		return ErrSiteActive
	}
	if _, err := e.readyManifest(id); err != nil {
		return err
	}
	return e.reg.SaveBrand(ctx, id, b)
}

func (e *Engine) DismissRun(ctx context.Context, id, run string) error {
	e.mutations.Lock()
	defer e.mutations.Unlock()
	if e.siteIsActive(id) {
		return ErrSiteActive
	}
	return e.reg.CloseRun(ctx, id, run)
}
