package match

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/nova-digital-tech/xiaoju-clients/core/conn"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
)

// env records what the module publishes and holds the requests it sent, for
// the test to answer when it chooses.
type env struct {
	m      *Match
	states []State
	toasts []string
	sent   []string
	done   []conn.Done
}

func newEnv() *env {
	e := &env{}
	e.m = New(Config{
		Request: func(m conn.Request, done conn.Done) {
			switch m := m.(type) {
			case *protocol.Match:
				e.sent = append(e.sent, m.Type+" "+m.Game+" "+m.Mode)
			case *protocol.Head:
				e.sent = append(e.sent, m.Type)
			}
			e.done = append(e.done, done)
		},
		Local:   time.UnixMilli,
		Publish: func(s Snapshot) { e.states = append(e.states, s.State) },
		Toast:   func(code string) { e.toasts = append(e.toasts, code) },
	})
	return e
}

func (e *env) check(t *testing.T, states []State, toasts ...string) {
	t.Helper()
	if !reflect.DeepEqual(e.states, states) || !reflect.DeepEqual(e.toasts, toasts) {
		t.Errorf("states %v toasts %q, want %v %q", e.states, e.toasts, states, toasts)
	}
}

func queued(t *testing.T) *env {
	e := newEnv()
	e.m.Start("jieqi", "free")
	e.m.Start("xiangqi", "rated") // ignored: already starting
	e.done[0]([]byte(`{"type":"queued","re":"c1","game":"jieqi","mode":"free","since":5000}`), nil)
	if e.m.s != (Snapshot{Queued, "jieqi", "free", time.UnixMilli(5000)}) || fmt.Sprint(e.sent) != "[match jieqi free]" {
		t.Fatalf("snapshot %+v sent %v", e.m.s, e.sent)
	}
	return e
}

var inGame = &protocol.Error{Code: "already-in-game"}

func TestCancel(t *testing.T) {
	e := queued(t)
	e.m.Cancel()
	e.m.Cancel() // ignored: already cancelling
	e.done[1]([]byte(`{"type":"match-cancelled","re":"c2"}`), nil)
	e.check(t, []State{Starting, Queued, Cancelling, Idle})
	if fmt.Sprint(e.sent) != "[match jieqi free cancel-match]" {
		t.Errorf("sent %v", e.sent)
	}
}

// ws.md 3.2: when the pairing came first the cancel is answered
// already-in-game; the module never shows Idle before the game starts.
func TestCancelLosesToMatch(t *testing.T) {
	e := queued(t)
	e.m.Cancel()
	e.done[1](nil, inGame)
	e.check(t, []State{Starting, Queued, Cancelling, Queued})
	e.m.Matched()
	e.check(t, []State{Starting, Queued, Cancelling, Queued, Idle})

	e = queued(t)
	e.m.Cancel()
	e.m.Matched() // game-start arrives before the cancel's answer
	e.done[1](nil, inGame)
	e.check(t, []State{Starting, Queued, Cancelling, Idle})
}

func TestFailures(t *testing.T) {
	e := newEnv()
	e.m.Start("xiangqi", "rated")
	e.done[0](nil, &protocol.Error{Code: "registered-only"})
	e.check(t, []State{Starting, Idle}, "registered-only")

	e = queued(t)
	e.m.Cancel()
	e.done[1](nil, &protocol.Error{Code: "not-queued"})
	e.check(t, []State{Starting, Queued, Cancelling, Idle}, "not-queued")

	e = queued(t)
	if e.m.Resumed(protocol.Queued{Game: "jieqi", Mode: "free", Since: 5000}) {
		t.Error("a wait already known reported as new")
	}
	e.m.Reset()
	e.m.Reset() // nothing more to publish
	e.check(t, []State{Starting, Queued, Queued, Idle})
}

// A cancel that gets no answer ends the wait at once; the server is told each time a
// handshake finds the account still queued, until it answers.
func TestCancelOffline(t *testing.T) {
	still := protocol.Queued{Game: "jieqi", Mode: "free", Since: 5000}
	lost := errors.New("connection lost")
	e := queued(t)
	e.m.Cancel()
	e.done[1](nil, lost)
	for n := 2; n < 4; n++ { // the first is lost again
		if e.m.Resumed(still) || len(e.done) != n+1 || e.sent[n] != "cancel-match" {
			t.Fatalf("handshake %d: sent %v", n, e.sent)
		}
		e.done[n](nil, map[int]error{2: lost}[n])
	}
	e.check(t, []State{Starting, Queued, Cancelling, Idle})
	if !e.m.Resumed(still) {
		t.Error("a cancel already answered is sent again")
	}

	e = newEnv() // cancelled before the server answered match
	e.m.Start("jieqi", "free")
	e.m.Cancel()
	e.done[0](nil, lost)
	if e.m.Resumed(still) || len(e.done) != 2 {
		t.Errorf("sent %v", e.sent)
	}
	e.check(t, []State{Starting, Idle})
}

// An answer that arrives after the wait was reset changes nothing.
func TestLateAnswerDropped(t *testing.T) {
	e := newEnv()
	e.m.Start("xiangqi", "free")
	e.m.Reset()
	e.done[0]([]byte(`{"type":"queued","game":"xiangqi","mode":"free","since":1}`), nil)
	e.check(t, []State{Starting, Idle})
	if !e.m.Resumed(protocol.Queued{Game: "xiangqi", Mode: "free", Since: 1}) {
		t.Error("a wait found by the handshake not reported as new")
	}
}

// A cancel tapped before the server answered match is sent once it has.
func TestCancelWhileStarting(t *testing.T) {
	e := newEnv()
	e.m.Start("xiangqi", "free")
	e.m.Cancel()
	if len(e.done) != 1 {
		t.Fatalf("cancel sent before queued: %v", e.sent)
	}
	e.done[0]([]byte(`{"type":"queued","game":"xiangqi","mode":"free","since":1}`), nil)
	if fmt.Sprint(e.sent) != "[match xiangqi free cancel-match]" {
		t.Fatalf("sent %v", e.sent)
	}
	e.done[1]([]byte(`{"type":"match-cancelled"}`), nil)
	e.check(t, []State{Starting, Queued, Cancelling, Idle})

	// A match that fails forgets the cancel: the next one is not cancelled.
	e = newEnv()
	e.m.Start("xiangqi", "rated")
	e.m.Cancel()
	e.done[0](nil, &protocol.Error{Code: "registered-only"})
	e.m.Start("xiangqi", "free")
	e.done[1]([]byte(`{"type":"queued","game":"xiangqi","mode":"free","since":1}`), nil)
	e.check(t, []State{Starting, Idle, Starting, Queued}, "registered-only")
}
