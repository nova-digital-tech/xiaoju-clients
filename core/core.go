// Package core is the entry point of the client core. Every input — calls
// from the UI, network messages, timers — goes through one queue and is
// handled in order on one goroutine, so nothing inside the core takes a lock.
// The core gives the UI immutable snapshots, one per module, and one-off
// notifications.
package core

import (
	"runtime"
	"sync"
	"sync/atomic"

	"github.com/nova-digital-tech/xiaoju-clients/core/account"
	"github.com/nova-digital-tech/xiaoju-clients/core/chat"
	"github.com/nova-digital-tech/xiaoju-clients/core/conn"
	"github.com/nova-digital-tech/xiaoju-clients/core/lan"
	"github.com/nova-digital-tech/xiaoju-clients/core/local"
	"github.com/nova-digital-tech/xiaoju-clients/core/match"
	"github.com/nova-digital-tech/xiaoju-clients/core/mode"
	"github.com/nova-digital-tech/xiaoju-clients/core/online"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/core/record"
	"github.com/nova-digital-tech/xiaoju-clients/core/room"
	"github.com/nova-digital-tech/xiaoju-clients/core/settings"
	"github.com/nova-digital-tech/xiaoju-clients/platform"
)

// Platform is what the core needs from the device. Modules get the parts they
// use from the core when it creates them.
type Platform struct {
	Storage platform.Storage
	Secure  platform.SecureStorage
	Clock   platform.Clock
	Socket  platform.Socket
	Listen  platform.Listener // for hosting a Wi-Fi room
	Nearby  platform.Nearby   // for the list of Wi-Fi rooms; nil where there is none
	Login   platform.Login
	App     platform.App
	// URL is the server's long connection, wss://<host>/ws; HTTP requests go
	// to the same host.
	URL string
}

// Core is the client core. Its methods may be called from any goroutine.
type Core struct {
	mu     sync.Mutex
	queue  []func()
	closed bool
	wake   chan struct{}
	quit   chan struct{}
	done   chan struct{}

	p       Platform
	version AppVersion
	// versionAsked: the check of the version is under way or has worked.
	versionAsked bool
	// clock, socket and login are p's with their callbacks moved onto the queue.
	clock  platform.Clock
	socket platform.Socket
	login  platform.Login

	// Owned by the queue goroutine.
	listeners  map[int]Listener
	nextID     int
	snaps      []snap
	foreground bool

	settings *settings.Settings
	records  *record.Records
	account  *account.Account
	me       string // the id of the account signed in; empty when signed out
	marks    int    // the marks of Sync in the queue; under mu
	session  int    // goes up with every log-in and log-out: what was asked before is another session's
	mode     *mode.Mode
	match    *match.Match
	room     *room.Room
	// resumeRoom: the last handshake found the account in a room, and the
	// room the server pushes next has not arrived yet.
	resumeRoom  bool
	conn        *conn.Conn      // to the server, or to the host of the Wi-Fi room
	wifi        *wifi           // Wi-Fi play under way; nil otherwise
	wantNearby  bool            // a page shows the nearby rooms
	stopLooking func()          // ends the search for nearby rooms; nil without one
	looking     int             // numbers the searches
	heard       []lan.Card      // the rooms announced, in this search
	there       map[string]bool // by a room's id: whether its host answered, for those tried in this search
	down        bool            // Link.Down as last published
	online      *online.Online
	onlineLast  online.Snapshot // the online game as last published, for SaveOnlineGame
	savedReplay string          // the saved game whose replay opens once it arrives (OpenSavedGame)
	chat        *chat.Chat
	// httpDo makes HTTP requests; tests replace it with a fake server.
	httpDo protocol.Do

	// The local game, the study, the sandbox and replay; nil when closed.
	local   *local.Game
	study   *local.Study
	sandbox *local.Sandbox
	// sandboxAsks counts the requests for a game's sandbox and the closings
	// of the sandbox, from any goroutine; sandboxAsk is the last one done.
	sandboxAsks atomic.Int64
	sandboxAsk  int
	replay      *local.Replay

	studyKey    string // where the study's draft goes, "" for a study without one
	draft       []byte // the study's draft as it is now
	stored      []byte // the draft the storage holds, as far as the core knows
	draftFailed bool   // the last write of the study's draft failed
	drafts      drafts

	// engine is the local games' engine; nil means engine.Search. Tests set it.
	engine local.Engine
}

// New creates a core and starts its queue. The account module first looks
// for a session (account.Account.Start). Without one the core never connects
// to the server.
func New(p Platform) *Core { return newCore(p, nil) }

// newCore is New with HTTP requests made by httpDo; nil means the real ones.
func newCore(p Platform, httpDo protocol.Do) *Core {
	c := &Core{
		wake:       make(chan struct{}, 1),
		quit:       make(chan struct{}),
		done:       make(chan struct{}),
		p:          p,
		listeners:  map[int]Listener{},
		foreground: true,
		drafts:     drafts{want: map[string]keptDraft{}, failed: map[string]keptDraft{}},
	}
	c.clock = queuedClock{c, p.Clock}
	c.socket = queuedSocket{c, p.Socket}
	c.login = queuedLogin{c, p.Login}
	c.settings = settings.New(p.Storage, func(s settings.Snapshot) { publish(c, s) })
	c.httpDo = httpDo
	if c.httpDo == nil {
		// Never started: it only makes HTTP requests, with the session token.
		c.httpDo = conn.New(conn.Config{URL: p.URL, App: p.App, Post: c.post,
			Token: func() string { return c.account.Token() }}).Do
	}
	c.newLobby()
	c.records = c.newRecords()
	c.account = c.newAccount()
	c.online = c.newOnline()
	c.chat = c.newChat()
	c.post(func() {
		publish(c, Nearby{Can: p.Nearby != nil})
		c.useAccount("") // an account found takes over
		c.account.Start()
		c.checkVersion()
	})
	go c.loop()
	return c
}

// Close stops the queue after the inputs already posted; inputs posted
// afterwards are dropped. The connection is closed on the queue first, so no
// socket stays open and no timer reconnects.
func (c *Core) Close() {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return
	}
	c.closed = true
	c.queue = append(c.queue, func() {
		if c.conn != nil {
			c.conn.Shutdown()
		}
		if c.wifi != nil && c.wifi.room != nil {
			c.wifi.listening.Close()
			c.wifi.room.Close()
			c.wifi.takeBack()
		}
		if c.stopLooking != nil {
			c.stopLooking()
		}
		if c.local != nil {
			c.local.Close()
		}
		c.closeDrafts()
		close(c.quit)
	})
	c.mu.Unlock()
	select {
	case c.wake <- struct{}{}:
	default:
	}
}

// Sync waits until the queue is empty: every input posted before it, and
// every input those posted in turn, has been handled, and a draft handed to
// the storage is written.
func (c *Core) Sync() {
	ch := make(chan struct{})
	var mark func()
	again := func() bool {
		c.mu.Lock()
		c.marks++
		c.mu.Unlock()
		return c.post(mark)
	}
	mark = func() {
		c.mu.Lock()
		c.marks--
		// Only the marks of other Syncs left: they wait for nothing but
		// each other, and would go round for ever.
		idle := len(c.queue) == c.marks
		c.mu.Unlock()
		if !idle && again() {
			return
		}
		if c.drafts.now != nil { // a draft's write is work of the queue's too
			c.drafts.idle = append(c.drafts.idle, func() {
				c.mu.Lock()
				c.marks++ // run from the queue, not taken from it
				c.mu.Unlock()
				mark()
			})
			return
		}
		close(ch)
	}
	if !again() {
		return
	}
	select {
	case <-ch:
	case <-c.done:
	}
}

// SyncSearch is Sync that also waits for the search of the local game to hand
// in its result. Sync alone does not: the search runs on a goroutine of its
// own, so on a machine with few processors it may not have ended. For tests on
// the real engine; never with an engine that does not answer.
func (c *Core) SyncSearch() {
	for {
		c.Sync()
		searching := make(chan bool, 1)
		if !c.post(func() { searching <- c.local != nil && c.local.Searching() }) {
			return
		}
		select {
		case busy := <-searching:
			if !busy {
				return
			}
		case <-c.done:
			return
		}
		runtime.Gosched()
	}
}

// SetForeground tells the core the app went to the background (false) or
// came back to the foreground (true). Coming back checks the connection
// once; a reconnect brings the game in progress with it (ws.md 2.1). It also
// checks the version if that has not worked yet. In the background nearby rooms are
// not looked for, and the one hosted here says that its host is away. A computer only counts as
// in the background while it sleeps.
func (c *Core) SetForeground(fg bool) {
	c.post(func() {
		back := fg && !c.foreground
		c.foreground = fg
		c.look()
		if !fg {
			c.announce()
			c.keepDraft() // the system may end an app put aside
		}
		if back {
			if c.conn != nil {
				c.conn.Check()
			}
			c.checkVersion()
			// The user may have turned Wi-Fi or a hotspot on meanwhile.
			if c.wifi != nil && c.wifi.listening != nil {
				c.publishWifi()
				c.announce()
			}
		}
	})
}

// Reconnect tries the connection again at once, for the user's 重新连接,
// instead of waiting for the next retry. After the account connected elsewhere
// it takes the connection back, and the other device loses its own.
func (c *Core) Reconnect() {
	c.post(func() {
		switch {
		case c.conn == nil:
		case c.conn.State() == conn.Stopped:
			c.conn.Start()
		default:
			c.conn.Check()
		}
	})
}

// post queues f; it reports false once the core is closed.
func (c *Core) post(f func()) bool {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return false
	}
	c.queue = append(c.queue, f)
	c.mu.Unlock()
	select {
	case c.wake <- struct{}{}:
	default:
	}
	return true
}

func (c *Core) loop() {
	defer close(c.done)
	for {
		select {
		case <-c.quit:
			return
		case <-c.wake:
		}
		for {
			c.mu.Lock()
			if len(c.queue) == 0 {
				c.mu.Unlock()
				break
			}
			f := c.queue[0]
			c.queue[0] = nil
			c.queue = c.queue[1:]
			c.mu.Unlock()
			select {
			case <-c.quit:
				return
			default:
			}
			f()
		}
	}
}
