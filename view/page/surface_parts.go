package page

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// tone picks one of the skin's colours of a surface.
type tone func(theme.ResearchColors) s.Color

func toneText(k theme.ResearchColors) s.Color { return k.Text }

func toneSub(k theme.ResearchColors) s.Color { return k.Sub }

func toneAccent(k theme.ResearchColors) s.Color { return k.Accent }

func (p *surface) tint(c tone) s.Attr {
	return s.Dynamic(func() s.Attr { return s.TextColor(c(p.skin().ResearchColors)) })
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
	risk  bool           // it ends or destroys: the skin's red face, whatever face gives but its radius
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
	look := func() keyFace {
		v := k.face(p.skin().ResearchColors)
		if k.risk {
			v.ink = theme.GameRiskText
		}
		return v
	}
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
			radius := s.Dynamic(func() s.Attr { return s.Radius(look().radius) })
			switch {
			case k.risk:
				component.RiskLit(p.e.keys, radius)
			case ui.Untrack(look).back.IsSet(): // which keys have a face does not change
				component.KeyLit(radius)
			default:
				component.IconLit()
			}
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

func (l studyLayout) side() float32 { return theme.PanelWidth * l.unit }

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
