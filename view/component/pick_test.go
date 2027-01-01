package component

import (
	"image"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core/settings"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// The sizes of a piece on a board are those of the Design System (piece and
// selection 组合一): a face 82% of the pitch across, in both skins, and the
// piece selected up by 4, less under a piece.
func TestStand(t *testing.T) {
	near := func(what string, got, want float32) {
		t.Helper()
		if math.Abs(float64(got-want)) > 0.005 {
			t.Errorf("%s is %v, want %v", what, got, want)
		}
	}
	for _, c := range []struct {
		id                              string
		pitch                           float32
		face, under, top, depth, letter float32
	}{
		{settings.SkinPavilion, 35, 28.70, 2.20, 4, 3.30, 0.9754},
		{settings.SkinChunxiao, 36, 29.52, 3.49, 4, 2.19, 0.9737},
	} {
		look := skin.Of(c.id)
		for _, k := range []float32{1, 0.86, 1.7} {
			pitch := theme.BoardPitch * k
			m := standOf(look, pitch)
			z := pitch / c.pitch // the draft's units
			near(c.id+": the face", 2*m.r/z, c.face)
			near(c.id+": the side", m.depth/z, c.depth)
			near(c.id+": the character", m.letter*m.scale, c.letter)
			near(c.id+": up in the open", m.hold(look, pitch, false, false)/z, 4)
			near(c.id+": up under a piece", m.hold(look, pitch, false, true)/z, c.under)
			near(c.id+": up under a piece in the top row", m.hold(look, pitch, true, true)/z, c.under)
			near(c.id+": up in the top row", m.hold(look, pitch, true, false)/z, c.top)
		}
	}
}

// changed reports whether the picture differs around p, r each way.
func changed(a, b *image.RGBA, p ui.Point, r float32) bool {
	for y := int(p.Y - r); y <= int(p.Y+r); y++ {
		for x := int(p.X - r); x <= int(p.X+r); x++ {
			if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
				return true
			}
		}
	}
	return false
}

// raised reports whether the piece that stands at p in bare is up above it in
// im: the top of its face is that much higher, and no higher.
func raised(bare, im *image.RGBA, p ui.Point, m stand, up float32) bool {
	top := p.Y - m.depth/2 - m.r
	face := bare.RGBAAt(int(p.X), int(top+3))
	like := func(y float32) bool {
		c := im.RGBAAt(int(p.X), int(y))
		near := func(a, b uint8) bool { return max(a, b)-min(a, b) <= 8 }
		return near(c.R, face.R) && near(c.G, face.G) && near(c.B, face.B)
	}
	return like(top-up+3) && !like(top-up-2)
}

// The piece picked is pressed and taken up once and then lies still, over a
// jade glow on its point; the last move's marks are away meanwhile; nothing
// of it is left when it is put back, and no box is ever drawn around it.
func TestBoardPick(t *testing.T) {
	for _, id := range []string{settings.SkinPavilion, settings.SkinChunxiao} {
		b := startXiangqi(t, 644, 762, rules.StartFEN)
		look := skin.Of(id)
		b.skin.Set(look)
		b.Frame()
		k := fit(look, ui.Rect{W: b.w, H: b.h}).k
		pitch := theme.BoardPitch * k
		m := standOf(look, pitch)
		b.move(rules.Move{From: square(t, "h2"), To: square(t, "e2")})
		b.Advance(time.Second)
		b.move(rules.Move{From: square(t, "h9"), To: square(t, "g7")})
		b.Advance(time.Second)
		last := b.at("g7")
		corner := ui.Point{X: last.X + theme.MarkLastReach*k, Y: last.Y + pitch/2 - 3*m.u}
		wantColour(t, b.Tester, id+": the last move", corner.X, corner.Y, look.Marks.Last)
		bare := b.Image()

		// b2 has nothing above it: all the way up.
		at := b.at("b2")
		b.ClickAt(at)
		if !b.FrameRequested() {
			t.Errorf("%s: the piece picked is not taken up in time", id)
		}
		b.Advance(pickTime / 4)
		if raised(bare, b.Image(), at, m, m.hold(look, pitch, false, false)) || !b.FrameRequested() {
			t.Errorf("%s: the piece picked is up before it was pressed", id)
		}
		b.Advance(pickTime)
		if b.FrameRequested() {
			t.Fatalf("%s: the board is painted again and again while a piece is picked", id)
		}
		up := m.hold(look, pitch, false, false)
		if !raised(bare, b.Image(), at, m, up) {
			t.Errorf("%s: the piece picked is not %v up", id, up)
		}
		// The glow is around the point, not around the piece: as far left of
		// the point as right of it, on the point's own row.
		im := b.Image()
		out := theme.HoldRing*m.scale*m.u + theme.HoldGlow*m.u/2
		l, r := im.RGBAAt(int(at.X-out), int(at.Y)), im.RGBAAt(int(at.X+out), int(at.Y))
		if l.G <= l.R || l.G <= bare.RGBAAt(int(at.X-out), int(at.Y)).G || r.G <= r.R {
			t.Errorf("%s: no jade glow beside the point: %v and %v", id, l, r)
		}
		if got := im.RGBAAt(int(at.X), int(at.Y+out)); got.G <= got.R {
			t.Errorf("%s: the glow went up with the piece: %v below the point", id, got)
		}
		// No box: the upper corners of the piece's cell are as they were. Its
		// soft shadow falls on the lower ones.
		for _, dx := range []float32{-1, 1} {
			c := ui.Point{X: at.X + dx*pitch*0.47, Y: at.Y - pitch*0.47}
			if changed(bare, im, c, 1) {
				t.Errorf("%s: something is drawn at the corner %v of the cell of the piece picked", id, c)
			}
		}
		// Where it can go, and what it can take, in the corners around that.
		dot := b.at("b5")
		wantColour(t, b.Tester, id+": a point it can go to", dot.X, dot.Y, look.Marks.Target)
		wantColour(t, b.Tester, id+": the dot's edge", dot.X+theme.MarkTargetRadius*m.u, dot.Y, look.Marks.TargetEdge)
		take, z := b.at("b9"), m.scale*m.u
		wantColour(t, b.Tester, id+": a piece it can take", take.X-theme.MarkCaptureReach*z, take.Y-m.depth/2-theme.MarkCaptureReach*z+z, look.Marks.Capture)
		if changed(bare, im, ui.Point{X: take.X - theme.MarkCaptureReach*z, Y: take.Y - m.depth/2}, 1) {
			t.Errorf("%s: a ring around the piece that can be taken", id)
		}
		if !changed(bare, im, corner, 1) {
			t.Errorf("%s: the last move is marked while a piece is picked", id)
		}

		// The keyboard rings nothing on the board.
		b.Key(0, ui.KeyTab)
		b.Frame()
		if changed(im, b.Image(), ui.Point{X: b.w / 2, Y: b.h / 2}, b.w/2-1) {
			t.Errorf("%s: Tab changed the board's picture", id)
		}

		// Another piece: the first is as it was. b0 is under b2: less high.
		b.ClickAt(b.at("c3"))
		b.Advance(time.Second)
		if changed(bare, b.Image(), at, pitch*0.49) {
			t.Errorf("%s: something of the first piece picked is left", id)
		}
		b.ClickAt(b.at("c3"))          // put back
		b.MoveTo(ui.Point{X: 1, Y: 1}) // off the piece, which would rise under the mouse
		b.Advance(time.Second)
		if b.snap.Peek().Selected.Valid() {
			t.Fatalf("%s: the piece is still picked", id)
		}
		if changed(bare, b.Image(), ui.Point{X: b.w / 2, Y: b.h / 2}, b.w/2-1) {
			t.Errorf("%s: the board is not as it was once nothing is picked", id)
		}

		// Under a piece straight above it on the screen, and in the screen's top
		// row, which are others when the board is turned.
		for _, c := range []struct {
			name       string
			flipped    bool
			top, under bool
		}{{"a0", false, false, true}, {"a1", false, false, false}, {"a1", true, false, true}, {"a0", true, true, false}} {
			b := startXiangqi(t, 644, 762, "3k5/9/9/9/9/9/9/9/R8/R3K4 w - - 0 1")
			b.skin.Set(look)
			sn := b.core.Snapshot()
			sn.Flipped = c.flipped
			b.snap.Set(sn)
			b.Frame()
			bare := b.Image()
			sn.Selected = square(t, c.name)
			b.snap.Set(sn)
			b.Advance(time.Second)
			if up := m.hold(look, pitch, c.top, c.under); !raised(bare, b.Image(), b.at(c.name), m, up) {
				t.Errorf("%s flipped %v: %s is not %v up", id, c.flipped, c.name, up)
			}
		}

		// With less motion it is up at once.
		b = startXiangqi(t, 644, 762, rules.StartFEN)
		b.skin.Set(look)
		b.SetReduceMotion(true)
		b.Frame()
		bare = b.Image()
		b.ClickAt(b.at("b2"))
		b.Frame()
		if b.FrameRequested() || !raised(bare, b.Image(), b.at("b2"), m, up) {
			t.Errorf("%s: the piece picked is moved with reduced motion", id)
		}
	}
}

// A piece picked and then moved goes as every move does: it leaves its point
// at once, the glow with it, and comes down once.
func TestBoardPickThenMove(t *testing.T) {
	b := startXiangqi(t, 644, 762, rules.StartFEN)
	b.Frame()
	bare := b.Image()
	b.ClickAt(b.at("h2"))
	b.Advance(pickTime / 2) // still going up
	b.ClickAt(b.at("e2"))
	b.Frame()
	if b.piece(b.at("h2")) {
		t.Error("the piece picked stays on its point as it moves")
	}
	b.Advance(userPace.total() / 2)
	k := fit(b.skin.Peek(), ui.Rect{W: b.w, H: b.h}).k
	out := b.at("h2")
	out.X -= theme.PieceRadius * k * 1.2 // left of it: its shadow fell to the right
	if changed(bare, b.Image(), out, 1) {
		t.Error("the glow stays while the piece moves")
	}
	b.Advance(userPace.total() + 100*time.Millisecond)
	if b.land != 1 || b.FrameRequested() || !b.piece(b.at("e2")) {
		t.Errorf("the move came down %d times, frames asked %v", b.land, b.FrameRequested())
	}
}
