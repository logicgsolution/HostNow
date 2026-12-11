package adminui

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"hostnow/core/internal/importer"
)

const (
	DefaultMarketCatalogURL = "https://raw.githubusercontent.com/logicgsolution/HostNow/main/market/catalog.json"
	maxCatalogBytes         = 2 << 20 // 2 MiB
)

type MarketCatalog struct {
	SchemaVersion int          `json:"schema_version"`
	MarketName    string       `json:"market_name"`
	UpdatedAt     string       `json:"updated_at"`
	Offline       bool         `json:"offline,omitempty"`
	Items         []MarketItem `json:"items"`
}

type MarketItem struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	NameTH        string `json:"name_th,omitempty"`
	Description   string `json:"description"`
	DescriptionTH string `json:"description_th,omitempty"`
	Category      string `json:"category"`
	Author        string `json:"author"`
	AuthorURL     string `json:"author_url,omitempty"`
	Version       string `json:"version"`
	SizeKB        int    `json:"size_kb"`
	HasStore      bool   `json:"has_store,omitempty"`
	HasRealtime   bool   `json:"has_realtime,omitempty"`
	HasAdmin      bool   `json:"has_admin,omitempty"`
	DownloadURL   string `json:"download_url"`
	SHA256        string `json:"sha256"`
}

var fallbackMarketCatalog = MarketCatalog{
	SchemaVersion: 1,
	MarketName:    "HostNow Official SubApp Market",
	UpdatedAt:     "2026-12-11",
	Items:         []MarketItem{},
}

var marketDialer = &net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}

func isBlockedMarketIP(ip net.IP) bool {
	if ip == nil {
		return true
	}
	if v4 := ip.To4(); v4 != nil {
		ip = v4
	}
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified()
}

// marketHTTPClient enforces DNS-level SSRF protection by validating resolved IPs before dialing.
var marketHTTPClient = &http.Client{
	Timeout: 25 * time.Second,
	Transport: &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			if allowTestMarketURLs {
				return marketDialer.DialContext(ctx, network, addr)
			}
			host, port, err := net.SplitHostPort(addr)
			if err != nil {
				return nil, err
			}
			ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
			if err != nil || len(ips) == 0 {
				return nil, fmt.Errorf("resolve market host %q: %w", host, err)
			}
			for _, ipAddr := range ips {
				if isBlockedMarketIP(ipAddr.IP) {
					return nil, errors.New("market host resolved to a private or loopback IP address")
				}
			}
			return marketDialer.DialContext(ctx, network, net.JoinHostPort(ips[0].IP.String(), port))
		},
	},
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 5 {
			return errors.New("too many redirects")
		}
		return validatePublicMarketURL(req.URL.String(), allowTestMarketURLs)
	},
}

var allowTestMarketURLs = false

func validatePublicMarketURL(raw string, allowTest bool) error {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" {
		return errors.New("invalid URL")
	}
	if allowTest && (u.Scheme == "http" || u.Scheme == "https") {
		return nil
	}
	if u.Scheme != "https" {
		return errors.New("market URLs must use https://")
	}
	host := u.Hostname()
	if strings.EqualFold(host, "localhost") || strings.HasSuffix(strings.ToLower(host), ".local") {
		return errors.New("local hosts are not allowed for market downloads")
	}
	if ip := net.ParseIP(host); ip != nil && isBlockedMarketIP(ip) {
		return errors.New("private IP addresses are not allowed for market downloads")
	}
	return nil
}

func (s *Server) handleMarketCatalog(w http.ResponseWriter, r *http.Request) {
	catalogURL := strings.TrimSpace(r.URL.Query().Get("url"))
	custom := catalogURL != ""
	if !custom {
		catalogURL = DefaultMarketCatalogURL
	}
	if err := validatePublicMarketURL(catalogURL, allowTestMarketURLs); err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, catalogURL, nil)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "HostNow-Market/1.0")

	resp, err := marketHTTPClient.Do(req)
	if err != nil {
		if !custom {
			fb := fallbackMarketCatalog
			fb.Offline = true
			writeJSON(w, http.StatusOK, fb)
			return
		}
		writeJSONError(w, http.StatusBadGateway, "could not reach market catalog: "+err.Error())
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		if !custom {
			fb := fallbackMarketCatalog
			fb.Offline = true
			writeJSON(w, http.StatusOK, fb)
			return
		}
		writeJSONError(w, http.StatusBadGateway, fmt.Sprintf("market catalog returned HTTP %d", resp.StatusCode))
		return
	}

	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxCatalogBytes+1))
	if err != nil || int64(len(raw)) > maxCatalogBytes {
		writeJSONError(w, http.StatusBadGateway, "market catalog is invalid or too large")
		return
	}
	var cat MarketCatalog
	if err := json.Unmarshal(raw, &cat); err != nil {
		writeJSONError(w, http.StatusBadGateway, "invalid market catalog JSON")
		return
	}
	if cat.Items == nil {
		cat.Items = []MarketItem{}
	}
	writeJSON(w, http.StatusOK, cat)
}

func (s *Server) stageMarketPackage(w http.ResponseWriter, r *http.Request) *importer.ImportPreview {
	var req struct {
		DownloadURL string `json:"download_url"`
		SHA256      string `json:"sha256"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request body")
		return nil
	}
	if err := validatePublicMarketURL(req.DownloadURL, allowTestMarketURLs); err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return nil
	}
	wantHash := strings.ToLower(strings.TrimSpace(req.SHA256))
	if len(wantHash) != 64 {
		writeJSONError(w, http.StatusBadRequest, "market package requires a valid 64-character sha256 checksum")
		return nil
	}
	if _, err := hex.DecodeString(wantHash); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid sha256 hex")
		return nil
	}

	dlCtx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	httpReq, err := http.NewRequestWithContext(dlCtx, http.MethodGet, req.DownloadURL, nil)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return nil
	}
	httpReq.Header.Set("User-Agent", "HostNow-Market/1.0")

	resp, err := marketHTTPClient.Do(httpReq)
	if err != nil {
		writeJSONError(w, http.StatusBadGateway, "download failed: "+err.Error())
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		writeJSONError(w, http.StatusBadGateway, fmt.Sprintf("download returned HTTP %d", resp.StatusCode))
		return nil
	}

	tmp, err := os.CreateTemp(s.paths.StagingDir(), "market-*.zip")
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "could not create staging file")
		return nil
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)

	hasher := sha256.New()
	n, copyErr := io.Copy(io.MultiWriter(tmp, hasher), io.LimitReader(resp.Body, importer.MaxPackageBytes+1))
	closeErr := tmp.Close()
	if copyErr != nil || closeErr != nil {
		writeJSONError(w, http.StatusBadGateway, "failed to save downloaded package")
		return nil
	}
	if n > importer.MaxPackageBytes {
		writeJSONError(w, http.StatusRequestEntityTooLarge, "downloaded package exceeds 110 MiB limit")
		return nil
	}

	gotHash := hex.EncodeToString(hasher.Sum(nil))
	if gotHash != wantHash {
		writeJSONError(w, http.StatusBadRequest, "package SHA-256 verification failed")
		return nil
	}

	preview, err := s.im.Stage(tmpPath)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return nil
	}
	return preview
}
