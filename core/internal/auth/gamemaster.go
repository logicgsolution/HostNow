package auth

import (
	"crypto/subtle"
	"net/http"
	"strings"
)

const (
	HeaderGameMaster  = "X-HostNow-GM-Capability"
	GameMasterWS      = "hostnow.gm.v1"
	GameMasterWSToken = "hostnow-gm."
)

// GameMaster holds one capability bound to a loopback origin and a single run.
type GameMaster struct {
	host    string
	session Session
}

func NewGameMaster(host, runID string) *GameMaster {
	return &GameMaster{host: host, session: Session{
		ID:    "gm_" + randomHex(8),
		RunID: runID,
		Role:  RoleGameMaster,
		Token: randomToken(32),
		done:  make(chan struct{}),
	}}
}

func (g *GameMaster) Origin() string     { return "http://" + g.host }
func (g *GameMaster) Capability() string { return g.session.Token }

func (g *GameMaster) Authorize(r *http.Request, capability string) (*Session, bool) {
	if r.Host != g.host || subtle.ConstantTimeCompare([]byte(capability), []byte(g.session.Token)) != 1 {
		return nil, false
	}
	origins := r.Header.Values("Origin")
	if len(origins) > 1 || (len(origins) == 1 && origins[0] != g.Origin()) {
		return nil, false
	}
	select {
	case <-g.session.done:
		return nil, false
	default:
		session := g.session
		return &session, true
	}
}

func (g *GameMaster) AuthorizeSocket(r *http.Request, protocols []string) (*Session, bool) {
	if r.Header.Get("Origin") != g.Origin() || len(protocols) != 2 || protocols[0] != GameMasterWS {
		return nil, false
	}
	token, ok := strings.CutPrefix(protocols[1], GameMasterWSToken)
	if !ok {
		return nil, false
	}
	return g.Authorize(r, token)
}

func (g *GameMaster) Revoke() { close(g.session.done) }
