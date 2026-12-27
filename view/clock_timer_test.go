package view

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/nova-digital-tech/xiaoju-clients/core/local"
	"math"
	"testing"
	"time"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/online"
)

// wantTimers fails unless the window has n timers set once what goes on (a
// move's animation, the seal of an end) is over.
func wantTimers(t *testing.T, tt interface{ Timers() int }, when string, n int) {
	t.Helper()
	if got := tt.Timers(); got != n {
		t.Errorf("%s: %d timers, want %d", when, got, n)
	}
}

// The home page at rest wakes nothing.
func TestHomeSetsNoTimer(t *testing.T) {
	f, _, tt := start(t)
	notify(f, tt, core.Navigate{To: core.PageHome})
	tt.Advance(5 * time.Second)
	wantTimers(t, tt, "the home page at rest", 0)
}

// A game against the computer keeps a timer for its clock only while a clock
// runs: none without a time limit, none once the game is over, one again for
// the next game, none after the page is left.
func TestComputerClockTimer(t *testing.T) {
	_, a, tt := openGame(t, userGame())
	tt.Advance(3 * time.Second)
	wantTimers(t, tt, "a game without a time limit", 0)

	timed := userGame()
	timed.Timed = true
	timed.Clock.Ms = [2]int64{600000, 600000}
	timed.Clock.Running, timed.Clock.Turn = true, rules.Red
	a.Local.Set(timed)
	tt.Advance(3 * time.Second)
	wantTimers(t, tt, "a game with a clock running", 1)
	wantText(t, tt, "9:58") // the last tick fell just short of three seconds
	tt.Advance(10 * time.Second)
	wantText(t, tt, "9:48") // and it keeps its pace
	if d, ok := tt.NextTimer(); !ok || d > 250*time.Millisecond {
		t.Errorf("the next tick is %v away, want within 250ms", d)
	}

	// The computer thinks: the clock of the other side runs.
	timed.Clock.Turn = rules.Black
	a.Local.Set(timed)
	tt.Advance(2 * time.Second)
	wantTimers(t, tt, "the other side's clock running", 1)

	over := timed
	over.Clock.Running = false
	over.Board.Status = rules.Status{Over: true, Winner: rules.Red, Reason: rules.ReasonCheckmate}
	a.Local.Set(over)
	tt.Advance(6 * time.Second) // the seal, then the result
	wantTimers(t, tt, "the result of a timed game", 0)
	click(t, tt, "看棋盘")
	tt.Advance(3 * time.Second)
	wantTimers(t, tt, "the board looked at after the end", 0)

	a.Local.Set(timed) // another game
	tt.Advance(3 * time.Second)
	wantTimers(t, tt, "the next game", 1)

	// Under another page, then back.
	a.Router.Push("/settings")
	tt.Advance(3 * time.Second)
	a.Router.Back()
	tt.Advance(2 * time.Second)
	wantTimers(t, tt, "back from another page", 1)

	a.Local.Set(over)
	tt.Advance(6 * time.Second)
	a.Router.Back()
	tt.Advance(3 * time.Second)
	wantPath(t, a, "/home")
	wantTimers(t, tt, "after the page was left", 0)
}

// An online game: a timer while a clock runs, while a request waits for its
// answer, while the connection is lost; none when the clocks stand and when
// the game is over.
func TestOnlineClockTimer(t *testing.T) {
	g := onlineGame()
	f, a, tt := openOnline(t, g)
	tt.Advance(3 * time.Second)
	wantTimers(t, tt, "before the first move, the clocks standing", 0)

	now := a.window.Now().UnixMilli()
	run := g
	run.Clock = online.Clock{Ms: [2]int64{600000, 600000}, Running: true, Active: rules.Red, Deadline: now + 60000}
	publishOnline(f, tt, run)
	tt.Advance(9 * time.Second)
	wantTimers(t, tt, "a clock running", 1)
	wantText(t, tt, "9:51")

	// The opponent asks for a draw while the clocks stand: the seconds left
	// to answer count down.
	ask := g
	ask.Asking, ask.Pending = true, online.Ask{Kind: online.AskDraw, From: rules.Black, ExpiresAt: a.window.Now().UnixMilli() + 15000}
	publishOnline(f, tt, ask)
	wantText(t, tt, "剩余 15 秒")
	tt.Advance(4 * time.Second)
	wantTimers(t, tt, "a request waiting", 1)
	wantText(t, tt, "剩余 11 秒")
	publishOnline(f, tt, g)
	tt.Advance(3 * time.Second)
	wantTimers(t, tt, "the request answered", 0)

	// The connection lost: the clock stands, the seconds to come back count.
	lost := run
	lost.Reconnecting = true
	publishOnline(f, tt, lost)
	tt.Advance(3 * time.Second)
	wantTimers(t, tt, "the connection lost", 1)
	publishOnline(f, tt, run)
	tt.Advance(2 * time.Second)
	wantTimers(t, tt, "the connection back", 1)

	over := g
	over.Over = true
	over.Board.Status = rules.Status{Over: true, Winner: rules.Red, Reason: rules.ReasonCheckmate}
	publishOnline(f, tt, over)
	tt.Advance(6 * time.Second)
	wantTimers(t, tt, "the result", 0)
}

// timedGame is a game against the computer with Red's clock running from ten
// minutes.
func timedGame() local.Snapshot {
	g := userGame()
	g.Timed = true
	g.Clock.Ms = [2]int64{600000, 600000}
	g.Clock.Running, g.Clock.Turn = true, rules.Red
	return g
}

// quiet fails unless, over the next d, the window has no timer at any tick
// and runs no binding: nothing refreshes what nobody sees.
func quiet(t *testing.T, tt *ui.Tester, when string, d time.Duration) {
	t.Helper()
	before := tt.Stats()
	for range int(d / (250 * time.Millisecond)) {
		if n := tt.Timers(); n != 0 {
			t.Fatalf("%s: %d timers", when, n)
		}
		tt.Advance(250 * time.Millisecond)
	}
	if n := tt.Stats().Bindings - before.Bindings; n != 0 {
		t.Errorf("%s: %d bindings ran in %v, want none", when, n, d)
	}
}

// clockLeft is the seconds the running clock shows: the least of the clocks
// in the window.
func clockLeft(t *testing.T, tt *ui.Tester) int {
	t.Helper()
	least := -1
	for _, text := range tt.Texts() {
		var m, sec int
		if n, _ := fmt.Sscanf(text, "%d:%d", &m, &sec); n == 2 && fmt.Sprintf("%d:%02d", m, sec) == text {
			if left := 60*m + sec; least < 0 || left < least {
				least = left
			}
		}
	}
	if least < 0 {
		t.Fatalf("no clock among %q", tt.Texts())
	}
	return least
}

// secondsLeft is the number in the text "剩余 n 秒".
func secondsLeft(t *testing.T, tt *ui.Tester) int {
	t.Helper()
	for _, text := range tt.Texts() {
		var n int
		if k, _ := fmt.Sscanf(text, "剩余 %d 秒", &n); k == 1 {
			return n
		}
	}
	t.Fatalf("no seconds left among %q", tt.Texts())
	return 0
}

// watch notes what a countdown shows now, and returns a check that it shows,
// later, as much less as time went by on the window's clock: within a second,
// which is what a text in whole seconds can tell. What a click, a page coming
// in or a frame takes is counted with the rest.
func watch(t *testing.T, a *App, tt *ui.Tester, read func(*testing.T, *ui.Tester) int) func(when string) {
	t.Helper()
	from, at := read(t, tt), a.window.Now()
	return func(when string) {
		t.Helper()
		gone := a.window.Now().Sub(at).Seconds()
		if got := read(t, tt); math.Abs(float64(from-got)-gone) > 1 {
			t.Errorf("%s: shows %d s, %.1f s after it showed %d", when, got, gone, from)
		}
	}
}

// While another page lies over the game, its clock refreshes nothing: no
// timer, no binding. The clock itself goes on, and shows the right time once
// the page is back, with one timer.
func TestClockRestsUnderAnotherPage(t *testing.T) {
	_, a, tt := openGame(t, timedGame())
	tt.Advance(3 * time.Second)
	wantTimers(t, tt, "the game shown", 1)
	right := watch(t, a, tt, clockLeft)
	for range 3 {
		a.Router.Push("/settings")
		tt.Advance(time.Second) // the page comes in
		quiet(t, tt, "under the settings", 10*time.Second)
		a.Router.Back()
		tt.Frame()
		right("the moment the game is back")
		tt.Advance(time.Second) // the page comes back
		right("a second after")
		wantTimers(t, tt, "back on the game", 1)
	}
}

// The same with nothing of the window showing (minimized, covered, the app in
// the background), and through many such turns.
func TestClockRestsInAHiddenWindow(t *testing.T) {
	_, a, tt := openGame(t, timedGame())
	tt.Advance(3 * time.Second)
	right := watch(t, a, tt, clockLeft)
	for range 5 {
		tt.SetWindowHidden(true)
		quiet(t, tt, "hidden", 10*time.Second)
		tt.SetWindowHidden(false)
		right("the moment the window shows")
		wantTimers(t, tt, "shown again", 1)
		tt.Advance(time.Second)
		wantTimers(t, tt, "a second after", 1)
		right("a second after")
	}
	// Hidden and shown at once, again and again: still one timer.
	for range 20 {
		tt.SetWindowHidden(true)
		tt.SetWindowHidden(false)
	}
	wantTimers(t, tt, "after twenty quick turns", 1)
	tt.Advance(time.Second)
	right("after twenty quick turns")
}

// A panel over the board hides no page: the clock goes on under the menu.
func TestClockRunsUnderAPanel(t *testing.T) {
	_, a, tt := openGame(t, timedGame())
	tt.Advance(3 * time.Second)
	right := watch(t, a, tt, clockLeft)
	click(t, tt, "棋局菜单")
	before := tt.Stats()
	tt.Advance(5 * time.Second)
	wantTimers(t, tt, "under the menu", 1)
	right("under the menu")
	if tt.Stats().Bindings == before.Bindings {
		t.Error("nothing was refreshed under the menu")
	}
}

// An online game hidden while its clock runs, while a request waits and while
// the connection is lost: nothing refreshes, and the seconds shown on return
// are those left by the time of day, not those of when it was hidden.
func TestOnlineCountdownsAfterHiding(t *testing.T) {
	g := onlineGame()
	f, a, tt := openOnline(t, g)
	now := a.window.Now().UnixMilli()
	run := g
	run.Clock = online.Clock{Ms: [2]int64{600000, 600000}, Running: true, Active: rules.Red, Deadline: now + 60000}
	publishOnline(f, tt, run)
	right := watch(t, a, tt, clockLeft)
	tt.SetWindowHidden(true)
	quiet(t, tt, "an online game hidden", 9*time.Second)
	tt.SetWindowHidden(false)
	right("the moment the window shows")
	wantTimers(t, tt, "shown again", 1)
	tt.Advance(time.Second)
	right("a second after")

	ask := g
	ask.Asking, ask.Pending = true, online.Ask{Kind: online.AskDraw, From: rules.Black, ExpiresAt: a.window.Now().UnixMilli() + 15000}
	publishOnline(f, tt, ask)
	right = watch(t, a, tt, secondsLeft)
	tt.SetWindowHidden(true)
	quiet(t, tt, "a request waiting, hidden", 4*time.Second)
	tt.SetWindowHidden(false)
	right("the request, the moment the window shows")
	wantTimers(t, tt, "the request shown again", 1)
	tt.Advance(2 * time.Second)
	right("the request, two seconds after")
	publishOnline(f, tt, g)

	lost := run
	lost.Reconnecting = true
	publishOnline(f, tt, lost)
	a.Router.Push("/settings")
	tt.Advance(time.Second)
	quiet(t, tt, "the connection lost, under another page", 5*time.Second)
	a.Router.Back()
	tt.Advance(time.Second)
	wantTimers(t, tt, "the connection lost, shown again", 1)
}

// Entered and left many times: no timer stays behind.
func TestClockTimersOverManyGames(t *testing.T) {
	f, a, tt := openGame(t, timedGame())
	for range 30 {
		tt.Advance(time.Second)
		wantTimers(t, tt, "in a timed game", 1)
		notify(f, tt, core.Navigate{To: core.PageHome})
		tt.Advance(time.Second)
		wantTimers(t, tt, "on the home page", 0)
		a.Local.Set(timedGame())
		notify(f, tt, core.Navigate{To: core.PageGame, Arg: "computer"})
	}
}

// away puts the app in the background as the system's notice does, back
// brings it to the foreground; the window's own state is left as it is.
func goAway(a *App, tt *ui.Tester) {
	a.suspended()
	tt.Frame()
}

func comeBack(a *App, tt *ui.Tester) {
	a.resumed()
	tt.Frame()
}

// The app in the background, which the window does not always tell: the clock
// refreshes nothing, and is right with one timer the moment the app is back.
func TestClockRestsWhileTheAppIsAway(t *testing.T) {
	_, a, tt := openGame(t, timedGame())
	tt.Advance(3 * time.Second)
	wantTimers(t, tt, "the game shown", 1)
	right := watch(t, a, tt, clockLeft)
	for range 3 {
		goAway(a, tt)
		quiet(t, tt, "the app away", 10*time.Second)
		comeBack(a, tt)
		right("the moment the app is back")
		wantTimers(t, tt, "back", 1)
		tt.Advance(time.Second)
		wantTimers(t, tt, "a second after", 1)
		right("a second after")
	}
	for range 20 {
		a.suspended()
		a.resumed()
		goAway(a, tt)
		comeBack(a, tt)
	}
	wantTimers(t, tt, "after many quick turns", 1)
	tt.Advance(time.Second)
	wantTimers(t, tt, "a second after many quick turns", 1)
	right("after many quick turns")

	// Away and hidden, then back with the window still hidden.
	goAway(a, tt)
	tt.SetWindowHidden(true)
	quiet(t, tt, "away and hidden", 3*time.Second)
	comeBack(a, tt)
	quiet(t, tt, "back, the window still hidden", 3*time.Second)
	tt.SetWindowHidden(false)
	right("the window shown")
	wantTimers(t, tt, "the window shown", 1)

	// Away under another page, then back with that page still over the game.
	a.Router.Push("/settings")
	tt.Advance(time.Second)
	goAway(a, tt)
	quiet(t, tt, "away under the settings", 3*time.Second)
	comeBack(a, tt)
	quiet(t, tt, "back, still under the settings", 3*time.Second)
	a.Router.Back()
	tt.Frame()
	right("the moment the game is back")
	tt.Advance(time.Second)
	wantTimers(t, tt, "the game back", 1)
	right("the game back")
}

// A game without a clock sets no timer through any of it.
func TestUntimedGameAwayAndBack(t *testing.T) {
	_, a, tt := openGame(t, userGame())
	tt.Advance(2 * time.Second)
	wantTimers(t, tt, "an untimed game", 0)
	goAway(a, tt)
	quiet(t, tt, "an untimed game, away", 3*time.Second)
	comeBack(a, tt)
	tt.Advance(2 * time.Second)
	wantTimers(t, tt, "an untimed game, back", 0)
}

// An online game with the app away, its clock running and the connection
// lost: nothing refreshes, and the time shown on return is the time of day's.
func TestOnlineCountdownsWhileAway(t *testing.T) {
	g := onlineGame()
	f, a, tt := openOnline(t, g)
	run := g
	run.Clock = online.Clock{Ms: [2]int64{600000, 600000}, Running: true, Active: rules.Red, Deadline: a.window.Now().UnixMilli() + 60000}
	publishOnline(f, tt, run)
	right := watch(t, a, tt, clockLeft)
	goAway(a, tt)
	quiet(t, tt, "an online game, away", 9*time.Second)
	comeBack(a, tt)
	right("the moment the app is back")
	wantTimers(t, tt, "back", 1)

	lost := run
	lost.Reconnecting = true
	publishOnline(f, tt, lost)
	goAway(a, tt)
	quiet(t, tt, "the connection lost, away", 5*time.Second)
	comeBack(a, tt)
	tt.Advance(time.Second)
	wantTimers(t, tt, "the connection lost, back", 1)
}
