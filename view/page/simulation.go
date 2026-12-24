package page

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/core/local"
	"github.com/nova-digital-tech/xiaoju-clients/core/record"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// EditorArg is the argument of the game page that shows Simulation.
const EditorArg = "editor"

// The icons of the simulation, as the visual draft draws them; moreIcon is
// that of the saved games' menu.
var (
	moreIcon  = icon("M4 11a.9.9 0 1 0 .01 0M11 11a.9.9 0 1 0 .01 0M18 11a.9.9 0 1 0 .01 0")
	flipIcon  = icon("M2 7h17l-4-4M20 15H3l4 4")
	copyIcon  = icon("M8 8h12v12H8zM4 15H2V2h12v2")
	pasteIcon = icon("M6 4H3v16h16V4h-3M8 2h6v4H8zM7 11h8M7 15h5")
	trashIcon = icon("M2 5h18M8 2h6M5 5l1 15h10l1-15M9 9v7m4-7v7")
	keepIcon  = icon("M2 4q5-2 9 1 4-3 9-1v15q-5-2-9 1-4-3-9-1zM11 5v15")
	againIcon = icon("M4 9a8 8 0 1 1 1 7M4 3v6h6")
	trialIcon = replayIcon(`fill="none"`, "M7 21V6m0 6q10 0 10-10m-4 3 4-3 2 5")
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

// StudySaving is a study to be saved: all of its moves or those up to the one
// shown, and what follows once it is kept.
type StudySaving struct {
	Whole bool
	Then  local.StudyThen
	Leave bool // the page is left
}

// study is the simulation (product doc §8): one page round one board, on which
// a position is set up (P22), then played by the user for both sides (P23),
// with a sandbox beside it (P24). What it shows is the core's; its own are the
// panels open over the board.
type study struct {
	panels
	s  *ui.Signal[local.StudySnapshot] // as last open: the page keeps it as it goes
	ed *component.Editor

	menu, listing, setting *ui.Signal[bool]
	clearing, standard     *ui.Signal[bool] // the questions while the position is set up
	branching              *ui.Signal[bool] // whether another move replaces those after it
	ending                 *ui.Signal[bool] // whether to end, restart or leave with moves that would be lost
	resuming               *ui.Signal[bool] // whether to go on with the game of the draft
	guest                  *ui.Signal[bool]
	saving                 *ui.Signal[bool]

	next *ui.Signal[StudySaving] // what ending asks about
	save *ui.Signal[StudySaving] // what saving keeps
	from *ui.Signal[bool]        // the question saving came from and goes back to; nil for none
	// over is all of them that lie over the whole page.
	over []*ui.Signal[bool]
}

// Simulation is the page of the simulation. Whoever opens it opens the core's
// study too; only its own Back leaves it, which keeps the study's draft.
func Simulation(e Env) {
	closed := func() *ui.Signal[bool] { return ui.NewSignal(false) }
	p := &study{
		panels: newPanels(e, theme.Text14.Size, theme.Text16.Size), s: ui.NewSignalFunc(e.Study.Peek(), nil),
		menu: closed(), listing: closed(), setting: closed(), clearing: closed(), standard: closed(),
		branching: closed(), ending: closed(), resuming: closed(), guest: closed(), saving: closed(),
		next: ui.NewSignal(StudySaving{}), save: ui.NewSignal(StudySaving{}),
	}
	p.over = []*ui.Signal[bool]{p.menu, p.setting, p.clearing, p.standard, p.branching, p.ending, p.resuming, p.guest, p.saving}
	p.ed = component.NewEditor(func() component.Setup {
		ed := p.s.Get().Editor
		return component.Setup{Squares: ed.Squares, Remaining: ed.Remaining, Flipped: ed.Flipped}
	}, e.Skin.Get, component.EditorActions{Place: e.Core.StudyPlace, Move: e.Core.StudyMove, Remove: e.Core.StudyRemove})
	p.follow()
	p.keys()
	paste := pastePosition(e)
	p.menuPanel(paste)
	p.questions()
	p.saveDialog()
	boardSettings(e, p.setting)
	savedGuestSheet(p.guest, e.overlay, p.logIn)
	p.resume()

	p.ground()
	ui.Show(func() bool { return p.s.Get().Active }, func() {
		p.stage()
		ui.Show(func() bool { return p.listing.Get() && !p.wide() }, p.movesSheet)
	})
}

func (p *study) editing() bool { return !p.s.Get().Playing }

// trying is whether the board shows the sandbox.
func (p *study) trying() bool { return p.e.Sandbox.Get().Active }

func (p *study) ended() bool { return p.s.Get().Board.Status.Over }

func (p *study) say(t func() string) { p.c.Post(func() { component.ShowToast(p.c, t()) }) }

// follow keeps the page in step with the core's study.
func (p *study) follow() {
	e := p.e
	// The page a guest comes back to after logging in goes on with the study.
	news := func(now, was local.StudySnapshot) {
		if now.Restored && !was.Active && e.SavingStudy.Peek() == nil && (now.Playing || !bare(now.Editor)) {
			p.resuming.Set(true)
		}
		if now.DraftFailed && !was.DraftFailed {
			p.say(locales.DraftFailed)
		}
	}
	news(e.Study.Peek(), local.StudySnapshot{})
	ui.WatchFunc(e.Study.Get, func(now, was local.StudySnapshot) {
		news(now, was)
		if now.Active {
			p.s.Set(now)
		}
	}, nil)
	ui.Watch(func() bool { return p.s.Get().Replacing > 0 }, func(now, _ bool) { p.branching.Set(now) })
	// Closed without an answer, the moves stay. A save made first comes back
	// to the question.
	ui.Watch(p.branching.Get, func(now, _ bool) {
		if !now && p.from != p.branching && p.s.Peek().Replacing > 0 {
			e.Core.StudyBranch(false)
		}
	})
	ui.Watch(p.wide, func(_, _ bool) { p.listing.Set(false) })
	ui.Watch(p.editing, func(_, _ bool) { p.listing.Set(false) })
	ui.Watch(p.trying, func(_, _ bool) { p.listing.Set(false) })
	// The router keeps this page under the log-in page.
	path := ui.Untrack(e.Router.Path)
	ui.Watch(func() bool { return e.Router.Path() == path }, func(back, _ bool) {
		if back {
			p.resume()
		}
	})
}

// resume goes on with what a guest was about to save, now that they logged in;
// when they did not, it is forgotten.
func (p *study) resume() {
	next := ui.Untrack(p.e.SavingStudy.Get)
	if next == nil {
		return
	}
	p.e.SavingStudy.Set(nil)
	if ui.Untrack(p.e.me).Guest {
		return
	}
	if next.Then != local.StudyStay || next.Leave {
		p.next.Set(*next)
		p.from = p.ending
	}
	p.save.Set(*next)
	p.saving.Set(true)
}

// keys are the keyboard's: Back and Escape close what is on top, then the
// sandbox, and then leave the page; the arrows step through the game.
func (p *study) keys() {
	ui.Shortcut(0, ui.KeyBack, p.back)
	ui.Shortcut(0, ui.KeyEscape, p.back)
	ui.Shortcut(ui.Cmd, ui.KeyBracketLeft, p.back)
	ui.Shortcut(ui.Alt, ui.KeyLeft, p.back)
	step := func(by int) func() {
		return func() {
			for _, o := range p.over {
				if o.Peek() {
					return
				}
			}
			if st := p.s.Peek(); st.Playing && !p.e.Sandbox.Peek().Active {
				p.e.Core.StudyJump(st.Ply + by)
			}
		}
	}
	ui.Shortcut(0, ui.KeyLeft, step(-1))
	ui.Shortcut(0, ui.KeyRight, step(1))
}

func (p *study) back() {
	for _, o := range p.over {
		if o.Peek() {
			o.Set(false)
			return
		}
	}
	switch {
	case p.listing.Peek():
		p.listing.Set(false)
	case p.e.Sandbox.Peek().Active:
		p.e.Core.CloseSandbox()
	default:
		if st := p.s.Peek(); st.Unsaved && !st.Kept {
			p.next.Set(StudySaving{Whole: true, Leave: true})
			p.ending.Set(true)
			return
		}
		p.leave()
	}
}

// leave goes back to where the page was opened, and says so when the draft
// keeps something to go on with.
func (p *study) leave() {
	st := p.s.Peek()
	p.e.Core.CloseStudy()
	p.e.Router.Back()
	if st.Kept && (st.Playing || !bare(st.Editor)) {
		p.say(locales.StudyKept)
	}
}

// start is 开始模拟; a position no game can start from says why instead.
func (p *study) start() {
	if err := p.s.Peek().Editor.Problem; err != nil {
		p.say(setupTexts[err.Code])
		return
	}
	p.e.Core.StudyStart()
}

// finish ends the game or starts it again: at once, unless that loses moves.
func (p *study) finish(then local.StudyThen) {
	if p.s.Peek().Unsaved {
		p.next.Set(StudySaving{Whole: true, Then: then})
		p.ending.Set(true)
		return
	}
	p.goOn(StudySaving{Then: then})
}

// goOn does what follows next, without a save.
func (p *study) goOn(next StudySaving) {
	switch {
	case next.Leave:
		p.leave()
	case next.Then == local.StudyRestart:
		p.e.Core.StudyRestart()
	default:
		p.e.Core.StudyEnd()
	}
}

// askSave opens 保存棋谱 for what, from the question from, nil for the menu. A
// guest is sent to log in first.
func (p *study) askSave(what StudySaving, from *ui.Signal[bool]) {
	st := p.s.Peek()
	if err := st.Editor.Problem; !st.Playing && err != nil {
		p.say(setupTexts[err.Code])
		return
	}
	p.save.Set(what)
	switch {
	case !p.e.me().Guest:
		p.from = from
		p.saving.Set(true)
		if from != nil {
			from.Set(false)
		}
	case from != nil: // which said so
		from.Set(false)
		p.logIn()
	default:
		p.guest.Set(true)
	}
}

func (p *study) logIn() {
	what := p.save.Peek()
	p.e.SavingStudy.Set(&what)
	p.e.LogIn(core.PageGame, EditorArg)
}

// board is what the one board of the page shows.
func (p *study) board() board.Snapshot {
	switch {
	case p.trying():
		return p.e.Sandbox.Get().Board
	case p.editing():
		return p.ed.Shown(p.s.Get().Board)
	}
	return p.s.Get().Board
}

func (p *study) tap(sq rules.Square) {
	if p.e.Sandbox.Peek().Active {
		p.e.Core.SandboxTap(sq)
	} else {
		p.e.Core.StudyTap(sq)
	}
}

// moves are the moves of the list, who made the first, and how many of them
// led to the position shown.
func (p *study) moves() (names []string, first rules.Color, at int) {
	if p.trying() {
		sb := p.e.Sandbox.Get()
		names = sb.Moves[script()]
		return names, sb.First, len(names)
	}
	st := p.s.Get()
	return st.Moves[script()], st.First, st.Ply
}

// status is what the board is for, who moves, or how the game ended.
func (p *study) status() string {
	if p.editing() {
		return locales.EditorTitle()
	}
	b := p.board()
	switch st := b.Status; {
	case st.Over && !st.Drawn && st.Reason == rules.ReasonCheckmate:
		return locales.StudyMated(sideName(st.Winner.Opponent()))
	case st.Over && !st.Drawn && st.Reason == rules.ReasonStalemate:
		return locales.StudyStalemated(sideName(st.Winner.Opponent()))
	case st.Over:
		return result(st)
	case b.InCheck:
		return locales.StudyCheck(sideName(b.Turn))
	}
	return locales.StudyTurn(sideName(b.Turn))
}

func (p *study) count() string {
	if p.trying() {
		_, _, n := p.moves()
		return locales.TrialCount(n)
	}
	st := p.s.Get()
	return locales.StudyStep(st.Ply, st.Total)
}

// lastMove is the move that led to the position shown, "" for none.
func (p *study) lastMove() string {
	if names, _, n := p.moves(); n > 0 && n <= len(names) {
		return names[n-1]
	}
	return ""
}

func (p *study) title() string {
	if p.trying() {
		return locales.TrialTitle()
	}
	return locales.Simulation()
}

// stage is the page: the board, which is the same element in the same place
// whatever is done on it, with a panel over and under it, or in a wide window
// one at each side.
func (p *study) stage() {
	covered := func() bool { return p.listing.Get() && !p.wide() }
	stage := ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Align(s.Center), s.Justify(s.Center))
	stage.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Align(s.Stretch), s.Dynamic(func() s.Attr {
			if p.wide() {
				return s.Of(s.MaxWidth(theme.WideWidth), s.MaxHeight(theme.WideHeight), s.PaddingX(theme.ReplaySideEdge))
			}
			return s.MaxWidth(theme.BoardColumn)
		})).Children(func() {
			side := p.side()
			ui.Show(p.wide, func() { p.panel(ui.Column()).Style(side, s.Padding(10, 19, 34)).Children(p.sidePanel) })
			ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Dynamic(func() s.Attr {
				if p.wide() {
					return s.Padding(theme.StudyWideTop, 0, theme.StudyWideFoot)
				}
				return s.Padding(theme.ReplayEdge-1, theme.ReplayEdge, theme.StudyFoot)
			})).Children(func() {
				ui.Show(func() bool { return !p.wide() }, func() {
					p.panel(ui.Column()).Style(s.Height(theme.StudyTop)).Children(p.topPanel)
				})
				ui.Box().IgnoreInput(covered).Style(s.Grow(1), s.MinHeight(0), s.Dynamic(func() s.Attr {
					if p.wide() {
						return s.Of()
					}
					return s.Margin(theme.Space4, -7)
				})).Children(func() {
					component.Board(p.board, p.e.Skin.Get, func() bool { return p.e.Settings.Get().Coordinates }, p.tap, p.e.Lifted, p.e.Landed, p.e.Refused)
					ui.Show(p.editing, p.ed.Cover)
				})
				ui.Show(func() bool { return !p.wide() }, func() {
					ui.Column().Style(s.NoShrink(true), s.Height(theme.StudyBottom)).Children(func() {
						ui.Show(p.editing, p.setupPanel, func() {
							p.panel(ui.Column()).Style(s.Size(s.Fill, s.Fill), s.Padding(6, 9, 0)).Children(p.gamePanel)
						})
					})
				}, func() {
					ui.Show(p.canTry, func() {
						p.trialKey(theme.StudyTrialWide).Style(s.Position(s.Absolute), s.Right(theme.StudyTrialRight), s.Bottom(theme.StudyTrialBottom))
					})
				})
			})
			ui.Show(p.wide, func() {
				p.panel(ui.Column()).Style(side).Children(func() {
					ui.Show(p.editing, p.trayPanel, func() { p.moveList(true) })
				})
			})
		})
		ui.Show(p.editing, p.ed.Carried)
	})
}

// canTry is whether 沙盘 shows: not in it, nor where no move is left to try.
func (p *study) canTry() bool { return !p.editing() && !p.trying() && !p.ended() }

func (p *study) backKey() {
	p.plainKey(func() string {
		if p.trying() {
			return locales.LeaveTrial()
		}
		return locales.Back()
	}, theme.ReplayKey, p.back, func() {
		ui.Icon(exitIcon).Style(s.Size(s.Px(theme.MenuKeyIcon), s.Px(theme.MenuKeyIcon)), p.ink(inkText))
	})
}

// topPanel is the panel over the board of an upright page.
func (p *study) topPanel() {
	ui.Row().Style(s.NoShrink(true), s.Height(theme.ReplayKey), s.PaddingX(3), s.Align(s.Center)).Children(func() {
		p.backKey()
		p.text(p.title, theme.Title18, inkText).Style(s.Grow(1), s.Basis(0), s.TextAlign(s.Center), s.LetterSpacing(1))
		ui.Box().Style(s.NoShrink(true), s.Width(theme.ReplayKey))
	})
	// What takes a press of the two sides reaches over the row.
	ui.Row().Style(s.NoShrink(true), s.Height(theme.StudySegmentTap), s.MarginTop(-11), s.Padding(0, 11, 0, 18), s.Align(s.Center), s.Gap(theme.Space8)).Children(func() {
		p.text(p.status, theme.Text14, func(k skin.Replay) s.Color {
			if p.editing() {
				return k.Text
			}
			return k.Accent
		}).Style(s.Grow(1), s.Basis(0), s.FontWeight(s.Semibold))
		ui.Show(p.editing, func() {
			p.text(locales.FirstSide, theme.Text12, inkSub).AccessHidden(true).Style(s.NoShrink(true))
			p.firstSide(theme.StudySegments)
		}, func() {
			p.text(p.count, theme.ReplayNote, inkSub).Style(s.NoShrink(true), s.PaddingRight(theme.Space8))
		})
	})
}

// firstSide is who moves first.
func (p *study) firstSide(width float32) {
	ui.Row().Role(ui.RoleRadioGroup).Label(locales.FirstSide).Style(s.NoShrink(true), s.Width(width), s.Height(theme.StudySegmentTap), s.Gap(2)).Children(func() {
		for _, c := range []rules.Color{rules.Red, rules.Black} {
			chosen := func() bool { return p.s.Get().Editor.Side == c }
			component.Pressable(func() { p.e.Core.StudySetSide(c) }).Role(ui.RoleRadio).Checked(chosen).Label(func() string { return locales.SideFirst(sideName(c)) }).
				Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(s.Fill), s.Justify(s.Center)).Children(func() {
				ui.Row().Style(component.Sink, s.Width(s.Fill), s.Height(theme.StudySegment), s.Align(s.Center), s.Justify(s.Center), s.Radius(theme.StudySegmentR), s.BorderWidth(1), s.Dynamic(func() s.Attr {
					k := p.look()
					switch {
					case !chosen():
						return s.Of(s.Background(k.Wash), s.BorderColor(k.Edge), s.TextColor(k.Sub))
					case c == rules.Red:
						return s.Of(s.Background(theme.Danger), s.BorderColor(theme.Danger), s.TextColor(theme.BtnText))
					}
					return s.Of(s.Background(theme.Ink), s.BorderColor(theme.Ink), s.TextColor(theme.BtnText))
				})).Children(func() {
					ui.Text(func() string { return sideName(c) }).AccessHidden(true).Style(component.TextStyle(theme.Text14), s.FontWeight(s.Semibold), s.SingleLine(true))
				})
			})
		}
	})
}

// hint is why the position cannot stand as it is, or how to change it.
func (p *study) hint(usual func() string, step theme.TextStyle) {
	wrong := func() *local.SetupError { return p.s.Get().Editor.Error }
	ui.Text(func() string {
		if err := wrong(); err != nil {
			return setupTexts[err.Code]()
		}
		return usual()
	}).Role(ui.RoleStatus).Style(component.TextStyle(step), s.TextAlign(s.Center), p.ink(func(k skin.Replay) s.Color {
		if wrong() != nil {
			return k.Accent
		}
		return k.Sub
	}))
}

// face is a key of the page.
func (p *study) face(label func() string, main bool, do func()) ui.Element {
	return p.key(label, nil, 0, theme.ReplayKeyRadius, main, do).Style(s.MinWidth(0))
}

// share gives a key its part of the row's width.
func share(of float32) s.Attr { return s.Of(s.Grow(of), s.Basis(0)) }

func (p *study) menuKey() {
	open := func() {
		p.listing.Set(false)
		p.menu.Set(true)
	}
	component.Pressable(open).Label(locales.MenuKey).Style(s.NoShrink(true), s.Size(s.Px(theme.StudyMenuKey), s.Px(theme.ReplayKey))).Children(func() {
		ui.Row().Style(component.Sink, s.Size(s.Fill, s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Radius(theme.ReplayKeyRadius), s.BorderWidth(1), s.Dynamic(func() s.Attr {
			return s.Of(s.Background(p.look().Wash), s.BorderColor(p.look().Edge))
		})).Children(func() {
			ui.Icon(menuIcon).Style(s.Size(s.Px(theme.MenuKeyIcon), s.Px(theme.MenuKeyIcon)), p.ink(inkText))
		})
	})
}

func (p *study) undoKey(label func() string) ui.Element {
	return p.face(label, false, p.e.Core.StudyUndo).Disabled(func() bool { return !p.s.Get().Editor.CanUndo })
}

func (p *study) standardKey() ui.Element {
	return p.face(locales.StandardStart, false, func() {
		ed := p.s.Peek().Editor
		if bare(ed) || ed.Squares == standardSquares {
			p.e.Core.StudyStandard()
		} else {
			p.standard.Set(true)
		}
	})
}

// bare is whether only the kings are on the board.
func bare(ed local.EditorSnapshot) bool {
	for _, p := range ed.Squares {
		if p.Kind != rules.NoKind && p.Kind != rules.King {
			return false
		}
	}
	return true
}

// setupPanel is under the board of an upright page while the position is set
// up: the pieces, then the keys.
func (p *study) setupPanel() {
	ui.Box().Style(s.NoShrink(true), s.Height(theme.TrayHeight)).Children(func() { p.ed.Tray(false) })
	ui.Box().Style(s.Grow(1))
	p.panel(ui.Column()).Style(s.Height(theme.StudySetup), s.PaddingX(theme.Space8), s.PaddingTop(7), s.Gap(3)).Children(func() {
		p.hint(locales.EditorHint, theme.Text12)
		ui.Row().Style(s.NoShrink(true), s.Gap(7)).Children(func() {
			p.menuKey()
			p.undoKey(locales.EditorUndo).Style(share(60))
			p.standardKey().Style(share(83))
			p.face(locales.StartSimulation, true, p.start).Style(share(112))
		})
	})
}

// steps are the keys from and up to to of the four that go through the game.
func (p *study) steps(from, to int) {
	for i, k := range []struct {
		label func() string
		to    func(st local.StudySnapshot) int
	}{
		{locales.ReplayFirst, func(local.StudySnapshot) int { return 0 }},
		{locales.ReviewPrev, func(st local.StudySnapshot) int { return st.Ply - 1 }},
		{locales.ReviewNext, func(st local.StudySnapshot) int { return st.Ply + 1 }},
		{locales.ReplayLast, func(st local.StudySnapshot) int { return st.Total }},
	} {
		if i < from || i >= to {
			continue
		}
		p.face(k.label, false, func() {
			p.listing.Set(false)
			p.e.Core.StudyJump(k.to(p.s.Peek()))
		}).Style(share(1)).Disabled(func() bool {
			st := p.s.Get()
			if i < 2 {
				return st.Ply == 0
			}
			return st.Ply == st.Total
		})
	}
}

func (p *study) finishKey() ui.Element {
	return p.face(locales.EndSimulation, false, func() {
		p.listing.Set(false)
		p.finish(local.StudyEnd)
	})
}

// trialKey is 沙盘.
func (p *study) trialKey(width float32) ui.Element {
	return component.Pressable(p.e.Core.StudyToSandbox).Label(locales.Sandbox).Style(s.NoShrink(true), s.Height(theme.ReplayKey), s.MinWidth(width)).Children(func() {
		ui.Row().Style(component.Sink, s.Grow(1), s.Height(s.Fill), s.PaddingX(theme.Space8), s.Align(s.Center), s.Justify(s.Center), s.Gap(6), s.Radius(theme.StudyTrialR), s.BorderWidth(1), s.Dynamic(func() s.Attr {
			return s.Of(s.Background(p.look().Panel), s.BorderColor(p.look().Edge))
		})).Children(func() {
			ui.Icon(trialIcon).Style(s.NoShrink(true), s.Size(s.Px(theme.ReplayIcon), s.Px(theme.ReplayIcon)), p.ink(inkAccent))
			p.text(locales.Sandbox, theme.ReplayNote, inkAccent).AccessHidden(true).Style(s.FontWeight(s.Semibold))
		})
	})
}

// trialKeys are what can be done in the sandbox.
func (p *study) trialKeys() {
	none := func() bool { return !p.e.Sandbox.Get().CanUndo }
	ui.Row().Style(s.NoShrink(true), s.Gap(theme.Space8)).Children(func() {
		p.face(locales.SandboxUndo, false, p.e.Core.SandboxUndo).Style(share(1)).Disabled(none)
		p.face(locales.SandboxReset, false, p.e.Core.SandboxReset).Style(share(1)).Disabled(none)
	})
	ui.Box().Style(s.Height(14), s.MinHeight(0), s.Shrink(1))
	p.face(locales.LeaveTrial, true, p.e.Core.CloseSandbox)
}

// gamePanel is under the board of an upright page during the game.
func (p *study) gamePanel() {
	ui.Row().Style(s.NoShrink(true), s.Height(theme.ReplayKey), s.PaddingLeft(7), s.Align(s.Center), s.Gap(theme.Space8)).Children(func() {
		p.text(func() string {
			if p.trying() {
				return locales.TrialKeeps(p.s.Get().Ply)
			}
			if m := p.lastMove(); m != "" {
				return locales.LastMove() + "　" + m
			}
			return locales.StartPosition()
		}, theme.Text14, inkText).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.FontWeight(s.Semibold))
		ui.Show(p.canTry, func() { p.trialKey(theme.StudyTrial) })
	})
	ui.Show(p.trying, func() {
		ui.Box().Style(s.Height(14))
		p.trialKeys()
	}, func() {
		ui.Row().Style(s.NoShrink(true), s.Gap(theme.Space8), s.MarginTop(10)).Children(func() {
			p.steps(0, 4)
		})
		ui.Row().Style(s.NoShrink(true), s.Gap(theme.Space8), s.MarginTop(23)).Children(func() {
			p.menuKey()
			p.keyWhen(locales.MovesKey, nil, 0, theme.ReplayKeyRadius, p.listing.Get, func() { p.listing.Set(!p.listing.Peek()) }).
				Expanded(p.listing.Get).Style(share(1), s.MinWidth(0))
			p.finishKey().Style(share(1))
		})
	})
}

// sidePanel is the left panel of a wide window.
func (p *study) sidePanel() {
	// Where the panel is lower than the draft's, the room between gives way.
	room := func(height float32) { ui.Box().Style(s.Height(height), s.MinHeight(0), s.Shrink(1)) }
	ui.Row().Style(s.NoShrink(true), s.Height(theme.ReplayKey), s.MarginX(-11), s.Align(s.Center)).Children(func() {
		p.backKey()
		p.text(p.title, theme.ReplayTitle, inkText).Style(s.Grow(1), s.Basis(0), s.TextAlign(s.Center), s.LetterSpacing(1))
		ui.Box().Style(s.NoShrink(true), s.Width(theme.ReplayKey))
	})
	room(11)
	p.line()
	room(30)
	p.text(p.status, theme.Title22, inkAccent).Style(s.NoShrink(true), s.TextAlign(s.Center), s.LetterSpacing(1))
	ui.Show(p.editing, func() {
		room(18)
		p.text(locales.FirstMover, theme.Text14, inkSub).AccessHidden(true).Style(s.NoShrink(true), s.TextAlign(s.Center))
		room(10)
		ui.Row().Style(s.NoShrink(true), s.Justify(s.Center)).Children(func() { p.firstSide(theme.StudySegmentWide) })
		room(54)
		ui.Column().Style(s.NoShrink(true), s.Gap(theme.Space12)).Children(func() {
			p.standardKey()
			p.face(locales.FlipBoard, false, p.e.Core.StudyFlip)
			p.undoKey(locales.EditorUndoWide)
		})
		ui.Box().Style(s.Grow(1), s.MinHeight(theme.Space4))
		p.hint(locales.EditorHintWide, theme.Text14)
		ui.Box().Style(s.Grow(2), s.MinHeight(theme.Space4))
		p.lastRow(func() ui.Element { return p.face(locales.StartSimulation, true, p.start) })
	}, func() {
		room(16)
		p.text(p.count, theme.ReplayLabel, inkSub).Style(s.NoShrink(true), s.TextAlign(s.Center), s.FontWeight(s.Medium))
		room(14)
		ui.Column().Style(s.NoShrink(true), s.Height(theme.StudyNow), s.PaddingX(theme.Space8), s.Justify(s.Center), s.Gap(theme.Space8), s.Radius(theme.ReplayKeyRadius), s.BorderWidth(1), s.Dynamic(func() s.Attr {
			return s.Of(s.Background(p.look().Wash), s.BorderColor(p.look().Edge))
		})).Children(func() {
			p.text(func() string {
				if p.lastMove() == "" {
					return locales.StudyOrigin()
				}
				return locales.LastMove()
			}, theme.ReplayNote, inkSub).Style(s.TextAlign(s.Center))
			p.text(func() string {
				if m := p.lastMove(); m != "" {
					return m
				}
				if p.trying() {
					return locales.TrialStart()
				}
				return locales.StartPosition()
			}, theme.StudyMove, inkAccent).Style(s.TextAlign(s.Center), s.LetterSpacing(1))
		})
		room(29)
		ui.Show(p.trying, func() {
			room(6)
			p.text(func() string { return locales.TrialKeepsWide(p.s.Get().Ply) }, theme.ReplayLabel, inkSub).Style(s.NoShrink(true), s.TextAlign(s.Center), s.FontWeight(s.Medium))
			room(74)
			p.trialKeys()
		}, func() {
			ui.Column().Style(s.NoShrink(true), s.Gap(10)).Children(func() {
				ui.Row().Style(s.Gap(6)).Children(func() { p.steps(0, 2) })
				ui.Row().Style(s.Gap(6)).Children(func() { p.steps(2, 4) })
			})
			ui.Box().Style(s.Grow(1), s.MinHeight(theme.Space4))
			p.text(locales.ArrowHint, theme.Text14, inkSub).Style(s.TextAlign(s.Center))
			ui.Box().Style(s.Grow(1), s.MinHeight(theme.Space4))
			p.lastRow(p.finishKey)
		})
	})
}

// lastRow is the menu and the main thing to do, at the foot of the left panel.
func (p *study) lastRow(key func() ui.Element) {
	ui.Row().Style(s.NoShrink(true), s.Gap(10)).Children(func() {
		p.menuKey()
		key().Style(s.Grow(1), s.Basis(0))
	})
}

// trayPanel is the right panel of a wide window while the position is set up.
func (p *study) trayPanel() {
	p.listHead(locales.TrayTitle, theme.StudyConfirm, 66)
	ui.Box().Style(s.Height(theme.TrayHeightWide+34), s.MinHeight(0), s.Shrink(1), s.Padding(17, 14)).Children(func() { p.ed.Tray(true) })
	p.text(locales.TrayHint, theme.Text14, inkSub).Style(s.NoShrink(true), s.TextAlign(s.Center), s.MarginTop(theme.Space8))
}

// listHead is the title of the right panel or of the list, with a rule.
func (p *study) listHead(title func() string, step theme.TextStyle, height float32) {
	ui.Column().Style(s.NoShrink(true), s.Height(height), s.PaddingX(theme.Space20-1), s.Justify(s.SpaceBetween)).Children(func() {
		ui.Box().Style(s.Height(1))
		p.text(title, step, inkText).Style(s.TextAlign(s.Center), s.LetterSpacing(1))
		p.line()
	})
}

// movesSheet is the list of moves over the board of an upright page. A press
// outside it closes it, as a second one on 着法 does, which it leaves free.
func (p *study) movesSheet() {
	safe := p.c.SafeArea()
	ui.Column().Style(s.Position(s.Absolute), s.Justify(s.End), s.Align(s.Center), s.PaddingX(theme.ReplayEdge), s.PaddingTop(theme.ReplayEdge), s.PaddingBottom(theme.StudyListFoot-theme.StudyListScrim), s.Dynamic(func() s.Attr {
		in := safe.Get()
		return s.Insets(-in.Top, -in.Right, theme.StudyListScrim, -in.Left)
	})).Children(func() {
		ui.Box().AccessHidden(true).Style(s.Position(s.Absolute), s.Insets(0), s.Dynamic(func() s.Attr { return s.Background(p.look().ListScrim) })).
			OnClick(func() { p.listing.Set(false) })
		p.panel(ui.Column()).Label(locales.MovesTitle).Style(s.Width(s.Fill), s.MaxWidth(theme.BoardColumn), s.Height(theme.StudyList), s.Shrink(1), s.MinHeight(0), s.Dynamic(func() s.Attr {
			return s.Background(p.look().List)
		})).Children(func() { p.moveList(false) })
	})
}

// moveList is the moves of the game or of the sandbox. The one shown comes
// into view with each new move; between them the user scrolls as they like.
func (p *study) moveList(wide bool) {
	head, columns, height, move, before := float32(52), float32(35), float32(theme.StudyRow), theme.Text14, 2
	if wide {
		height, move, before = theme.StudyRowWide, theme.Text16, 5
	}
	p.listHead(func() string {
		if p.trying() {
			return locales.TrialMoves()
		}
		return locales.MovesTitle()
	}, theme.Title18, head)
	row := func(height float32, number, red, black func()) {
		ui.Row().Style(s.NoShrink(true), s.Height(height), s.PaddingRight(theme.Space12), s.Align(s.Center)).Children(func() {
			ui.Row().Style(s.NoShrink(true), s.Width(theme.StudyRound), s.Justify(s.Center)).Children(number)
			for _, cell := range []func(){red, black} {
				ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(cell)
			}
		})
	}
	row(columns, func() { p.text(locales.Round, theme.Text12, inkSub) },
		func() { p.text(locales.SideRed, theme.ReplayNote, inkAccent) }, func() { p.text(locales.SideBlack, theme.ReplayNote, inkText) })
	type size struct {
		count int
		first rules.Color
	}
	now := ui.NewMemo(func() size { names, first, _ := p.moves(); return size{len(names), first} })
	rows := ui.NewMemoFunc(func() []round { return rounds(now.Get().count, now.Get().first) }, nil)
	ui.Show(func() bool { return now.Get().count == 0 }, func() {
		p.text(locales.StudyNoMoves, theme.Text14, inkSub).Style(s.TextAlign(s.Center), s.MarginTop(47))
	}, func() {
		list := ui.List(rows.Get, func(r round) round { return r }, func(r round, _ ui.ListRow) {
			row(height, func() { p.text(func() string { return fmt.Sprint(r.n) }, theme.ReplayNote, inkSub) },
				func() { p.cell(r.red, move, inkAccent) }, func() { p.cell(r.black, move, inkText) })
		}).RowHeight(height)
		list.Style(s.Grow(1), s.MinHeight(0), s.MarginBottom(theme.Space20))
		ui.Watch(func() int { // the row of the move shown
			_, first, n := p.moves()
			if first == rules.Black {
				n++
			}
			return (n+1)/2 - 1
		}, func(row, _ int) {
			if row < len(rows.Peek()) {
				list.ScrollTo(max(0, row-before), s.Start) // whole rows from the top
			}
		})
	})
}

// cell is the move n in the list, 0 for none; a press on it goes there. The
// moves of the sandbox only show.
func (p *study) cell(n int, step theme.TextStyle, c func(skin.Replay) s.Color) {
	if n == 0 {
		return
	}
	name := func() string {
		if names, _, _ := p.moves(); n <= len(names) {
			return names[n-1]
		}
		return ""
	}
	shown := func() bool { _, _, at := p.moves(); return at == n }
	component.Pressable(func() {
		p.listing.Set(false)
		p.e.Core.StudyJump(n)
	}).Label(func() string {
		_, first, _ := p.moves()
		return locales.StepBy(n, sideName(mover(first, n))) + " · " + name()
	}).AccessSelected(shown).Disabled(p.trying).Style(s.Width(s.Fill), s.MaxWidth(theme.StudyPickWidth), s.Height(s.Fill), s.Justify(s.Center)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(theme.StudyPick), s.Align(s.Center), s.Justify(s.Center), s.Radius(theme.StudyPickR), s.BorderWidth(1), p.ink(c), s.Dynamic(func() s.Attr {
			k := p.look()
			if shown() {
				return s.Of(s.Background(k.Wash), s.BorderColor(k.Edge), s.FontWeight(s.Semibold))
			}
			return s.Of(s.BorderColor(k.Edge.Alpha(0)), s.FontWeight(s.Medium))
		})).Children(func() {
			ui.Text(name).AccessHidden(true).Style(s.FontSize(step.Size), s.FixedLineHeight(step.LineHeight), s.SingleLine(true))
		})
	})
}

func studyScrim(k skin.Replay) s.Color { return k.Manage }

// copyFEN copies the position shown, with the side to move.
func (p *study) copyFEN() {
	st := p.s.Peek()
	ed := st.Editor
	if st.Playing {
		ed.Side = st.Board.Turn
		for i, c := range st.Board.Squares {
			ed.Squares[i] = c.Piece
		}
	}
	p.c.WriteClipboardThen(ed.FEN(), func(err error) {
		if err != nil {
			component.ShowToast(p.c, locales.CopyFailed())
			return
		}
		component.ShowToast(p.c, locales.PositionCopied())
	})
}

// menuPanel is the menu: 摆棋操作 or 模拟操作.
func (p *study) menuPanel(paste func()) {
	size, safe := p.c.Size(), p.c.SafeArea()
	ui.DialogBase(p.menu, func(backdrop, panel ui.Element) {
		editing := ui.Untrack(p.editing)
		title := locales.PlayMenu
		if editing {
			title = locales.EditMenu
		}
		backdrop.Style(s.Justify(s.End), s.Dynamic(func() s.Attr {
			v, in := size.Get(), safe.Get()
			look := s.Background(studyScrim(p.look()))
			if p.wide() { // over the foot of the left panel
				return s.Of(look, s.Align(s.Start), s.Padding(theme.ReplayEdge, 0,
					theme.StudyMenuFoot+max(0, v.Height-theme.WideHeight)/2, theme.StudyMenuLeft+max(0, v.Width-theme.WideWidth)/2))
			}
			return s.Of(look, s.Align(s.Center), s.Padding(in.Top+theme.ReplayEdge, theme.ReplayEdge, in.Bottom+13))
		}))
		p.panel(panel).Label(title).Style(s.Width(s.Fill), s.Shrink(1), s.MinHeight(0), s.PaddingBottom(theme.Space12-1), s.Dynamic(func() s.Attr {
			if p.wide() {
				return s.MaxWidth(theme.StudyMenuWide)
			}
			return s.MaxWidth(theme.BoardColumn)
		}))
		ui.Row().Style(s.NoShrink(true), s.Height(53), s.Padding(0, 5, 0, 20), s.Align(s.Center)).Children(func() {
			p.text(title, theme.Title18, inkText).Style(s.Grow(1), s.Basis(0), s.LetterSpacing(1))
			p.plainKey(locales.Close, theme.ReplayKey, func() { p.menu.Set(false) }, func() {
				ui.Icon(closeIcon).Style(s.Size(s.Px(theme.ReplayPlayIcon), s.Px(theme.ReplayPlayIcon)), p.ink(inkText))
			})
		})
		row := func(glyph *ui.SVG, label, note func() string, danger bool, do func()) {
			ink := inkText
			if danger {
				ink = func(k skin.Replay) s.Color { return k.Red }
			}
			component.Pressable(func() {
				if p.menu.Peek() { // pressed already; the menu is going
					p.menu.Set(false)
					do()
				}
			}).Label(label).Style(s.NoShrink(true), s.Height(theme.StudyMenuRow), s.PaddingX(17)).Children(func() {
				ui.Box().AccessHidden(true).Style(s.Position(s.Absolute), s.Insets(0, 17), s.Bottom(s.Auto), s.Height(1), s.Dynamic(func() s.Attr { return s.Background(p.look().Edge) }))
				ui.Row().Style(component.Sink, s.Grow(1), s.PaddingX(2), s.Align(s.Center), s.Gap(14)).Children(func() {
					ui.Icon(glyph).Style(s.NoShrink(true), s.Size(s.Px(theme.StudyMenuIcon), s.Px(theme.StudyMenuIcon)), p.ink(ink))
					p.text(label, theme.StudyItem, ink).AccessHidden(true).Style(s.Grow(1), s.Basis(0))
					if note != nil {
						p.text(note, theme.ReplayNote, inkSub).AccessHidden(true).Style(s.NoShrink(true), s.PaddingRight(9))
					}
				})
			})
		}
		fen := func() string { return "FEN" }
		ui.ScrollView().Style(s.Shrink(1), s.MinHeight(0)).Children(func() {
			row(keepIcon, locales.SaveStudy, nil, false, func() { p.askSave(StudySaving{}, nil) })
			row(flipIcon, locales.FlipBoard, func() string {
				if p.s.Get().Editor.Flipped {
					return locales.BoardFlipped()
				}
				return ""
			}, false, p.e.Core.StudyFlip)
			row(copyIcon, locales.CopyPosition, fen, false, p.copyFEN)
			if editing {
				row(pasteIcon, locales.PastePosition, fen, false, paste)
			} else {
				row(againIcon, locales.Restart, nil, false, func() { p.finish(local.StudyRestart) })
			}
			row(gearIcon, locales.BoardSettings, func() string { return "›" }, false, func() { p.setting.Set(true) })
			if editing {
				row(trashIcon, locales.ClearBoard, nil, true, func() {
					if !bare(p.s.Peek().Editor) {
						p.clearing.Set(true)
					}
				})
			}
		})
	})
}

// ask is a dialog with a title and what body makes under it.
func (p *study) ask(open *ui.Signal[bool], title func() string, body func()) {
	p.dialog(open, title, theme.StudyDialog, studyScrim, func(panel ui.Element) {
		panel.Style(s.Padding(theme.Space20, theme.Space20-1), s.Align(s.Stretch))
		p.text(title, theme.StudyConfirm, inkText).Style(s.TextAlign(s.Center), s.LetterSpacing(1))
		body()
	})
}

func (p *study) note(t func() string, step theme.TextStyle, c func(skin.Replay) s.Color, over float32) {
	ui.Text(t).Style(component.TextStyle(step), p.ink(c), s.TextAlign(s.Center), s.MarginTop(over))
}

// answers are the keys of a question: 取消, which closes it, and yes.
func (p *study) answers(open *ui.Signal[bool], yes func() string, main bool, do func()) {
	ui.Row().Style(s.NoShrink(true), s.Gap(10)).Children(func() {
		p.face(locales.Cancel, false, func() { open.Set(false) }).Style(share(2))
		p.face(yes, main, func() {
			if open.Peek() { // pressed already; the dialog is going
				do()
				open.Set(false)
			}
		}).Style(share(3))
	})
}

// questions are what the page asks before it drops or replaces something.
func (p *study) questions() {
	simple := func(open *ui.Signal[bool], title, text, yes func() string, do func()) {
		p.ask(open, title, func() {
			p.note(text, theme.Text14, inkSub, theme.Space12)
			ui.Box().Style(s.Height(theme.Space24))
			p.answers(open, yes, true, do)
		})
	}
	simple(p.clearing, locales.ClearTitle, locales.ClearText, locales.ClearConfirm, p.e.Core.StudyClear)
	simple(p.standard, locales.StandardTitle, locales.StandardText, locales.StandardConfirm, p.e.Core.StudyStandard)

	p.ask(p.branching, locales.BranchTitle, func() {
		n := p.s.Peek().Replacing
		p.note(func() string { return locales.BranchText(n) }, theme.Text14, inkSub, theme.Space12)
		ui.Box().Style(s.Height(theme.Space24))
		p.answers(p.branching, locales.BranchConfirm, true, func() { p.e.Core.StudyBranch(true) })
		if !ui.Untrack(p.e.me).Guest {
			p.plainKey(locales.SaveLineFirst, theme.ReplayKey, func() { p.askSave(StudySaving{Whole: true}, p.branching) }, func() {
				p.text(locales.SaveLineFirst, theme.Text14, inkAccent).AccessHidden(true).Style(s.FontWeight(s.Semibold))
			}).Style(s.MarginTop(theme.Space8))
		}
	})

	or := func(end, again, leave func() string) func() string {
		return func() string {
			switch next := p.next.Get(); {
			case next.Leave:
				return leave()
			case next.Then == local.StudyRestart:
				return again()
			}
			return end()
		}
	}
	p.ask(p.ending, or(locales.FinishTitle, locales.RestudyTitle, locales.QuitTitle), func() {
		st, guest := p.s.Peek(), ui.Untrack(p.e.me).Guest
		total := func(text func(int) string) func() string { return func() string { return text(st.Total) } }
		p.note(or(total(locales.FinishText), total(locales.RestudyText), total(locales.QuitText)), theme.Text14, inkText, theme.Space12)
		why, save := locales.UnsavedMoves, or(locales.SaveAndEnd, locales.SaveAndRestart, locales.SaveAndQuit)
		switch {
		case guest:
			why, save = locales.UnsavedGuest, locales.LoginToSave
		case st.Ply < st.Total:
			why = locales.UnsavedAhead
		}
		p.note(why, theme.ReplayNote, inkSub, theme.Space8)
		ui.Box().Style(s.Height(theme.Space20))
		p.face(save, true, func() { p.askSave(p.next.Peek(), p.ending) })
		ui.Box().Style(s.Height(14))
		ui.Row().Style(s.NoShrink(true), s.Gap(theme.Space12)).Children(func() {
			p.face(locales.Cancel, false, func() { p.ending.Set(false) }).Style(share(1))
			p.face(or(locales.EndNow, locales.RestartNow, locales.QuitNow), false, func() {
				if p.ending.Peek() {
					p.ending.Set(false)
					p.goOn(p.next.Peek())
				}
			}).Style(share(1))
		})
	})

	// Closed without an answer, the game goes on.
	p.ask(p.resuming, locales.ResumeTitle, func() {
		st := p.s.Peek()
		what, loss := locales.ResumeSetup, locales.ResumeClear
		if st.Total > 0 {
			what, loss = func() string { return locales.ResumeText(st.Total, st.Ply) }, locales.ResumeLoss
		}
		p.note(what, theme.Text14, inkText, theme.Space12)
		if st.Total == 0 || st.Unsaved {
			p.note(loss, theme.ReplayNote, inkSub, theme.Space8)
		}
		ui.Box().Style(s.Height(theme.Space20))
		ui.Row().Style(s.NoShrink(true), s.Gap(theme.Space12)).Children(func() {
			p.face(locales.SetUpAgain, false, func() {
				if p.resuming.Peek() {
					p.resuming.Set(false)
					if st.Playing {
						p.e.Core.StudyEnd()
					}
					if st.Total == 0 {
						p.e.Core.StudyClear()
					}
				}
			}).Style(share(1))
			p.face(locales.ResumeStudy, true, func() { p.resuming.Set(false) }).Style(share(1))
		})
	})
}

// saveDialog is 保存棋谱. It stays, with the name typed, until the server keeps
// the game; the core then ends or restarts it. Closed before that, it goes
// back to the question it came from.
func (p *study) saveDialog() {
	e := p.e
	busy := func() bool { return e.Record.Get().Busy }
	problem := ui.NewSignal("")
	ask := onAnswer(e, func(r record.Snapshot) {
		if r.SavedID == "" {
			problem.Set(locales.SaveFailed())
			return
		}
		what := p.save.Peek()
		if what.Then != local.StudyStay || what.Leave {
			p.from = nil
		}
		p.saving.Set(false)
		if what.Leave {
			p.leave()
		}
		p.say(locales.SavedToast)
	})
	ui.Watch(p.saving.Get, func(now, _ bool) {
		switch {
		case now:
			problem.Set("")
		case e.Record.Peek().Busy:
			p.saving.Set(true) // what is under way cannot be called back
		case p.from != nil:
			from := p.from
			from.Set(true)
			p.from = nil
		}
	})
	p.ask(p.saving, locales.SaveStudy, func() {
		st, what := p.s.Peek(), p.save.Peek()
		n := st.Ply
		if what.Whole {
			n = st.Total
		}
		name := ui.NewSignal(locales.SavePositionName())
		if st.Playing {
			name = ui.NewSignal(locales.SaveStudyName(n))
		}
		submit := func() {
			n := strings.TrimSpace(name.Peek())
			if n == "" {
				problem.Set(locales.NameMissing())
				return
			}
			if e.Record.Peek().Busy || !p.saving.Peek() {
				return
			}
			problem.Set("")
			what := p.save.Peek()
			ask(func() { e.Core.StudySave(n, what.Whole, what.Then) })
		}
		p.note(func() string {
			switch {
			case what.Whole:
				return locales.SaveScopeWhole(n)
			case n == 0:
				return locales.SaveScopePosition(sideName(st.First))
			}
			return locales.SaveScopeStep(sideName(st.First), n)
		}, theme.Text14, inkSub, theme.Space8)
		ui.Box().Style(s.Height(theme.Space12))
		in := component.TextInput(name, locales.SavedName, nil, submit)
		in.Label(locales.SavedName).Error(problem.Get)
		in.MaxLength(maxSavedName).ReturnKey(ui.ReturnDone).OnChange(func() { problem.Set("") }).Disabled(busy)
		in.AutoFocus()
		ui.Text(problem.Get).AccessHidden(true).Style(component.TextStyle(theme.Text12), s.Height(theme.Space32), s.PaddingY(theme.Space8), s.TextAlign(s.Center), s.FontWeight(s.Semibold),
			p.ink(func(k skin.Replay) s.Color { return k.Red }))
		label := locales.SaveToMine
		switch {
		case what.Leave:
			label = locales.SaveAndQuit
		case what.Then == local.StudyEnd:
			label = locales.SaveAndEnd
		case what.Then == local.StudyRestart:
			label = locales.SaveAndRestart
		}
		ui.Row().Style(s.NoShrink(true), s.Gap(10)).Children(func() {
			p.face(locales.Cancel, false, func() { p.saving.Set(false) }).Style(share(2)).Disabled(busy)
			p.face(label, true, submit).KeepFocus().Style(share(3)).Disabled(busy)
		})
	})
}
