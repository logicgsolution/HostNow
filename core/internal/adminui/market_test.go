package adminui

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"hostnow/core/internal/config"
	"hostnow/core/internal/engine"
	"hostnow/core/internal/registry"
)

func TestMarketInstallVerifiesSHA256AndBlocksPrivateURLs(t *testing.T) {
	// 1. Private/insecure URLs must be rejected when test bypass is off.
	if err := validatePublicMarketURL("http://example.com/app.zip", false); err == nil {
		t.Fatal("expected http:// to be rejected")
	}
	if err := validatePublicMarketURL("https://127.0.0.1/app.zip", false); err == nil {
		t.Fatal("expected loopback IP to be rejected")
	}
	if err := validatePublicMarketURL("https://192.168.1.10/app.zip", false); err == nil {
		t.Fatal("expected private IP to be rejected")
	}
	if err := validatePublicMarketURL("https://169.254.169.254/latest/meta-data/", false); err == nil {
		t.Fatal("expected cloud metadata link-local IP to be rejected")
	}

	// 2. Build a valid sample SubApp ZIP in memory.
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	f1, _ := zw.Create("manifest.json")
	_, _ = f1.Write([]byte(`{"id":"market-demo","name":"Market Demo","version":"1.0.0","type":"static"}`))
	f2, _ := zw.Create("public/index.html")
	_, _ = f2.Write([]byte("<h1>Hello Market</h1>"))
	_ = zw.Close()
	zipBytes := buf.Bytes()
	sum := sha256.Sum256(zipBytes)
	validHash := hex.EncodeToString(sum[:])

	// Serve catalog + zip over local httptest server.
	var marketSrv *httptest.Server
	marketSrv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/catalog.json":
			_ = json.NewEncoder(w).Encode(MarketCatalog{
				SchemaVersion: 1,
				MarketName:    "Test Market",
				Items: []MarketItem{{
					ID:          "market-demo",
					Name:        "Market Demo",
					Version:     "1.0.0",
					DownloadURL: marketSrv.URL + "/demo.zip",
					SHA256:      validHash,
				}},
			})
		case "/demo.zip":
			_, _ = w.Write(zipBytes)
		default:
			http.NotFound(w, r)
		}
	}))
	defer marketSrv.Close()

	prevAllow := allowTestMarketURLs
	allowTestMarketURLs = true
	defer func() { allowTestMarketURLs = prevAllow }()

	paths, err := config.NewPaths(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	reg, err := registry.Open(paths.RegistryDB())
	if err != nil {
		t.Fatal(err)
	}
	defer reg.Close()
	eng := engine.New(paths, reg)
	srv, err := NewServer(paths, reg, eng, 0)
	if err != nil {
		t.Fatal(err)
	}
	srv.Start()
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	}()

	client := &http.Client{}
	doReq := func(method, path string, body any) *http.Response {
		var rdr *bytes.Reader
		if body != nil {
			b, _ := json.Marshal(body)
			rdr = bytes.NewReader(b)
		} else {
			rdr = bytes.NewReader(nil)
		}
		req, _ := http.NewRequest(method, srv.URL()+path, rdr)
		req.Header.Set(HeaderSystemToken, srv.SystemToken())
		req.Header.Set("Content-Type", "application/json")
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		return resp
	}

	// Fetch catalog
	catResp := doReq(http.MethodGet, "/api/admin/market/catalog?url="+marketSrv.URL+"/catalog.json", nil)
	defer catResp.Body.Close()
	if catResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 catalog, got %d", catResp.StatusCode)
	}

	// Bad SHA-256 must fail with 400
	badResp := doReq(http.MethodPost, "/api/admin/market/install", map[string]string{
		"download_url": marketSrv.URL + "/demo.zip",
		"sha256":       "0000000000000000000000000000000000000000000000000000000000000000",
	})
	badResp.Body.Close()
	if badResp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 on bad sha256, got %d", badResp.StatusCode)
	}

	// Good SHA-256 stages and returns preview_id
	okResp := doReq(http.MethodPost, "/api/admin/market/install", map[string]string{
		"download_url": marketSrv.URL + "/demo.zip",
		"sha256":       validHash,
	})
	defer okResp.Body.Close()
	if okResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 stage, got %d", okResp.StatusCode)
	}
	var staged struct {
		PreviewID      string   `json:"preview_id"`
		PublishedFiles []string `json:"published_files"`
	}
	if err := json.NewDecoder(okResp.Body).Decode(&staged); err != nil {
		t.Fatal(err)
	}
	if staged.PreviewID == "" || len(staged.PublishedFiles) != 1 || staged.PublishedFiles[0] != "index.html" {
		t.Fatalf("unexpected staged response: %+v", staged)
	}

	// Commit staged preview
	commitResp := doReq(http.MethodPost, "/api/admin/import/commit", map[string]any{
		"preview_id": staged.PreviewID,
	})
	commitResp.Body.Close()
	if commitResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 commit, got %d", commitResp.StatusCode)
	}
}
