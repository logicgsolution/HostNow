package server_test

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"hostnow/core/internal/auth"
	"hostnow/core/internal/manifest"
	"hostnow/core/internal/server"
)

func TestHostServer_ShutdownDoesNotTimeoutOnLingeringConnection(t *testing.T) {
	pubDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(pubDir, "index.html"), []byte("<h1>ok</h1>"), 0o600); err != nil {
		t.Fatal(err)
	}

	authMgr := auth.NewManager("stop-test", "Stop Test", 10, time.Minute)
	srv, err := server.NewHostServer(pubDir, authMgr, "127.0.0.1", 0, nil, manifest.RealtimeConfig{})
	if err != nil {
		t.Fatalf("NewHostServer: %v", err)
	}
	srv.Start()

	// Make a request with a keep-alive client and intentionally leave idle connections open
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get("http://" + srv.Addr() + "/")
	if err == nil {
		_ = resp.Body.Close()
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	start := time.Now()
	if err := srv.Shutdown(ctx); err != nil {
		t.Fatalf("expected clean shutdown without timeout error, got: %v", err)
	}
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Fatalf("shutdown took too long: %v", elapsed)
	}
}
