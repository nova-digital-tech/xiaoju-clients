// Package match is the matching module: start, cancel and the waiting state
// (spec/ws.md §3). A match found arrives as game-start, which the core hands
// to Matched.
//
// All methods and callbacks run on the core's queue.
package match

import (
	"encoding/json"
	"time"

	"github.com/nova-digital-tech/xiaoju-clients/core/conn"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
)

// State is where matching stands.
type State int

const (
	Idle       State = iota // not matching
	Starting                // match sent, no answer yet
	Queued                  // waiting for an opponent
	Cancelling              // cancel-match sent, no answer yet
)

// Snapshot is what the matching module publishes.
type Snapshot struct {
	State State
	// Game and Mode are the queue asked for; empty when Idle.
	Game, Mode string
	// Since is when the wait began, on this device's clock; zero until Queued.
	Since time.Time
	// Left counts the waits the user's cancel ended with the server's word
	// for it: the account is out of the queue and no game was made of that
	// wait. Nothing else that ends a wait counts: a game found, a cancel left
	// unanswered or refused, the end of the session. It goes up in the
	// snapshot that shows the wait over.
	Left int
}

func (s Snapshot) Clone() Snapshot { return s }

type Config struct {
	// Request sends a message on the long connection (conn.Conn.Request).
	Request func(conn.Request, conn.Done)
	// Local turns a time of the server, in milliseconds, into this device's.
	Local   func(serverMs int64) time.Time
	Publish func(Snapshot)
	// Toast reports a failure by its status code.
	Toast func(code string)
}

// Match is the matching module.
type Match struct {
	cfg Config
	s   Snapshot
	// gen changes whenever the wait ends other than by a reply, so the reply
	// of a request made before is dropped.
	gen int
	// cancel: Cancel was called before the server answered match; the cancel
	// is sent once the queue is joined.
	cancel bool
	// owed: the user cancelled and no answer came. The module is Idle; the cancel is sent
	// again if the next handshake finds the account still in the queue.
	owed bool
	// left is Snapshot.Left.
	left int
}

func New(cfg Config) *Match { return &Match{cfg: cfg} }

// Start joins the queue of game (xiangqi, jieqi) and mode (rated, free).
func (m *Match) Start(game, mode string) {
	if m.s.State != Idle {
		return
	}
	m.set(Snapshot{State: Starting, Game: game, Mode: mode})
	gen := m.gen
	msg := &protocol.Match{Head: protocol.Head{Type: protocol.TypeMatch}, Game: game, Mode: mode}
	m.cfg.Request(msg, func(data []byte, err error) {
		if gen != m.gen {
			return
		}
		var q protocol.Queued
		if err == nil {
			err = json.Unmarshal(data, &q)
		}
		cancel := m.cancel
		m.cancel = false
		if err != nil {
			m.set(Snapshot{})
			if cancel && !protocol.Answered(err) {
				m.owed = true
				return
			}
			m.cfg.Toast(protocol.CodeOf(err))
			return
		}
		m.queued(q)
		if cancel {
			m.Cancel()
		}
	})
}

// Cancel leaves the queue; called before the server answered match, it
// takes effect when the answer comes. The server handles a cancel and a pairing in
// order and only one takes effect (ws.md 3.2): when the pairing came first
// it answers already-in-game and the game starts, so the wait goes on until
// game-start arrives and nothing is shown as cancelled. Without a connection the
// wait ends here at once, and the server is told after the next handshake.
func (m *Match) Cancel() {
	if m.s.State == Starting {
		m.cancel = true // the server has not said queued yet: cancel then
		return
	}
	if m.s.State != Queued {
		return
	}
	queued := m.s
	m.s.State = Cancelling
	m.cfg.Publish(m.s)
	gen := m.gen
	m.cfg.Request(&protocol.Head{Type: protocol.TypeCancelMatch}, func(_ []byte, err error) {
		if gen != m.gen {
			return
		}
		switch code := protocol.CodeOf(err); {
		case err == nil:
			m.left++
			m.set(Snapshot{})
		case !protocol.Answered(err):
			m.owed = true
			m.set(Snapshot{})
		case code == protocol.CodeAlreadyInGame:
			m.set(queued)
		case code == protocol.CodeNotQueued:
			m.set(Snapshot{})
			m.cfg.Toast(code)
		default:
			// Refused for another reason: still queued.
			m.set(queued)
			m.cfg.Toast(code)
		}
	})
}

// Resumed takes the queued message the server pushes after a handshake that
// found the account in a queue. It reports whether the wait is new to this
// module, as after a restart of the app. A wait the user has cancelled is not
// resumed but cancelled again.
func (m *Match) Resumed(q protocol.Queued) (entered bool) {
	if m.owed {
		gen := m.gen
		m.cfg.Request(&protocol.Head{Type: protocol.TypeCancelMatch}, func(_ []byte, err error) {
			if gen == m.gen && (err == nil || protocol.Answered(err)) {
				m.owed = false // when a game came first, game-start opens it
			}
		})
		return false
	}
	entered = m.s.State == Idle
	m.gen++
	m.queued(q)
	return entered
}

// Waiting reports whether the user is in the queue or on the way in or out of it.
func (m *Match) Waiting() bool { return m.s.State != Idle }

// Matched ends the wait: a game started.
func (m *Match) Matched() { m.Reset() }

// Reset ends the wait without a word: the session ended, or a handshake
// found the account in no queue.
func (m *Match) Reset() {
	m.gen++
	m.cancel, m.owed = false, false
	if m.s != (Snapshot{Left: m.left}) {
		m.set(Snapshot{})
	}
}

func (m *Match) queued(q protocol.Queued) {
	m.owed = false
	m.set(Snapshot{State: Queued, Game: q.Game, Mode: q.Mode, Since: m.cfg.Local(q.Since)})
}

func (m *Match) set(s Snapshot) {
	s.Left = m.left
	m.s = s
	m.cfg.Publish(s)
}
