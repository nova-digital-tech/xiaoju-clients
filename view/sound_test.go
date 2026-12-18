package view

import (
	"slices"
	"testing"
	"time"

	"github.com/nova-digital-tech/xiaoju-clients/core/settings"
)

// fakeSounds records what the listener asks of the move sound.
type fakeSounds struct{ calls []string }

func (f *fakeSounds) move(time.Time) { f.calls = append(f.calls, "move") }
func (f *fakeSounds) clear()         { f.calls = append(f.calls, "clear") }

// A piece landing plays the move sound while the switch is on, also right
// after it changes; turning it off forgets the moves not sounded yet.
func TestMoveSound(t *testing.T) {
	fs := &fakeSounds{}
	old := moveSounds
	moveSounds = fs
	t.Cleanup(func() { moveSounds = old })
	f, a, tt := start(t)
	want := func(calls ...string) {
		t.Helper()
		if !slices.Equal(fs.calls, calls) {
			t.Fatalf("calls %q, want %q", fs.calls, calls)
		}
		fs.calls = nil
	}
	publishSettings(f, tt, settings.Snapshot{MoveSound: true})
	a.env.Landed(time.Now())
	want("move")
	publishSettings(f, tt, settings.Snapshot{MoveSound: false})
	a.env.Landed(time.Now())
	want("clear")
	publishSettings(f, tt, settings.Snapshot{MoveSound: true})
	a.env.Landed(time.Now())
	want("move")
}

// The real sound is short, and a burst of moves costs little.
func TestMoveSoundIsShort(t *testing.T) {
	if d := moveSound().Duration(); d <= 0 || d > 100*time.Millisecond {
		t.Fatalf("the move sound lasts %v", d)
	}
	start := time.Now()
	for range 20 {
		lazyKnocker{}.move(time.Now())
	}
	if d := time.Since(start); d > 100*time.Millisecond {
		t.Fatalf("20 moves took %v", d)
	}
}

// fakeKnock is a knock the output plays from start: heard is how much of it
// was heard.
type fakeKnock struct {
	start time.Duration // on the test's clock
	heard time.Duration
}

func (f *fakeKnock) Position() time.Duration { return f.heard }

// knockTest is a knocker with fake knocks, a fake clock and timers the test
// fires.
type knockTest struct {
	t      *testing.T
	k      *knocker
	clock  time.Duration
	knocks []*fakeKnock
	timers []func()
}

const gap = 60 * time.Millisecond

func newKnockTest(t *testing.T) *knockTest {
	kt := &knockTest{t: t}
	kt.k = &knocker{
		play: func() voice {
			f := &fakeKnock{start: kt.clock}
			kt.knocks = append(kt.knocks, f)
			return f
		},
		gap:   gap,
		after: func(_ time.Duration, f func()) { kt.timers = append(kt.timers, f) },
		now:   func() time.Time { return time.Unix(0, 0).Add(kt.clock) },
	}
	return kt
}

// wait moves the clock on by d; the output plays the last knock along if
// playing, then the timers set so far fire.
func (kt *knockTest) wait(d time.Duration, playing bool) {
	kt.clock += d
	if n := len(kt.knocks); playing && n > 0 {
		kt.knocks[n-1].heard = min(kt.knocks[n-1].heard+d, gap)
	}
	ts := kt.timers
	kt.timers = nil
	for _, f := range ts {
		f()
	}
}

func (kt *knockTest) want(knocks, timers int) {
	kt.t.Helper()
	if len(kt.knocks) != knocks || len(kt.timers) != timers {
		kt.t.Fatalf("%d knocks and %d timers, want %d and %d", len(kt.knocks), len(kt.timers), knocks, timers)
	}
}

// Three moves before the first knock is mixed: three knocks, each started
// once the one before was heard in full.
func TestKnocksOnePerMove(t *testing.T) {
	kt := newKnockTest(t)
	for range 3 {
		kt.k.move(kt.k.now())
	}
	kt.want(1, 1)
	for range 20 {
		kt.wait(gap/4, true)
	}
	kt.want(3, 0)
	for i := 1; i < 3; i++ {
		if d := kt.knocks[i].start - kt.knocks[i-1].start; d < gap {
			t.Errorf("knock %d starts %v after the one before", i, d)
		}
	}
}

// Fifteen moves at once: knocks play one after another, none starts later than
// maxDelay after its move, and the moves that cannot are not sounded.
func TestKnockBurstKeepsUp(t *testing.T) {
	kt := newKnockTest(t)
	for range 15 {
		kt.k.move(kt.k.now())
	}
	for range 80 {
		kt.wait(gap/4, true)
	}
	if n := len(kt.knocks); n < 8 || n == 15 {
		t.Fatalf("%d knocks for 15 moves at once", n)
	}
	for i, f := range kt.knocks {
		if f.start > maxDelay {
			t.Errorf("knock %d starts %v after its move", i, f.start)
		}
		if i > 0 && f.start-kt.knocks[i-1].start < gap {
			t.Errorf("knock %d overlaps the one before", i)
		}
	}
	kt.want(len(kt.knocks), 0)
}

// The deadline is each move's own: moves 40 ms apart fall behind by 20 ms a
// knock, so all six sound, the last 100 ms after its move.
func TestKnockDeadlineIsPerMove(t *testing.T) {
	kt := newKnockTest(t)
	var made []time.Duration
	for i := range 24 {
		if i%4 == 0 && len(made) < 6 {
			made = append(made, kt.clock)
			kt.k.move(kt.k.now())
		}
		kt.wait(10*time.Millisecond, true)
	}
	for range 40 {
		kt.wait(gap/4, true)
	}
	kt.want(6, 0)
	for i, f := range kt.knocks {
		if d := f.start - made[i]; d > maxDelay {
			t.Errorf("knock %d starts %v after its move", i, d)
		}
	}
}

// While the output does not play, no second knock starts; a move waiting
// longer than maxDelay is dropped, and once the output plays again a new
// move sounds after the knock before was heard.
func TestKnocksStaySerialWhileOutputWaits(t *testing.T) {
	kt := newKnockTest(t)
	kt.k.move(kt.k.now())
	kt.k.move(kt.k.now())
	for kt.clock <= maxDelay {
		kt.want(1, 1)
		kt.wait(gap/4, false)
	}
	kt.want(1, 0) // dropped, not played over the first
	kt.wait(gap, true)
	kt.k.move(kt.k.now())
	kt.want(2, 0)
}

// Turning the switch off forgets a move waiting: no knock when its timer
// fires, nor after the switch is on again.
func TestKnockClear(t *testing.T) {
	kt := newKnockTest(t)
	kt.k.move(kt.k.now())
	kt.k.move(kt.k.now())
	kt.want(1, 1)
	kt.k.clear()
	kt.wait(gap, true)
	kt.want(1, 0)
	kt.wait(gap, true)
	kt.want(1, 0)
}

// The deadline runs from when the move reached the board, not from when its
// piece landed: the other side's piece lands 450 ms after its move and still
// sounds; one that waits for the knock before it sounds while it is within
// maxDelay of its move, and not after.
func TestKnockDeadlineFromArrival(t *testing.T) {
	kt := newKnockTest(t)
	ago := func(d time.Duration) time.Time { return kt.k.now().Add(-d) }
	kt.k.move(ago(450 * time.Millisecond))
	kt.want(1, 0)
	kt.wait(gap, true)
	kt.k.move(ago(maxDelay + time.Millisecond))
	kt.want(1, 0) // too late to sound at all
	kt.k.move(ago(0))
	kt.k.move(ago(maxDelay - gap - gap/2)) // waits a knock, then still in time
	kt.k.move(ago(maxDelay - gap/2))       // waits two knocks: too late
	for range 20 {
		kt.wait(gap/4, true)
	}
	kt.want(3, 0)
}
