//go:build !windows

package adminui

import (
	"errors"
	"hostnow/core/internal/config"
)

func createShortcut(*config.Paths, string) error { return errors.New("desktop shortcut unavailable") }
