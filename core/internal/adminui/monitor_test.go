package adminui

import (
	"testing"
	"time"
)

func TestMonitorSampling(t *testing.T) {
	var m processMonitor
	first := m.sample("round")
	if first.CPU != nil {
		t.Fatal("missing interval should not display as zero")
	}
	stamp := m.when
	_ = m.sample("round")
	if m.when != stamp {
		t.Fatal("duplicate sample")
	}
	m.when = m.when.Add(-2 * time.Second)
	next := m.sample("round")
	if m.cpu >= 0 && (next.CPU == nil || *next.CPU < 0 || *next.CPU > 100) {
		t.Fatal("invalid process CPU")
	}
	if m.sample("new").CPU != nil {
		t.Fatal("should not carry over an old sample")
	}
}
