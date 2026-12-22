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
			step = locales.MoveClock(clockString(stepMs))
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
		component.ConfirmDialog(open, component.Confirm{Title: title, Text: text, Cancel: locales.Cancel, Confirm: confirm, Danger: danger, OnConfirm: then})
	}
	ask(leaving, locales.LeaveTitle, locales.LeaveText, locales.LeaveConfirm, true, e.Core.LocalResign)
	ask(resigning, locales.ResignTitle, locales.ResignText, locales.Resign, true, e.Core.LocalResign)
	ask(restarting, locales.RestartTitle, locales.RestartText, locales.Restart, false, e.Core.LocalRestart)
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
			save.reset()       // a new game ended
			menu.Set(false)    // the game may end on time with the menu open
			leaving.Set(false) // or with a question about ending it
			resigning.Set(false)
			restarting.Set(false)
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
	theirs := func() {
		plate(e, turn(computer), func() *string { return &bot }, locales.Computer, func() string {
			return sideName(computer()) + " · " + levelName(game.Get().Level)
		}, func() (string, string, int) { return clock(computer()) }, nil)
	}
	mine := func() {
		plate(e, turn(user), func() *string { return e.me().Avatar }, func() string { return shownName(e.me().Name, e.me().Guest) }, func() string { return sideName(user()) }, func() (string, string, int) { return clock(user()) }, nil)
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
	drawBoard := func() {
		ui.Show(func() bool { return game.Get().Active }, func() {
			boardAt = component.GameBoard(func() board.Snapshot { return game.Get().Board }, boardSkin(e, layout),
				func() bool { return e.Settings.Get().Coordinates }, e.Core.LocalTap, e.Lifted, e.Landed, e.Refused, urgent)
			component.BoardGlow(urgent)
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
		{icon: resignIcon, label: locales.Resign, danger: true, off: ended, do: func() { resigning.Set(true) }},
		{icon: logOutIcon, label: locales.Leave, danger: true, do: leave},
	}

	scene(e, layout, &boardAt, res)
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
			bottom: func() {
				ui.Show(func() bool { return !res.ended() }, func() { actionRow(items) })
				mine()
			},
			board: func() { res.boardArea(e, layout, 0, parts, nil, drawBoard) },
			above: func() { res.hold(theme.CapturedPiece, func() { captured(computer) }) },
			below: func() { res.hold(theme.ToolKey, func() { toolRow(func() { captured(user) }, sandboxKey) }) },
			ended: res.ended, result: panel})
	}, func() {
		ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Padding(theme.Space8, theme.Space8, theme.Space16), s.Gap(theme.Space8)).Children(func() {
			modeLabel(e, locales.ComputerGame)
			plateRow(layout, func() {
				plateBox(layout, theirs)
				plateBox(layout, mine)
			})
			ui.Box().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
				res.boardArea(e, layout, portraitGame, parts, func() { captured(computer) }, drawBoard)
			})
			ui.Show(res.ended, panel, func() {
				toolRow(func() { captured(user) }, sandboxKey)
				ui.Row().Style(s.NoShrink(true), s.PaddingX(theme.Space4), s.Align(s.Center)).Children(func() {
					gameMenu(e, menu, items, 3)
				})
			})
		})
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

// modeLabel is the label of the kind of game at the top of a game page.
func modeLabel(e Env, title func() string) {
	mode := ui.Row().Style(s.AlignSelf(s.Center), s.PaddingX(theme.Space16), s.Radius(theme.RadiusFull))
	paint(mode, func() skin.Label { return e.Skin.Get().Scene.Mode }, func(p *ui.Painter, r ui.Rect, l skin.Label) {
		p.FillGradient(r, l.Face, r.H/2)
		p.Border(r, l.Edge, 1, r.H/2)
	})
	mode.Children(func() {
		ui.Text(title).Style(component.TextStyle(theme.Title12), s.Dynamic(func() s.Attr { return s.TextColor(e.Skin.Get().Scene.Mode.Text) }))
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

// scene is what lies behind the game, and behind its end once res shows it.
func scene(e Env, band func() int, board *ui.Element, res *ending) {
	back := ui.Box().AccessHidden(true).Style(toScreenEdges())
	type view struct {
		skin.Scene
		wide, small bool
	}
	small, since := false, time.Time{} // the board's size last drawn, and since when
	paint(back, func() view {
		k := e.Skin.Get().Scene
		return view{k, k.Faded != nil && band() == bandWide, res.showing.Get()}
	}, func(p *ui.Painter, r ui.Rect, look view) {
		res.still = p.ReduceMotion()
		if look.wide {
			if look.small != small {
				small, since = look.small, p.Now()
			}
			if p.Now().Sub(since) < resultShrinkAt+resultShrink { // the stone goes with the board
				p.AnimationFrame()
			}
			wideScene(p, r, look.Scene, (*board).Bounds())
			return
		}
		p.FillGradient(r, look.Back, 0)
		if look.Picture != nil {
			p.Image(look.Picture, r, ui.Cover)
		}
	})
	res.wash(e, band)
}

// boardSkin is the skin a game's board is drawn in: bare in a wide window
// whose scene has a stone for it.
func boardSkin(e Env, band func() int) func() *skin.Skin {
	return func() *skin.Skin {
		if k := e.Skin.Get(); k.OnStone != nil && band() == bandWide {
			return k.OnStone
		} else {
			return k
		}
	}
}

// wideScene is a wide window's scene of a skin with Mist: the ground, the
// picture's hills and water at its top and bottom, and the faded picture laid
// so that the board at lies on its stone.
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
func plate(e Env, turn func() bool, avatar func() *string, name, note func() string, clock func() (main, step string, low int), onAvatar func()) {
	look := func() skin.Plate {
		if turn() {
			return e.Skin.Get().PlateTurn
		}
		return e.Skin.Get().Plate
	}
	box := ui.Row().Label(func() string {
		if turn() {
			return name() + " " + locales.ToMove()
		}
		return name()
	}).Style(s.NoShrink(true), s.Height(theme.PlateHeight), s.Padding(0, theme.Space8, 0, theme.Space4), s.Align(s.Center), s.Gap(theme.Space8))
	paint(box, look, func(p *ui.Painter, r ui.Rect, k skin.Plate) {
		if k.Glow.A > 0 {
			p.Shadow(r, theme.RadiusMd, 0, 0, theme.Space8, 0, k.Glow)
		}
		p.FillGradient(r, k.Face, theme.RadiusMd)
		p.Border(r, k.Edge, 1, theme.RadiusMd)
	})
	box.Children(func() {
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
		ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
			ui.Text(name).Style(component.TextStyle(theme.Text14), s.FontWeight(s.Semibold), s.SingleLine(true), s.Dynamic(func() s.Attr { return s.TextColor(look().Name) }))
			ui.Text(note).Style(component.TextStyle(theme.Text10), s.SingleLine(true), s.Dynamic(func() s.Attr { return s.TextColor(look().Rank) }))
		})
		// ink is a time's colour: the plate's own, red in the last seconds.
		ink := func(own func() s.Color) s.Attr {
			return s.Dynamic(func() s.Attr {
				if _, _, low := clock(); low > 0 {
					return s.TextColor(e.Skin.Get().Marks.Check)
				}
				return s.TextColor(own())
			})
		}
		ui.Show(func() bool { main, _, _ := clock(); return main != "" }, func() {
			ui.Column().Style(s.NoShrink(true), s.Align(s.End)).Children(func() {
				ui.Text(func() string { main, _, _ := clock(); return main }).Style(component.TextStyle(theme.Text14), s.FontWeight(s.Semibold), s.NoWrap(true), ink(func() s.Color { return look().Name }))
				ui.Text(func() string { _, step, _ := clock(); return step }).Style(component.TextStyle(theme.Text10), s.NoWrap(true), ink(func() s.Color { return look().Rank }))
			})
		})
		// A skin whose plates do not light up marks the turn with a stamp.
		ui.Show(func() bool { return look().Stamp.Text.A > 0 }, func() {
			stamp := ui.Row().AccessHidden(true).Style(s.NoShrink(true), s.PaddingX(theme.Space4), s.Radius(theme.RadiusSm))
			paint(stamp, func() skin.Label { return look().Stamp }, func(p *ui.Painter, r ui.Rect, l skin.Label) { p.FillGradient(r, l.Face, theme.RadiusSm) })
			stamp.Children(func() {
				ui.Text(locales.TurnStamp).Style(component.TextStyle(theme.Kai12), s.Dynamic(func() s.Attr { return s.TextColor(look().Stamp.Text) }))
			})
		})
	})
}
