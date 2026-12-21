package adminui

import (
	"runtime"
	"sync"
	"time"
)

// CPU is the process share of total logical CPU capacity over the previous
// sample interval. An absent value means no usable reading yet.
type processUsage struct {
	CPU  *float64 `json:"cpu_percent"`
	RAM  *uint64  `json:"ram_bytes"`
	Peak bool     `json:"peak,omitempty"`
}
type processMonitor struct {
	mu   sync.Mutex
	run  string
	when time.Time
	cpu  time.Duration
	last processUsage
}

func (m *processMonitor) sample(run string) *processUsage {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	dt := now.Sub(m.when)
	if run != m.run || dt >= time.Second {
		cpu, ram, peak := processStats()
		m.last = processUsage{RAM: ram, Peak: peak}
		if m.run == run && cpu >= m.cpu && m.cpu >= 0 && dt <= 15*time.Second {
			fraction := 100 * float64(cpu-m.cpu) / float64(dt) / float64(runtime.NumCPU())
			fraction = min(100.0, fraction)
			m.last.CPU = &fraction
		}
		m.run, m.when, m.cpu = run, now, cpu
	}
	result := m.last
	return &result
}
