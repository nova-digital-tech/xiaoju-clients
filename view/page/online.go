package page

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/core/online"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// asksPerGame is how many requests of each kind a player may make in a game
// (ws.md 6.1).
const asksPerGame = 3

// OnlineGame is the page of an online xiangqi or jieqi game (P18, P19): the
// players with their ranks and clocks, the pieces each has taken, the board,
// a line over the board for the connection and the requests, the game menu
// and the result over the final board (P21). Leaving a game under way asks
// first and loses it (product doc §12.2).
func OnlineGame(e Env) {
	// The page keeps the game's last picture after the core closed it.
	game := ui.NewSignalFunc(e.Online.Peek(), nil)
	c := ui.Current()
	// got is the device's time, in ms, when the shown clock came; a running
	// clock counts down from it.
	got := c.Now().UnixMilli()
	ui.WatchFunc(e.Online.Get, func(g, _ online.Snapshot) {
		if !g.Active {
			return
		}
		if g.Clock != game.Peek().Clock {
			got = c.Now().UnixMilli()
		}
		game.Set(g)
	}, nil)
	tick := ui.NewSignal(0)
	var again func()
	stopTick := func() {}
	again = func() {
		tick.Update(func(n int) int { return n + 1 })
		stopTick = c.After(clockTick, again)
	}
	stopTick = c.After(clockTick, again)
	ui.OnCleanup(func() { stopTick() })
	// now is the device's time in ms, woken by the tick.
	now := func() int64 { tick.Get(); return c.Now().UnixMilli() }

	you := func() rules.Color { return game.Get().You }
	them := func() rules.Color { return you().Opponent() }
	over := func() bool { return game.Get().Over }
	clock := func(side rules.Color) (main, step string) {
		g := game.Get()
		v, limit := g.Clock, g.Control.MoveLimitMs
		mainMs := v.Ms[side]
		stepMs := min(limit, mainMs) // a waiting side has its whole move
		// The clocks stand while the game is over or the connection is lost.
		if v.Running && v.Active == side && !g.Over && !g.Reconnecting {
			t := now()
			mainMs -= t - got
			stepMs = v.Deadline - t
		}
		if limit > 0 || v.Byoyomi[side] {
			step = locales.MoveClock(clockString(stepMs))
		}
		return clockString(mainMs), step
	}
	turn := func(side func() rules.Color) func() bool {
		return func() bool { g := game.Get(); return !g.Over && g.Board.Turn == side() }
	}
	// note is a player's rank: 未定级 without one, 游客 for a guest. The
	// plate's colour already tells the side, and the clocks leave little room.
	note := func(side func() rules.Color) func() string {
		return func() string {
			p := game.Get().Players[side()]
			switch {
			case p.Guest:
				return locales.Guest()
			case p.Level > 0:
				return rankName(game.Get().Game, p.Level)
			}
			return locales.Unrated()
		}
	}

	leaving, resigning, asking := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal("")
	// mayLeave asks while the game is under way.
	mayLeave := func() bool {
		if g := e.Online.Peek(); !g.Active || g.Over {
			return true
		}
		resigning.Set(false)
		asking.Set("")
		leaving.Set(true)
		return false
	}
	e.BeforeClose(mayLeave)
	ui.OnCleanup(func() { e.BeforeClose(nil) })
	// leave quits a game under way, once the user confirmed, which loses it
	// and shows the result; from a finished game it closes it and goes back.
	leave := func() {
		if !mayLeave() {
			return
		}
		e.Core.OnlineLeave()
		e.Router.Back()
	}
	ui.Shortcut(0, ui.KeyBack, leave)
	ui.Shortcut(ui.Cmd, ui.KeyBracketLeft, leave)
	ui.Shortcut(ui.Alt, ui.KeyLeft, leave)
	rated := func() bool { return game.Get().Mode == "rated" }
	ifRated := func(rated, plain func() string) func() string {
		return func() string {
			if game.Get().Mode == "rated" {
				return rated()
			}
			return plain()
		}
	}
	confirm := func(open *ui.Signal[bool], title, text, ok func() string, then func()) {
		component.ConfirmDialog(open, component.Confirm{Title: title, Text: text, Cancel: locales.Cancel, Confirm: ok, Danger: true, OnConfirm: then})
	}
	confirm(leaving, locales.LeaveTitle, ifRated(locales.LeaveTextRated, locales.LeaveText), locales.LeaveConfirm, e.Core.OnlineLeave)
	confirm(resigning, locales.ResignTitle, ifRated(locales.ResignTextRated, locales.ResignText), locales.Resign, e.Core.OnlineResign)
	left := func(kind string) int {
		l := game.Get().AsksLeft[you()]
		if kind == online.AskDraw {
			return l.Draw
		}
		return l.Takeback
	}
	// A request is sent once the user confirmed it, with what is left.
	for _, kind := range []string{online.AskDraw, online.AskTakeback} {
		open := ui.NewSignal(false)
		ui.Watch(func() bool { return asking.Get() == kind }, func(now, _ bool) { open.Set(now) })
		ui.Watch(open.Get, func(now, _ bool) {
			if !now {
				asking.Set("")
			}
		})
		title, text, ok := locales.AskDrawTitle, func() string { return locales.AskDrawText(left(kind)) }, locales.AskDrawConfirm
		if kind == online.AskTakeback {
			title, text, ok = locales.AskUndoTitle, func() string { return locales.AskUndoText(left(kind)) }, locales.AskUndoConfirm
		}
		component.ConfirmDialog(open, component.Confirm{Title: title, Text: text, Cancel: locales.Cancel, Confirm: ok, OnConfirm: func() { e.Core.OnlineAsk(kind) }})
	}
	// takeback is whether this game's mode opens takebacks: the server's
	// rules of the mode, else none in a rated game (product doc §11.2).
	takeback := func() bool {
		g := game.Get()
		for _, r := range e.Mode.Get().Rules {
			if r.Game == g.Game && r.Mode == g.Mode {
				return r.Takeback
			}
		}
		return g.Mode != "rated"
	}
	setting := ui.NewSignal(false)
	showing, menu := ui.NewSignal(false), ui.NewSignal(false)
	ui.Watch(over, func(now, _ bool) {
		showing.Set(now)
		if now {
			menu.Set(false)
			leaving.Set(false)
			resigning.Set(false)
			asking.Set("")
		}
	})

	scene(e)
	ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Padding(theme.Space8, theme.Space8, theme.Space16), s.Gap(theme.Space8)).Children(func() {
		modeLabel(e, func() string { g := game.Get(); return modeTitle(g.Game, g.Mode)() })

		ui.Row().Style(s.Gap(theme.Space8)).Children(func() {
			for _, side := range []func() rules.Color{them, you} {
				player := func() online.Player { return game.Get().Players[side()] }
				plate(e, turn(side), func() *string { a := player().Avatar; return &a }, func() string { return player().Name }, note(side),
					func() (string, string) { return clock(side()) })
			}
		})

		captured := func(by func() rules.Color) {
			ui.Row().Style(s.PaddingX(theme.Space8), s.NoShrink(true)).Children(func() {
				component.Captured(func() string { return locales.CapturedBy(sideName(by())) }, func() []board.Cell {
					var taken []board.Cell
					for _, c := range game.Get().Board.Captured {
						if c.Piece.Color != by() {
							taken = append(taken, c)
						}
					}
					return taken
				}, e.Skin.Get)
			})
		}
		captured(them)
		ui.Box().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Show(func() bool { return game.Get().Active }, func() {
				component.Board(func() board.Snapshot { return game.Get().Board }, e.Skin.Get,
					func() bool { return e.Settings.Get().Coordinates }, e.Core.OnlineTap, e.Lifted, e.Landed)
			})
			status(e, game, now)
		})
		captured(you)

		ui.Row().Style(s.NoShrink(true), s.PaddingX(theme.Space4)).Children(func() {
			ended := func() string {
				if over() {
					return locales.GameEnded()
				}
				return ""
			}
			// An ask is grey once the game ended or its three are used.
			askOff := func(kind string) func() string {
				return func() string {
					if over() {
						return locales.GameEnded()
					}
					if left(kind) <= 0 {
						return locales.AsksUsedUp()
					}
					return ""
				}
			}
			gameMenu(e, menu, []menuItem{
				{icon: drawIcon, label: locales.AskDraw, off: askOff(online.AskDraw), do: func() { asking.Set(online.AskDraw) }},
				{icon: undoIcon, label: locales.Undo, off: func() string {
					switch {
					case over():
						return locales.GameEnded()
					case game.Get().Game == online.GameJieqi:
						return locales.NoUndoJieqi()
					case !takeback():
						return locales.NoUndoMode()
					}
					return askOff(online.AskTakeback)()
				}, do: func() { asking.Set(online.AskTakeback) }},
				{icon: gearIcon, label: locales.GameSettings, do: func() { setting.Set(true) }},
				{icon: resignIcon, label: locales.Resign, danger: true, off: ended, do: func() { resigning.Set(true) }},
				{icon: logOutIcon, label: locales.Leave, danger: true, do: leave},
			}, 3)
		})
	})
	boardSettings(e, setting)
	resultCard(e, showing, func() int {
		r := game.Get().Result
		switch {
		case r.Drawn:
			return drawn
		case r.Winner == you():
			return won
		}
		return lost
	}, func() string {
		r := game.Get().Result
		return result(rules.Status{Over: true, Drawn: r.Drawn, Winner: r.Winner, Reason: rules.Reason(r.Reason)})
	}, func() {
		ui.Show(func() bool { return rated() && game.Get().Result.Rated }, func() { ratingChange(e, game) })
	}, func() {
		// 再来一局 matches again in the same mode, from that mode's page.
		g := game.Peek()
		e.Core.OnlineLeave()
		if g.Mode == "friend" {
			// shortcut: a friend game goes back for now; M18 returns it to its room.
			e.Router.Back()
			return
		}
		e.Core.StartMatch(g.Game, g.Mode)
		e.Go(core.PageMode, g.Game+"/"+g.Mode)
	}, leave)
}

var drawIcon = icon("M5 11h12M8 7h6M8 15h6")

// status is the line over the top of the board while the connection is lost,
// the opponent is away, or a request waits for its answer: the user's own
// with 撤回, the opponent's with 拒绝 and 同意.
func status(e Env, game *ui.Signal[online.Snapshot], now func() int64) {
	secs := func(at int64) int { return int(max(0, (at-now()+999)/1000)) }
	line := func() string {
		g := game.Get()
		switch {
		case g.Over:
			return ""
		case g.Reconnecting:
			return locales.Reconnecting()
		case g.Asking && g.Pending.From == g.You:
			if g.Pending.Kind == online.AskTakeback {
				return locales.WaitingUndo(secs(g.Pending.ExpiresAt))
			}
			return locales.WaitingDraw(secs(g.Pending.ExpiresAt))
		case g.Asking:
			if g.Pending.Kind == online.AskTakeback {
				return locales.IncomingUndo(secs(g.Pending.ExpiresAt))
			}
			return locales.IncomingDraw(secs(g.Pending.ExpiresAt))
		case g.ForfeitAt[g.You.Opponent()] > 0:
			return locales.OpponentOffline(secs(g.ForfeitAt[g.You.Opponent()]))
		}
		return ""
	}
	mine := func() bool { g := game.Get(); return g.Asking && g.Pending.From == g.You && !g.Reconnecting }
	theirs := func() bool { g := game.Get(); return g.Asking && g.Pending.From != g.You && !g.Reconnecting }
	o := func() skin.Overlay { return e.Skin.Get().Overlay }
	ui.Show(func() bool { return line() != "" }, func() {
		ui.Row().Role(ui.RoleStatus).Label(line).Style(s.Position(s.Absolute), s.Top(0), s.Left(theme.Space8), s.Right(theme.Space8),
			s.Padding(theme.Space8, theme.Space12), s.Align(s.Center), s.Gap(theme.Space8), s.Radius(theme.RadiusMd), s.BorderWidth(1), s.Shadow(theme.ShadowDialog),
			s.Dynamic(func() s.Attr { return s.Of(s.Background(o().Face), s.BorderColor(o().Edge)) })).Children(func() {
			ui.Text(line).AccessHidden(true).Style(component.TextStyle(theme.Text14), s.Grow(1), s.Basis(0), s.MinWidth(0), s.Dynamic(func() s.Attr { return s.TextColor(o().Text) }))
			ui.Show(mine, func() {
				component.SecondaryButton(component.Small, locales.Withdraw, e.Core.OnlineWithdrawAsk).Style(s.NoShrink(true))
			})
			ui.Show(theirs, func() {
				component.SecondaryButton(component.Small, locales.Refuse, func() { e.Core.OnlineAnswer(false) }).Style(s.NoShrink(true))
				component.PrimaryButton(component.Small, locales.Accept, func() { e.Core.OnlineAnswer(true) }).Style(s.NoShrink(true))
			})
		})
	})
}

// ratingChange is the rated game's change in the result: the score before and
// after, or the placement progress before the player is placed, then the rank;
// a rank that changed shows apart, with its badge (product doc §6, §11.1).
func ratingChange(e Env, game *ui.Signal[online.Snapshot]) {
	ink := s.Dynamic(func() s.Attr { return s.TextColor(e.Skin.Get().Overlay.Text) })
	faint := s.Dynamic(func() s.Attr { return s.TextColor(e.Skin.Get().Overlay.Text.Alpha(theme.ResultFaint)) })
	r := func() online.Rating { return game.Get().Result.Rating }
	name := func() string { return game.Get().Game }
	changed := func() bool { v := r(); return v.Placed && (!v.PlacedBefore || v.LevelAfter != v.LevelBefore) }
	ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space8), s.PaddingTop(theme.Space8)).Children(func() {
		ui.Row().Style(s.Align(s.Center)).Children(func() {
			text(locales.RatingTitle, theme.Text12, theme.InkMuted).Style(faint).Style(s.Grow(1))
			text(func() string {
				v := r()
				switch {
				case !v.Placed:
					return locales.Placement(v.Done, v.Total)
				case !v.PlacedBefore:
					return locales.RatingScore(v.ScoreAfter)
				}
				return locales.RatingChange(v.ScoreBefore, v.ScoreAfter, fmt.Sprintf("%+d", v.ScoreAfter-v.ScoreBefore))
			}, theme.Text14, theme.Ink).Style(ink).Style(s.FontWeight(s.Semibold))
		})
		ui.Show(func() bool { return r().Placed && !changed() }, func() {
			text(func() string { return rankName(name(), r().LevelAfter) }, theme.Text12, theme.InkMuted).Style(faint)
		})
		ui.Show(changed, func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(theme.Space8)).Children(func() {
				component.RankBadge(ui.Untrack(name), func() *int { l := r().LevelAfter; return &l }, theme.ResultBadge)
				text(func() string { return rankName(name(), r().LevelAfter) }, theme.Text14, theme.Ink).Style(ink).Style(s.FontWeight(s.Semibold), s.Grow(1))
				text(locales.NewRank, theme.Text12, theme.InkMuted).Style(faint)
			})
		})
	})
}
