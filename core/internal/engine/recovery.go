package engine

import (
	"context"
	"fmt"
	"slices"
	"strings"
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
		e.noteLocked("tunnel_down")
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
		e.noteLocked("tunnel_restored")
		e.addLogLocked("Cloudflare Tunnel reconnected. Share the new QR code.", "เชื่อม Cloudflare Tunnel แล้ว กรุณาแชร์ QR ใหม่")
		e.mu.Unlock()
		return true
	}
}

// A pinned LAN waits for that address. Auto follows only a private IPv4.
// Neither can change a local session into an Internet tunnel.
func (e *Engine) watchLAN(ctx context.Context, a *activeSession, pinned string, port int) {
	defer close(a.watchDone)
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			ip := pinned
			if ip == "" {
				ip = tunnel.DefaultLANIPv4()
			} else if !slices.Contains(tunnel.ListLocalIPv4(), ip) {
				ip = ""
			}
			e.refreshLAN(a, ip, port)
		}
	}
}

func (e *Engine) refreshLAN(a *activeSession, ip string, port int) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.active != a || e.status == hostStopping || a.info.Mode != ModeLAN {
		return
	}
	i := &a.info
	if ip == "127.0.0.1" {
		ip = ""
	}
	if !i.LocalOnly && strings.HasPrefix(i.BaseURL, "http://"+ip+":") {
		return
	}
	if !i.LocalOnly {
		a.srv.DropLAN()
		// Browser cookies do not migrate to a new IP. Keep loopback guests.
		a.authMgr.RetireTunnelOrigin(i.BaseURL, i.LocalURL)
		i.LocalJoinURL = i.LocalURL + "/join?t=" + a.authMgr.RoomToken()
		i.LocalOnly = true
		i.BaseURL = i.LocalURL
		i.JoinURL = ""
		e.status = hostLANDown
		e.noteLocked("lan_down")
		e.addLogLocked("LAN disconnected. Keeping this run open.", "LAN ขาดการเชื่อมต่อ กำลังรอเครือข่ายในรอบเดิม")
	}
	if ip == "" {
		return
	}
	base, err := a.srv.AttachLAN(ip, port)
	if err != nil {
		if e.status != hostLANDown {
			e.addLogLocked("Waiting for a LAN connection.", "กำลังรอเชื่อมต่อ LAN")
			i.JoinURL = ""
			e.status = hostLANDown
			e.noteLocked("lan_bind_failed")
		}
		return
	}
	a.authMgr.SetAllowedOrigins(base, i.LocalURL)
	i.BaseURL = base
	i.LocalOnly = false
	i.JoinURL = base + "/join?t=" + a.authMgr.RoomToken()
	i.QRRevision++
	e.status = HostOnline
	e.noteLocked("lan_restored")
	e.addLogLocked("LAN restored. Share the new QR code.", "เชื่อม LAN แล้ว โปรดแชร์ QR ใหม่")
}
