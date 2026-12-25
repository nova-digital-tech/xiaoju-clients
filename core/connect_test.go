package core

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/nova-digital-tech/xiaoju-clients/core/conn"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/platform/mock"
)

// connScript makes the fake server answer hello and, while pongs is true, ping.
func connScript(server *mock.Server, pongs *bool) {
	server.OnSend = func(sc *mock.ServerConn, data []byte) {
		var m struct{ Type, ID string }
		json.Unmarshal(data, &m)
		switch {
		case m.Type == "hello":
			sc.Push(fmt.Appendf(nil, `{"type":"hello-ok","re":%q,"v":1,"now":1797000000000,"account":{"id":"a_1"},"resume":"none"}`, m.ID))
		case m.Type == "ping" && *pongs:
			sc.Push(fmt.Appendf(nil, `{"type":"pong","re":%q,"now":1797000000000}`, m.ID))
		}
	}
}

// step moves the fake clock in 100 ms steps, letting the queue settle after each.
func step(c *Core, clock *mock.Clock, d time.Duration) {
	for ; d > 0; d -= 100 * time.Millisecond {
		clock.Advance(min(d, 100*time.Millisecond))
		c.Sync()
	}
}

func connState(c *Core) conn.State {
	var s conn.State
	c.post(func() { s = c.conn.State() })
	c.Sync()
	return s
}

func connectedCore(t *testing.T) (*Core, *mock.Clock, *mock.Server, *recorder, *bool) {
	c, clock, server := newTestCore(t)
	pongs := true
	connScript(server, &pongs)
	rec := &recorder{}
	c.Subscribe(rec)
	c.post(func() { c.connect("wss://test/ws", func() string { return "tok" }) })
	c.Sync()
	if s := connState(c); s != conn.Ready {
		t.Fatalf("state after connect = %v", s)
	}
	rec.log = nil
	return c, clock, server, rec, &pongs
}

// 4003 needs a session to end; account_test.go covers it.
func TestCloseCodeNotifications(t *testing.T) {
	for _, tc := range []struct {
		end       func(*mock.ServerConn)
		reconnect bool
		notes     []string
	}{
		{func(s *mock.ServerConn) { s.CloseWith(4001) }, true, nil},
		{func(s *mock.ServerConn) { s.CloseWith(4004) }, true, nil},
		{func(s *mock.ServerConn) { s.Drop() }, true, nil},
		{func(s *mock.ServerConn) { s.CloseWith(4002) }, false, []string{fmt.Sprintf("note %#v", Toast{"4002"})}},
		// Too old: the update dialog says it, not a toast.
		{func(s *mock.ServerConn) { s.CloseWith(4005) }, false, []string{fmt.Sprintf("snap %#v", AppVersion{TooOld: true})}},
	} {
		c, clock, server, rec, _ := connectedCore(t)
		first := server.Last()
		tc.end(first)
		c.Sync()
		step(c, clock, 2*time.Minute)
		reconnected := len(server.Conns()) == 2 && connState(c) == conn.Ready
		if reconnected != tc.reconnect || !reflect.DeepEqual(rec.log, tc.notes) {
			t.Errorf("close %v: reconnected=%v (conns %d) notes=%q; want reconnected=%v notes=%q",
				first, reconnected, len(server.Conns()), rec.log, tc.reconnect, tc.notes)
		}
	}
}

func TestHeartbeatTimeoutReconnects(t *testing.T) {
	c, clock, server, rec, pongs := connectedCore(t)
	*pongs = false
	step(c, clock, conn.PingInterval+conn.RequestTimeout)
	if !server.Conns()[0].Closed() {
		t.Fatal("connection kept after a missing pong")
	}
	*pongs = true
	step(c, clock, conn.RetryFirst)
	if len(server.Conns()) != 2 || connState(c) != conn.Ready || len(rec.log) != 0 {
		t.Fatalf("conns=%d state=%v notes=%q", len(server.Conns()), connState(c), rec.log)
	}
}

func TestRequestWithoutReplyFails(t *testing.T) {
	c, clock, _, _, _ := connectedCore(t)
	var got error
	c.post(func() {
		c.conn.Request(&protocol.Head{Type: protocol.TypeGetGame}, func(_ []byte, err error) { got = err })
	})
	c.Sync()
	step(c, clock, conn.RequestTimeout)
	if !errors.Is(got, conn.ErrTimeout) {
		t.Fatalf("err = %v", got)
	}
}

func TestEndDuringHelloNotifiesOnce(t *testing.T) {
	for _, code := range []int{4002, 4005} { // 4003: account_test.go
		c, clock, server := newTestCore(t)
		rec := &recorder{}
		c.Subscribe(rec)
		c.post(func() { c.connect("wss://test/ws", func() string { return "tok" }) })
		c.Sync()
		rec.log = nil
		server.Last().CloseWith(code)
		c.Sync()
		step(c, clock, 2*time.Minute)
		if len(server.Conns()) != 1 || len(rec.log) != 1 {
			t.Errorf("%d during hello: conns=%d notes=%q", code, len(server.Conns()), rec.log)
		}
	}
}

func TestCloseClosesConnection(t *testing.T) {
	c, clock, server, _, _ := connectedCore(t)
	c.Close()
	<-c.done
	if !server.Last().Closed() {
		t.Fatal("socket left open after Close")
	}
	clock.Advance(10 * time.Minute)
	if len(server.Conns()) != 1 {
		t.Fatalf("%d sockets opened after Close", len(server.Conns()))
	}
}

func openSockets(server *mock.Server) (n int) {
	for _, sc := range server.Conns() {
		if !sc.Closed() {
			n++
		}
	}
	return n
}

// restartOnDisconnect leaves a request on the current connection whose
// failure tries to start that connection again.
func restartOnDisconnect(c *Core) {
	c.post(func() {
		old := c.conn
		old.Request(&protocol.Head{Type: protocol.TypeGetGame}, func([]byte, error) { old.Start() })
	})
	c.Sync()
}

func TestCloseKeepsDiscardedConnectionClosed(t *testing.T) {
	c, clock, server, _, _ := connectedCore(t)
	restartOnDisconnect(c)
	c.Close()
	<-c.done
	clock.Advance(10 * time.Minute)
	if n := openSockets(server); n != 0 {
		t.Fatalf("%d sockets open after Close", n)
	}
}

func TestReplacedConnectionStaysClosed(t *testing.T) {
	c, clock, server, _, _ := connectedCore(t)
	restartOnDisconnect(c)
	c.post(func() { c.connect("wss://test/ws", func() string { return "tok" }) })
	c.Sync()
	step(c, clock, time.Minute)
	if n := openSockets(server); n != 1 || server.Last().Closed() || connState(c) != conn.Ready {
		t.Fatalf("open=%d conns=%d state=%v", n, len(server.Conns()), connState(c))
	}
}

// Reconnect (重新连接) opens a connection at once instead of waiting for the
// next retry.
func TestReconnectNow(t *testing.T) {
	c, _, server, _, _ := connectedCore(t)
	server.Last().Drop()
	c.Sync()
	if connState(c) == conn.Ready {
		t.Fatal("still ready after the drop")
	}
	c.Reconnect()
	c.Sync()
	if len(server.Conns()) != 2 || connState(c) != conn.Ready {
		t.Fatalf("conns=%d state=%v, want a new connection at once", len(server.Conns()), connState(c))
	}
}

// After the account connected elsewhere, nothing connects by itself; what needs the
// connection says so, and Reconnect takes it back.
func TestReconnectAfterReplaced(t *testing.T) {
	c, _, server, rec, _ := connectedCore(t)
	server.Last().CloseWith(4002)
	c.Sync()
	rec.log = nil
	c.StartMatch("xiangqi", "free")
	c.Sync()
	if !slices.Contains(rec.log, fmt.Sprintf("note %#v", Toast{"4002"})) || len(server.Conns()) != 1 {
		t.Fatalf("conns=%d log=%q", len(server.Conns()), rec.log)
	}
	c.Reconnect()
	c.Sync()
	if len(server.Conns()) != 2 || connState(c) != conn.Ready {
		t.Fatalf("conns=%d state=%v", len(server.Conns()), connState(c))
	}
}

// Link says that the server cannot be reached until it can again.
func TestLinkDown(t *testing.T) {
	c, clock, server, _, _ := connectedCore(t)
	if snapOf[Link](c).Down {
		t.Fatal("down while connected")
	}
	server.Last().Drop()
	c.Sync()
	if !snapOf[Link](c).Down {
		t.Fatal("not down after the connection was lost")
	}
	step(c, clock, conn.RetryFirst)
	if connState(c) != conn.Ready || snapOf[Link](c).Down {
		t.Fatal("still down after the reconnect")
	}
}
