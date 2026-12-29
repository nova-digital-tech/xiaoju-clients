// Package conn is the connection module: it opens the long connection, says
// hello, keeps it alive with heartbeats, reconnects with back-off, keeps the
// server's time, and pairs requests with their replies (spec/ws.md §1, §2).
// It also makes HTTP requests to the same host.
//
// All methods and callbacks run on the core's queue: Config.Clock and
// Config.Socket must deliver their callbacks there.
package conn

import (
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"time"

	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/platform"
)

// Timings of the session (ws.md 2.2: a ping every 20 s; the server closes
// after 60 s of silence).
const (
	PingInterval   = 20 * time.Second
	RequestTimeout = 10 * time.Second // also the wait for hello-ok and pong
	RetryFirst     = time.Second
	RetryMax       = 30 * time.Second
)

var (
	ErrTimeout      = errors.New("conn: no reply in time")
	ErrNotConnected = errors.New("conn: not connected")
	ErrDisconnected = errors.New("conn: connection lost before the reply")
)

// State is where the connection stands.
type State int

const (
	Idle       State = iota // not started, or closed by Close
	Connecting              // opening or saying hello
	Ready                   // hello-ok received; requests can be sent
	Waiting                 // lost; waiting to reconnect
	Stopped                 // given up; see Stop
)

// Stop says why the module gave up and will not reconnect by itself:
// CloseCode is 4002, 4003 or 4005; or CloseCode is 0 and Code is the status
// code of the failed hello: one of refusals.
type Stop struct {
	CloseCode int
	Code      string
}

// Events are the module's callbacks; any may be nil.
type Events struct {
	// Ready is called after each successful handshake, reconnects included.
	Ready func(protocol.HelloOK)
	// Push receives each message without re. data is valid only during the call.
	Push func(typ string, data []byte)
	// Lost is called when the connection is lost and the module starts to
	// reconnect; Ready follows when that worked.
	Lost func()
	// Stopped is called when the module gives up.
	Stopped func(Stop)
}

type Config struct {
	URL    string // wss://<host>/ws
	Clock  platform.Clock
	Socket platform.Socket
	App    platform.App
	Token  func() string
	// Hello turns the hello into the one to send; nil sends it as it is. Wi-Fi play adds to it.
	Hello func(protocol.Hello) Request
	// Ping and RetryMax replace PingInterval and RetryMax when not 0.
	Ping, RetryMax time.Duration
	// Post runs f on the core's queue; HTTP results come back through it.
	Post   func(f func()) bool
	Events Events
}

// Request is a message the client sends; protocol types embedding Head are.
type Request interface{ SetID(id string) }

// Done receives a reply: its raw JSON (valid only during the call), or an
// error: *protocol.Error for an error reply, ErrTimeout, ErrDisconnected,
// ErrNotConnected, or a send failure.
type Done func(reply []byte, err error)

type pending struct {
	seq   int
	want  string
	done  Done
	timer platform.Timer
}

// Conn is the connection module.
type Conn struct {
	cfg      Config
	state    State
	sock     platform.Conn
	gen      int // bumped whenever the current socket is abandoned; stale callbacks check it
	seq      int
	pending  map[string]*pending
	ping     platform.Timer
	retry    platform.Timer
	attempts int
	offset   time.Duration
	why      Stop // of the state Stopped
	shut     bool // set by Shutdown; Start does nothing afterwards
}

func New(cfg Config) *Conn {
	if cfg.Ping == 0 {
		cfg.Ping = PingInterval
	}
	if cfg.RetryMax == 0 {
		cfg.RetryMax = RetryMax
	}
	return &Conn{cfg: cfg, pending: map[string]*pending{}}
}

func (c *Conn) State() State { return c.state }

// ServerNow is the local clock corrected by the offset measured at hello and
// at each pong.
func (c *Conn) ServerNow() time.Time { return c.cfg.Clock.Now().Add(c.offset) }

// Start connects, unless already connected or connecting, or shut down.
func (c *Conn) Start() {
	if !c.shut && (c.state == Idle || c.state == Stopped) {
		c.attempts = 0
		c.open()
	}
}

// Close disconnects and stays disconnected until Start; pending requests
// fail with ErrDisconnected.
func (c *Conn) Close() {
	c.abandon(Idle)
}

// Shutdown closes for good: Start does nothing afterwards, even when called
// from a callback of a pending request. For a module the core discards.
func (c *Conn) Shutdown() {
	c.shut = true
	c.Close()
}

// Request sends m once the handshake is done and calls done with its reply.
func (c *Conn) Request(m Request, done Done) {
	if c.state == Stopped && c.why.CloseCode == protocol.CloseReplaced {
		// Not a matter of waiting: the user has to take the connection back.
		done(nil, &protocol.Error{Code: strconv.Itoa(protocol.CloseReplaced)})
		return
	}
	if c.state != Ready {
		done(nil, ErrNotConnected)
		return
	}
	c.send(m, "", done)
}

// Check tests the connection now, for the app's return to the foreground,
// where timers may not have run: a ping at once when connected, a retry at
// once when waiting to reconnect.
func (c *Conn) Check() {
	switch c.state {
	case Ready:
		c.ping.Stop()
		c.heartbeat()
	case Waiting:
		c.retry.Stop()
		c.attempts = 0
		c.open()
	}
}

func (c *Conn) open() {
	c.gen++
	g := c.gen
	c.state = Connecting
	c.sock = c.cfg.Socket.Open(c.cfg.URL, platform.SocketEvents{
		Opened: func() {
			if g == c.gen {
				c.hello()
			}
		},
		Message: func(data []byte) {
			if g == c.gen {
				c.message(data)
			}
		},
		Closed: func(code int) {
			if g == c.gen {
				c.closed(code)
			}
		},
	})
}

func (c *Conn) hello() {
	app := c.cfg.App
	h := protocol.Hello{
		Head:  protocol.Head{Type: protocol.TypeHello},
		V:     protocol.Version,
		Token: c.cfg.Token(),
		App:   protocol.HelloApp{Platform: app.Platform(), Version: app.Version()},
		Core:  app.RulesVersion(),
	}
	var m Request = &h
	if c.cfg.Hello != nil {
		m = c.cfg.Hello(h)
	}
	sent := c.cfg.Clock.Now()
	c.send(m, protocol.TypeHelloOK, func(data []byte, err error) {
		var e *protocol.Error
		switch {
		case errors.As(err, &e) && slices.Contains(refusals, e.Code):
			c.stop(Stop{Code: e.Code})
		case errors.As(err, &e):
			// client-too-old and unauthorized: the server closes with 4005 or 4003 next.
		case errors.Is(err, ErrTimeout):
			c.drop()
		case err != nil:
			// ErrDisconnected: whoever abandoned the socket decides what comes next.
		default:
			var ok protocol.HelloOK
			if json.Unmarshal(data, &ok) != nil {
				c.drop()
				return
			}
			c.syncTime(sent, ok.Now)
			c.state = Ready
			c.attempts = 0
			c.ping = c.cfg.Clock.AfterFunc(c.cfg.Ping, c.heartbeat)
			if f := c.cfg.Events.Ready; f != nil {
				f(ok)
			}
		}
	})
}

// heartbeat sends a ping; a missing pong means the connection is dead.
func (c *Conn) heartbeat() {
	c.ping = c.cfg.Clock.AfterFunc(c.cfg.Ping, c.heartbeat)
	sent := c.cfg.Clock.Now()
	c.send(&protocol.Head{Type: protocol.TypePing}, protocol.TypePong, func(data []byte, err error) {
		var pong protocol.Pong
		switch {
		case errors.Is(err, ErrTimeout):
			c.drop()
		case err == nil && json.Unmarshal(data, &pong) == nil:
			c.syncTime(sent, pong.Now)
		}
	})
}

// syncTime takes the server's time as of the middle of the round trip.
func (c *Conn) syncTime(sent time.Time, serverMs int64) {
	now := c.cfg.Clock.Now()
	c.offset = time.UnixMilli(serverMs).Sub(sent.Add(now.Sub(sent) / 2))
}

// send sends m and waits for a reply of type want (any type when empty) or error.
func (c *Conn) send(m Request, want string, done Done) {
	c.seq++
	id := "c" + strconv.Itoa(c.seq)
	m.SetID(id)
	data, err := json.Marshal(m)
	if err != nil {
		done(nil, err)
		return
	}
	p := &pending{seq: c.seq, want: want, done: done}
	p.timer = c.cfg.Clock.AfterFunc(RequestTimeout, func() {
		if c.pending[id] == p {
			delete(c.pending, id)
			done(nil, ErrTimeout)
		}
	})
	c.pending[id] = p // before Send: a reply may arrive inside it
	// A failed write of hello or ping keeps its deadline: a close already on
	// the queue decides first, and if none comes the time-out reconnects.
	if err := c.sock.Send(data); err != nil && want == "" && c.pending[id] == p {
		delete(c.pending, id)
		p.timer.Stop()
		done(nil, err)
	}
}

func (c *Conn) message(data []byte) {
	var h protocol.Head
	if json.Unmarshal(data, &h) != nil || !protocol.Received[h.Type] {
		return // not a message, or an unknown type: ignored (ws.md 1.3)
	}
	if h.Re == "" {
		if f := c.cfg.Events.Push; f != nil {
			f(h.Type, data)
		}
		return
	}
	p := c.pending[h.Re]
	if p == nil && h.Type == protocol.TypeGameEnd { // the game ended, however late the resign or quit is answered
		if f := c.cfg.Events.Push; f != nil {
			f(h.Type, data)
		}
		return
	}
	if p == nil || p.want != "" && h.Type != p.want && h.Type != protocol.TypeError {
		return // late reply to a request that timed out, or not the reply it waits for
	}
	delete(c.pending, h.Re)
	p.timer.Stop()
	if h.Type == protocol.TypeError {
		e := &protocol.Error{}
		json.Unmarshal(data, e)
		p.done(nil, e)
		return
	}
	p.done(data, nil)
}

// closed handles the server closing the connection or the network dropping it.
func (c *Conn) closed(code int) {
	switch code {
	case protocol.CloseReplaced, protocol.CloseUnauthorized, protocol.CloseTooOld:
		c.stop(Stop{CloseCode: code})
	default: // 4001, 4004, a drop, a failed open
		c.drop()
	}
}

// drop gives up on the current socket and reconnects.
func (c *Conn) drop() {
	if c.abandon(Waiting) {
		g := c.gen
		if f := c.cfg.Events.Lost; f != nil {
			f()
		}
		if c.gen == g { // Lost may have closed the module
			c.reconnect()
		}
	}
}

func (c *Conn) stop(s Stop) {
	c.why = s
	c.abandon(Stopped)
	if f := c.cfg.Events.Stopped; f != nil {
		f(s)
	}
}

// reconnect waits 1 s, 2 s, 4 s … up to Config.RetryMax, then opens again.
// shortcut: no jitter, so clients cut off together retry together; add a
// seeded jitter if a 4004 storm shows up.
func (c *Conn) reconnect() {
	c.state = Waiting
	d := c.cfg.RetryMax
	if c.attempts < 5 {
		d = min(RetryFirst<<c.attempts, d)
	}
	c.attempts++
	c.retry = c.cfg.Clock.AfterFunc(d, c.open)
}

// abandon closes the current socket, ignoring its later callbacks, moves to
// next, and only then fails every pending request in the order sent, so a
// callback that sends again gets ErrNotConnected. It reports whether no
// callback restarted or closed the module meanwhile.
func (c *Conn) abandon(next State) bool {
	c.gen++
	g := c.gen
	c.state = next
	if c.sock != nil {
		s := c.sock
		c.sock = nil
		s.Close()
	}
	for _, t := range []platform.Timer{c.ping, c.retry} {
		if t != nil {
			t.Stop()
		}
	}
	c.ping, c.retry = nil, nil
	ps := make([]*pending, 0, len(c.pending))
	for _, p := range c.pending {
		ps = append(ps, p)
	}
	clear(c.pending)
	slices.SortFunc(ps, func(a, b *pending) int { return a.seq - b.seq })
	for _, p := range ps {
		p.timer.Stop()
		p.done(nil, ErrDisconnected)
	}
	return c.gen == g
}

// refusals are the codes of a hello that trying again cannot help: the version, and
// what a Wi-Fi host answers besides.
var refusals = []string{protocol.CodeUnsupportedVersion, protocol.CodeRoomFull, protocol.CodeWrongPassword, protocol.CodePasswordLock}
