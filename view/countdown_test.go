package view

import (
	"slices"
	"testing"
	"time"

	"github.com/nova-digital-tech/xiaoju-core/clock"
	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core/local"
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
