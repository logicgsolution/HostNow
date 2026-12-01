package server_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"hostnow/core/internal/server"
)

func TestStaticHandler_GzipOnlyCompressibleAndNeverOn304(t *testing.T) {
	pubDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(pubDir, "index.html"), []byte("<h1>hello world</h1>"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pubDir, "logo.png"), []byte("\x89PNG\r\n\x1a\nfake"), 0o600); err != nil {
		t.Fatal(err)
	}

	h, err := server.NewStaticHandler(pubDir)
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()

	// 1. HTML with Accept-Encoding: gzip -> compressed
	reqHTML := httptest.NewRequest(http.MethodGet, "/", nil)
	reqHTML.Header.Set("Accept-Encoding", "gzip")
	recHTML := httptest.NewRecorder()
	h.ServeHTTP(recHTML, reqHTML)
	if recHTML.Code != http.StatusOK || recHTML.Header().Get("Content-Encoding") != "gzip" {
		t.Fatalf("expected gzipped 200 for HTML, got code=%d enc=%q", recHTML.Code, recHTML.Header().Get("Content-Encoding"))
	}
	lastMod := recHTML.Header().Get("Last-Modified")

	for _, accept := range []string{"", "br, gzip;q=0"} {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Accept-Encoding", accept)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK || rec.Header().Get("Content-Encoding") != "" {
			t.Errorf("expected uncompressed 200 for Accept-Encoding %q: got %d, %q", accept, rec.Code, rec.Header().Get("Content-Encoding"))
		}
		if rec.Header().Get("Vary") != "Accept-Encoding" || rec.Header().Get("Cache-Control") != "private, no-cache" {
			t.Errorf("unexpected headers for Accept-Encoding %q: %v", accept, rec.Header())
		}
	}

	// 2. 304 Not Modified must NOT set Content-Encoding: gzip and must have empty body
	req304 := httptest.NewRequest(http.MethodGet, "/", nil)
	req304.Header.Set("Accept-Encoding", "gzip")
	req304.Header.Set("If-Modified-Since", lastMod)
	rec304 := httptest.NewRecorder()
	h.ServeHTTP(rec304, req304)
	if rec304.Code != http.StatusNotModified {
		t.Fatalf("expected 304 Not Modified, got %d", rec304.Code)
	}
	if rec304.Header().Get("Content-Encoding") != "" {
		t.Errorf("304 must not have Content-Encoding, got %q", rec304.Header().Get("Content-Encoding"))
	}
	if rec304.Header().Get("Vary") != "Accept-Encoding" || rec304.Header().Get("Cache-Control") != "private, no-cache" {
		t.Errorf("304 must vary by encoding and keep private cache policy: %v", rec304.Header())
	}
	if rec304.Body.Len() != 0 {
		t.Errorf("304 must have empty body, got %d bytes", rec304.Body.Len())
	}

	// 3. PNG image must NOT be gzipped
	reqPNG := httptest.NewRequest(http.MethodGet, "/logo.png", nil)
	reqPNG.Header.Set("Accept-Encoding", "gzip")
	recPNG := httptest.NewRecorder()
	h.ServeHTTP(recPNG, reqPNG)
	if recPNG.Code != http.StatusOK || recPNG.Header().Get("Content-Encoding") != "" {
		t.Errorf("expected uncompressed 200 for PNG, got code=%d enc=%q", recPNG.Code, recPNG.Header().Get("Content-Encoding"))
	}
}
