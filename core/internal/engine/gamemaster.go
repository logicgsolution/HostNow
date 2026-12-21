package engine

import (
	"errors"

	"hostnow/core/internal/manifest"
)

type GameMasterCollection struct {
	Retail bool `json:"retail,omitempty"`
	Ticket bool `json:"ticket,omitempty"`
	Read   bool `json:"read"`
	Write  bool `json:"write"`
}

type GameMasterInfo struct {
	MoonVillage bool `json:"moon_village,omitempty"`
	*manifest.GameMasterConfig
	PersistentRoom bool                            `json:"persistent_room,omitempty"`
	LiveGame       bool                            `json:"live_game,omitempty"`
	LiveRoom       bool                            `json:"live_room,omitempty"`
	Collections    map[string]GameMasterCollection `json:"collections,omitempty"`
}

// DescribeGameMaster returns the effective permissions shown before installation or launch.
func DescribeGameMaster(m *manifest.Manifest) *GameMasterInfo {
	if m.Realtime.GameMaster == nil {
		return nil
	}
	permissions := make(map[string]GameMasterCollection)
	for name, policy := range m.Collections {
		write := policy.CanGMWrite()
		if policy.GMCanRead || write {
			permissions[name] = GameMasterCollection{Read: policy.GMCanRead, Write: write, Retail: policy.Ticket != nil && policy.Ticket.Retail, Ticket: policy.Scope == manifest.ScopeTicket}
		}
	}
	return &GameMasterInfo{GameMasterConfig: m.Realtime.GameMaster, MoonVillage: m.Realtime.MoonVillage, PersistentRoom: m.Realtime.PersistentRoom, LiveRoom: m.Realtime.LiveRoom, LiveGame: m.Realtime.LiveGame, Collections: permissions}
}

// OpenGameMaster gives the authenticated control dashboard the current run's launch URL.
func (e *Engine) OpenGameMaster(runID, dashboardPort string) (string, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	active := e.active
	if active == nil || e.status == hostStopping || active.info.RunID != runID {
		return "", errors.New("the current host run changed")
	}
	if active.info.GameMaster == nil {
		return "", errors.New("this Mini App has no GM view")
	}
	if active.gm == nil {
		gm, err := active.srv.OpenGameMaster(
			e.paths.SitePublicDir(active.info.SiteID),
			e.paths.SiteAdminDir(active.info.SiteID),
			active.authMgr, active.store, active.manifest, dashboardPort,
		)
		if err != nil {
			return "", err
		}
		active.gm = gm
		e.addLogLocked("Opened App Admin", "เปิดหน้าแอดมินแอป")
	}
	return active.gm.LaunchURL(), nil
}
