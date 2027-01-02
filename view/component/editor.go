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
	Replaced  int       // goes up when the whole position is set anew
}

// EditorActions are what an Editor asks of the core. Can is whether a piece
// may stand on a point by its kind, the core's rule (nil: anywhere): the
// editor shows no ring where it may not, and still asks the core to place it,
// which says why not.
type EditorActions struct {
	Place  func(rules.Piece, rules.Square)
	Move   func(from, to rules.Square)
	Remove func(rules.Square)
	Can    func(rules.Piece, rules.Square) bool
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
// onto the board by dragging it, or by tapping it and then a point; either way
// it stays picked while some are left. A piece on the board moves the same
// way, and leaves it when dragged back to the trays or, once picked, by
// Remove; a king stays.
//
// A press is a tap until it has moved past the slop (theme.EditorTouchSlop, or
// EditorMouseSlop), and still one when it ends on what it went down on without
// having been anywhere else. With something picked, a press on an empty point
// aims: the ring follows it from point to point, and the piece goes where the
// ring is when it is let go, or nowhere when that is off the board. A press
// that is cancelled, and a drag that ends where nothing can go, leave what was
// picked as it was. Nothing here waits for the core.
//
// What is picked after each thing done is decided in one place, the end of
// pointer: a tray's piece put down stays picked while some are left, and with
// its last nothing is; a piece of the board moved or taken off leaves nothing
// picked; whatever did nothing leaves the pick alone.
type Editor struct {
	data func() Setup
	look func() *skin.Skin
	act  EditorActions
	now  Setup // data as last drawn

	board, over ui.Element
	trays       [2]ui.Element // by colour
	across      [2]int        // how many of its pieces are side by side

	picked  *ui.Signal[pick]
	pressed *ui.Signal[pick]         // what a press is on, until it drags or ends
	lifted  *ui.Signal[rules.Square] // the square whose piece is dragged, NoSquare for none
	drag    *editorPress
	draw    *boardView // draws the dragged piece

	// Under the mouse (visual spec 3.6.2): a tray's piece that is left, a
	// piece of the board, or an empty point while something is picked.
	hot    *ui.Signal[pick]
	mouse  ui.Point // where it was last, in the window
	inside bool     // it is over the board or a tray
	rise   rise     // the piece of the board the mouse lifts
	shape  *ui.Signal[s.CursorShape]
}

// NewEditor makes an Editor of the position data. data and look read signals.
func NewEditor(data func() Setup, look func() *skin.Skin, act EditorActions) *Editor {
	v := &Editor{
		data: data, look: look, act: act,
		picked:  ui.NewSignal(nothing),
		pressed: ui.NewSignal(nothing),
		lifted:  ui.NewSignal(board.NoSquare),
		draw:    &boardView{names: names{}},
		hot:     ui.NewSignal(nothing),
		rise:    rise{sq: board.NoSquare, old: board.NoSquare},
		shape:   ui.NewSignal(s.CursorDefault),
	}
	// A pick goes when its piece does: the last of its kind placed, the board
	// changed under it (moved, taken back), or the whole position set anew
	// (cleared, the standard one, one pasted).
	ui.WatchFunc(data, func(d, was Setup) {
		p := v.picked.Peek()
		if d.Replaced != was.Replaced || p.tray.Kind != rules.NoKind && d.Remaining[p.tray.Color][p.tray.Kind] == 0 || p.sq.Valid() && d.Squares[p.sq] != was.Squares[p.sq] {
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
	v.abort()
	v.picked.Set(nothing)
}

// abort ends the press under way as if it had not been: what was picked stays.
func (v *Editor) abort() {
	if v.drag == nil {
		return
	}
	v.drag = nil
	v.pressed.Set(nothing)
	v.lifted.Set(board.NoSquare)
	if v.over.Valid() {
		v.over.Repaint()
	}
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
		v.mouse, v.inside = ui.Point{X: r.X + x, Y: r.Y + y}, true
		v.point(v.mouse)
	})
	el.OnHover(func(in bool) {
		if !in {
			v.inside = false
			v.aim(nothing)
		}
	})
	ui.Effect(func() {
		if !active.Get() {
			v.aim(nothing)
			v.abort() // a window left takes its press with it
		}
	})
}

// point takes what answers the mouse at pt in the window: a tray's piece that
// is left, a piece of the board, and an empty point that what is picked may
// stand on, by the same rule as a drag's ring (can).
func (v *Editor) point(pt ui.Point) {
	sq, tray, _ := v.at(pt, board.NoSquare)
	h := nothing
	switch {
	case tray.Kind != rules.NoKind:
		h.tray = tray
	case !sq.Valid():
	case v.data().Squares[sq].Kind != rules.NoKind:
		h.sq = sq
	case v.can(v.carried(&editorPress{from: board.NoSquare}), sq):
		h.sq = sq
	}
	v.aim(h)
}

// can is whether p may be put down on the point sq: it is empty, and p's kind
// may stand there. Every ring and every mark of a point to go to asks it.
func (v *Editor) can(p rules.Piece, sq rules.Square) bool {
	return p.Kind != rules.NoKind && sq.Valid() && v.data().Squares[sq].Kind == rules.NoKind && (v.act.Can == nil || v.act.Can(p, sq))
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
		v.pressed.Get()
		v.over.Repaint()
	})
	// What the mouse stands over answers to a new pick and a new position
	// without waiting for it to move. A press does not come this way.
	ui.Effect(func() {
		v.data()
		if v.picked.Get(); v.inside && v.drag == nil {
			ui.Untrack(func() pick { v.point(v.mouse); return nothing })
		}
	})
}

// editorPress is the primary button or a finger held down.
type editorPress struct {
	// What it went down on: a tray's piece, a piece of the board, or, with
	// something picked, an empty point, which it then aims at. None of them
	// is a press on nothing.
	tray rules.Piece
	from rules.Square
	aim  bool

	start, at ui.Point // in the window
	finger    bool     // a finger, which hides what is under it
	dragging  bool     // it moved past the slop
	left      bool     // it has been off what it went down on
	// The point it would land on, NoSquare for none, and whether the piece
	// can: the ring drawn and the point asked of the core are both this.
	to rules.Square
	ok bool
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
	var picked, pressed, hot bool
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
		} else if pressed { // the face of a pick without its edge: not yet picked
			pt.Fill(ui.Rect{X: r.X + 2, Y: r.Y + 1, W: r.W - 4, H: r.H - 2}, k.Wash, theme.TrayPickR)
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
		pressed = v.pressed.Get().tray == p
		slot.Repaint()
	})
}

// at is what lies at pt in the window: a point of the board, a tray's piece
// some of which are left, and whether it is in the trays or between them,
// where there is no point. The point is the nearest one, up to theme.EditorEdge
// outside the outer lines and none beyond; within that, near, the one a press
// aims at already, is kept a little past the middle between two points
// (theme.EditorStick).
func (v *Editor) at(pt ui.Point, near rules.Square) (sq rules.Square, tray rules.Piece, back bool) {
	sq = board.NoSquare
	d := v.data()
	for c, el := range v.trays {
		r, across := el.Bounds(), v.across[c]
		if !r.Contains(pt) {
			continue
		}
		rows := len(trayKinds) / across
		col, row := min(across-1, int((pt.X-r.X)/r.W*float32(across))), min(rows-1, int((pt.Y-r.Y)/r.H*float32(rows)))
		if p := (rules.Piece{Kind: trayKinds[row*across+col], Color: rules.Color(c)}); d.Remaining[c][p.Kind] > 0 {
			tray = p
		}
	}
	red, black := v.trays[rules.Red].Bounds(), v.trays[rules.Black].Bounds()
	red.H = black.Y + black.H - red.Y
	if back = red.Contains(pt); back {
		return sq, tray, back
	}
	g := fit(v.draw.skin, v.board.Bounds())
	if g.k <= 0 {
		return sq, tray, back
	}
	pitch := theme.BoardPitch * g.k
	col, row := g.place(pt.X, pt.Y)
	// Off the board first: the point aimed at does not hold a press that is
	// past the edge.
	edge := min(max(theme.EditorEdge*pitch, theme.EditorEdgeMin), theme.EditorEdgeMost) / pitch
	if col < -edge || col > rules.Files-1+edge || row < -edge || row > rules.Ranks-1+edge {
		return sq, tray, back
	}
	if near.Valid() {
		c, r := board.ToView(near, d.Flipped)
		stick := 0.5 + min(max(theme.EditorStick*pitch, theme.EditorStickMin), theme.EditorStickMost)/pitch
		if abs(col-float32(c)) <= stick && abs(row-float32(r)) <= stick {
			return near, tray, back
		}
	}
	c := min(max(int(math.Round(float64(col))), 0), rules.Files-1)
	r := min(max(int(math.Round(float64(row))), 0), rules.Ranks-1)
	return board.FromView(c, r, d.Flipped), tray, back
}

func abs(x float32) float32 { return max(x, -x) }

// carried is the piece a press would put down: the one it went down on, or,
// aiming, the one picked.
func (v *Editor) carried(d *editorPress) rules.Piece {
	p := v.picked.Peek()
	switch {
	case d.tray.Kind != rules.NoKind:
		return d.tray
	case d.from.Valid():
		return v.data().Squares[d.from]
	case p.tray.Kind != rules.NoKind:
		return p.tray
	case p.sq.Valid():
		return v.data().Squares[p.sq]
	}
	return rules.Piece{}
}

// land has the press aim at sq, and reports whether that changed. The piece
// can go to its own point, and to an empty one its kind may stand on.
func (v *Editor) land(d *editorPress, sq rules.Square) bool {
	if sq == d.to {
		return false
	}
	d.to, d.ok = sq, false
	if sq.Valid() {
		p := v.carried(d)
		d.ok = sq == d.from || v.can(p, sq)
	}
	return true
}

// follow takes where the press is now, and reports whether it is on what it
// went down on.
func (v *Editor) follow(d *editorPress, pt ui.Point) (home, back bool) {
	d.at = pt
	sq, tray, back := v.at(pt, d.to)
	home = d.tray.Kind != rules.NoKind && tray == d.tray || d.from.Valid() && sq == d.from
	if !home {
		d.left = true
	}
	slop := float64(theme.EditorMouseSlop)
	if d.finger {
		slop = theme.EditorTouchSlop
	}
	moved := !d.dragging && math.Hypot(float64(pt.X-d.start.X), float64(pt.Y-d.start.Y)) > slop
	if moved {
		d.dragging = true
		if !d.aim {
			v.pressed.Set(nothing)
			v.lifted.Set(d.from)
		}
	}
	// A finger's piece follows every move; the ring alone moves only from
	// point to point.
	if v.land(d, sq) || moved || d.dragging && (!d.aim || d.finger) {
		v.over.Repaint()
	}
	return home, back
}

func (v *Editor) pointer(ev ui.PointerEvent) {
	if ev.Button != 0 {
		return
	}
	pt := ev.Window
	if ev.Kind == ui.PointerPress {
		v.abort() // a second press before the first ended
		sq, tray, _ := v.at(pt, board.NoSquare)
		v.aim(nothing) // a press is its own answer, and a finger leaves nothing
		if ev.Pointer == ui.PointerTouch {
			v.inside = false // a finger is not the mouse: nothing stands over anything
		}
		d := &editorPress{tray: tray, from: board.NoSquare, to: board.NoSquare, start: pt, at: pt, finger: ev.Pointer == ui.PointerTouch}
		p := v.picked.Peek()
		switch {
		case tray.Kind != rules.NoKind:
			v.pressed.Set(pick{tray: tray, sq: board.NoSquare})
		case !sq.Valid():
		case v.data().Squares[sq].Kind != rules.NoKind:
			d.from = sq
			v.pressed.Set(pick{sq: sq})
		case p != nothing:
			d.aim = true
		}
		v.drag = d
		if d.from.Valid() || d.aim {
			v.land(d, sq)
			v.over.Repaint()
		}
		return
	}
	d := v.drag
	if d == nil {
		return
	}
	held := d.tray.Kind != rules.NoKind || d.from.Valid()
	if ev.Kind == ui.PointerMove {
		if held || d.aim {
			v.follow(d, pt)
		}
		return
	}
	if ev.Kind == ui.PointerCancel {
		v.abort()
		return
	}
	var home, back bool
	if held || d.aim {
		home, back = v.follow(d, pt)
	}
	v.abort()
	p := v.picked.Peek()
	empty := d.to.Valid() && v.data().Squares[d.to].Kind == rules.NoKind
	switch {
	case d.aim:
		// Off the board, or on a piece by now: nothing goes, the pick stays.
		if !empty {
		} else if p.tray.Kind != rules.NoKind {
			v.act.Place(p.tray, d.to) // stays picked while some are left
		} else if p.sq.Valid() {
			v.act.Move(p.sq, d.to)
			if d.ok {
				v.picked.Set(nothing)
			}
		}
	case !held:
		v.picked.Set(nothing) // a tap on nothing
	case home && !(d.dragging && d.left):
		// A tap, however it trembled: pick it, or let it go when it is picked.
		now := pick{tray: d.tray, sq: d.from}
		if p == now {
			now = nothing
		}
		v.picked.Set(now)
	case home || !d.dragging:
		// Carried away and brought back, or slipped off without a drag: as if
		// never taken.
	case empty && d.tray.Kind != rules.NoKind:
		v.act.Place(d.tray, d.to)
		if !d.ok {
			break // refused: what was picked stays
		}
		// As after a tap, the next one is ready; with the last one put down
		// nothing is, whatever was picked before.
		now := nothing
		if v.data().Remaining[d.tray.Color][d.tray.Kind] > 1 {
			now = pick{tray: d.tray, sq: board.NoSquare}
		}
		v.picked.Set(now)
	case empty:
		v.act.Move(d.from, d.to)
		if d.ok {
			v.picked.Set(nothing)
		}
	case back && v.removable(d.from):
		v.act.Remove(d.from)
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
	if d == nil || !d.dragging && !d.aim {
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
		// A piece of the board pressed, not yet picked or dragged: the
		// selection's ring, thinner.
		if sq := v.pressed.Peek().sq; sq.Valid() && sq != v.picked.Peek().sq {
			x, y := point(sq)
			ring(p, x, y, theme.MarkSelectRadius*k, theme.MarkSelectWidth*theme.EditorPressRing*k, marks.Selected)
		}
		if h.sq.Valid() && v.now.Squares[h.sq].Kind == rules.NoKind {
			x, y := point(h.sq)
			z := theme.HoverPlace * theme.BoardPitch * k
			p.Fill(disc(x, y, z), theme.MarkPlace, z)
			p.Border(disc(x, y, z), theme.MarkPlaceEdge, 1, z)
		}
		return
	}
	// The ring is on the point the piece would go to, and only where it can.
	if d.ok {
		x, y := point(d.to)
		r := theme.MarkSelectRadius * k
		if d.finger {
			r *= theme.EditorTouchRing
		}
		ring(p, x, y, r, theme.MarkSelectWidth*k, marks.Selected)
	}
	if !d.dragging || d.aim && !d.finger {
		return // aiming with the mouse, which hides nothing: the ring is all
	}
	x, y := d.at.X, d.at.Y
	if d.finger {
		y -= min(max(theme.DragAbove*theme.BoardPitch*k, theme.DragAboveMin), theme.DragAboveMost)
	}
	m := standOf(v.draw.skin, theme.BoardPitch*k) // carried at the size it has on the board
	v.draw.drawMan(p, m.r/theme.PieceRadius, m.letter, x, y-m.depth/2, theme.PieceLift*k, true, board.Cell{Piece: v.carried(d)})
}
