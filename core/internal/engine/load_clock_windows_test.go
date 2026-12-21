package engine

import (
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Short broadcasts may finish within one tick of Go's Windows clock. Use
// QueryPerformanceCounter for elapsed times only, never socket deadlines.
func loadClock() func() time.Duration {
	kernel := windows.NewLazySystemDLL("kernel32.dll")
	counter := kernel.NewProc("QueryPerformanceCounter")
	frequency := kernel.NewProc("QueryPerformanceFrequency")
	read := func(p *windows.LazyProc) int64 {
		var v int64
		if ok, _, err := p.Call(uintptr(unsafe.Pointer(&v))); ok == 0 {
			panic(err)
		}
		return v
	}
	hz, start := read(frequency), read(counter)
	return func() time.Duration {
		return time.Duration((read(counter) - start) * int64(time.Second) / hz)
	}
}
