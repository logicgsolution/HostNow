package auth

import (
	"sync"
	"time"
)

const maxTrackedIPs = 4096

// IPRateLimiter enforces a sliding-window request limit per client IP.
type IPRateLimiter struct {
	mu        sync.Mutex
	limit     int
	window    time.Duration
	entries   map[string][]time.Time
	nextSweep time.Time
}

func NewIPRateLimiter(limit int, window time.Duration) *IPRateLimiter {
	if limit <= 0 {
		limit = 20
	}
	if window <= 0 {
		window = time.Minute
	}
	return &IPRateLimiter{
		limit:   limit,
		window:  window,
		entries: make(map[string][]time.Time),
	}
}

// Allow records an attempt from ip and returns true if within the rate limit.
func (rl *IPRateLimiter) Allow(ip string, now time.Time) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	cutoff := now.Add(-rl.window)
	if !now.Before(rl.nextSweep) {
		for ip, times := range rl.entries {
			if !times[len(times)-1].After(cutoff) {
				delete(rl.entries, ip)
			}
		}
		rl.nextSweep = now.Add(rl.window)
	}
	times := rl.entries[ip]
	if len(times) == 0 && len(rl.entries) >= maxTrackedIPs {
		return false
	}
	kept := times[:0]
	for _, t := range times {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	if len(kept) >= rl.limit {
		rl.entries[ip] = kept
		return false
	}
	kept = append(kept, now)
	rl.entries[ip] = kept
	return true
}

func (rl *IPRateLimiter) Reset() {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	rl.entries = make(map[string][]time.Time)
	rl.nextSweep = time.Time{}
}
