package component

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// CapturedHeight is the height of the row of Captured in look.
func CapturedHeight(look *skin.Skin) float32 {
	if look.Grouped {
		return theme.CapturedGroups
	}
	return theme.CapturedPiece
}

// Captured draws in a row, in look, the pieces of cells, which one side has
// taken; label names the row, whose own label lists them. A Grouped skin
// has those of a kind together, closer when the row is short of room.
func Captured(label func() string, cells func() []board.Cell, look func() *skin.Skin) ui.Element {
	b := &boardView{names: names{}}
	var now []board.Cell
	row := ui.Box().Label(func() string {
		text := []rune(label())
		for _, c := range cells() {
			name := '暗' // a dark piece taken by the other side, never told what it was
			if c.Piece.Kind != rules.NoKind {
				name = pieceNames[c.Piece.Color][c.Piece.Kind-rules.King]
			}
			text = append(text, ' ', name)
		}
		return string(text)
	}).Style(s.Width(s.Fill), s.NoShrink(true), s.Dynamic(func() s.Attr { return s.Height(CapturedHeight(look())) })).Draw(func(p *ui.Painter, r ui.Rect) {
		if len(now) == 0 {
			return
		}
		d, y, at := float32(theme.CapturedPiece), r.Y+r.H/2, make([]float32, len(now))
		if b.skin.Grouped {
			d = theme.CapturedGroupPiece
			for i := 1; i < len(now); i++ {
				at[i] = at[i-1] + theme.CapturedOther
				if now[i].Piece.Kind == now[i-1].Piece.Kind {
					at[i] = at[i-1] + theme.CapturedSame
				}
			}
			last := at[len(at)-1]
			if room := r.W - 2*theme.CapturedInset; last > room {
				for i := range at {
					at[i] *= room / last
				}
			}
			for i := range at {
				at[i] += theme.CapturedInset
			}
		} else {
			for i := range at {
				at[i] = d/2 + float32(i)*(theme.CapturedPiece-theme.CapturedOverlap)
			}
		}
		for i, c := range now {
			// A dark piece is shown face up to the side that took it, which
			// alone is told what it was (product doc §6).
			c.Dark = c.Dark && c.Piece.Kind == rules.NoKind
			b.drawPiece(p, d/(2*theme.PieceRadius), r.X+at[i], y, 0, c)
		}
	})
	ui.Effect(func() {
		b.skin, now = look(), cells()
		if b.skin.Grouped {
			now = byKind(now)
		}
		row.Repaint()
	})
	return row
}

// byKind is cells with those of a kind together, from the rooks down to the
// pawns, and last the dark ones nobody told the user of.
func byKind(cells []board.Cell) []board.Cell {
	rank := func(c board.Cell) int {
		if i := slices.Index(trayKinds, c.Piece.Kind); i >= 0 {
			return i
		}
		return len(trayKinds)
	}
	out := slices.Clone(cells)
	slices.SortStableFunc(out, func(a, b board.Cell) int { return rank(a) - rank(b) })
	return out
}
