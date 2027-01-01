package component

import (
	"math"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// The mouse on the board (visual spec 3.6.2): a piece that can be picked
// rises a little, and with a piece picked the point it can go to, or the piece
// it can take, is marked more strongly. Which squares answer is read from the
// board data alone, so that nothing is asked of the rules as the mouse moves;
// a move within one square changes nothing and draws nothing.

// aim is what a square shows under the mouse.
type aim uint8

const (
	aimNone aim = iota
	aimPick     // a piece the user can pick: it rises
	aimHeld     // the piece picked: the hand only, it is up already
	aimGo       // where the piece picked can go, or what it can take
)

// hover is what the board shows under the mouse. level is how far the
// feedback of each square has come, 0 to 1: it eases both ways.
type hover struct {
	at     rules.Square
	level  [rules.Squares]float32
	moving bool // a level is not where it belongs
	last   time.Time
	grid   grid
	shape  *ui.Signal[s.CursorShape]
}

// aimAt is what sq shows under the mouse now.
func (b *boardView) aimAt(sq rules.Square) aim {
	n := &b.snap
	if !sq.Valid() || !n.CanMove || n.Sending {
		return aimNone
	}
	dragging := b.press != nil && b.press.dragging
	if n.Selected.Valid() && slices.Contains(n.Targets, sq) {
		return aimGo
	}
	switch {
	case dragging: // a piece carried lights only where it can go
	case sq == n.Selected:
		return aimHeld
	case b.canDrag(sq) && (b.flight == nil || b.flight.to != sq):
		return aimPick
	}
	return aimNone
}

// point takes the square under the mouse, board.NoSquare for none. The same
// square again does nothing.
func (b *boardView) point(sq rules.Square) {
	h := &b.hover
	if sq == h.at {
		return
	}
	was := h.at
	h.at = sq
	b.aimed(was)
}

// carried takes the square under a press that drags, or that ended: what
// answers there differs from what answers the mouse alone.
func (b *boardView) carried(sq rules.Square) {
	was := b.hover.at
	b.hover.at = sq
	b.hover.moving = b.hover.moving || was != sq
	b.aimed(was)
}

// aimed brings the hand and the drawing in step with what is under the mouse,
// after the mouse left was or the board data changed.
func (b *boardView) aimed(was rules.Square) {
	h := &b.hover
	now := b.aimAt(h.at)
	shape := s.CursorDefault
	switch {
	case b.press != nil && b.press.dragging:
		shape = s.CursorGrabbing
	case now != aimNone:
		shape = s.CursorPointer
	}
	if h.shape != nil && h.shape.Peek() != shape {
		h.shape.Set(shape)
	}
	rising := now == aimPick || now == aimGo
	if !rising && (!was.Valid() || h.level[was] == 0) && !h.moving {
		return // nothing shows, and nothing is to show
	}
	h.moving = true
	if b.men.Valid() {
		b.men.Repaint()
	}
}

// ease moves every square's level towards where it belongs, and asks for
// frames until all are there.
func (b *boardView) ease(p *ui.Painter, g grid) {
	h := &b.hover
	if g != h.grid { // the board moved under the mouse: what it was over is not known
		if h.grid.k != 0 {
			h.at = board.NoSquare
		}
		h.grid = g
	}
	if !h.moving {
		return
	}
	now := p.Now()
	step := float32(1)
	if !p.ReduceMotion() {
		if h.last.IsZero() {
			h.last = now
		}
		step = float32(now.Sub(h.last)) / float32(theme.HoverPieceTime)
	}
	h.last = now
	on := aimNone
	if h.at.Valid() {
		on = b.aimAt(h.at)
	}
	still := true
	for i := range h.level {
		want := float32(0)
		if rules.Square(i) == h.at && (on == aimPick || on == aimGo) {
			want = 1
		}
		v := h.level[i]
		if v == want {
			continue
		}
		if d := want - v; float32(math.Abs(float64(d))) <= step {
			v = want
		} else if d > 0 {
			v += step
		} else {
			v -= step
		}
		h.level[i] = v
		still = still && v == want
	}
	if still {
		h.moving, h.last = false, time.Time{}
		return
	}
	p.AnimationFrame()
}

// lifted is how far the feedback of the piece standing on sq has come: 0 for
// the piece picked and for one that can be taken, whose own marks say it.
func (b *boardView) lifted(sq rules.Square) float32 {
	v := b.hover.level[sq]
	if v == 0 || sq == b.snap.Selected || b.snap.Selected.Valid() && slices.Contains(b.snap.Targets, sq) {
		return 0
	}
	return v
}

// listen has the board hear the mouse: where it is while no button is down,
// and that it left. A window that is not the active one shows nothing.
func (b *boardView) listen(men ui.Element) {
	c := ui.Current()
	b.hover.at = board.NoSquare
	b.hover.shape = ui.NewSignal(s.CursorDefault)
	men.Style(s.Cursor(b.hover.shape))
	active := c.WindowActive()
	men.OnPointerMove(func(x, y float32) {
		if !active.Peek() {
			return
		}
		b.point(b.square(x, y))
	})
	men.OnHover(func(in bool) {
		if !in {
			b.point(board.NoSquare)
		}
	})
	ui.Effect(func() {
		if !active.Get() {
			b.point(board.NoSquare)
		}
	})
}

// square is the square at x, y of the pieces' element.
func (b *boardView) square(x, y float32) rules.Square {
	box := b.men.Bounds()
	col, row := fit(b.skin, ui.Rect{W: box.W, H: box.H}).place(x, y)
	return board.FromView(int(math.Round(float64(col))), int(math.Round(float64(row))), b.snap.Flipped)
}

// rise eases the piece under the mouse up and the one it left down, for the
// boards that light one piece at a time (setting up, the handicap).
type rise struct {
	sq, old rules.Square
	v, was  float32
	last    time.Time
}

// to says which square is under the mouse now.
func (r *rise) to(sq rules.Square) {
	if sq == r.sq {
		return
	}
	if r.sq.Valid() {
		r.old, r.was = r.sq, r.v
	}
	r.sq, r.v = sq, 0
}

// step moves both on by the time since the last frame, and asks for another
// until they are there.
func (r *rise) step(p *ui.Painter) {
	step := float32(1)
	if now := p.Now(); !p.ReduceMotion() && !r.last.IsZero() {
		step = float32(now.Sub(r.last)) / float32(theme.HoverPieceTime)
	} else if !p.ReduceMotion() {
		step = 0
	}
	r.v, r.was = min(1, r.v+step), max(0, r.was-step)
	if !r.sq.Valid() {
		r.v = 0
	}
	if (r.v == 1 || !r.sq.Valid()) && r.was == 0 {
		r.last = time.Time{}
		return
	}
	r.last = p.Now()
	p.AnimationFrame()
}

// of is how far the piece on sq is up, 0 to 1.
func (r *rise) of(sq rules.Square) float32 {
	switch sq {
	case r.sq:
		return r.v
	case r.old:
		return r.was
	}
	return 0
}
