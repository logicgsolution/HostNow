//go:build !windows && !linux && !darwin

package engine

func freeSpace(string) *uint64    { return nil }
func batteryStatus() (*int, bool) { return nil, false }
