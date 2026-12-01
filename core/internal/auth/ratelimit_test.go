package auth

import (
	"strconv"
	"testing"
	"time"
)

func TestRateLimiterBoundsAndExpiresTrackedClients(t *testing.T) {
	rl := NewIPRateLimiter(1, time.Minute)
	now := time.Now()
	for i := range maxTrackedIPs {
		if !rl.Allow(strconv.Itoa(i), now) {
			t.Fatalf("expected to be able to track client %d", i)
		}
	}
	if rl.Allow("new-client", now) || len(rl.entries) != maxTrackedIPs {
		t.Fatal("rate limiter must not add clients past its capacity")
	}
	if !rl.Allow("new-client", now.Add(time.Minute)) || len(rl.entries) != 1 {
		t.Fatal("rate limiter must reclaim expired entries")
	}
}
