package component

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// The sizes below are those of the visual draft, whose lines are draftPitch
// apart; a board is drawn at whatever scale fits.
const (
	draftPitch = 35

	// The board around the outermost lines.
	boardSides  = 0.6 * draftPitch
	boardTop    = 0.63 * draftPitch
	boardBottom = 0.675 * draftPitch
	boardSide   = 16 // the thickness seen below the board
	boardUnder  = 4  // the shadow below that

	boardWidth  = (rules.Files-1)*draftPitch + 2*boardSides
	boardHeight = (rules.Ranks-1)*draftPitch + boardTop + boardBottom + boardSide + boardUnder

	pieceRadius = 15.2

	// dragSlop is how far, in DIPs, a press moves before it drags.
	dragSlop = 5
	moveTime = 180 * time.Millisecond
)

// pieceNames are the characters on the pieces, by colour and kind from King.
var pieceNames = [2][]rune{[]rune("帥仕相馬車炮兵"), []rune("將士象馬車砲卒")}

// Board draws the core's board data in a skin, as large as fits the element,
// in its middle; coordinates tells whether the files' numbers show. The three
// functions read signals, whose changes draw it again.
//
// onTap gets the squares tapped. A drag of a piece is the tap on its square,
// unless it is selected already, and then the tap where it is let go. Both
// come at the end: a drag let go off the board is no tap at all.
func Board(data func() board.Snapshot, look func() *skin.Skin, coordinates func() bool, onTap func(rules.Square)) ui.Element {
	b := &boardView{onTap: onTap}
	fill := s.Of(s.Position(s.Absolute), s.Insets(0))
	// The board lies in an element of its own, which a drag does not repaint.
	return ui.Box().Style(s.Size(s.Fill, s.Fill)).Children(func() {
		base := ui.Box().AccessHidden(true).Style(fill).Draw(b.drawBoard)
		ui.Box().Ref(&b.men).Label(locales.Board).Style(fill).Draw(b.drawMen).OnPointer(b.pointer)
		ui.Effect(func() {
			b.skin, b.coordinates = look(), coordinates()
			base.Repaint()
			b.men.Repaint()
		})
		ui.Effect(func() {
			flipped := b.snap.Flipped
			b.show(data())
			if b.snap.Flipped != flipped {
				base.Repaint()
			}
			b.men.Repaint()
		})
	})
}

type boardView struct {
	onTap       func(rules.Square)
	men         ui.Element
	snap        board.Snapshot
	skin        *skin.Skin
	coordinates bool

	press  *press
	flight *flight

	names     map[string]*ui.TextLayout // shaped once for nameScale
	nameScale float32
}

// press is the primary button or a finger held down.
type press struct {
	square         rules.Square
	startX, startY float32
	x, y           float32
	dragging       bool
}

// flight is a piece on its way to its square. Places are in columns and rows
// of the view, so that they stay right when the board changes its size.
type flight struct {
	to           rules.Square
	cell, taken  board.Cell // the piece, and what stands on to until it lands
	fromX, fromY float32
	x, y         float32 // where it was last drawn
	start        time.Time
}

// show takes new board data and starts the animation of a move.
func (b *boardView) show(n board.Snapshot) {
	old := b.snap
	b.snap = n
	if b.press != nil && b.press.dragging &&
		(!b.canDrag(b.press.square) || n.Flipped != old.Flipped || n.Squares[b.press.square] != old.Squares[b.press.square]) {
		b.press = nil // the piece is no longer the user's to move
	}
	switch {
	case moved(old, n):
		m := n.LastMove
		col, row := board.ToView(m.From, n.Flipped)
		f := &flight{to: m.To, cell: old.Squares[m.From], taken: old.Squares[m.To], fromX: float32(col), fromY: float32(row)}
		if b.flight != nil && b.flight.to == m.From { // let go there after a drag
			f.fromX, f.fromY = b.flight.x, b.flight.y
		}
		f.x, f.y = f.fromX, f.fromY
		b.flight = f
	case n.Squares != old.Squares || n.Flipped != old.Flipped:
		b.flight = nil
	}
}

// moved reports whether the last move of n is all that happened since old. An
// undo, a new game or a jump in a replay is not a move.
func moved(old, n board.Snapshot) bool {
	if !n.HasLast || n.Flipped != old.Flipped {
		return false
	}
	from, to := n.LastMove.From, n.LastMove.To
	for i := range n.Squares {
		sq := rules.Square(i)
		if (n.Squares[i] != old.Squares[i]) != (sq == from || sq == to) {
			return false
		}
	}
	return n.Squares[from].Empty()
}

func (b *boardView) canDrag(sq rules.Square) bool {
	if !sq.Valid() || !b.snap.CanMove {
		return false
	}
	c := b.snap.Squares[sq]
	return !c.Empty() && c.Piece.Color == b.snap.Turn
}

func (b *boardView) pointer(ev ui.PointerEvent) {
	if ev.Button != 0 {
		return
	}
	box := b.men.Bounds()
	g := fit(ui.Rect{W: box.W, H: box.H})
	x, y := g.place(ev.X, ev.Y)
	at := board.FromView(int(math.Round(float64(x))), int(math.Round(float64(y))), b.snap.Flipped)
	if ev.Kind == ui.PointerPress {
		b.press = &press{square: at, startX: ev.X, startY: ev.Y, x: x, y: y}
		return
	}
	h := b.press
	if h == nil {
		return
	}
	still := math.Hypot(float64(ev.X-h.startX), float64(ev.Y-h.startY)) <= dragSlop
	if ev.Kind == ui.PointerMove {
		h.x, h.y = x, y
		h.dragging = h.dragging || !still && b.canDrag(h.square)
		if h.dragging {
			b.men.Repaint()
		}
		return
	}

	b.press = nil
	if h.dragging {
		// Home, unless the taps below make a move of it.
		b.flight = &flight{to: h.square, cell: b.snap.Squares[h.square], fromX: h.x, fromY: h.y, x: h.x, y: h.y}
		b.men.Repaint()
	}
	switch {
	case ev.Kind == ui.PointerCancel || !at.Valid() || !h.square.Valid():
	case h.dragging && at != h.square:
		if b.snap.Selected != h.square {
			b.onTap(h.square)
		}
		b.onTap(at)
	case at == h.square || still:
		b.onTap(h.square)
	}
}

// grid places the board in an element. k is the scale to the draft's sizes;
// x and y are where the first lines cross.
type grid struct{ k, x, y float32 }

func fit(r ui.Rect) grid {
	k := min(r.W/boardWidth, r.H/boardHeight)
	return grid{k, r.X + (r.W-boardWidth*k)/2 + boardSides*k, r.Y + (r.H-boardHeight*k)/2 + boardTop*k}
}

// point is where a column and a row cross.
func (g grid) point(col, row float32) (x, y float32) {
	return g.x + col*draftPitch*g.k, g.y + row*draftPitch*g.k
}

// place is the reverse of point.
func (g grid) place(x, y float32) (col, row float32) {
	return (x - g.x) / (draftPitch * g.k), (y - g.y) / (draftPitch * g.k)
}

// rect is a rectangle in the draft's units from the first crossing.
func (g grid) rect(x, y, w, h float32) ui.Rect {
	return ui.Rect{X: g.x + x*g.k, Y: g.y + y*g.k, W: w * g.k, H: h * g.k}
}

func disc(x, y, r float32) ui.Rect { return ui.Rect{X: x - r, Y: y - r, W: 2 * r, H: 2 * r} }

// ring strokes a circle of radius r along its middle.
func ring(p *ui.Painter, x, y, r, width float32, c s.Color) {
	r += width / 2
	p.Border(disc(x, y, r), c, width, r)
}

func dashedRing(p *ui.Painter, x, y, r, width, dash, gap float32, c s.Color) {
	p.StrokePath((&ui.Path{}).Circle(x, y, r).Cap(ui.ButtCap).Dash(0, dash, gap), width, c)
}

// drawBoard draws the board and everything on it that stays.
func (b *boardView) drawBoard(p *ui.Painter, r ui.Rect) {
	g := fit(r)
	if g.k <= 0 {
		return
	}
	b.drawSlab(p, g)
	b.drawLines(p, g)

	write := func(str string, size, spacing, x, y float32, c s.Color) {
		l := ui.ShapeText(str, s.Of(Font(theme.FamilyKai), s.FontSize(size*g.k), s.FontWeight(s.Medium), s.LetterSpacing(spacing*g.k)), 0)
		p.Text(l, g.x+x*g.k-l.Width/2, g.y+y*g.k-l.Height/2, c)
	}
	write("楚 河", 19, 4, 2*draftPitch, 4.5*draftPitch, b.skin.Board.River)
	write("漢 界", 19, 4, 6*draftPitch, 4.5*draftPitch, b.skin.Board.River)
	if b.coordinates {
		numbers := []rune("九八七六五四三二一")
		for i := range numbers {
			n := numbers[i]
			if b.snap.Flipped {
				n = numbers[len(numbers)-1-i]
			}
			write(string(n), 9.5, 0, float32(i)*draftPitch, 9*draftPitch+boardBottom+boardSide/2, b.skin.Board.Coordinate)
		}
	}
}

// drawSlab draws the board without its lines; the final picture takes its place.
func (b *boardView) drawSlab(p *ui.Painter, g grid) {
	k, look := g.k, b.skin.Board
	const x, y, w, h = -boardSides, -boardTop, boardWidth, boardHeight - boardSide - boardUnder
	all := g.rect(x, y, w, h+boardSide)
	p.Shadow(all, 5*k, k, boardUnder*k, 8*k, 0, look.Shadow)
	face := g.rect(x, y, w, h)
	if len(look.Side.Stops) == 0 {
		face = all // seen flat from above, with the numbers on it
	} else {
		side := g.rect(x, y+h-4, w, boardSide+4)
		p.FillGradient(side, look.Side, 4*k)
		p.Border(side, look.Edge, k, 4*k)
	}
	p.FillGradient(face, look.Face, 5*k)
	p.Border(face, look.Edge, 1.2*k, 5*k)
	p.Fill(g.rect(x+5, y+1.2, w-10, 1.3), look.Highlight, 0)
	p.Fill(g.rect(x+1.2, y+5, 1.3, h-10), look.Highlight, 0)
	p.Border(g.rect(x+8, y+8, w-16, h-16), look.Frame, k, 2*k)
	p.Border(g.rect(x+10.5, y+10.5, w-21, h-21), look.Frame.Alpha(0.6), k/2, 1.5*k)

	if look.Corner.A == 0 {
		return
	}
	for _, c := range [][4]float32{{x, y, 1, 1}, {x + w, y, -1, 1}, {x, y + h, 1, -1}, {x + w, y + h, -1, -1}} {
		at := func(dx, dy float32) (float32, float32) { return g.x + (c[0]+c[2]*dx)*k, g.y + (c[1]+c[3]*dy)*k }
		bend := func(path *ui.Path, dx0, dy0, dx, dy float32) {
			x0, y0 := at(dx0, dy0)
			x1, y1 := at(dx, dy)
			path.QuadTo(x0, y0, x1, y1)
		}
		metal := (&ui.Path{}).MoveTo(at(0, 22)).LineTo(at(0, 5))
		bend(metal, 0, 0, 5, 0)
		metal.LineTo(at(22, 0)).LineTo(at(22, 6)).LineTo(at(9, 6))
		bend(metal, 6, 6, 6, 9)
		metal.LineTo(at(6, 22)).Close()
		p.FillPath(metal, look.Corner)
		p.StrokePath(metal, 0.8*k, look.CornerEdge)
		light := (&ui.Path{}).MoveTo(at(1.6, 20)).LineTo(at(1.6, 5))
		bend(light, 1.6, 1.6, 5, 1.6)
		p.StrokePath(light.LineTo(at(20, 1.6)), 0.8*k, look.CornerLight)
	}
}

// drawLines draws the lines, each with the light along it.
func (b *boardView) drawLines(p *ui.Painter, g grid) {
	line := func(x0, y0, x1, y1, width float32) {
		draw := func(dy float32, c s.Color) {
			x0, y0, x1, y1 := g.x+x0*g.k, g.y+(y0+dy)*g.k, g.x+x1*g.k, g.y+(y1+dy)*g.k
			if x0 == x1 || y0 == y1 {
				p.Line(x0, y0, x1, y1, width*g.k, c)
			} else {
				p.StrokePolyline([][2]float32{{x0, y0}, {x1, y1}}, width*g.k, c)
			}
		}
		draw(0.8, b.skin.Board.LineLight)
		draw(0, b.skin.BoardLine)
	}
	const (
		d             = draftPitch
		right, bottom = (rules.Files - 1) * d, (rules.Ranks - 1) * d
	)
	for _, y := range []float32{-4, bottom + 4} {
		line(-4, y, right+4, y, 1.4)
	}
	for _, x := range []float32{-4, right + 4} {
		line(x, -4, x, bottom+4, 1.4)
	}
	for row := range rules.Ranks {
		line(0, float32(row)*d, right, float32(row)*d, 1)
	}
	for col := range rules.Files {
		x := float32(col) * d
		if col == 0 || col == rules.Files-1 {
			line(x, 0, x, bottom, 1)
			continue
		}
		line(x, 0, x, 4*d, 1)
		line(x, 5*d, x, bottom, 1)
	}
	for _, y := range []float32{0, 7 * d} { // the palaces
		line(3*d, y, 5*d, y+2*d, 1)
		line(5*d, y, 3*d, y+2*d, 1)
	}
	// Where the cannons and the pawns start.
	starts := [][2]float32{{1, 2}, {7, 2}, {1, 7}, {7, 7}}
	for _, row := range []float32{3, 6} {
		for col := float32(0); col < rules.Files; col += 2 {
			starts = append(starts, [2]float32{col, row})
		}
	}
	for _, at := range starts {
		x, y := at[0]*d, at[1]*d
		for _, dx := range []float32{-1, 1} {
			if x+dx < 0 || x+dx > right {
				continue
			}
			for _, dy := range []float32{-1, 1} {
				line(x+dx*3, y+dy*3, x+dx*10, y+dy*3, 0.9)
				line(x+dx*3, y+dy*3, x+dx*3, y+dy*10, 0.9)
			}
		}
	}
}

// drawMen draws the pieces and the marks.
func (b *boardView) drawMen(p *ui.Painter, r ui.Rect) {
	g := fit(r)
	if g.k <= 0 {
		return
	}
	if g.k != b.nameScale {
		b.names, b.nameScale = map[string]*ui.TextLayout{}, g.k
	}
	k, snap, marks := g.k, &b.snap, b.skin.Marks
	at := func(sq rules.Square) (x, y float32) {
		col, row := board.ToView(sq, snap.Flipped)
		return g.point(float32(col), float32(row))
	}

	if snap.HasLast && snap.Squares[snap.LastMove.From].Empty() {
		x, y := at(snap.LastMove.From)
		ring(p, x, y, 5*k, 1.4*k, marks.Last.Alpha(0.8))
	}

	drag := b.press
	if drag != nil && !drag.dragging {
		drag = nil
	}
	fly := b.flight
	if fly != nil && !b.advance(p) {
		b.flight, fly = nil, nil
	}
	selected := snap.Selected.Valid() && !snap.Squares[snap.Selected].Empty()
	var lift float32 // of the piece selected; a flat one only gets its ring
	if selected && len(b.skin.Red.Rim.Stops) > 0 {
		lift = 4 * k
	}
	for i, c := range snap.Squares {
		sq := rules.Square(i)
		if fly != nil && sq == fly.to {
			c = fly.taken
		}
		if c.Empty() || drag != nil && sq == drag.square {
			continue
		}
		x, y := at(sq)
		if selected && sq == snap.Selected {
			b.drawPiece(p, k, x, y-lift, lift, c)
		} else {
			b.drawPiece(p, k, x, y, 0, c)
		}
	}

	if snap.HasLast {
		x, y := at(snap.LastMove.To)
		const q, l = 18, 5
		for _, dx := range []float32{-1, 1} {
			for _, dy := range []float32{-1, 1} {
				cx, cy := x+dx*q*k, y+dy*q*k
				p.StrokePolyline([][2]float32{{cx - dx*l*k, cy}, {cx, cy}, {cx, cy - dy*l*k}}, 2*k, marks.Last)
			}
		}
	}
	if selected {
		x, y := at(snap.Selected)
		if drag == nil {
			y -= lift
		}
		ring(p, x, y, 17.5*k, 2.4*k, marks.Selected)
		ring(p, x, y, 20*k, k, marks.Selected.Alpha(0.5))
		for _, sq := range snap.Targets {
			x, y := at(sq)
			if snap.Squares[sq].Empty() {
				p.Fill(disc(x, y, 5.9*k), marks.TargetEdge, 5.9*k)
				p.Fill(disc(x, y, 4.5*k), marks.Target, 4.5*k)
			} else {
				dashedRing(p, x, y, 18*k, 1.8*k, 4*k, 2*k, marks.Selected)
			}
		}
	}
	if snap.InCheck {
		for i, c := range snap.Squares {
			if c.Piece == (rules.Piece{Kind: rules.King, Color: snap.Turn}) {
				x, y := at(rules.Square(i))
				b.drawCheck(p, k, x, y)
			}
		}
	}

	if fly != nil {
		x, y := g.point(fly.x, fly.y)
		b.drawPiece(p, k, x, y, 4*k, fly.cell)
	}
	if drag != nil {
		x, y := g.point(drag.x, drag.y)
		b.drawPiece(p, k, x, y, 4*k, snap.Squares[drag.square])
	}
}

// advance moves the flight to where it is in this frame, and reports whether
// it is still on its way.
func (b *boardView) advance(p *ui.Painter) bool {
	f := b.flight
	if f.start.IsZero() {
		f.start = p.Now()
	}
	t := float32(p.Now().Sub(f.start)) / float32(moveTime)
	if t >= 1 || p.ReduceMotion() {
		return false
	}
	left := (1 - t) * (1 - t) * (1 - t) // fast, then slowing
	col, row := board.ToView(f.to, b.snap.Flipped)
	f.x = float32(col) + (f.fromX-float32(col))*left
	f.y = float32(row) + (f.fromY-float32(row))*left
	p.AnimationFrame()
	return true
}

func (b *boardView) drawCheck(p *ui.Painter, k, x, y float32) {
	marks := b.skin.Marks
	ring(p, x, y, 18.5*k, 2.4*k, marks.Check)
	dashedRing(p, x, y, 21.5*k, k, 3*k, 3*k, marks.Check)
	l := b.name(locales.InCheck(), 12*k)
	tag := ui.Rect{X: x + 8*k, Y: y - 34*k, W: l.Width + 14*k, H: 20 * k}
	p.FillGradient(tag, marks.CheckLabel.Face, 10*k)
	p.Text(l, tag.X+(tag.W-l.Width)/2, tag.Y+(tag.H-l.Height)/2, marks.CheckLabel.Text)
}

// name shapes text for the pieces once for each scale; one text always has
// the same size.
func (b *boardView) name(str string, size float32) *ui.TextLayout {
	l := b.names[str]
	if l == nil {
		l = ui.ShapeText(str, s.Of(Font(theme.FamilyKai), s.FontSize(size), s.FontWeight(s.Medium)), 0)
		b.names[str] = l
	}
	return l
}

// drawPiece draws a piece with its middle at x, y, lift above the board.
func (b *boardView) drawPiece(p *ui.Painter, k, x, y, lift float32, c board.Cell) {
	look := &b.skin.Red
	if c.Piece.Color == rules.Black {
		look = &b.skin.Black
	}
	z := float32(pieceRadius) * k
	sh := look.Shadow
	p.Shadow(disc(x, y, z), z, sh.X*k, sh.Y*k+lift*1.4, sh.Blur*k+lift, 0, sh.Color)
	inner := b.drawBlank(p, k, x, y, look, c.Dark)

	if c.Dark {
		p.Fill(disc(x, y, z*0.2), look.HiddenDot, z*0.2)
		if inner == z {
			ring(p, x, y, z*0.8, 0.9*k, look.HiddenRing)
			return
		}
		u := inner / 12.3
		ring(p, x, y, inner*0.93, 1.2*u, look.HiddenRing.Alpha(0.85))
		dashedRing(p, x, y, inner*0.83, 1.5*u, 0.6*u, 1.2*u, look.HiddenRing.Alpha(0.7))
		ring(p, x, y, inner*0.73, 0.9*u, look.HiddenRing.Alpha(0.8))
		return
	}
	if inner == z {
		ring(p, x, y, z*0.8, 0.9*k, look.Ring)
	} else {
		ring(p, x, y, inner*0.92, 0.5*k, look.Ring.Alpha(0.6))
		dashedRing(p, x, y, inner*0.84, 1.3*k, 0.5*k, 1.2*k, look.Ring.Alpha(0.45))
		ring(p, x, y, inner*0.76, 0.5*k, look.Ring.Alpha(0.6))
	}
	l := b.name(string(pieceNames[c.Piece.Color][c.Piece.Kind-rules.King]), z*1.1)
	p.Text(l, x-l.Width/2, y-l.Height/2+0.7*k, look.TextLight)
	p.Text(l, x-l.Width/2, y-l.Height/2, look.Text)
}

// drawBlank draws the piece without its rings and character; the final
// picture takes its place. It returns the radius of the face, which is the
// whole piece when that has no rim.
func (b *boardView) drawBlank(p *ui.Painter, k, x, y float32, look *skin.Piece, hidden bool) float32 {
	z := float32(pieceRadius) * k
	face := look.Face
	if hidden {
		face = look.HiddenFace
	}
	if len(look.Rim.Stops) == 0 {
		p.FillRadialGradient(disc(x, y, z), face, z)
		return z
	}
	p.Fill(disc(x, y+1.6*k, z), look.Side, z)
	p.FillGradient(disc(x, y, z), look.Rim, z)
	p.Border(disc(x, y, z), look.RimEdge, 0.6*k, z)
	inner := z * 0.86
	in := disc(x, y, inner)
	p.FillRadialGradient(in, face, inner)
	p.InsetShadow(in, inner, 0.8*k, 0.8*k, k, 0, look.FaceDark)
	p.InsetShadow(in, inner, -0.8*k, -0.8*k, k, 0, look.FaceLight)
	p.Border(in, look.FaceEdge, 0.7*k, inner)
	return inner
}
