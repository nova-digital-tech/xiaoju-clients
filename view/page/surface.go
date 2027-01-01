package page

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
)

// player is what a surface shows: the game of its page, or the moves tried
// from it.
type player interface {
	board() board.Snapshot
	// moves are the moves of the list as the current language writes them,
	// and who made the first.
	moves() ([]string, rules.Color)
	at() int // the number of the move shown, 0 for none
	seek(n int)
	stepBy(d int) // d moves on from the move shown, which the core knows best
	trying() bool
	source() string // what the moves tried come from
	from() int      // and the move of it
	back()          // leaves the moves tried, or the page
}

// surface is the page round one board without an opponent (visual spec 3.15,
// 3.18): a head and a foot in an upright window, two columns in a wide one. The
// editor, the simulation, the sandbox and the replays put their own parts in
// it, and the board has the same place in all of them. Every part has its place
// from the layout alone, in the draft's formulas (replaySurface).
type surface struct {
	panels
	src     player
	input   *ui.Signal[int]    // component.Board's: counts the changes of what the board's taps mean
	listing *ui.Signal[bool]   // the moves lie over an upright page
	over    []*ui.Signal[bool] // the dialogs and sheets over the page
}

// newSurface is the surface of src, whose dialogs' keys have labels of the
// sizes keyText and keyTextWide.
func newSurface(e Env, src player, keyText, keyTextWide float32) surface {
	p := surface{panels: newPanels(e, keyText, keyTextWide), src: src, listing: ui.NewSignal(false), input: ui.NewSignal(0)}
	// The board is the page's own or its sandbox's: a press begun on one is
	// not let go on the other (component.Board's input).
	ui.Watch(func() bool { return e.Sandbox.Get().Active }, func(_, _ bool) { p.turned() })
	return p
}

// turned says that the board's taps mean something else from now on: the
// page asks for its sandbox, or leaves it.
func (p *surface) turned() {
	p.input.Update(func(n int) int { return n + 1 })
}

// attend has the keyboard's keys that leave something, and closes the list of
// moves where another takes its place. Back and Escape close what is on top;
// then Escape leaves the full screen before either leaves the page.
func (p *surface) attend() {
	shut := func(_, _ bool) { p.listing.Set(false) }
	ui.Watch(p.wide, shut)
	ui.Watch(p.src.trying, shut)
	back := func() {
		if !p.dismiss() {
			p.src.back()
		}
	}
	backKeys(back)
	ui.Shortcut(0, ui.KeyEscape, func() {
		if !p.dismiss() && !p.e.LeaveFullScreen() {
			p.src.back()
		}
	})
}

// free is whether nothing lies over the page.
func (p *surface) free() bool {
	return !p.listing.Peek() && !slices.ContainsFunc(p.over, func(o *ui.Signal[bool]) bool { return o.Peek() })
}

// dismiss closes what is on top, and reports whether anything was.
func (p *surface) dismiss() bool {
	for _, o := range append([]*ui.Signal[bool]{p.listing}, p.over...) {
		if o.Peek() {
			o.Set(false)
			return true
		}
	}
	return false
}

func (p *surface) skin() skin.Research { return p.e.Skin.Get().Research }

// script is the characters the moves are written in for the current language:
// English shows the simplified ones.
func script() rules.Script {
	if strings.HasPrefix(i18n.Locale(), "zh-Hant") {
		return rules.Traditional
	}
	return rules.Simplified
}

// mover is who made the move n.
func mover(first rules.Color, n int) rules.Color {
	if n%2 == 1 {
		return first
	}
	return first.Opponent()
}

// covered is whether the list of moves lies over the page.
func (p *surface) covered() bool { return p.listing.Get() && !p.wide() }

// ground is what lies behind the page, up to the edges of the screen: the
// skin's scene, under a wide window's board the table where the skin has one,
// and else the board's shadow.
func (p *surface) ground() {
	type view struct {
		sceneView
		table  skin.Table
		shadow s.Color
		l      studyLayout
		in     ui.Insets
	}
	safe := p.c.SafeArea()
	paint(ui.Box().AccessHidden(true).Style(toScreenEdges()), func() view {
		k, l := p.e.Skin.Get(), p.l()
		return view{sceneOf(p.c, k, l.band), k.Table, k.Research.Shadow, l, safe.Get()}
	}, func(pt *ui.Painter, r ui.Rect, v view) {
		pt.FillGradient(r, v.Back, 0)
		if b := v.picture(); b != nil {
			pt.Image(b, r, ui.Cover)
		}
		x, y := r.X+v.in.Left, r.Y+v.in.Top
		if v.l.band != bandWide {
			if v.Fade.A > 0 {
				drawFade(pt, r, v.Fade)
			}
			if v.Lamp.A > 0 {
				drawLamps(pt, r, v.in, v.Lamp, 20, 80)
			}
		} else if len(v.table.Top.Stops) > 0 {
			drawTable(pt, tableAt(x+v.l.w/2, y, v.l.k, v.l.k, v.l.top, v.l.tools), v.table)
			return
		}
		ref := refOf(v.l.stacked)
		pt.Fill(ui.Rect{X: x + (v.l.w-ref.w*v.l.k)/2, Y: y + v.l.top + 4, W: ref.w * v.l.k, H: ref.h * v.l.k}, v.shadow, 9)
	})
}

// stage is the page under its dialogs: the board, which is the same element
// whatever the page shows, what over makes on it, and the parts beside it. It
// takes no input while the moves lie over it.
func (p *surface) stage(tap func(rules.Square), over, wide, upright func()) {
	ui.Box().Style(s.Position(s.Absolute), s.Insets(0)).IgnoreInput(p.covered).AccessHidden(p.covered).Children(func() {
		ui.Box().Style(at(func() ui.Rect { l := p.l(); return boardAt(p.e.Skin.Get(), l.w/2, l.top, l.k) })).Children(func() {
			component.Board(p.src.board, p.e.Skin.Get, func() bool { return p.e.Settings.Get().Coordinates }, tap, p.e.Lifted, p.e.Landed, p.e.Refused, p.input.Get)
			over()
		})
		ui.Show(p.wide, wide, upright)
	})
	ui.Show(p.covered, p.movesOver)
}

// The places of an upright page: its head, its foot and the three rows of keys
// in that, or two under something higher.

// The places of a wide window, in the two columns: y is a part of their height.

func (p *surface) toggleMoves() { p.listing.Set(!p.listing.Peek()) }

// state is who moves, or how the game ended.
func (p *surface) state() string {
	b := p.src.board()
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

// moveName is the move shown, or what the position is before the first.
func (p *surface) moveName() string {
	if names, _ := p.src.moves(); p.src.at() > 0 && p.src.at() <= len(names) {
		return names[p.src.at()-1]
	}
	return locales.StartPosition()
}

// nowText is what the move shown is called in the left column.
func (p *surface) nowText() string {
	if p.src.at() > 0 {
		return locales.LastMove()
	}
	return locales.CurrentPosition()
}

func (p *surface) total() int { names, _ := p.src.moves(); return len(names) }

// steps are the keys from and up to to of the four that go through the moves.
func (p *surface) steps(from, to int) {
	for i, label := range []func() string{locales.ReplayFirst, locales.ReviewPrev, locales.ReviewNext, locales.ReplayLast} {
		if i < from || i >= to {
			continue
		}
		p.plain(label, func() { p.step(i) }).Style(share(1)).Disabled(func() bool { return p.stuck(i) })
	}
}

// step goes to the first move, one back, one on, or to the last.
func (p *surface) step(i int) {
	switch i {
	case 0:
		p.src.seek(0)
	case 1:
		p.src.stepBy(-1)
	case 2:
		p.src.stepBy(1)
	default:
		p.src.seek(ui.Untrack(p.total))
	}
}

func (p *surface) stuck(i int) bool {
	if i < 2 {
		return p.src.at() == 0
	}
	return p.src.at() == p.total()
}

// trialKeys are what can be done with the moves tried.
func (p *surface) trialKeys() {
	p.plain(locales.SandboxUndo, func() { p.turned(); p.e.Core.SandboxUndo() }).Style(share(1)).Disabled(func() bool { return !p.e.Sandbox.Get().CanUndo })
	p.plain(locales.SandboxReset, func() { p.turned(); p.e.Core.SandboxReset() }).Style(share(1)).Disabled(func() bool { return p.e.Sandbox.Get().Total == 0 })
	p.primary(locales.LeaveTrial, p.src.back).Style(share(1.4))
}

func (p *surface) trialSource() string { return locales.TrialSource(p.src.source(), p.src.from()) }

// trialUpright is an upright page while moves are tried.
func (p *surface) trialUpright() {
	p.head(locales.TrialTitle, func(place func() spot) { p.word(p.trialSource, toneSub, s.Center, place) })
	p.movesKey()
	p.face(p.in(studyLayout.footRect))
	first := func(x, less, y, size float32) func() spot {
		return func() spot {
			r := p.l().footRow(0, 0)
			return spot{r.X + x, r.Y + r.H/2 + y, r.W - less, size}
		}
	}
	p.sided(func() string { return p.state() + "　" + p.moveName() }, toneText, s.Start, func() spot { v := first(5, 90, 5, 0)(); v.size = p.fs(); return v }).Style(s.FontWeight(s.Semibold))
	p.word(func() string { return locales.TrialCount(p.src.at()) }, toneAccent, s.End, first(0, 6, 5, 13))
	p.row(p.foot(1), func() { p.steps(0, 4) })
	p.row(p.foot(2), p.trialKeys)
}

// trialWide is the left column while moves are tried.
func (p *surface) trialWide() {
	p.leftColumn(locales.TrialTitle)
	p.status(p.state, 0.193)
	p.word(p.trialSource, toneSub, s.Center, p.detail)
	p.noteBox(0.305, func() string { return locales.TrialCount(p.src.at()) }, p.moveName, studyLayout.titleSize)
	p.row(p.sideRow(0.52), func() { p.steps(0, 2) })
	p.row(p.sideRow(0.625), func() { p.steps(2, 4) })
	p.sideWord(0.79, 1, toneSub, locales.TryKeepsPosition)
	p.row(p.sideRow(0.87), p.trialKeys)
}
