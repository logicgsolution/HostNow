package tunnel

import (
	"context"
	"fmt"
	"net"
	"net/netip"
	"slices"
	"strings"
	"sync/atomic"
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
		ip = DefaultLANIPv4()
	}
	if ip == "" {
		ip = "127.0.0.1"
	}
	return fmt.Sprintf("http://%s:%d", ip, localPort), nil
}

func (l *LANProvider) Stop() error { return nil }

var mobileLAN atomic.Pointer[[]string]

// SetMobileLAN publishes a snapshot from the Android network service. An
// empty list means no LAN, even if a private cellular route still exists.
func SetMobileLAN(csv string) {
	addresses := []string{}
	for _, s := range strings.Split(csv, ",") {
		ip, err := netip.ParseAddr(s)
		if err == nil && ip.Is4() && ip.IsPrivate() && !slices.Contains(addresses, s) {
			addresses = append(addresses, s)
		}
	}
	mobileLAN.Store(&addresses)
}

// ListLocalIPv4 returns all active non-loopback IPv4 addresses on the host machine.
func ListLocalIPv4() []string {
	if snapshot := mobileLAN.Load(); snapshot != nil {
		return slices.Clone(*snapshot)
	}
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
	return ips
}

// DefaultLANIPv4 favors the active private route over virtual adapters.
// Never choose a public interface automatically when the user selected LAN.
func DefaultLANIPv4() string {
	return preferredLAN(ListLocalIPv4(), outboundIPv4())
}

// InspectRoutes checks the OS route selection without sending a probe.
// A route alone cannot guarantee that the Internet is reachable.
func InspectRoutes(ips []string) (string, bool) {
	outbound := outboundIPv4()
	return preferredLAN(ips, outbound), outbound != ""
}

func preferredLAN(ips []string, outbound string) string {
	first := ""
	for _, ip := range ips {
		addr, err := netip.ParseAddr(ip)
		if err != nil || !addr.Is4() || !addr.IsPrivate() {
			continue
		}
		if ip == outbound {
			return ip
		}
		if first == "" {
			first = ip
		}
	}
	if first != "" {
		return first
	}
	return "127.0.0.1"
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
