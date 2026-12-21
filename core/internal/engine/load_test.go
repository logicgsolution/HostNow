package engine

import (
	"context"
	"fmt"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"hostnow/core/internal/auth"
	"hostnow/core/internal/config"
	"hostnow/core/internal/importer"
	"hostnow/core/internal/registry"
	"hostnow/core/internal/tunnel"

	"github.com/gorilla/websocket"
)

func TestPartyQuizBroadcastTo150Sessions(t *testing.T) {
	exerciseQuiz(t, "127.0.0.1", 150, 1)
}

// This opt-in measurement only talks to an ephemeral test room created here.
// A private address must be assigned to this computer. It never takes a URL.
func TestPartyQuizLoad(t *testing.T) {
	ip := os.Getenv("HOSTNOW_TEST_BIND")
	if ip == "" {
		t.Skip("set HOSTNOW_TEST_BIND to 127.0.0.1 or a local private IPv4")
	}
	addr, err := netip.ParseAddr(ip)
	if err != nil || !addr.Is4() || (ip != "127.0.0.1" && (!addr.IsPrivate() || !slices.Contains(tunnel.ListLocalIPv4(), ip))) {
		t.Fatal("select a local private IPv4 address or loopback")
	}
	for _, guests := range []int{1, 10, 50, 100, 150, 200} {
		t.Run(fmt.Sprintf("guests_%d", guests), func(t *testing.T) {
			exerciseQuiz(t, ip, guests, 20)
		})
	}
}

func exerciseQuiz(t *testing.T, ip string, capacity, rounds int) {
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
	run, err := engine.StartSite(context.Background(), "party-quiz-battle", ModeLAN, 0, ip)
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
	clock := loadClock()
	started := clock()
	guests := make([]*websocket.Conn, 0, capacity)
	defer func() {
		for _, guest := range guests {
			_ = guest.Close()
		}
	}()
	manager := engine.active.authMgr
	for index := range capacity {
		// Model independent clients without changing the real room join policy.
		sess, err := manager.Join(fmt.Sprintf("192.0.2.%d", index+1), manager.RoomToken())
		if err != nil {
			t.Fatal(err)
		}
		guests = append(guests, dial(run.BaseURL, http.Header{"Cookie": {auth.CookieSessionName + "=" + sess.Token}}, nil))
	}
	waitForHost(t, engine, func(state State) bool {
		return state.Active != nil && state.Active.OnlineGuests != nil && *state.Active.OnlineGuests == capacity
	})
	connect := clock() - started
	summary := engine.Summary()
	if summary.Active == nil || summary.Active.ActiveGuests != capacity || summary.Sessions != nil || summary.Logs != nil {
		t.Fatal("summary must retain the live count without session details or logs")
	}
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
	elapsed := make([]float64, 0, rounds)
	for round := 1; round <= rounds; round++ {
		if round > 1 {
			time.Sleep(100 * time.Millisecond)
		}
		msg := fmt.Sprintf(`{"type":"event","name":"round_start","payload":{"round":%d}}`, round)
		deadline := time.Now().Add(5 * time.Second)
		start := clock()
		_ = gm.SetWriteDeadline(deadline)
		if err := gm.WriteMessage(websocket.TextMessage, []byte(msg)); err != nil {
			t.Fatal(err)
		}
		// One common deadline includes reading and decoding at ALL test clients.
		for index, guest := range guests {
			_ = guest.SetReadDeadline(deadline)
			for {
				var frame struct {
					Type, Name string
					Payload    struct{ Round int }
				}
				if err := guest.ReadJSON(&frame); err != nil {
					t.Fatalf("guest %d, round %d: %v", index+1, round, err)
				}
				if frame.Type == "event" && frame.Name == "round_start" {
					if frame.Payload.Round != round {
						t.Fatalf("guest %d expected round %d, received %d", index+1, round, frame.Payload.Round)
					}
					break
				}
			}
		}
		elapsed = append(elapsed, float64((clock()-start).Microseconds())/1000)
	}
	end := engine.Summary().Active
	if end == nil || end.OnlineGuests == nil || *end.OnlineGuests != capacity {
		t.Fatal("guest disconnected")
	}
	t.Logf("guests=%d connected_ms=%.3f delivered=%d all_ms=%v", capacity, float64(connect.Microseconds())/1000, rounds*capacity, elapsed)
}
