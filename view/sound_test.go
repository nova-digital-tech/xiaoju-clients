package view

import (
	"testing"
	"time"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/settings"
)

// A move or a capture, of either side, plays the move sound while the switch
// is on, also right after it changes; check and the end of the game do not.
func TestMoveSound(t *testing.T) {
	played := 0
	old := playMove
	playMove = func() { played++ }
	t.Cleanup(func() { playMove = old })
	f, _, tt := start(t)
	wantPlayed := func(want int) {
		t.Helper()
		if played != want {
			t.Fatalf("played %d times, want %d", played, want)
		}
	}
	publishSettings(f, tt, settings.Snapshot{MoveSound: true})
	for _, k := range []core.BoardEventKind{core.BoardMove, core.BoardCapture, core.BoardCheck, core.BoardEnd} {
		notify(f, tt, core.BoardEvent{Kind: k})
	}
	wantPlayed(2)
	publishSettings(f, tt, settings.Snapshot{MoveSound: false})
	notify(f, tt, core.BoardEvent{Kind: core.BoardMove})
	wantPlayed(2)
	publishSettings(f, tt, settings.Snapshot{MoveSound: true})
	notify(f, tt, core.BoardEvent{Kind: core.BoardMove})
	wantPlayed(3)
}

// The real sound is short, and a burst of moves costs little.
func TestMoveSoundIsShort(t *testing.T) {
	if d := moveSound().Duration(); d <= 0 || d > 100*time.Millisecond {
		t.Fatalf("the move sound lasts %v", d)
	}
	start := time.Now()
	for range 20 {
		playMove()
	}
	if d := time.Since(start); d > 100*time.Millisecond {
		t.Fatalf("20 moves took %v", d)
	}
}

// fakeKnock is a knock that the test hears by setting heard.
type fakeKnock struct{ heard time.Duration }

func (f *fakeKnock) Position() time.Duration { return f.heard }

// knockTest is a knocker with fake knocks and timers the test fires.
type knockTest struct {
	k      *knocker
	knocks []*fakeKnock
	timers []func()
}

func newKnockTest() *knockTest {
	kt := &knockTest{}
	kt.k = &knocker{
		play:  func() voice { f := &fakeKnock{}; kt.knocks = append(kt.knocks, f); return f },
		gap:   60 * time.Millisecond,
		after: func(_ time.Duration, f func()) { kt.timers = append(kt.timers, f) },
	}
	return kt
}

// fire runs the timers set so far.
func (kt *knockTest) fire() {
	ts := kt.timers
	kt.timers = nil
	for _, f := range ts {
		f()
	}
}

func (kt *knockTest) want(t *testing.T, knocks, timers int) {
	t.Helper()
	if len(kt.knocks) != knocks || len(kt.timers) != timers {
		t.Fatalf("%d knocks and %d timers, want %d and %d", len(kt.knocks), len(kt.timers), knocks, timers)
	}
}

// Two moves before the first knock is heard: the first is not cut, the
// second starts once the first was heard in full.
func TestKnocksDoNotCutEachOther(t *testing.T) {
	kt := newKnockTest()
	kt.k.move()
	kt.k.move() // nothing of the first was mixed yet
	kt.want(t, 1, 1)
	kt.knocks[0].heard = 30 * time.Millisecond
	kt.fire()
	kt.want(t, 1, 1) // half heard: the second still waits
	kt.knocks[0].heard = 60 * time.Millisecond
	kt.fire()
	kt.want(t, 2, 0)
	kt.knocks[1].heard = 60 * time.Millisecond
	kt.k.move() // the one before was heard: plays at once
	kt.want(t, 3, 0)
}

// A burst joins the move already waiting instead of building a backlog.
func TestKnockBurstIsBounded(t *testing.T) {
	kt := newKnockTest()
	for range 10 {
		kt.k.move()
	}
	kt.want(t, 1, 1)
	kt.knocks[0].heard = 60 * time.Millisecond
	kt.fire()
	kt.want(t, 2, 0)
}

// A knock the output never plays holds the next one back for a few waits only.
func TestKnockWaitIsBounded(t *testing.T) {
	kt := newKnockTest()
	kt.k.move()
	kt.k.move()
	for range maxTries {
		kt.want(t, 1, 1)
		kt.fire()
	}
	kt.want(t, 2, 0)
}
