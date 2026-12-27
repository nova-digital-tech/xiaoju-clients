package view

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/nova-digital-tech/xiaoju-core/clock"
	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core/local"
	"github.com/nova-digital-tech/xiaoju-clients/core/online"
	"github.com/nova-digital-tech/xiaoju-clients/core/settings"
)

// In the user's last ten seconds every other second ticks while the move sound is
// on, and a red light lies inside the board's edge; the opponent's last
// seconds do neither.
func TestCountdown(t *testing.T) {
	fs := &fakeSounds{}
	old := moveSounds
	moveSounds = fs
	t.Cleanup(func() { moveSounds = old })

	g := userGame()
	g.Timed, g.At = true, 1_000_000
	g.Clock = clock.View{Running: true, Turn: rules.Red, Ms: [2]int64{14_000, 14_000}, HasDeadline: true, Deadline: g.At + 14_000}
	f, a, tt := openGame(t, g)
	publishSettings(f, tt, settings.Snapshot{MoveSound: true, Coordinates: true})
	if len(fs.calls) != 0 {
		t.Fatalf("with more than ten seconds left: %q", fs.calls)
	}
	// Opening the page took some time: go on to the first tick, at 10, then
	// the next three seconds have one, at 8.
	for i := 0; len(fs.calls) == 0; i++ {
		if i > 40 {
			t.Fatal("no tick in the last ten seconds")
		}
		tt.Advance(100 * time.Millisecond)
	}
	tt.Advance(3 * time.Second)
	if want := []string{"count", "count"}; !slices.Equal(fs.calls, want) {
		t.Errorf("calls %q, want %q", fs.calls, want)
	}
	if box, ok := tt.Find("棋盘"); !ok {
		t.Fatal("no board")
	} else if c := tt.Image().RGBAAt(int(box.X)+5, int(box.Y+box.H/2)); c.R < c.G+25 {
		// Inside the board's left edge, at the river.
		t.Errorf("no red light at the board's edge: %v", c)
	}
	fs.calls = nil
	publishSettings(f, tt, settings.Snapshot{MoveSound: false, Coordinates: true})
	tt.Advance(time.Second)
	if slices.Contains(fs.calls, "count") {
		t.Errorf("a tick with the sound off: %q", fs.calls)
	}

	// The computer's turn, with as little time: silence.
	publishSettings(f, tt, settings.Snapshot{MoveSound: true, Coordinates: true})
	fs.calls = nil
	g.Clock.Turn, g.Clock.Ms = rules.Black, [2]int64{6_000, 5_000}
	g.Board.Turn, g.At = rules.Black, g.At+6_000
	g.Clock.Deadline = g.At + 5_000
	a.Local.Set(g)
	tt.Frame()
	tt.Advance(2 * time.Second)
	if slices.Contains(fs.calls, "count") {
		t.Errorf("the computer's last seconds tick: %q", fs.calls)
	}
}

// A game the core closed is over for its page too, which stays a while: no more ticks.
func TestNoCountdownAfterLeaving(t *testing.T) {
	fs := &fakeSounds{}
	old := moveSounds
	moveSounds = fs
	t.Cleanup(func() { moveSounds = old })

	g := userGame()
	g.Timed, g.At = true, 1_000_000
	g.Clock = clock.View{Running: true, Turn: rules.Red, Ms: [2]int64{14_000, 14_000}, HasDeadline: true, Deadline: g.At + 14_000}
	f, a, tt := openGame(t, g)
	publishSettings(f, tt, settings.Snapshot{MoveSound: true, Coordinates: true})
	a.Local.Set(local.Snapshot{})
	tt.Frame()
	tt.Advance(12 * time.Second)
	if len(fs.calls) != 0 {
		t.Errorf("ticks after the game was closed: %q", fs.calls)
	}
	// Opened again on the same page, the clock runs again.
	a.Local.Set(g)
	tt.Frame()
	tt.Advance(6 * time.Second)
	if len(fs.calls) == 0 {
		t.Error("no ticks in the game opened again")
	}
}

// hints counts the tick of the last seconds and the buzz.
type hints struct {
	fs    *fakeSounds
	buzz  int
	ticks func() int
}

func watchHints(t *testing.T) *hints {
	t.Helper()
	h := &hints{fs: &fakeSounds{}}
	oldS, oldV := moveSounds, vibrate
	moveSounds, vibrate = h.fs, func() { h.buzz++ }
	t.Cleanup(func() { moveSounds, vibrate = oldS, oldV })
	h.ticks = func() int {
		n := 0
		for _, c := range h.fs.calls {
			if c == "count" {
				n++
			}
		}
		return n
	}
	return h
}

func (h *hints) reset() { h.fs.calls, h.buzz = nil, 0 }

// unseen are the ways a game page is not to be seen, each with its way back.
var unseen = map[string]struct{ hide, show func(a *App, tt *ui.Tester) }{
	"under the settings": {
		func(a *App, tt *ui.Tester) { a.Router.Push("/settings"); tt.Advance(time.Second) },
		func(a *App, tt *ui.Tester) { a.Router.Back(); tt.Frame() },
	},
	"the window hidden": {
		func(_ *App, tt *ui.Tester) { tt.SetWindowHidden(true) },
		func(_ *App, tt *ui.Tester) { tt.SetWindowHidden(false) },
	},
	"the app away": {goAway, comeBack},
}

// The last seconds of a game nobody sees make no sound and no buzz, whatever
// snapshots come: the game itself takes them. Seen again, nothing missed is
// made up for, and the seconds that follow are heard as ever.
func TestNoCountdownUnseen(t *testing.T) {
	left := func(g local.Snapshot, at *int64, ms int64) local.Snapshot {
		*at += 1000
		g.At = *at
		g.Clock = clock.View{Running: true, Turn: rules.Red, Ms: [2]int64{ms, 60_000}, HasDeadline: true, Deadline: g.At + ms}
		return g
	}
	open := func(t *testing.T) (*hints, *App, *ui.Tester, local.Snapshot, *int64) {
		h := watchHints(t)
		g := userGame()
		g.Timed = true
		at := int64(1_000_000)
		g = left(g, &at, 60_000)
		f, a, tt := openGame(t, g)
		publishSettings(f, tt, settings.Snapshot{MoveSound: true, Vibrate: true, Coordinates: true})
		tt.Advance(time.Second)
		if h.ticks() != 0 || h.buzz != 0 {
			t.Fatalf("with a minute left: %q, %d buzzes", h.fs.calls, h.buzz)
		}
		return h, a, tt, g, &at
	}
	// Seen, also under the menu: the snapshots are heard and felt.
	for _, menu := range []bool{false, true} {
		h, a, tt, g, at := open(t)
		if menu {
			click(t, tt, "棋局菜单")
		}
		a.Local.Set(left(g, at, 8_000))
		tt.Frame()
		a.Local.Set(left(g, at, 2_000))
		tt.Frame()
		if h.ticks() != 2 || h.buzz != 1 {
			t.Fatalf("seen (menu %v), at 8 and at 2: %d ticks, %d buzzes, want 2 and 1", menu, h.ticks(), h.buzz)
		}
	}
	for name, way := range unseen {
		t.Run(name, func(t *testing.T) {
			h, a, tt, g, at := open(t)
			way.hide(a, tt)
			h.reset()
			for _, ms := range []int64{8_000, 6_000, 4_000, 2_000, 8_000, 2_000} {
				a.Local.Set(left(g, at, ms))
				tt.Frame()
				tt.Advance(300 * time.Millisecond)
			}
			if h.ticks() != 0 || h.buzz != 0 {
				t.Errorf("unseen: %d ticks, %d buzzes", h.ticks(), h.buzz)
			}
			if got := a.Local.Peek().Clock.Ms[rules.Red]; got != 2_000 {
				t.Errorf("the game has %d ms, want the last snapshot's 2000", got)
			}
			// Seen again with seconds left: at most the one second it is now.
			a.Local.Set(left(g, at, 9_500))
			tt.Frame()
			way.show(a, tt)
			if h.ticks() > 1 || h.buzz > 1 {
				t.Errorf("seen again: %d ticks and %d buzzes at once", h.ticks(), h.buzz)
			}
			h.reset()
			tt.Advance(8 * time.Second)
			if h.ticks() < 3 || h.ticks() > 5 || h.buzz < 2 || h.buzz > 3 {
				t.Errorf("the seconds after: %d ticks, %d buzzes, want those of some eight seconds", h.ticks(), h.buzz)
			}
		})
	}
}

// The same for an online game, whose clock the server sends.
func TestNoOnlineCountdownUnseen(t *testing.T) {
	for name, way := range unseen {
		t.Run(name, func(t *testing.T) {
			h := watchHints(t)
			g := onlineGame()
			f, a, tt := openOnline(t, g)
			publishSettings(f, tt, settings.Snapshot{MoveSound: true, Vibrate: true})
			left := func(ms int64) online.Snapshot {
				run := g
				run.Clock = online.Clock{Ms: [2]int64{ms, 600000}, Running: true, Active: rules.Red, Deadline: a.window.Now().UnixMilli() + ms}
				return run
			}
			publishOnline(f, tt, left(8_000))
			if h.ticks() != 1 {
				t.Fatalf("seen, at 8: %d ticks, want 1", h.ticks())
			}
			publishOnline(f, tt, left(60_000))
			way.hide(a, tt)
			h.reset()
			for _, ms := range []int64{8_000, 2_000, 6_000, 2_000} {
				f.l.Snapshot(left(ms))
				tt.Frame()
				tt.Advance(300 * time.Millisecond)
			}
			if h.ticks() != 0 || h.buzz != 0 {
				t.Errorf("unseen: %d ticks, %d buzzes", h.ticks(), h.buzz)
			}
			f.l.Snapshot(left(60_000))
			tt.Frame()
			way.show(a, tt)
			tt.Advance(time.Second)
			h.reset()
			publishOnline(f, tt, left(8_000))
			if h.ticks() != 1 {
				t.Errorf("seen again, at 8: %d ticks, want 1", h.ticks())
			}
		})
	}
}
