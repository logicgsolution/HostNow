package engine

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"hostnow/core/internal/auth"
	"hostnow/core/internal/config"
	"hostnow/core/internal/importer"
	"hostnow/core/internal/manifest"
	"hostnow/core/internal/registry"
	"hostnow/core/internal/server"
	"hostnow/core/internal/storage"
	"hostnow/core/internal/tunnel"
)

const (
	ModeTunnel = "tunnel"
	ModeLAN    = "lan"

	HostOnline     = "online"
	hostOffline    = "offline"
	hostStarting   = "starting"
	hostStopping   = "stopping"
	hostTunnelDown = "tunnel-down"
)

var ErrSiteActive = errors.New("stop the site before modifying its package")

type ActiveHostInfo struct {
	SiteID            string          `json:"site_id"`
	SiteName          string          `json:"site_name"`
	RunID             string          `json:"run_id"`
	Mode              string          `json:"mode"`
	BaseURL           string          `json:"base_url"`
	LocalURL          string          `json:"local_url"`
	JoinURL           string          `json:"join_url"`
	LocalJoinURL      string          `json:"local_join_url"`
	LocalPort         int             `json:"local_port"`
	LocalOnly         bool            `json:"local_only"`
	HasStore          bool            `json:"has_store,omitempty"`
	StoreFull         bool            `json:"store_full,omitempty"`
	TunnelDNSFallback bool            `json:"tunnel_dns_fallback,omitempty"`
	ActiveGuests      int             `json:"active_guests"`
	OnlineGuests      *int            `json:"online_guests,omitempty"`
	GameMaster        *GameMasterInfo `json:"game_master,omitempty"`
	MaxSessions       int             `json:"max_sessions"`
	Frozen            bool            `json:"frozen"`
	QRRevision        int             `json:"qr_revision"`
	StartedAt         time.Time       `json:"started_at"`
}

type LogEntry struct {
	Time        string `json:"time"`
	Message     string `json:"message"`
	MessageThai string `json:"message_th"`
}

// Engine enforces Single Active Host and orchestrates Registry, Auth, Server, and Tunnel.
type Engine struct {
	mutations             sync.Mutex
	mu                    sync.Mutex
	paths                 *config.Paths
	reg                   *registry.Registry
	active                *activeSession
	status                string
	logs                  []LogEntry
	cloudflaredExecutable string
	tunnelFactory         func() managedTunnel
}

type State struct {
	HostStatus string                `json:"host_status"`
	Active     *ActiveHostInfo       `json:"active"`
	Sessions   []auth.SessionSummary `json:"sessions"`
	Logs       []LogEntry            `json:"logs"`
}

type activeSession struct {
	info        ActiveHostInfo
	authMgr     *auth.Manager
	srv         *server.HostServer
	provider    tunnel.Provider
	store       *storage.Store
	manifest    *manifest.Manifest
	gm          *server.GameMasterServer
	cancelWatch context.CancelFunc
	watchDone   chan struct{}
}

func New(paths *config.Paths, reg *registry.Registry) *Engine {
	return &Engine{
		paths:  paths,
		reg:    reg,
		status: hostOffline,
	}
}

func NewWithCloudflared(paths *config.Paths, reg *registry.Registry, executable string) *Engine {
	engine := New(paths, reg)
	engine.cloudflaredExecutable = executable
	return engine
}

func (e *Engine) addLogLocked(english, thai string) {
	e.logs = append(e.logs, LogEntry{
		Time:        time.Now().Format("15:04:05"),
		Message:     english,
		MessageThai: thai,
	})
	if len(e.logs) > 50 {
		e.logs = e.logs[len(e.logs)-50:]
	}
}

// StartSite starts hosting a single ready site and opens its optional private store.
func (e *Engine) StartSite(ctx context.Context, siteID, mode string, port int, lanIP ...string) (*ActiveHostInfo, error) {
	if err := config.ValidateSiteID(siteID); err != nil {
		return nil, err
	}
	e.mutations.Lock()
	defer e.mutations.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	e.mu.Lock()
	if e.active != nil {
		activeID := e.active.info.SiteID
		e.mu.Unlock()
		return nil, fmt.Errorf("site %q is already active; stop it before starting another", activeID)
	}
	e.status = hostStarting
	e.mu.Unlock()
	defer func() {
		e.mu.Lock()
		if e.status == hostStarting {
			e.status = hostOffline
		}
		e.mu.Unlock()
	}()

	m, err := e.readyManifest(siteID)
	if err != nil {
		return nil, err
	}

	overrideIP := ""
	if len(lanIP) > 0 {
		overrideIP = strings.TrimSpace(lanIP[0])
	}

	var bindHost string
	var prov tunnel.Provider
	var quickTunnel managedTunnel
	switch mode {
	case "", ModeTunnel:
		mode = ModeTunnel
		bindHost = "127.0.0.1"
		quickTunnel = e.newQuickTunnel()
		prov = quickTunnel
	case ModeLAN:
		lanIPs := tunnel.ListLocalIPv4()
		switch {
		case overrideIP == "127.0.0.1":
			bindHost = "127.0.0.1"
		case overrideIP != "":
			bindHost = overrideIP
		case len(lanIPs) > 0:
			bindHost = lanIPs[0]
			overrideIP = bindHost
		default:
			bindHost = "127.0.0.1"
			overrideIP = bindHost
		}
		prov = tunnel.NewLANProvider(overrideIP)
	default:
		return nil, fmt.Errorf("unsupported mode %q (use %q or %q)", mode, ModeTunnel, ModeLAN)
	}

	authMgr := auth.NewManager(m.ID, m.Name, m.Limits.MaxSessions, auth.DefaultIdleTTL)
	var dataStore *storage.Store
	started := false
	if len(m.Collections) > 0 {
		dataStore, err = storage.Open(ctx, e.paths, m)
		if err != nil {
			return nil, fmt.Errorf("open site store: %w", err)
		}
		defer func() {
			if !started {
				_ = dataStore.Close()
			}
		}()
	}
	srv, err := server.NewHostServer(e.paths.SitePublicDir(siteID), authMgr, bindHost, port, dataStore, m.Realtime)
	if err != nil {
		return nil, err
	}
	srv.Start()
	defer func() {
		if !started {
			_ = prov.Stop()
			shutCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			_ = srv.Shutdown(shutCtx)
			authMgr.Reset()
		}
	}()

	baseURL, err := prov.Start(ctx, srv.Port())
	if err != nil {
		return nil, err
	}
	storeFull := false
	if dataStore != nil {
		if err := dataStore.BeginRun(ctx, authMgr.RunID()); err != nil {
			if errors.Is(err, storage.ErrFull) {
				storeFull = true
				_ = dataStore.SetFrozen(ctx, true)
			} else {
				return nil, fmt.Errorf("prepare site store: %w", err)
			}
		}
	}

	localURL := fmt.Sprintf("http://127.0.0.1:%d", srv.LocalPort())
	if mode == ModeTunnel {
		authMgr.SetTrustedProxy(baseURL)
	}
	authMgr.SetAllowedOrigins(baseURL, localURL)

	token := authMgr.RoomToken()
	info := ActiveHostInfo{
		SiteID:            m.ID,
		SiteName:          m.Name,
		RunID:             authMgr.RunID(),
		Mode:              mode,
		BaseURL:           baseURL,
		LocalURL:          localURL,
		JoinURL:           fmt.Sprintf("%s/join?t=%s", baseURL, token),
		LocalJoinURL:      fmt.Sprintf("%s/join?t=%s", localURL, token),
		LocalPort:         srv.LocalPort(),
		LocalOnly:         mode == ModeLAN && strings.HasPrefix(baseURL, "http://127.0.0.1:"),
		HasStore:          dataStore != nil,
		StoreFull:         storeFull,
		TunnelDNSFallback: quickTunnel != nil && quickTunnel.UsedPublicDNS(),
		ActiveGuests:      0,
		OnlineGuests:      srv.OnlineGuests(),
		GameMaster:        DescribeGameMaster(m),
		MaxSessions:       m.Limits.MaxSessions,
		Frozen:            storeFull,
		QRRevision:        1,
		StartedAt:         time.Now(),
	}

	active := &activeSession{
		info:     info,
		authMgr:  authMgr,
		srv:      srv,
		provider: prov,
		store:    dataStore,
		manifest: m,
	}
	started = true
	e.mu.Lock()
	e.active = active
	e.status = HostOnline
	e.addLogLocked(fmt.Sprintf("Started %s (%s mode) -> %s", m.ID, mode, baseURL),
		fmt.Sprintf("เปิด %s โหมด %s ที่ %s", m.ID, mode, baseURL))
	if storeFull {
		e.addLogLocked(
			"Site storage is full; host started in read-only mode (export or clear old records to record new runs).",
			"พื้นที่เก็บข้อมูลของไซต์เต็ม เปิดโฮสต์ในโหมดอ่านอย่างเดียว (กรุณาส่งออกหรือล้างข้อมูลเก่าเพื่อบันทึกรอบใหม่)",
		)
	}
	e.mu.Unlock()
	if quickTunnel != nil {
		watchContext, cancel := context.WithCancel(context.Background())
		active.cancelWatch = cancel
		active.watchDone = make(chan struct{})
		go e.watchTunnel(watchContext, active, quickTunnel)
	}

	cp := info
	return &cp, nil
}

// Snapshot keeps the number of guests and the session list from the same run.
func (e *Engine) Snapshot() State {
	e.mu.Lock()
	defer e.mu.Unlock()
	state := State{HostStatus: e.status, Logs: append([]LogEntry(nil), e.logs...)}
	if e.active != nil {
		info := e.active.info
		state.Sessions = e.active.authMgr.ListSessions()
		info.ActiveGuests = len(state.Sessions)
		info.OnlineGuests = e.active.srv.OnlineGuests()
		state.Active = &info
	}
	return state
}

// Status returns a live snapshot of the active host, or nil if stopped.
func (e *Engine) Status() *ActiveHostInfo {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.active == nil {
		return nil
	}
	cp := e.active.info
	cp.ActiveGuests = e.active.authMgr.ActiveCount()
	cp.OnlineGuests = e.active.srv.OnlineGuests()
	return &cp
}

// RotateQR generates a new Room Token without kicking existing guests (SPEC §3.3).
func (e *Engine) RotateQR() (string, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.active == nil || e.status != HostOnline {
		return "", errors.New("no active share link available")
	}
	newToken := e.active.authMgr.RotateRoomToken()
	e.active.info.JoinURL = fmt.Sprintf("%s/join?t=%s", e.active.info.BaseURL, newToken)
	e.active.info.LocalJoinURL = fmt.Sprintf("%s/join?t=%s", e.active.info.LocalURL, newToken)
	e.active.info.QRRevision++
	e.addLogLocked(fmt.Sprintf("Rotated Room Token (rev #%d)", e.active.info.QRRevision),
		fmt.Sprintf("เปลี่ยน Room Token เป็นรุ่น %d", e.active.info.QRRevision))
	return e.active.info.JoinURL, nil
}

// SetFrozen updates the live room and its Store write gate.
func (e *Engine) SetFrozen(frozen bool) (bool, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.active == nil || e.status == hostStopping {
		return false, errors.New("no active host running")
	}
	if e.active.store != nil {
		if err := e.active.store.SetFrozen(context.Background(), frozen); err != nil {
			return e.active.info.Frozen, err
		}
	}
	e.active.info.Frozen = frozen
	if frozen {
		e.addLogLocked("Room status set to FROZEN", "พักรับข้อมูลใหม่ในห้อง")
	} else {
		e.addLogLocked("Room status set to UNFROZEN", "เปิดรับข้อมูลใหม่ในห้อง")
	}
	return frozen, nil
}

// ActiveGuests returns the count of active guest sessions.
func (e *Engine) ActiveGuests() int {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.active == nil {
		return 0
	}
	return e.active.authMgr.ActiveCount()
}

// KickSession immediately revokes a guest session by session ID.
func (e *Engine) KickSession(sessionID string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.active == nil || e.status == hostStopping {
		return errors.New("no active host running")
	}
	if !e.active.authMgr.KickSession(sessionID) {
		return fmt.Errorf("session %q not found", sessionID)
	}
	e.addLogLocked(fmt.Sprintf("Kicked session %s", sessionID), fmt.Sprintf("ยกเลิกเซสชัน %s", sessionID))
	return nil
}

// StopSite closes guest connections before stopping the tunnel and wiping sessions.
func (e *Engine) StopSite(ctx context.Context) error {
	e.mutations.Lock()
	defer e.mutations.Unlock()

	e.mu.Lock()
	act := e.active
	if act == nil {
		e.mu.Unlock()
		return nil
	}
	e.status = hostStopping
	if act.cancelWatch != nil {
		act.cancelWatch()
	}
	e.mu.Unlock()

	var errs []error
	if err := act.srv.Shutdown(ctx); err != nil {
		errs = append(errs, err)
	}
	if act.gm != nil {
		if err := act.gm.Shutdown(ctx); err != nil {
			errs = append(errs, err)
		}
	}
	if act.watchDone != nil {
		select {
		case <-act.watchDone:
		case <-ctx.Done():
			errs = append(errs, ctx.Err())
		}
	}
	if err := act.provider.Stop(); err != nil {
		errs = append(errs, err)
	}
	if act.store != nil {
		if err := act.store.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	act.authMgr.Reset()
	stopErr := errors.Join(errs...)
	e.mu.Lock()
	e.active = nil
	e.status = hostOffline
	if stopErr == nil {
		e.addLogLocked(fmt.Sprintf("Stopped %s (all sessions wiped)", act.info.SiteID),
			fmt.Sprintf("ปิด %s และยกเลิกเซสชันทั้งหมด", act.info.SiteID))
	} else {
		e.addLogLocked(fmt.Sprintf("Stopped %s with an error: %v", act.info.SiteID, stopErr),
			fmt.Sprintf("ปิด %s พบข้อผิดพลาด %v", act.info.SiteID, stopErr))
	}
	e.mu.Unlock()
	return stopErr
}

// InstallSite coordinates package updates with start, stop and delete.
// If clearWidened is true and the update widens guest read access on existing collections,
// those collections are cleared in store.db before the new manifest is committed (SPEC §4.1).
func (e *Engine) InstallSite(ctx context.Context, im *importer.Importer, preview *importer.ImportPreview, acknowledgeScopeWidening bool, clearWidened ...bool) error {
	e.mutations.Lock()
	defer e.mutations.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}

	if preview != nil && preview.Manifest != nil && e.siteIsActive(preview.Manifest.ID) {
		return ErrSiteActive
	}

	shouldClear := len(clearWidened) > 0 && clearWidened[0]
	if err := im.Commit(preview, acknowledgeScopeWidening || shouldClear); err != nil {
		return err
	}

	if shouldClear && preview != nil && preview.Manifest != nil && len(preview.ScopeWideningWarnings) > 0 {
		siteID := preview.Manifest.ID
		if _, statErr := os.Lstat(e.paths.SiteStoreDB(siteID)); statErr == nil {
			committedM, merr := e.storeManifest(siteID)
			if merr != nil {
				_ = e.reg.MarkNeedsRecovery(siteID)
				return fmt.Errorf("load manifest to clear widened collections: %w", merr)
			}
			dataStore, oerr := storage.Open(ctx, e.paths, committedM)
			if oerr != nil {
				_ = e.reg.MarkNeedsRecovery(siteID)
				return fmt.Errorf("open store to clear widened collections: %w", oerr)
			}
			var clearErr error
			for _, w := range preview.ScopeWideningWarnings {
				if _, cerr := dataStore.Clear(ctx, w.Collection, ""); cerr != nil && !errors.Is(cerr, storage.ErrNotFound) {
					clearErr = fmt.Errorf("clear widened collection %q: %w", w.Collection, cerr)
					break
				}
			}
			_ = dataStore.Close()
			if clearErr != nil {
				_ = e.reg.MarkNeedsRecovery(siteID)
				return clearErr
			}
		}
	}

	return nil
}

func (e *Engine) siteIsActive(siteID string) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.active != nil && e.active.info.SiteID == siteID
}

// DeleteSite removes an inactive site's files and registry record.
func (e *Engine) DeleteSite(siteID string) error {
	if err := config.ValidateSiteID(siteID); err != nil {
		return err
	}
	e.mutations.Lock()
	defer e.mutations.Unlock()

	if e.siteIsActive(siteID) {
		return ErrSiteActive
	}

	rec, err := e.reg.GetSite(siteID)
	if err != nil || rec == nil {
		return err
	}
	if err := e.reg.MarkNeedsRecovery(siteID); err != nil {
		return err
	}
	apps, err := os.OpenRoot(e.paths.AppsDir())
	if err != nil {
		return err
	}
	defer apps.Close()
	if err := apps.RemoveAll(siteID); err != nil {
		return fmt.Errorf("remove site dir: %w", err)
	}
	if err := e.reg.DeleteSite(siteID); err != nil {
		return fmt.Errorf("delete registry record: %w", err)
	}
	e.mu.Lock()
	e.addLogLocked(fmt.Sprintf("Deleted site %s", siteID), fmt.Sprintf("ลบไซต์ %s แล้ว", siteID))
	e.mu.Unlock()
	return nil
}
