package page

import (
	"strconv"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/core/local"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
)

// ComputerArg is the argument of the game page that shows ComputerGame; that
// of an online game is the game's id.
const ComputerArg = "computer"

var reasons = map[rules.Reason]func() string{
	rules.ReasonCheckmate:            locales.ReasonCheckmate,
	rules.ReasonStalemate:            locales.ReasonStalemate,
	rules.ReasonPerpetualCheck:       locales.ReasonPerpetualCheck,
	rules.ReasonInsufficientMaterial: locales.ReasonInsufficientMaterial,
	rules.ReasonRepetition:           locales.ReasonRepetition,
	rules.ReasonNoCaptureLimit:       locales.ReasonNoCaptureLimit,
	rules.ReasonStepLimit:            locales.ReasonStepLimit,
	rules.ReasonResign:               locales.ReasonResign,
	rules.ReasonTimeout:              locales.ReasonTimeout,
	// Ends only the server decides (api/codes.md §2).
	"quit":        locales.ReasonQuit,
	"abandoned":   locales.ReasonAbandoned,
	"draw-agreed": locales.ReasonDrawAgreed,
	"aborted":     locales.ReasonAborted,
}

// result says how a game ended and why, "" while it goes on.
func result(st rules.Status) string {
	if !st.Over {
		return ""
	}
	end := locales.RedWins
	switch {
	case st.Drawn:
		end = locales.Draw
	case st.Winner == rules.Black:
		end = locales.BlackWins
	}
	if why := reasons[st.Reason]; why != nil {
		return end() + " · " + why()
	}
	return end()
}

// ComputerGame is the game against the computer (P20): the players with their
// clocks, the pieces each has taken, the board, the game menu at the lower left
// and the result over the final board (P21). The user leaves a game under way
// only by losing it, and goes back without its result; 认输 stays on the result
// until the user plays again or goes back (product doc §12.2, §13.2).
func ComputerGame(e Env) {
	// The page keeps the game's last picture while it goes away, after the
	// core has closed the game.
	game := ui.NewSignalFunc(e.Local.Peek(), nil)
	// quitting: the user confirmed leaving, which the core has not answered.
	quitting := false
	// got is when the shown snapshot came, from which its clock counts down.
	c := ui.Current()
	got := c.Now()
	// tick wakes the clocks' text; only a running clock reads it.
	tick := ui.NewSignal(0)
	stopTick := func() {}
	var again func()
	again = func() {
		tick.Update(func(n int) int { return n + 1 })
		stopTick = c.After(clockTick, again)
	}
	stopTick = c.After(clockTick, again)
	ui.OnCleanup(func() { stopTick() })
	ui.WatchFunc(e.Local.Get, func(g, was local.Snapshot) {
		if !g.Active {
			stopTick() // the page stays a while after it is left, with the last clock
			return
		}
		if !was.Active {
			stopTick()
			again()
		}
		if st := g.Board.Status; quitting && st.Over {
			quitting = false
			// Lost and recorded by leaving: go without the result. A game that
			// ended another way first shows it.
			if st.Reason == rules.ReasonResign && !st.Drawn && g.Engine[st.Winner] {
				e.Core.CloseLocalGame()
				e.Router.Back()
				return
			}
		}
		got = c.Now()
		game.Set(g)
	}, nil)
	// clock is the main time left of a side and, with a move limit, the time
	// left for its move; empty in a game without a limit (product doc §11.1).
	clock := func(side rules.Color) (main, step string, low int) {
		g := game.Get()
		if !g.Timed {
			return "", "", 0
		}
		v, mainMs := g.Clock, g.Clock.Ms[side]
		stepMs := min(g.MoveLimit, mainMs) // a waiting side has its whole move
		if v.Running && v.Turn == side && !g.Board.Status.Over {
			tick.Get()
			spent := c.Now().Sub(got).Milliseconds()
			mainMs -= spent
			if v.HasDeadline {
				stepMs = v.Deadline - g.At - spent // when the side loses on time
				low = lastSeconds(stepMs)
			} else {
				low = lastSeconds(mainMs)
			}
		}
		if g.MoveLimit > 0 {
			step = clockString(stepMs)
		}
		return clockString(mainMs), step, low
	}
	over := func() bool { return game.Get().Board.Status.Over }
	computer := func() rules.Color {
		if game.Get().Engine[rules.Red] {
			return rules.Red
		}
		return rules.Black
	}
	user := func() rules.Color { return computer().Opponent() }
	urgent := countdown(e, func() (string, string, int) { return clock(user()) })

	restarting := ui.NewSignal(false)
	component.ConfirmDialog(restarting, component.Confirm{Title: locales.RestartTitle, Text: locales.RestartText, Cancel: locales.Cancel, Confirm: locales.Restart, OnConfirm: e.Core.LocalRestart, Look: e.overlay})
	exit := newExits(e, func() bool { g := e.Local.Peek(); return g.Active && !g.Board.Status.Over }, func() { restarting.Set(false) },
		exitTexts{closeApp: locales.CloseAppComputer}, nil, nil,
		func() { quitting = true; e.Core.LocalResign() }, e.Core.LocalResign)
	leave := func() {
		if quitting || !exit.may(exit.leaving) {
			return
		}
		e.Core.CloseLocalGame()
		e.Router.Back()
	}
	setting := ui.NewSignal(false)
	// The result shows over the final board, until a new game or the user
	// leaves.
	res, menu := newEnding(), ui.NewSignal(false)
	save := newSaveGame(e, func() string { return savedName("", locales.ComputerGame(), c.Now().UnixMilli()) }, func() string {
		return locales.SavedSummary(locales.ComputerGame(), game.Get().Plies)
	}, e.Core.SaveLocalGame, func() { e.Open(core.PageLogin, "") })
	showResult := afterSeal(res.over)
	ui.Watch(over, func(now, _ bool) {
		showResult(now, game.Peek().Board.Status)
		if now {
			save.reset()    // a new game ended
			menu.Set(false) // the game may end on time with the menu open
			exit.shut()     // or with a question about ending it
		}
	})

	res.keys(e, leave)

	sandboxKey := sandbox(e, e.Core.LocalToSandbox, over, nil)
	// 复盘 opens the replay of the local record the finished game became, over
	// this page: Back there returns to the result.
	kept := func() bool { return e.Record.Get().Local != 0 }
	review := func() {
		if id := e.Record.Peek().Local; id != 0 {
			e.Core.ShowRecords(0)
			e.Core.ReplayRecord(id)
			e.Open(core.PageRecords, strconv.Itoa(id))
		}
	}
	parts := resultParts{board: func() board.Snapshot { return game.Get().Board }, outcome: func() int {
		st := game.Get().Board.Status
		switch {
		case st.Drawn:
			return drawn
		case st.Winner == user():
			return won
		}
		return lost
	}, result: func() string { return result(game.Get().Board.Status) },
		first: resultKey{label: locales.PlayAgain, do: e.Core.LocalRestart},
		rest: []resultKey{
			{label: save.label, do: save.press, off: save.done.Get},
			{label: locales.Review, do: review, off: func() bool { return !kept() }},
			{label: locales.Leave, do: leave, danger: true},
		},
		review: &resultKey{label: locales.Review, do: review, show: kept},
	}

	layout := gameRoom(e)
	turn := func(side func() rules.Color) func() bool {
		return func() bool { b := game.Get().Board; return !b.Status.Over && b.Turn == side() }
	}
	bot := component.AvatarComputer
	plateOf := func(side func() rules.Color, form plateForm) {
		photo, name, note := func() *string { return &bot }, locales.Computer, func() string {
			return sideName(computer()) + " · " + levelName(game.Get().Level)
		}
		if ui.Untrack(side) == ui.Untrack(user) { // the user's place stays theirs in every game
			photo, name, note = func() *string { return e.me().Avatar }, func() string { return shownName(e.me().Name, e.me().Guest) }, func() string { return sideName(user()) }
		}
		plate(e, form, nil, turn(side), photo, name, note, func() (string, string, int) { return clock(side()) }, nil)
	}
	drawBoard := func() {
		ui.Show(func() bool { return game.Get().Active }, func() {
			component.GameBoard(func() board.Snapshot { return game.Get().Board }, e.Skin.Get,
				func() bool { return e.Settings.Get().Coordinates }, e.Core.LocalTap, e.Lifted, e.Landed, e.Refused, urgent)
			component.BoardGlow(e.Skin.Get, urgent)
		})
	}
	ended := func() string {
		if over() {
			return locales.GameEnded()
		}
		return ""
	}
	items := []menuItem{
		{icon: undoIcon, label: locales.Undo, do: e.Core.LocalUndo, off: func() string {
			if g := game.Get(); g.CanUndo {
				return ""
			} else if g.Board.Status.Over {
				return locales.GameEnded()
			}
			return locales.NoMoveToUndo()
		}},
		{icon: restartIcon, label: locales.Restart, do: func() {
			if game.Peek().Board.Status.Over {
				e.Core.LocalRestart()
			} else {
				restarting.Set(true)
			}
		}},
		{icon: gearIcon, label: locales.GameSettings, do: func() { setting.Set(true) }},
		{icon: resignIcon, label: locales.Resign, danger: true, off: ended, do: func() { exit.may(exit.resigning) }},
		{icon: logOutIcon, label: locales.Leave, danger: true, do: leave},
	}

	gamePage(e, layout, res, parts, gameFrame{title: locales.ComputerGame, leave: leave, setting: func() { setting.Set(true) },
		them: computer, you: user, plate: plateOf,
		status: func() string {
			if game.Get().Board.Turn == user() {
				return locales.YourTurn()
			}
			return locales.TheirTurn()
		},
		note: func() string {
			return locales.RoundNumber(game.Get().Plies/2+1) + " · " + locales.TakebacksUnlimited()
		},
		board: drawBoard, tools: sandboxKey, items: items, menu: menu})
	boardSettings(e, setting)
}
