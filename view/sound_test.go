package view

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/audio"

	"github.com/nova-digital-tech/xiaoju-clients/assets"
	"github.com/nova-digital-tech/xiaoju-clients/core/settings"
	"github.com/nova-digital-tech/xiaoju-core/rules"
)

// fakeSounds records what the listener asks of the move sound.
type fakeSounds struct{ calls []string }

func (f *fakeSounds) move()   { f.calls = append(f.calls, "move") }
func (f *fakeSounds) clear()  { f.calls = append(f.calls, "clear") }
func (f *fakeSounds) count()  { f.calls = append(f.calls, "count") }
func (f *fakeSounds) refuse() { f.calls = append(f.calls, "refuse") }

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
	a.env.Landed(false, rules.ReasonNone)
	want("move")
	publishSettings(f, tt, settings.Snapshot{MoveSound: false})
	a.env.Landed(false, rules.ReasonNone)
	want("clear")
	publishSettings(f, tt, settings.Snapshot{MoveSound: true})
	a.env.Landed(false, rules.ReasonNone)
	want("move")
}

// The recorded knock decodes and is short, the next variant is never the one
// before, every one comes up, and a burst of moves costs little.
func TestKnocks(t *testing.T) {
	s, err := audio.DecodeSound(assets.Knock)
	if err != nil {
		t.Fatal(err)
	}
	if d := s.Duration(); d < 80*time.Millisecond || d > 200*time.Millisecond {
		t.Errorf("the knock lasts %v", d)
	}
	n := len(knockSpeeds)
	seen := map[int]bool{}
	for last, k := 0, 0; k < 200; k++ {
		i := nextKnock(last, n)
		if i == last || i < 0 || i >= n {
			t.Fatalf("knock %d after %d", i, last)
		}
		seen[i], last = true, i
	}
	if len(seen) != n {
		t.Errorf("only knocks %v came up", seen)
	}
	start := time.Now()
	for range 20 {
		lazyKnocker{}.move()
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
// once the hit of the one before was heard.
func TestKnocksOnePerMove(t *testing.T) {
	kt := newKnockTest(t)
	for range 3 {
		kt.k.move()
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
// maxDelay after its piece landed, and the moves that cannot are not sounded.
func TestKnockBurstKeepsUp(t *testing.T) {
	kt := newKnockTest(t)
	for range 15 {
		kt.k.move()
	}
	for range 80 {
		kt.wait(gap/4, true)
	}
	if n := len(kt.knocks); n != int(maxDelay/gap)+1 {
		t.Fatalf("%d knocks for 15 moves at once", n)
	}
	for i, f := range kt.knocks {
		if f.start > maxDelay {
			t.Errorf("knock %d starts %v after its move", i, f.start)
		}
		if i > 0 && f.start-kt.knocks[i-1].start < gap {
			t.Errorf("knock %d starts before the hit of the one before", i)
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
			kt.k.move()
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
	kt.k.move()
	kt.k.move()
	for kt.clock <= maxDelay {
		kt.want(1, 1)
		kt.wait(gap/4, false)
	}
	kt.want(1, 0) // dropped, not played over the first
	kt.wait(gap, true)
	kt.k.move()
	kt.want(2, 0)
}

// Turning the switch off forgets a move waiting: no knock when its timer
// fires, nor after the switch is on again.
func TestKnockClear(t *testing.T) {
	kt := newKnockTest(t)
	kt.k.move()
	kt.k.move()
	kt.want(1, 1)
	kt.k.clear()
	kt.wait(gap, true)
	kt.want(1, 0)
	kt.wait(gap, true)
	kt.want(1, 0)
}

// The countdown's tick decodes and is short.
func TestCountdownSound(t *testing.T) {
	if d := theCount().Duration(); d < 100*time.Millisecond || d > 300*time.Millisecond {
		t.Errorf("the tick lasts %v", d)
	}
}

// The sound of a refused move decodes, is short, and follows the move sound's
// switch.
func TestRefusedSound(t *testing.T) {
	if d := theRefusal().Duration(); d < 50*time.Millisecond || d > 300*time.Millisecond {
		t.Errorf("the sound lasts %v", d)
	}
	fs := &fakeSounds{}
	old := moveSounds
	moveSounds = fs
	t.Cleanup(func() { moveSounds = old })
	f, a, tt := start(t)
	publishSettings(f, tt, settings.Snapshot{MoveSound: false})
	a.env.Refused()
	publishSettings(f, tt, settings.Snapshot{MoveSound: true})
	a.env.Refused()
	n := 0
	for _, c := range fs.calls {
		if c == "refuse" {
			n++
		}
	}
	if n != 1 {
		t.Errorf("sounded %d times, want once, with the switch on: %v", n, fs.calls)
	}
}
