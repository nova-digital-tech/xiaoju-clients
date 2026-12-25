package conn

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/platform"
	"github.com/nova-digital-tech/xiaoju-clients/platform/mock"
)

var start = time.UnixMilli(1797000000000)

// harness runs the module the way the core does: socket callbacks wait in a
// queue until flush. The fake clock fires timers directly on the test goroutine.
type harness struct {
	t      *testing.T
	q      []func()
	clock  *mock.Clock
	server *mock.Server
	c      *Conn
	// serverAhead is how far the fake server's clock is ahead of the client's.
	serverAhead time.Duration
	// silent makes the server stop answering pings.
	silent bool
	// failSends is the number of next sends that fail without closing.
	failSends int
	readies   int
	stops     []Stop
	pushes    []string
}

func newHarness(t *testing.T) *harness {
	h := &harness{t: t, clock: mock.NewClock(start), server: mock.NewServer(), serverAhead: 5 * time.Second}
	h.server.OnSend = func(sc *mock.ServerConn, data []byte) {
		var m map[string]any
		json.Unmarshal(data, &m)
		now := h.clock.Now().Add(h.serverAhead).UnixMilli()
		switch m["type"] {
		case "hello":
			sc.Push(mustJSON(map[string]any{"type": "hello-ok", "re": m["id"], "v": 1, "now": now,
				"account": map[string]any{"id": "a_1"}, "resume": "none"}))
		case "ping":
			if !h.silent {
				sc.Push(mustJSON(map[string]any{"type": "pong", "re": m["id"], "now": now}))
			}
		}
	}
	h.c = New(Config{
		URL:    "wss://example.test/ws",
		Clock:  h.clock,
		Socket: queuedSocket{h},
		App:    mock.App{},
		Token:  func() string { return "tok" },
		Post:   h.post,
		Events: Events{
			Ready:   func(protocol.HelloOK) { h.readies++ },
			Push:    func(typ string, _ []byte) { h.pushes = append(h.pushes, typ) },
			Stopped: func(s Stop) { h.stops = append(h.stops, s) },
		},
	})
	return h
}

func mustJSON(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}

func (h *harness) post(f func()) bool { h.q = append(h.q, f); return true }

func (h *harness) flush() {
	for len(h.q) > 0 {
		f := h.q[0]
		h.q = h.q[1:]
		f()
	}
}

// advance moves the clock in 100 ms steps, handling the queue after each.
func (h *harness) advance(d time.Duration) {
	for ; d > 0; d -= 100 * time.Millisecond {
		h.clock.Advance(min(d, 100*time.Millisecond))
		h.flush()
	}
}

type queuedSocket struct{ h *harness }

// failingConn fails sends while the harness has failSends left.
type failingConn struct {
	platform.Conn
	h *harness
}

func (c failingConn) Send(data []byte) error {
	if c.h.failSends > 0 {
		c.h.failSends--
		return errors.New("write failed")
	}
	return c.Conn.Send(data)
}

func (s queuedSocket) Open(url string, ev platform.SocketEvents) platform.Conn {
	return failingConn{h: s.h, Conn: s.h.server.Open(url, platform.SocketEvents{
		Opened:  func() { s.h.post(ev.Opened) },
		Message: func(d []byte) { s.h.post(func() { ev.Message(d) }) },
		Closed:  func(code int) { s.h.post(func() { ev.Closed(code) }) },
	})}
}

func (h *harness) startReady() {
	h.c.Start()
	h.flush()
	if h.c.State() != Ready {
		h.t.Fatalf("state = %v, want Ready", h.c.State())
	}
}

func TestHandshake(t *testing.T) {
	h := newHarness(t)
	h.startReady()
	sent := h.server.Last().Sent()
	var hello protocol.Hello
	json.Unmarshal(sent[0], &hello)
	want := protocol.Hello{Head: protocol.Head{Type: "hello", ID: "c1"}, V: 1, Token: "tok",
		App: protocol.HelloApp{Platform: "test", Version: "0.0.0-test"}, Core: "test"}
	if hello != want {
		t.Fatalf("hello = %+v, want %+v", hello, want)
	}
	if h.readies != 1 {
		t.Fatalf("Ready called %d times", h.readies)
	}
	if got := h.c.ServerNow().Sub(h.clock.Now()); got != h.serverAhead {
		t.Fatalf("server offset = %v, want %v", got, h.serverAhead)
	}
}

func TestHeartbeatKeepsTimeAndConnection(t *testing.T) {
	h := newHarness(t)
	h.startReady()
	h.serverAhead = 7 * time.Second
	h.advance(PingInterval)
	pings := 0
	for _, m := range h.server.Last().Sent() {
		if strings.Contains(string(m), `"ping"`) {
			pings++
		}
	}
	if pings != 1 || len(h.server.Conns()) != 1 {
		t.Fatalf("pings = %d, conns = %d", pings, len(h.server.Conns()))
	}
	if got := h.c.ServerNow().Sub(h.clock.Now()); got != 7*time.Second {
		t.Fatalf("offset after pong = %v", got)
	}
	h.advance(5 * time.Minute)
	if len(h.server.Conns()) != 1 || h.c.State() != Ready {
		t.Fatal("a healthy connection was replaced")
	}
}

func TestHeartbeatTimeoutReconnects(t *testing.T) {
	h := newHarness(t)
	h.startReady()
	h.silent = true
	h.advance(PingInterval + RequestTimeout - 100*time.Millisecond)
	if len(h.server.Conns()) != 1 {
		t.Fatal("reconnected before the pong was due")
	}
	h.advance(100 * time.Millisecond)
	if !h.server.Conns()[0].Closed() || h.c.State() != Waiting {
		t.Fatalf("after a missing pong: closed=%v state=%v", h.server.Conns()[0].Closed(), h.c.State())
	}
	h.silent = false
	h.advance(RetryFirst)
	if len(h.server.Conns()) != 2 || h.c.State() != Ready || h.readies != 2 {
		t.Fatalf("conns=%d state=%v readies=%d", len(h.server.Conns()), h.c.State(), h.readies)
	}
}

func TestCloseCodes(t *testing.T) {
	for _, tc := range []struct {
		name      string
		end       func(*mock.ServerConn)
		reconnect bool
	}{
		{"4001", func(c *mock.ServerConn) { c.CloseWith(4001) }, true},
		{"4004", func(c *mock.ServerConn) { c.CloseWith(4004) }, true},
		{"drop", func(c *mock.ServerConn) { c.Drop() }, true},
		{"4002", func(c *mock.ServerConn) { c.CloseWith(4002) }, false},
		{"4003", func(c *mock.ServerConn) { c.CloseWith(4003) }, false},
		{"4005", func(c *mock.ServerConn) { c.CloseWith(4005) }, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t)
			h.startReady()
			tc.end(h.server.Last())
			h.flush()
			h.advance(10 * time.Minute)
			if got := len(h.server.Conns()) == 2; got != tc.reconnect {
				t.Fatalf("reconnected = %v (conns %d), want %v", got, len(h.server.Conns()), tc.reconnect)
			}
			if tc.reconnect {
				if h.c.State() != Ready || len(h.stops) != 0 {
					t.Fatalf("state=%v stops=%v", h.c.State(), h.stops)
				}
				return
			}
			code := map[string]int{"4002": 4002, "4003": 4003, "4005": 4005}[tc.name]
			if h.c.State() != Stopped || len(h.stops) != 1 || h.stops[0] != (Stop{CloseCode: code}) {
				t.Fatalf("state=%v stops=%v", h.c.State(), h.stops)
			}
		})
	}
}

func TestBackoff(t *testing.T) {
	h := newHarness(t)
	h.server.FailOpens = 7
	h.c.Start()
	h.flush()
	var opensAt []time.Duration
	seen := 1
	for range 200 * 10 {
		h.advance(100 * time.Millisecond)
		if n := len(h.server.Conns()); n > seen {
			seen = n
			opensAt = append(opensAt, h.clock.Now().Sub(start))
		}
	}
	want := []time.Duration{1, 3, 7, 15, 31, 61, 91} // waits 1, 2, 4, 8, 16, 30, 30 s
	for i := range want {
		want[i] *= time.Second
	}
	if len(opensAt) != len(want) {
		t.Fatalf("opens at %v, want %v", opensAt, want)
	}
	for i := range want {
		if opensAt[i] != want[i] {
			t.Fatalf("opens at %v, want %v", opensAt, want)
		}
	}
	if h.c.State() != Ready {
		t.Fatalf("state = %v", h.c.State())
	}
	// A success resets the back-off.
	h.server.Last().Drop()
	h.flush()
	h.advance(RetryFirst)
	if h.c.State() != Ready {
		t.Fatalf("after a drop the wait was not reset: state %v", h.c.State())
	}
}

func TestUnsupportedVersionStops(t *testing.T) {
	h := newHarness(t)
	h.server.OnSend = func(sc *mock.ServerConn, data []byte) {
		var m map[string]any
		json.Unmarshal(data, &m)
		sc.Push(mustJSON(map[string]any{"type": "error", "re": m["id"], "code": "unsupported-version", "params": map[string]any{}, "message": "x"}))
	}
	h.c.Start()
	h.flush()
	h.advance(time.Minute)
	if h.c.State() != Stopped || len(h.stops) != 1 || h.stops[0] != (Stop{Code: "unsupported-version"}) || len(h.server.Conns()) != 1 {
		t.Fatalf("state=%v stops=%v conns=%d", h.c.State(), h.stops, len(h.server.Conns()))
	}
}

func TestHelloWithoutReplyReconnects(t *testing.T) {
	h := newHarness(t)
	h.server.OnSend = nil
	h.c.Start()
	h.flush()
	h.advance(RequestTimeout)
	if h.c.State() != Waiting || !h.server.Last().Closed() {
		t.Fatalf("state=%v", h.c.State())
	}
}

func TestRequests(t *testing.T) {
	h := newHarness(t)

	var err0 error
	h.c.Request(&protocol.Head{Type: protocol.TypeGetGame}, func(_ []byte, err error) { err0 = err })
	if !errors.Is(err0, ErrNotConnected) {
		t.Fatalf("before the handshake: %v", err0)
	}

	h.startReady()
	conn := h.server.Last()
	type result struct {
		reply string
		err   error
	}
	var got []result
	record := func(b []byte, err error) { got = append(got, result{string(b), err}) }

	h.c.Request(&protocol.MoveRequest{Head: protocol.Head{Type: protocol.TypeMove}, Move: "h2e2"}, record) // c2: answered
	h.c.Request(&protocol.Head{Type: protocol.TypeResign}, record)                                         // c3: error
	h.c.Request(&protocol.Head{Type: protocol.TypeGetGame}, record)                                        // c4: no reply
	h.flush()
	conn.Push([]byte(`{"type":"error","re":"c3","code":"not-in-game","params":{},"message":"no game"}`))
	conn.Push([]byte(`{"type":"move","re":"c2","seq":1}`))
	conn.Push([]byte(`{"type":"presence","side":"black","online":false,"forfeitAt":1}`))
	h.flush()
	h.advance(RequestTimeout)
	conn.Push([]byte(`{"type":"game","re":"c4"}`)) // too late: ignored
	h.flush()

	if len(got) != 3 {
		t.Fatalf("got %d results: %v", len(got), got)
	}
	var e *protocol.Error
	if !errors.As(got[0].err, &e) || e.Code != "not-in-game" {
		t.Errorf("error reply: %v", got[0])
	}
	if got[1].err != nil || got[1].reply != `{"type":"move","re":"c2","seq":1}` {
		t.Errorf("reply: %v", got[1])
	}
	if !errors.Is(got[2].err, ErrTimeout) {
		t.Errorf("no reply: %v", got[2])
	}
	if len(h.pushes) != 1 || h.pushes[0] != "presence" {
		t.Errorf("pushes = %v", h.pushes)
	}

	// A drop fails what is still waiting.
	var lost error
	h.c.Request(&protocol.Head{Type: protocol.TypeGetGame}, func(_ []byte, err error) { lost = err })
	conn.Drop()
	h.flush()
	if !errors.Is(lost, ErrDisconnected) {
		t.Errorf("after a drop: %v", lost)
	}
}

func TestHTTP(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" || r.Header.Get("X-App") != "test/0.0.0-test" {
			w.WriteHeader(400)
			io.WriteString(w, `{"code":"bad-request","params":{},"message":"headers"}`)
			return
		}
		switch r.URL.Path {
		case "/v1/app/version", "/v1/records":
			io.WriteString(w, `{"query":`+strconv.Quote(r.URL.RawQuery)+`}`)
		case "/v1/echo":
			body, _ := io.ReadAll(r.Body)
			w.Write(body)
		case "/v1/broken":
			w.WriteHeader(502)
		default:
			w.WriteHeader(404)
			io.WriteString(w, `{"code":"not-found","params":{},"message":"no such path"}`)
		}
	}))
	defer srv.Close()

	h := newHarness(t)
	h.c.cfg.URL = "ws" + strings.TrimPrefix(srv.URL, "http") + "/ws"
	posted := make(chan func(), 1)
	h.c.cfg.Post = func(f func()) bool { posted <- f; return true }
	call := func(path string, query url.Values, in, out any) error {
		var got error
		h.c.Do("POST", path, query, in, out, func(err error) { got = err })
		(<-posted)()
		return got
	}

	var out struct{ Name string }
	if err := call("/v1/echo", nil, map[string]string{"name": "松风"}, &out); err != nil || out.Name != "松风" {
		t.Errorf("echo: %v %+v", err, out)
	}
	var e *protocol.Error
	if err := call("/v1/missing", nil, nil, nil); !errors.As(err, &e) || e.Code != "not-found" {
		t.Errorf("error body: %v", err)
	}
	if err := call("/v1/broken", nil, nil, nil); err == nil || errors.As(err, &e) {
		t.Errorf("no error body: %v", err)
	}
	for _, tc := range []struct {
		path  string
		query url.Values
		want  string
	}{
		{"/v1/app/version", url.Values{"platform": {"android"}}, "platform=android"},
		{"/v1/records", url.Values{"limit": {"20"}, "cursor": {"r_9/x"}}, "cursor=r_9%2Fx&limit=20"},
	} {
		var q struct{ Query string }
		if err := call(tc.path, tc.query, nil, &q); err != nil || q.Query != tc.want {
			t.Errorf("%s: query %q, err %v; want %q", tc.path, q.Query, err, tc.want)
		}
	}
}

// holdHello makes the server never answer hello.
func (h *harness) holdHello() {
	h.server.OnSend = nil
	h.c.Start()
	h.flush()
}

func TestEndDuringHelloDoesNotReopen(t *testing.T) {
	for _, code := range []int{4002, 4003, 4005} {
		h := newHarness(t)
		h.holdHello()
		h.server.Last().CloseWith(code)
		h.flush()
		h.advance(5 * time.Minute)
		if len(h.server.Conns()) != 1 || h.c.State() != Stopped || len(h.stops) != 1 || h.stops[0] != (Stop{CloseCode: code}) {
			t.Errorf("%d during hello: conns=%d state=%v stops=%v", code, len(h.server.Conns()), h.c.State(), h.stops)
		}
	}
	h := newHarness(t)
	h.holdHello()
	h.c.Close()
	h.flush()
	h.advance(5 * time.Minute)
	if len(h.server.Conns()) != 1 || h.c.State() != Idle || len(h.stops) != 0 {
		t.Errorf("Close during hello: conns=%d state=%v stops=%v", len(h.server.Conns()), h.c.State(), h.stops)
	}
}

// TestRepliesOfOtherTypesAreIgnored: a frame with the right re but an unknown
// type, or not the type the request waits for, does not complete it.
func TestRepliesOfOtherTypesAreIgnored(t *testing.T) {
	h := newHarness(t)
	h.holdHello()
	sc := h.server.Last()
	sc.Push([]byte(`{"type":"hello-later","re":"c1","now":1}`))
	sc.Push([]byte(`{"type":"room","re":"c1"}`))
	sc.Push([]byte(`{"type":"brand-new-push"}`))
	h.flush()
	if h.c.State() != Connecting || len(h.pushes) != 0 {
		t.Fatalf("after other frames: state=%v pushes=%v", h.c.State(), h.pushes)
	}
	now := h.clock.Now().Add(h.serverAhead).UnixMilli()
	sc.Push(fmt.Appendf(nil, `{"type":"hello-ok","re":"c1","v":1,"now":%d,"account":{"id":"a_1"},"resume":"none"}`, now))
	h.flush()
	if h.c.State() != Ready || h.c.ServerNow().Sub(h.clock.Now()) != h.serverAhead {
		t.Fatalf("after hello-ok: state=%v offset=%v", h.c.State(), h.c.ServerNow().Sub(h.clock.Now()))
	}

	// The ping is c2: an unknown reply to it neither counts as the pong nor
	// moves the clock offset, so the pong is missed.
	h.advance(PingInterval)
	sc.Push([]byte(`{"type":"pong-v2","re":"c2","now":1}`))
	h.flush()
	if h.c.ServerNow().Sub(h.clock.Now()) != h.serverAhead {
		t.Fatal("an unknown reply moved the clock offset")
	}
	h.advance(RequestTimeout)
	if h.c.State() != Waiting || !sc.Closed() {
		t.Fatalf("pong never came: state=%v", h.c.State())
	}

	// Only unknown replies to hello: it times out and reconnects.
	h = newHarness(t)
	h.server.OnSend = func(sc *mock.ServerConn, data []byte) {
		sc.Push([]byte(`{"type":"hello-later","re":"c1"}`))
	}
	h.c.Start()
	h.flush()
	h.advance(RequestTimeout)
	if h.c.State() != Waiting || h.readies != 0 {
		t.Fatalf("hello answered only by an unknown type: state=%v readies=%d", h.c.State(), h.readies)
	}
}

// TestFailedHelloWriteReconnects: a hello whose write fails, with no close
// from the adapter, times out and the next connection completes.
func TestFailedHelloWriteReconnects(t *testing.T) {
	h := newHarness(t)
	h.failSends = 1
	h.c.Start()
	h.flush()
	if h.c.State() != Connecting {
		t.Fatalf("state = %v", h.c.State())
	}
	h.advance(RequestTimeout + RetryFirst)
	if len(h.server.Conns()) != 2 || h.c.State() != Ready || h.readies != 1 || !h.server.Conns()[0].Closed() {
		t.Fatalf("conns=%d state=%v readies=%d", len(h.server.Conns()), h.c.State(), h.readies)
	}
}

// TestFailedHelloWriteThenTerminalClose: a terminal close after the failed
// write still wins: one notification, no new socket.
func TestFailedHelloWriteThenTerminalClose(t *testing.T) {
	for _, code := range []int{4002, 4003, 4005} {
		h := newHarness(t)
		h.failSends = 1
		h.c.Start()
		h.flush()
		h.server.Last().CloseWith(code)
		h.flush()
		h.advance(5 * time.Minute)
		if len(h.server.Conns()) != 1 || len(h.stops) != 1 || h.stops[0] != (Stop{CloseCode: code}) {
			t.Errorf("%d: conns=%d stops=%v", code, len(h.server.Conns()), h.stops)
		}
	}
}

// TestFailedRequestWriteFailsAtOnce: a caller's request reports the write error.
func TestFailedRequestWriteFailsAtOnce(t *testing.T) {
	h := newHarness(t)
	h.startReady()
	h.failSends = 1
	var got error
	h.c.Request(&protocol.Head{Type: protocol.TypeGetGame}, func(_ []byte, err error) { got = err })
	if got == nil || errors.Is(got, ErrTimeout) {
		t.Fatalf("err = %v", got)
	}
}

// A request whose completion on a disconnect makes another request must see
// the connection as down: the follow-up fails with ErrNotConnected, or with
// 4002 when the account connected elsewhere, nothing panics and no request is left waiting.
func TestRequestFromDisconnectCallback(t *testing.T) {
	for _, tc := range []struct {
		name  string
		cut   func(h *harness)
		state State
	}{
		{"close", func(h *harness) { h.c.Close() }, Idle},
		{"drop", func(h *harness) { h.server.Last().Drop(); h.flush() }, Waiting},
		{"terminal close", func(h *harness) { h.server.Last().CloseWith(protocol.CloseReplaced); h.flush() }, Stopped},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t)
			h.startReady()
			var first, follow error
			h.c.Request(&protocol.Head{Type: protocol.TypeGetGame}, func(_ []byte, err error) {
				first = err
				h.c.Request(&protocol.Head{Type: protocol.TypeGetGame}, func(_ []byte, err error) { follow = err })
			})
			tc.cut(h)
			if !errors.Is(first, ErrDisconnected) || !errors.Is(follow, ErrNotConnected) && (tc.state != Stopped || protocol.CodeOf(follow) != "4002") {
				t.Fatalf("first = %v, follow-up = %v", first, follow)
			}
			if h.c.State() != tc.state || len(h.c.pending) != 0 {
				t.Fatalf("state = %v, pending = %d", h.c.State(), len(h.c.pending))
			}
		})
	}
}

// A callback that restarts the connection during Close keeps its new connection.
func TestStartFromCloseCallback(t *testing.T) {
	h := newHarness(t)
	h.startReady()
	h.c.Request(&protocol.Head{Type: protocol.TypeGetGame}, func([]byte, error) { h.c.Start() })
	h.c.Close()
	h.flush()
	if h.c.State() != Ready || len(h.server.Conns()) != 2 {
		t.Fatalf("state = %v, conns = %d", h.c.State(), len(h.server.Conns()))
	}
}

// A callback that closes the connection during a drop is not overridden by a reconnect.
func TestCloseFromDropCallback(t *testing.T) {
	h := newHarness(t)
	h.startReady()
	h.c.Request(&protocol.Head{Type: protocol.TypeGetGame}, func([]byte, error) { h.c.Close() })
	h.server.Last().Drop()
	h.flush()
	h.advance(RetryMax)
	if h.c.State() != Idle || len(h.server.Conns()) != 1 {
		t.Fatalf("state = %v, conns = %d", h.c.State(), len(h.server.Conns()))
	}
}

// After Shutdown, a callback's Start is ignored.
func TestStartFromShutdownCallback(t *testing.T) {
	h := newHarness(t)
	h.startReady()
	h.c.Request(&protocol.Head{Type: protocol.TypeGetGame}, func([]byte, error) { h.c.Start() })
	h.c.Shutdown()
	h.c.Start()
	h.advance(RetryMax)
	if h.c.State() != Idle || len(h.server.Conns()) != 1 {
		t.Fatalf("state = %v, conns = %d", h.c.State(), len(h.server.Conns()))
	}
}

// TestCloseFromLost: a module closed from its Lost callback does not reconnect.
func TestCloseFromLost(t *testing.T) {
	clock, server := mock.NewClock(time.Unix(0, 0)), mock.NewServer()
	server.FailOpens = 1
	var c *Conn
	c = New(Config{Clock: clock, Socket: server, App: mock.App{}, Token: func() string { return "" },
		Events: Events{Lost: func() { c.Shutdown() }}})
	c.Start()
	clock.Advance(time.Minute)
	if len(server.Conns()) != 1 || c.State() != Idle {
		t.Fatalf("%d connections, state %v", len(server.Conns()), c.State())
	}
}
