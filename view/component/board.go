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
//
// input, which may be nil, is for a board whose taps do not always go to the
// same place: a number, read as a signal, that the page changes whenever what
// the board's taps mean changes (a game and its sandbox on one board, a
// sandbox opened anew or reset), and never sets back to an earlier value. A
// press belongs to the number it began under: when the number changes, the
// press ends there, with no tap, and what is left of it (its moves, its
// release) is dropped, whatever the board shows by then. What the board shows
// cannot tell: a sandbox begins as the very position of its game.
func Board(data func() board.Snapshot, look func() *skin.Skin, coordinates func() bool, onTap func(rules.Square), onLift func(board.Call), onLand func(check bool, mate rules.Reason), onRefuse func(), input func() int) ui.Element {
	return GameBoard(data, look, coordinates, onTap, onLift, onLand, onRefuse, nil, input)
}

// GameBoard is a Board of a game with a clock: while left gives a number above
// zero, the user's last seconds, it stands on the river, over the pieces.
func GameBoard(data func() board.Snapshot, look func() *skin.Skin, coordinates func() bool, onTap func(rules.Square), onLift func(board.Call), onLand func(check bool, mate rules.Reason), onRefuse func(), left func() int, input func() int) ui.Element {
	b := &boardView{onTap: onTap, onLift: onLift, onLand: onLand, onRefuse: onRefuse, input: input}
	b.hover.at = board.NoSquare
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
		// The board is not a stop of the keyboard, and never ringed: what is
		// picked shows on the board itself.
		men := ui.Box().Ref(&b.men).Label(locales.Board).FocusRing(false).Style(fill).Draw(b.drawMen)
		if onTap != nil {
			men.OnPointer(b.pointer)
			b.listen(men)
			if input != nil {
				b.epoch = ui.Untrack(input)
				ui.Effect(func() { b.turned(input()) })
			}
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

	// input is Board's; epoch is its value as last seen, under which a press
	// begins.
	input func() int
	epoch int

	press   *press
	flight  *flight
	stamp   *stamp
	refusal *refusal
	pick    *picking
	hover   hover
	shown   bool // the first board data came

	glow   []ui.GradientStop // of the piece picked, at glowAt of its opacity in glowOf
	glowOf *skin.Skin
	glowAt float32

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
	epoch          int // boardView.epoch when it began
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
	if b.press != nil && (n.Flipped != old.Flipped || // its square is elsewhere now
		b.press.dragging && (!b.canDrag(b.press.square) || n.Squares[b.press.square] != old.Squares[b.press.square])) {
		b.cancel() // the piece is no longer the user's to move
	}
	if n.Selected != old.Selected {
		b.refusal, b.pick = nil, nil
		if b.shown && n.Selected.Valid() {
			b.pick = &picking{} // pressed and taken up, once
		}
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
	// What the mouse is over may answer differently now, or be another square.
	if n.Flipped != old.Flipped {
		b.hover.at = board.NoSquare
	}
	b.aimed(b.hover.at)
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

// turned takes the page's number of what the board's taps mean (Board's
// input). A new one ends the press there is.
func (b *boardView) turned(epoch int) {
	if epoch != b.epoch {
		b.epoch = epoch
		b.cancel()
	}
}

// cancel ends the press there is with no tap: the piece it carried is back on
// its square, and the hand is what the mouse alone has. A move on its way, a
// piece picked and the marks of the last move are the board data's, and stay.
func (b *boardView) cancel() {
	if b.press == nil {
		return
	}
	b.press = nil
	if b.hover.shape != nil { // a board that takes taps
		b.aimed(b.hover.at)
	}
	b.men.Repaint()
}

func (b *boardView) pointer(ev ui.PointerEvent) {
	if ev.Button != 0 {
		return
	}
	// The number may have changed since the last frame: the effect that
	// follows it has not run yet then.
	if b.input != nil {
		b.turned(ui.Untrack(b.input))
	}
	box := b.men.Bounds()
	g := fit(b.skin, ui.Rect{W: box.W, H: box.H})
	x, y := g.place(ev.X, ev.Y)
	at := board.FromView(int(math.Round(float64(x))), int(math.Round(float64(y))), b.snap.Flipped)
	// A finger leaves nothing of the mouse's behind, and shows none of it.
	over := at
	if ev.Pointer == ui.PointerTouch || ev.Kind == ui.PointerCancel {
		over = board.NoSquare
	}
	if ev.Kind == ui.PointerPress {
		b.press = &press{square: at, startX: ev.X, startY: ev.Y, x: x, y: y, epoch: b.epoch}
		b.point(over)
		return
	}
	h := b.press
	if h == nil {
		return
	}
	if h.epoch != b.epoch { // turned has ended it already; this holds whatever comes to set epoch
		b.cancel()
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
			b.carried(over)
			b.men.Repaint()
		}
		return
	}

	b.press = nil
	b.carried(over)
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
