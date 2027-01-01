package page

import (
	"time"

	"strconv"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
)

// What the page of a game against the computer and that of an online game share. Their
// clocks, requests and ways to leave differ, and stay with each.

// ticker wakes what counts time down on a page with a game: the text of a
// running clock, the seconds left to answer a request or to come back. Each of
// them calls now as it computes what it shows. The timer runs only while
// someone reads: a game without a clock, one that is over, a clock that stands
// set none, and the first reader after a pause starts it again.
//
// It refreshes what is seen and nothing else: the clocks themselves are the
// core's and the server's and run whatever the page does. So it rests while
// the page is not to be seen (another page lies over it in the router, nothing
// of the window shows, or the app is in the background), and what it wakes is computed anew from the
// time of day the moment the page shows again. A panel or a dialog over the
// board hides no page.
type ticker struct {
	c    *ui.Context
	n    *ui.Signal[int]
	stop func()    // cancels the timer set; never nil
	set  bool      // a timer is set
	read bool      // someone read since the last tick
	on   bool      // the page has its game
	seen bool      // Env.seen
	from time.Time // when the page was made: the ticks fall every clockTick from then
}

// seen returns whether the page being built is to be seen, read as a signal
// is: the router shows it (no other page lies over it), something of the
// window shows, and the app is in the foreground. A panel or a dialog over
// the page hides it not. What only refreshes or hints at what is on the page
// (the clocks' ticks, the sound and the buzz of the last seconds) goes by it.
func (e Env) seen() func() bool {
	shown, away, hidden := e.Shown, e.Away, ui.Current().WindowHidden()
	return func() bool {
		return (shown == nil || shown()) && !hidden.Get() && (away == nil || !away.Get())
	}
}

// newTicker makes the ticker of the page being built; seen is Env.seen.
func newTicker(seen func() bool) *ticker {
	t := &ticker{c: ui.Current(), n: ui.NewSignal(0), stop: func() {}, on: true}
	t.from = t.c.Now()
	t.seen = ui.Untrack(seen)
	ui.Watch(seen, func(now, _ bool) {
		t.seen = now
		t.halt()
		if now {
			// Back in sight: the readers compute from the time it is now, and
			// the first of them that still counts down starts the timer.
			t.read = false
			t.n.Update(func(n int) int { return n + 1 })
		}
	})
	ui.OnCleanup(func() { t.halt() })
	return t
}

// now wakes its reader at the next tick, and at every tick for as long as the
// reader reads again.
func (t *ticker) now() {
	t.n.Get()
	t.read = true
	if t.on && t.seen && !t.set {
		t.arm()
	}
}

func (t *ticker) arm() {
	t.set = true
	// At the moments the ticks always fell, whenever the timer starts: a clock
	// shows the same second at the same time as when it ticked without rest.
	t.stop = t.c.After(clockTick-t.c.Now().Sub(t.from)%clockTick, t.tick)
}

func (t *ticker) tick() {
	t.set = false
	if !t.read || !t.on || !t.seen {
		return // nobody counts down, or nobody sees it: no timer until someone does
	}
	// Set before the readers run again, so that the ticks keep their pace.
	t.read = false
	t.arm()
	t.n.Update(func(n int) int { return n + 1 })
}

func (t *ticker) halt() {
	t.stop()
	t.set = false
}

// follow goes by whether the page's game is active and was before, and returns active: the
// page stays a while after it is left, with the last clock, which must not go on.
func (t *ticker) follow(active, was bool) bool {
	t.on = active
	switch {
	case !active:
		t.halt()
	case !was:
		// The page has a game again: what it shows is counted from now.
		t.halt()
		t.read = false
		t.n.Update(func(n int) int { return n + 1 })
	}
	return active
}

// showEnd shows the result once the game is over and its seal has been seen, and shuts what
// the end finds open: the game may end on time under the menu or a question about ending it.
func showEnd(res *ending, over func() bool, status func() rules.Status, save *saveGame, menu *ui.Signal[bool], exit *exits) {
	show := afterSeal(res.over)
	ui.Watch(over, func(now, _ bool) {
		show(now, status())
		if now {
			save.reset() // a new game ended
			menu.Set(false)
			exit.shut()
		}
	})
}

// playBoard is the board of the game while the core has it.
func playBoard(e Env, active func() bool, shown func() board.Snapshot, tap func(rules.Square), urgent func() int, idle func() bool, input func() int) {
	ui.Show(active, func() {
		component.GameBoard(shown, e.Skin.Get, func() bool { return e.Settings.Get().Coordinates }, tap, e.Lifted, e.Landed, e.Refused, urgent, input).IgnoreInput(idle)
		component.BoardGlow(e.Skin.Get, urgent)
	})
}

// review opens the replay of the local record the finished game became, over the game's
// page: Back there returns to the result, and a friend game's room is not left. The game just
// kept is the newest record: on the first page, which the replay reads. id 0 is no record.
func review(e Env, id int) {
	if id != 0 {
		e.Core.ShowRecords(0)
		e.Core.ReplayRecord(id)
		e.Open(core.PageRecords, strconv.Itoa(id))
	}
}

// outcome is how a game that is over ended for the player of you.
func outcome(isDrawn bool, winner, you rules.Color) int {
	switch {
	case isDrawn:
		return drawn
	case winner == you:
		return won
	}
	return lost
}

// whoseTurn is the line that says whether the user is to move.
func whoseTurn(user bool) string {
	if user {
		return locales.YourTurn()
	}
	return locales.TheirTurn()
}

// lastItems are the lower items of the game menu: the settings, resigning and leaving.
func lastItems(setting *ui.Signal[bool], over func() bool, exit *exits, leave func()) []menuItem {
	return []menuItem{
		{icon: gearIcon, label: locales.GameSettings, do: func() { setting.Set(true) }},
		{icon: resignIcon, label: locales.Resign, danger: true, off: func() string {
			if over() {
				return locales.GameEnded()
			}
			return ""
		}, do: func() { exit.may(exit.resigning) }},
		{icon: logOutIcon, label: locales.Leave, danger: true, do: leave},
	}
}
