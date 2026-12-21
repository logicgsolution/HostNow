package manifest

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path"
	"regexp"
	"strings"
	"unicode"

	"hostnow/core/internal/config"
)

// System-enforced hard caps (SPEC `4.1 & `6).
const (
	HardMaxDBSizeMB    = 50
	HardMaxPayloadKB   = 64
	HardMaxSessions    = 500
	HardMaxRatePerSec  = 50
	HardMaxWSMsgKB     = 16
	HardMaxWSMsgPerSec = 30

	DefaultMaxDBSizeMB  = 50
	DefaultMaxPayloadKB = 64
	DefaultMaxSessions  = 100
	DefaultRatePerSec   = 10
	DefaultMaxWSMsgKB   = 16
	DefaultMaxWSMsgPerS = 15
)

// Valid collection scopes (SPEC `5).
const (
	ScopeHostOnly      = "host_only"
	ScopeHostPrivate   = "host_private"
	ScopeRoomShared    = "room_shared"
	ScopeSessionScoped = "session_scoped"
	ScopeAppendOnly    = "append_only"
	ScopeSubmission    = "submission"
	ScopeTicket        = "ticket"
)

type Limits struct {
	MaxDBSizeMB     int `json:"max_db_size_mb"`
	MaxPayloadKB    int `json:"max_payload_kb"`
	MaxSessions     int `json:"max_sessions"`
	RateLimitPerSec int `json:"rate_limit_per_sec"`
}

type RealtimeConfig struct {
	MoonVillage    bool              `json:"moon_village,omitempty"`
	PersistentRoom bool              `json:"persistent_room,omitempty"`
	LiveGame       bool              `json:"live_game,omitempty"`
	LiveRoom       bool              `json:"live_room,omitempty"`
	Admin          *GameMasterConfig `json:"admin,omitempty"`
	GameMaster     *GameMasterConfig `json:"gm,omitempty"`
	Enabled        bool              `json:"enabled"`
	MaxWSMessageKB int               `json:"max_ws_message_kb"`
	MaxWSMsgPerSec int               `json:"max_ws_msg_per_sec"`
}

// GameMasterConfig declares the local App Admin / GM control page and the events it may handle.
type GameMasterConfig struct {
	Entry           string   `json:"entry"`
	GuestEvents     []string `json:"guest_events,omitempty"`
	BroadcastEvents []string `json:"broadcast_events,omitempty"`
	SessionEvents   []string `json:"session_events,omitempty"`
}

var eventNamePattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,63}$`)

func (c *RealtimeConfig) normalize() error {
	if c.Admin != nil && c.GameMaster != nil {
		return fmt.Errorf("realtime cannot set both admin and gm; use realtime.admin (or legacy realtime.gm)")
	}
	if c.Admin != nil {
		c.GameMaster = c.Admin
		c.Admin = nil
	}
	return nil
}

func (c RealtimeConfig) validate() error {
	gm := c.GameMaster
	if c.MoonVillage && (!c.Enabled || !c.UsesAdminDir() || c.LiveRoom || c.LiveGame || c.PersistentRoom ||
		len(gm.GuestEvents)+len(gm.SessionEvents)+len(gm.BroadcastEvents) != 0) {
		return fmt.Errorf("moon_village requires isolated App Admin and exclusive realtime routing")
	}
	if gm == nil {
		return nil
	}
	extension := strings.ToLower(path.Ext(gm.Entry))
	if !c.Enabled || !fs.ValidPath(gm.Entry) || strings.ContainsAny(gm.Entry, "%?#:\\") ||
		strings.HasPrefix(gm.Entry, "_hostnow/") || (extension != ".html" && extension != ".htm") {
		return fmt.Errorf("realtime.admin / realtime.gm requires realtime.enabled and a relative HTML entry in admin/ or public/")
	}
	for _, names := range [][]string{gm.GuestEvents, gm.BroadcastEvents, gm.SessionEvents} {
		for _, name := range names {
			if !eventNamePattern.MatchString(name) {
				return fmt.Errorf("invalid realtime event name %q", name)
			}
		}
	}
	return nil
}

// UsesAdminDir reports whether the App Admin / GM entry lives in the isolated admin/ folder.
func (c RealtimeConfig) UsesAdminDir() bool {
	return c.GameMaster != nil && strings.HasPrefix(c.GameMaster.Entry, "admin/")
}

// CheckGameMasterEntry verifies that the approved HTML page exists in admin/ (if prefixed with "admin/")
// or in public/ (for legacy gm.html entries).
func (c RealtimeConfig) CheckGameMasterEntry(publicDir string, adminDir ...string) error {
	if c.GameMaster == nil {
		return nil
	}
	targetDir := publicDir
	relEntry := c.GameMaster.Entry
	if strings.HasPrefix(relEntry, "admin/") {
		if len(adminDir) == 0 || adminDir[0] == "" {
			return fmt.Errorf("App Admin entry %q requires an admin/ directory in the package", c.GameMaster.Entry)
		}
		targetDir = adminDir[0]
		relEntry = strings.TrimPrefix(relEntry, "admin/")
	}
	root, err := os.OpenRoot(targetDir)
	if err != nil {
		return fmt.Errorf("open directory for %q: %w", c.GameMaster.Entry, err)
	}
	defer root.Close()
	file, err := root.Stat(relEntry)
	if err != nil || !file.Mode().IsRegular() {
		return fmt.Errorf("App Admin / GM entry %q must be a regular HTML file", c.GameMaster.Entry)
	}
	return nil
}

// TicketPolicy describes a persistent, host-numbered request queue. A
// catalog is optional, e.g. a registration desk only needs states and a prefix.
type TicketPolicy struct {
	Retail  bool     `json:"retail,omitempty"`
	Prefix  string   `json:"prefix"`
	States  []string `json:"states"`
	Closed  []string `json:"closed,omitempty"`
	Catalog string   `json:"catalog,omitempty"`
}

type CollectionPolicy struct {
	SubmissionSource      string          `json:"submission_source,omitempty"`
	Ticket                *TicketPolicy   `json:"ticket,omitempty"`
	Initial               json.RawMessage `json:"initial_record,omitempty"`
	Scope                 string          `json:"scope"`
	MaxWritesPerSession   int             `json:"max_writes_per_session,omitempty"`
	UniquePerSessionField string          `json:"unique_per_session_field,omitempty"`
	Exportable            *bool           `json:"exportable,omitempty"`
	AllowSharedMutation   bool            `json:"allow_shared_mutation,omitempty"`
	Retention             string          `json:"retention,omitempty"` // "per_run" | "persistent"
	AdminCanRead          bool            `json:"admin_can_read,omitempty"`
	AdminCanWrite         bool            `json:"admin_can_write,omitempty"`
	GMCanRead             bool            `json:"gm_can_read,omitempty"`
	GMCanWrite            bool            `json:"gm_can_write,omitempty"`
	Schema                json.RawMessage `json:"schema,omitempty"`
}

func (p CollectionPolicy) CanExport() bool {
	if p.Exportable != nil {
		return *p.Exportable
	}
	return p.Scope == ScopeAppendOnly
}

func (p CollectionPolicy) CanGMWrite() bool {
	return p.GMCanWrite && p.Scope != ScopeAppendOnly && p.Scope != ScopeSubmission
}

func (p CollectionPolicy) PerRun() bool {
	return (p.Scope == ScopeRoomShared || p.Scope == ScopeSessionScoped) && p.Retention != "persistent"
}

func ValidateCollectionName(name string) error {
	if name == "" || name == "." || name == ".." || len(name) > 128 ||
		strings.ContainsAny(name, "/\\") || strings.ContainsFunc(name, unicode.IsControl) {
		return fmt.Errorf("invalid collection name %q", name)
	}
	return nil
}

type Manifest struct {
	ID          string                      `json:"id"`
	Name        string                      `json:"name"`
	Version     string                      `json:"version"`
	Type        string                      `json:"type"` // "static" | "event" | "party_game"
	Limits      Limits                      `json:"limits"`
	Realtime    RealtimeConfig              `json:"realtime,omitempty"`
	Collections map[string]CollectionPolicy `json:"collections,omitempty"`
	schemas     compiledSchemas
}

// DefaultStaticManifest creates a safe read-only manifest when a package omits manifest.json.
func DefaultStaticManifest(siteID, name string) *Manifest {
	if name == "" {
		name = siteID
	}
	m := &Manifest{
		ID:      siteID,
		Name:    name,
		Version: "1.0.0",
		Type:    "static",
		Limits: Limits{
			MaxDBSizeMB:     DefaultMaxDBSizeMB,
			MaxPayloadKB:    DefaultMaxPayloadKB,
			MaxSessions:     DefaultMaxSessions,
			RateLimitPerSec: DefaultRatePerSec,
		},
		Collections: map[string]CollectionPolicy{},
	}
	m.Clamp()
	return m
}

// LoadFile reads, validates, and clamps a manifest.json file.
func LoadFile(path string) (*Manifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read manifest: %w", err)
	}
	return Parse(data)
}

// Parse decodes JSON manifest bytes, validates fields, and enforces system hard caps.
func Parse(data []byte) (*Manifest, error) {
	var m Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("parse manifest json: %w", err)
	}
	m.ID = strings.TrimSpace(strings.ToLower(m.ID))
	if err := config.ValidateSiteID(m.ID); err != nil {
		return nil, err
	}
	if strings.TrimSpace(m.Name) == "" {
		m.Name = m.ID
	}
	if strings.TrimSpace(m.Version) == "" {
		m.Version = "1.0.0"
	}
	if strings.TrimSpace(m.Type) == "" {
		m.Type = "static"
	}
	if err := m.Realtime.normalize(); err != nil {
		return nil, err
	}
	if err := m.Realtime.validate(); err != nil {
		return nil, err
	}
	for colName, pol := range m.Collections {
		if pol.AdminCanRead {
			pol.GMCanRead = true
			pol.AdminCanRead = false
		}
		if pol.AdminCanWrite {
			pol.GMCanWrite = true
			pol.AdminCanWrite = false
		}
		m.Collections[colName] = pol
		if err := ValidateCollectionName(colName); err != nil {
			return nil, err
		}
		if !isValidScope(pol.Scope) {
			return nil, fmt.Errorf("collection %q has invalid scope %q", colName, pol.Scope)
		}
		if pol.Retention != "" && pol.Retention != "per_run" && pol.Retention != "persistent" {
			return nil, fmt.Errorf("collection %q has invalid retention %q", colName, pol.Retention)
		}
	}
	m.Clamp()
	for name, policy := range m.Collections {
		if (policy.Scope == ScopeSubmission) != (policy.SubmissionSource != "") {
			return nil, fmt.Errorf("collection %q needs submission scope and a submission_source together", name)
		}
		if policy.Scope == ScopeSubmission {
			source := m.Collections[policy.SubmissionSource]
			if source.Scope != ScopeHostOnly || !source.GMCanRead || !source.CanGMWrite() || !m.Realtime.UsesAdminDir() ||
				policy.Retention == "per_run" || policy.GMCanWrite || policy.AllowSharedMutation {
				return nil, fmt.Errorf("collection %q requires a host_only publication, isolated App Admin and insert-only submissions", name)
			}
		}
		if len(policy.Initial) != 0 {
			if policy.Scope != ScopeHostOnly || len(policy.Initial) > m.Limits.MaxPayloadKB*1024 || policy.Initial[0] != '{' {
				return nil, fmt.Errorf("collection %q needs a host_only initial_record within its payload limit", name)
			}
		}
		if (policy.Scope == ScopeTicket) != (policy.Ticket != nil) {
			return nil, fmt.Errorf("collection %q requires ticket scope and ticket settings together", name)
		}
		if ticket := policy.Ticket; ticket != nil {
			if len(ticket.States) < 2 || len(ticket.States) > 32 || len(ticket.Prefix) > 24 || policy.Retention == "per_run" || (policy.GMCanWrite && !policy.GMCanRead) {
				return nil, fmt.Errorf("invalid persistent ticket policy on %q", name)
			}
			seen := map[string]bool{}
			for _, state := range ticket.States {
				if !eventNamePattern.MatchString(state) || seen[state] {
					return nil, fmt.Errorf("invalid or repeated ticket state %q", state)
				}
				seen[state] = true
			}
			for _, state := range ticket.Closed {
				if !seen[state] || ticket.States[0] == state {
					return nil, fmt.Errorf("invalid closed state %q", state)
				}
			}
			if ticket.Retail && (ticket.Catalog == "" || strings.Join(ticket.States, ",") != "waiting,preparing,ready,done,cancelled" || strings.Join(ticket.Closed, ",") != "done,cancelled") {
				return nil, fmt.Errorf("retail ticket %q requires a catalog and the order lifecycle", name)
			}
			if ticket.Catalog != "" && m.Collections[ticket.Catalog].Scope != ScopeHostOnly {
				return nil, fmt.Errorf("ticket catalog %q must be host_only", ticket.Catalog)
			}
		}
	}
	if m.Realtime.PersistentRoom && !m.Realtime.LiveGame {
		return nil, fmt.Errorf("persistent_room requires live_game")
	}
	if m.Realtime.LiveGame {
		sets := m.Collections["game_sets"]
		if !m.Realtime.LiveRoom || sets.Scope != ScopeHostPrivate || !sets.GMCanRead || !sets.CanGMWrite() {
			return nil, fmt.Errorf("live_game requires live_room and private game_sets")
		}
		keys, retention := []string{"players", "game_state"}, "per_run"
		if m.Realtime.PersistentRoom {
			keys, retention = append(keys, "chat"), "persistent"
		}
		for _, key := range keys {
			p := m.Collections[key]
			if p.Scope != ScopeHostPrivate || p.Retention != retention || p.GMCanRead || p.CanGMWrite() || p.CanExport() {
				return nil, fmt.Errorf("live_game needs private %s state for %s", retention, key)
			}
		}
	}
	if m.Realtime.LiveRoom {
		scores := m.Collections["scores"]
		if !m.Realtime.Enabled || !m.Realtime.UsesAdminDir() || scores.Scope != ScopeHostPrivate || !scores.GMCanRead || !scores.CanGMWrite() {
			return nil, fmt.Errorf("live_room requires an isolated App Admin and a host_private scores collection with admin read and write access")
		}
	}
	return &m, nil
}

// Clamp enforces system-wide hard caps on all resource limits.
func (m *Manifest) Clamp() {
	if m.Limits.MaxDBSizeMB <= 0 {
		m.Limits.MaxDBSizeMB = DefaultMaxDBSizeMB
	} else if m.Limits.MaxDBSizeMB > HardMaxDBSizeMB {
		m.Limits.MaxDBSizeMB = HardMaxDBSizeMB
	}

	if m.Limits.MaxPayloadKB <= 0 {
		m.Limits.MaxPayloadKB = DefaultMaxPayloadKB
	} else if m.Limits.MaxPayloadKB > HardMaxPayloadKB {
		m.Limits.MaxPayloadKB = HardMaxPayloadKB
	}

	if m.Limits.MaxSessions <= 0 {
		m.Limits.MaxSessions = DefaultMaxSessions
	} else if m.Limits.MaxSessions > HardMaxSessions {
		m.Limits.MaxSessions = HardMaxSessions
	}

	if m.Limits.RateLimitPerSec <= 0 {
		m.Limits.RateLimitPerSec = DefaultRatePerSec
	} else if m.Limits.RateLimitPerSec > HardMaxRatePerSec {
		m.Limits.RateLimitPerSec = HardMaxRatePerSec
	}

	if m.Realtime.Enabled {
		if m.Realtime.MaxWSMessageKB <= 0 {
			m.Realtime.MaxWSMessageKB = DefaultMaxWSMsgKB
		} else if m.Realtime.MaxWSMessageKB > HardMaxWSMsgKB {
			m.Realtime.MaxWSMessageKB = HardMaxWSMsgKB
		}
		if m.Realtime.MaxWSMsgPerSec <= 0 {
			m.Realtime.MaxWSMsgPerSec = DefaultMaxWSMsgPerS
		} else if m.Realtime.MaxWSMsgPerSec > HardMaxWSMsgPerSec {
			m.Realtime.MaxWSMsgPerSec = HardMaxWSMsgPerSec
		}
	}
}

// WriteFile saves the normalized manifest JSON to disk.
func (m *Manifest) WriteFile(path string) error {
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o600)
}

func isValidScope(s string) bool {
	switch s {
	case ScopeHostOnly, ScopeHostPrivate, ScopeRoomShared, ScopeSessionScoped, ScopeAppendOnly, ScopeSubmission, ScopeTicket:
		return true
	default:
		return false
	}
}

// scopeGuestReadRank orders scopes by how broadly Guests can read existing rows.
// Higher rank = broader guest read visibility.
func scopeGuestReadRank(scope string) int {
	switch scope {
	case ScopeHostPrivate, ScopeAppendOnly, ScopeSubmission:
		return 0 // Guests cannot read rows
	case ScopeSessionScoped, ScopeTicket:
		return 1 // Guests can read only their own session rows
	case ScopeRoomShared:
		return 2 // Guests can read all rows of the current run
	case ScopeHostOnly:
		return 3 // Guests can read across runs
	default:
		return 0
	}
}

// ScopeWideningWarning describes a risky scope change during Safe Update (SPEC `4.1).
type ScopeWideningWarning struct {
	Collection string
	OldScope   string
	NewScope   string
}

// DetectScopeWidening checks whether updating from oldM to newM expands guest read access
// on any existing collection.
func DetectScopeWidening(oldM, newM *Manifest) []ScopeWideningWarning {
	if oldM == nil || newM == nil {
		return nil
	}
	var warnings []ScopeWideningWarning
	for col, oldPol := range oldM.Collections {
		newPol, ok := newM.Collections[col]
		if !ok {
			continue
		}
		if scopeGuestReadRank(newPol.Scope) > scopeGuestReadRank(oldPol.Scope) {
			warnings = append(warnings, ScopeWideningWarning{
				Collection: col,
				OldScope:   oldPol.Scope,
				NewScope:   newPol.Scope,
			})
		}
	}
	return warnings
}
