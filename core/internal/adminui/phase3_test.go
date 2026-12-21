package adminui_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"hostnow/core/internal/adminui"
	"hostnow/core/internal/auth"
	"hostnow/core/internal/config"
	"hostnow/core/internal/engine"
	"hostnow/core/internal/importer"
	"hostnow/core/internal/registry"
	"hostnow/core/internal/storage"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

func TestPhase3GameMasterThroughControlAndGuestAPI(t *testing.T) {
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
	eng := engine.New(paths, reg)
	admin, err := adminui.NewServer(paths, reg, eng, 0)
	if err != nil {
		t.Fatal(err)
	}
	admin.Start()
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = eng.StopSite(ctx)
		_ = admin.Shutdown(ctx)
	}()

	client := &http.Client{Timeout: 5 * time.Second}
	systemHeaders := map[string]string{adminui.HeaderSystemToken: admin.SystemToken()}
	host := func(path, body string) response {
		return exchange(client, http.MethodPost, admin.URL()+"/api/admin"+path, body, systemHeaders)
	}
	configURL := admin.URL() + "/api/admin/sites/party-quiz-battle/config"
	var installed struct {
		importer.SiteConfig
		GameMaster *engine.GameMasterInfo `json:"game_master"`
	}
	readJSON(t, expectStatus(t, exchange(client, "GET", configURL, "", systemHeaders), 200), &installed)
	answers := installed.Manifest.Collections["answers"]
	answers.GMCanWrite = true
	installed.Manifest.Collections["answers"] = answers
	body, err := json.Marshal(installed.Manifest)
	if err != nil {
		t.Fatal(err)
	}
	var review struct {
		ID         string                 `json:"preview_id"`
		GameMaster *engine.GameMasterInfo `json:"game_master"`
	}
	staged := exchange(client, "POST", configURL+"/preview", string(body), map[string]string{
		adminui.HeaderSystemToken: admin.SystemToken(),
		"If-Match":                installed.Revision,
	})
	readJSON(t, expectStatus(t, staged, 200), &review)
	wantAnswers := engine.GameMasterCollection{Read: true, Write: false}
	if review.GameMaster == nil || review.GameMaster.Collections["answers"] != wantAnswers {
		t.Fatal("config consent must show read-only GM access to append_only, even if the manifest asks for write")
	}
	expectStatus(t, host("/import/commit", `{"preview_id":"`+review.ID+`"}`), 200)
	readJSON(t, expectStatus(t, exchange(client, "GET", configURL, "", systemHeaders), 200), &installed)
	if !installed.Manifest.Collections["answers"].GMCanWrite ||
		installed.GameMaster == nil || installed.GameMaster.Collections["answers"] != wantAnswers {
		t.Fatal("installed settings must preserve the manifest and display effective GM permissions")
	}

	var active engine.ActiveHostInfo
	readJSON(t, expectStatus(t, host("/start", `{"site_id":"party-quiz-battle","mode":"lan","lan_ip":"127.0.0.1"}`), 200), &active)
	if active.GameMaster == nil || active.GameMaster.Collections["answers"] != wantAnswers {
		t.Fatal("GM launch consent must show the same effective permissions")
	}
	approved := `{"run_id":"` + active.RunID + `","approve":true}`
	expectStatus(t, exchange(client, "POST", admin.URL()+"/api/admin/gm/open", approved, nil), 403)
	expectStatus(t, host("/gm/open", `{"run_id":"`+active.RunID+`"}`), 400)
	expectStatus(t, host("/gm/open", `{"run_id":"old-run","approve":true}`), 409)
	var launch struct{ URL string }
	readJSON(t, expectStatus(t, host("/gm/open", approved), 200), &launch)
	gmURL, err := url.Parse(launch.URL)
	if err != nil || gmURL.Hostname() != "127.0.0.1" || gmURL.Path != "/gm.html" || gmURL.Port() == "" || gmURL.Host == strings.TrimPrefix(active.LocalURL, "http://") {
		t.Fatal("Game Master must use its own loopback listener")
	}
	capability, ok := strings.CutPrefix(gmURL.Fragment, "hostnow-gm=")
	if !ok || capability == "" || capability == admin.SystemToken() {
		t.Fatal("launch must carry only a scoped capability")
	}
	gmOrigin := "http://" + gmURL.Host
	gmHeaders := map[string]string{auth.HeaderGameMaster: capability, "Origin": gmOrigin, storage.HeaderIdempotency: uuid.NewString()}
	gmStore := func(method, collection, body string, status int) {
		t.Helper()
		gmHeaders[storage.HeaderIdempotency] = uuid.NewString()
		expectStatus(t, exchange(client, method, gmOrigin+storage.GuestPath+collection, body, gmHeaders), status)
	}
	expectStatus(t, exchange(client, "GET", gmOrigin+"/_hostnow/api/session", "", nil), 403)
	expectStatus(t, exchange(client, "GET", gmOrigin+"/_hostnow/api/session", "", map[string]string{
		auth.HeaderGameMaster: capability, "Origin": active.LocalURL,
	}), 403)
	expectStatus(t, exchange(client, "GET", gmOrigin+"/_hostnow/api/session", "", gmHeaders), 200)
	expectStatus(t, exchange(client, "GET", gmOrigin+"/_hostnow/sdk.js", "", nil), 200)
	gmStore("POST", "game_state", `{"round":"new"}`, 201)
	gmStore("POST", "round_secret", `{"correct":1}`, 201)
	gmStore("POST", "answers", `{"round_id":"new","choice":0}`, 403)
	expectStatus(t, host("/freeze", `{"frozen":true}`), 200)
	gmStore("POST", "game_state", `{"round":"another"}`, 423)
	expectStatus(t, host("/freeze", `{"frozen":false}`), 200)

	join := func() (*websocket.Conn, string) {
		t.Helper()
		jar, _ := cookiejar.New(nil)
		guest := &http.Client{Timeout: 5 * time.Second, Jar: jar}
		expectStatus(t, exchange(guest, "GET", active.LocalJoinURL, "", nil), 200)
		var session struct {
			ID   string `json:"session_id"`
			CSRF string `json:"csrf_token"`
		}
		readJSON(t, expectStatus(t, exchange(guest, "GET", active.LocalURL+"/_hostnow/api/session", "", nil), 200), &session)
		expectStatus(t, exchange(guest, "GET", active.LocalURL+storage.GuestPath+"round_secret", "", gmHeaders), 403)
		expectStatus(t, exchange(guest, "GET", active.LocalURL+storage.GuestPath+"game_state", "", nil), 200)
		expectStatus(t, exchange(guest, "POST", active.LocalURL+storage.GuestPath+"answers", `{"round_id":"new","choice":1}`, map[string]string{
			auth.HeaderCSRFName: session.CSRF, storage.HeaderIdempotency: uuid.NewString(),
		}), 201)
		return connectQuiz(t, active.LocalURL, websocket.Dialer{Jar: jar}), session.ID
	}
	first, firstID := join()
	second, _ := join()
	gm := connectQuiz(t, gmOrigin, websocket.Dialer{Subprotocols: []string{auth.GameMasterWS, auth.GameMasterWSToken + capability}})
	if gm.Subprotocol() != auth.GameMasterWS {
		t.Fatal("only the fixed protocol should be echoed")
	}
	gmStore("GET", "answers", "", 200)
	writeQuizEvent(t, first, `{"type":"event","name":"round_start","payload":{}}`)
	readQuizFrame(t, first, "error", "forbidden_event", "")
	writeQuizEvent(t, first, `{"type":"event","name":"answer_submitted","payload":{}}`)
	readQuizFrame(t, gm, "event", "answer_submitted", firstID)
	writeQuizEvent(t, gm, `{"type":"event","name":"answer_received","session_id":"`+firstID+`","payload":{}}`)
	readQuizFrame(t, first, "event", "answer_received", "")
	writeQuizEvent(t, gm, `{"type":"event","name":"round_start","payload":{}}`)
	readQuizFrame(t, first, "event", "round_start", "")
	readQuizFrame(t, second, "event", "round_start", "")
	expectStatus(t, host("/stop", `{"run_id":"`+active.RunID+`"}`), 200)
	for _, socket := range []*websocket.Conn{first, second, gm} {
		_ = socket.SetReadDeadline(time.Now().Add(3 * time.Second))
		if _, _, err := socket.ReadMessage(); !websocket.IsCloseError(err, websocket.CloseGoingAway) {
			t.Fatalf("expected Stop to close with 1001: %v", err)
		}
	}
}

func connectQuiz(t *testing.T, origin string, dialer websocket.Dialer) *websocket.Conn {
	t.Helper()
	dialer.HandshakeTimeout = 3 * time.Second
	socket, _, err := dialer.Dial("ws"+strings.TrimPrefix(origin, "http")+"/_hostnow/ws", http.Header{"Origin": {origin}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = socket.Close() })
	return socket
}

func writeQuizEvent(t *testing.T, socket *websocket.Conn, event string) {
	t.Helper()
	if err := socket.WriteMessage(websocket.TextMessage, []byte(event)); err != nil {
		t.Fatal(err)
	}
}

func readQuizFrame(t *testing.T, socket *websocket.Conn, kind, name, sessionID string) {
	t.Helper()
	_ = socket.SetReadDeadline(time.Now().Add(3 * time.Second))
	for {
		var frame struct {
			Type      string
			Name      string
			Code      string
			SessionID string `json:"session_id"`
		}
		if err := socket.ReadJSON(&frame); err != nil {
			t.Fatal(err)
		}
		if frame.Type == "presence" {
			continue
		}
		if frame.Type != kind || frame.Name+frame.Code != name || frame.SessionID != sessionID {
			t.Fatalf("unexpected frame %+v, want %s %s %s", frame, kind, name, sessionID)
		}
		return
	}
}
