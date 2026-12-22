package page

import (
	"fmt"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/clock"
	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/account"
	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/core/local"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// ComputerArg is the argument of the game page that shows ComputerGame; that
// of an online game is the game's id.
const ComputerArg = "computer"

var levelNames = map[local.Level]func() string{
	local.LevelNovice:   locales.LevelNovice,
	local.LevelBeginner: locales.LevelBeginner,
	local.LevelMedium:   locales.LevelMedium,
	local.LevelAdvanced: locales.LevelAdvanced,
}

func levelName(l local.Level) string {
	if name := levelNames[l]; name != nil {
		return name()
	}
	return ""
}

// side is the user's choice of side before a game against the computer.
type side int

const (
	sideRed side = iota
	sideRandom
	sideBlack
)

var sides = []side{sideRed, sideRandom, sideBlack}

func (c side) String() string {
	return [...]func() string{locales.SideRed, locales.SideRandom, locales.SideBlack}[c]()
}

// computerConfig is the game the settings ask for. The computer gives the
// handicap; its squares are named on Red's half (local.Config.Handicap).
func computerConfig(level local.Level, c side, base, step int64, given component.Handicap) local.Config {
	cfg := local.Config{Engine: [2]bool{rules.Black: true}, Level: level, RandomSide: c == sideRandom, Handicap: given.Squares()}
	if c == sideBlack {
		cfg.Engine = [2]bool{rules.Red: true}
	}
	if base > 0 {
		cfg.Time = clock.Control{Main: base, MoveLimit: step}
	}
	return cfg
}

func minutes(ms int64) string {
	if ms == 0 {
		return locales.NoTimeLimit()
	}
	return locales.Minutes(int(ms / 60000))
}

func seconds(ms int64) string {
	if ms == 0 {
		return locales.NoMoveLimit()
	}
	return locales.SecondsLimit(int(ms / 1000))
}

// computerSheet is the settings of a game against the computer (P10): the
// level, the side, the time from the choices of friend rooms, and the pieces
// the computer gives, tapped on its half of the start.
func computerSheet(e Env, open *ui.Signal[bool]) {
	c := ui.Current()
	level := ui.NewSignal(local.Levels[0])
	chosen := ui.NewSignal(sideRed)
	base := ui.NewSignal(int64(0))
	var step *ui.Signal[int64] // made with the time's choices
	given := ui.NewSignal(component.Handicap{})
	// The times come with the modes, read once at sign-in; when that failed,
	// opening the settings reads them again. Untimed play needs none.
	ui.Watch(open.Get, func(now, _ bool) {
		if now && !e.Mode.Peek().Loaded && e.Account.Peek().State == account.SignedIn {
			e.Core.LoadModes()
		}
	})
	start := func() {
		if !open.Peek() {
			return // pressed already; the sheet is sliding out
		}
		limit := int64(0)
		if step != nil {
			limit = step.Peek()
		}
		if e.Core.StartLocalGame(computerConfig(level.Peek(), chosen.Peek(), base.Peek(), limit, given.Peek())) != nil {
			component.ShowToast(c, locales.CodeInternal())
			return
		}
		open.Set(false)
		e.Open(core.PageGame, ComputerArg)
	}
	line := func(label func() string, control func()) {
		ui.Row().Style(s.Height(theme.RowHeight), s.Align(s.Center), s.Gap(theme.Space16), s.NoShrink(true)).Children(func() {
			text(label, theme.Text14, theme.Ink).Style(s.FontWeight(s.Semibold), s.NoShrink(true)).AccessHidden(true)
			ui.Box().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(control)
		})
	}
	component.Sheet(open, locales.ComputerGame, func() {
		ui.Column().Style(s.PaddingTop(theme.Space8)).Children(func() {
			line(locales.ComputerLevel, func() { component.Segmented(locales.ComputerLevel, level, local.Levels[:], levelName) })
			line(locales.ComputerSide, func() { component.Segmented(locales.ComputerSide, chosen, sides, side.String) })
			// The times are those friend rooms may choose, which come with
			// the modes; without them the game has no time limit.
			ui.Show(func() bool { return len(e.Mode.Get().Friend.BaseMs) > 0 }, func() {
				friend := ui.Untrack(e.Mode.Get).Friend
				line(locales.GameTime, func() {
					component.Segmented(locales.GameTime, base, append([]int64{0}, friend.BaseMs...), minutes)
				})
				if len(friend.MoveLimitMs) == 0 {
					return
				}
				if step == nil {
					step = ui.NewSignal(friend.MoveLimitMs[0])
				}
				ui.Show(func() bool { return base.Get() > 0 }, func() {
					line(locales.MoveTime, func() { component.Segmented(locales.MoveTime, step, friend.MoveLimitMs, seconds) })
				})
			})

			ui.Row().Style(s.MarginTop(theme.Space12), s.Align(s.Center), s.Gap(theme.Space8)).Children(func() {
				text(locales.HandicapTitle, theme.Text16, theme.Ink).Style(s.FontWeight(s.Semibold))
				text(func() string {
					if n := given.Get().Count(); n > 0 {
						return locales.HandicapCount(n)
					}
					return locales.HandicapNone()
				}, theme.Text12, theme.InkMuted).Style(s.Grow(1))
				ui.Show(func() bool { return given.Get().Count() > 0 }, func() {
					component.Pressable(func() { given.Set(component.Handicap{}) }).Label(locales.ClearHandicap).Children(func() {
						text(locales.ClearHandicap, theme.Text14, theme.Ink).Style(component.Sink, s.FontWeight(s.Semibold))
					})
				})
			})
			text(locales.HandicapHint, theme.Text12, theme.InkMuted).Style(s.MarginBottom(theme.Space12))
			// The computer's pieces in its colour; Red's, as the squares are
			// named, while the side is left to chance.
			computer := func() rules.Color {
				if chosen.Get() == sideRed {
					return rules.Black
				}
				return rules.Red
			}
			component.HandicapBoard(computer, given.Get, e.Skin.Get, func(sq rules.Square) {
				given.Update(func(h component.Handicap) component.Handicap { h[sq] = !h[sq]; return h })
			})
		})
	}, func() {
		component.PrimaryButton(component.Normal, locales.StartGame, start).Style(s.MarginTop(theme.Space16))
	})
}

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
	ui.WatchFunc(e.Local.Get, func(g, _ local.Snapshot) {
		if !g.Active {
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
	// tick wakes the clocks' text; only a running clock reads it.
	tick := ui.NewSignal(0)
	var again func()
	stopTick := func() {}
	again = func() {
		tick.Update(func(n int) int { return n + 1 })
		stopTick = c.After(clockTick, again)
	}
	stopTick = c.After(clockTick, again)
	ui.OnCleanup(func() { stopTick() })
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

	res.keys(leave)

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

	layout := band()
	turn := func(side func() rules.Color) func() bool {
		return func() bool { b := game.Get().Board; return !b.Status.Over && b.Turn == side() }
	}
	bot := component.AvatarComputer
	theirs := func(form plateForm) {
		plate(e, form, nil, turn(computer), func() *string { return &bot }, locales.Computer, func() string {
			return sideName(computer()) + " · " + levelName(game.Get().Level)
		}, func() (string, string, int) { return clock(computer()) }, nil)
	}
	mine := func(form plateForm) {
		plate(e, form, nil, turn(user), func() *string { return e.me().Avatar }, func() string { return shownName(e.me().Name, e.me().Guest) }, func() string { return sideName(user()) }, func() (string, string, int) { return clock(user()) }, nil)
	}
	// Each side's captures by its plate: those of the computer above the
	// board, the user's below it.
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
				func() bool { return e.Settings.Get().Coordinates }, e.Core.LocalTap, e.Lifted, e.Landed, e.Refused, urgent)
			component.BoardGlow(e.Skin.Get, urgent)
		})
	}
	panel := func() { res.panel(e, layout, parts) }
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

	scene(e, layout, res)
	ui.Show(func() bool { return layout() == bandWide }, func() {
		threeColumns(e, columns{title: locales.ComputerGame, leave: leave, setting: func() { setting.Set(true) },
			top: theirs,
			status: func() string {
				g := game.Get()
				switch {
				case g.Board.Status.Over:
					return locales.GameEnded()
				case g.Board.Turn == user():
					return locales.YourTurn()
				}
				return locales.TheirTurn()
			},
			note: func() string {
				if g := game.Get(); !g.Board.Status.Over {
					return locales.RoundNumber(g.Plies/2+1) + " · " + locales.TakebacksUnlimited()
				}
				return ""
			},
			actions: func() { actionRow(e, items) },
			bottom:  mine,
			board:   func() { res.boardArea(e, layout, nil, parts, nil, drawBoard) },
			above:   func() { res.hold(e.capturedHeight, func() { captured(computer) }) },
			below:   func() { res.hold(toolHeight, func() { toolRow(func() { captured(user) }, sandboxKey) }) },
			ended:   res.ended, result: panel})
	}, func() {
		portraitPage(e, layout, res, parts, portrait{title: locales.ComputerGame, theirs: theirs, mine: mine,
			above: func() { captured(computer) },
			below: func() { toolRow(func() { captured(user) }, sandboxKey) },
			keys:  func() { gameMenu(e, menu, items, 3) },
			board: drawBoard})
	})
	boardSettings(e, setting)
}

// toolRow is the row under the board: what left makes, then the board's tools
// (棋盘功能区) at its right end.
func toolRow(left, tools func()) {
	ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.PaddingX(theme.Space4)).Children(func() {
		ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(left)
		tools()
	})
}

// toolHeight and capturedHeight are the heights of that row and of the pieces
// taken.
func toolHeight() float32 { return theme.ToolKey }

func (e Env) capturedHeight() float32 { return component.CapturedHeight(e.Skin.Get()) }

// clockTick is how often a running clock's text changes.
const clockTick = 250 * time.Millisecond

// clockString shows ms left as minutes and seconds, rounded up: 0:00 only
// when the time is out.
func clockString(ms int64) string {
	sec := max(0, (ms+999)/1000)
	return fmt.Sprintf("%d:%02d", sec/60, sec%60)
}

func sideName(c rules.Color) string {
	if c == rules.Red {
		return locales.SideRed()
	}
	return locales.SideBlack()
}

// modeLabel is the label of the kind of game at the top of a game page. On a
// skin without a face for it the text stands by itself, larger, more so in a
// wide window.
func modeLabel(e Env, title func() string, wide bool) {
	mode := ui.Row().Style(s.AlignSelf(s.Center), s.PaddingX(theme.Space16), s.Radius(theme.RadiusFull))
	paint(mode, func() skin.Label { return e.Skin.Get().Scene.Mode }, func(p *ui.Painter, r ui.Rect, l skin.Label) {
		p.FillGradient(r, l.Face, r.H/2)
		p.Border(r, l.Edge, 1, r.H/2)
	})
	mode.Children(func() {
		ui.Text(title).Style(s.Dynamic(func() s.Attr {
			l, size := e.Skin.Get().Scene.Mode, theme.Title12
			switch {
			case l.Edge.A > 0:
			case wide:
				size = theme.Text16
			default:
				size = theme.Text14
			}
			return s.Of(component.TextStyle(size), s.FontWeight(s.Semibold), s.TextColor(l.Text))
		}))
	})
}

// paint draws el from what look reads of signals, again when it changes.
func paint[T any](el ui.Element, look func() T, draw func(*ui.Painter, ui.Rect, T)) {
	var now T
	el.Draw(func(p *ui.Painter, r ui.Rect) { draw(p, r, now) })
	ui.Effect(func() {
		now = look()
		el.Repaint()
	})
}

// grow is r with d more on every side.
func grow(r ui.Rect, d float32) ui.Rect {
	return ui.Rect{X: r.X - d, Y: r.Y - d, W: r.W + 2*d, H: r.H + 2*d}
}

// toScreenEdges is the place of what lies behind a page, up to the edges of
// the screen.
func toScreenEdges() s.Attr {
	safe := ui.Current().SafeArea()
	return s.Of(s.Position(s.Absolute), s.Dynamic(func() s.Attr {
		in := safe.Get()
		return s.Insets(-in.Top, -in.Right, -in.Bottom, -in.Left)
	}))
}

// sceneView is what a page's scene is drawn from.
type sceneView struct {
	skin.Scene
	band int
}

// scenes are the pictures of the skin in use, those shown so far. They stay
// decoded between games and as a window is resized back and forth. A page keeps
// none of its own: the router keeps pages the user left.
var scenes struct {
	of            *skin.Picture // the skin's upright picture, telling whose they are
	upright, wide *ui.Bitmap
}

// ForgetScenes lets go of the pictures no page shows, when the system is short
// of memory. The next game decodes its own again.
func ForgetScenes() { scenes.of, scenes.upright, scenes.wide = nil, nil, nil }

// picture is the picture of the scene in the page's layout.
func (v sceneView) picture() *ui.Bitmap {
	if scenes.of != v.Picture {
		ForgetScenes()
		scenes.of = v.Picture
	}
	from, kept := v.Picture, &scenes.upright
	if v.Wide != nil && v.band == bandWide {
		from, kept = v.Wide, &scenes.wide
	}
	if *kept == nil {
		*kept = from.Bitmap()
	}
	return *kept
}

// scene is what lies behind the game, and behind its end once res shows it.
func scene(e Env, band func() int, res *ending) {
	back := ui.Box().AccessHidden(true).Style(toScreenEdges())
	paint(back, func() sceneView { return sceneView{e.Skin.Get().Scene, band()} }, func(p *ui.Painter, r ui.Rect, look sceneView) {
		res.still = p.ReduceMotion()
		p.FillGradient(r, look.Back, 0)
		p.Image(look.picture(), r, ui.Cover)
	})
	res.wash(e, band)
}

// veil lies behind the page of the editor or of a replay: the skin's scene,
// calmed, or nothing in a skin that keeps the plain ground there.
func veil(e Env) {
	layout := band()
	paint(ui.Box().AccessHidden(true).Style(toScreenEdges()), func() sceneView { return sceneView{e.Skin.Get().Scene, layout()} }, func(p *ui.Painter, r ui.Rect, look sceneView) {
		if look.Veil.A > 0 {
			p.Image(look.picture(), r, ui.Cover)
			p.Fill(r, look.Veil, 0)
		}
	})
}

// lastSeconds is how many whole seconds of ms are left, counted up, while a
// player is in the last ten; 0 before, and once the time is out.
func lastSeconds(ms int64) int {
	if ms <= 0 || ms > 10_000 {
		return 0
	}
	return int((ms + 999) / 1000)
}

// countdown returns how many of the user's last ten seconds are left, 0
// outside them, and makes each of them heard.
func countdown(e Env, clock func() (main, step string, low int)) func() int {
	urgent := func() int { _, _, low := clock(); return low }
	ui.Watch(urgent, func(now, _ int) {
		if now > 0 {
			e.Countdown(now)
		}
	})
	return urgent
}

// plateForm is the room a plate has.
type plateForm int

const (
	plateShort plateForm = iota // half a row
	plateLong                   // a whole row
	plateCard                   // a card in the left panel of a Stacked skin
)

// plate is a player's name plate, lit while turn says it is the player's.
//
// clock gives the main time and the move time shown at its right, "" for
// none; they keep their room, and the name and note give way. low, above
// zero, is how many of the player's last ten seconds are left: the times are
// red then. onAvatar, which may be nil, opens the player's card: the avatar,
// the name and the note are then one button, with a badge that says so. tight,
// nil for never, lowers a plateCard to one row while a card is open.
func plate(e Env, form plateForm, tight, turn func() bool, avatar func() *string, name, note func() string, clock func() (main, step string, low int), onAvatar func()) {
	tightly := func() bool { return tight != nil && tight() }
	look := func() skin.Plate {
		tightly() // what is drawn changes with it
		k := e.Skin.Get()
		switch {
		case form == plateCard && turn():
			return k.CardTurn
		case form == plateCard:
			return k.Card
		case turn():
			return k.PlateTurn
		}
		return k.Plate
	}
	large := func() bool { return form == plateLong && look().Long }
	// size is a step of the type scale, or on a large plate its own size.
	size := func(t theme.TextStyle, own float32) s.Attr {
		return s.Dynamic(func() s.Attr {
			t := t
			if large() {
				t.LineHeight += own - t.Size
				t.Size = own
			}
			return component.TextStyle(t)
		})
	}
	// ink is a time's colour: the plate's own, red in the last seconds.
	ink := func(own func() s.Color) s.Attr {
		return s.Dynamic(func() s.Attr {
			if _, _, low := clock(); low > 0 {
				return s.TextColor(e.Skin.Get().Marks.Check)
			}
			return s.TextColor(own())
		})
	}
	mainTime := func() string { main, _, _ := clock(); return main }
	stepTime := func() string { _, step, _ := clock(); return step }
	rank := func() s.Attr { return s.TextColor(look().Rank) }

	box := ui.Row()
	if form == plateCard {
		box = ui.Column()
	}
	box.Label(func() string {
		if turn() {
			return name() + " " + locales.ToMove()
		}
		return name()
	})
	paint(box, look, func(p *ui.Painter, r ui.Rect, k skin.Plate) {
		radius := float32(theme.RadiusMd)
		switch {
		case form == plateCard:
			radius = theme.PlateCardRadius
		case k.Long:
			radius = theme.PlateRadiusLong
		}
		if k.Glow.A > 0 {
			p.Shadow(r, radius, 0, 0, theme.Space8, 0, k.Glow)
		}
		p.Fill(ui.Rect{X: r.X, Y: r.Y + theme.PlateBaseLong, W: r.W, H: r.H}, k.Base, radius)
		p.FillGradient(r, k.Face, radius)
		p.Border(r, k.Edge, 1, radius)
		if form == plateCard && !tightly() && mainTime() != "" {
			y := r.Y + theme.PlateCardHead
			p.Line(r.X+theme.Space16, y, r.X+r.W-theme.Space16, y, 1, k.Line)
		}
	})
	face := func() {
		frame := func(r ui.Rect) ui.Rect { return grow(r, theme.PlateAvatarOut) }
		ring := ui.Box().Style(s.NoShrink(true), s.Dynamic(func() s.Attr { return s.Padding(look().AvatarRing) }))
		if onAvatar != nil {
			ring.Style(s.GroupPressed(s.Scale(theme.PlateAvatarDown)))
		}
		paint(ring, look, func(p *ui.Painter, r ui.Rect, k skin.Plate) {
			component.DrawAvatarFrame(p, frame(r), k.Avatar)
			halo := grow(r, theme.PlateHaloGap)
			p.Border(halo, k.Halo, theme.PlateHalo, halo.H/2)
		})
		over := s.Of(s.Position(s.Absolute), s.Insets(0))
		ring.Children(func() {
			component.AvatarSized(func() float32 { return look().AvatarSize - 2*look().AvatarRing }, avatar)
			if onAvatar != nil {
				ui.Box().AccessHidden(true).Style(over, s.Radius(theme.RadiusFull), s.Opacity(0), s.GroupHover(s.Opacity(1)),
					s.Dynamic(func() s.Attr { return s.Background(look().Avatar.Light.Alpha(theme.PlateAvatarHint)) }))
			}
			paint(ui.Box().AccessHidden(true).Style(over), look, func(p *ui.Painter, r ui.Rect, k skin.Plate) {
				component.DrawAvatarLight(p, frame(r), k.Avatar)
				if onAvatar != nil {
					component.DrawInfoBadge(p, r.X+r.W/2+k.Badge.X, r.Y+r.H/2+k.Badge.Y, k.Badge.W/2, k.Avatar)
				}
			})
		})
	}
	// identity is the avatar with names beside it: one button where a press
	// opens the player's card. It is no wider than what it shows.
	identity := func(gap float32, names func()) {
		who := ui.Row()
		if onAvatar != nil {
			who = component.Pressable(onAvatar).Label(func() string { return locales.PlayerOf(name()) }).Style(s.Cursor(s.CursorPointer), s.MinHeight(theme.SideKey), s.Radius(theme.RadiusMd))
		}
		who.Style(s.NoShrink(false), s.Shrink(1), s.MinWidth(0), s.Align(s.Center), s.Justify(s.Start), s.Gap(gap)).Children(func() {
			face()
			ui.Column().Style(s.Shrink(1), s.MinWidth(0)).Children(names)
		})
	}
	// stamp marks the turn on a plate that does not light up.
	stamp := func(w, h float32, size theme.TextStyle) {
		mark := ui.Row().AccessHidden(true).Style(s.NoShrink(true), s.Size(s.Px(w), s.Px(h)), s.Align(s.Center), s.Justify(s.Center))
		paint(mark, func() skin.Label { return look().Turn }, func(p *ui.Painter, r ui.Rect, l skin.Label) { p.FillGradient(r, l.Face, r.H/2) })
		mark.Children(func() {
			ui.Text(locales.TurnStamp).Style(component.TextStyle(size), s.FontWeight(s.Semibold), s.Dynamic(func() s.Attr { return s.TextColor(look().Turn.Text) }))
		})
	}

	if form == plateCard {
		of := func(t theme.TextStyle, size float32) s.Attr {
			t.LineHeight += size - t.Size
			t.Size = size
			return component.TextStyle(t)
		}
		serif := s.Of(component.Font(theme.FamilyVs), s.NoWrap(true))
		// The same button stays as a card opens and closes, and has the focus again.
		box.Style(s.NoShrink(true), s.Dynamic(func() s.Attr {
			if tightly() {
				return s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Height(theme.PlateTight), s.Padding(0, 19, 0, theme.Space12), s.Gap(theme.Space4))
			}
			return s.Of(s.Direction(s.Vertical), s.Height(theme.PlateCardHeight), s.PaddingX(theme.Space16))
		}))
		label := func(text func() string) {
			// The times keep their room; in a narrow column this gives way.
			ui.Text(text).Style(component.TextStyle(theme.Text12), s.SingleLine(true), s.MinWidth(0), s.Shrink(1), s.Dynamic(rank))
		}
		own := func() s.Color { return look().Clock.Text }
		box.Children(func() {
			ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.MarginLeft(-2)).Children(func() {
				identity(theme.Space12-2, func() {
					ui.Text(name).Style(of(theme.Text14, theme.PlateNameLong), s.FontWeight(s.Semibold), s.SingleLine(true), s.Dynamic(func() s.Attr { return s.TextColor(look().Name) }))
					ui.Text(note).Style(component.TextStyle(theme.Text12), s.SingleLine(true), s.Dynamic(rank))
				})
				ui.Show(func() bool { return !tightly() }, func() { ui.Box().Style(s.Grow(1)) })
				ui.Show(turn, func() {
					ui.Show(tightly, func() {
						ui.Box().Style(s.NoShrink(true), s.AlignSelf(s.Start), s.MarginLeft(theme.Space4)).Children(func() { stamp(theme.PlateTightTurn, theme.PlateTightTurn, theme.Text12) })
					}, func() { stamp(theme.PlateCardTurnWidth, theme.PlateCardTurnHeight, theme.Text14) })
				})
			})
			ui.Show(func() bool { return mainTime() != "" }, func() {
				ui.Show(tightly, func() {
					line := func(what, time func() string, size float32, weight s.Weight) {
						ui.Row().Style(s.Height(theme.PlateTightRow), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
							label(what)
							ui.Text(time).Style(s.NoShrink(true), of(theme.Text14, size), serif, s.FontWeight(weight), ink(own))
						})
					}
					ui.Column().Style(s.NoShrink(true), s.Width(theme.PlateTightClocks)).Children(func() {
						line(locales.GameTime, mainTime, theme.PlateTightClock, s.Bold)
						ui.Show(func() bool { return stepTime() != "" }, func() { line(locales.MoveTime, stepTime, theme.PlateTightStep, s.Semibold) })
					})
				}, func() {
					ui.Row().Style(s.NoShrink(true), s.Height(theme.PlateCardHeight-theme.PlateCardHead), s.Align(s.Center), s.Gap(theme.Space8)).Children(func() {
						label(locales.GameTime)
						ui.Text(mainTime).Style(s.NoShrink(true), of(theme.Text14, theme.PlateCardClock), serif, s.FontWeight(s.Bold), ink(own))
						ui.Box().Style(s.Grow(1))
						ui.Show(func() bool { return stepTime() != "" }, func() {
							label(locales.MoveTime)
							ui.Text(stepTime).Style(s.NoShrink(true), of(theme.Text14, theme.PlateCardStep), serif, s.FontWeight(s.Semibold), ink(own))
						})
					})
				})
			})
		})
		return
	}

	box.Style(s.NoShrink(true), s.Align(s.Center), s.Gap(theme.Space8), s.Dynamic(func() s.Attr {
		if look().Long {
			return s.Of(s.Height(theme.PlateHeightLong), s.Padding(0, theme.Space12, 0, theme.Space4))
		}
		return s.Of(s.Height(theme.PlateHeight), s.Padding(0, theme.Space8, 0, theme.Space4))
	}))
	box.Children(func() {
		ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
			identity(theme.Space8, func() {
				ui.Text(name).Style(size(theme.Text14, theme.PlateNameLong), s.FontWeight(s.Semibold), s.SingleLine(true), s.Dynamic(func() s.Attr { return s.TextColor(look().Name) }))
				ui.Text(note).Style(size(theme.Text10, theme.PlateNoteLong), s.SingleLine(true), s.Dynamic(rank))
			})
		})
		ui.Show(func() bool { return large() && look().Turn.Text.A > 0 }, func() { stamp(theme.PlateTurnWidth, theme.PlateTurnHeight, theme.Text14) })
		ui.Show(func() bool { return mainTime() != "" }, func() {
			ui.Column().Style(s.NoShrink(true), s.Align(s.End)).Children(func() {
				ui.Text(mainTime).Style(size(theme.Text14, theme.PlateClockLong), s.FontWeight(s.Semibold), s.NoWrap(true), s.Dynamic(func() s.Attr {
					if large() {
						return s.Of(component.Font(theme.FamilyVs), s.FontWeight(s.Bold))
					}
					return s.Of()
				}), ink(func() s.Color {
					if k := look(); k.Long {
						return k.Clock.Text
					}
					return look().Name
				}))
				ui.Text(func() string {
					if step := stepTime(); step != "" {
						return locales.MoveClock(step)
					}
					return ""
				}).Style(size(theme.Text10, theme.PlateNoteLong), s.NoWrap(true), ink(func() s.Color { return look().Rank }))
			})
		})
	})
}
