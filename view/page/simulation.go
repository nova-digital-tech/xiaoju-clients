package page

import (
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
		if now.Restored && !was.Active && e.SavingStudy.Peek() == nil && (now.Playing || !now.Editor.Bare()) {
			p.resuming.Set(true)
		}
		if now.DraftFailed && !was.DraftFailed {
			p.say(locales.CodeStorageFailed)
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
	if st.Kept && (st.Playing || !st.Editor.Bare()) {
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

func (p *study) stepBy(d int) {
	p.listing.Set(false)
	if p.e.Sandbox.Peek().Active {
		p.e.Core.SandboxStep(d)
	} else {
		p.e.Core.StudyStep(d)
	}
}

func (p *study) source() string { return locales.Simulation() }
func (p *study) from() int      { return p.s.Get().Ply }

func (p *study) count() string {
	st := p.s.Get()
	return locales.StudyStep(st.Ply, st.Total)
}

// canTry is whether 沙盘 shows: not where no move is left to try.
func (p *study) canTry() bool { return !p.ended() }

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
