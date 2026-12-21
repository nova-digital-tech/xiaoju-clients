package page

import (
	"fmt"
	"strconv"
	"strings"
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
			component.PrimaryButton(component.Normal, locales.StartGame, start).Style(s.MarginTop(theme.Space20))
		})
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
// only by losing it; the result then stays on the final board until the user
// plays again or goes back (product doc §12.2, §13.2).
func ComputerGame(e Env) {
	// The page keeps the game's last picture while it goes away, after the
	// core has closed the game.
	game := ui.NewSignalFunc(e.Local.Peek(), nil)
	// got is when the shown snapshot came, from which its clock counts down.
	c := ui.Current()
	got := c.Now()
	ui.WatchFunc(e.Local.Get, func(g, _ local.Snapshot) {
		if g.Active {
			got = c.Now()
			game.Set(g)
		}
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

	leaving, resigning, restarting := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	// mayLeave asks when the game is under way. The window may ask over another
	// question, which goes then.
	mayLeave := func() bool {
		if g := e.Local.Peek(); !g.Active || g.Board.Status.Over {
			return true
		}
		resigning.Set(false)
		restarting.Set(false)
		leaving.Set(true)
		return false
	}
	leave := func() {
		if !mayLeave() {
			return
		}
		e.Core.CloseLocalGame()
		e.Router.Back()
	}
	e.BeforeClose(func() bool { leave(); return false })
	ui.OnCleanup(func() { e.BeforeClose(nil) })
	ask := func(open *ui.Signal[bool], title, text, confirm func() string, danger bool, then func()) {
		component.ConfirmDialog(open, component.Confirm{Title: title, Text: text, Cancel: locales.Cancel, Confirm: confirm, Danger: danger, OnConfirm: then, Skin: e.Skin.Peek})
	}
	ask(leaving, locales.LeaveTitle, locales.LeaveText, locales.LeaveConfirm, true, e.Core.LocalResign)
	ask(resigning, locales.ResignTitle, locales.ResignText, locales.Resign, true, e.Core.LocalResign)
	ask(restarting, locales.RestartTitle, locales.RestartText, locales.Restart, false, e.Core.LocalRestart)
	setting := ui.NewSignal(false)
	// The result shows over the final board, until a new game or the user
	// leaves.
	res, menu := newEnding(e), ui.NewSignal(false)
	save := newSaveGame(e, func() string { return savedName("", locales.ComputerGame(), c.Now().UnixMilli()) }, func() string {
		return locales.SavedSummary(locales.ComputerGame(), game.Get().Plies)
	}, e.Core.SaveLocalGame, func() { e.Open(core.PageLogin, "") })
	showResult := afterSeal(res.over)
	ui.Watch(over, func(now, _ bool) {
		showResult(now, game.Peek().Board.Status)
		if now {
			save.reset()       // a new game ended
			menu.Set(false)    // the game may end on time with the menu open
			leaving.Set(false) // or with a question about ending it
			resigning.Set(false)
			restarting.Set(false)
		}
	})

	// The system's Back, the swipe on a phone and the router's own keys.
	back := res.orBack(leave)
	ui.Shortcut(0, ui.KeyBack, back)
	ui.Shortcut(ui.Cmd, ui.KeyBracketLeft, back)
	ui.Shortcut(ui.Alt, ui.KeyLeft, back)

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
	tools := func() {
		ui.Row().Style(s.Gap(theme.ToolKeyGap)).Children(func() {
			res.reviewKey(e, kept, review)
			sandboxKey()
		})
	}

	layout := band()
	turn := func(side func() rules.Color) func() bool {
		return func() bool { b := game.Get().Board; return !b.Status.Over && b.Turn == side() }
	}
	bot := component.AvatarComputer
	theirs := func() {
		plate(e, turn(computer), func() *string { return &bot }, locales.Computer, func() string {
			return sideName(computer()) + " · " + levelName(game.Get().Level)
		}, func() (string, string, int) { return clock(computer()) }, nil, func() bool { return computer() == rules.Red }, false,
			plateMore{who: func() string { return levelName(game.Get().Level) }})
	}
	mine := func() {
		plate(e, turn(user), func() *string { return e.me().Avatar }, func() string { return shownName(e.me().Name, e.me().Guest) }, func() string { return sideName(user()) }, func() (string, string, int) { return clock(user()) }, nil, func() bool { return user() == rules.Red }, true, plateMore{who: locales.WhoYou})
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
	var boardAt ui.Element // for the scene to lie under it
	theBoard := func() {
		ui.Show(func() bool { return game.Get().Active }, func() {
			boardAt = component.Board(func() board.Snapshot { return game.Get().Board }, boardSkin(e, layout),
				func() bool { return e.Settings.Get().Coordinates }, e.Core.LocalTap, e.Lifted, e.Landed, e.Refused)
			component.BoardGlow(urgent)
		})
	}
	ended := func() string {
		if over() {
			return locales.GameEnded()
		}
		return ""
	}
	items := []menuItem{
		{icon: undoIcon, label: locales.Undo, do: e.Core.LocalUndo, left: locales.AsksUnlimited, off: func() string {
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
		{icon: resignIcon, label: locales.Resign, danger: true, off: ended, do: func() { resigning.Set(true) }},
		{icon: logOutIcon, label: locales.Leave, danger: true, do: leave},
	}

	scene(e, layout, &boardAt)
	ui.Show(func() bool { return layout() == bandWide }, func() {
		threeColumns(e, columns{title: locales.ComputerGame, setting: func() { setting.Set(true) },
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
			round: func() string { return locales.RoundNumber(game.Get().Plies/2 + 1) },
			bottom: func() {
				ui.Show(res.peeking.Get, res.key, func() { actionRow(e, items) })
				mine()
			},
			board: theBoard, above: func() { captured(computer) }, below: func() { toolRow(func() { captured(user) }, tools) }})
	}, func() {
		ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Padding(theme.Space8, theme.Space8, theme.Space16), s.Gap(theme.Space8)).Children(func() {
			topRows(e, layout, locales.ComputerGame, theirs, mine, func() string {
				if g := game.Get(); !g.Board.Status.Over {
					return locales.RoundNumber(g.Plies/2 + 1)
				}
				return ""
			}, func() string {
				g := game.Get()
				switch {
				case g.Board.Status.Over:
					return locales.GameEnded()
				case g.Board.Turn == user():
					return locales.YourTurn()
				}
				return locales.TheirTurn()
			}, nil)
			onStone(e, func() {
				captured(computer)
				ui.Box().Style(s.Grow(1), s.MinHeight(0)).Children(theBoard)
				toolRow(func() { captured(user) }, tools)
			})
			ui.Row().Style(s.NoShrink(true), s.PaddingX(theme.Space4), s.Align(s.Center)).Children(func() {
				gameMenu(e, menu, items, 3)
				endingKey(res, true)
			})
		})
	})
	boardSettings(e, setting)
	resultCard(e, res, func() int {
		st := game.Get().Board.Status
		switch {
		case st.Drawn:
			return drawn
		case st.Winner == user():
			return won
		}
		return lost
	}, func() string { return result(game.Get().Board.Status) }, nil, func() {
		saveAndReview(e, save, save.done.Get, func() bool { return !kept() }, review)
	}, e.Core.LocalRestart, leave)
}

// toolRow is the row under the board: what left makes, then the board's tools
// (棋盘功能区) at its right end.
func toolRow(left, tools func()) {
	ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.PaddingX(theme.Space4)).Children(func() {
		ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(left)
		tools()
	})
}

// clockTick is how often a running clock's text changes.
const clockTick = 250 * time.Millisecond

// clockString shows ms left as minutes and seconds, rounded up: 0:00 only
// when the time is out.
func clockString(ms int64) string {
	sec := max(0, (ms+999)/1000)
	return fmt.Sprintf("%d:%02d", sec/60, sec%60)
}

// twoDigits writes a time of clockString with two digits of minutes, as the
// cards and the wide plates show it: 9:42 as 09:42.
func twoDigits(t string) string {
	if i := strings.IndexByte(t, ':'); i == 1 {
		return "0" + t
	}
	return t
}

func sideName(c rules.Color) string {
	if c == rules.Red {
		return locales.SideRed()
	}
	return locales.SideBlack()
}

// modeLabel is the label of the kind of game at the top of a game page.
func modeLabel(e Env, title func() string) {
	mode := ui.Row().Style(s.AlignSelf(s.Center), s.PaddingX(theme.Space16), s.Radius(theme.RadiusFull))
	paint(mode, func() skin.Label { return e.Skin.Get().Scene.Mode }, func(p *ui.Painter, r ui.Rect, l skin.Label) {
		p.FillGradient(r, l.Face, r.H/2)
		p.Border(r, l.Edge, 1, r.H/2)
	})
	mode.Children(func() {
		ui.Text(title).Style(s.Dynamic(func() s.Attr {
			k := e.Skin.Get().Scene
			if k.ModeKai {
				return s.Of(component.TextStyle(theme.Kai16), s.FontSize(theme.ModeKaiText), s.FontWeight(s.Semibold), s.LetterSpacing(theme.ModeSpacing), s.TextColor(k.Mode.Text))
			}
			return s.Of(component.TextStyle(theme.Title12), s.TextColor(k.Mode.Text))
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

// scene is what lies behind the game, up to the edges of the screen: the
// skin's picture, and its veils over the picture's top and bottom. A picture
// with a place for the board (skin.Scene.Grid) is laid so that board, the
// game's, lies there, and no smaller than fills the screen.
func scene(e Env, band func() int, board *ui.Element) {
	safe := ui.Current().SafeArea()
	back := ui.Box().AccessHidden(true).Style(s.Position(s.Absolute), s.Dynamic(func() s.Attr {
		in := safe.Get()
		return s.Insets(-in.Top, -in.Right, -in.Bottom, -in.Left)
	}))
	type view struct {
		skin.Scene
		wide bool
	}
	paint(back, func() view { k := e.Skin.Get().Scene; return view{k, k.Faded != nil && band() == bandWide} }, func(p *ui.Painter, r ui.Rect, look view) {
		if look.wide {
			wideScene(p, r, look.Scene, board.Bounds())
			return
		}
		p.FillGradient(r, look.Back, 0)
		if at := board.Bounds(); look.Grid.W > 0 && at.W > 0 {
			g, to := component.BoardGrid(at), look.Grid
			k := g.W / to.W
			// About the middle of the board, as much larger as covers r.
			cx, cy := g.X+g.W/2, g.Y+g.H/2
			w, h := look.Picture.Size()
			left, top := (to.X+to.W/2)*k, (to.Y+to.H/2)*k
			f := max(1, (cx-r.X)/left, (r.X+r.W-cx)/(float32(w)*k-left), (cy-r.Y)/top, (r.Y+r.H-cy)/(float32(h)*k-top))
			k *= f
			p.Image(look.Picture, ui.Rect{X: cx - (to.X+to.W/2)*k, Y: cy - (to.Y+to.H/2)*k, W: float32(w) * k, H: float32(h) * k}, ui.Cover)
		} else if look.Picture != nil {
			p.Image(look.Picture, r, ui.Cover)
		}
		h := r.H * theme.SceneVeil
		if c := look.Veil[0]; c.A > 0 {
			p.FillGradient(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: h}, ui.LinearGradient{Angle: 180, From: c, To: c.Alpha(0)}, 0)
		}
		if c := look.Veil[1]; c.A > 0 {
			p.FillGradient(ui.Rect{X: r.X, Y: r.Y + r.H - h, W: r.W, H: h}, ui.LinearGradient{Angle: 180, From: c.Alpha(0), To: c}, 0)
		}
	})
}

// sceneEnds draws picture's top and bottom over r, as wide as r, each fading
// toward the middle into the ground under it, whose colour at y ground gives.
func sceneEnds(p *ui.Painter, r ui.Rect, picture *ui.Bitmap, ground func(y float32) s.Color) {
	w, h := picture.Size()
	k := r.W / float32(w)
	part := func(top bool, height, alpha float32) {
		dst := ui.Rect{X: r.X, Y: r.Y, W: r.W, H: min(r.H/2, r.W*height)}
		src := ui.Rect{W: float32(w), H: dst.H / k}
		fade := ui.Rect{X: r.X, W: r.W, H: dst.H * theme.SceneFade}
		if top {
			fade.Y = dst.Y + dst.H - fade.H
		} else {
			dst.Y, src.Y = r.Y+r.H-dst.H, float32(h)-src.H
			fade.Y = dst.Y
		}
		p.ImageRegion(picture, src, dst, ui.ImageOptions{Tint: theme.Untinted.Alpha(alpha)})
		from, to := ground(fade.Y), ground(fade.Y+fade.H)
		if top {
			from = from.Alpha(0)
		} else {
			to = to.Alpha(0)
		}
		p.FillGradient(fade, ui.LinearGradient{Angle: 180, From: from, To: to}, 0)
	}
	part(true, theme.SceneHills, theme.SceneHillsAlpha)
	part(false, theme.SceneWater, theme.SceneWaterAlpha)
}

// pageScene lies behind a page with a board but without the scene, up to the
// edges of the screen, in a skin with a ground for such pages (skin.Page):
// that ground, the scene's picture showing at its top and bottom.
func pageScene(e Env) {
	safe := ui.Current().SafeArea()
	back := ui.Box().AccessHidden(true).Style(s.Position(s.Absolute), s.Dynamic(func() s.Attr {
		in := safe.Get()
		return s.Insets(-in.Top, -in.Right, -in.Bottom, -in.Left)
	}))
	paint(back, e.Skin.Get, func(p *ui.Painter, r ui.Rect, k *skin.Skin) {
		if k.Page.A == 0 {
			return
		}
		p.Fill(r, k.Page, 0)
		sceneEnds(p, r, k.Scene.Picture, func(float32) s.Color { return k.Page })
	})
}

// wideScene draws a wide window's scene over r, for a board at at: the
// ground, the picture's top and bottom, as wide as r, fading into it, and
// the faded picture under the board.
func wideScene(p *ui.Painter, r ui.Rect, look skin.Scene, at ui.Rect) {
	p.FillGradient(r, look.Mist, 0)
	sceneEnds(p, r, look.Picture, func(y float32) s.Color {
		t, stops := (y-r.Y)/r.H, look.Mist.Stops
		for i := 1; i < len(stops); i++ {
			if a, b := stops[i-1], stops[i]; t <= b.At {
				return a.Color.Mix(b.Color, (t-a.At)/(b.At-a.At))
			}
		}
		return stops[len(stops)-1].Color
	})
	w, h := look.Picture.Size()
	if at.W > 0 {
		g, to := component.BoardGrid(at), look.Grid
		k := g.W / to.W
		p.Image(look.Faded(), ui.Rect{X: g.X - to.X*k, Y: g.Y - to.Y*k, W: float32(w) * k, H: float32(h) * k}, ui.Cover)
	}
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

// plate is a player's name plate, lit while turn says it is the player's.
//
// clock gives the main time and the move time shown at its right, "" for
// none; they keep their room, and the name and note give way. low, above
// zero, is how many of the player's last ten seconds are left: the times are
// red then.
func plate(e Env, turn func() bool, avatar func() *string, name, note func() string, clock func() (main, step string, low int), onAvatar func(), red func() bool, mine bool, more plateMore) {
	layout := band()
	// kind: a card, or with a wide look the plate of the middle or the wide band.
	kind := func() int {
		if e.Skin.Get().Wide == nil {
			return bandNarrow
		}
		return layout()
	}
	ui.Show(func() bool { return kind() == bandWide }, func() {
		widePlate(e, avatar, name, more, clock, onAvatar, red, mine, false)
	}, func() {
		ui.Show(func() bool { return kind() == bandMedium }, func() {
			widePlate(e, avatar, name, more, clock, onAvatar, red, mine, true)
		}, func() {
			cardPlate(e, turn, avatar, name, note, clock, onAvatar, red, mine, more)
		})
	})
}

// cardPlate is the plate of the portrait layouts, and of a wide window in a
// skin without a wide look.
func cardPlate(e Env, turn func() bool, avatar func() *string, name, note func() string, clock func() (main, step string, low int), onAvatar func(), red func() bool, mine bool, more plateMore) {
	look := func() skin.Plate {
		k := e.Skin.Get()
		switch {
		case k.PlateRed != nil && red():
			return *k.PlateRed
		case k.PlateRed == nil && turn():
			return k.PlateTurn
		}
		return k.Plate
	}
	box := ui.Row().Label(func() string {
		if turn() {
			return name() + " " + locales.ToMove()
		}
		return name()
	}).Style(s.NoShrink(true), s.Align(s.Center), s.Gap(theme.Space8), s.Dynamic(func() s.Attr {
		if look().Card {
			return s.Of(s.Height(theme.PlateCardHeight), s.PaddingX(theme.Space8))
		}
		return s.Of(s.Height(theme.PlateHeight), s.Padding(0, theme.Space8, 0, theme.Space4))
	}))
	paint(box, look, func(p *ui.Painter, r ui.Rect, k skin.Plate) {
		if k.Glow.A > 0 {
			p.Shadow(r, k.Radius, 0, 0, theme.Space8, 0, k.Glow)
		}
		p.FillGradient(r, k.Face, k.Radius)
		p.Border(r, k.Edge, 1, k.Radius)
	})
	// A skin whose plates do not light up marks the turn with a stamp.
	stamp := func() {
		ui.Show(func() bool { return look().Stamp.Text.A > 0 }, func() {
			stamp := ui.Row().AccessHidden(true).Style(s.NoShrink(true), s.PaddingX(theme.Space4), s.Radius(theme.RadiusSm))
			paint(stamp, func() skin.Label { return look().Stamp }, func(p *ui.Painter, r ui.Rect, l skin.Label) { p.FillGradient(r, l.Face, theme.RadiusSm) })
			stamp.Children(func() {
				ui.Text(locales.TurnStamp).Style(component.TextStyle(theme.Kai12), s.Dynamic(func() s.Attr { return s.TextColor(look().Stamp.Text) }))
			})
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
	face := func() {
		ring := ui.Box().Style(s.NoShrink(true), s.Dynamic(func() s.Attr { return s.Padding(look().AvatarRing) }))
		paint(ring, look, func(p *ui.Painter, r ui.Rect, k skin.Plate) {
			p.Fill(r, k.Avatar, r.H/2)
			p.Border(r, k.AvatarEdge, 1, r.H/2)
			halo := grow(r, theme.PlateHaloGap)
			p.Border(halo, k.Halo, theme.PlateHalo, halo.H/2)
		})
		ring.Children(func() {
			component.AvatarSized(func() float32 { return look().AvatarSize - 2*look().AvatarRing }, avatar)
			if onAvatar != nil { // a press on the avatar opens the player card
				component.Pressable(onAvatar).Label(func() string { return locales.PlayerOf(name()) }).Style(s.Position(s.Absolute), s.Insets(0))
			}
		})
	}
	// card is the plate of a skin whose plates are cards.
	card := func() {
		mark := func(of func() string) {
			ui.Text(of).Style(component.TextStyle(theme.Kai12), s.FontSize(theme.PlateCardMark), s.NoWrap(true), s.Dynamic(func() s.Attr { return s.TextColor(look().Rank) }))
		}
		words := func() {
			end := s.Align(s.Start)
			if mine {
				end = s.Align(s.End)
			}
			ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), end).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(theme.Space4), s.MaxWidth(s.Fill)).Children(func() {
					ui.Text(name).Style(component.TextStyle(theme.Text16), s.FontSize(theme.PlateCardName), s.FontWeight(s.Bold), s.SingleLine(true), s.MinWidth(0), s.Dynamic(func() s.Attr { return s.TextColor(look().Name) }))
					// A friend game's card says who the player is and the side.
					identity := func() string {
						if more.identity != nil {
							return more.identity()
						}
						return ""
					}
					ui.Text(func() string {
						if id := identity(); id != "" {
							return id
						}
						return note()
					}).Style(component.TextStyle(theme.Text10), s.NoWrap(true), s.NoShrink(true), s.Dynamic(func() s.Attr {
						if k := look(); identity() != "" && k.Who.A > 0 {
							return s.TextColor(k.Who)
						} else {
							return s.TextColor(k.Rank)
						}
					}))
				})
				ui.Show(func() bool { main, _, _ := clock(); return main != "" }, func() {
					ui.Row().Style(s.Align(s.Center), s.Gap(theme.Space4)).Children(func() {
						mark(locales.ClockGame)
						ui.Text(func() string { main, _, _ := clock(); return twoDigits(main) }).Style(component.TextStyle(theme.Numeral14), s.FontSize(theme.Text12.Size), s.NoWrap(true), s.MarginRight(theme.Space4), ink(func() s.Color { return look().Clock.Text }))
						ui.Show(func() bool { _, step, _ := clock(); return step != "" }, func() {
							mark(locales.ClockMove)
							ui.Text(func() string { _, step, _ := clock(); return twoDigits(step) }).Style(component.TextStyle(theme.Numeral14), s.FontSize(theme.Text12.Size), s.NoWrap(true), ink(func() s.Color { return look().Step }))
						})
					})
				})
			})
		}
		if mine {
			words()
			face()
		} else {
			face()
			words()
		}
	}
	box.Children(func() {
		ui.Show(func() bool { return e.Skin.Get().Plate.Card }, card, func() {
			face()
			ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
				ui.Text(name).Style(component.TextStyle(theme.Text14), s.FontWeight(s.Semibold), s.SingleLine(true), s.Dynamic(func() s.Attr { return s.TextColor(look().Name) }))
				ui.Text(note).Style(component.TextStyle(theme.Text10), s.SingleLine(true), s.Dynamic(func() s.Attr { return s.TextColor(look().Rank) }))
			})
			ui.Show(func() bool { main, _, _ := clock(); return main != "" }, func() {
				ui.Column().Style(s.NoShrink(true), s.Align(s.End)).Children(func() {
					ui.Text(func() string { main, _, _ := clock(); return main }).Style(component.TextStyle(theme.Text14), s.FontWeight(s.Semibold), s.NoWrap(true), ink(func() s.Color { return look().Name }))
					ui.Text(func() string {
						if _, step, _ := clock(); step != "" {
							return locales.MoveClock(step)
						}
						return ""
					}).Style(component.TextStyle(theme.Text10), s.NoWrap(true), ink(func() s.Color { return look().Rank }))
				})
			})
			stamp()
		})
	})
}

// statusStrip is the strip under the plates of a skin that has one: status,
// whose move it is, and for bubbleTime each new message, which said gives
// while it shows ("" otherwise; nil in a game without a chat).
func statusStrip(e Env, status, said func() string) {
	look := func() skin.Label { return e.Skin.Get().Status }
	line := func() string {
		if said != nil {
			if r := []rune(said()); len(r) > theme.ChatBubbleChars+1 {
				return string(r[:theme.ChatBubbleChars]) + "…"
			} else if len(r) > 0 {
				return string(r)
			}
		}
		return status()
	}
	ui.Show(func() bool { return look().Text.A > 0 }, func() {
		strip := ui.Row().Role(ui.RoleStatus).Label(line).Style(s.AlignSelf(s.Center), s.NoShrink(true), s.MinWidth(theme.StatusStripWidth), s.Height(theme.StatusStripHeight),
			s.PaddingX(theme.Space12), s.Align(s.Center), s.Justify(s.Center))
		paint(strip, look, func(p *ui.Painter, r ui.Rect, l skin.Label) { p.FillGradient(r, l.Face, r.H/2) })
		strip.Children(func() {
			ui.Text(line).AccessHidden(true).Style(component.TextStyle(theme.Kai12), s.FontSize(theme.StatusStripText), s.FontWeight(s.Bold), s.NoWrap(true),
				s.Dynamic(func() s.Attr { return s.TextColor(look().Text) }))
		})
	})
}
