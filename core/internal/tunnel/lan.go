package tunnel

import (
	"context"
	"fmt"
	"net"
	"net/netip"
	"runtime"
	"slices"
	"strings"
)

// LANProvider exposes the server directly over the host's local Wi-Fi / LAN IPv4 address (SPEC §3.2).
type LANProvider struct {
	overrideIP string
}

func NewLANProvider(overrideIP string) *LANProvider {
	return &LANProvider{overrideIP: strings.TrimSpace(overrideIP)}
}

func (l *LANProvider) Name() string { return "lan-direct" }

func (l *LANProvider) Start(_ context.Context, localPort int) (string, error) {
	ip := l.overrideIP
	if ip != "" {
		parsed, err := netip.ParseAddr(ip)
		if err != nil || !parsed.Is4() || (ip != "127.0.0.1" && !slices.Contains(ListLocalIPv4(), ip)) {
			return "", fmt.Errorf("LAN IP %q is not an active IPv4 address on this computer", ip)
		}
	} else {
		ip = detectOutboundIPv4()
	}
	if ip == "" {
		ip = "127.0.0.1"
	}
	return fmt.Sprintf("http://%s:%d", ip, localPort), nil
}

func (l *LANProvider) Stop() error { return nil }

// ListLocalIPv4 returns all active non-loopback IPv4 addresses on the host machine.
func ListLocalIPv4() []string {
	var ips []string
	seen := map[string]bool{}
	ifaces, _ := net.Interfaces()
	add := func(addrs []net.Addr) {
		for _, a := range addrs {
			if ipnet, ok := a.(*net.IPNet); ok && ipnet.IP != nil {
				if ip4 := ipnet.IP.To4(); ip4 != nil && !ip4.IsLoopback() {
					s := ip4.String()
					if !seen[s] {
						seen[s] = true
						ips = append(ips, s)
					}
				}
			}
		}
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err == nil {
			add(addrs)
		}
	}
	// Android may deny link enumeration even when the device owns a LAN address.
	if runtime.GOOS == "android" && len(ips) == 0 {
		addrs, _ := net.InterfaceAddrs()
		add(addrs)
		if len(ips) == 0 {
			if ip := outboundIPv4(); ip != "" {
				ips = append(ips, ip)
			}
		}
	}
	return ips
}

func detectOutboundIPv4() string {
	if ip := outboundIPv4(); ip != "" {
		return ip
	}
	ips := ListLocalIPv4()
	if len(ips) > 0 {
		return ips[0]
	}
	return ""
}

func outboundIPv4() string {
	conn, err := net.Dial("udp", "1.1.1.1:80")
	if err == nil {
		defer conn.Close()
		if addr, ok := conn.LocalAddr().(*net.UDPAddr); ok && addr.IP != nil {
			if ip4 := addr.IP.To4(); ip4 != nil && !ip4.IsLoopback() {
				return ip4.String()
			}
		}
	}
	return ""
}
