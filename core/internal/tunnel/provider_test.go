package tunnel

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestTunnelWaitsForTheGuestEndpoint(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/_hostnow/api/session" || r.URL.RawQuery != "" || r.Header.Get("Cookie") != "" {
			t.Error("readiness check must use the public session path without credentials")
		}
		if calls.Add(1) == 1 {
			http.Error(w, "Starting", http.StatusServiceUnavailable)
			return
		}
		http.Error(w, "Forbidden: please scan the HostNow QR code to join.", http.StatusForbidden)
	}))
	defer server.Close()

	client := server.Client()
	transport := client.Transport
	var attempts atomic.Int32
	client.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if attempts.Add(1) == 1 {
			return nil, &net.DNSError{Err: "no such host", Name: req.URL.Hostname(), IsNotFound: true}
		}
		return transport.RoundTrip(req)
	})

	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	done := make(chan struct{})
	if err := waitForGuestEndpoint(ctx, client, server.URL, done, 0); err != nil || calls.Load() < 2 {
		t.Fatalf("expected the HTTPS check to wait until HostNow responds, got calls=%d, %v", calls.Load(), err)
	}
	close(done)
	if err := waitForGuestEndpoint(ctx, client, server.URL, done, 0); err == nil || !strings.Contains(err.Error(), "exited") {
		t.Fatalf("expected an early tunnel exit to fail startup, got %v", err)
	}
}

func TestTunnelReportsAnUnresolvedHostname(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2500*time.Millisecond)
	defer cancel()
	var attempts int
	client := &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			attempts++
			if attempts == 1 {
				return nil, &net.DNSError{Err: "no such host", Name: req.URL.Hostname(), IsNotFound: true}
			}
			<-req.Context().Done()
			return nil, req.Context().Err()
		}),
	}
	const tunnelURL = "https://hostnow-test.trycloudflare.com"
	err := waitForGuestEndpoint(ctx, client, tunnelURL, make(chan struct{}), 0)
	if !errors.Is(err, ErrQuickTunnelDNS) || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected a DNS error at the startup deadline, got %v", err)
	}
}

func TestTunnelConsecutiveDNSFailuresAllowAStartupRetry(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 7*time.Second)
	defer cancel()
	client := &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			return nil, &net.DNSError{Err: "no such host", Name: req.URL.Hostname(), IsNotFound: true}
		}),
	}
	const tunnelURL = "https://hostnow-test.trycloudflare.com"
	err := waitForGuestEndpoint(ctx, client, tunnelURL, make(chan struct{}), time.Second)
	if !errors.Is(err, ErrQuickTunnelDNS) || ctx.Err() != nil {
		t.Fatalf("expected to give up on the hostname with time left for a second one, got %v", err)
	}
}

func TestCloudflareDNSLooksUpPublicAddressesForTheTunnelHostname(t *testing.T) {
	const name = "hostnow-test.trycloudflare.com"
	for _, tt := range []struct {
		query, response, want string
	}{
		{"A", `{"Status":0,"Answer":[{"type":1,"data":"127.0.0.1"},{"type":1,"data":"192.0.2.10"}]}`, "192.0.2.10"},
		{"AAAA", `{"Status":0,"Answer":[{"type":28,"data":"::1"},{"type":28,"data":"2001:db8::10"}]}`, "2001:db8::10"},
		{"A", `{"Status":3}`, ""},
	} {
		client := &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				if req.URL.Scheme != "https" || req.URL.Host != "cloudflare-dns.com" ||
					req.URL.Path != "/dns-query" || req.URL.Query().Get("name") != name ||
					req.URL.Query().Get("type") != tt.query || req.Header.Get("Accept") != "application/dns-json" {
					t.Fatalf("unexpected Cloudflare DNS request: %s", req.URL)
				}
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(strings.NewReader(tt.response)),
				}, nil
			}),
		}
		got, err := lookupCloudflareDNS(context.Background(), client, name, tt.query)
		if tt.want == "" {
			if err == nil {
				t.Fatalf("expected unresolved name to fail, got %v", got)
			}
		} else if err != nil || len(got) != 1 || got[0].String() != tt.want {
			t.Fatalf("expected only public %s answer %s, got %v, %v", tt.query, tt.want, got, err)
		}
	}
}

func TestLANValidatesTheRequestedLocalAddress(t *testing.T) {
	ctx := context.Background()
	base, err := NewLANProvider("127.0.0.1").Start(ctx, 8080)
	if err != nil || base != "http://127.0.0.1:8080" {
		t.Fatalf("expected loopback URL, got %q, %v", base, err)
	}
	if _, err := NewLANProvider("not-an-ip").Start(ctx, 8080); err == nil {
		t.Fatal("expected invalid LAN IP to be rejected")
	}
}
