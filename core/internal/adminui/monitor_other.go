//go:build !linux && !darwin && !windows

package adminui

import "time"

func processStats() (time.Duration, *uint64, bool) { return -1, nil, false }
