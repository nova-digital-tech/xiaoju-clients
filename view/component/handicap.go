package component

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// Handicap marks which squares of Red's half are given, indexed by square.
type Handicap [rules.Squares]bool

// Squares lists the squares marked, in order.
func (h Handicap) Squares() []rules.Square {
	var out []rules.Square
	for sq, on := range h {
		if on {
			out = append(out, rules.Square(sq))
		}
	}
	return out
}

// Count is how many squares are marked.
func (h Handicap) Count() int { return len(h.Squares()) }

// handicapRanks is how many ranks the half board has.
const handicapRanks = rules.Ranks / 2

var standard, _ = rules.ParseFEN(rules.StartFEN)

// givable reports whether the piece that starts on sq of Red's half can be
// given: any piece but the king (product doc §19).
func givable(sq rules.Square) bool {
	if !sq.Valid() || sq.Rank() >= handicapRanks {
		return false
	}
	p := standard.PieceAt(sq)
	return p.Kind != rules.NoKind && p.Kind != rules.King
}

// HandicapBoard is the giver's half of the standard start (让子半盘), its own
// back rank at the bottom, its pieces in colour. A piece of marked shows 让
// and stays in place. onTap gets the square of a givable piece tapped, named
// as on Red's half whatever colour shows (local.Config.Handicap). It shrinks
// where there is less room than its own width.
func HandicapBoard(colour func() rules.Color, marked func() Handicap, look func() *skin.Skin, onTap func(rules.Square)) ui.Element {
	const sides = theme.BoardSides * float32(theme.HandicapHalfPitch) / theme.BoardPitch
	const w, h = (rules.Files-1)*theme.HandicapHalfPitch + 2*sides, (handicapRanks-1)*theme.HandicapHalfPitch + 2*sides
	pitch := float32(theme.HandicapHalfPitch) // as last drawn, for the taps
	var (
		c     rules.Color
		marks Handicap
		b     = &boardView{names: names{}}
		hot   = rise{sq: board.NoSquare, old: board.NoSquare} // the givable piece under the mouse
		shape = ui.NewSignal(s.CursorDefault)
	)
	el := ui.Box().Label(locales.HandicapBoard).Style(s.Width(w), s.MaxWidth(s.Percent(100)), s.AspectRatio(float32(w)/h), s.NoShrink(true), s.AlignSelf(s.Center))
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		look := b.skin
		pitch = theme.HandicapHalfPitch * r.W / w
		k := pitch / theme.BoardPitch
		side := theme.BoardSides * k
		radius := theme.BoardRadius * k
		veil, badge, mark := theme.Paper, look.Azure, theme.Paper
		if china := look.Board.Porcelain; china != nil {
			drawPorcelain(p, r, k, look)
			veil, badge, mark = china.Veil, china.Badge, china.Mark
		} else {
			p.FillGradient(r, look.Board.Face, radius)
			p.Border(r, look.Board.Edge, theme.BoardEdge*k, radius)
		}
		line := func(x0, y0, x1, y1 float32) {
			p.Line(r.X+x0, r.Y+y0, r.X+x1, r.Y+y1, theme.BoardLineWidth, look.BoardLine)
		}
		d, right, bottom := pitch, side+(rules.Files-1)*pitch, side+(handicapRanks-1)*pitch
		for row := range handicapRanks {
			line(side, side+float32(row)*d, right, side+float32(row)*d)
		}
		for col := range rules.Files {
			line(side+float32(col)*d, side, side+float32(col)*d, bottom)
		}
		// The palace, on the three ranks at the bottom.
		p.StrokePolyline([][2]float32{{r.X + side + 3*d, r.Y + side + 2*d}, {r.X + side + 5*d, r.Y + bottom}}, theme.BoardLineWidth, look.BoardLine)
		p.StrokePolyline([][2]float32{{r.X + side + 5*d, r.Y + side + 2*d}, {r.X + side + 3*d, r.Y + bottom}}, theme.BoardLineWidth, look.BoardLine)

		hot.step(p)
		m := standOf(look, pitch) // the board's pieces
		z := m.r
		for i := range handicapRanks * rules.Files {
			sq := rules.Square(i)
			piece := standard.PieceAt(sq)
			if piece.Kind == rules.NoKind {
				continue
			}
			piece.Color = c
			x, y := r.X+side+float32(sq.File())*d, r.Y+side+float32(handicapRanks-1-sq.Rank())*d-m.depth/2
			if !p.ReduceMotion() {
				y -= theme.HoverPieceUp * k * hot.of(sq)
			}
			b.drawMan(p, z/theme.PieceRadius, m.letter, x, y, 0, true, board.Cell{Piece: piece})
			if !marks[sq] {
				continue
			}
			p.Fill(disc(x, y, z+1), veil.Alpha(theme.HandicapVeil), z+1)
			bx, by := x+z*theme.HandicapBadgeAt, y-z*theme.HandicapBadgeAt
			p.Fill(disc(bx, by, theme.HandicapBadge), badge, theme.HandicapBadge)
			ring(p, bx, by, theme.HandicapBadge-theme.HandicapBadgeEdge, theme.HandicapBadgeEdge, mark)
			l := ui.ShapeText(locales.HandicapMark(), TextStyle(theme.Text10), 0)
			p.Text(l, bx-l.Width/2, by-l.Height/2, mark)
		}
	})
	at := func(x, y float32) rules.Square {
		side := theme.BoardSides * pitch / theme.BoardPitch
		col := int(math.Round(float64((x - side) / pitch)))
		row := int(math.Round(float64((y - side) / pitch)))
		if col < 0 || col >= rules.Files || row < 0 || row >= handicapRanks {
			return board.NoSquare
		}
		if sq := rules.NewSquare(col, handicapRanks-1-row); givable(sq) {
			return sq
		}
		return board.NoSquare
	}
	// Under the mouse a piece that can be given rises (visual spec 3.6.2).
	aim := func(sq rules.Square) {
		if sq == hot.sq {
			return
		}
		hot.to(sq)
		shape.Set(map[bool]s.CursorShape{false: s.CursorDefault, true: s.CursorPointer}[sq.Valid()])
		el.Repaint()
	}
	active := ui.Current().WindowActive()
	el.Style(s.Cursor(shape))
	el.OnPointerMove(func(x, y float32) {
		if active.Peek() {
			aim(at(x, y))
		}
	})
	el.OnHover(func(in bool) {
		if !in {
			aim(board.NoSquare)
		}
	})
	el.OnPointer(func(ev ui.PointerEvent) {
		if ev.Pointer == ui.PointerTouch {
			aim(board.NoSquare)
		}
		if ev.Kind != ui.PointerRelease {
			return
		}
		if sq := at(ev.X, ev.Y); sq.Valid() {
			onTap(sq)
		}
	})
	ui.Effect(func() {
		b.skin, c, marks = look(), colour(), marked()
		el.Repaint()
	})
	return el
}
