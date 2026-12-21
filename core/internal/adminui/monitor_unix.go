//go:build linux || darwin

package adminui

import (
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

func processStats() (time.Duration, *uint64, bool) {
	var usage unix.Rusage
	cpu := time.Duration(-1)
	if unix.Getrusage(unix.RUSAGE_SELF, &usage) == nil {
		cpu = time.Duration(usage.Utime.Nano() + usage.Stime.Nano())
		if runtime.GOOS == "darwin" {
			peak := uint64(usage.Maxrss)
			return cpu, &peak, true
		}
	}
	if runtime.GOOS != "darwin" {
		if b, err := os.ReadFile("/proc/self/statm"); err == nil {
			fields := strings.Fields(string(b))
			if len(fields) > 1 {
				if pages, err := strconv.ParseUint(fields[1], 10, 64); err == nil {
					rss := pages * uint64(os.Getpagesize())
					return cpu, &rss, false
				}
			}
		}
	}
	return cpu, nil, false
}
