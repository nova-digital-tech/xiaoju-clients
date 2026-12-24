package page

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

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
