package engine

import (
	"context"
	"fmt"
	"time"

	"hostnow/core/internal/tunnel"
)

type managedTunnel interface {
	tunnel.Provider
	Done() <-chan struct{}
	UsedPublicDNS() bool
}

func (e *Engine) newQuickTunnel() managedTunnel {
	if e.tunnelFactory != nil {
		return e.tunnelFactory()
	}
	if e.cloudflaredExecutable != "" {
		return tunnel.NewBundledCloudflareProvider(e.cloudflaredExecutable, e.paths.SystemDir())
	}
	return tunnel.NewCloudflareProvider()
}

func (e *Engine) watchTunnel(ctx context.Context, active *activeSession, provider managedTunnel) {
	defer close(active.watchDone)
	for {
		select {
		case <-ctx.Done():
			return
		case <-provider.Done():
		}
		e.mu.Lock()
		if ctx.Err() != nil || e.active != active || e.status != HostOnline {
			e.mu.Unlock()
			return
		}
		e.status = hostTunnelDown
		active.authMgr.RetireTunnelOrigin(active.info.BaseURL, active.info.LocalURL)
		active.info.JoinURL = ""
		active.info.LocalJoinURL = fmt.Sprintf("%s/join?t=%s", active.info.LocalURL, active.authMgr.RoomToken())
		e.addLogLocked("Cloudflare Tunnel disconnected. Reconnecting…", "Cloudflare Tunnel ขาดการเชื่อมต่อ กำลังเชื่อมต่อใหม่…")
		e.mu.Unlock()
		if !e.reconnectTunnel(ctx, active, provider) {
			return
		}
	}
}

func (e *Engine) reconnectTunnel(ctx context.Context, active *activeSession, provider managedTunnel) bool {
	delay := time.Second
	for {
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return false
		case <-timer.C:
		}
		baseURL, err := provider.Start(ctx, active.srv.Port())
		if err != nil {
			delay = min(2*delay, 30*time.Second)
			continue
		}

		e.mu.Lock()
		if ctx.Err() != nil || e.active != active || e.status != hostTunnelDown {
			e.mu.Unlock()
			_ = provider.Stop()
			return false
		}
		active.authMgr.SetTrustedProxy(baseURL)
		active.authMgr.SetAllowedOrigins(baseURL, active.info.LocalURL)
		active.info.BaseURL = baseURL
		active.info.JoinURL = fmt.Sprintf("%s/join?t=%s", baseURL, active.authMgr.RoomToken())
		active.info.TunnelDNSFallback = provider.UsedPublicDNS()
		active.info.QRRevision++
		e.status = HostOnline
		e.addLogLocked("Cloudflare Tunnel reconnected. Share the new QR code.", "เชื่อม Cloudflare Tunnel แล้ว กรุณาแชร์ QR ใหม่")
		e.mu.Unlock()
		return true
	}
}
