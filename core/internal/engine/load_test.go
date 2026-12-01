package engine

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"hostnow/core/internal/auth"
	"hostnow/core/internal/config"
	"hostnow/core/internal/importer"
	"hostnow/core/internal/registry"

	"github.com/gorilla/websocket"
)

func TestPartyQuizBroadcastTo150Sessions(t *testing.T) {
	paths, err := config.NewPaths(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	reg, err := registry.Open(paths.RegistryDB())
	if err != nil {
		t.Fatal(err)
	}
	defer reg.Close()
	im := importer.New(paths, reg)
	preview, err := im.Stage(filepath.Join("..", "..", "..", "examples", "party-quiz"))
	if err != nil {
		t.Fatal(err)
	}
	if err := im.Commit(preview, false); err != nil {
		t.Fatal(err)
	}
	engine := New(paths, reg)
	run, err := engine.StartSite(context.Background(), "party-quiz-battle", ModeLAN, 0, "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := engine.StopSite(ctx); err != nil {
			t.Error(err)
		}
	}()
	dial := func(origin string, cookies http.Header, protocols []string) *websocket.Conn {
		t.Helper()
		handshake := cookies.Clone()
		handshake.Set("Origin", origin)
		dialer := websocket.Dialer{HandshakeTimeout: 5 * time.Second, Subprotocols: protocols}
		conn, _, err := dialer.Dial("ws"+strings.TrimPrefix(origin, "http")+"/_hostnow/ws", handshake)
		if err != nil {
			t.Fatal(err)
		}
		return conn
	}
	const capacity = 150
	guests := make([]*websocket.Conn, 0, capacity)
	defer func() {
		for _, guest := range guests {
			_ = guest.Close()
		}
	}()
	manager := engine.active.authMgr
	for index := range capacity {
		// Use separate modeled guest addresses while all sockets stay on loopback.
		sess, err := manager.Join(fmt.Sprintf("192.0.2.%d", index+1), manager.RoomToken())
		if err != nil {
			t.Fatal(err)
		}
		guests = append(guests, dial(run.LocalURL, http.Header{"Cookie": {auth.CookieSessionName + "=" + sess.Token}}, nil))
	}
	waitForHost(t, engine, func(state State) bool {
		return state.Active != nil && state.Active.OnlineGuests != nil && *state.Active.OnlineGuests == capacity
	})
	launch, err := engine.OpenGameMaster(run.RunID, "7070")
	if err != nil {
		t.Fatal(err)
	}
	l, err := url.Parse(launch)
	if err != nil {
		t.Fatal(err)
	}
	token := strings.TrimPrefix(l.Fragment, "hostnow-gm=")
	gm := dial("http://"+l.Host, make(http.Header), []string{auth.GameMasterWS, auth.GameMasterWSToken + token})
	defer gm.Close()
	if err := gm.WriteMessage(websocket.TextMessage, []byte(`{"type":"event","name":"round_start","payload":{"round":1}}`)); err != nil {
		t.Fatal(err)
	}
	for index, guest := range guests {
		_ = guest.SetReadDeadline(time.Now().Add(5 * time.Second))
		for {
			var frame struct{ Type, Name string }
			if err := guest.ReadJSON(&frame); err != nil {
				t.Fatalf("guest %d did not receive the broadcast: %v", index+1, err)
			}
			if frame.Type == "event" && frame.Name == "round_start" {
				break
			}
		}
	}
}
