package page

import (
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
	surface
	s  *ui.Signal[local.StudySnapshot] // as last open: the page keeps it as it goes
	ed *component.Editor

	menu, setting      *ui.Signal[bool]
	clearing, standard *ui.Signal[bool] // the questions while the position is set up
	branching          *ui.Signal[bool] // whether another move replaces those after it
	ending             *ui.Signal[bool] // whether to end, restart or leave with moves that would be lost
	resuming           *ui.Signal[bool] // whether to go on with the game of the draft
	guest              *ui.Signal[bool]
	saving             *ui.Signal[bool]

	next *ui.Signal[StudySaving] // what ending asks about
	save *ui.Signal[StudySaving] // what saving keeps
	came *ui.Signal[bool]        // the question saving came from and goes back to; nil for none
}

// Simulation is the page of the simulation. Whoever opens it opens the core's
// study too; only its own Back leaves it, which keeps the study's draft.
func Simulation(e Env) {
	closed := func() *ui.Signal[bool] { return ui.NewSignal(false) }
	p := &study{
		s:    ui.NewSignalFunc(e.Study.Peek(), nil),
		menu: closed(), setting: closed(), clearing: closed(), standard: closed(),
		branching: closed(), ending: closed(), resuming: closed(), guest: closed(), saving: closed(),
		next: ui.NewSignal(StudySaving{}), save: ui.NewSignal(StudySaving{}),
	}
	p.surface = newSurface(e, p, theme.Text14.Size, theme.Text16.Size)
	e = p.e
	p.over = []*ui.Signal[bool]{p.menu, p.setting, p.clearing, p.standard, p.branching, p.ending, p.resuming, p.guest, p.saving}
	p.ed = component.NewEditor(func() component.Setup {
		ed := p.s.Get().Editor
		return component.Setup{Squares: ed.Squares, Remaining: ed.Remaining, Flipped: ed.Flipped}
	}, e.Skin.Get, component.EditorActions{Place: e.Core.StudyPlace, Move: e.Core.StudyMove, Remove: e.Core.StudyRemove})
	p.follow()
	p.attend()
	p.arrows()
	paste := pastePosition(e)
	p.menuPanel(paste)
	p.questions()
	p.saveDialog()
	component.SkinSheet(p.setting, p.columnLook, locales.BoardSettings, func() {
		ui.Column().Children(func() { boardPrefs(e) })
	})
	savedGuestSheet(p.guest, e.overlay, p.logIn)
	p.resume()

	p.ground()
	ui.Show(func() bool { return p.s.Get().Active }, func() {
		p.stage(p.tap, func() { ui.Show(p.editing, p.ed.Cover) }, p.columns, p.upright)
		ui.Show(p.editing, p.ed.Carried)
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
		if !now && p.came != p.branching && p.s.Peek().Replacing > 0 {
			e.Core.StudyBranch(false)
		}
	})
	ui.Watch(p.editing, func(_, _ bool) { p.listing.Set(false) })
	// A piece that cannot stand where it was put stays where it was.
	ui.Watch(func() *local.SetupError {
		if ed := p.s.Get().Editor; ed.Error != ed.Problem {
			return ed.Error
		}
		return nil
	}, func(err, _ *local.SetupError) {
		if err != nil {
			p.say(setupTexts[err.Code])
		}
	})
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
		p.came = p.ending
	}
	p.save.Set(*next)
	p.saving.Set(true)
}

// arrows are the keyboard's, which step through the moves.
func (p *study) arrows() {
	step := func(i int) func() {
		return func() {
			if p.free() && !ui.Untrack(p.editing) {
				p.step(i)
			}
		}
	}
	ui.Shortcut(0, ui.KeyLeft, step(1))
	ui.Shortcut(0, ui.KeyRight, step(2))
}

// back leaves the sandbox, or else the page, which asks first when that loses
// moves.
func (p *study) back() {
	st := p.s.Peek()
	switch {
	case p.e.Sandbox.Peek().Active:
		p.e.Core.CloseSandbox()
	case st.Unsaved && !st.Kept:
		p.next.Set(StudySaving{Whole: true, Leave: true})
		p.ending.Set(true)
	default:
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
		p.came = from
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

func (p *study) moves() ([]string, rules.Color) {
	if p.trying() {
		sb := p.e.Sandbox.Get()
		return sb.Moves[script()], sb.First
	}
	st := p.s.Get()
	return st.Moves[script()], st.First
}

func (p *study) at() int {
	if p.trying() {
		return p.e.Sandbox.Get().Ply
	}
	return p.s.Get().Ply
}

func (p *study) seek(n int) {
	p.listing.Set(false)
	if p.e.Sandbox.Peek().Active {
		p.e.Core.SandboxJump(n)
	} else {
		p.e.Core.StudyJump(n)
	}
}

func (p *study) source() string { return locales.Simulation() }
func (p *study) from() int      { return p.s.Get().Ply }

func (p *study) count() string {
	st := p.s.Get()
	return locales.StudyStep(st.Ply, st.Total)
}

// upright is the head and the foot of an upright page.
func (p *study) upright() {
	ui.Show(p.editing, p.setupUpright, func() { ui.Show(p.trying, p.trialUpright, p.gameUpright) })
}

// columns are the two of a wide window.
func (p *study) columns() {
	ui.Show(p.editing, p.setupWide, func() {
		ui.Show(p.trying, p.trialWide, p.gameWide)
		p.movesColumn()
	})
}

func (p *study) setupUpright() {
	p.face(p.in(studyLayout.headRect))
	p.backKey()
	line := func(down float32, size func(studyLayout) float32) func() spot {
		return func() spot {
			l := p.l()
			h := l.headRect()
			return spot{h.X + 48, h.Y + h.H/2 + down, h.W - 48 - 164, size(l)}
		}
	}
	small := func(studyLayout) float32 { return 12 }
	p.word(locales.Simulation, toneText, s.Start, line(-2, studyLayout.titleSize)).Style(s.FontWeight(s.Semibold))
	p.word(locales.EditorTitle, toneSub, s.Start, line(17, small))
	p.word(locales.FirstSide, toneSub, s.End, func() spot {
		h := p.l().headRect()
		return spot{h.X + h.W - 170, h.Y + h.H/2 + 5, 40, 13}
	}).AccessHidden(true)
	p.firstSide(p.in(func(l studyLayout) ui.Rect {
		h := l.headRect()
		return ui.Rect{X: h.X + h.W - theme.ResearchFirst - 11, Y: h.Y + (h.H-theme.ResearchKey)/2, W: theme.ResearchFirst, H: theme.ResearchKey}
	}))

	p.face(p.in(studyLayout.footRect))
	for c := rules.Red; c <= rules.Black; c++ {
		ui.Box().Style(at(p.in(func(l studyLayout) ui.Rect {
			r := l.footRow(int(c), 0)
			r.Y--
			return r
		}))).Children(func() { p.ed.Tray(c, 6, theme.TrayMost) })
	}
	p.row(p.foot(2), func() {
		p.menuKey().Style(share(0.64))
		p.undoKey().Style(share(0.85))
		p.standardKey().Style(share(1.23))
		p.primary(locales.StartSimulation, p.start).Style(share(1.42))
	})
}

func (p *study) setupWide() {
	p.leftColumn(locales.Simulation)
	p.status(locales.EditorTitle, 0.20)
	p.sideWord(0.28, 0, toneSub, locales.FirstMover).AccessHidden(true)
	p.firstSide(p.sideRow(0.31))
	p.noteBox(0.45, locales.SetupNote, func() string {
		switch onBoard, inTray := p.ed.Picked(); {
		case onBoard:
			return locales.SetupMovePicked()
		case inTray:
			return locales.SetupPlacePicked()
		}
		return locales.SetupPick()
	}, studyLayout.sideSize)
	p.row(p.sideRow(0.66), func() {
		p.menuKey().Style(share(0.64))
		p.undoKey().Style(share(0.85))
	})
	p.standardKey().Style(at(p.sideRow(0.765)))
	p.primary(locales.StartSimulation, p.start).Style(at(p.sideRow(0.87)))

	right := func(l studyLayout) float32 { return l.right }
	p.column(right, locales.TrayTitle, 0)
	for c := rules.Red; c <= rules.Black; c++ {
		top := 0.20 + 0.39*float32(c)
		p.sided(func() string { return sideName(c) }, toneText, s.Center, func() spot {
			l := p.l()
			return spot{l.right, l.sideY(top), l.side(), l.sideSize()}
		}).Style(s.FontWeight(s.Semibold))
		for _, x := range []float32{0.066, 0.66} {
			p.rule(func() (float32, float32, float32) {
				l := p.l()
				return l.right + l.side()*x, l.sideY(top) - 5, l.side() * (0.34 - 0.066)
			})
		}
		ui.Box().Style(at(p.in(func(l studyLayout) ui.Rect {
			r := l.sideRow(top + 0.035)
			r.X += l.right - l.left
			r.H = l.sideRect(0).H * 0.30
			return r
		}))).Children(func() { p.ed.Tray(c, 3, theme.TrayMostWide) })
	}
}

func (p *study) gameUpright() {
	p.head(locales.Simulation, func(place func() spot) {
		p.sided(func() string { return p.state() + " · " + p.count() }, toneSub, s.Center, place)
	})
	p.face(p.in(studyLayout.footRect))
	p.word(func() string {
		if p.at() == 0 {
			return locales.StartPosition()
		}
		return locales.LastMove() + "　" + p.moveName()
	}, toneText, s.Start, func() spot {
		r := p.l().footRow(0, 0)
		return spot{r.X + 5, r.Y + r.H/2 + 5, r.W - 60, p.fs()}
	}).Style(s.FontWeight(s.Semibold))
	ui.Show(p.canTry, func() {
		p.sandboxKey(func() (x, y, k float32) {
			r := p.l().footRow(0, 0)
			return r.X + r.W - 24, r.Y + r.H/2, min(1.06, r.H/theme.ToolKey) // not onto the row under it
		})
	})
	p.row(p.foot(1), func() { p.steps(0, 4) })
	p.row(p.foot(2), func() {
		p.menuKey().Style(share(0.44))
		p.plain(locales.MovesKey, p.toggleMoves).Expanded(p.listing.Get).Style(share(1))
		p.primary(locales.EndSimulation, func() { p.finish(local.StudyEnd) }).Style(share(1))
	})
}

func (p *study) gameWide() {
	p.leftColumn(locales.Simulation)
	p.status(p.state, 0.193)
	p.word(p.count, toneSub, s.Center, p.detail)
	p.row(p.sideRow(0.52), func() { p.steps(0, 2) })
	p.row(p.sideRow(0.625), func() { p.steps(2, 4) })
	ui.Show(p.canTry, func() {
		p.sideWord(0.79, 1, toneSub, locales.SandboxAnyStep)
		p.sandboxKey(func() (x, y, k float32) {
			l := p.l()
			ref := refOf(l.stacked)
			k = clamp(l.k, 0.93, 1.35)
			return l.w/2 + ref.w*l.k/2 - 17*k, l.top + ref.h*l.k + 26*k, k
		})
	})
	p.row(p.sideRow(0.87), func() {
		p.menuKey().Style(share(0.35))
		p.plain(locales.EndSimulation, func() { p.finish(local.StudyEnd) }).Style(share(1))
	})
	p.noteBox(0.305, p.nowText, p.moveName, studyLayout.titleSize)
}

// canTry is whether 沙盘 shows: not where no move is left to try.
func (p *study) canTry() bool { return !p.ended() }

// sandboxKey is 沙盘 as a game's page has it, its middle at x, y and k times
// its size. A longer word in another language makes it wider to the left.
func (p *study) sandboxKey(place func() (x, y, k float32)) {
	const d, more = theme.ToolKey, 2 * theme.ToolKey
	ui.Row().PassThrough(true).Style(s.Align(s.Center), s.Justify(s.End), at(func() ui.Rect {
		x, y, _ := place()
		return ui.Rect{X: x - d/2 - more, Y: y - d/2, W: d + more, H: d}
	}), s.Dynamic(func() s.Attr { _, _, k := place(); return s.Of(s.Scale(k), s.Origin((more+d/2)/(d+more), 0.5)) })).Children(func() {
		boardTool(p.e, sandboxIcon, locales.Sandbox, func() bool { return false }, p.e.Core.StudyToSandbox)
	})
}

// firstSide is who moves first.
func (p *study) firstSide(r func() ui.Rect) {
	ui.Row().Role(ui.RoleRadioGroup).Label(locales.FirstSide).Style(at(r), s.Align(s.Stretch), s.Gap(theme.ResearchKeyGap)).Children(func() {
		for _, c := range []rules.Color{rules.Red, rules.Black} {
			chosen := func() bool { return p.s.Get().Editor.Side == c }
			p.key(workKey{label: func() string { return locales.SideFirst(sideName(c)) }, shown: func() string { return sideName(c) },
				face: func(k theme.ResearchColors) keyFace {
					switch {
					case chosen() && c == rules.Red:
						return keyFace{k.Red, k.Red, k.OnRed, theme.ResearchRed}
					case chosen():
						return mainFace(k)
					}
					f := plainFace(k)
					if c == rules.Red {
						f.ink = k.RedIdle
					}
					return f
				}, do: func() { p.e.Core.StudySetSide(c) }}).Role(ui.RoleRadio).Checked(chosen).Style(share(1))
		}
	})
}

func (p *study) menuKey() ui.Element {
	return p.key(workKey{label: locales.MenuKey, glyph: icons(menuIcon), alone: true, face: plainFace, do: func() { p.menu.Set(true) }})
}

// undoKey is 撤销, and 移走 while a piece of the board that can go is picked.
func (p *study) undoKey() ui.Element {
	return p.plain(func() string {
		if p.ed.CanRemove() {
			return locales.EditorRemove()
		}
		return locales.EditorUndo()
	}, func() {
		if ui.Untrack(p.ed.CanRemove) {
			p.ed.Remove()
			return
		}
		p.e.Core.StudyUndo()
	}).Disabled(func() bool { return !p.ed.CanRemove() && !p.s.Get().Editor.CanUndo })
}

func (p *study) standardKey() ui.Element {
	return p.plain(locales.StandardStart, func() {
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

// menuSpot is where the menu and what it opens lie over the left column of a
// wide window.
func (l studyLayout) menuSpot() skin.Spot {
	return skin.Spot{Left: l.left + theme.StudyMenuEdge, Foot: l.panelTop + theme.StudyMenuFoot, Width: l.side() - 2*theme.StudyMenuEdge}
}

func (p *study) columnLook() skin.Overlay {
	o := p.e.overlay()
	if p.wide() {
		o.Spot = p.l().menuSpot()
	}
	return o
}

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
		backdrop.Style(s.Background(theme.Scrim), s.Justify(s.End), s.Dynamic(func() s.Attr {
			in := safe.Get()
			if p.wide() {
				v := p.l().menuSpot()
				return s.Of(s.Align(s.Start), s.Padding(in.Top+theme.ReplayEdge, 0, in.Bottom+v.Foot, in.Left+v.Left))
			}
			return s.Of(s.Align(s.Center), s.Padding(in.Top+theme.ReplayEdge, 0, in.Bottom+13*p.l().popup()))
		}))
		p.panel(panel).Label(title).Style(s.MinHeight(0), s.PaddingBottom(theme.Space12-1), s.Dynamic(func() s.Attr {
			if p.wide() {
				return s.Of(s.Shrink(1), s.Width(p.l().menuSpot().Width), s.Scale(1))
			}
			in, k := safe.Get(), p.l().popup()
			return s.Of(s.Width(theme.PopupSheet), s.Scale(k), s.Origin(0.5, 1), s.MaxHeight((size.Get().Height-in.Top-in.Bottom-2*theme.ReplayEdge)/k))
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
				ink = inkRed
			}
			component.Pressable(func() {
				if p.menu.Peek() { // pressed already; the menu is going
					p.menu.Set(false)
					do()
				}
			}).Label(label).Style(s.NoShrink(true), p.high(theme.StudyMenuRow), s.PaddingX(17)).Children(func() {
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
	p.dialog(open, title, theme.StudyDialog, func(panel ui.Element) {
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
		p.choice(locales.Cancel, false, func() { open.Set(false) }).Style(share(2))
		p.choice(yes, main, func() {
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
		p.choice(save, true, func() { p.askSave(p.next.Peek(), p.ending) })
		ui.Box().Style(s.Height(14))
		ui.Row().Style(s.NoShrink(true), s.Gap(theme.Space12)).Children(func() {
			p.choice(locales.Cancel, false, func() { p.ending.Set(false) }).Style(share(1))
			p.choice(or(locales.EndNow, locales.RestartNow, locales.QuitNow), false, func() {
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
			p.choice(locales.SetUpAgain, false, func() {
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
			p.choice(locales.ResumeStudy, true, func() { p.resuming.Set(false) }).Style(share(1))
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
			p.came = nil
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
		case p.came != nil:
			from := p.came
			from.Set(true)
			p.came = nil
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
			p.ink(inkRed))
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
			p.choice(locales.Cancel, false, func() { p.saving.Set(false) }).Style(share(2)).Disabled(busy)
			p.choice(label, true, submit).KeepFocus().Style(share(3)).Disabled(busy)
		})
	})
}
