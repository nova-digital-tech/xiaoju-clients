package page

import (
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

// ticker wakes the text of running clocks, which read n, while the page has its game.
type ticker struct {
	c    *ui.Context
	n    *ui.Signal[int]
	stop func()
}

func newTicker() *ticker {
	t := &ticker{c: ui.Current(), n: ui.NewSignal(0)}
	t.stop = t.c.After(clockTick, t.tick)
	ui.OnCleanup(func() { t.stop() })
	return t
}

func (t *ticker) tick() {
	t.n.Update(func(n int) int { return n + 1 })
	t.stop = t.c.After(clockTick, t.tick)
}

// follow goes by whether the page's game is active and was before, and returns active: the
// page stays a while after it is left, with the last clock, which must not go on.
func (t *ticker) follow(active, was bool) bool {
	switch {
	case !active:
		t.stop()
	case !was:
		t.stop()
		t.tick()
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
func playBoard(e Env, active func() bool, shown func() board.Snapshot, tap func(rules.Square), urgent func() int) {
	ui.Show(active, func() {
		component.GameBoard(shown, e.Skin.Get, func() bool { return e.Settings.Get().Coordinates }, tap, e.Lifted, e.Landed, e.Refused, urgent)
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
