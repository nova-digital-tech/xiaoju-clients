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

// handicapRanks is how many ranks the board shows: the giver's own four, from
// the soldiers down to the back rank. The rank over them is empty and is cut
// off; the squares keep the names they have on the whole board.
const handicapRanks = 4

// HandicapWidth is the board's designed width: 9.2 pitches of 34.
const HandicapWidth = theme.HandicapWide * theme.HandicapPitch

// handGrid is the board's geometry at one width. The drawing and the cells,
// which take the taps, the mouse and the screen reader, both read it, so
// they agree.
type handGrid struct{ pitch float32 }

func handGridOf(width float32) handGrid { return handGrid{width / theme.HandicapWide} }

// point is the middle of sq, from the board's upper left corner.
func (g handGrid) point(sq rules.Square) (x, y float32) {
	return (theme.HandicapMargin + float32(sq.File())) * g.pitch, (theme.HandicapMargin + float32(handicapRanks-1-sq.Rank())) * g.pitch
}

// HandicapPoint is where the middle of sq is on a handicap board width wide,
// from its upper left corner.
func HandicapPoint(width float32, sq rules.Square) (x, y float32) {
	return handGridOf(width).point(sq)
}

// HandicapSquares lists the squares that can be given, in reading order:
// the soldiers from the left, the cannons, then the back rank.
func HandicapSquares() []rules.Square {
	var out []rules.Square
	for rank := handicapRanks - 1; rank >= 0; rank-- {
		for file := range rules.Files {
			if sq := rules.NewSquare(file, rank); givable(sq) {
				out = append(out, sq)
			}
		}
	}
	return out
}

// HandicapName is what a screen reader calls the piece on sq of a board
// showing c's pieces: where it is as the board shows it, then the piece
// (visual spec, 四行让子盘). Left and right are the giver's own; the
// soldiers count from the outside in.
func HandicapName(c rules.Color, sq rules.Square) string {
	kind := standard.PieceAt(sq).Kind
	where := locales.HandLeft
	switch mid := rules.Files / 2; {
	case kind == rules.Pawn:
		where = [...]func() string{locales.HandLeftOuter, locales.HandLeftInner, locales.HandMiddle, locales.HandRightInner, locales.HandRightOuter}[sq.File()/2]
	case sq.File() > mid:
		where = locales.HandRight
	}
	return locales.HandicapPiece(where(), manName(c, kind))
}

// manName is a piece's name in the language, for a screen reader.
func manName(c rules.Color, kind rules.Kind) string {
	red := c == rules.Red
	switch kind {
	case rules.Rook:
		return locales.ManRook()
	case rules.Knight:
		return locales.ManHorse()
	case rules.Cannon:
		return locales.ManCannon()
	case rules.Bishop:
		if red {
			return locales.ManElephantRed()
		}
		return locales.ManElephantBlack()
	case rules.Advisor:
		if red {
			return locales.ManAdvisorRed()
		}
		return locales.ManAdvisorBlack()
	case rules.Pawn:
		if red {
			return locales.ManSoldierRed()
		}
		return locales.ManSoldierBlack()
	}
	return ""
}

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

// HandicapBoard is the four ranks of the standard start that hold the giver's
// pieces (四行让子盘, plan A), the back rank at the bottom, the pieces in
// colour's. A piece of marked stays in place under a veil, 让 at its upper
// right. onTap gets the square of a givable piece tapped, named as on Red's
// half whatever colour shows (local.Config.Handicap). The board is 9.2
// pitches wide and 4.3 high and shrinks where there is less room than its
// own width. Each piece that can be given is a cell of its own for the
// keyboard and the screen reader; the king and the empty points are not.
func HandicapBoard(colour func() rules.Color, marked func() Handicap, look func() *skin.Skin, onTap func(rules.Square)) ui.Element {
	var (
		c     rules.Color
		marks Handicap
		b     = &boardView{names: names{}}
		hot   = rise{sq: board.NoSquare, old: board.NoSquare} // the givable piece under the mouse
	)
	el := ui.Box().Label(locales.HandicapBoard).Role(ui.RoleGroup).Style(s.Width(HandicapWidth), s.MaxWidth(s.Percent(100)),
		s.AspectRatio(float32(theme.HandicapWide)/theme.HandicapHigh), s.NoShrink(true), s.AlignSelf(s.Center))
	var focus rules.Square = board.NoSquare // the cell the keyboard is on
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		look := b.skin
		g := handGridOf(r.W)
		p.Fill(r, look.RoomHandBoard, theme.HandicapRadius)
		p.Border(r, look.RoomHandBoardBorder, theme.HandicapEdge, theme.HandicapRadius)
		at := func(file, rank int) [2]float32 {
			x, y := g.point(rules.NewSquare(file, rank))
			return [2]float32{r.X + x, r.Y + y}
		}
		nan := [2]float32{float32(math.NaN()), float32(math.NaN())}
		lines := make([][2]float32, 0, 3*(rules.Files+handicapRanks+2))
		for rank := range handicapRanks {
			lines = append(lines, at(0, rank), at(rules.Files-1, rank), nan)
		}
		for file := range rules.Files {
			lines = append(lines, at(file, handicapRanks-1), at(file, 0), nan)
		}
		// The palace, on the three ranks at the bottom.
		lines = append(lines, at(3, 2), at(5, 0), nan, at(5, 2), at(3, 0))
		p.StrokePolyline(lines, theme.RuleWidth, look.RoomHandLine)
		if focus.Valid() {
			x, y := g.point(focus)
			p.Fill(ui.Rect{X: r.X + x - g.pitch/2, Y: r.Y + y - g.pitch/2, W: g.pitch, H: g.pitch}, theme.MarkFocus, 0)
		}

		hot.step(p)
		m := standOf(look, g.pitch) // the board's pieces
		z := m.r
		for i := range handicapRanks * rules.Files {
			sq := rules.Square(i)
			piece := standard.PieceAt(sq)
			if piece.Kind == rules.NoKind {
				continue
			}
			piece.Color = c
			x, y := g.point(sq)
			x, y = r.X+x, r.Y+y
			p.Fill(disc(x+theme.HandicapShadowRight, y+m.depth*theme.HandicapShadowDown, z), theme.RoomHandShadow, z)
			y -= m.depth / 2
			if !p.ReduceMotion() {
				y -= theme.HandicapRise * hot.of(sq)
			}
			b.drawMan(p, z/theme.PieceRadius, m.letter, x, y, 0, false, board.Cell{Piece: piece})
			if !marks[sq] {
				continue
			}
			p.Fill(disc(x, y, z), theme.RoomHandVeil, z)
			badge := theme.HandicapBadge * g.pitch
			bx, by := x+z*theme.HandicapBadgeAt, y-z*theme.HandicapBadgeAt
			p.Fill(disc(bx, by, badge), look.RoomHandBadge, badge)
			ring(p, bx, by, badge-theme.HandicapBadgeEdge/2, theme.HandicapBadgeEdge, theme.Paper)
			l := b.markText(theme.HandicapBadgeText * g.pitch)
			p.Text(l, bx-l.Width/2, by-l.Height/2, theme.Paper)
		}
	})
	// Under the mouse a piece that can be given rises (visual spec 3.6.2);
	// the cell that takes the press stays where it is.
	aim := func(sq rules.Square) {
		if sq == hot.sq {
			return
		}
		hot.to(sq)
		el.Repaint()
	}
	active := ui.Current().WindowActive()
	el.Children(func() {
		for _, sq := range HandicapSquares() {
			cell := ui.ButtonBase().DimDisabled(false).FocusRing(false).Role(ui.RoleCheckBox).OnKey(onePress).
				Checked(func() bool { return marked()[sq] }).
				Label(func() string {
					state := locales.HandicapCan
					if marked()[sq] {
						state = locales.HandicapGiven
					}
					return locales.HandicapCell(HandicapName(colour(), sq), state())
				}).
				OnClick(func() { onTap(sq) })
			x, y := handGridOf(100).point(sq) // in hundredths of the width
			const high = 100 * theme.HandicapHigh / theme.HandicapWide
			cell.Style(Hand, s.Position(s.Absolute), s.Left(s.Percent(x-50/theme.HandicapWide)), s.Top(s.Percent((y-50/theme.HandicapWide)/high*100)),
				s.Width(s.Percent(100/theme.HandicapWide)), s.Height(s.Percent(100/theme.HandicapHigh)))
			cell.OnHover(func(in bool) {
				switch {
				case in && active.Peek():
					aim(sq)
				case !in && hot.sq == sq:
					aim(board.NoSquare)
				}
			})
			cell.OnFocus(func(in bool) {
				switch {
				case in && cell.FocusVisible():
					focus = sq
				case focus == sq:
					focus = board.NoSquare
				default:
					return
				}
				el.Repaint()
			})
		}
	})
	ui.Effect(func() {
		b.skin, c, marks = look(), colour(), marked()
		el.Repaint()
	})
	return el
}

// markText is 让 at one size, shaped once.
func (b *boardView) markText(size float32) *ui.TextLayout {
	key := nameKey{locales.HandicapMark(), size}
	l := b.names[key]
	if l == nil {
		l = ui.ShapeText(key.text, s.Of(TextStyle(theme.Text10), s.FontSize(size), s.FixedLineHeight(size*1.2), s.FontWeight(s.Semibold)), 0)
		b.names[key] = l
	}
	return l
}
