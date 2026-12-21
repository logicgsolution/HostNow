package engine

import (
	"runtime"
	"runtime/metrics"
	"slices"
	"time"
)

// The dashboard can copy this report for support. Do not derive it from
// activity log text, errors or session objects. Those can include addresses,
// app names, paths and credentials. No sampling worker or disk writes.
type DiagnosticEvent struct {
	Second int64  `json:"second"`
	Code   string `json:"code"`
}

type Diagnostics struct {
	Platform string            `json:"platform"`
	Status   string            `json:"status"`
	Uptime   int64             `json:"uptime_seconds"`
	Heap     uint64            `json:"go_heap_bytes"`
	Workers  int               `json:"goroutines"`
	Events   []DiagnosticEvent `json:"events"`
}

type diagnosticLog struct {
	since  time.Time
	events []DiagnosticEvent
}

func (e *Engine) noteLocked(code string) {
	const limit = 32
	d := &e.diagnostics
	if len(d.events) == limit {
		copy(d.events, d.events[1:])
		d.events = d.events[:limit-1]
	}
	d.events = append(d.events, DiagnosticEvent{int64(time.Since(d.since) / time.Second), code})
}

func (e *Engine) Diagnostics() Diagnostics {
	sample := []metrics.Sample{{Name: "/memory/classes/heap/objects:bytes"}}
	metrics.Read(sample)
	e.mu.Lock()
	defer e.mu.Unlock()
	return Diagnostics{
		Platform: runtime.GOOS + "/" + runtime.GOARCH,
		Status:   e.status, Uptime: int64(time.Since(e.diagnostics.since) / time.Second),
		Heap: sample[0].Value.Uint64(), Workers: runtime.NumGoroutine(),
		Events: slices.Clone(e.diagnostics.events),
	}
}
