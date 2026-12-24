package page

import (
	"fmt"
	"math"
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
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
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
	listing *ui.Signal[bool]   // the moves lie over an upright page
	over    []*ui.Signal[bool] // the dialogs and sheets over the page
}

// newSurface is the surface of src, whose dialogs' keys have labels of the
// sizes keyText and keyTextWide.
func newSurface(e Env, src player, keyText, keyTextWide float32) surface {
	return surface{panels: newPanels(e, keyText, keyTextWide), src: src, listing: ui.NewSignal(false)}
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
	ui.Shortcut(0, ui.KeyBack, back)
	ui.Shortcut(ui.Cmd, ui.KeyBracketLeft, back)
	ui.Shortcut(ui.Alt, ui.KeyLeft, back)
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

// tone picks one of the skin's colours of a surface.
type tone func(theme.ResearchColors) s.Color

func toneText(k theme.ResearchColors) s.Color   { return k.Text }
func toneSub(k theme.ResearchColors) s.Color    { return k.Sub }
func toneAccent(k theme.ResearchColors) s.Color { return k.Accent }

func (p *surface) skin() skin.Research { return p.e.Skin.Get().Research }

func (p *surface) tint(c tone) s.Attr {
	return s.Dynamic(func() s.Attr { return s.TextColor(c(p.skin().ResearchColors)) })
}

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
		return view{sceneView{k.Scene, l.band}, k.Table, k.Research.Shadow, l, safe.Get()}
	}, func(pt *ui.Painter, r ui.Rect, v view) {
		pt.FillGradient(r, v.Back, 0)
		pt.Image(v.picture(), r, ui.Cover)
		x, y := r.X+v.in.Left, r.Y+v.in.Top
		if v.l.band != bandWide {
			if v.Fade.A > 0 {
				drawFade(pt, r, v.Fade)
			}
			if v.Lamp.A > 0 {
				drawLamps(pt, r, v.in, v.Lamp, 20, 80)
			}
		} else if len(v.table.Top.Stops) > 0 {
			drawTable(pt, tableAt(x+v.l.w/2, y, v.l.k, v.l.top, v.l.tools), v.table)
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
			component.Board(p.src.board, p.e.Skin.Get, func() bool { return p.e.Settings.Get().Coordinates }, tap, p.e.Lifted, p.e.Landed, p.e.Refused)
			over()
		})
		ui.Show(p.wide, wide, upright)
	})
	ui.Show(p.covered, p.movesOver)
}

// face is a panel's: its edge and the line inside it.
func (p *surface) face(r func() ui.Rect) ui.Element {
	el := ui.Box().Style(at(r))
	paint(el, p.skin, func(pt *ui.Painter, r ui.Rect, k skin.Research) {
		const in = theme.ResearchInset
		pt.Fill(r, k.Panel, k.Radius)
		pt.Border(r, k.Edge, 1, k.Radius)
		pt.Border(grow(r, -in), k.Inner, 1, k.Radius-3)
	})
	return el
}

func (p *surface) rule(r func() (x, y, w float32)) {
	el := ui.Box().AccessHidden(true).Style(at(func() ui.Rect { x, y, w := r(); return ui.Rect{X: x, Y: y, W: w, H: 1} }))
	el.Style(s.Dynamic(func() s.Attr { return s.Background(p.skin().Edge) }))
}

// spot is where a line of text is: from x on and w wide, its base line at y as
// in the draft, its letters size high.
type spot struct{ x, y, w, size float32 }

func (v spot) attr() s.Attr {
	high := v.size * 1.5
	return s.Of(s.Left(v.x), s.Top(v.y-0.35*v.size-high/2), s.Width(v.w), s.Height(high))
}

func letters(size float32) s.Attr {
	return s.Of(s.FontSize(size), s.FixedLineHeight(size*1.5))
}

// word is a line of text.
func (p *surface) word(t func() string, c tone, to s.Alignment, place func() spot) ui.Element {
	return ui.Text(t).Style(component.TextStyle(theme.Text14), p.tint(c), s.SingleLine(true), s.TextAlign(to), s.Position(s.Absolute), s.Dynamic(func() s.Attr {
		v := place()
		return s.Of(v.attr(), letters(v.size))
	}))
}

// sided is a word that may begin with 红方, which is then marked: white on red
// in an upright page, in red letters in a wide one.
func (p *surface) sided(t func() string, c tone, to s.Alignment, place func() spot) ui.Element {
	split := func() (red, rest string, spaced bool) {
		if after, ok := strings.CutPrefix(t(), sideName(rules.Red)); ok {
			rest = strings.TrimSpace(after)
			return sideName(rules.Red), rest, rest != after
		}
		return "", t(), false
	}
	row := ui.Row().Label(t).Style(s.Position(s.Absolute), s.Align(s.Center), s.Justify(to), s.Dynamic(func() s.Attr { return place().attr() }))
	return row.Children(func() {
		size := func() s.Attr { return letters(place().size) }
		ui.Show(func() bool { red, _, _ := split(); return red != "" }, func() {
			ui.Text(func() string { red, _, _ := split(); return red }).AccessHidden(true).Style(component.TextStyle(theme.Text14), s.FontWeight(s.Semibold), s.NoShrink(true), s.SingleLine(true), s.Dynamic(func() s.Attr {
				k, z := p.skin(), place().size
				_, rest, spaced := split()
				if !p.wide() {
					gap := float32(0)
					if rest != "" {
						gap = z*0.45 - theme.ResearchTag
					}
					return s.Of(s.TextColor(k.OnRed), s.Background(k.Red), s.Radius(theme.ResearchTag), s.PaddingX(theme.ResearchTag),
						s.MarginRight(gap), s.FontSize(z), s.FixedLineHeight(z*1.4+2))
				}
				gap := float32(0)
				if spaced {
					gap = z * 0.3
				}
				return s.Of(s.TextColor(k.RedText), s.MarginRight(gap), size())
			}))
		})
		ui.Text(func() string { _, rest, _ := split(); return rest }).AccessHidden(true).
			Style(component.TextStyle(theme.Text14), p.tint(c), s.SingleLine(true), s.MinWidth(0), s.Dynamic(size))
	})
}

// keyFace is what a key is drawn in.
type keyFace struct {
	back, edge, ink s.Color
	radius          float32
}

func plainFace(k theme.ResearchColors) keyFace {
	return keyFace{k.Wash, k.Edge.Alpha(theme.ResearchKeyEdge), k.Text, theme.ResearchKeyRadius}
}

func mainFace(k theme.ResearchColors) keyFace {
	return keyFace{k.Primary, k.Primary, k.OnPrimary, theme.ResearchMain}
}

// lineFace and bareFace are keys of letters alone.
func lineFace(k theme.ResearchColors) keyFace { return keyFace{ink: k.Accent} }
func bareFace(k theme.ResearchColors) keyFace { return keyFace{ink: k.Text} }

// workKey is a key of a surface.
type workKey struct {
	label func() string  // what it is called
	shown func() string  // what is written on it when that is not label
	glyph func() *ui.SVG // before the label; nil for none
	alone bool           // the glyph has no label beside it
	after *ui.SVG        // a small one after the label
	face  func(theme.ResearchColors) keyFace
	size  func() float32 // of the letters; nil for the page's
	do    func()
}

func icons(glyph *ui.SVG) func() *ui.SVG { return func() *ui.SVG { return glyph } }

// fs is the size of the letters on a key and beside them.
func (p *surface) fs() float32 {
	if p.wide() {
		return 15
	}
	return clamp(p.l().w*0.037, 13, 16)
}

// key makes a key as large as its place, whose face leaves 2 over and under it.
func (p *surface) key(k workKey) ui.Element {
	look := func() keyFace { return k.face(p.skin().ResearchColors) }
	size := k.size
	if size == nil {
		size = p.fs
	}
	shown := k.shown
	if shown == nil {
		shown = k.label
	}
	return component.Pressable(k.do).Label(k.label).Style(s.MinWidth(0), s.Align(s.Stretch)).Children(func() {
		ui.Row().Style(component.Sink, s.Grow(1), s.MarginY(2), s.PaddingX(2), s.Align(s.Center), s.Justify(s.Center), s.Gap(theme.ResearchKeyGap),
			s.Disabled(s.Opacity(theme.ResearchOff)), s.Dynamic(func() s.Attr {
				v := look()
				if !v.back.IsSet() {
					return s.TextColor(v.ink)
				}
				return s.Of(s.Background(v.back), s.BorderWidth(1), s.BorderColor(v.edge), s.Radius(v.radius), s.TextColor(v.ink))
			})).Children(func() {
			if k.glyph != nil {
				d := float32(theme.ResearchIcon)
				if k.alone {
					d = theme.ResearchIconAlone
				}
				ui.Icon(k.glyph).Style(s.NoShrink(true), s.Size(s.Px(d), s.Px(d)))
			}
			if k.alone {
				return
			}
			// A long word of another language takes a second line.
			ui.Text(shown).AccessHidden(true).Style(component.TextStyle(theme.Text14), s.FontWeight(s.Semibold), s.MinWidth(0), s.MaxLines(2), s.TextAlign(s.Center), s.Dynamic(func() s.Attr {
				return s.Of(s.TextColor(look().ink), s.FontSize(size()), s.FixedLineHeight(size()*1.2))
			}))
			if k.after != nil {
				ui.Icon(k.after).Style(s.NoShrink(true), s.Size(s.Px(12), s.Px(12)), s.MarginLeft(-theme.ResearchKeyGap/2))
			}
		})
	})
}

func (p *surface) plain(label func() string, do func()) ui.Element {
	return p.key(workKey{label: label, face: plainFace, do: do})
}

func (p *surface) primary(label func() string, do func()) ui.Element {
	return p.key(workKey{label: label, face: mainFace, do: do})
}

// row is a row of keys, each with its share of the width.
func (p *surface) row(r func() ui.Rect, keys func()) {
	ui.Row().Style(at(r), s.Align(s.Stretch), s.Gap(theme.ResearchKeyGap)).Children(keys)
}

// share gives a key its part of the row's width.
func share(of float32) s.Attr { return s.Of(s.Grow(of), s.Basis(0), s.MinWidth(theme.ResearchKey)) }

// The places of an upright page: its head, its foot and the three rows of keys
// in that, or two under something higher.

func (l studyLayout) headRect() ui.Rect {
	return ui.Rect{X: (l.w - l.width) / 2, Y: l.headTop, W: l.width, H: l.head}
}

func (l studyLayout) footRect() ui.Rect {
	return ui.Rect{X: (l.w - l.width) / 2, Y: l.footTop, W: l.width, H: l.foot}
}

// footRow is the row i of the foot, the last ending where its rows do; extra is
// the room over them all.
func (l studyLayout) footRow(i int, extra float32) ui.Rect {
	f := l.footRect()
	high := (f.H - extra - 12) / 3
	return ui.Rect{X: f.X + 9, Y: f.Y + 6 + extra + float32(i)*high, W: f.W - 18, H: high}
}

// The places of a wide window, in the two columns: y is a part of their height.

func (l studyLayout) side() float32           { return theme.PanelWidth * l.unit }
func (l studyLayout) sideY(y float32) float32 { return l.panelTop + theme.PanelHeight*l.unit*y }
func (l studyLayout) sideRect(x float32) ui.Rect {
	return ui.Rect{X: x, Y: l.panelTop, W: l.side(), H: theme.PanelHeight * l.unit}
}

// sideRow is a row of keys of the left column.
func (l studyLayout) sideRow(y float32) ui.Rect {
	pad := l.side() * 0.066
	return ui.Rect{X: l.left + pad, Y: l.sideY(y), W: l.side() - 2*pad, H: clamp(52*l.unit, theme.ResearchKey, 62)}
}

// sideSize is the size of its notes, and titleSize that of a page's title.
func (l studyLayout) sideSize() float32 { return clamp(16*l.unit, 14, 19) }
func (l studyLayout) titleSize() float32 {
	if l.band == bandWide {
		return clamp(l.side()*0.08, 20, 26)
	}
	return clamp(l.w*0.046, 16, 20)
}

// in is a place of the layout as it is now.
func (p *surface) in(r func(l studyLayout) ui.Rect) func() ui.Rect {
	return func() ui.Rect { return r(p.l()) }
}

func (p *surface) foot(row int) func() ui.Rect {
	return p.in(func(l studyLayout) ui.Rect { return l.footRow(row, 0) })
}

func (p *surface) sideRow(y float32) func() ui.Rect {
	return p.in(func(l studyLayout) ui.Rect { return l.sideRow(y) })
}

// sideWord is a line in the middle of the left column.
func (p *surface) sideWord(y, less float32, c tone, t func() string) ui.Element {
	return p.word(t, c, s.Center, func() spot {
		l := p.l()
		r := l.sideRow(y)
		return spot{r.X, r.Y, r.W, l.sideSize() - less}
	})
}

func (p *surface) backKey() {
	p.key(workKey{label: func() string {
		if p.src.trying() {
			return locales.LeaveTrial()
		}
		return locales.Back()
	}, glyph: icons(exitIcon), alone: true, face: lineFace, do: p.src.back}).Style(at(func() ui.Rect {
		const d = theme.ResearchKey
		l := p.l()
		if l.band == bandWide {
			return ui.Rect{X: l.left + 6, Y: l.sideY(0.06) - d/2, W: d, H: d}
		}
		h := l.headRect()
		return ui.Rect{X: h.X + 4, Y: h.Y + (h.H-d)/2, W: d, H: d}
	}))
}

// head is the panel over the board of an upright page: the way back, the title
// and, under it, what line makes, whose place it gets.
func (p *surface) head(title func() string, line func(place func() spot)) {
	p.face(p.in(studyLayout.headRect))
	p.backKey()
	place := func(size func(studyLayout) float32, down float32) func() spot {
		return func() spot {
			const side = 62 // the keys at both ends
			l := p.l()
			h := l.headRect()
			return spot{h.X + side, h.Y + h.H*0.43 + down, h.W - 2*side, size(l)}
		}
	}
	p.word(title, toneText, s.Center, place(studyLayout.titleSize, 0)).Style(s.FontWeight(s.Semibold))
	line(place(func(studyLayout) float32 { return 12.5 }, 21))
}

// movesKey is 着法 at the right end of the head.
func (p *surface) movesKey() {
	p.key(workKey{label: locales.MovesKey, face: lineFace, do: p.toggleMoves}).Expanded(p.listing.Get).Style(at(p.in(func(l studyLayout) ui.Rect {
		h := l.headRect()
		return ui.Rect{X: h.X + h.W - 59, Y: h.Y + (h.H-theme.ResearchKey)/2, W: 53, H: theme.ResearchKey}
	})))
}

func (p *surface) toggleMoves() { p.listing.Set(!p.listing.Peek()) }

// column is the face, the title and the rule of a side column.
func (p *surface) column(x func(studyLayout) float32, title func() string, inset float32) {
	p.face(p.in(func(l studyLayout) ui.Rect { return l.sideRect(x(l)) }))
	p.word(title, toneText, s.Center, func() spot {
		l := p.l()
		z := l.titleSize()
		if inset > 0 {
			z = min(z, l.side()*0.072)
		}
		return spot{x(l) + inset, l.sideY(0.06) + z*0.33, l.side() - 2*inset, z}
	}).Style(s.FontWeight(s.Semibold))
	p.rule(func() (float32, float32, float32) {
		l := p.l()
		pad := l.side() * 0.066
		return x(l) + pad, l.sideY(0.12), l.side() - 2*pad
	})
}

func (p *surface) leftColumn(title func() string) {
	p.column(func(l studyLayout) float32 { return l.left }, title, 50)
	p.backKey()
}

// status is a large line of the left column, at y of it.
func (p *surface) status(t func() string, y float32) {
	p.sided(t, toneText, s.Center, func() spot {
		l := p.l()
		r := l.sideRow(y)
		return spot{r.X, r.Y, r.W, l.titleSize()}
	}).Style(s.FontWeight(s.Semibold))
}

func detailSize(l studyLayout) float32 { return clamp(l.side()*0.049, 12, 16) }

// detail is the line under the status of the left column.
func (p *surface) detail() spot {
	l := p.l()
	r := l.sideRow(0.255)
	return spot{r.X, r.Y, r.W, detailSize(l)}
}

// described is a line in two parts, the first of which gives way.
func (p *surface) described(place func() spot, first, rest func() string) {
	tail := func() string { return " · " + rest() }
	ui.Row().Label(func() string { return first() + tail() }).Style(s.Position(s.Absolute), s.Align(s.Center), s.Justify(s.Center), s.Dynamic(func() s.Attr { return place().attr() })).Children(func() {
		for i, t := range []func() string{first, tail} {
			ui.Text(t).AccessHidden(true).Style(component.TextStyle(theme.Text14), p.tint(toneSub), s.SingleLine(true), s.MinWidth(0), s.NoShrink(i > 0),
				s.Dynamic(func() s.Attr { return letters(place().size) }))
		}
	})
}

// noteBox is the box of the left column with a line over what it is about.
func (p *surface) noteBox(y float32, over, what func() string, size func(studyLayout) float32) {
	box := p.in(func(l studyLayout) ui.Rect {
		r := l.sideRow(y)
		r.H = l.sideRect(0).H * 0.15
		return r
	})
	paint(ui.Box().Label(func() string { return over() + " " + what() }).Style(at(box)), p.skin, func(pt *ui.Painter, r ui.Rect, k skin.Research) {
		pt.Fill(r, k.Wash, 9)
		pt.Border(r, k.Edge.Alpha(0.47), 1, 9)
	})
	p.sideWord(y+0.052, 1, toneSub, over).AccessHidden(true)
	p.word(what, toneText, s.Center, func() spot {
		l := p.l()
		r := l.sideRow(y + 0.116)
		return spot{r.X + 4, r.Y, r.W - 8, size(l)}
	}).AccessHidden(true).Style(s.FontWeight(s.Semibold))
}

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
	p.plain(locales.SandboxUndo, p.e.Core.SandboxUndo).Style(share(1)).Disabled(func() bool { return !p.e.Sandbox.Get().CanUndo })
	p.plain(locales.SandboxReset, p.e.Core.SandboxReset).Style(share(1)).Disabled(func() bool { return p.e.Sandbox.Get().Total == 0 })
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

// movesOver is the list of moves in the middle of an upright page. A press
// outside it closes it, as a second one on 着法 does.
func (p *surface) movesOver() {
	ui.Box().AccessHidden(true).Style(toScreenEdges(), s.Background(theme.Scrim)).OnClick(func() { p.listing.Set(false) })
	p.movesPanel(p.in(func(l studyLayout) ui.Rect {
		w, h := min(theme.ResearchList, l.w-32), min(theme.ResearchListHigh, l.h-50)
		return ui.Rect{X: (l.w - w) / 2, Y: (l.h - h) / 2, W: w, H: h}
	}), true)
}

// movesColumn is the list of moves in the right column of a wide window.
func (p *surface) movesColumn() {
	p.movesPanel(p.in(func(l studyLayout) ui.Rect { return l.sideRect(l.right) }), false)
}

// round is a row of the list: the numbers of Red's move and of Black's, 0 for
// none.
type round struct{ n, red, black int }

// rounds puts count moves in rows, the first by first: when that is Black,
// Red has none in the first row.
func rounds(count int, first rules.Color) []round {
	skip := 0
	if first == rules.Black && count > 0 {
		skip = 1
	}
	rows := make([]round, (count+skip+1)/2)
	for i := range rows {
		rows[i].n = i + 1
		if n := 2*i + 1 - skip; n > 0 {
			rows[i].red = n
		}
		if n := 2*i + 2 - skip; n <= count {
			rows[i].black = n
		}
	}
	return rows
}

// movesPanel is the moves of the game, or those tried, at r. The row of the
// move shown comes into view with each new move; between them the user scrolls
// as they like.
func (p *surface) movesPanel(r func() ui.Rect, over bool) {
	const head = theme.ResearchListTop + theme.ResearchListEnd
	title := func() string {
		if p.src.trying() {
			return locales.TrialMoves()
		}
		return locales.MovesTitle()
	}
	place := func(x, w, y, size float32) func() spot {
		return func() spot {
			v := r()
			if x < 0 {
				x := v.W + x - w
				return spot{v.X + x, v.Y + y, w, size}
			}
			return spot{v.X + x, v.Y + y, w, size}
		}
	}
	p.face(r).Label(title)
	p.word(title, toneText, s.Start, place(17, 150, 32, 16)).AccessHidden(true).Style(s.FontWeight(s.Semibold))
	if over {
		p.key(workKey{label: locales.MovesKey, face: lineFace, do: p.toggleMoves}).Expanded(p.listing.Get).Style(at(func() ui.Rect {
			v := r()
			return ui.Rect{X: v.X + v.W - 75, Y: v.Y + 4, W: 64, H: theme.ResearchKey}
		}))
	} else {
		p.word(func() string { return locales.GameLength(p.total()) }, toneSub, s.End, place(-18, 110, 32, 13))
	}
	p.rule(func() (float32, float32, float32) { v := r(); return v.X + 16, v.Y + 49, v.W - 32 })

	ui.Show(func() bool { return p.total() == 0 }, func() {
		p.word(locales.StudyNoMoves, toneSub, s.Center, func() spot { v := r(); return spot{v.X, v.Y + v.H/2, v.W, 15} })
	}, func() {
		// Red's column is the first, as in every record of moves.
		cell := func(i int) (x, w float32) {
			v := r()
			w = (v.W - 60) / 2
			return v.X + theme.ResearchRound + w*float32(i), w
		}
		p.word(locales.Round, toneSub, s.Center, func() spot { v := r(); return spot{v.X, v.Y + 74, 48, 12} })
		for i, c := range []rules.Color{rules.Red, rules.Black} {
			p.sided(func() string { return sideName(c) }, toneText, s.Center, func() spot { x, w := cell(i); return spot{x, r().Y + 74, w, 13} }).Style(s.FontWeight(s.Semibold))
		}
		high := func() float32 {
			if over {
				return theme.ResearchRow
			}
			return clamp((r().H-head)/12, theme.ResearchRow, theme.ResearchRowMost)
		}
		size := func() float32 {
			if over {
				return theme.Text14.Size
			}
			return clamp(r().W*0.055, 14, 18)
		}
		// Another height of a row makes the list anew.
		ui.For(func() []float32 { return []float32{high()} }, func(h float32) float32 { return h }, func(high float32) {
			p.moveRows(func() ui.Rect {
				v := r()
				return ui.Rect{X: v.X, Y: v.Y + theme.ResearchListTop, W: v.W, H: high * floor((v.H-head)/high)}
			}, high, size)
		})
	})
}

func floor(v float32) float32 { return float32(math.Floor(float64(v))) }

// moveRows is the list itself, of rows high, as many as r takes whole.
func (p *surface) moveRows(r func() ui.Rect, high float32, size func() float32) {
	type length struct {
		count int
		first rules.Color
	}
	now := ui.NewMemo(func() length { names, first := p.src.moves(); return length{len(names), first} })
	rows := ui.NewMemoFunc(func() []round { return rounds(now.Get().count, now.Get().first) }, nil)
	list := ui.List(rows.Get, func(r round) round { return r }, func(r round, _ ui.ListRow) {
		ui.Row().Style(s.Height(high), s.Align(s.Stretch), s.PaddingRight(15)).Children(func() {
			ui.Row().Style(s.NoShrink(true), s.Width(theme.ResearchRound+1), s.PaddingRight(2), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Text(func() string { return fmt.Sprint(r.n) }).Style(component.TextStyle(theme.Text12), s.FontSize(13), p.tint(toneSub))
			})
			for _, n := range []int{r.red, r.black} {
				ui.Row().Style(share(1), s.PaddingRight(3), s.PaddingY((high-theme.ResearchKey)/2), s.Align(s.Stretch)).Children(func() { p.cell(n, size) })
			}
		})
	}).RowHeight(high)
	list.Style(at(r))
	ui.Watch(func() int { // the row of the move shown, from 0
		n := p.src.at()
		if n > 0 && now.Get().first == rules.Black {
			n++
		}
		return (n+1)/2 - 1
	}, func(row, _ int) {
		if row < len(rows.Peek()) {
			before := int(ui.Untrack(r).H/high) / 2
			list.ScrollTo(max(0, row-before), s.Start) // whole rows from the top
		}
	})
}

// cell is the move n in the list, 0 for none; a press on it goes there.
func (p *surface) cell(n int, size func() float32) {
	if n == 0 {
		return
	}
	name := func() string {
		if names, _ := p.src.moves(); n <= len(names) {
			return names[n-1]
		}
		return ""
	}
	shown := func() bool { return p.src.at() == n }
	p.key(workKey{label: func() string {
		_, first := p.src.moves()
		return locales.StepBy(n, sideName(mover(first, n))) + " · " + name()
	}, shown: name, size: size, face: func(k theme.ResearchColors) keyFace {
		if shown() {
			return mainFace(k)
		}
		return bareFace(k)
	}, do: func() {
		p.listing.Set(false)
		p.src.seek(n)
	}}).AccessSelected(shown).Style(s.Grow(1))
}
