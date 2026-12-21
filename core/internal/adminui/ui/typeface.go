// Package ui exposes the dashboard's bundled Thai font to first-party rooms.
package ui

import (
	_ "embed"
	"net/http"
	"strings"
	"time"
)

//go:embed NotoSansThai.woff2
var notoSansThai string

// RegisterTypeface avoids packing a second font into every guest and admin ZIP.
func RegisterTypeface(mux *http.ServeMux) {
	mux.HandleFunc("GET /_hostnow/NotoSansThai.woff2", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "font/woff2")
		w.Header().Set("Cache-Control", "private, max-age=86400")
		http.ServeContent(w, r, "NotoSansThai.woff2", time.Time{}, strings.NewReader(notoSansThai))
	})
}
