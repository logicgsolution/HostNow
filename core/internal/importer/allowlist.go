package importer

import (
	"maps"
	"path/filepath"
	"slices"
	"strings"
)

// allowedExtensions enforces Step 3 Strict Extension Allowlist (SPEC §4.1).
var allowedExtensions = map[string]bool{
	".html":  true,
	".htm":   true,
	".css":   true,
	".js":    true,
	".mjs":   true,
	".json":  true,
	".svg":   true,
	".png":   true,
	".jpg":   true,
	".jpeg":  true,
	".webp":  true,
	".gif":   true,
	".ico":   true,
	".woff":  true,
	".woff2": true,
	".ttf":   true,
	".otf":   true,
	".mp3":   true,
	".ogg":   true,
	".wav":   true,
	".mp4":   true,
	".webm":  true,
	".wasm":  true,
	".txt":   true,
	".map":   true,
}

// IsAllowedExtension checks whether filename has an allowlisted web asset extension.
func IsAllowedExtension(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	return allowedExtensions[ext]
}

// AllowedExtensions returns the asset extensions accepted by the importer.
func AllowedExtensions() []string {
	return slices.Sorted(maps.Keys(allowedExtensions))
}
