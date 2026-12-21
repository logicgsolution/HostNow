//go:build !windows

package engine

import "time"

func loadClock() func() time.Duration {
	start := time.Now()
	return func() time.Duration { return time.Since(start) }
}
