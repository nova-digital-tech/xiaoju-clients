package page

import (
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
	// Ends only the server decides (spec/codes.md §2).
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
	seen := e.seen()
	tick := newTicker(seen)
	ui.WatchFunc(e.Local.Get, func(g, was local.Snapshot) {
		if !tick.follow(g.Active, was.Active) {
			return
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
			tick.now()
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
	urgent := countdown(e, seen, func() (string, string, int) { return clock(user()) })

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
	// A log-in from the result comes back to it.
	logIn := func() { e.LogIn(func() { e.Open(core.PageGame, ComputerArg) }) }
	save := newSaveGame(e, func() string { return savedName("", locales.ComputerGame(), c.Now().UnixMilli()) }, func() string {
		return locales.SavedSummary(locales.ComputerGame(), game.Get().Plies)
	}, e.Core.SaveLocalGame, func() {
		e.LogIn(func() {
			e.goOn(pendingSave, 0)
			e.Open(core.PageGame, ComputerArg)
		})
	})
	if g := e.Local.Peek(); e.goesOn(pendingSave, 0) && g.Active && g.Board.Status.Over {
		save.press()
	}
	showEnd(res, over, func() rules.Status { return game.Peek().Board.Status }, save, menu, exit)

	try := sandbox(e, e.Core.LocalToSandbox, over, func() turnNow {
		g := game.Get()
		return turnNow{mine: !g.Engine[g.Board.Turn], plies: g.Plies}
	})
	// A game begun again, or a move taken back, is another board to a press
	// that is held.
	ui.Watch(func() int { return game.Get().Plies }, func(now, was int) {
		if now < was {
			try.fresh()
		}
	})
	res.keys(e, leave, try.shut)
	// 复盘 (product doc §12.2) opens the replay of the finished game.
	kept := func() bool { return e.Record.Get().Local != 0 }
	replayIt := func() { review(e, e.Record.Peek().Local) }
	parts := resultParts{board: func() board.Snapshot { return game.Get().Board }, outcome: func() int {
		st := game.Get().Board.Status
		return outcome(st.Drawn, st.Winner, user())
	}, result: func() string { return result(game.Get().Board.Status) },
		detail: func() { ui.Show(func() bool { return e.Account.Get().Invite() }, func() { res.invite(e, logIn) }) },
		first:  resultKey{label: locales.PlayAgain, do: e.Core.LocalRestart},
		rest: []resultKey{
			{label: save.label, do: save.press, off: save.done.Get},
			{label: locales.Review, do: replayIt, off: func() bool { return !kept() }},
			{label: locales.Leave, do: leave, danger: true},
		},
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
			photo, name, note = func() *string { return e.me().Avatar }, func() string { return e.me().Name }, func() string { return sideName(user()) }
		}
		plate(e, form, turn(side), photo, name, note, func() (string, string, int) { return clock(side()) }, try.said(turn(side), ui.Untrack(side) == ui.Untrack(user)), nil, nil)
	}
	drawBoard := func() {
		shown, tap, left, idle := try.board(e, func() board.Snapshot { return game.Get().Board }, e.Core.LocalTap, urgent)
		playBoard(e, func() bool { return game.Get().Active }, shown, tap, left, idle, try.input)
	}
	items := append([]menuItem{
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
	}, lastItems(setting, over, exit, leave)...)

	gamePage(e, layout, res, parts, gameFrame{title: locales.ComputerGame, leave: leave, setting: func() { setting.Set(true) },
		them: computer, you: user, plate: plateOf,
		status: func() string { return whoseTurn(game.Get().Board.Turn == user()) },
		note: func() string {
			return locales.RoundNumber(game.Get().Plies/2+1) + " · " + locales.TakebacksUnlimited()
		},
		board: drawBoard, tools: try.key, trial: try, items: items, menu: menu})
	boardSettings(e, setting)
}
