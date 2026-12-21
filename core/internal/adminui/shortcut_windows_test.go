package adminui

import (
	"hostnow/core/internal/config"
	"os"
	"path/filepath"
	"testing"
)

func TestDesktopLinkInTemporaryFolder(t *testing.T) {
	temp := t.TempDir()
	p := &config.Paths{Root: filepath.Join(temp, "พื้นที่ ทดสอบ #1")}
	if err := linkInDirectory(p, "smart-cafe", temp); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(temp, "HostNow-smart-cafe.lnk")
	before, err := os.Stat(dest)
	if err != nil || before.Size() == 0 {
		t.Fatal("empty link", err)
	}
	if err := linkInDirectory(p, "smart-cafe", temp); err == nil || err.Error() != "shortcut exists" {
		t.Fatal("expected duplicate protection", err)
	}
	if err := linkInDirectory(p, "../unknown", temp); err == nil {
		t.Fatal("invalid app was accepted")
	}
}
