package tunnel

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"sync/atomic"
	"time"
)

const cloudflareDNSURL = "https://cloudflare-dns.com/dns-query"

// Only the readiness probe can use this resolver. The request URL and TLS name
// remain the Quick Tunnel hostname.
func newCloudflareProbeClient(hostname string, usedPublicDNS *atomic.Bool, preferIPv4 bool) *http.Client {
	noRedirect := func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }
	resolver := &http.Client{Timeout: 2 * time.Second, CheckRedirect: noRedirect}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	dial := transport.DialContext
	transport.DialContext = func(ctx context.Context, network, address string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(address)
		if err != nil || host != hostname {
			return dial(ctx, network, address)
		}

		// A mobile network can advertise IPv6 even when its route to this edge
		// is unusable. Leave time for the normal dual-stack dial and DNS fallback.
		if preferIPv4 && network == "tcp" {
			ipv4Ctx, cancel := context.WithTimeout(ctx, 1500*time.Millisecond)
			conn, err := dial(ipv4Ctx, "tcp4", address)
			cancel()
			if err == nil {
				return conn, nil
			}
		}

		systemCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		conn, systemErr := dial(systemCtx, network, address)
		cancel()
		if systemErr == nil || (!preferIPv4 && !isDNSError(systemErr)) {
			return conn, systemErr
		}

		fallbackCtx, cancel := context.WithTimeout(ctx, 6*time.Second)
		defer cancel()
		var lookupErr, dialErr error
		for _, recordType := range []string{"A", "AAAA"} {
			addresses, err := lookupCloudflareDNS(fallbackCtx, resolver, hostname, recordType)
			if err != nil {
				lookupErr = errors.Join(lookupErr, err)
				continue
			}
			for _, ip := range addresses {
				attempt, cancel := context.WithTimeout(fallbackCtx, 1500*time.Millisecond)
				conn, err := dial(attempt, network, net.JoinHostPort(ip.String(), port))
				cancel()
				if err == nil {
					usedPublicDNS.Store(true)
					return conn, nil
				}
				dialErr = errors.Join(dialErr, err)
			}
		}
		if dialErr != nil {
			return nil, fmt.Errorf("could not connect to the tunnel using Cloudflare DNS: %w", dialErr)
		}
		return nil, errors.Join(systemErr, fmt.Errorf("Cloudflare DNS: %w", lookupErr))
	}
	return &http.Client{
		Transport:     transport,
		Timeout:       10 * time.Second,
		CheckRedirect: noRedirect,
	}
}

func lookupCloudflareDNS(ctx context.Context, client *http.Client, name, recordType string) ([]netip.Addr, error) {
	query := url.Values{"name": {name}, "type": {recordType}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, cloudflareDNSURL+"?"+query.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/dns-json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("DNS resolver returned HTTP %d", resp.StatusCode)
	}

	var reply struct {
		Status int
		Answer []struct {
			Type int
			Data string
		}
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 16<<10)).Decode(&reply); err != nil {
		return nil, err
	}
	if reply.Status != 0 {
		return nil, fmt.Errorf("DNS resolver returned status %d for %s", reply.Status, name)
	}
	var addresses []netip.Addr
	for _, answer := range reply.Answer {
		ip, err := netip.ParseAddr(answer.Data)
		if err != nil || !ip.IsGlobalUnicast() || ip.IsPrivate() {
			continue
		}
		if (recordType == "A" && answer.Type == 1 && ip.Is4()) ||
			(recordType == "AAAA" && answer.Type == 28 && ip.Is6() && !ip.Is4In6()) {
			addresses = append(addresses, ip)
		}
	}
	if len(addresses) == 0 {
		return nil, fmt.Errorf("no %s records for %s", recordType, name)
	}
	return addresses, nil
}
