package tunnel

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// QuickTunnelStartTimeout covers both hostname assignment and guest HTTPS readiness.
const QuickTunnelStartTimeout = 60 * time.Second

const quickTunnelDNSRetryAfter = 15 * time.Second

var (
	tryCloudflareRe   = regexp.MustCompile(`https://[a-z0-9-]+\.trycloudflare\.com`)
	ErrQuickTunnelDNS = errors.New("Cloudflare tunnel hostname did not resolve")
)

type cloudflareProcess struct {
	cmd      *exec.Cmd
	done     chan struct{}
	err      error  // available after done is closed
	lastLine string // last ERR/failed stderr line for diagnostics
}

// CloudflareProvider runs a managed cloudflared subprocess for the guest port.
type CloudflareProvider struct {
	mu            sync.Mutex
	binaryPath    string
	workDir       string
	process       *cloudflareProcess
	usedPublicDNS atomic.Bool
}

func NewCloudflareProvider() *CloudflareProvider {
	return &CloudflareProvider{
		binaryPath: "cloudflared",
	}
}

// NewBundledCloudflareProvider runs the APK's executable with private app paths.
func NewBundledCloudflareProvider(executable, workDir string) *CloudflareProvider {
	return &CloudflareProvider{binaryPath: executable, workDir: workDir}
}

func (c *CloudflareProvider) Name() string {
	if c.namedTunnelConfigured() {
		return "cloudflare-named-tunnel"
	}
	return "cloudflare-quick-tunnel"
}

func (c *CloudflareProvider) namedTunnelConfigured() bool {
	return strings.TrimSpace(os.Getenv("HOSTNOW_CF_TUNNEL_TOKEN")) != "" &&
		strings.TrimSpace(os.Getenv("HOSTNOW_CF_PUBLIC_URL")) != ""
}

// UsedPublicDNS reports whether the readiness check connected using Cloudflare DNS.
func (c *CloudflareProvider) UsedPublicDNS() bool { return c.usedPublicDNS.Load() }

func (c *CloudflareProvider) Start(ctx context.Context, localPort int) (string, error) {
	bin, err := exec.LookPath(c.binaryPath)
	if err != nil {
		if c.workDir != "" {
			return "", fmt.Errorf("cloudflared executable is unavailable in the Android app: %w", err)
		}
		return "", fmt.Errorf("cloudflared not found in PATH (install cloudflared or use --mode lan): %w", err)
	}
	timeoutCtx, cancel := context.WithTimeout(ctx, QuickTunnelStartTimeout)
	defer cancel()

	const maxQuickAttempts = 3
	var publicURL string
	for attempt := 0; attempt < maxQuickAttempts; attempt++ {
		retryAfter := quickTunnelDNSRetryAfter
		if attempt == maxQuickAttempts-1 {
			retryAfter = 0
		}
		forceHTTP2 := attempt > 0
		publicURL, err = c.startTunnel(timeoutCtx, bin, localPort, retryAfter, forceHTTP2)
		if err == nil || timeoutCtx.Err() != nil || c.Done() != nil {
			break
		}
		if errors.Is(err, ErrQuickTunnelDNS) {
			continue
		}
		// Retry once after a brief backoff if cloudflared exited transiently before publishing URL.
		if attempt == 0 && strings.Contains(err.Error(), "exited before publishing URL") && !strings.Contains(err.Error(), "429") {
			timer := time.NewTimer(2 * time.Second)
			select {
			case <-timeoutCtx.Done():
				timer.Stop()
				return "", err
			case <-timer.C:
			}
			continue
		}
		break
	}
	return publicURL, err
}

func (c *CloudflareProvider) startTunnel(ctx context.Context, bin string, localPort int, dnsRetryAfter time.Duration, forceHTTP2 bool) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	c.usedPublicDNS.Store(false)
	target := fmt.Sprintf("http://127.0.0.1:%d", localPort)
	namedToken := strings.TrimSpace(os.Getenv("HOSTNOW_CF_TUNNEL_TOKEN"))
	namedURL := strings.TrimRight(strings.TrimSpace(os.Getenv("HOSTNOW_CF_PUBLIC_URL")), "/")
	useNamed := namedToken != "" && namedURL != ""

	var args []string
	if useNamed {
		args = []string{"tunnel", "--no-autoupdate", "--metrics", "127.0.0.1:0", "run", "--token", namedToken, "--url", target}
	} else {
		args = []string{"tunnel", "--url", target, "--no-autoupdate", "--metrics", "127.0.0.1:0"}
	}
	if c.workDir != "" || forceHTTP2 {
		args = append(args, "--protocol", "http2")
	}
	cmd := exec.Command(bin, args...)
	if c.workDir != "" {
		cmd.Dir = c.workDir
		cmd.Env = append(cmd.Environ(), "HOME="+c.workDir, "TMPDIR="+c.workDir)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return "", fmt.Errorf("cloudflared stderr pipe: %w", err)
	}
	if err := cmd.Start(); err != nil {
		return "", fmt.Errorf("start cloudflared: %w", err)
	}

	process := &cloudflareProcess{cmd: cmd, done: make(chan struct{})}
	c.mu.Lock()
	c.process = process
	c.mu.Unlock()

	urlCh := make(chan string, 1)
	go func() {
		defer close(process.done)
		scanner := bufio.NewScanner(stderr)
		var announced bool
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line != "" && (strings.Contains(line, " ERR ") || strings.Contains(strings.ToLower(line), "failed") || strings.Contains(line, "429")) {
				process.lastLine = line
			}
			if !announced {
				if url := tryCloudflareRe.FindString(line); url != "" {
					urlCh <- url
					announced = true
				}
			}
		}
		scanErr := scanner.Err()
		if scanErr != nil {
			_ = cmd.Process.Kill()
		}
		process.err = errors.Join(scanErr, cmd.Wait())
	}()

	var publicURL string
	if useNamed {
		publicURL = namedURL
	} else {
		select {
		case publicURL = <-urlCh:
		case <-process.done:
			_ = c.Stop()
			detail := process.lastLine
			if strings.Contains(detail, "429") || strings.Contains(strings.ToLower(detail), "too many requests") {
				return "", errors.New("Cloudflare Quick Tunnel rate-limited (429 Too Many Requests) — please wait 30-60 seconds before restarting")
			}
			if detail != "" {
				return "", fmt.Errorf("cloudflared exited before publishing URL: %s", detail)
			}
			if process.err != nil {
				return "", fmt.Errorf("cloudflared exited before publishing URL: %w", process.err)
			}
			return "", errors.New("cloudflared exited before publishing URL")
		case <-ctx.Done():
			return "", errors.Join(fmt.Errorf("waiting for Cloudflare URL: %w", ctx.Err()), c.Stop())
		}
	}

	client := newCloudflareProbeClient(strings.TrimPrefix(publicURL, "https://"), &c.usedPublicDNS, c.workDir != "")
	defer client.CloseIdleConnections()
	if err := waitForGuestEndpoint(ctx, client, publicURL, process.done, dnsRetryAfter); err != nil {
		return "", errors.Join(err, c.Stop())
	}
	return publicURL, nil
}

// Done closes when cloudflared exits, even if it exited without an error.
func (c *CloudflareProvider) Done() <-chan struct{} {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.process == nil {
		return nil
	}
	return c.process.done
}

func (c *CloudflareProvider) Stop() error {
	c.mu.Lock()
	process := c.process
	c.mu.Unlock()
	if process == nil {
		return nil
	}

	select {
	case <-process.done:
	default:
		if err := process.cmd.Process.Kill(); err != nil && !errors.Is(err, os.ErrProcessDone) {
			return err
		}
		timer := time.NewTimer(3 * time.Second)
		defer timer.Stop()
		select {
		case <-process.done:
		case <-timer.C:
			return errors.New("cloudflared did not exit after stop")
		}
	}
	c.mu.Lock()
	if c.process == process {
		c.process = nil
	}
	c.mu.Unlock()
	return nil
}

func waitForGuestEndpoint(ctx context.Context, client *http.Client, publicURL string, done <-chan struct{}, dnsRetryAfter time.Duration) error {
	// Give a newly assigned hostname time to appear before the first DNS lookup.
	const probeDelay = time.Second
	timer := time.NewTimer(probeDelay)
	defer timer.Stop()

	var lastErr error
	var dnsFailureSince time.Time
	for {
		select {
		case <-done:
			return errors.New("cloudflared exited while connecting")
		case <-ctx.Done():
			cause := errors.Join(lastErr, ctx.Err())
			if errors.Is(ctx.Err(), context.DeadlineExceeded) && isDNSError(lastErr) {
				return fmt.Errorf("%w: %w", ErrQuickTunnelDNS, cause)
			}
			return fmt.Errorf("HTTPS tunnel did not reach HostNow: %w", cause)
		case <-timer.C:
		}

		probeErr := checkGuestEndpoint(ctx, client, publicURL)
		if probeErr == nil && ctx.Err() == nil {
			select {
			case <-done:
				return errors.New("cloudflared exited while connecting")
			default:
				return nil
			}
		}
		if ctx.Err() == nil || lastErr == nil {
			lastErr = probeErr
		}
		if !isDNSError(probeErr) {
			dnsFailureSince = time.Time{}
		} else if dnsFailureSince.IsZero() {
			dnsFailureSince = time.Now()
		} else if dnsRetryAfter > 0 && time.Since(dnsFailureSince) >= dnsRetryAfter {
			return fmt.Errorf("%w: %w", ErrQuickTunnelDNS, probeErr)
		}
		timer.Reset(probeDelay)
	}
}

func isDNSError(err error) bool {
	var dnsErr *net.DNSError
	return errors.As(err, &dnsErr)
}

// The protected session endpoint returns a recognizable response for an
// unauthenticated request. A readiness check never uses a room or session token.
func checkGuestEndpoint(ctx context.Context, client *http.Client, baseURL string) error {
	url := strings.TrimRight(baseURL, "/") + "/_hostnow/api/session"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 512))
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusForbidden || strings.TrimSpace(string(body)) != "Forbidden: please scan the HostNow QR code to join." {
		return fmt.Errorf("unexpected guest endpoint response (HTTP %d)", resp.StatusCode)
	}
	return nil
}
