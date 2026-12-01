package qr_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"hostnow/core/internal/qr"
)

func TestQR_RenderTerminalAndWritePNG(t *testing.T) {
	url := "https://example-random-subdomain.trycloudflare.com/join?t=ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789abcdef"

	termQR, err := qr.RenderTerminal(url)
	if err != nil {
		t.Fatalf("RenderTerminal failed: %v", err)
	}
	if len(termQR) < 100 || !strings.Contains(termQR, "\n") {
		t.Fatalf("expected multi-line terminal QR output, got length %d", len(termQR))
	}

	pngPath := filepath.Join(t.TempDir(), "join-qr.png")
	if err := qr.WritePNG(url, pngPath, 512); err != nil {
		t.Fatalf("WritePNG failed: %v", err)
	}
	info, err := os.Stat(pngPath)
	if err != nil || info.Size() < 500 {
		t.Fatalf("expected non-empty PNG file, err=%v size=%d", err, info.Size())
	}
}
