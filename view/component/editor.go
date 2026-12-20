package component

import (
	"math"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// Setup is the position the editor's board shows.
type Setup struct {
	Squares   [rules.Squares]rules.Piece
	Remaining [2][8]int      // by colour and kind: how many more can be placed
	Flipped   bool           // Black is at the bottom
	Marked    []rules.Square // the pieces to change before the game can start
}

// EditorActions are what the editor's board asks of the core.
type EditorActions struct {
	Place  func(rules.Piece, rules.Square)
	Move   func(from, to rules.Square)
	Remove func(rules.Square)
}

// trayKinds are the kinds in a tray, in the draft's order: 车马相仕炮兵.
var trayKinds = []rules.Kind{rules.Rook, rules.Knight, rules.Bishop, rules.Advisor, rules.Cannon, rules.Pawn}

var removeIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 22 22" fill="none" stroke="currentColor" stroke-width="1.55" stroke-linecap="round" stroke-linejoin="round"><path d="M4 6h14M8 6V3h6v3M6 7l1 12h8l1-12"/></svg>`))

// pick is what the user has picked by tapping: a piece of a tray, or the piece
// on a square.
type pick struct {
	tray rules.Piece  // a tray's, when its Kind is not NoKind
	sq   rules.Square // board.NoSquare for none
}

var nothing = pick{sq: board.NoSquare}

// EditorBoard is the board of the editor (P22) with the trays of red and black
// pieces below it, each piece with how many are left, grey when none is. A
// piece goes onto the board by dragging it, or by tapping it and then a
// point; it stays picked while some are left. A piece on the board moves the
// same way. While a piece of the board other than a king is picked or
// dragged, the removal area takes the trays' place. The marked pieces are
// ringed. data, look and coordinates read signals.
func EditorBoard(data func() Setup, look func() *skin.Skin, coordinates func() bool, act EditorActions) ui.Element {
	v := &editorView{
		data: data, act: act,
		picked: ui.NewSignal(nothing),
		lifted: ui.NewSignal(board.NoSquare),
		hot:    ui.NewSignal(false),
		draw:   &boardView{names: map[string]*ui.TextLayout{}},
	}
	// A pick goes when its piece does: the last of its kind placed, or the
	// board changed under it.
	ui.WatchFunc(data, func(d, _ Setup) {
		p := v.picked.Peek()
		if p.tray.Kind != rules.NoKind && d.Remaining[p.tray.Color][p.tray.Kind] == 0 || p.sq.Valid() && d.Squares[p.sq].Kind == rules.NoKind {
			v.picked.Set(nothing)
		}
	}, nil)
	return ui.Column().Style(s.Size(s.Fill, s.Fill)).Children(func() {
		v.board = ui.Box().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
			Board(v.boardData, look, coordinates, nil, nil, nil, nil)
		})
		ui.Box().Style(s.Height(2*theme.TrayRow), s.NoShrink(true)).Children(func() {
			ui.Column().Style(s.Position(s.Absolute), s.Insets(0)).Hidden(v.removing).Children(func() {
				for c := rules.Red; c <= rules.Black; c++ {
					v.tray(c, look)
				}
			})
			v.removal = ui.Row().Hidden(func() bool { return !v.removing() }).Label(v.removeText).
				Style(s.Position(s.Absolute), s.Insets(0), s.Align(s.Center), s.Justify(s.Center), s.Gap(theme.Space8),
					s.Radius(theme.RadiusMd), s.Background(theme.Paper),
					s.Dynamic(func() s.Attr {
						if v.hot.Get() {
							return s.Of(s.BorderWidth(2), s.BorderColor(theme.Danger))
						}
						return s.Of(s.BorderWidth(1), s.BorderColor(theme.Line))
					})).Children(func() {
				ink := s.Dynamic(func() s.Attr {
					if v.hot.Get() {
						return s.TextColor(theme.Danger)
					}
					return s.TextColor(theme.Ink)
				})
				ui.Icon(removeIcon).Style(s.Size(s.Px(theme.RemoveIcon), s.Px(theme.RemoveIcon)), ink)
				ui.Text(v.removeText).AccessHidden(true).Style(TextStyle(theme.Text14), s.FontWeight(s.Medium), ink)
			})
		})
		// One layer over it all takes every press, so that a piece dragged
		// from a tray can land on the board, and draws what is dragged.
		v.over = ui.Box().AccessHidden(true).Style(s.Position(s.Absolute), s.Insets(0)).Draw(v.drawOver).OnPointer(v.pointer)
		ui.Effect(func() {
			v.now, v.draw.skin = data(), look()
			v.over.Repaint()
		})
	})
}

type editorView struct {
	data func() Setup
	act  EditorActions
	now  Setup // data as last drawn

	board, removal, over ui.Element
	trays                [2][]ui.Element // by colour, in trayKinds' order

	picked *ui.Signal[pick]
	lifted *ui.Signal[rules.Square] // the square whose piece is dragged, NoSquare for none
	hot    *ui.Signal[bool]         // a dragged piece is over the removal area
	drag   *editorPress
	draw   *boardView // draws the dragged piece
}

// editorPress is the primary button or a finger held down.
type editorPress struct {
	// What it went down on: a tray's piece, a point with a piece or without,
	// the removal area, or nothing of these.
	tray    rules.Piece
	sq      rules.Square
	removal bool

	start, at ui.Point // in the window
	finger    bool     // a finger, which hides what it drags
	dragging  bool
}

// boardData is the editor's board as the board draws it: the picked piece
// selected, the dragged one gone from its square.
func (v *editorView) boardData() board.Snapshot {
	d := v.data()
	b := board.Snapshot{Selected: board.NoSquare, Flipped: d.Flipped}
	for i, p := range d.Squares {
		b.Squares[i].Piece = p
	}
	if l := v.lifted.Get(); l.Valid() {
		b.Squares[l] = board.Cell{}
	} else if p := v.picked.Get(); p.sq.Valid() {
		b.Selected = p.sq
	}
	return b
}

// removable reports whether the piece on sq may be removed: any but a king.
func (v *editorView) removable(sq rules.Square) bool {
	if !sq.Valid() {
		return false
	}
	k := v.data().Squares[sq].Kind
	return k != rules.NoKind && k != rules.King
}

// removing reports whether the removal area shows in the trays' place.
func (v *editorView) removing() bool {
	return v.removable(v.lifted.Get()) || v.removable(v.picked.Get().sq)
}

func (v *editorView) removeText() string {
	if v.lifted.Get().Valid() {
		return locales.RemoveDrop()
	}
	return locales.RemoveTap()
}

// tray is the row of the pieces of colour c that can be placed.
func (v *editorView) tray(c rules.Color, look func() *skin.Skin) {
	side := locales.SideRed
	if c == rules.Black {
		side = locales.SideBlack
	}
	ui.Row().Style(s.Height(theme.TrayRow), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		ui.Text(func() string { return string([]rune(side())[0]) }).AccessHidden(true).
			Style(s.Width(theme.TrayLabel), TextStyle(theme.Text14), s.TextColor(theme.InkMuted))
		for _, k := range trayKinds {
			p := rules.Piece{Kind: k, Color: c}
			left := func() int { return v.data().Remaining[c][k] }
			name := func() string { return side() + string(pieceNames[c][k-rules.King]) }
			draw := &boardView{names: map[string]*ui.TextLayout{}}
			var picked bool
			var n int
			slot := ui.Box().Label(func() string {
				if left() == 0 {
					return locales.TrayPieceGone(name())
				}
				return locales.TrayPiece(name(), left())
			}).Style(s.Size(s.Px(theme.TraySlot), s.Px(theme.TrayRow)), s.NoShrink(true),
				s.Dynamic(func() s.Attr {
					if left() == 0 {
						return s.Opacity(theme.TrayGone)
					}
					return s.Opacity(1)
				})).Draw(func(pt *ui.Painter, r ui.Rect) {
				x, y := r.X+r.W/2, r.Y+r.H/2
				draw.drawPiece(pt, theme.TrayPiece/(2*theme.PieceRadius), x, y, 0, board.Cell{Piece: p})
				if picked {
					ring(pt, x, y, theme.TrayPick, theme.TrayPickW, draw.skin.Marks.Selected)
				}
				if n == 0 {
					return
				}
				bx, by := x+theme.TrayPiece/2-1, y-theme.TrayPiece/2+2
				pt.Fill(disc(bx, by, theme.TrayCount/2), theme.Ink, theme.TrayCount/2)
				pt.Border(disc(bx, by, theme.TrayCount/2), theme.Paper, 1, theme.TrayCount/2)
				l := draw.name(strconv.Itoa(n), theme.TrayCount*2/3)
				pt.Text(l, bx-l.Width/2, by-l.Height/2, theme.Paper)
			})
			ui.Effect(func() {
				draw.skin, picked, n = look(), v.picked.Get().tray == p, left()
				slot.Repaint()
			})
			v.trays[c] = append(v.trays[c], slot)
		}
	})
}

// at is what lies at pt in the window: a point of the board, a tray's piece
// some of which are left, or the removal area.
func (v *editorView) at(pt ui.Point) (sq rules.Square, tray rules.Piece, removal bool) {
	sq = board.NoSquare
	if v.removing() {
		removal = v.removal.Bounds().Contains(pt)
	} else {
		for c, row := range v.trays {
			for i, el := range row {
				p := rules.Piece{Kind: trayKinds[i], Color: rules.Color(c)}
				if el.Bounds().Contains(pt) && v.data().Remaining[c][p.Kind] > 0 {
					tray = p
				}
			}
		}
	}
	g := fit(v.board.Bounds())
	if g.k > 0 && v.board.Bounds().Contains(pt) {
		col, row := g.place(pt.X, pt.Y)
		sq = board.FromView(int(math.Round(float64(col))), int(math.Round(float64(row))), v.data().Flipped)
	}
	return sq, tray, removal
}

func (v *editorView) pointer(ev ui.PointerEvent) {
	if ev.Button != 0 {
		return
	}
	pt := ev.Window
	if ev.Kind == ui.PointerPress {
		sq, tray, removal := v.at(pt)
		v.drag = &editorPress{tray: tray, sq: sq, removal: removal, start: pt, at: pt, finger: ev.Pointer == ui.PointerTouch}
		return
	}
	d := v.drag
	if d == nil {
		return
	}
	d.at = pt
	from := board.NoSquare // the piece pressed on the board
	if d.sq.Valid() && v.data().Squares[d.sq].Kind != rules.NoKind {
		from = d.sq
	}
	if ev.Kind == ui.PointerMove {
		if !d.dragging && math.Hypot(float64(pt.X-d.start.X), float64(pt.Y-d.start.Y)) > dragSlop && (d.tray.Kind != rules.NoKind || from.Valid()) {
			d.dragging = true
			v.picked.Set(nothing)
			v.lifted.Set(from)
		}
		if d.dragging {
			_, _, removal := v.at(pt)
			v.hot.Set(removal)
			v.over.Repaint()
		}
		return
	}

	v.drag = nil
	if d.dragging {
		sq, _, removal := v.at(pt) // before the removal area goes
		v.lifted.Set(board.NoSquare)
		v.hot.Set(false)
		v.over.Repaint()
		switch {
		case ev.Kind == ui.PointerCancel:
		case sq.Valid() && v.data().Squares[sq].Kind == rules.NoKind && d.tray.Kind != rules.NoKind:
			v.act.Place(d.tray, sq)
		case sq.Valid() && v.data().Squares[sq].Kind == rules.NoKind:
			v.act.Move(from, sq)
		case removal && v.removable(from):
			v.act.Remove(from)
		}
		return
	}
	if ev.Kind == ui.PointerCancel {
		return
	}
	p := v.picked.Peek()
	switch {
	case d.tray.Kind != rules.NoKind:
		if p.tray == d.tray {
			v.picked.Set(nothing) // tapped again
		} else {
			v.picked.Set(pick{tray: d.tray, sq: board.NoSquare})
		}
	case d.removal:
		if v.removable(p.sq) {
			v.act.Remove(p.sq)
		}
		v.picked.Set(nothing)
	case from.Valid():
		if p.sq == from {
			v.picked.Set(nothing)
		} else {
			v.picked.Set(pick{sq: from})
		}
	case d.sq.Valid() && p.tray.Kind != rules.NoKind:
		v.act.Place(p.tray, d.sq) // stays picked while some are left
	case d.sq.Valid() && p.sq.Valid():
		v.act.Move(p.sq, d.sq)
		v.picked.Set(nothing)
	default:
		v.picked.Set(nothing)
	}
}

// drawOver rings the pieces of the last failed start, and draws the piece
// dragged with a ring on the point it would land on.
func (v *editorView) drawOver(p *ui.Painter, _ ui.Rect) {
	g := fit(v.board.Bounds())
	if g.k <= 0 || v.draw.skin == nil {
		return
	}
	k, marks := g.k, v.draw.skin.Marks
	if k != v.draw.nameScale {
		v.draw.names, v.draw.nameScale = map[string]*ui.TextLayout{}, k
	}
	point := func(sq rules.Square) (x, y float32) {
		col, row := board.ToView(sq, v.now.Flipped)
		return g.point(float32(col), float32(row))
	}
	for _, sq := range v.now.Marked {
		x, y := point(sq)
		ring(p, x, y, theme.EditorError*k, theme.MarkCheckWidth*k, marks.Check)
	}
	d := v.drag
	if d == nil || !d.dragging {
		return
	}
	piece := d.tray
	if piece.Kind == rules.NoKind {
		piece = v.now.Squares[d.sq]
	}
	if sq, _, _ := v.at(d.at); sq.Valid() && (v.now.Squares[sq].Kind == rules.NoKind || sq == d.sq) {
		x, y := point(sq)
		ring(p, x, y, theme.MarkSelectRadius*k, theme.MarkSelectWidth*k, marks.Selected)
	}
	x, y := d.at.X, d.at.Y
	if d.finger {
		y -= theme.DragAbove * theme.BoardPitch * k
	}
	v.draw.drawPiece(p, k, x, y, theme.PieceLift*k, board.Cell{Piece: piece})
}
