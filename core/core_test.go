package core

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nova-digital-tech/xiaoju-clients/core/account"
	"github.com/nova-digital-tech/xiaoju-clients/platform"
	"github.com/nova-digital-tech/xiaoju-clients/platform/mock"
)

// testSnap stands in for a module snapshot; its slice is what a careless
// copy would share.
type testSnap struct{ Items []string }

func (s testSnap) Clone() testSnap { return testSnap{slices.Clone(s.Items)} }

// recorder records everything it receives, as text, except the account
// snapshot every core publishes at start; account_test.go looks at that.
type recorder struct{ log []string }

func (r *recorder) Snapshot(s any) {
	switch s.(type) {
	case account.Snapshot, Link:
	default:
		r.log = append(r.log, fmt.Sprintf("snap %#v", s))
	}
}
func (r *recorder) Notify(n Notification) { r.log = append(r.log, fmt.Sprintf("note %#v", n)) }

func newTestCore(t *testing.T) (*Core, *mock.Clock, *mock.Server) {
	clock := mock.NewClock(time.Unix(0, 0))
	server := mock.NewServer()
	c := New(Platform{
		Storage: mock.NewStorage(),
		Secure:  mock.NewSecureStorage(),
		Clock:   clock,
		Socket:  server,
		Login:   mock.NewLogin(),
		App:     mock.App{},
	})
	t.Cleanup(c.Close)
	return c, clock, server
}

// run drives one fixed sequence of UI calls, network messages and timers and
// returns what a listener received.
func run(t *testing.T) []string {
	c, clock, server := newTestCore(t)
	rec := &recorder{}
	c.Subscribe(rec)

	var items []string
	add := func(s string) {
		items = append(items, s)
		publish(c, testSnap{items})
	}
	c.post(func() {
		c.socket.Open("wss://test/ws", platform.SocketEvents{
			Opened:  func() { add("opened") },
			Message: func(d []byte) { add("msg " + string(d)); c.notify(Toast{"msg"}) },
			Closed:  func(code int) { add(fmt.Sprint("closed ", code)); c.notify(Toast{"unavailable"}) },
		})
		c.clock.AfterFunc(time.Second, func() { add("timer 1s"); c.notify(Navigate{PageGame, "g1"}) })
		c.clock.AfterFunc(2*time.Second, func() { add("timer 2s") })
	})
	c.Sync()
	conn := server.Last()
	conn.Push([]byte(`{"type":"pong"}`))
	c.SetForeground(false)
	clock.Advance(1500 * time.Millisecond)
	conn.Push([]byte(`{"type":"sync"}`))
	c.SetForeground(true)
	clock.Advance(time.Second)
	conn.CloseWith(4004)
	c.Sync()
	return rec.log
}

func TestSameInputsSameOutputs(t *testing.T) {
	a, b := run(t), run(t)
	if len(a) == 0 {
		t.Fatal("nothing published")
	}
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("runs differ:\n%q\n%q", a, b)
	}
	want := []string{"opened", "msg {\"type\":\"pong\"}", "timer 1s", "msg {\"type\":\"sync\"}", "timer 2s", "closed 4004"}
	var last string
	for _, l := range a {
		if l[:4] == "snap" {
			last = l
		}
	}
	if got := fmt.Sprintf("snap %#v", testSnap{want}); last != got {
		t.Fatalf("inputs handled out of order:\n got %s\nwant %s", last, got)
	}
}

// grabber records the first item it receives, then scribbles on the snapshot.
type grabber struct{ first []string }

func (g *grabber) Snapshot(s any) {
	ts, ok := s.(testSnap)
	if !ok {
		return
	}
	g.first = append(g.first, ts.Items[0])
	ts.Items[0] = "changed by UI"
}
func (g *grabber) Notify(Notification) {}

func TestSnapshotChangesDoNotReachCore(t *testing.T) {
	c, _, _ := newTestCore(t)
	g1, g2 := &grabber{}, &grabber{}
	c.Subscribe(g1)
	c.Subscribe(g2)
	items := []string{"a", "b"}
	c.post(func() { publish(c, testSnap{items}) })
	late := &grabber{}
	c.Subscribe(late) // gets the core's stored copy
	c.Sync()

	if items[0] != "a" {
		t.Fatalf("module data changed: %v", items)
	}
	for name, g := range map[string]*grabber{"first": g1, "second": g2, "late": late} {
		if !slices.Equal(g.first, []string{"a"}) {
			t.Errorf("%s listener got %v, want [a]", name, g.first)
		}
	}
}

func TestReplayAndUnsubscribe(t *testing.T) {
	c, _, _ := newTestCore(t)
	c.post(func() { publish(c, testSnap{[]string{"first"}}); publish(c, testSnap{[]string{"second"}}) })
	rec := &recorder{}
	stop := c.Subscribe(rec)
	c.Sync()
	if want := []string{fmt.Sprintf("snap %#v", testSnap{[]string{"second"}})}; !reflect.DeepEqual(rec.log[max(len(rec.log)-1, 0):], want) || strings.Contains(strings.Join(rec.log, ""), "first") {
		t.Fatalf("replay = %q, want %q", rec.log, want)
	}
	stop()
	rec.log = nil
	c.post(func() { c.notify(Toast{"x"}) })
	c.Sync()
	if len(rec.log) != 0 {
		t.Fatalf("received after unsubscribe: %q", rec.log)
	}
}

func TestStoppedTimerWaitingInQueueDoesNotRun(t *testing.T) {
	c, clock, _ := newTestCore(t)
	ran := false
	var tm platform.Timer
	block := make(chan struct{})
	c.post(func() { tm = c.clock.AfterFunc(time.Second, func() { ran = true }) })
	c.Sync()
	stopped := false
	// An input in progress when the timer fires stops it; the fired call is
	// already waiting in the queue behind that input.
	c.post(func() { <-block; stopped = tm.Stop() })
	clock.Advance(time.Second)
	close(block)
	c.Sync()
	if ran || !stopped {
		t.Fatalf("ran=%v stopped=%v", ran, stopped)
	}
}

func TestLoginResultComesThroughQueue(t *testing.T) {
	c, _, _ := newTestCore(t)
	var got string
	c.post(func() {
		c.login.Authorize(platform.LoginWeChat, func(cred string, err error) { got = cred })
		if got != "" {
			t.Error("callback ran inside Authorize, not from the queue")
		}
	})
	c.Sync()
	if got != "mock-credential" {
		t.Fatalf("credential = %q", got)
	}
}

func TestClosedCoreDropsInputs(t *testing.T) {
	c, _, _ := newTestCore(t)
	c.Close()
	c.SetForeground(false)
	c.Sync() // returns rather than hangs
}

// reusingSocket is an adapter that reuses its read buffer once Message returns.
type reusingSocket struct {
	ev  platform.SocketEvents
	buf []byte
}

func (s *reusingSocket) Open(url string, ev platform.SocketEvents) platform.Conn {
	s.ev = ev
	return nil
}

func (s *reusingSocket) deliver(msg string) {
	s.buf = append(s.buf[:0], msg...)
	s.ev.Message(s.buf)
}

func TestQueuedMessageSurvivesBufferReuse(t *testing.T) {
	sock := &reusingSocket{buf: make([]byte, 0, 16)}
	c := New(Platform{Storage: mock.NewStorage(), Secure: mock.NewSecureStorage(), Clock: mock.NewClock(time.Unix(0, 0)), Socket: sock, Login: mock.NewLogin()})
	t.Cleanup(c.Close)
	var got []string
	block := make(chan struct{})
	c.post(func() {
		c.socket.Open("u", platform.SocketEvents{Message: func(d []byte) { got = append(got, string(d)) }})
	})
	c.Sync()
	c.post(func() { <-block }) // keep the first message waiting in the queue
	sock.deliver("first")
	sock.deliver("later")
	close(block)
	c.Sync()
	if want := []string{"first", "later"}; !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}
