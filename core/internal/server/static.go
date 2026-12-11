package server

import (
	"compress/gzip"
	"errors"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
)

var compressibleExt = map[string]bool{
	".html": true,
	".htm":  true,
	".css":  true,
	".js":   true,
	".mjs":  true,
	".json": true,
	".svg":  true,
	".txt":  true,
	".wasm": true,
	".map":  true,
}

// StaticHandler serves files strictly read-only from publicDir with safe compression and security headers (SPEC §3.1).
type StaticHandler struct {
	root *os.Root
	fs   http.Handler
}

func NewStaticHandler(publicDir string) (*StaticHandler, error) {
	absDir, err := filepath.Abs(publicDir)
	if err != nil {
		return nil, err
	}
	info, err := os.Lstat(absDir)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, errors.New("public directory is invalid")
	}
	root, err := os.OpenRoot(absDir)
	if err != nil {
		return nil, err
	}
	return &StaticHandler{
		root: root,
		fs:   http.FileServerFS(root.FS()),
	}, nil
}

func (s *StaticHandler) Close() error { return s.root.Close() }

func (s *StaticHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	// Reject explicit traversal segments before cleaning
	if strings.ContainsAny(r.URL.Path, "\\:") {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	for _, part := range strings.Split(r.URL.Path, "/") {
		if part == ".." {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
	}

	cleanPath := path.Clean("/" + r.URL.Path)
	rel := strings.TrimPrefix(cleanPath, "/")
	if rel != "" && !filepath.IsLocal(filepath.FromSlash(rel)) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	// Disable directory listing by default: directories are only served if they contain a regular index.html.
	if rel != "" {
		if info, err := s.root.Lstat(rel); err == nil && info.IsDir() {
			idx, ierr := s.root.Lstat(path.Join(rel, "index.html"))
			if ierr != nil || !idx.Mode().IsRegular() {
				http.NotFound(w, r)
				return
			}
		}
	}

	// Browsers may retain files for revalidation, but every use requires the
	// origin to verify the current guest session.
	w.Header().Set("Cache-Control", "private, no-cache")
	compressible := shouldCompressPath(cleanPath) || strings.HasSuffix(r.URL.Path, "/")
	if compressible {
		w.Header().Add("Vary", "Accept-Encoding")
	}

	if r.Method == http.MethodGet && compressible && acceptsGzip(r) {
		gzw := &lazyGzipResponseWriter{ResponseWriter: w}
		defer gzw.Close()
		s.fs.ServeHTTP(gzw, r)
		return
	}

	s.fs.ServeHTTP(w, r)
}

func shouldCompressPath(cleanPath string) bool {
	if cleanPath == "/" || strings.HasSuffix(cleanPath, "/") {
		return true // index.html
	}
	return compressibleExt[strings.ToLower(path.Ext(cleanPath))]
}

func acceptsGzip(r *http.Request) bool {
	for _, header := range r.Header.Values("Accept-Encoding") {
		for _, coding := range strings.Split(header, ",") {
			encoding, parameters, _ := strings.Cut(coding, ";")
			if !strings.EqualFold(strings.TrimSpace(encoding), "gzip") {
				continue
			}
			for _, parameter := range strings.Split(parameters, ";") {
				name, value, _ := strings.Cut(parameter, "=")
				if strings.EqualFold(strings.TrimSpace(name), "q") {
					quality, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
					return err == nil && quality > 0 && quality <= 1
				}
			}
			return true
		}
	}
	return false
}

// lazyGzipResponseWriter only enables gzip on HTTP 200 responses with body (never on 304/204/errors).
type lazyGzipResponseWriter struct {
	http.ResponseWriter
	gz          *gzip.Writer
	wroteHeader bool
	compress    bool
}

func (g *lazyGzipResponseWriter) WriteHeader(statusCode int) {
	if g.wroteHeader {
		return
	}
	g.wroteHeader = true
	if statusCode == http.StatusOK {
		g.compress = true
		g.Header().Del("Content-Length")
		g.Header().Set("Content-Encoding", "gzip")
		g.gz = gzip.NewWriter(g.ResponseWriter)
	}
	g.ResponseWriter.WriteHeader(statusCode)
}

func (g *lazyGzipResponseWriter) Write(b []byte) (int, error) {
	if !g.wroteHeader {
		if g.Header().Get("Content-Type") == "" {
			g.Header().Set("Content-Type", http.DetectContentType(b))
		}
		g.WriteHeader(http.StatusOK)
	}
	if g.compress && g.gz != nil {
		return g.gz.Write(b)
	}
	return g.ResponseWriter.Write(b)
}

func (g *lazyGzipResponseWriter) Close() {
	if g.gz != nil {
		_ = g.gz.Close()
	}
}
