package component

import (
	"math"
	"slices"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

const (
	gridWidth  = (rules.Files - 1) * theme.BoardPitch
	gridHeight = (rules.Ranks - 1) * theme.BoardPitch

	// dragSlop is how far, in DIPs, a press moves before it drags.
	dragSlop = 5
	// dropWait is how long a piece let go waits for the core to take the taps.
	dropWait = time.Second
)

// pieceNames are the characters on the pieces, by colour and kind from King.
var pieceNames = [2][]rune{[]rune("帥仕相馬車炮兵"), []rune("將士象馬車砲卒")}

// Board draws the core's board data in a skin, as large as fits the element,
// in its middle; coordinates tells whether the files' numbers show. The three
// functions read signals, whose changes draw it again.
//
// onTap gets the squares tapped; a nil onTap makes a board that only shows,
// whose taps reach what is under it. A drag of a piece is the tap on its square,
// unless it is selected already, and then the tap where it is let go. Both
// come at the end: a drag let go off the board is no tap at all.
//
// onLift, onLand and onRefuse, each of which may be nil, hear of a moved piece
// going up and coming down, and of a picked piece told to go where it cannot.
func Board(data func() board.Snapshot, look func() *skin.Skin, coordinates func() bool, onTap func(rules.Square), onLift func(board.Call), onLand func(check bool, mate rules.Reason), onRefuse func()) ui.Element {
	return GameBoard(data, look, coordinates, onTap, onLift, onLand, onRefuse, nil)
}

// GameBoard is a Board of a game with a clock: while left gives a number above
// zero, the user's last seconds, it stands on the river, over the pieces.
func GameBoard(data func() board.Snapshot, look func() *skin.Skin, coordinates func() bool, onTap func(rules.Square), onLift func(board.Call), onLand func(check bool, mate rules.Reason), onRefuse func(), left func() int) ui.Element {
	b := &boardView{onTap: onTap, onLift: onLift, onLand: onLand, onRefuse: onRefuse}
	counting := false
	fill := s.Of(s.Position(s.Absolute), s.Insets(0))
	// The board lies in an element of its own, which a drag does not repaint.
	return ui.Box().Style(s.Size(s.Fill, s.Fill)).Children(func() {
		base := ui.Box().AccessHidden(true).Style(fill).Draw(func(p *ui.Painter, r ui.Rect) { b.drawBoard(p, r, counting) })
		if left != nil {
			ui.Effect(func() { // the number takes the blossom's place
				if now := left() > 0; now != counting {
					counting = now
					base.Repaint()
				}
			})
		}
		men := ui.Box().Ref(&b.men).Label(locales.Board).Style(fill).Draw(b.drawMen)
		if onTap != nil {
			men.OnPointer(b.pointer)
		}
		// Over the pieces, and only painted: taps go through to them.
		if left != nil {
			countdown(look, left).Style(fill)
		}
		note := ui.Box().AccessHidden(true).Style(fill).Draw(func(p *ui.Painter, r ui.Rect) { b.drawRefusal(p, fit(b.skin, r)) })
		ui.Effect(func() {
			b.skin, b.coordinates = look(), coordinates()
			base.Repaint()
			b.men.Repaint()
			note.Repaint()
		})
		ui.Effect(func() {
			flipped := b.snap.Flipped
			b.show(data())
			if b.snap.Flipped != flipped {
				base.Repaint()
			}
			b.men.Repaint()
			note.Repaint()
		})
	})
}

// Piece draws one piece as the board draws it in look, size across, for a place
// off the board. A dark cell is a piece face down.
func Piece(size float32, look *skin.Skin, c board.Cell) ui.Element {
	b := &boardView{skin: look, names: names{}}
	return ui.Box().AccessHidden(true).Style(s.Size(s.Px(size), s.Px(size)), s.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
		b.drawPiece(p, r.W/(2*theme.PieceRadius), r.X+r.W/2, r.Y+r.H/2, 0, c)
	})
}

type boardView struct {
	onTap       func(rules.Square)
	onLift      func(board.Call)                    // a moved piece goes up, with what a voice says of it; may be nil
	onLand      func(check bool, mate rules.Reason) // a moved piece came down on its square, giving check or not, and checkmate, stalemate or neither (ReasonNone); may be nil
	onRefuse    func()                              // the piece picked was told to go where it cannot; may be nil
	men         ui.Element
	snap        board.Snapshot
	skin        *skin.Skin
	coordinates bool

	press   *press
	flight  *flight
	stamp   *stamp
	refusal *refusal
	shown   bool // the first board data came

	names     names // shaped once for nameScale
	nameScale float32
}

// names are shaped texts by what they say and their size, which differs
// between the skins.
type names map[nameKey]*ui.TextLayout

type nameKey struct {
	text string
	size float32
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
//
// A piece let go after a drag is held where it is until the core has decided:
// then it goes on to its new square, or home.
type flight struct {
	held         bool
	move         bool // a move of the game, which sounds as it lands
	check        bool // the move gives check
	to           rules.Square
	cell, taken  board.Cell // the piece, and what stands on to until it lands
	fromX, fromY float32
	x, y         float32 // where it was last drawn
	start        time.Time
	pace         pace
	lift         float32 // how far up it is, 0 to 1
	dragged      bool    // let go after a drag: drawn where the finger was, its lift in the shadow alone
}

// pace is how the piece of a move goes: up off its square, across to the new
// one, down onto it, where it sounds, and a rest while the hand is drawn back.
// Only the landing sounds, and once down the pieces may be taken up again.
type pace struct{ up, across, down, rest time.Duration }

func (p pace) total() time.Duration { return p.up + p.across + p.down + p.rest }

var (
	// userPace is for the user's move, whose piece is already up: picked, or
	// held after a drag. 530 ms in all, down at 400.
	userPace = pace{0, 280 * time.Millisecond, 120 * time.Millisecond, 130 * time.Millisecond}
	// otherPace is for a move the user did not make, the computer's or the
	// opponent's: slower, to be followed by eye. 760 ms in all, down at 600.
	// The timings are a real hand on a real board, made quicker.
	otherPace = pace{130 * time.Millisecond, 340 * time.Millisecond, 130 * time.Millisecond, 160 * time.Millisecond}
)

// show takes new board data and starts the animation of a move.
func (b *boardView) show(n board.Snapshot) {
	old := b.snap
	b.snap = n
	if b.press != nil && b.press.dragging &&
		(!b.canDrag(b.press.square) || n.Flipped != old.Flipped || n.Squares[b.press.square] != old.Squares[b.press.square]) {
		b.press = nil // the piece is no longer the user's to move
	}
	if n.Selected != old.Selected {
		b.refusal = nil
	}
	if b.shown && n.Refused > old.Refused && n.Selected.Valid() {
		b.refusal = &refusal{king: n.KingBound}
		if b.onRefuse != nil {
			b.onRefuse()
		}
	}
	first := !b.shown
	b.shown = true
	switch {
	case moved(old, n):
		m := n.LastMove
		col, row := board.ToView(m.From, n.Flipped)
		f := &flight{to: m.To, cell: old.Squares[m.From], taken: old.Squares[m.To], fromX: float32(col), fromY: float32(row), pace: userPace, lift: 1}
		if !old.CanMove { // not the user's turn: someone else moved
			f.pace, f.lift = otherPace, 0
		}
		if b.flight != nil && b.flight.to == m.From { // let go there after a drag
			f.fromX, f.fromY, f.dragged = b.flight.x, b.flight.y, b.flight.dragged
		}
		f.x, f.y, f.move, f.check = f.fromX, f.fromY, true, n.InCheck
		b.land() // a move still on its way comes down at once
		b.flight = f
		if b.onLift != nil {
			b.onLift(n.Call)
		}
	case n.Squares != old.Squares || n.Flipped != old.Flipped:
		b.land()
		b.flight, b.stamp = nil, nil // an undo, a new game, a jump: its seal goes with the position
		if !first && n.Flipped == old.Flipped && mated(n) != rules.ReasonNone {
			b.stamp = &stamp{end: mated(n), lost: n.Lost} // a jump to the end of a game
		}
	case b.flight != nil && b.flight.held:
		// The core selects the piece first; an online move may then be with
		// the server. Anything else, a refusal among them, is the end of it.
		if (n.Selected != b.flight.to || n.Refused != old.Refused) && !n.Sending {
			b.flight.goHome()
		}
	}
}

// refusal is what the board shows when the piece picked was told to go where
// it cannot: the piece goes from side to side once, and when the reason is the
// user's own king, a line of text lies on the river for a while.
type refusal struct {
	start time.Time
	king  bool
}

const (
	// shakeTime is how long the piece goes on, there and back three times,
	// less each time.
	shakeTime = 320 * time.Millisecond
	// refusalStay and refusalFade are how long the text stays, and then fades.
	refusalStay = 1500 * time.Millisecond
	refusalFade = 250 * time.Millisecond
)

// sway is how far aside, in the draft's units, the piece picked is in this
// frame.
func (b *boardView) sway(p *ui.Painter) float32 {
	if b.refusal == nil {
		return 0
	}
	if b.refusal.start.IsZero() {
		b.refusal.start = p.Now()
	}
	t := float64(p.Now().Sub(b.refusal.start)) / float64(shakeTime)
	if t >= 1 || p.ReduceMotion() {
		return 0
	}
	p.AnimationFrame()
	return theme.PieceShake * float32(math.Sin(6*math.Pi*t)*(1-t))
}

// drawRefusal draws the text of a refusal for the king, in the look of a
// toast that the board shows through, over the user's last seconds. It is
// painted after the pieces, whose sway starts its time; taps go through it.
func (b *boardView) drawRefusal(p *ui.Painter, g grid) {
	f := b.refusal
	if f == nil || !f.king || f.start.IsZero() {
		return
	}
	left := refusalStay + refusalFade - p.Now().Sub(f.start)
	if left <= 0 {
		b.refusal = nil
		return
	}
	alpha := float32(1)
	if left <= refusalFade { // at the very start of the fade too: a repaint after no time would not move the clock
		alpha = float32(left) / float32(refusalFade)
		p.AnimationFrame()
	} else {
		p.RepaintAfter(left - refusalFade)
	}
	k := g.k
	key := nameKey{locales.PieceCannotMove(), k} // the text, which follows the language
	l := b.names[key]
	if l == nil {
		l = ui.ShapeText(key.text, s.Of(TextStyle(theme.Text14), s.FontSize(theme.Text14.Size*k), s.LetterSpacing(k)), 0)
		b.names[key] = l
	}
	x, y := g.point(4, 4.5)
	w, h := max(theme.RefusalWidth*k, l.Width+2*theme.Space16*k), theme.RefusalHeight*k
	p.Fill(ui.Rect{X: x - w/2, Y: y - h/2, W: w, H: h}, theme.Toast.Alpha(theme.RefusalOpacity*alpha), theme.RadiusSm*k)
	p.Text(l, x-l.Width/2, y-l.Height/2, theme.Paper.Alpha(alpha))
}

// goHome ends the wait of a held piece, whose move was refused.
func (f *flight) goHome() { f.held, f.start = false, time.Time{} }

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

// mated is how the side to move was left without a move, checkmate or
// stalemate, or ReasonNone.
func mated(n board.Snapshot) rules.Reason {
	if r := n.Status.Reason; n.Status.Over && (r == rules.ReasonCheckmate || r == rules.ReasonStalemate) {
		return r
	}
	return rules.ReasonNone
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
	g := fit(b.skin, ui.Rect{W: box.W, H: box.H})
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
			if b.flight != nil && b.flight.to == h.square {
				b.land()
				b.flight = nil // picked up again on its way
			}
			b.men.Repaint()
		}
		return
	}

	b.press = nil
	if h.dragging {
		b.land() // a move still on its way comes down before the dragged piece takes its place
		b.flight = &flight{to: h.square, pace: userPace, lift: 1, dragged: true, held: ev.Kind == ui.PointerRelease && at.Valid() && at != h.square,
			cell: b.snap.Squares[h.square], fromX: h.x, fromY: h.y, x: h.x, y: h.y}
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

func fit(look *skin.Skin, r ui.Rect) grid {
	w, h := BoardSize(look)
	k := min(r.W/w, r.H/h)
	return grid{k, r.X + (r.W-w*k)/2 + look.Board.Sides*k, r.Y + (r.H-h*k)/2 + look.Board.Top*k}
}

// BoardSize is the size of a board of look, at its own scale.
func BoardSize(look *skin.Skin) (w, h float32) {
	b := look.Board
	return gridWidth + 2*b.Sides, gridHeight + b.Top + b.Bottom + b.Thickness + b.Drop
}

// face is the board without what is seen below it.
func (g grid) face(look *skin.Skin) ui.Rect {
	b := look.Board
	return g.rect(-b.Sides, -b.Top, gridWidth+2*b.Sides, gridHeight+b.Top+b.Bottom)
}

// BoardGrid is where the lines of a Board whose element is r lie: from the
// first line to the last, each way.
func BoardGrid(look *skin.Skin, r ui.Rect) ui.Rect {
	g := fit(look, r)
	return ui.Rect{X: g.x, Y: g.y, W: gridWidth * g.k, H: gridHeight * g.k}
}

// BoardAspect is the board's width for its height, as Board draws it.
func BoardAspect(look *skin.Skin) float32 {
	w, h := BoardSize(look)
	return w / h
}

// point is where a column and a row cross.
func (g grid) point(col, row float32) (x, y float32) {
	return g.x + col*theme.BoardPitch*g.k, g.y + row*theme.BoardPitch*g.k
}

// place is the reverse of point.
func (g grid) place(x, y float32) (col, row float32) {
	return (x - g.x) / (theme.BoardPitch * g.k), (y - g.y) / (theme.BoardPitch * g.k)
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

// drawBoard draws the board and everything on it that stays. counting is
// whether a number stands in the middle of the river.
func (b *boardView) drawBoard(p *ui.Painter, r ui.Rect, counting bool) {
	g := fit(b.skin, r)
	if g.k <= 0 {
		return
	}
	china := b.skin.Board.Porcelain
	if china != nil {
		base := g.face(b.skin)
		base.Y, base.H = base.Y+theme.PorcelainBand*g.k, base.H+(b.skin.Board.Thickness-theme.PorcelainBand)*g.k
		p.Fill(base, china.Base, b.skin.Board.Radius*g.k)
		drawPorcelain(p, g.face(b.skin), g.k, b.skin)
	} else {
		b.drawSlab(p, g)
	}
	b.drawLines(p, g)

	write := func(str string, size, spacing, x, y float32, c s.Color) {
		l := ui.ShapeText(str, s.Of(Font(theme.FamilyKai), s.FontSize(size*g.k), s.FontWeight(s.Medium), s.LetterSpacing(spacing*g.k)), 0)
		p.Text(l, g.x+x*g.k-l.Width/2, g.y+y*g.k-l.Height/2, c)
	}
	if china != nil {
		for i, c := range []string{"楚", "河", "漢", "界"} {
			write(c, theme.PorcelainRiverText, 0, float32(2*i+1)*theme.BoardPitch, 4.5*theme.BoardPitch, b.skin.Board.River)
		}
		if !counting {
			x, y := g.point(4, 4.5)
			drawBlossom(p, x, y, theme.PorcelainBlossom*theme.BoardPitch*g.k, china.Blossom)
			eye := theme.PorcelainBlossom * theme.BoardPitch / 10 * g.k
			p.Fill(disc(x, y, eye), china.BlossomEye, eye)
		}
	} else {
		write("楚 河", theme.BoardRiverText, theme.BoardRiverSpacing, 2*theme.BoardPitch, 4.5*theme.BoardPitch, b.skin.Board.River)
		write("漢 界", theme.BoardRiverText, theme.BoardRiverSpacing, 6*theme.BoardPitch, 4.5*theme.BoardPitch, b.skin.Board.River)
	}
	if b.coordinates {
		numbers := []rune("九八七六五四三二一")
		for i := range numbers {
			n := numbers[i]
			if b.snap.Flipped {
				n = numbers[len(numbers)-1-i]
			}
			write(string(n), theme.BoardNumberText, 0, float32(i)*theme.BoardPitch, gridHeight+b.skin.Board.Numbers, b.skin.Board.Coordinate)
		}
	}
}

// blossom is the five petals of a crab apple, 24 across; sheen is the light
// on the shoulder of a porcelain piece, in the draft's 35 across.
var (
	blossom = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="-12 -12 24 24" fill="currentColor">` +
		petal(0) + petal(72) + petal(144) + petal(216) + petal(288) + `</svg>`))
	sheen = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="-17.5 -17.5 35 35" fill="none" stroke="currentColor" stroke-width="1.6"><path d="M-13-8A15.4 15.4 0 0 1 8-13"/></svg>`))
)

func petal(turn int) string {
	return `<path transform="rotate(` + strconv.Itoa(turn) + `)" d="M0 0Q-8-8-3-10Q-1-11 0-9Q2-12 4-10Q8-6 0 0"/>`
}

// drawBlossom draws the blossom w across around x, y.
func drawBlossom(p *ui.Painter, x, y, w float32, c s.Color) { p.Icon(blossom, disc(x, y, w/2), c) }

// drawPorcelain draws a porcelain board in r, k times its own size: two gold
// lines with a crimson band between them, around the glazed face.
func drawPorcelain(p *ui.Painter, r ui.Rect, k float32, look *skin.Skin) {
	china := look.Board.Porcelain
	in := func(d float32) (ui.Rect, float32) {
		d *= k
		return ui.Rect{X: r.X + d, Y: r.Y + d, W: r.W - 2*d, H: r.H - 2*d}, look.Board.Radius*k - d
	}
	p.FillGradient(r, china.Gold, look.Board.Radius*k)
	band, radius := in(theme.PorcelainGold)
	p.Fill(band, china.Band, radius)
	line, radius := in(theme.PorcelainBand)
	p.FillGradient(line, china.Gold, radius)
	face, radius := in(theme.PorcelainFace)
	p.FillRadialGradient(face, china.Face, radius)
	frame, radius := in(theme.PorcelainFrame)
	p.Border(frame, china.Frame, theme.PorcelainFrameLine*k, radius)
}

// drawSlab draws a wooden board without its lines.
func (b *boardView) drawSlab(p *ui.Painter, g grid) {
	k, look := g.k, b.skin.Board
	const x, y, w, h = -theme.BoardSides, -theme.BoardTop, gridWidth + 2*theme.BoardSides, gridHeight + theme.BoardTop + theme.BoardBottom
	radius := theme.BoardRadius * k
	p.Shadow(g.rect(x, y, w, h+theme.BoardThickness), radius, k, theme.BoardShadowDrop*k, theme.BoardShadowBlur*k, 0, look.Shadow)
	face := g.rect(x, y, w, h)
	side := g.rect(x, y+h-4, w, theme.BoardThickness+4)
	p.FillGradient(side, look.Side, theme.BoardSideRadius*k)
	p.Border(side, look.Edge, k, theme.BoardSideRadius*k)
	p.FillGradient(face, look.Face, radius)
	p.Border(face, look.Edge, theme.BoardEdge*k, radius)
	p.Fill(g.rect(x+5, y+1.2, w-10, theme.BoardHighlight), look.Highlight, 0)
	p.Fill(g.rect(x+1.2, y+5, theme.BoardHighlight, h-10), look.Highlight, 0)
	const in, in2 = theme.BoardFrameInset, theme.BoardFrame2Inset
	p.Border(g.rect(x+in, y+in, w-2*in, h-2*in), look.Frame, theme.BoardFrame*k, 2*k)
	p.Border(g.rect(x+in2, y+in2, w-2*in2, h-2*in2), look.Frame.Alpha(0.6), theme.BoardFrame2*k, 1.5*k)

	const reach, wide = theme.BoardCorner, theme.BoardCornerWidth
	for _, c := range [][4]float32{{x, y, 1, 1}, {x + w, y, -1, 1}, {x, y + h, 1, -1}, {x + w, y + h, -1, -1}} {
		at := func(dx, dy float32) (float32, float32) { return g.x + (c[0]+c[2]*dx)*k, g.y + (c[1]+c[3]*dy)*k }
		bend := func(path *ui.Path, dx0, dy0, dx, dy float32) {
			x0, y0 := at(dx0, dy0)
			x1, y1 := at(dx, dy)
			path.QuadTo(x0, y0, x1, y1)
		}
		metal := (&ui.Path{}).MoveTo(at(0, reach)).LineTo(at(0, 5))
		bend(metal, 0, 0, 5, 0)
		metal.LineTo(at(reach, 0)).LineTo(at(reach, wide)).LineTo(at(wide+3, wide))
		bend(metal, wide, wide, wide, wide+3)
		metal.LineTo(at(wide, reach)).Close()
		p.FillPath(metal, look.Corner)
		p.StrokePath(metal, theme.BoardCornerEdge*k, look.CornerEdge)
		light := (&ui.Path{}).MoveTo(at(1.6, reach-2)).LineTo(at(1.6, 5))
		bend(light, 1.6, 1.6, 5, 1.6)
		p.StrokePath(light.LineTo(at(reach-2, 1.6)), theme.BoardCornerEdge*k, look.CornerLight)
	}
}

// drawLines draws the lines, each with the light along it.
func (b *boardView) drawLines(p *ui.Painter, g grid) {
	line := func(x0, y0, x1, y1, width float32) {
		draw := func(dy float32, c s.Color) {
			x0, y0, x1, y1 := g.x+x0*g.k, g.y+(y0+dy)*g.k, g.x+x1*g.k, g.y+(y1+dy)*g.k
			// A line thinner than a pixel may not be drawn at all.
			if w := max(1, width*g.k); x0 == x1 || y0 == y1 {
				p.Line(x0, y0, x1, y1, w, c)
			} else {
				p.StrokePolyline([][2]float32{{x0, y0}, {x1, y1}}, w, c)
			}
		}
		draw(0.8, b.skin.Board.LineLight)
		draw(0, b.skin.BoardLine)
	}
	const (
		d             = theme.BoardPitch
		gap           = theme.BoardOutlineGap
		near, far     = theme.BoardStartGap, theme.BoardStartEnd
		right, bottom = (rules.Files - 1) * d, (rules.Ranks - 1) * d
	)
	for _, y := range []float32{-gap, bottom + gap} {
		line(-gap, y, right+gap, y, theme.BoardOutline)
	}
	for _, x := range []float32{-gap, right + gap} {
		line(x, -gap, x, bottom+gap, theme.BoardOutline)
	}
	for row := range rules.Ranks {
		line(0, float32(row)*d, right, float32(row)*d, theme.BoardLineWidth)
	}
	for col := range rules.Files {
		x := float32(col) * d
		if col == 0 || col == rules.Files-1 {
			line(x, 0, x, bottom, theme.BoardLineWidth)
			continue
		}
		line(x, 0, x, 4*d, theme.BoardLineWidth)
		line(x, 5*d, x, bottom, theme.BoardLineWidth)
	}
	for _, y := range []float32{0, 7 * d} { // the palaces
		line(3*d, y, 5*d, y+2*d, theme.BoardLineWidth)
		line(5*d, y, 3*d, y+2*d, theme.BoardLineWidth)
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
				line(x+dx*near, y+dy*near, x+dx*far, y+dy*near, theme.BoardStartWidth)
				line(x+dx*near, y+dy*near, x+dx*near, y+dy*far, theme.BoardStartWidth)
			}
		}
	}
}

// drawMen draws the pieces and the marks.
func (b *boardView) drawMen(p *ui.Painter, r ui.Rect) {
	g := fit(b.skin, r)
	if g.k <= 0 {
		return
	}
	if g.k != b.nameScale {
		b.names, b.nameScale = names{}, g.k
	}
	k, snap, marks := g.k, &b.snap, b.skin.Marks
	at := func(sq rules.Square) (x, y float32) {
		col, row := board.ToView(sq, snap.Flipped)
		return g.point(float32(col), float32(row))
	}

	if snap.HasLast && snap.Squares[snap.LastMove.From].Empty() {
		x, y := at(snap.LastMove.From)
		ring(p, x, y, theme.MarkFromRadius*k, theme.MarkFromWidth*k, marks.Last.Alpha(0.8))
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
	// A piece moving is raise up. The piece selected is held as the skin
	// holds it, over its shadow on the board.
	hold := b.skin.Hold
	raise := theme.PieceLift * k
	var lift float32
	grow := float32(1)
	if selected {
		lift, grow = hold.Lift*k, hold.Scale
	}
	sway := b.sway(p) * k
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
			p.Shadow(disc(x, y, theme.PieceRadius*k), theme.PieceRadius*k, hold.ShadowX*k, hold.ShadowY*k, lift, 0, b.skin.Red.Shadow.Color)
			p.Transform(ui.Scaling(grow, grow).Around(x+sway, y-lift), func() { b.drawPiece(p, k, x+sway, y-lift, 0, c) })
		} else {
			b.drawPiece(p, k, x, y, 0, c)
		}
	}

	if snap.HasLast {
		x, y := at(snap.LastMove.To)
		const q, l = theme.MarkLastReach, theme.MarkLastLength
		for _, dx := range []float32{-1, 1} {
			for _, dy := range []float32{-1, 1} {
				cx, cy := x+dx*q*k, y+dy*q*k
				p.StrokePolyline([][2]float32{{cx - dx*l*k, cy}, {cx, cy}, {cx, cy - dy*l*k}}, theme.MarkLastWidth*k, marks.Last)
			}
		}
	}
	if selected {
		x, y := at(snap.Selected)
		kr := k
		if drag == nil && (fly == nil || fly.to != snap.Selected) {
			y -= lift
			kr *= grow
		}
		x += sway
		ring(p, x, y, hold.RingAt*kr, hold.Ring*kr, marks.Selected)
		for _, sq := range snap.Targets {
			x, y := at(sq)
			if snap.Squares[sq].Empty() {
				const r, edge = theme.MarkTargetRadius, theme.MarkTargetEdge / 2
				p.Fill(disc(x, y, (r+edge)*k), marks.TargetEdge, (r+edge)*k)
				p.Fill(disc(x, y, (r-edge)*k), marks.Target, (r-edge)*k)
			} else {
				dashedRing(p, x, y, theme.MarkCaptureRadius*k, theme.MarkCaptureWidth*k, theme.MarkCaptureDash*k, theme.MarkCaptureGap*k, marks.Selected)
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
		up := fly.lift * raise
		if fly.dragged {
			b.drawPiece(p, k, x, y, up, fly.cell)
		} else {
			b.drawPiece(p, k, x, y-up, up, fly.cell)
		}
	}
	if drag != nil {
		x, y := g.point(drag.x, drag.y)
		b.drawPiece(p, k, x, y, theme.PieceLift*k, snap.Squares[drag.square])
	}
	b.drawStamp(p, g)
}

// advance moves the flight to where it is in this frame, and reports whether
// it is still on its way.
func (b *boardView) advance(p *ui.Painter) bool {
	f := b.flight
	if f.start.IsZero() {
		f.start = p.Now()
	}
	if f.held {
		if b.snap.Sending {
			return true // new board data will tell
		}
		if wait := dropWait - p.Now().Sub(f.start); wait > 0 {
			p.RepaintAfter(wait)
			return true
		}
		f.goHome() // no answer
		f.start = p.Now()
	}
	e, pc := p.Now().Sub(f.start), f.pace
	if e >= pc.total() || p.ReduceMotion() {
		b.land()
		return false
	}
	col, row := board.ToView(f.to, b.snap.Flipped)
	to := [2]float32{float32(col), float32(row)}
	switch {
	case e < pc.up: // up off its square, slowing at the top
		t := 1 - float32(e)/float32(pc.up)
		f.x, f.y, f.lift = f.fromX, f.fromY, 1-t*t
	case e < pc.up+pc.across: // across, speeding up, then slowing, as a hand does
		t := float32(e-pc.up) / float32(pc.across)
		left := 1 - t*t*(3-2*t)
		f.x, f.y, f.lift = to[0]+(f.fromX-to[0])*left, to[1]+(f.fromY-to[1])*left, 1
	case e < pc.up+pc.across+pc.down: // down, faster as it falls
		t := float32(e-pc.up-pc.across) / float32(pc.down)
		f.x, f.y, f.lift = to[0], to[1], 1-t*t
	default: // down: it sounds, and the hand is drawn back
		f.x, f.y, f.lift = to[0], to[1], 0
		b.land()
	}
	p.AnimationFrame()
	return true
}

// land tells, once, that the move flying has come down: the sound of a piece
// set down comes as it lands, not as it is lifted.
func (b *boardView) land() {
	if f := b.flight; f != nil && f.move {
		f.move = false
		switch {
		case mated(b.snap) != rules.ReasonNone:
			b.stamp = &stamp{end: mated(b.snap), lost: b.snap.Lost}
		case f.check:
			b.stamp = &stamp{}
		}
		if b.onLand != nil {
			b.onLand(f.check, mated(b.snap))
		}
	}
}

func (b *boardView) drawCheck(p *ui.Painter, k, x, y float32) {
	marks := b.skin.Marks
	ring(p, x, y, theme.MarkCheckRadius*k, theme.MarkCheckWidth*k, marks.Check)
	dashedRing(p, x, y, theme.MarkCheck2Radius*k, theme.MarkCheck2Width*k, theme.MarkCheck2Dash*k, theme.MarkCheck2Dash*k, marks.Check)
}

// name shapes text for the pieces once for each scale.
func (b *boardView) name(str string, size float32) *ui.TextLayout {
	key := nameKey{str, size}
	l := b.names[key]
	if l == nil {
		l = ui.ShapeText(str, s.Of(Font(theme.FamilyKai), s.FontSize(size), s.FontWeight(s.Medium)), 0)
		b.names[key] = l
	}
	return l
}

// drawPiece draws a piece with its middle at x, y, lift above the board.
func (b *boardView) drawPiece(p *ui.Painter, k, x, y, lift float32, c board.Cell) {
	look := &b.skin.Red
	if c.Piece.Color == rules.Black {
		look = &b.skin.Black
	}
	z := float32(theme.PieceRadius) * k
	sh := look.Shadow
	p.Shadow(disc(x, y, z), z, sh.X*k, sh.Y*k+lift*1.4, sh.Blur*k+lift, 0, sh.Color)
	inner := b.drawBlank(p, k, x, y, look, c.Dark)

	china := len(look.Rim.Stops) == 0
	rings, colour, size := theme.PieceRings, look.Ring, float32(theme.PieceText)
	if c.Dark {
		rings, colour = theme.PieceDarkRings, look.HiddenRing
	}
	if china {
		rings, size = theme.PorcelainRings, theme.PorcelainText
	}
	for _, r := range rings {
		c := colour.Alpha(r.Opacity)
		if r.Dash > 0 {
			dashedRing(p, x, y, inner*r.Radius, r.Width*k, r.Dash*k, r.Gap*k, c)
		} else {
			ring(p, x, y, inner*r.Radius, r.Width*k, c)
		}
	}
	if c.Dark {
		dot := z * theme.PieceDot
		if china {
			dot = z * theme.PorcelainDot
			drawBlossom(p, x, y+z/17.5, z*theme.PieceBlossom, look.BlossomLight)
			drawBlossom(p, x, y, z*theme.PieceBlossom, look.Blossom)
		}
		p.Fill(disc(x, y, dot), look.HiddenDot, dot)
		return
	}
	l := b.name(string(pieceNames[c.Piece.Color][c.Piece.Kind-rules.King]), z*size)
	p.Text(l, x-l.Width/2, y-l.Height/2+theme.PieceTextLight*k, look.TextLight)
	p.Text(l, x-l.Width/2, y-l.Height/2, look.Text)
}

// drawBlank draws the piece without its rings and character. It returns the
// radius of the face, which is the whole of a porcelain piece.
func (b *boardView) drawBlank(p *ui.Painter, k, x, y float32, look *skin.Piece, hidden bool) float32 {
	z := float32(theme.PieceRadius) * k
	face := look.Face
	if hidden {
		face = look.HiddenFace
	}
	// the side is the face's circle drawn out downwards, darker at its foot
	t, foot := z*look.Thickness, z*look.Foot
	if foot > 0 {
		p.Fill(ui.Rect{X: x - z, Y: y - z, W: 2 * z, H: 2*z + t}, look.SideEdge, z)
	}
	side := ui.Rect{X: x - z, Y: y - z, W: 2 * z, H: 2*z + t - foot}
	p.Fill(side, look.Side, z)
	if len(look.Rim.Stops) == 0 {
		p.Border(side, look.Line, theme.PorcelainEdge*k, z)
		p.FillRadialGradient(disc(x, y, z), face, z)
		p.Border(disc(x, y, z), look.Line, theme.PorcelainEdge*k, z)
		p.Icon(sheen, disc(x, y, z), look.Sheen)
		return z
	}
	p.FillGradient(disc(x, y, z), look.Rim, z)
	p.Border(disc(x, y, z), look.RimEdge, theme.PieceRimEdge*k, z)
	inner := z * theme.PieceFace
	in := disc(x, y, inner)
	p.FillRadialGradient(in, face, inner)
	const bevel = theme.PieceBevel
	p.InsetShadow(in, inner, bevel*k, bevel*k, k, 0, look.FaceDark)
	p.InsetShadow(in, inner, -bevel*k, -bevel*k, k, 0, look.FaceLight)
	p.Border(in, look.FaceEdge, theme.PieceFaceEdge*k, inner)
	return inner
}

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
