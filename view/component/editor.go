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

// Setup is the position an Editor sets up.
type Setup struct {
	Squares   [rules.Squares]rules.Piece
	Remaining [2][8]int // by colour and kind: how many more can be placed
	Flipped   bool      // Black is at the bottom
}

// EditorActions are what an Editor asks of the core.
type EditorActions struct {
	Place  func(rules.Piece, rules.Square)
	Move   func(from, to rules.Square)
	Remove func(rules.Square)
}

// trayKinds are the kinds in a tray, in the draft's order: 车马相仕炮兵.
var trayKinds = []rules.Kind{rules.Rook, rules.Knight, rules.Bishop, rules.Advisor, rules.Cannon, rules.Pawn}

var removeIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 22" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M1 4h18M7 4V1h6v3M3 5l1 15h12l1-15M8 8v8m4-8v8"/></svg>`))

// pick is what the user has picked by tapping: a piece of a tray, or the piece
// on a square.
type pick struct {
	tray rules.Piece  // a tray's, when its Kind is not NoKind
	sq   rules.Square // board.NoSquare for none
}

var nothing = pick{sq: board.NoSquare}

// Editor sets up a position (P22) on a Board of the page, which shows Shown.
// Three parts go with it: Cover over that board, the pieces' Tray wherever the
// page has room for it, and Carried over both. A piece goes onto the board by
// dragging it, or by tapping it and then a point; it stays picked while some
// are left. A piece on the board moves the same way. While a piece of the
// board other than a king is picked or dragged, the removal area takes the
// tray's place.
type Editor struct {
	data func() Setup
	look func() *skin.Skin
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

// NewEditor makes an Editor of the position data. data and look read signals.
func NewEditor(data func() Setup, look func() *skin.Skin, act EditorActions) *Editor {
	v := &Editor{
		data: data, look: look, act: act,
		picked: ui.NewSignal(nothing),
		lifted: ui.NewSignal(board.NoSquare),
		hot:    ui.NewSignal(false),
		draw:   &boardView{names: names{}},
	}
	// A pick goes when its piece does: the last of its kind placed, or the
	// board changed under it.
	ui.WatchFunc(data, func(d, _ Setup) {
		p := v.picked.Peek()
		if p.tray.Kind != rules.NoKind && d.Remaining[p.tray.Color][p.tray.Kind] == 0 || p.sq.Valid() && d.Squares[p.sq].Kind == rules.NoKind {
			v.picked.Set(nothing)
		}
	}, nil)
	return v
}

// Shown is b as the board draws it: the piece picked selected, the one dragged
// gone from its square.
func (v *Editor) Shown(b board.Snapshot) board.Snapshot {
	if l := v.lifted.Get(); l.Valid() {
		b.Squares[l] = board.Cell{}
	} else if p := v.picked.Get(); p.sq.Valid() {
		b.Selected = p.sq
	}
	return b
}

// Drop lets go of what is picked or dragged.
func (v *Editor) Drop() {
	v.drag = nil
	v.picked.Set(nothing)
	v.lifted.Set(board.NoSquare)
	v.hot.Set(false)
}

// Cover takes the presses of the board under it, whose bounds it has, while
// the position is set up.
func (v *Editor) Cover() {
	v.board = ui.Box().AccessHidden(true).Style(s.Position(s.Absolute), s.Insets(0)).OnPointer(v.pointer)
	ui.OnCleanup(v.Drop)
}

// Carried draws the piece dragged, over all of its parent and taking no
// input. The parent holds the board and the tray.
func (v *Editor) Carried() {
	v.over = ui.Box().AccessHidden(true).IgnoreInput(true).Style(s.Position(s.Absolute), s.Insets(0)).Draw(v.drawOver)
	ui.Effect(func() {
		v.now, v.draw.skin = v.data(), v.look()
		v.over.Repaint()
	})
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

// removable reports whether the piece on sq may be removed: any but a king.
func (v *Editor) removable(sq rules.Square) bool {
	if !sq.Valid() {
		return false
	}
	k := v.data().Squares[sq].Kind
	return k != rules.NoKind && k != rules.King
}

// removing reports whether the removal area shows in the tray's place.
func (v *Editor) removing() bool {
	return v.removable(v.lifted.Get()) || v.removable(v.picked.Get().sq)
}

func (v *Editor) removeText() string {
	if v.lifted.Get().Valid() {
		return locales.RemoveDrop()
	}
	return locales.RemoveTap()
}

// Tray is the box of the pieces that can be placed, as large as its parent:
// a row for each side, or in the side panel of a wide window two of three.
// Each piece has how many are left, and is grey when none is.
func (v *Editor) Tray(wide bool) {
	face := func(el ui.Element) ui.Element {
		return el.Style(s.Position(s.Absolute), s.Insets(0), s.Radius(theme.TrayRadius), s.Dynamic(func() s.Attr { return s.Background(v.look().StudyTray) }))
	}
	v.trays = [2][]ui.Element{}
	// The box takes the presses: a gesture that begins in it goes on over the
	// board, even once the removal area took the trays' place.
	box := ui.Box().Style(s.Size(s.Fill, s.Fill)).OnPointer(v.pointer)
	box.Children(func() {
		tray := face(ui.Column()).Hidden(v.removing)
		edge := s.Dynamic(func() s.Attr { return s.BorderColor(v.look().StudyTrayEdge) })
		tray.Style(s.BorderWidth(1), edge, s.Justify(s.SpaceEvenly), s.PaddingY(theme.TrayPad)).Children(func() {
			ui.Box().AccessHidden(true).Style(s.Position(s.Absolute), s.Insets(theme.TrayInset), s.Radius(theme.TrayRadius-3), s.BorderWidth(1),
				s.Dynamic(func() s.Attr { return s.BorderColor(v.look().StudyTrayLine) }))
			for c := rules.Red; c <= rules.Black; c++ {
				v.side(c, wide)
			}
		})
		v.removal = face(ui.Column()).Hidden(func() bool { return !v.removing() }).Label(v.removeText)
		ink := func() s.Color {
			if v.hot.Get() {
				return v.look().Replay.Red
			}
			return v.look().Replay.Text
		}
		v.removal.Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(theme.Space8), s.Dynamic(func() s.Attr {
			if v.hot.Get() {
				return s.Of(s.BorderWidth(2), s.BorderColor(ink()))
			}
			return s.Of(s.BorderWidth(1), s.BorderColor(ink()))
		})).Children(func() {
			tint := s.Dynamic(func() s.Attr { return s.TextColor(ink()) })
			ui.Icon(removeIcon).Style(s.Size(s.Px(theme.RemoveIcon), s.Px(theme.RemoveIcon)), tint)
			ui.Text(v.removeText).AccessHidden(true).Style(TextStyle(theme.Text14), s.FontWeight(s.Semibold), tint)
		})
	})
}

// side is the pieces of colour c that can be placed.
func (v *Editor) side(c rules.Color, wide bool) {
	side := locales.SideRed
	if c == rules.Black {
		side = locales.SideBlack
	}
	label := func(name func() string, look ...s.Attr) {
		ui.Text(name).AccessHidden(true).Style(TextStyle(theme.Text14), s.FontWeight(s.Semibold), s.TextAlign(s.Center), s.SingleLine(true), s.Dynamic(func() s.Attr {
			if c == rules.Red {
				return s.TextColor(v.look().Replay.Red)
			}
			return s.TextColor(v.look().Replay.Text)
		})).Style(look...)
	}
	if wide {
		ui.Column().Style(s.NoShrink(true)).Children(func() {
			label(side)
			for i := 0; i < len(trayKinds); i += 3 {
				ui.Row().Style(s.Height(theme.TrayRowWide), s.PaddingX(theme.TrayPad)).Children(func() { v.pieces(c, side, trayKinds[i:i+3], true) })
			}
		})
		return
	}
	ui.Row().Style(s.NoShrink(true), s.Height(theme.TrayRow), s.Align(s.Center), s.PaddingRight(theme.TrayPad/2)).Children(func() {
		label(func() string { return string([]rune(side())[0]) }, s.NoShrink(true), s.Width(theme.TrayLabel))
		v.pieces(c, side, trayKinds, false)
	})
}

func (v *Editor) pieces(c rules.Color, side func() string, kinds []rules.Kind, wide bool) {
	across, count, digits := float32(theme.TrayPiece), float32(theme.TrayCount), theme.Text10.Size
	if wide {
		across, count, digits = theme.TrayPieceWide, theme.TrayCountWide, theme.Text12.Size
	}
	for _, k := range kinds {
		p := rules.Piece{Kind: k, Color: c}
		left := func() int { return v.data().Remaining[c][k] }
		name := func() string { return side() + string(pieceNames[c][k-rules.King]) }
		draw := &boardView{names: names{}}
		var picked bool
		var n int
		slot := ui.Box().Label(func() string {
			if left() == 0 {
				return locales.TrayPieceGone(name())
			}
			return locales.TrayPiece(name(), left())
		}).Style(s.Grow(1), s.Basis(0), s.Height(s.Fill), s.Dynamic(func() s.Attr {
			if left() == 0 {
				return s.Opacity(theme.TrayGone)
			}
			return s.Opacity(1)
		})).Draw(func(pt *ui.Painter, r ui.Rect) {
			x, y := r.X+r.W/2, r.Y+r.H/2
			draw.drawPiece(pt, across/(2*theme.PieceRadius), x, y, 0, board.Cell{Piece: p})
			if picked {
				ring(pt, x, y, across/2+theme.TrayPick, theme.TrayPickW, draw.skin.Replay.Accent)
			}
			if n == 0 {
				return
			}
			bx, by := x+across*0.42, y-across*0.4
			pt.Fill(disc(bx, by, count/2), theme.Ink, count/2)
			pt.Border(disc(bx, by, count/2), theme.Paper, 1, count/2)
			l := draw.name(strconv.Itoa(n), digits)
			pt.Text(l, bx-l.Width/2, by-l.Height/2, theme.Paper)
		})
		ui.Effect(func() {
			draw.skin, picked, n = v.look(), v.picked.Get().tray == p, left()
			slot.Repaint()
		})
		v.trays[c] = append(v.trays[c], slot)
	}
}

// at is what lies at pt in the window: a point of the board, a tray's piece
// some of which are left, or the removal area.
func (v *Editor) at(pt ui.Point) (sq rules.Square, tray rules.Piece, removal bool) {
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
	g := fit(v.draw.skin, v.board.Bounds())
	if g.k > 0 && v.board.Bounds().Contains(pt) {
		col, row := g.place(pt.X, pt.Y)
		sq = board.FromView(int(math.Round(float64(col))), int(math.Round(float64(row))), v.data().Flipped)
	}
	return sq, tray, removal
}

func (v *Editor) pointer(ev ui.PointerEvent) {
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

// drawOver draws the piece dragged, with a ring on the point it would land on.
func (v *Editor) drawOver(p *ui.Painter, _ ui.Rect) {
	if v.draw.skin == nil {
		return
	}
	g := fit(v.draw.skin, v.board.Bounds())
	if g.k <= 0 {
		return
	}
	k, marks := g.k, v.draw.skin.Marks
	if k != v.draw.nameScale {
		v.draw.names, v.draw.nameScale = names{}, k
	}
	point := func(sq rules.Square) (x, y float32) {
		col, row := board.ToView(sq, v.now.Flipped)
		return g.point(float32(col), float32(row))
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
