package adminui

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	qrcode "github.com/skip2/go-qrcode"

	"hostnow/core/internal/config"
	"hostnow/core/internal/engine"
	"hostnow/core/internal/importer"
	"hostnow/core/internal/locale"
	"hostnow/core/internal/manifest"
	"hostnow/core/internal/registry"
	"hostnow/core/internal/storage"
	"hostnow/core/internal/tunnel"
)

//go:embed ui/*
var uiFiles embed.FS

const (
	HeaderSystemToken = "X-HostNow-System-Token"
	headerAppKey      = "X-HostNow-App-Key"
	importPreviewTTL  = 10 * time.Minute
	maxImportPreviews = 4
)

type pendingPreview struct {
	data   *importer.ImportPreview
	expiry *time.Timer
}

type SiteSummary struct {
	SiteID       string `json:"site_id"`
	Name         string `json:"name"`
	Version      string `json:"version"`
	Type         string `json:"type"`
	Status       string `json:"status"`
	MaxSessions  int    `json:"max_sessions"`
	StoreBytes   int64  `json:"store_bytes"`
	StoreLimitMB int    `json:"store_limit_mb,omitempty"`
	HasStore     bool   `json:"has_store,omitempty"`
}

// Server serves the Mobile-First HostNow Control UI exclusively on 127.0.0.1
// protected by a per-launch 256-bit System Control Token (SPEC §3.3 & §6.1).
type Server struct {
	paths       *config.Paths
	reg         *registry.Registry
	eng         *engine.Engine
	im          *importer.Importer
	systemToken string
	appKey      string
	launchKey   string
	httpServer  *http.Server
	listener    net.Listener
	addr        string

	mu           sync.Mutex
	closing      bool
	previews     map[string]*pendingPreview
	previewSlots chan struct{}
}

func NewServer(paths *config.Paths, reg *registry.Registry, eng *engine.Engine, port int) (*Server, error) {
	return newServer(paths, reg, eng, port, "", randomHex(24))
}

// NewAndroidServer serves the dashboard to the app WebView on loopback.
// Other Android apps can also use loopback, so the page needs its own key.
func NewAndroidServer(paths *config.Paths, reg *registry.Registry, eng *engine.Engine) (*Server, error) {
	return newServer(paths, reg, eng, 0, randomHex(32), "")
}

func newServer(paths *config.Paths, reg *registry.Registry, eng *engine.Engine, port int, appKey, launchKey string) (*Server, error) {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	sysToken := base64.RawURLEncoding.EncodeToString(b)

	s := &Server{
		paths:        paths,
		reg:          reg,
		eng:          eng,
		im:           importer.New(paths, reg),
		systemToken:  sysToken,
		appKey:       appKey,
		launchKey:    launchKey,
		previews:     make(map[string]*pendingPreview),
		previewSlots: make(chan struct{}, maxImportPreviews),
	}

	mux := http.NewServeMux()
	// UI static assets (loopback only)
	mux.HandleFunc("/", s.handleIndex)
	subUI, err := fs.Sub(uiFiles, "ui")
	if err != nil {
		return nil, err
	}
	assets := http.StripPrefix("/assets/", http.FileServer(http.FS(subUI)))
	mux.HandleFunc("/assets/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		assets.ServeHTTP(w, r)
	})

	// System Control API (requires X-HostNow-System-Token)
	mux.HandleFunc("/api/admin/state", s.requireToken(s.handleState))
	mux.HandleFunc("/api/admin/start", s.requireToken(s.handleStart))
	mux.HandleFunc("POST /api/admin/gm/open", s.requireToken(s.handleOpenGameMaster))
	mux.HandleFunc("/api/admin/stop", s.requireToken(s.handleStop))
	mux.HandleFunc("/api/admin/rotate", s.requireToken(s.handleRotate))
	mux.HandleFunc("/api/admin/freeze", s.requireToken(s.handleFreeze))
	mux.HandleFunc("/api/admin/sessions/kick", s.requireToken(s.handleKickSession))
	mux.HandleFunc("/api/admin/sites/", s.requireToken(s.handleSiteByID))
	mux.HandleFunc("/api/admin/qr.png", s.requireToken(s.handleQRPNG))
	mux.HandleFunc("/api/admin/import/stage", s.requireToken(s.handleImportStage))
	mux.HandleFunc("/api/admin/import/commit", s.requireToken(s.handleImportCommit))
	mux.HandleFunc("/api/admin/import/abort", s.requireToken(s.handleImportAbort))
	mux.HandleFunc("GET /api/admin/sites/{site}/config", s.requireToken(s.handleSiteConfig))
	mux.HandleFunc("POST /api/admin/sites/{site}/config/preview", s.requireToken(s.handleImportStage))
	mux.HandleFunc("GET /api/admin/subapp-guide", s.requireToken(handleSubAppGuide))
	mux.HandleFunc("GET /api/admin/market/catalog", s.requireToken(s.handleMarketCatalog))
	mux.HandleFunc("POST /api/admin/market/install", s.requireToken(s.handleImportStage))
	mux.HandleFunc("PUT /api/admin/language", s.requireToken(s.handleLanguage))
	mux.HandleFunc("GET /api/admin/data/{site}", s.requireToken(s.handleDataCollections))
	mux.HandleFunc("GET /api/admin/data/{site}/{collection}/export", s.requireToken(s.handleDataExport))
	mux.HandleFunc("POST /api/admin/data/{site}/{collection}/clear", s.requireToken(s.handleDataClear))
	mux.HandleFunc("/api/admin/data/{site}/{collection}", s.requireToken(s.handleDataRecords))
	mux.HandleFunc("/api/admin/data/{site}/{collection}/{record}", s.requireToken(s.handleDataRecords))

	listenAddr := fmt.Sprintf("127.0.0.1:%d", port)
	ln, err := net.Listen("tcp", listenAddr)
	if err != nil {
		return nil, fmt.Errorf("listen admin ui %s: %w", listenAddr, err)
	}

	s.listener = ln
	s.addr = ln.Addr().String()
	tcpAddr := ln.Addr().(*net.TCPAddr)
	s.httpServer = &http.Server{
		Handler:           withAdminSecurity(mux, tcpAddr.Port),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       60 * time.Second,
		WriteTimeout:      90 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	return s, nil
}

func (s *Server) URL() string         { return "http://" + s.addr }
func (s *Server) LaunchURL() string {
	if s.launchKey != "" {
		return "http://" + s.addr + "/?k=" + s.launchKey
	}
	return "http://" + s.addr
}
func (s *Server) SystemToken() string { return s.systemToken }
func (s *Server) AppKey() string      { return s.appKey }
func (s *Server) LaunchKey() string   { return s.launchKey }

func (s *Server) Start() {
	go func() {
		_ = s.httpServer.Serve(s.listener)
	}()
}

func (s *Server) Shutdown(ctx context.Context) error {
	s.mu.Lock()
	s.closing = true
	s.mu.Unlock()
	s.httpServer.SetKeepAlivesEnabled(false)
	err := s.httpServer.Shutdown(ctx)
	if err != nil {
		err = errors.Join(err, s.httpServer.Close())
	}
	s.mu.Lock()
	for id, preview := range s.previews {
		delete(s.previews, id)
		preview.expiry.Stop()
		s.im.Abort(preview.data)
		<-s.previewSlots
	}
	s.mu.Unlock()
	return err
}

// withAdminSecurity blocks DNS Rebinding by enforcing loopback Host headers and sets strict headers.
func withAdminSecurity(next http.Handler, port int) http.Handler {
	allowed1 := fmt.Sprintf("127.0.0.1:%d", port)
	allowed2 := fmt.Sprintf("localhost:%d", port)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := strings.ToLower(strings.TrimSpace(r.Host))
		if host != allowed1 && host != allowed2 {
			http.Error(w, "Forbidden: invalid Host header", http.StatusForbidden)
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Frame-Options", "DENY")
		next.ServeHTTP(w, r)
	})
}

func (s *Server) requireToken(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tok := r.Header.Get(HeaderSystemToken)
		if subtle.ConstantTimeCompare([]byte(tok), []byte(s.systemToken)) != 1 {
			writeJSONError(w, http.StatusForbidden, "Forbidden: invalid System Control Token")
			return
		}
		next(w, r)
	}
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	mode := "browser"
	if s.appKey != "" {
		if subtle.ConstantTimeCompare([]byte(r.Header.Get(headerAppKey)), []byte(s.appKey)) != 1 {
			http.Error(w, "Forbidden: open HostNow from its Android app", http.StatusForbidden)
			return
		}
		mode = "android"
	} else if s.launchKey != "" {
		if qk := r.URL.Query().Get("k"); qk != "" {
			if subtle.ConstantTimeCompare([]byte(qk), []byte(s.launchKey)) != 1 {
				http.Error(w, "Forbidden: invalid HostNow launch key", http.StatusForbidden)
				return
			}
			http.SetCookie(w, &http.Cookie{
				Name:     "hostnow_admin_launch",
				Value:    s.launchKey,
				Path:     "/",
				HttpOnly: true,
				SameSite: http.SameSiteStrictMode,
			})
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		cookieVal := ""
		if c, err := r.Cookie("hostnow_admin_launch"); err == nil {
			cookieVal = c.Value
		}
		hdrVal := r.Header.Get("X-HostNow-Launch-Key")
		if subtle.ConstantTimeCompare([]byte(cookieVal), []byte(s.launchKey)) != 1 &&
			subtle.ConstantTimeCompare([]byte(hdrVal), []byte(s.launchKey)) != 1 {
			http.Error(w, "Forbidden: open HostNow using the launch URL printed in the HostNow console", http.StatusForbidden)
			return
		}
	}
	raw, err := uiFiles.ReadFile("ui/index.html")
	if err != nil {
		http.Error(w, "UI missing", http.StatusInternalServerError)
		return
	}
	// Inject per-launch System Control Token strictly on 127.0.0.1 Admin UI
	html := strings.Replace(string(raw), "__HOSTNOW_SYSTEM_TOKEN__", s.systemToken, 1)
	html = strings.Replace(html, `"__HOSTNOW_APP_MODE__"`, `"`+mode+`"`, 1)
	language := locale.English
	if s.reg != nil {
		if saved, err := s.reg.UILanguage(r.Context()); err == nil && locale.Supported(saved) {
			language = saved
		}
	}
	html = strings.Replace(html, `"__HOSTNOW_LANGUAGE__"`, `"`+language+`"`, 1)
	if mode == "android" {
		nonce := randomHex(16)
		html = strings.Replace(html, "<script>", `<script nonce="`+nonce+`">`, 1)
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self' 'nonce-"+nonce+"'; style-src 'self' 'unsafe-inline'; img-src 'self' blob: data:; frame-src http://127.0.0.1:*; object-src 'none'; base-uri 'none'; form-action 'self'")
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write([]byte(html))
}

func (s *Server) handleLanguage(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Language string `json:"language"`
	}
	if err := decodeJSON(w, r, &req); err != nil || !locale.Supported(req.Language) {
		writeJSONError(w, http.StatusBadRequest, "Choose English (en) or Thai (th)")
		return
	}
	if err := s.reg.SetUILanguage(r.Context(), req.Language); err != nil {
		writeJSONError(w, http.StatusInternalServerError, "Could not save the language for this host")
		return
	}
	writeJSON(w, http.StatusOK, req)
}

func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "GET only")
		return
	}
	recs, err := s.reg.ListSites()
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	sites := make([]SiteSummary, 0, len(recs))
	for _, rec := range recs {
		sum := SiteSummary{
			SiteID:      rec.SiteID,
			Name:        rec.Name,
			Version:     rec.Version,
			Type:        "static",
			Status:      rec.Status,
			MaxSessions: manifest.DefaultMaxSessions,
		}
		if m, merr := manifest.LoadFile(s.paths.SiteManifest(rec.SiteID)); merr == nil {
			sum.Type = m.Type
			sum.MaxSessions = m.Limits.MaxSessions
			sum.StoreLimitMB = m.Limits.MaxDBSizeMB
			sum.HasStore = len(m.Collections) != 0
		}
		if info, serr := os.Lstat(s.paths.SiteStoreDB(rec.SiteID)); serr == nil && info.Mode().IsRegular() {
			sum.StoreBytes = info.Size()
			sum.HasStore = true
		}
		sites = append(sites, sum)
	}

	writeJSON(w, http.StatusOK, struct {
		engine.State
		Sites  []SiteSummary `json:"sites"`
		LANIPs []string      `json:"lan_ips"`
	}{
		State:  s.eng.Snapshot(),
		Sites:  sites,
		LANIPs: tunnel.ListLocalIPv4(),
	})
}

func (s *Server) handleStart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "POST only")
		return
	}
	var req struct {
		SiteID string `json:"site_id"`
		Mode   string `json:"mode"`
		LANIP  string `json:"lan_ip"`
		Port   int    `json:"port"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if s.appKey != "" && req.Mode == "" {
		req.Mode = engine.ModeLAN
	}
	timeout := 25 * time.Second
	if req.Mode == engine.ModeTunnel || req.Mode == "" {
		timeout = tunnel.QuickTunnelStartTimeout + 5*time.Second
	}
	ctx, cancel := context.WithTimeout(r.Context(), timeout)
	defer cancel()

	info, err := s.eng.StartSite(ctx, req.SiteID, req.Mode, req.Port, req.LANIP)
	if err != nil {
		if errors.Is(err, tunnel.ErrQuickTunnelDNS) {
			writeJSON(w, http.StatusBadGateway, map[string]string{
				"code":  "tunnel_dns",
				"error": "Cloudflare's domain could not be resolved. Check your internet connection and try again.",
			})
			return
		}
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, info)
}

func (s *Server) handleStop(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "POST only")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	if err := s.eng.StopSite(ctx); err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"stopped": true})
}

func (s *Server) handleRotate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "POST only")
		return
	}
	if _, err := s.eng.RotateQR(); err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.eng.Status())
}

func (s *Server) handleFreeze(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "POST only")
		return
	}
	var req struct {
		Frozen bool `json:"frozen"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if _, err := s.eng.SetFrozen(req.Frozen); err != nil {
		if errors.Is(err, storage.ErrBusy) {
			storage.WriteError(w, err)
			return
		}
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.eng.Status())
}

func (s *Server) handleKickSession(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "POST only")
		return
	}
	var req struct {
		SessionID string `json:"session_id"`
	}
	if err := decodeJSON(w, r, &req); err != nil || req.SessionID == "" {
		writeJSONError(w, http.StatusBadRequest, "missing session_id")
		return
	}
	if err := s.eng.KickSession(req.SessionID); err != nil {
		writeJSONError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"kicked": req.SessionID})
}

func (s *Server) handleSiteByID(w http.ResponseWriter, r *http.Request) {
	siteID := strings.TrimPrefix(r.URL.Path, "/api/admin/sites/")
	if err := config.ValidateSiteID(siteID); err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	if r.Method != http.MethodDelete {
		writeJSONError(w, http.StatusMethodNotAllowed, "DELETE only")
		return
	}
	if err := s.eng.DeleteSite(siteID); err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deleted": siteID})
}

func (s *Server) handleQRPNG(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "GET only")
		return
	}
	state := s.eng.Snapshot()
	st := state.Active
	if st == nil || state.HostStatus != engine.HostOnline {
		writeJSONError(w, http.StatusNotFound, "no QR code available")
		return
	}
	query := r.URL.Query()
	run, revision := query.Get("run_id"), query.Get("revision")
	if (run != "" || revision != "") && (run != st.RunID || revision != strconv.Itoa(st.QRRevision)) {
		writeJSONError(w, http.StatusConflict, "the room QR code has changed")
		return
	}
	pngBytes, err := qrcode.Encode(st.JoinURL, qrcode.Medium, 512)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(pngBytes)
}

func (s *Server) handleImportStage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "POST only")
		return
	}
	select {
	case s.previewSlots <- struct{}{}:
	default:
		writeJSONError(w, http.StatusTooManyRequests, "too many previews pending; finish or cancel a preview and try again")
		return
	}
	retained := false
	defer func() {
		if !retained {
			<-s.previewSlots
		}
	}()

	var preview *importer.ImportPreview
	if siteID := r.PathValue("site"); siteID != "" {
		preview = s.stageSiteConfig(w, r, siteID)
	} else if r.URL.Path == "/api/admin/market/install" {
		preview = s.stageMarketPackage(w, r)
	} else {
		preview = s.stageUploadedPackage(w, r)
	}
	if preview == nil {
		return
	}

	prevID := randomHex(16)
	s.mu.Lock()
	if s.closing || r.Context().Err() != nil {
		s.mu.Unlock()
		s.im.Abort(preview)
		writeJSONError(w, http.StatusServiceUnavailable, "import request is no longer active")
		return
	}
	s.previews[prevID] = &pendingPreview{
		data:   preview,
		expiry: time.AfterFunc(importPreviewTTL, func() { s.discardPreview(prevID) }),
	}
	retained = true
	s.mu.Unlock()

	writeJSON(w, http.StatusOK, map[string]any{
		"preview_id":              prevID,
		"manifest":                preview.Manifest,
		"game_master":             engine.DescribeGameMaster(preview.Manifest),
		"file_count":              preview.FileCount,
		"total_bytes":             preview.TotalBytes,
		"published_files":         preview.PublishedFiles,
		"is_update":               preview.IsUpdate,
		"config_only":             preview.ConfigOnly,
		"scope_widening_warnings": preview.ScopeWideningWarnings,
		"store_over_new_quota":    preview.StoreOverNewQuota,
	})
}

func (s *Server) stageUploadedPackage(w http.ResponseWriter, r *http.Request) *importer.ImportPreview {
	r.Body = http.MaxBytesReader(w, r.Body, importer.MaxPackageBytes+(1<<20))
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		writeJSONError(w, http.StatusBadRequest, "failed to parse upload: "+err.Error())
		return nil
	}
	defer r.MultipartForm.RemoveAll()
	file, header, err := r.FormFile("package")
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "missing 'package' file field")
		return nil
	}
	defer file.Close()
	if header.Size > importer.MaxPackageBytes {
		writeJSONError(w, http.StatusRequestEntityTooLarge, "package must be no larger than 110 MiB")
		return nil
	}

	out, err := os.CreateTemp(s.paths.StagingDir(), "upload-*.zip")
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return nil
	}
	tmpZip := out.Name()
	defer os.Remove(tmpZip)
	_, copyErr := io.Copy(out, file)
	if err := errors.Join(copyErr, out.Close()); err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return nil
	}

	preview, err := s.im.Stage(tmpZip)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return nil
	}
	return preview
}

// takePreview claims a preview for exactly one commit or cleanup.
func (s *Server) takePreview(id string, acknowledgeScope bool) (*importer.ImportPreview, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	prev := s.previews[id]
	if prev == nil {
		return nil, nil
	}
	if !acknowledgeScope && len(prev.data.ScopeWideningWarnings) > 0 {
		return nil, importer.ErrAcknowledgeScope
	}
	delete(s.previews, id)
	prev.expiry.Stop()
	return prev.data, nil
}

func (s *Server) discardPreview(id string) {
	if prev, _ := s.takePreview(id, true); prev != nil {
		s.im.Abort(prev)
		<-s.previewSlots
	}
}

func (s *Server) handleImportCommit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "POST only")
		return
	}
	var req struct {
		PreviewID        string `json:"preview_id"`
		AcknowledgeScope bool   `json:"acknowledge_scope_widening"`
		ClearWidened     bool   `json:"clear_widened_collections"`
	}
	if err := decodeJSON(w, r, &req); err != nil || req.PreviewID == "" {
		writeJSONError(w, http.StatusBadRequest, "missing preview_id")
		return
	}

	ack := req.AcknowledgeScope || req.ClearWidened
	prev, err := s.takePreview(req.PreviewID, ack)
	if err != nil {
		writeJSONError(w, http.StatusConflict, err.Error())
		return
	}
	if prev == nil {
		writeJSONError(w, http.StatusNotFound, "import preview expired or not found")
		return
	}

	defer func() { <-s.previewSlots }()
	defer s.im.Abort(prev)
	if err := s.eng.InstallSite(r.Context(), s.im, prev, ack, req.ClearWidened); err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, engine.ErrSiteActive) || errors.Is(err, importer.ErrPreviewStale) {
			status = http.StatusConflict
		}
		writeJSONError(w, status, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"installed": prev.Manifest.ID})
}

func (s *Server) handleImportAbort(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "POST only")
		return
	}
	var req struct {
		PreviewID string `json:"preview_id"`
	}
	if err := decodeJSON(w, r, &req); err != nil || req.PreviewID == "" {
		writeJSONError(w, http.StatusBadRequest, "missing preview_id")
		return
	}
	s.discardPreview(req.PreviewID)
	writeJSON(w, http.StatusOK, map[string]any{"aborted": true})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, target any) error {
	return json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(target)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeJSONError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func randomHex(nBytes int) string {
	b := make([]byte, nBytes)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
