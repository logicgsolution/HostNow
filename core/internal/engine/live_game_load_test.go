package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"hostnow/core/internal/auth"
	"hostnow/core/internal/config"
	"hostnow/core/internal/importer"
	"hostnow/core/internal/registry"

	"github.com/gorilla/websocket"
)

// A local test host only. Each guest owns a real WebSocket and session.
// Stop the clock after every concurrent answer has a durable acknowledgement.
func TestLiveGameLoad(t *testing.T) {
	if os.Getenv("HOSTNOW_TEST_BIND") != "127.0.0.1" {
		t.Skip("set HOSTNOW_TEST_BIND=127.0.0.1")
	}
	for _, n := range []int{20, 50, 100} {
		t.Run(fmt.Sprint(n), func(t *testing.T) { exerciseLiveGame(t, "127.0.0.1", n, 5) })
	}
}
func gameRead(c *websocket.Conn, want string) (map[string]any, error) {
	c.SetReadDeadline(time.Now().Add(8 * time.Second))
	for {
		_, b, e := c.ReadMessage()
		if e != nil {
			return nil, e
		}
		var frame struct {
			Type, Name string
			Payload    map[string]any
		}
		if e = json.Unmarshal(b, &frame); e != nil {
			return nil, e
		}
		if frame.Type == "error" || frame.Payload["op"] == "error" {
			return nil, fmt.Errorf("room rejected %s (%v)", want, frame.Payload["code"])
		}
		if frame.Name == "live_room" && frame.Payload["op"] == want {
			return frame.Payload, nil
		}
	}
}
func gameWrite(c *websocket.Conn, p map[string]any) error {
	c.SetWriteDeadline(time.Now().Add(5 * time.Second))
	return c.WriteJSON(map[string]any{"type": "event", "name": "live_room", "payload": p})
}
func exerciseLiveGame(t *testing.T, ip string, capacity, rounds int) {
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
	preview, err := im.Stage(filepath.Join("..", "..", "..", "examples", "live-presence"))
	if err != nil {
		t.Fatal(err)
	}
	if err := im.Commit(preview, false); err != nil {
		t.Fatal(err)
	}
	engine := New(paths, reg)
	run, err := engine.StartSite(context.Background(), "live-presence", ModeLAN, 0, ip)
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
	for i, g := range guests {
		if err := gameWrite(g, map[string]any{"op": "join", "name": fmt.Sprintf("Guest %03d", i)}); err != nil {
			t.Fatal(err)
		}
		if _, err := gameRead(g, "state"); err != nil {
			t.Fatal(err)
		}
	}
	var times []int64
	var all []int64
	for n := range rounds {
		if n > 0 {
			time.Sleep(400 * time.Millisecond)
		}
		if err := gameWrite(gm, map[string]any{"op": "ask", "question": "1+1", "seconds": 20, "choices": []string{"2", "3"}, "correct": 0}); err != nil {
			t.Fatal(err)
		}
		started, err := gameRead(gm, "game")
		if err != nil {
			t.Fatal(err)
		}
		qid := started["round"].(map[string]any)["id"].(string)
		for _, g := range guests {
			start, e := gameRead(g, "game")
			if e != nil {
				t.Fatal(e)
			}
			if start["round"].(map[string]any)["id"] != qid {
				t.Fatal("mismatched question")
			}
		}
		gate := make(chan struct{})
		var wait sync.WaitGroup
		errors := make(chan error, capacity)
		received := make([]int64, capacity)
		var begin time.Time
		for i, c := range guests {
			wait.Go(func() {
				<-gate
				if err := gameWrite(c, map[string]any{"op": "answer", "round": qid, "choice": 0}); err != nil {
					errors <- err
					return
				}
				ack, e := gameRead(c, "accepted")
				if e != nil || ack["round"] != qid {
					errors <- fmt.Errorf("ack %v", e)
					return
				}
				received[i] = time.Since(begin).Microseconds()
			})
		}
		begin = time.Now()
		close(gate)
		wait.Wait()
		close(errors)
		for e := range errors {
			t.Fatal(e)
		}
		times = append(times, received...)
		all = append(all, slices.Max(received))
		if e := gameWrite(gm, map[string]any{"op": "finish", "round": qid}); e != nil {
			t.Fatal(e)
		}
		for _, c := range append(guests, gm) {
			res, e := gameRead(c, "result")
			if e != nil {
				t.Fatal(e)
			}
			if int(res["round"].(map[string]any)["count"].(float64)) != capacity || len(res["scores"].([]any)) != capacity {
				t.Fatal("missing answers")
			}
			for _, raw := range res["scores"].([]any) {
				row := raw.(map[string]any)
				if int(row["attempts"].(float64)) != n+1 || row["correct"] != row["attempts"] {
					t.Fatal("scoring mismatch")
				}
			}
		}
	}
	slices.Sort(times)
	t.Logf("guests=%d rounds=%d answers=%d connected_ms=%.1f ack_p50_ms=%.2f ack_p95_ms=%.2f ack_max_ms=%.2f last_ack_each_round_us=%v", capacity, rounds, len(times), float64(connect.Microseconds())/1000, float64(times[len(times)/2])/1000, float64(times[(95*len(times)+99)/100-1])/1000, float64(slices.Max(times))/1000, all)
}
