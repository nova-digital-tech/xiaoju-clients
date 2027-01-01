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

// pick is what the user has picked by tapping: a piece of a tray, or the piece
// on a square.
type pick struct {
	tray rules.Piece  // a tray's, when its Kind is not NoKind
	sq   rules.Square // board.NoSquare for none
}

var nothing = pick{sq: board.NoSquare}

// Editor sets up a position (P22) on a Board of the page, which shows Shown.
// Three parts go with it: Cover over that board, a Tray of each side's pieces
// wherever the page has room for it, and Carried over them all. A piece goes
// onto the board by dragging it, or by tapping it and then a point; it stays
// picked while some are left. A piece on the board moves the same way, and
// leaves it when dragged back to the trays or, once picked, by Remove; a king
// stays.
type Editor struct {
	data func() Setup
	look func() *skin.Skin
	act  EditorActions
	now  Setup // data as last drawn

	board, over ui.Element
	trays       [2]ui.Element // by colour
	across      [2]int        // how many of its pieces are side by side

	picked *ui.Signal[pick]
	lifted *ui.Signal[rules.Square] // the square whose piece is dragged, NoSquare for none
	drag   *editorPress
	draw   *boardView // draws the dragged piece

	// Under the mouse (visual spec 3.6.2): a tray's piece that is left, a
	// piece of the board, or an empty point while something is picked.
	hot   *ui.Signal[pick]
	rise  rise // the piece of the board the mouse lifts
	shape *ui.Signal[s.CursorShape]
}

// NewEditor makes an Editor of the position data. data and look read signals.
func NewEditor(data func() Setup, look func() *skin.Skin, act EditorActions) *Editor {
	v := &Editor{
		data: data, look: look, act: act,
		picked: ui.NewSignal(nothing),
		lifted: ui.NewSignal(board.NoSquare),
		draw:   &boardView{names: names{}},
		hot:    ui.NewSignal(nothing),
		rise:   rise{sq: board.NoSquare, old: board.NoSquare},
		shape:  ui.NewSignal(s.CursorDefault),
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
}

// Cover takes the presses of the board under it, whose bounds it has, while
// the position is set up.
func (v *Editor) Cover() {
	v.board = ui.Box().AccessHidden(true).FocusRing(false).Style(s.Position(s.Absolute), s.Insets(0)).OnPointer(v.pointer)
	v.listen(v.board)
	ui.OnCleanup(v.Drop)
}

// listen has el tell what the mouse is over while no button is down.
func (v *Editor) listen(el ui.Element) {
	active := ui.Current().WindowActive()
	el.Style(s.Cursor(v.shape))
	el.OnPointerMove(func(x, y float32) {
		if !active.Peek() {
			return
		}
		r := el.Bounds()
		v.point(ui.Point{X: r.X + x, Y: r.Y + y})
	})
	el.OnHover(func(in bool) {
		if !in {
			v.aim(nothing)
		}
	})
	ui.Effect(func() {
		if !active.Get() {
			v.aim(nothing)
		}
	})
}

// point takes what answers the mouse at pt in the window: a tray's piece that
// is left, a piece of the board, and with something picked an empty point.
func (v *Editor) point(pt ui.Point) {
	sq, tray, _ := v.at(pt)
	h := nothing
	switch {
	case tray.Kind != rules.NoKind:
		h.tray = tray
	case !sq.Valid():
	case v.data().Squares[sq].Kind != rules.NoKind:
		h.sq = sq
	default:
		if p := v.picked.Peek(); p.sq.Valid() || p.tray.Kind != rules.NoKind {
			h.sq = sq
		}
	}
	v.aim(h)
}

func (v *Editor) aim(h pick) {
	if h == v.hot.Peek() {
		return
	}
	v.hot.Set(h)
	shape := s.CursorDefault
	if h != nothing {
		shape = s.CursorPointer
	}
	v.shape.Set(shape)
	if v.over.Valid() {
		v.over.Repaint()
	}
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
	// or neither.
	tray rules.Piece
	sq   rules.Square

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

// CanRemove is whether the piece picked is one of the board that Remove takes
// off it.
func (v *Editor) CanRemove() bool { return v.removable(v.picked.Get().sq) }

// Picked is what is picked: a piece of the board, or one of the trays.
func (v *Editor) Picked() (onBoard, inTray bool) {
	p := v.picked.Get()
	return p.sq.Valid(), p.tray.Kind != rules.NoKind
}

// Remove takes the piece picked off the board.
func (v *Editor) Remove() {
	if sq := v.picked.Peek().sq; v.removable(sq) {
		v.picked.Set(nothing)
		v.act.Remove(sq)
	}
}

// Tray is the pieces of colour c that can be placed, across of them side by
// side, as large as its parent. Each has how many are left; one that is used up
// keeps its look and cannot be taken. A piece counts for no more room than most.
// The tray takes the presses: a gesture that begins in it goes on over the board.
func (v *Editor) Tray(c rules.Color, across int, most float32) {
	side := locales.SideRed
	if c == rules.Black {
		side = locales.SideBlack
	}
	v.across[c] = across
	defer func() { v.listen(v.trays[c]) }()
	v.trays[c] = ui.Column().Style(s.Size(s.Fill, s.Fill)).OnPointer(v.pointer).Children(func() {
		for i := 0; i < len(trayKinds); i += across {
			ui.Row().Style(s.Grow(1), s.Basis(0), s.Align(s.Stretch)).Children(func() {
				for _, k := range trayKinds[i : i+across] {
					v.piece(rules.Piece{Kind: k, Color: c}, side, most)
				}
			})
		}
	})
}

func (v *Editor) piece(p rules.Piece, side func() string, most float32) {
	left := func() int { return v.data().Remaining[p.Color][p.Kind] }
	name := func() string { return side() + string(pieceNames[p.Color][p.Kind-rules.King]) }
	draw := &boardView{names: names{}}
	var picked, hot bool
	var n int
	slot := ui.Box().Label(func() string {
		if left() == 0 {
			return locales.TrayPieceGone(name())
		}
		return locales.TrayPiece(name(), left())
	}).Style(s.Grow(1), s.Basis(0), s.Height(s.Fill)).Draw(func(pt *ui.Painter, r ui.Rect) {
		k := draw.skin.Research
		if picked {
			back := ui.Rect{X: r.X + 2, Y: r.Y + 1, W: r.W - 4, H: r.H - 2}
			pt.Fill(back, k.Wash, theme.TrayPickR)
			pt.Border(back, k.Accent, 1, theme.TrayPickR)
		} else if hot {
			pt.Border(ui.Rect{X: r.X + 2, Y: r.Y + 1, W: r.W - 4, H: r.H - 2}, theme.GameHoverTray, 1, theme.TrayPickR)
		}
		x, y, z := r.X+r.W/2, r.Y+r.H/2, min(r.H*0.76, r.W*0.77, most)/theme.TrayUnit
		if z != draw.nameScale {
			draw.names, draw.nameScale = names{}, z
		}
		draw.drawPiece(pt, z, x, y, 0, board.Cell{Piece: p})
		x, y = x+theme.TrayCountX*z, y+theme.TrayCountY*z
		pt.Fill(disc(x, y, theme.TrayCountR*z), k.Primary, theme.TrayCountR*z)
		pt.Border(disc(x, y, theme.TrayCountR*z), k.Panel, 1, theme.TrayCountR*z)
		l := draw.name(strconv.Itoa(n), theme.TrayDigits*z)
		pt.Text(l, x-l.Width/2, y-l.Height/2, k.OnPrimary)
	})
	ui.Effect(func() {
		draw.skin, picked, n, hot = v.look(), v.picked.Get().tray == p, left(), v.hot.Get().tray == p
		slot.Repaint()
	})
}

// at is what lies at pt in the window: a point of the board, a tray's piece
// some of which are left, and whether it is in the trays or between them.
func (v *Editor) at(pt ui.Point) (sq rules.Square, tray rules.Piece, back bool) {
	sq = board.NoSquare
	for c, el := range v.trays {
		r, across := el.Bounds(), v.across[c]
		if !r.Contains(pt) {
			continue
		}
		rows := len(trayKinds) / across
		col, row := min(across-1, int((pt.X-r.X)/r.W*float32(across))), min(rows-1, int((pt.Y-r.Y)/r.H*float32(rows)))
		if p := (rules.Piece{Kind: trayKinds[row*across+col], Color: rules.Color(c)}); v.data().Remaining[c][p.Kind] > 0 {
			tray = p
		}
	}
	red, black := v.trays[rules.Red].Bounds(), v.trays[rules.Black].Bounds()
	red.H = black.Y + black.H - red.Y
	back = red.Contains(pt)
	g := fit(v.draw.skin, v.board.Bounds())
	if g.k > 0 && v.board.Bounds().Contains(pt) {
		col, row := g.place(pt.X, pt.Y)
		sq = board.FromView(int(math.Round(float64(col))), int(math.Round(float64(row))), v.data().Flipped)
	}
	return sq, tray, back
}

func (v *Editor) pointer(ev ui.PointerEvent) {
	if ev.Button != 0 {
		return
	}
	pt := ev.Window
	if ev.Kind == ui.PointerPress {
		sq, tray, _ := v.at(pt)
		v.aim(nothing) // a press is its own answer, and a finger leaves nothing
		v.drag = &editorPress{tray: tray, sq: sq, start: pt, at: pt, finger: ev.Pointer == ui.PointerTouch}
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
			v.over.Repaint()
		}
		return
	}

	v.drag = nil
	if d.dragging {
		v.lifted.Set(board.NoSquare)
		v.over.Repaint()
		sq, _, back := v.at(pt)
		switch {
		case ev.Kind == ui.PointerCancel:
		case sq.Valid() && v.data().Squares[sq].Kind == rules.NoKind && d.tray.Kind != rules.NoKind:
			v.act.Place(d.tray, sq)
		case sq.Valid() && v.data().Squares[sq].Kind == rules.NoKind:
			v.act.Move(from, sq)
		case back && v.removable(from):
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
		// The mouse alone: a piece of the board rises, an empty point that
		// takes what is picked shows where it would go.
		h := v.hot.Peek()
		if d != nil {
			h = nothing
		}
		up := board.NoSquare // the piece of the board under the mouse
		if h.sq.Valid() && v.now.Squares[h.sq].Kind != rules.NoKind && v.picked.Peek().sq != h.sq {
			up = h.sq
		}
		v.rise.to(up)
		v.rise.step(p)
		if !p.ReduceMotion() {
			m := standOf(v.draw.skin, theme.BoardPitch*k)
			for _, sq := range [...]rules.Square{v.rise.old, v.rise.sq} {
				lv := v.rise.of(sq)
				if lv > 0 && sq.Valid() && v.now.Squares[sq].Kind != rules.NoKind {
					x, y := point(sq)
					v.draw.drawMan(p, m.r/theme.PieceRadius, m.letter, x, y-m.depth/2-theme.HoverPieceUp*k*lv, 0, false, board.Cell{Piece: v.now.Squares[sq]})
				}
			}
		}
		if h.sq.Valid() && v.now.Squares[h.sq].Kind == rules.NoKind {
			x, y := point(h.sq)
			z := theme.HoverPlace * theme.BoardPitch * k
			p.Fill(disc(x, y, z), theme.MarkPlace, z)
			p.Border(disc(x, y, z), theme.MarkPlaceEdge, 1, z)
		}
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
	m := standOf(v.draw.skin, theme.BoardPitch*k) // carried at the size it has on the board
	v.draw.drawMan(p, m.r/theme.PieceRadius, m.letter, x, y-m.depth/2, theme.PieceLift*k, true, board.Cell{Piece: piece})
}
