package web

import (
	"bufio"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Spont-427/touchbridge-controller/internal/input"
)

type testBackend struct {
	moves       atomic.Int32
	releases    atomic.Int32
	resets      atomic.Int32
	disconnects atomic.Int32
	keyDowns    atomic.Int32
	keyUps      atomic.Int32
	buttonDowns atomic.Int32
	buttonUps   atomic.Int32
	keys        map[string]bool
	buttons     map[string]bool
	closed      atomic.Bool
	mu          sync.Mutex
	states      map[int]input.GamepadState
}

func (b *testBackend) MoveMouse(dx, dy int) error { b.moves.Add(1); return nil }
func (b *testBackend) MouseButton(button string, down bool) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.buttons == nil {
		b.buttons = make(map[string]bool)
	}
	if down {
		b.buttonDowns.Add(1)
		b.buttons[button] = true
	} else {
		b.buttonUps.Add(1)
		delete(b.buttons, button)
	}
	return nil
}
func (*testBackend) Scroll(int) error { return nil }
func (b *testBackend) Key(key string, down bool) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.keys == nil {
		b.keys = make(map[string]bool)
	}
	if down {
		b.keyDowns.Add(1)
		b.keys[key] = true
	} else {
		b.keyUps.Add(1)
		delete(b.keys, key)
	}
	return nil
}
func (b *testBackend) ReleaseAll() error { b.releases.Add(1); return nil }
func (b *testBackend) Close() error      { b.closed.Store(true); return nil }

func (*testBackend) GamepadAvailable() bool { return true }
func (*testBackend) GamepadSlotCount() int  { return input.MaxGamepadSlots }
func (b *testBackend) SetGamepadState(state input.GamepadState) error {
	return b.SetGamepadStateSlot(0, state)
}
func (b *testBackend) SetGamepadStateSlot(slot int, state input.GamepadState) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.states == nil {
		b.states = make(map[int]input.GamepadState)
	}
	b.states[slot] = state
	return nil
}
func (b *testBackend) ResetGamepad() error { return b.ResetGamepadSlot(0) }
func (b *testBackend) ResetGamepadSlot(slot int) error {
	b.resets.Add(1)
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.states, slot)
	return nil
}
func (b *testBackend) DisconnectGamepadSlot(slot int) error {
	b.disconnects.Add(1)
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.states, slot)
	return nil
}
func (b *testBackend) desktopState(key, button string) (bool, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.keys[key], b.buttons[button]
}

func (b *testBackend) state(slot int) (input.GamepadState, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	state, ok := b.states[slot]
	return state, ok
}

type testWS struct {
	conn   net.Conn
	reader *bufio.Reader
}

func dialTestWS(t *testing.T, serverURL, origin string) *testWS {
	t.Helper()
	addr := strings.TrimPrefix(strings.TrimPrefix(serverURL, "http://"), "https://")
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	key := base64.StdEncoding.EncodeToString([]byte("0123456789abcdef"))
	_, err = fmt.Fprintf(conn, "GET /ws HTTP/1.1\r\nHost: %s\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: %s\r\nSec-WebSocket-Version: 13\r\nOrigin: %s\r\n\r\n", addr, key, origin)
	if err != nil {
		conn.Close()
		t.Fatal(err)
	}
	reader := bufio.NewReader(conn)
	resp, err := http.ReadResponse(reader, &http.Request{Method: "GET"})
	if err != nil {
		conn.Close()
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusSwitchingProtocols {
		conn.Close()
		t.Fatalf("upgrade status=%d", resp.StatusCode)
	}
	return &testWS{conn: conn, reader: reader}
}
func (c *testWS) sendJSON(t *testing.T, v any) {
	t.Helper()
	payload, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	mask := []byte{0x11, 0x22, 0x33, 0x44}
	header := []byte{0x81}
	switch n := len(payload); {
	case n < 126:
		header = append(header, 0x80|byte(n))
	case n <= 65535:
		header = append(header, 0x80|126, byte(n>>8), byte(n))
	default:
		t.Fatal("test frame too long")
	}
	header = append(header, mask...)
	for i := range payload {
		payload[i] ^= mask[i&3]
	}
	if _, err = c.conn.Write(append(header, payload...)); err != nil {
		t.Fatal(err)
	}
}
func (c *testWS) readJSON(t *testing.T) map[string]any {
	t.Helper()
	var h [2]byte
	if _, err := io.ReadFull(c.reader, h[:]); err != nil {
		t.Fatal(err)
	}
	if h[0]&0x0f != 1 {
		t.Fatalf("expected text frame, opcode=%d", h[0]&0x0f)
	}
	n := uint64(h[1] & 0x7f)
	if n == 126 {
		var ext [2]byte
		if _, err := io.ReadFull(c.reader, ext[:]); err != nil {
			t.Fatal(err)
		}
		n = uint64(binary.BigEndian.Uint16(ext[:]))
	}
	payload := make([]byte, n)
	if _, err := io.ReadFull(c.reader, payload); err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	if err := json.Unmarshal(payload, &out); err != nil {
		t.Fatal(err)
	}
	return out
}
func (c *testWS) close() { _ = c.conn.Close() }

func TestHandlerServesClient(t *testing.T) {
	backend := &testBackend{}
	server := httptest.NewServer((&Server{PIN: "123456", PINExpires: time.Now().Add(time.Hour), Input: backend, Logger: log.New(io.Discard, "", 0)}).Handler())
	defer server.Close()
	for path, want := range map[string]string{"/healthz": "ok", "/": "GAME CONTROLLER", "/app.js": "WebSocket"} {
		resp, err := http.Get(server.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if resp.StatusCode != 200 || !strings.Contains(string(body), want) {
			t.Fatalf("GET %s: status=%d body missing %q", path, resp.StatusCode, want)
		}
	}
}

func TestWebSocketAuthenticationAndInput(t *testing.T) {
	backend := &testBackend{}
	server := httptest.NewServer((&Server{PIN: "123456", PINExpires: time.Now().Add(time.Hour), Version: "0.11.0", Input: backend, Logger: log.New(io.Discard, "", 0)}).Handler())
	defer server.Close()
	c := dialTestWS(t, server.URL, server.URL)
	c.sendJSON(t, map[string]any{"type": "auth", "pin": "123456"})
	reply := c.readJSON(t)
	if reply["type"] != "auth_ok" {
		t.Fatalf("auth response=%v", reply)
	}
	if reply["server_version"] != "0.11.0" {
		t.Fatalf("server_version=%v, want 0.11.0", reply["server_version"])
	}
	c.sendJSON(t, map[string]any{"type": "mouse_move", "dx": 14, "dy": -3})
	c.sendJSON(t, map[string]any{"type": "gamepad_state", "left_x": 0.5, "buttons": []string{"A"}})
	deadline := time.Now().Add(time.Second)
	for backend.moves.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if backend.moves.Load() != 1 {
		t.Fatalf("mouse event count=%d", backend.moves.Load())
	}
	for {
		if state, ok := backend.state(0); ok && state.LeftX == 0.5 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("gamepad state was not applied")
		}
		time.Sleep(time.Millisecond)
	}
	c.close()
	deadline = time.Now().Add(time.Second)
	for backend.resets.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if backend.resets.Load() == 0 {
		t.Fatal("disconnect did not reset the player's gamepad")
	}
}

func TestWebSocketRejectsWrongPINAndReleasesSlot(t *testing.T) {
	backend := &testBackend{}
	server := httptest.NewServer((&Server{PIN: "123456", PINExpires: time.Now().Add(time.Hour), Input: backend, Logger: log.New(io.Discard, "", 0)}).Handler())
	defer server.Close()

	bad := dialTestWS(t, server.URL, server.URL)
	bad.sendJSON(t, map[string]any{"type": "auth", "pin": "999999"})
	if got := bad.readJSON(t)["type"]; got != "auth_error" {
		t.Fatalf("wrong PIN response=%v", got)
	}
	bad.close()

	good := dialTestWS(t, server.URL, server.URL)
	defer good.close()
	good.sendJSON(t, map[string]any{"type": "auth", "pin": "123456"})
	if got := good.readJSON(t)["type"]; got != "auth_ok" {
		t.Fatalf("valid PIN after a failed attempt response=%v", got)
	}
}

func TestUnauthenticatedSocketDoesNotBlockValidController(t *testing.T) {
	backend := &testBackend{}
	server := httptest.NewServer((&Server{PIN: "123456", PINExpires: time.Now().Add(time.Hour), Input: backend, Logger: log.New(io.Discard, "", 0)}).Handler())
	defer server.Close()

	// Keep this first WebSocket open but do not send an auth frame.
	unauthenticated := dialTestWS(t, server.URL, server.URL)
	defer unauthenticated.close()

	valid := dialTestWS(t, server.URL, server.URL)
	defer valid.close()
	valid.sendJSON(t, map[string]any{"type": "auth", "pin": "123456"})
	if got := valid.readJSON(t)["type"]; got != "auth_ok" {
		t.Fatalf("valid controller was blocked by unauthenticated socket: %v", got)
	}
}

func TestControllersReceiveDistinctPlayerSlots(t *testing.T) {
	backend := &testBackend{}
	server := httptest.NewServer((&Server{PIN: "123456", PINExpires: time.Now().Add(time.Hour), Input: backend, Logger: log.New(io.Discard, "", 0)}).Handler())
	defer server.Close()

	first := dialTestWS(t, server.URL, server.URL)
	defer first.close()
	first.sendJSON(t, map[string]any{"type": "auth", "pin": "123456"})
	firstReply := first.readJSON(t)
	if firstReply["type"] != "auth_ok" || firstReply["player"] != float64(1) || firstReply["max_controllers"] != float64(input.MaxGamepadSlots) {
		t.Fatalf("first auth response=%v", firstReply)
	}

	second := dialTestWS(t, server.URL, server.URL)
	defer second.close()
	second.sendJSON(t, map[string]any{"type": "auth", "pin": "123456"})
	secondReply := second.readJSON(t)
	if secondReply["type"] != "auth_ok" || secondReply["player"] != float64(2) || secondReply["player_index"] != float64(1) {
		t.Fatalf("second auth response=%v", secondReply)
	}

	// Player 2's state must go to slot 1, leaving player 1's pad untouched.
	second.sendJSON(t, map[string]any{"type": "gamepad_state", "left_x": 0.75, "buttons": []string{"A"}})
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if state, ok := backend.state(1); ok && state.LeftX == 0.75 {
			if _, firstTouched := backend.state(0); firstTouched {
				t.Fatal("player 2 input was also applied to player 1's gamepad")
			}
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("player 2 gamepad state was not applied to slot 1")
}

func TestControllerBusyOnlyWhenAllPlayerSlotsAreUsed(t *testing.T) {
	backend := &testBackend{}
	server := httptest.NewServer((&Server{PIN: "123456", PINExpires: time.Now().Add(time.Hour), Input: backend, Logger: log.New(io.Discard, "", 0)}).Handler())
	defer server.Close()

	controllers := make([]*testWS, 0, input.MaxGamepadSlots)
	for i := 0; i < input.MaxGamepadSlots; i++ {
		c := dialTestWS(t, server.URL, server.URL)
		controllers = append(controllers, c)
		c.sendJSON(t, map[string]any{"type": "auth", "pin": "123456"})
		if got := c.readJSON(t)["type"]; got != "auth_ok" {
			t.Fatalf("player %d auth response=%v", i+1, got)
		}
	}
	defer func() {
		for _, c := range controllers {
			c.close()
		}
	}()

	extra := dialTestWS(t, server.URL, server.URL)
	defer extra.close()
	extra.sendJSON(t, map[string]any{"type": "auth", "pin": "123456"})
	busy := extra.readJSON(t)
	if busy["type"] != "controller_busy" || busy["max_controllers"] != float64(input.MaxGamepadSlots) {
		t.Fatalf("extra controller response=%v, want controller_busy", busy)
	}
}

func TestDisconnectOnlyReleasesThatPlayersGamepad(t *testing.T) {
	backend := &testBackend{}
	server := httptest.NewServer((&Server{PIN: "123456", PINExpires: time.Now().Add(time.Hour), Input: backend, Logger: log.New(io.Discard, "", 0)}).Handler())
	defer server.Close()

	first := dialTestWS(t, server.URL, server.URL)
	defer first.close()
	first.sendJSON(t, map[string]any{"type": "auth", "pin": "123456"})
	if got := first.readJSON(t)["type"]; got != "auth_ok" {
		t.Fatalf("first auth response=%v", got)
	}
	second := dialTestWS(t, server.URL, server.URL)
	second.sendJSON(t, map[string]any{"type": "auth", "pin": "123456"})
	if got := second.readJSON(t)["type"]; got != "auth_ok" {
		t.Fatalf("second auth response=%v", got)
	}

	first.sendJSON(t, map[string]any{"type": "gamepad_state", "left_x": 0.25})
	second.sendJSON(t, map[string]any{"type": "gamepad_state", "left_x": 0.75})
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		firstState, firstOK := backend.state(0)
		secondState, secondOK := backend.state(1)
		if firstOK && secondOK && firstState.LeftX == 0.25 && secondState.LeftX == 0.75 {
			break
		}
		time.Sleep(time.Millisecond)
	}
	second.close()

	deadline = time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if _, ok := backend.state(1); !ok {
			if state, ok := backend.state(0); ok && state.LeftX == 0.25 {
				return
			}
			t.Fatal("disconnecting player 2 also reset player 1's gamepad")
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("player 2 gamepad was not reset on disconnect")
}

func TestDisconnectFreesPlayerSlotForAnotherController(t *testing.T) {
	backend := &testBackend{}
	server := httptest.NewServer((&Server{PIN: "123456", PINExpires: time.Now().Add(time.Hour), Input: backend, Logger: log.New(io.Discard, "", 0)}).Handler())
	defer server.Close()

	first := dialTestWS(t, server.URL, server.URL)
	first.sendJSON(t, map[string]any{"type": "auth", "pin": "123456"})
	if got := first.readJSON(t)["type"]; got != "auth_ok" {
		t.Fatalf("first auth response=%v", got)
	}
	second := dialTestWS(t, server.URL, server.URL)
	defer second.close()
	second.sendJSON(t, map[string]any{"type": "auth", "pin": "123456"})
	if reply := second.readJSON(t); reply["player"] != float64(2) {
		t.Fatalf("second auth response=%v", reply)
	}

	first.close()
	deadline := time.Now().Add(time.Second)
	for backend.resets.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}

	replacement := dialTestWS(t, server.URL, server.URL)
	defer replacement.close()
	replacement.sendJSON(t, map[string]any{"type": "auth", "pin": "123456"})
	if reply := replacement.readJSON(t); reply["type"] != "auth_ok" || reply["player"] != float64(1) {
		t.Fatalf("replacement auth response=%v, want freed player 1 slot", reply)
	}
}

func TestWebSocketRejectsWrongOrigin(t *testing.T) {
	backend := &testBackend{}
	server := httptest.NewServer((&Server{PIN: "123456", PINExpires: time.Now().Add(time.Hour), Input: backend, Logger: log.New(io.Discard, "", 0)}).Handler())
	defer server.Close()
	addr := strings.TrimPrefix(server.URL, "http://")
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	key := base64.StdEncoding.EncodeToString([]byte("0123456789abcdef"))
	_, err = fmt.Fprintf(conn, "GET /ws HTTP/1.1\r\nHost: %s\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: %s\r\nSec-WebSocket-Version: 13\r\nOrigin: http://attacker.invalid\r\n\r\n", addr, key)
	if err != nil {
		t.Fatal(err)
	}
	line, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(line, "403") {
		t.Fatalf("expected 403, got %q", line)
	}
}

func TestWebSocketEnforcesPINRateLimit(t *testing.T) {
	backend := &testBackend{}
	server := httptest.NewServer((&Server{PIN: "123456", PINExpires: time.Now().Add(time.Hour), Input: backend, Logger: log.New(io.Discard, "", 0)}).Handler())
	defer server.Close()

	for attempt := 1; attempt <= maxAttemptsIP; attempt++ {
		c := dialTestWS(t, server.URL, server.URL)
		c.sendJSON(t, map[string]any{"type": "auth", "pin": "999999"})
		if got := c.readJSON(t)["type"]; got != "auth_error" {
			t.Fatalf("attempt %d response=%v, want auth_error", attempt, got)
		}
		c.close()
	}

	limited := dialTestWS(t, server.URL, server.URL)
	limited.sendJSON(t, map[string]any{"type": "auth", "pin": "999999"})
	if got := limited.readJSON(t)["type"]; got != "rate_limited" {
		t.Fatalf("sixth attempt response=%v, want rate_limited", got)
	}
	limited.close()

	// A correct PIN is not blocked by the failed-attempt limiter.
	good := dialTestWS(t, server.URL, server.URL)
	defer good.close()
	good.sendJSON(t, map[string]any{"type": "auth", "pin": "123456"})
	if got := good.readJSON(t)["type"]; got != "auth_ok" {
		t.Fatalf("valid PIN after rate limit response=%v, want auth_ok", got)
	}
}

func TestWebSocketKeepaliveAndIdleRelease(t *testing.T) {
	backend := &testBackend{}
	app := &Server{
		PIN: "123456", PINExpires: time.Now().Add(time.Hour), Input: backend,
		Logger: log.New(io.Discard, "", 0), IdleTimeout: 250 * time.Millisecond,
	}
	server := httptest.NewServer(app.Handler())
	defer server.Close()

	controller := dialTestWS(t, server.URL, server.URL)
	controller.sendJSON(t, map[string]any{"type": "auth", "pin": "123456"})
	if got := controller.readJSON(t)["type"]; got != "auth_ok" {
		t.Fatalf("auth response=%v", got)
	}
	if got := controller.readJSON(t)["type"]; got != "capabilities" {
		t.Fatalf("capabilities response=%v", got)
	}
	controller.sendJSON(t, map[string]any{"type": "gamepad_state", "left_x": 0.5, "buttons": []string{"A"}})
	deadline := time.Now().Add(time.Second)
	for {
		if state, ok := backend.state(0); ok && state.LeftX == 0.5 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("gamepad state was not applied before idle timeout")
		}
		time.Sleep(time.Millisecond)
	}
	controller.sendJSON(t, map[string]any{"type": "keepalive"})
	if got := controller.readJSON(t)["type"]; got != "keepalive_ack" {
		t.Fatalf("keepalive response=%v", got)
	}

	deadline = time.Now().Add(time.Second)
	for backend.resets.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if backend.resets.Load() == 0 {
		t.Fatal("idle controller connection did not time out and reset its gamepad")
	}

	// The connection timeout must release the player slot.
	next := dialTestWS(t, server.URL, server.URL)
	defer next.close()
	next.sendJSON(t, map[string]any{"type": "auth", "pin": "123456"})
	if got := next.readJSON(t)["type"]; got != "auth_ok" {
		t.Fatalf("new controller after idle timeout got %v", got)
	}
}

func TestShutdownClosesHijackedWebSocketBeforeBackend(t *testing.T) {
	backend := &testBackend{}
	app := &Server{PIN: "123456", PINExpires: time.Now().Add(time.Hour), Input: backend, Logger: log.New(io.Discard, "", 0)}
	server := httptest.NewServer(app.Handler())
	controller := dialTestWS(t, server.URL, server.URL)
	controller.sendJSON(t, map[string]any{"type": "auth", "pin": "123456"})
	if got := controller.readJSON(t)["type"]; got != "auth_ok" {
		t.Fatalf("auth response=%v", got)
	}
	if got := controller.readJSON(t)["type"]; got != "capabilities" {
		t.Fatalf("capabilities response=%v", got)
	}
	controller.sendJSON(t, map[string]any{"type": "gamepad_state", "left_x": 0.5, "buttons": []string{"A"}})
	deadline := time.Now().Add(time.Second)
	for {
		if state, ok := backend.state(0); ok && state.LeftX == 0.5 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("gamepad state was not applied before shutdown")
		}
		time.Sleep(time.Millisecond)
	}

	shutdownDone := make(chan error, 1)
	go func() { shutdownDone <- app.Shutdown() }()

	_ = controller.conn.SetReadDeadline(time.Now().Add(time.Second))
	if _, err := controller.reader.ReadByte(); err == nil {
		t.Fatal("active WebSocket remained open after application shutdown")
	}
	select {
	case err := <-shutdownDone:
		if err != nil {
			t.Fatalf("shutdown: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("shutdown did not wait for WebSocket handler to exit")
	}
	if !backend.closed.Load() {
		t.Fatal("input backend was not closed after WebSocket handler exited")
	}
	if backend.resets.Load() == 0 {
		t.Fatal("active gamepad was not reset before backend close")
	}
	server.Close()
}

func TestWebSocketConnectionLimit(t *testing.T) {
	app := &Server{}
	connections := make([]*wsConn, 0, maxWebSocketConnections)
	for i := 0; i < maxWebSocketConnections; i++ {
		c := &wsConn{}
		if !app.registerWebSocket(c) {
			t.Fatalf("connection %d unexpectedly rejected", i+1)
		}
		connections = append(connections, c)
	}
	if app.registerWebSocket(&wsConn{}) {
		t.Fatal("connection beyond the configured limit was accepted")
	}
	for _, c := range connections {
		app.unregisterWebSocket(c)
	}
}

func TestTrustedDeviceCanReconnectAfterPINChanges(t *testing.T) {
	backend := &testBackend{}
	store, err := OpenTrustStore(t.TempDir() + "/trusted.json")
	if err != nil {
		t.Fatal(err)
	}
	app := &Server{PIN: "123456", PINExpires: time.Now().Add(time.Hour), TrustStore: store, Input: backend, Logger: log.New(io.Discard, "", 0)}
	server := httptest.NewServer(app.Handler())
	defer server.Close()

	paired := dialTestWS(t, server.URL, server.URL)
	paired.sendJSON(t, map[string]any{"type": "auth", "pin": "123456", "remember_device": true, "device_name": "Test phone"})
	pairReply := paired.readJSON(t)
	paired.close()
	if pairReply["type"] != "auth_ok" {
		t.Fatalf("pair response=%v", pairReply)
	}
	token, ok := pairReply["device_token"].(string)
	if !ok || len(token) != 64 {
		t.Fatalf("expected 64-character device token, got %v", pairReply["device_token"])
	}
	if pairReply["server_id"] != store.ServerID() {
		t.Fatalf("server ID mismatch: %v", pairReply["server_id"])
	}

	app.pinMu.Lock()
	app.PIN = "654321"
	app.PINExpires = time.Now().Add(time.Hour)
	app.pinMu.Unlock()

	reconnected := dialTestWS(t, server.URL, server.URL)
	defer reconnected.close()
	reconnected.sendJSON(t, map[string]any{"type": "auth_device", "device_token": token})
	if reply := reconnected.readJSON(t); reply["type"] != "auth_ok" {
		t.Fatalf("trusted reconnect response=%v", reply)
	}
}

func TestNativeAndroidAssetOriginIsAllowed(t *testing.T) {
	backend := &testBackend{}
	store, err := OpenTrustStore(t.TempDir() + "/trusted.json")
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer((&Server{PIN: "123456", PINExpires: time.Now().Add(time.Hour), TrustStore: store, Input: backend, Logger: log.New(io.Discard, "", 0)}).Handler())
	defer server.Close()
	c := dialTestWS(t, server.URL, "https://touchbridge.appassets.local")
	defer c.close()
	c.sendJSON(t, map[string]any{"type": "auth", "pin": "123456"})
	if reply := c.readJSON(t); reply["type"] != "auth_ok" {
		t.Fatalf("native Android origin was rejected: %v", reply)
	}
}

func TestDisconnectUnplugsGamepadEvenAfterReleaseAll(t *testing.T) {
	backend := &testBackend{}
	app := &Server{PIN: "123456", PINExpires: time.Now().Add(time.Hour), Input: backend, Logger: log.New(io.Discard, "", 0)}
	server := httptest.NewServer(app.Handler())
	defer server.Close()

	c := dialTestWS(t, server.URL, server.URL)
	c.sendJSON(t, map[string]any{"type": "auth", "pin": "123456"})
	if reply := c.readJSON(t); reply["type"] != "auth_ok" {
		t.Fatalf("auth reply=%v", reply)
	}
	_ = c.readJSON(t) // capabilities

	c.sendJSON(t, map[string]any{"type": "gamepad_state", "left_x": 0.5, "buttons": []string{"A"}})
	c.sendJSON(t, map[string]any{"type": "release_all"})
	c.close()

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && backend.disconnects.Load() == 0 {
		time.Sleep(10 * time.Millisecond)
	}
	if got := backend.disconnects.Load(); got != 1 {
		t.Fatalf("DisconnectGamepadSlot calls = %d, want 1", got)
	}
}
