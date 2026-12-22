package page

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/core/local"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// EditorArg is the argument of the game page that shows Simulation.
const EditorArg = "editor"

// The icons of the editor's menu and the simulation's, as the visual draft
// draws them.
var (
	moreIcon  = icon("M4 11a.9.9 0 1 0 .01 0M11 11a.9.9 0 1 0 .01 0M18 11a.9.9 0 1 0 .01 0")
	flipIcon  = icon("M7 3v16M3 7l4-4 4 4M15 19V3M11 15l4 4 4-4")
	copyIcon  = icon("M8 8h12v13H8zM4 16H3V3h12v1")
	pasteIcon = icon("M8 5H5v16h14V5h-3M9 3h6v5H9ZM12 11v7m-3-3 3 3 3-3")
	trashIcon = icon("M4 6h14M8 6V3h6v3M6 7l1 12h8l1-12")
	endIcon   = icon("M3 11l5 5 11-11")
)

var setupTexts = map[local.SetupCode]func() string{
	local.SetupFEN:             locales.SetupFen,
	local.SetupKingCount:       locales.SetupKingCount,
	local.SetupKingPlace:       locales.SetupKingPlace,
	local.SetupPieceCount:      locales.SetupPieceCount,
	local.SetupAdvisorPlace:    locales.SetupAdvisorPlace,
	local.SetupBishopPlace:     locales.SetupBishopPlace,
	local.SetupPawnPlace:       locales.SetupPawnPlace,
	local.SetupKingsFacing:     locales.SetupKingsFacing,
	local.SetupOpponentInCheck: locales.SetupOpponentInCheck,
}

// standardSquares is the standard start, which needs no question to set up
// again.
var standardSquares = func() [rules.Squares]rules.Piece {
	e, _ := local.EditorFrom(rules.StartFEN) // always parses
	return e.Snapshot().Squares
}()

// setup is what the editor's board shows of ed: its position and the pieces
// behind the last failed start.
func setup(ed local.EditorSnapshot) component.Setup {
	st := component.Setup{Squares: ed.Squares, Remaining: ed.Remaining, Flipped: ed.Flipped}
	if ed.Error != nil {
		st.Marked = ed.Error.Squares
	}
	return st
}

// Simulation is the editor (P22) and, once its position starts, the simulated
// game on it (P23), in which the user moves both sides (product doc §8). Back
// leaves the editor, and returns from the game to the editor, as 重新摆棋 does.
func Simulation(e Env) {
	playing := ui.NewSignal(false)
	// starting: 开始 was pressed and the editor has not answered yet.
	starting := false
	ui.WatchFunc(e.Editor.Get, func(ed, _ local.EditorSnapshot) {
		switch {
		case !starting:
		case ed.Start != "":
			starting = false
			playing.Set(true)
		case ed.Error != nil:
			starting = false
		}
	}, nil)
	start := func() {
		starting = true
		e.Core.EditorStart()
	}
	leave := func() {
		e.Core.CloseLocalGame()
		e.Core.CloseEditor()
		e.Router.Back()
	}
	reedit := func() {
		e.Core.CloseLocalGame()
		playing.Set(false)
	}
	home := func() {
		e.Core.CloseLocalGame()
		e.Core.CloseEditor()
		e.Go(core.PageHome, "")
	}
	var res *ending // of the game being played
	back := func() {
		switch {
		case !playing.Peek():
			leave()
		case res.peeking.Peek():
			res.back()
		case res.showing.Peek(): // back to the game, or to its final position
			res.over(false)
		default:
			reedit()
		}
	}
	// The system's Back, the swipe on a phone and the router's own keys.
	ui.Shortcut(0, ui.KeyBack, back)
	ui.Shortcut(ui.Cmd, ui.KeyBracketLeft, back)
	ui.Shortcut(ui.Alt, ui.KeyLeft, back)

	ui.Show(func() bool { return !playing.Get() }, func() { editor(e, start, leave) })
	ui.Show(playing.Get, func() {
		res = newEnding()
		res.escape(back)
		simulated(e, res, reedit, home)
	})
}

// editor is the board with the trays, the side to move first, the menu of
// 更多 and 开始.
func editor(e Env, start, leave func()) {
	more, clearing, standard := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	// Both replace the setup, so they ask first (product doc §8.1), unless
	// they would change nothing: 清空 keeps the kings where they are and the
	// side to move, so a board of the kings alone stays as it is.
	bare := func() bool {
		for _, p := range e.Editor.Peek().Squares {
			if p.Kind != rules.NoKind && p.Kind != rules.King {
				return false
			}
		}
		return true
	}
	isStandard := func() bool {
		ed := e.Editor.Peek()
		return ed.Squares == standardSquares && ed.Side == rules.Red
	}
	c := ui.Current()
	copyFEN := func() {
		c.WriteClipboardThen(e.Editor.Peek().FEN(), func(err error) {
			if err != nil {
				component.ShowToast(c, locales.CopyFailed())
				return
			}
			component.ShowToast(c, locales.PositionCopied())
		})
	}
	paste := pastePosition(e)
	veil(e)
	ui.Column().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
		component.Header(locales.EditorTitle, leave, nil)
		ui.Column().Style(narrowColumn(), s.Grow(1), s.MinHeight(0), s.Padding(0, theme.Space16, theme.Space16), s.Gap(theme.Space8)).Children(func() {
			ui.Box().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
				ui.Show(func() bool { return e.Editor.Get().Active }, func() {
					component.EditorBoard(func() component.Setup { return setup(e.Editor.Get()) }, e.Skin.Get, func() bool { return e.Settings.Get().Coordinates },
						component.EditorActions{Place: e.Core.EditorPlace, Move: e.Core.EditorMove, Remove: e.Core.EditorRemove})
				})
				// Why the last start failed, over the board until the next
				// change, as the draft shows it.
				ui.Show(func() bool { return e.Editor.Get().Error != nil }, func() {
					ui.Row().Style(s.Position(s.Absolute), s.Insets(0), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						ui.Row().Role(ui.RoleAlert).Style(s.PaddingX(theme.Space16), s.PaddingY(theme.Space8), s.Radius(theme.RadiusSm), s.Background(theme.Toast)).Children(func() {
							text(func() string {
								if err := e.Editor.Get().Error; err != nil && setupTexts[err.Code] != nil {
									return setupTexts[err.Code]()
								}
								return ""
							}, theme.Text14, theme.Paper)
						})
					})
				})
			})
			ui.Row().Style(s.Height(theme.RowHeight), s.Align(s.Center), s.Gap(theme.Space16), s.NoShrink(true)).Children(func() {
				text(locales.FirstSide, theme.Text14, theme.Ink).Style(s.FontWeight(s.Semibold), s.NoShrink(true)).AccessHidden(true)
				ui.Box().Style(s.Grow(1)).AccessHidden(true)
				component.Switch(locales.FirstSide, func() bool { return e.Editor.Get().Side == rules.Red }, locales.SideRed, locales.SideBlack, func(red bool) {
					if red {
						e.Core.EditorSetSide(rules.Red)
					} else {
						e.Core.EditorSetSide(rules.Black)
					}
				})
			})
			ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(theme.Space12)).Children(func() {
				toolMenu(e, more, moreIcon, locales.EditorMore, []menuItem{
					{icon: flipIcon, label: locales.FlipBoard, do: e.Core.EditorFlip},
					{icon: copyIcon, label: locales.CopyPosition, do: copyFEN},
					{icon: pasteIcon, label: locales.PastePosition, do: paste},
					{icon: restartIcon, label: locales.StandardStart, do: func() {
						if isStandard() {
							e.Core.EditorStandard()
						} else {
							standard.Set(true)
						}
					}},
					{icon: trashIcon, label: locales.ClearBoard, danger: true, do: func() {
						if bare() {
							e.Core.EditorClear()
						} else {
							clearing.Set(true)
						}
					}},
				}, 4)
				component.SkinButton(e.overlay, component.Primary, component.Normal, locales.StartSimulation, start).Style(s.Grow(1))
			})
		})
	})
	component.ConfirmDialog(clearing, component.Confirm{Title: locales.ClearTitle, Text: locales.ClearText, Cancel: locales.Cancel, Confirm: locales.ClearBoard, Danger: true, OnConfirm: e.Core.EditorClear, Look: e.overlay})
	component.ConfirmDialog(standard, component.Confirm{Title: locales.StandardTitle, Text: locales.StandardText, Cancel: locales.Cancel, Confirm: locales.StandardConfirm, OnConfirm: e.Core.EditorStandard, Look: e.overlay})
}

// simulated is the game on the position set up, both sides the user's, with
// its menu and its result.
func simulated(e Env, res *ending, reedit, home func()) {
	// The page keeps the game's last picture while it goes away, after the
	// core has closed the game.
	game := ui.NewSignalFunc(e.Local.Peek(), nil)
	ui.WatchFunc(e.Local.Get, func(g, _ local.Snapshot) {
		if g.Active {
			game.Set(g)
		}
	}, nil)
	// The game's end, which stays while an earlier position is shown.
	over := func() bool { return game.Get().Status.Over }
	menu, setting := ui.NewSignal(false), ui.NewSignal(false)
	c := ui.Current()
	save := newSaveGame(e, func() string { return savedName("", locales.Simulation(), c.Now().UnixMilli()) }, func() string {
		return locales.SavedSummary(locales.Simulation(), game.Get().Plies)
	}, e.Core.SaveLocalGame, func() { e.Open(core.PageLogin, "") })
	// A move played makes another game to keep.
	ui.Watch(func() int { return game.Get().Plies }, func(int, int) { save.reset() })
	showResult := afterSeal(res.over)
	ui.Watch(over, func(now, _ bool) {
		if now {
			menu.Set(false)
		}
		showResult(now, game.Peek().Status)
	})

	sandboxKey := sandbox(e, e.Core.LocalToSandbox, over, nil)

	layout := band()
	drawBoard := func() {
		ui.Show(func() bool { return game.Get().Active }, func() {
			component.Board(func() board.Snapshot { return game.Get().Board }, e.Skin.Get,
				func() bool { return e.Settings.Get().Coordinates }, e.Core.LocalTap, e.Lifted, e.Landed, e.Refused)
		})
	}
	items := []menuItem{
		{icon: undoIcon, label: locales.Undo, do: e.Core.LocalUndo, off: func() string {
			if g := game.Get(); g.CanUndo {
				return ""
			} else if g.Status.Over {
				return locales.GameEnded()
			}
			return locales.NoMoveToUndo()
		}},
		{icon: editIcon, label: locales.Reedit, do: reedit},
		{icon: endIcon, label: locales.EndSimulation, do: func() { res.over(true) }},
		{icon: gearIcon, label: locales.GameSettings, do: func() { setting.Set(true) }},
	}
	// Move review (product doc §8.3): every move played stays, and moves are
	// played again once the last is shown.
	steps := func() {
		step := func(label func() string, to func(g local.Snapshot) int, off func(g local.Snapshot) bool) {
			component.SkinButton(e.overlay, component.Secondary, component.Small, label, func() { e.Core.LocalReview(to(game.Peek())) }).
				Style(s.Grow(1), s.Basis(s.Auto), s.MinWidth(0)).Disabled(func() bool { return off(game.Get()) })
		}
		atStart := func(g local.Snapshot) bool { return g.Shown == 0 }
		step(locales.ReviewFirst, func(local.Snapshot) int { return 0 }, atStart)
		step(locales.ReviewPrev, func(g local.Snapshot) int { return g.Shown - 1 }, atStart)
		step(locales.ReviewNext, func(g local.Snapshot) int { return g.Shown + 1 }, func(g local.Snapshot) bool { return g.Shown >= g.Plies })
	}

	// 结束模拟 names no winner: there is no seal, and the reason shows only when
	// the position is an end of its own.
	parts := resultParts{board: func() board.Snapshot { return game.Get().Board }, result: locales.SimulationEnded, detail: func() {
		sub := func() s.Attr { return s.TextColor(e.Skin.Get().Result.Sub) }
		ui.Column().Style(s.Gap(theme.Space4), s.Align(s.Center)).Children(func() {
			ui.Show(over, func() {
				ui.Text(func() string { return result(game.Get().Status) }).Style(component.TextStyle(theme.Text14), s.TextAlign(s.Center), s.Dynamic(sub))
			})
			ui.Text(func() string {
				return locales.SimulationSummary(game.Get().Plies, sideName(e.Editor.Get().Side))
			}).Style(component.TextStyle(theme.Text14), s.TextAlign(s.Center), s.Dynamic(sub))
		})
	}, first: resultKey{label: save.label, do: save.press, off: save.done.Get},
		rest: []resultKey{{label: locales.Reedit, do: reedit}, {label: locales.Leave, do: home, danger: true}}}
	panel := func() { res.panel(e, layout, parts) }

	scene(e, layout, res)
	ui.Show(func() bool { return layout() == bandWide }, func() {
		threeColumns(e, columns{title: locales.Simulation, setting: func() { setting.Set(true) },
			actions: func() {
				ui.Row().Style(s.NoShrink(true), s.Gap(theme.Space8)).Children(steps)
				actionRow(e, items)
			},
			board: func() { res.boardArea(e, layout, nil, parts, nil, drawBoard) },
			below: func() { res.hold(toolHeight, func() { toolRow(func() {}, sandboxKey) }) },
			ended: res.ended, result: panel})
	}, func() {
		portraitPage(e, layout, res, parts, portrait{title: locales.Simulation,
			below: func() { toolRow(func() {}, sandboxKey) },
			keys: func() {
				gameMenu(e, menu, items, 4)
				steps()
			},
			board: drawBoard})
	})
	boardSettings(e, setting)
}
