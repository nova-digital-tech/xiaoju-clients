package page

import (
	"fmt"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/core/match"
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
// the dialogs of the lost connection and of the requests with a line over the
// board while they last, the game menu, the chat and the player card (P35),
// and the result over the final board (P21). Leaving a game under way asks
// first and loses it, without its result: the core goes on once the server
// ended it (product doc §12.2).
func OnlineGame(e Env) {
	// The page keeps the game's last picture after the core closed it.
	game := ui.NewSignalFunc(e.Online.Peek(), nil)
	c := ui.Current()
	// got is the device's time, in ms, when the shown clock came; a running
	// clock counts down from it.
	got := c.Now().UnixMilli()
	// lost is when the connection was lost: the clocks stand as they were
	// then, until the server's game comes again.
	cutAt := got
	ui.WatchFunc(e.Online.Get, func(g, _ online.Snapshot) {
		if !g.Active {
			return
		}
		prev := game.Peek()
		// Deadline is recomputed with the server time offset at each publish, so it moves
		// by a few ms without a new clock from the server: compare what the server sent.
		if a, b := g.Clock, prev.Clock; a.Ms != b.Ms || a.Byoyomi != b.Byoyomi || a.Running != b.Running || a.Active != b.Active {
			got = c.Now().UnixMilli()
		}
		if g.Reconnecting && !prev.Reconnecting {
			cutAt = c.Now().UnixMilli()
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
	// A game ending by the user's own quit shows no result.
	over := func() bool { g := game.Get(); return g.Over && !g.Quitting }
	clock := func(side rules.Color) (main, step string, low int) {
		g := game.Get()
		v, limit := g.Clock, g.Control.MoveLimitMs
		mainMs := v.Ms[side]
		stepMs := min(limit, mainMs) // a waiting side has its whole move
		// The clocks stand while the game is over, and from the moment the
		// connection was lost.
		if v.Running && v.Active == side && !g.Over {
			t := now()
			if g.Reconnecting {
				t = cutAt
			}
			mainMs -= t - got
			stepMs = v.Deadline - t // when the side loses on time
			low = lastSeconds(stepMs)
		}
		if limit > 0 || v.Byoyomi[side] {
			step = clockString(stepMs)
		}
		return clockString(mainMs), step, low
	}
	urgent := countdown(e, func() (string, string, int) { return clock(you()) })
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

	asking := ui.NewSignal("")
	// While the connection is lost a request would be dropped: the dialogs
	// that send one wait, saying so, until the server's game is back.
	offline := func() bool { return game.Get().Reconnecting }
	offlineNote := func() string {
		if offline() {
			return locales.WaitReconnect()
		}
		return ""
	}
	exit := newExits(e, func() bool { g := e.Online.Peek(); return g.Active && !g.Over && !g.Quitting }, func() { asking.Set("") }, exitTexts{
		rated: func() string {
			if game.Get().Mode == "rated" {
				return locales.CountsRated()
			}
			return ""
		},
		goes: func() string {
			switch r := e.Room.Get(); {
			case game.Get().Mode != "friend" || r.Room == nil:
				return ""
			case r.Host:
				return locales.LeaveRoomKept()
			}
			return locales.LeaveRoomToo()
		},
		closeApp: locales.CloseAppOnline,
	}, offline, offlineNote, e.Core.OnlineLeave, e.Core.OnlineResign)
	// dissolving asks the host, leaving a finished friend game, to dissolve
	// the room.
	dissolving := ui.NewSignal(false)
	component.ConfirmDialog(dissolving, component.Confirm{Title: locales.DissolveTitle, Text: locales.DissolveText,
		Cancel: locales.Cancel, Confirm: locales.DissolveRoom, Danger: true, Look: e.overlay, OnConfirm: func() {
			e.Core.OnlineLeave()
			e.Core.CloseRoom()
		}})
	// leave asks to quit a game under way, which loses it and goes back; a
	// finished game it closes, and goes back.
	// A finished friend game leaves the room too (product doc §7.3): the guest
	// gives up the seat, the host dissolves the room once asked, and the core
	// moves to the friend page when the server has answered.
	leave := func() {
		if e.Online.Peek().Quitting || !exit.may(exit.leaving) {
			return
		}
		if r := e.Room.Peek(); game.Peek().Mode == "friend" {
			switch {
			case r.Room == nil: // the room is already gone: its page would be empty
				e.Core.OnlineLeave()
				e.Go(core.PageFriend, "")
			case r.Host:
				dissolving.Set(true)
			default:
				e.Core.OnlineLeave()
				e.Core.LeaveRoom()
			}
			return
		}
		e.Core.OnlineLeave()
		e.Router.Back()
	}
	rated := func() bool { return game.Get().Mode == "rated" }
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
		component.ConfirmDialog(open, component.Confirm{Title: title, Text: text, Cancel: locales.Cancel, Confirm: ok, OnConfirm: func() { e.Core.OnlineAsk(kind) },
			Disabled: offline, Note: offlineNote, Look: e.overlay})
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
	res, menu := newEnding(), ui.NewSignal(false)
	opponent := func() string { g := game.Peek(); p := g.Players[g.You.Opponent()]; return shownName(p.Name, p.Guest) }
	save := newSaveGame(e, func() string { return savedName(opponent(), sourceTitle(game.Peek().Mode), c.Now().UnixMilli()) }, func() string {
		g := game.Get()
		return locales.SavedSummary(sourceTitle(g.Mode), len(g.Moves))
	}, e.Core.SaveOnlineGame, func() { e.Open(core.PageLogin, "") })
	showResult := afterSeal(res.over)
	ui.Watch(over, func(now, _ bool) {
		showResult(now, game.Peek().Board.Status)
		if now {
			save.reset() // a new game ended
			menu.Set(false)
			exit.shut()
		}
	})

	sandboxKey := sandbox(e, e.Core.OnlineToSandbox, over, nil)
	layout := band()
	wide := func() bool { return layout() == bandWide }
	talk := newGameChat(e, game, wide)
	title := func() string { g := game.Get(); return modeTitle(g.Game, g.Mode)() }
	// A side's plate; in the portrait layouts its newest message hangs below,
	// or lies in the row beside the board, where the plates are stacked.
	stacked := func() bool { return !wide() && res.stacked(e) }
	plateOf := func(side func() rules.Color, form plateForm, bubble bool) {
		player := func() online.Player { return game.Get().Players[side()] }
		rank := note(side)
		if form == plateCard { // it has the room to say of which kind the rank is
			rank = func() string {
				if talk.showing() {
					return note(side)()
				}
				kind := "象"
				if game.Get().Game == online.GameJieqi {
					kind = "揭"
				}
				return kind + " · " + note(side)()
			}
		}
		plate(e, form, talk.showing, turn(side), func() *string { a := player().Avatar; return &a }, func() string { return shownName(player().Name, player().Guest) }, rank,
			func() (string, string, int) { return clock(side()) }, func() { talk.card(side()) })
		if bubble {
			ui.Show(func() bool { return !stacked() }, func() { talk.bubble(side, false) })
		}
	}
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
	noUndo := func() bool { return game.Get().Game == online.GameJieqi || !takeback() }
	items := []menuItem{
		{icon: drawIcon, label: locales.AskDraw, off: askOff(online.AskDraw), do: func() { asking.Set(online.AskDraw) }},
		{icon: undoIcon, label: locales.Undo, gone: noUndo, off: func() string {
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
		{icon: resignIcon, label: locales.Resign, danger: true, off: ended, do: func() { exit.may(exit.resigning) }},
		{icon: logOutIcon, label: locales.Leave, danger: true, do: leave},
	}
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
	drawBoard := func() {
		ui.Show(func() bool { return game.Get().Active }, func() {
			component.GameBoard(func() board.Snapshot { return game.Get().Board }, e.Skin.Get,
				func() bool { return e.Settings.Get().Coordinates }, e.Core.OnlineTap, e.Lifted, e.Landed, e.Refused, urgent)
			component.BoardGlow(e.Skin.Get, urgent)
		})
		status(e, game, now, leave)
	}
	res.keys(leave)
	// 复盘 (product doc 12.2) opens the replay of the local record the finished
	// game became, over this page: Back there returns to the result, and a
	// friend game's room is not left. The game just kept is the newest
	// record: on the first page, which the replay reads.
	kept := func() int { return e.Record.Get().Online[game.Get().GameID] }
	canReview := func() bool { return game.Get().Final && kept() != 0 }
	review := func() {
		if id := kept(); id != 0 {
			e.Core.ShowRecords(0)
			e.Core.ReplayRecord(id)
			e.Open(core.PageRecords, strconv.Itoa(id))
		}
	}
	// Jieqi has no sandbox (product doc §11.2).
	tools := func() { ui.Show(func() bool { return game.Get().Game != online.GameJieqi }, sandboxKey) }
	// Only xiangqi games are kept, once the server sent the whole game.
	xiangqi := func() bool { return game.Get().Game == online.GameXiangqi }
	parts := resultParts{board: func() board.Snapshot { return game.Get().Board }, outcome: func() int {
		r := game.Get().Result
		switch {
		case r.Drawn:
			return drawn
		case r.Winner == you():
			return won
		}
		return lost
	}, result: func() string {
		r := game.Get().Result
		return result(rules.Status{Over: true, Drawn: r.Drawn, Winner: r.Winner, Reason: rules.Reason(r.Reason)})
	}, detail: func() {
		ui.Show(func() bool { return rated() && game.Get().Result.Rated }, func() { ratingChange(e, game) })
		// The jieqi end-of-game check failed: the deal published is not the one played (api.md 2.2).
		ui.Show(func() bool { return game.Get().Check == online.CheckFailed }, func() {
			text(locales.DealCheckFailed, theme.Text12, theme.Ink).
				Style(s.TextAlign(s.Center), s.Dynamic(func() s.Attr { return s.TextColor(e.Skin.Get().Result.Text) }))
		})
	}, first: resultKey{label: locales.PlayAgain, do: func() {
		// 再来一局 matches again in the same mode, from that mode's page; after
		// a friend game it returns to the room, to get ready again.
		g := game.Peek()
		e.Core.OnlineLeave()
		if g.Mode == "friend" {
			e.Core.PlayAgain()
			return
		}
		// The mode page waits, and its Back cancels, from now on.
		if e.Match.Peek().State == match.Idle {
			e.Starting.Set(true)
		}
		e.Core.StartMatch(g.Game, g.Mode)
		e.Go(core.PageMode, g.Game+"/"+g.Mode)
	}}, rest: []resultKey{
		{label: save.label, do: save.press, off: func() bool { return save.done.Get() || !game.Get().Final }, show: xiangqi},
		{label: locales.Review, do: review, off: func() bool { return !canReview() }, show: xiangqi},
		{label: locales.Leave, do: leave, danger: true},
	}, review: &resultKey{label: locales.Review, do: review, show: canReview}}
	panel := func() { res.panel(e, layout, parts) }
	scene(e, layout, res)
	ui.Show(wide, func() {
		threeColumns(e, columns{title: title, leave: leave, setting: func() { setting.Set(true) },
			top: func(form plateForm) { plateOf(them, form, false) },
			status: func() string {
				g := game.Get()
				switch {
				case g.Over:
					return locales.GameEnded()
				case g.Board.Turn == g.You:
					return locales.YourTurn()
				}
				return locales.TheirTurn()
			},
			note: func() string {
				g := game.Get()
				if g.Over {
					return ""
				}
				left := g.AsksLeft[g.You]
				line := locales.RoundNumber(len(g.Moves)/2+1) + " · " + locales.DrawsLeft(left.Draw)
				if !noUndo() {
					line += " · " + locales.TakebacksLeft(left.Takeback)
				}
				return line
			},
			actions: func() { actionRow(e, items) },
			bottom:  func(form plateForm) { plateOf(you, form, false) },
			board:   func() { res.boardArea(e, layout, nil, parts, nil, drawBoard) },
			above:   func() { res.hold(e.capturedHeight, func() { captured(them) }) },
			below:   func() { res.hold(toolHeight, func() { toolRow(func() { captured(you) }, tools) }) },
			card:    talk.showing, slot: talk.slot,
			right: talk.panel, ended: res.ended, result: panel})
	}, func() {
		talking := func(side func() rules.Color) { ui.Show(stacked, func() { talk.bubble(side, true) }) }
		portraitPage(e, layout, res, parts, portrait{title: title,
			theirs: func(form plateForm) { plateOf(them, form, true) },
			mine:   func(form plateForm) { plateOf(you, form, true) },
			above: func() {
				// A message is higher than the row, and moves nothing.
				ui.Row().Style(s.Align(s.Center), s.Dynamic(func() s.Attr { return s.Height(e.capturedHeight()) })).Children(func() {
					ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() { captured(them) })
					talking(them)
				})
			},
			below: func() {
				toolRow(func() { captured(you) }, func() {
					talking(you)
					tools()
				})
			},
			keys: func() {
				gameMenu(e, menu, items, 3)
				ui.Box().Style(s.Grow(1))
				talk.key()
			},
			board: drawBoard})
	})
	boardSettings(e, setting)
}

var drawIcon = icon("M5 11h12M8 7h6M8 15h6")

// askWindow is how long a request waits for its answer (ws.md 6.1).
const askWindow = 15

// status shows the lost connection and the requests as P18 does: a dialog
// when each begins (连接中断 with 退出 and 重新连接; the user's request with 撤回
// and 回到棋局; the opponent's with what accepting does, 拒绝 and 同意), and a
// line over the board while it lasts, which opens the dialog again. Escape and
// Back only close a dialog: they never withdraw, refuse or leave. quit asks
// whether to leave the game.
func status(e Env, game *ui.Signal[online.Snapshot], now func() int64, quit func()) {
	secs := func(at int64) int { return int(max(0, (at-now()+999)/1000)) }
	// state is what the dialogs follow: the lost connection, else the
	// request, of which a new one opens its dialog again.
	type state struct {
		offline bool
		ask     online.Ask
		asking  bool
	}
	cur := func() state {
		g := game.Get()
		if g.Over {
			return state{}
		}
		return state{offline: g.Reconnecting, ask: g.Pending, asking: g.Asking && !g.Reconnecting}
	}
	mine := func() bool { g := game.Get(); return g.Pending.From == g.You }
	offline, waiting, asked := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	ui.Watch(cur, func(now, _ state) {
		offline.Set(now.offline)
		waiting.Set(now.asking && now.ask.From == game.Peek().You)
		asked.Set(now.asking && now.ask.From != game.Peek().You)
	})
	reopen := func() {
		switch s := cur(); {
		case s.offline:
			offline.Set(true)
		case s.asking && s.ask.From == game.Peek().You:
			waiting.Set(true)
		case s.asking:
			asked.Set(true)
		}
	}
	takeback := func() bool { return game.Get().Pending.Kind == online.AskTakeback }
	pick := func(undo, draw func() string) func() string {
		return func() string {
			if takeback() {
				return undo()
			}
			return draw()
		}
	}
	component.ConfirmDialog(offline, component.Confirm{Title: locales.OfflineTitle, Text: locales.OfflineText,
		Cancel: locales.Leave, Confirm: locales.Reconnect, Dismiss: true, Look: e.overlay, OnCancel: quit, OnConfirm: e.Core.Reconnect})
	component.ConfirmDialog(waiting, component.Confirm{Title: pick(locales.PendingUndoTitle, locales.PendingDrawTitle), Text: locales.PendingText,
		Note:   func() string { return locales.AskWaited(max(0, askWindow-secs(game.Get().Pending.ExpiresAt))) },
		Cancel: locales.Withdraw, Confirm: locales.BackToGame, Dismiss: true, Look: e.overlay, OnCancel: e.Core.OnlineWithdrawAsk})
	name := func() string { g := game.Get(); p := g.Players[g.You.Opponent()]; return shownName(p.Name, p.Guest) }
	component.ConfirmDialog(asked, component.Confirm{
		Title: func() string {
			return pick(func() string { return locales.AskedUndoTitle(name()) }, func() string { return locales.AskedDrawTitle(name()) })()
		},
		Text:   pick(locales.AskedUndoText, locales.AskedDrawText),
		Note:   func() string { return locales.AskLeft(secs(game.Get().Pending.ExpiresAt)) },
		Cancel: locales.Refuse, Confirm: locales.Accept, Dismiss: true, Look: e.overlay,
		OnCancel: func() { e.Core.OnlineAnswer(false) }, OnConfirm: func() { e.Core.OnlineAnswer(true) }})

	line := func() string {
		g := game.Get()
		switch s := cur(); {
		case s.offline:
			return locales.Reconnecting()
		case s.asking && mine():
			return pick(func() string { return locales.WaitingUndo(secs(g.Pending.ExpiresAt)) }, func() string { return locales.WaitingDraw(secs(g.Pending.ExpiresAt)) })()
		case s.asking:
			return pick(func() string { return locales.IncomingUndo(secs(g.Pending.ExpiresAt)) }, func() string { return locales.IncomingDraw(secs(g.Pending.ExpiresAt)) })()
		case !g.Over && g.ForfeitAt[g.You.Opponent()] > 0:
			return locales.OpponentOffline(secs(g.ForfeitAt[g.You.Opponent()]))
		}
		return ""
	}
	o := func() skin.Overlay { return e.Skin.Get().Overlay }
	ui.Show(func() bool { return line() != "" }, func() {
		component.Pressable(reopen).Role(ui.RoleStatus).Label(line).Style(s.Position(s.Absolute), s.Top(0), s.Left(theme.Space8), s.Right(theme.Space8)).Children(func() {
			ui.Row().Style(component.Sink, s.Width(s.Fill), s.Padding(theme.Space8, theme.Space12), s.Align(s.Center), s.Radius(theme.RadiusMd), s.BorderWidth(1), s.Shadow(theme.ShadowDialog),
				s.Dynamic(func() s.Attr { return s.Of(s.Background(o().Face), s.BorderColor(o().Edge)) })).Children(func() {
				ui.Text(line).AccessHidden(true).Style(component.TextStyle(theme.Text14), s.Grow(1), s.Basis(0), s.MinWidth(0), s.Dynamic(func() s.Attr { return s.TextColor(o().Text) }))
			})
		})
	})
}

// ratingChange is the rated game's change in the result: the rank with the
// score before and after, how far the score is on its rank's way to the next,
// and what is left to it, or the new rank when it changed (product doc §6,
// §11.1). Before the player is placed it is the progress of the placement.
func ratingChange(e Env, game *ui.Signal[online.Snapshot]) {
	look := func() skin.Result { return e.Skin.Get().Result }
	ink := func(of func(skin.Result) s.Color) s.Attr {
		return s.Dynamic(func() s.Attr { return s.TextColor(of(look())) })
	}
	r := func() online.Rating { return game.Get().Result.Rating }
	rank := func() string { return rankName(game.Get().Game, r().LevelAfter) }
	line := func() string {
		switch v := r(); {
		case !v.Placed:
			return ""
		case !v.PlacedBefore || v.LevelAfter < v.LevelBefore:
			return locales.NewRank() + " · " + rank()
		case v.LevelAfter > v.LevelBefore:
			return locales.Promoted(rank())
		case v.LevelAfter < len(rankFloors) && rankFloors[v.LevelAfter] > v.ScoreAfter:
			return locales.ToNextRank(rankName(game.Get().Game, v.LevelAfter+1), rankFloors[v.LevelAfter]-v.ScoreAfter)
		}
		return ""
	}
	ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space8)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(theme.Space8)).Children(func() {
			text(func() string {
				if !r().Placed {
					return locales.Unrated()
				}
				return rank()
			}, theme.Text14, theme.Ink).Style(s.FontWeight(s.Semibold), s.Grow(1), s.MinWidth(0), ink(func(l skin.Result) s.Color { return l.Text }))
			text(func() string {
				v := r()
				switch {
				case !v.Placed:
					return locales.Placement(v.Done, v.Total)
				case !v.PlacedBefore:
					return locales.RatingScore(v.ScoreAfter)
				}
				return locales.RatingChange(v.ScoreBefore, v.ScoreAfter, fmt.Sprintf("%+d", v.ScoreAfter-v.ScoreBefore))
			}, theme.Text14, theme.Ink).Style(s.FontWeight(s.Semibold), s.NoShrink(true), ink(func(l skin.Result) s.Color { return l.Score }))
		})
		type bar struct {
			track, fill s.Color
			part        float32
		}
		paint(ui.Box().AccessHidden(true).Style(s.Height(theme.ResultProgress)), func() bar {
			l, v := look(), r()
			b := bar{l.Track, l.Bar, rankProgress(v.LevelAfter, v.ScoreAfter)}
			if !v.Placed {
				b.part = float32(v.Done) / float32(max(1, v.Total))
			}
			return b
		}, func(p *ui.Painter, r ui.Rect, b bar) {
			p.Fill(r, b.track, r.H/2)
			if b.part > 0 {
				r.W = max(r.H, r.W*b.part)
				p.Fill(r, b.fill, r.H/2)
			}
		})
		ui.Show(func() bool { return line() != "" }, func() {
			text(line, theme.Text12, theme.InkMuted).Style(s.TextAlign(s.Center), ink(func(l skin.Result) s.Color { return l.Sub }))
		})
	})
}
