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

// Givable reports whether the piece that starts on sq of Red's half can be
// given: any piece but the king (product doc §19).
func Givable(sq rules.Square) bool {
	if !sq.Valid() || sq.Rank() >= handicapRanks {
		return false
	}
	p := standard.PieceAt(sq)
	return p.Kind != rules.NoKind && p.Kind != rules.King
}

// HandicapBoard is the giver's half of the standard start (让子半盘), its own
// back rank at the bottom, its pieces in colour. A piece of marked shows 让
// and stays in place. onTap gets the square of a givable piece tapped, named
// as on Red's half whatever colour shows (local.Config.Handicap).
func HandicapBoard(colour func() rules.Color, marked func() Handicap, look func() *skin.Skin, onTap func(rules.Square)) ui.Element {
	const k = float32(theme.HandicapHalfPitch) / theme.BoardPitch
	const side = theme.BoardSides * k
	const w, h = (rules.Files-1)*theme.HandicapHalfPitch + 2*side, (handicapRanks-1)*theme.HandicapHalfPitch + 2*side
	var (
		c     rules.Color
		marks Handicap
		b     = &boardView{names: names{}}
	)
	at := func(sq rules.Square) (x, y float32) {
		return side + float32(sq.File())*theme.HandicapHalfPitch, side + float32(handicapRanks-1-sq.Rank())*theme.HandicapHalfPitch
	}
	el := ui.Box().Label(locales.HandicapBoard).Style(s.Size(s.Px(w), s.Px(h)), s.NoShrink(true), s.AlignSelf(s.Center))
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		look := b.skin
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
		const d, right, bottom = theme.HandicapHalfPitch, side + (rules.Files-1)*theme.HandicapHalfPitch, side + (handicapRanks-1)*theme.HandicapHalfPitch
		for row := range handicapRanks {
			line(side, side+float32(row)*d, right, side+float32(row)*d)
		}
		for col := range rules.Files {
			line(side+float32(col)*d, side, side+float32(col)*d, bottom)
		}
		// The palace, on the three ranks at the bottom.
		p.StrokePolyline([][2]float32{{r.X + side + 3*d, r.Y + side + 2*d}, {r.X + side + 5*d, r.Y + bottom}}, theme.BoardLineWidth, look.BoardLine)
		p.StrokePolyline([][2]float32{{r.X + side + 5*d, r.Y + side + 2*d}, {r.X + side + 3*d, r.Y + bottom}}, theme.BoardLineWidth, look.BoardLine)

		z := theme.PieceRadius * k
		for i := range handicapRanks * rules.Files {
			sq := rules.Square(i)
			piece := standard.PieceAt(sq)
			if piece.Kind == rules.NoKind {
				continue
			}
			piece.Color = c
			x, y := at(sq)
			x, y = r.X+x, r.Y+y
			b.drawPiece(p, k, x, y, 0, board.Cell{Piece: piece})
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
	el.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind != ui.PointerRelease {
			return
		}
		col := int(math.Round(float64((ev.X - side) / theme.HandicapHalfPitch)))
		row := int(math.Round(float64((ev.Y - side) / theme.HandicapHalfPitch)))
		if col < 0 || col >= rules.Files || row < 0 || row >= handicapRanks {
			return
		}
		if sq := rules.NewSquare(col, handicapRanks-1-row); Givable(sq) {
			onTap(sq)
		}
	})
	ui.Effect(func() {
		b.skin, c, marks = look(), colour(), marked()
		el.Repaint()
	})
	return el
}
