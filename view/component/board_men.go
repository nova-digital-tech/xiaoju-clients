package component

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// stand is how a skin's pieces stand on a board whose lines are pitch apart,
// in the board's own measure: a face PieceShare of the pitch across.
type stand struct {
	u      float32 // the skin's unit
	r      float32 // the face's radius
	scale  float32 // of a piece off the board, in the skin's units
	depth  float32 // the side below the face
	letter float32 // the character's size, of what the piece's scale alone would make it
}

func standOf(look *skin.Skin, pitch float32) stand {
	u := pitch / theme.BoardPitch * look.Hold.Unit
	r := pitch * theme.PieceShare / 2
	scale := r / (look.Hold.Radius * u)
	return stand{u, r, scale, r * look.Red.Thickness, (1 + (scale-1)*theme.PieceLetterFollow) / scale}
}

// hold is how far up the piece selected goes: less under a piece straight
// above it on the screen, which it must not cover, and in the screen's top row.
func (m stand) hold(look *skin.Skin, pitch float32, top, under bool) float32 {
	most := theme.PieceHoldMost * m.u
	switch {
	case under:
		return min(most, max(0, pitch-2*m.r-m.depth-theme.PieceHoldGap*m.u))
	case top:
		return min(most, look.Hold.Top*m.u)
	}
	return most
}

// picking is the piece just selected being pressed and going up, once.
type picking struct{ start time.Time }

const (
	pickTime = 180 * time.Millisecond // the press and the way up
	glowTime = 175 * time.Millisecond // the glow coming
)

// held is where the piece selected is in this frame: how far up of lift, how
// large, and how much of its glow shows.
func (b *boardView) held(p *ui.Painter, lift float32) (up, scale, glow float32) {
	f := b.pick
	if f == nil {
		return lift, 1, 1
	}
	if f.start.IsZero() {
		f.start = p.Now()
	}
	e := p.Now().Sub(f.start)
	if e >= pickTime || p.ReduceMotion() {
		b.pick = nil
		return lift, 1, 1
	}
	p.AnimationFrame()
	t := float32(e) / float32(pickTime)
	glow = min(1, float32(e)/float32(glowTime))
	slowing := func(t float32) float32 { return 1 - (1-t)*(1-t) } // each of the two parts
	if t < theme.PiecePressAt {
		return 0, 1 - (1-theme.PiecePressScale)*slowing(t/theme.PiecePressAt), glow
	}
	t = slowing((t - theme.PiecePressAt) / (1 - theme.PiecePressAt))
	return lift * t, theme.PiecePressScale + (1-theme.PiecePressScale)*t, glow
}

// drawMen draws the pieces and the marks: the shadows and the glow of the
// piece selected under all the pieces, that piece over the others.
func (b *boardView) drawMen(p *ui.Painter, r ui.Rect) {
	g := fit(b.skin, r)
	if g.k <= 0 {
		return
	}
	if g.k != b.nameScale {
		b.names, b.nameScale = names{}, g.k
	}
	b.ease(p, g)
	still := p.ReduceMotion()
	k, snap, marks := g.k, &b.snap, b.skin.Marks
	pitch := theme.BoardPitch * k
	m := standOf(b.skin, pitch)
	u := m.u
	at := func(sq rules.Square) (x, y float32) {
		col, row := board.ToView(sq, snap.Flipped)
		return g.point(float32(col), float32(row))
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
	if !selected {
		b.pick = nil
	}
	// The last move is not marked while a piece is picked.
	if !selected && snap.HasLast && snap.Squares[snap.LastMove.From].Empty() {
		x, y := at(snap.LastMove.From)
		ring(p, x, y, theme.MarkFromRadius*u, theme.MarkFromWidth*u, marks.Last.Alpha(0.8))
	}
	// A piece moving is raised by the flight. The piece selected is pressed
	// and held up at its own size, over the glow on its point.
	var lift, up float32
	grow, glow := float32(1), float32(1)
	if selected {
		col, row := board.ToView(snap.Selected, snap.Flipped)
		under := row > 0 && !snap.Squares[board.FromView(col, row-1, snap.Flipped)].Empty()
		lift = m.hold(b.skin, pitch, row == 0, under)
		up, grow, glow = b.held(p, lift)
	}
	standing := func(sq rules.Square) (board.Cell, bool) {
		c := snap.Squares[sq]
		if fly != nil && sq == fly.to {
			c = fly.taken
		}
		return c, !c.Empty() && (drag == nil || sq != drag.square)
	}
	half := m.r * theme.PieceShadowFlat
	for i := range snap.Squares {
		sq := rules.Square(i)
		if _, ok := standing(sq); !ok {
			continue
		}
		x, y := at(sq)
		y -= m.depth / 2
		// The shadow is the face's, moved: under the face itself, where it is
		// not painted, the piece is.
		if selected && sq == snap.Selected {
			p.Shadow(ui.Rect{X: x - m.r, Y: y - up - half, W: 2 * m.r, H: 2 * half}, m.r, theme.PieceShadowX*u, up+m.depth+theme.PieceShadowHeldY*u,
				theme.PieceShadowHeldBlur*u, 0, marks.Shadow.Alpha(theme.PieceShadowHeldOpacity))
			continue
		}
		// Under the mouse its shadow is lower and darker.
		down, shade := float32(0), b.skin.Hold.Shade
		if lv := b.lifted(sq); lv > 0 {
			shade += (theme.HoverShadowOpacity - shade) * lv
			if !still {
				down = lv * theme.HoverShadowDown * u
			}
		}
		p.Shadow(ui.Rect{X: x - m.r, Y: y - half, W: 2 * m.r, H: 2 * half}, m.r, theme.PieceShadowX*u, m.depth+theme.PieceShadowY*u+down,
			theme.PieceShadowBlur*u, 0, marks.Shadow.Alpha(shade))
	}
	if selected {
		x, y := at(snap.Selected)
		in := theme.HoldRing * m.scale * u
		out := in + theme.HoldGlow*u + lift*theme.HoldGlowLift
		b.drawGlow(p, x, y, out, theme.HoldGlowOpacity*(1-lift/u*theme.HoldGlowDim)*glow)
		ring(p, x, y, in, theme.HoldRingWidth*u, marks.PickRing.Alpha(theme.HoldRingOpacity*glow))
	}
	kp := m.r / theme.PieceRadius
	sway := b.sway(p) * k
	for i := range snap.Squares {
		sq := rules.Square(i)
		c, ok := standing(sq)
		if !ok || selected && sq == snap.Selected {
			continue
		}
		x, y := at(sq)
		y -= m.depth / 2
		lv := b.lifted(sq)
		if !still {
			y -= lv * theme.HoverPieceUp * u
		}
		b.drawMan(p, kp, m.letter, x, y, 0, false, c)
		if still && lv > 0 {
			p.Fill(disc(x, y, m.r), theme.Paper.Alpha(theme.HoverStillLight*lv), m.r)
		}
	}
	if selected {
		if c, ok := standing(snap.Selected); ok {
			x, y := at(snap.Selected)
			x, y = x+sway, y-m.depth/2-up
			p.Transform(ui.Scaling(grow, grow).Around(x, y), func() { b.drawMan(p, kp, m.letter, x, y, 0, false, c) })
		}
	}

	if selected {
		for _, sq := range snap.Targets {
			x, y := at(sq)
			// Under the mouse, or under the piece carried, the mark is stronger.
			lv := b.hover.level[sq]
			grown := lv
			if still {
				grown = 0
			}
			if snap.Squares[sq].Empty() {
				const r, edge = theme.MarkTargetRadius, theme.MarkTargetEdge / 2
				if lv > 0 {
					p.Fill(disc(x, y, theme.HoverBed*u), theme.MarkMoveBed.Alpha(theme.HoverBedOpacity*lv), theme.HoverBed*u)
				}
				z := u * (1 + (theme.HoverTargetGrow-1)*grown)
				p.Fill(disc(x, y, (r+edge)*z), marks.TargetEdge, (r+edge)*z)
				p.Fill(disc(x, y, (r-edge)*z), marks.Target, (r-edge)*z)
				continue
			}
			// Four corners around the face of a piece that can be taken.
			y -= m.depth / 2
			z := m.scale * u
			wide, ink := theme.MarkCaptureWidth*z, marks.Capture
			if lv > 0 {
				wide += (theme.HoverCaptureWidth - theme.MarkCaptureWidth) * lv * z
				ink = theme.Lit(ink, 1-(1-theme.HoverCaptureDark)*lv)
				z *= 1 - (1-theme.HoverCaptureShrink)*grown
			}
			const q, l = theme.MarkCaptureReach, theme.MarkCaptureReach - theme.MarkCaptureLength
			for _, dx := range []float32{-1, 1} {
				for _, dy := range []float32{-1, 1} {
					p.StrokePolyline([][2]float32{{x + dx*q*z, y + dy*l*z}, {x + dx*q*z, y + dy*q*z}, {x + dx*l*z, y + dy*q*z}}, wide, ink)
				}
			}
		}
	} else if snap.HasLast {
		x, y := at(snap.LastMove.To)
		const q, l = theme.MarkLastReach, theme.MarkLastLength
		for _, dx := range []float32{-1, 1} {
			for _, dy := range []float32{-1, 1} {
				cx, cy := x+dx*q*k, y+dy*q*k
				p.StrokePolyline([][2]float32{{cx - dx*l*u, cy}, {cx, cy}, {cx, cy - dy*l*u}}, theme.MarkLastWidth*u, marks.Last)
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

	// The piece moving and the piece dragged are the board's pieces, carried,
	// their faces as far over their points as those of the pieces standing:
	// how they go is the flight's, as before.
	raise := theme.PieceLift * k
	if fly != nil {
		x, y := g.point(fly.x, fly.y)
		up := fly.lift * raise
		if fly.dragged {
			b.drawMan(p, kp, m.letter, x, y-m.depth/2, up, true, fly.cell)
		} else {
			b.drawMan(p, kp, m.letter, x, y-m.depth/2-up, up, true, fly.cell)
		}
	}
	if drag != nil {
		x, y := g.point(drag.x, drag.y)
		b.drawMan(p, kp, m.letter, x, y-m.depth/2, raise, true, snap.Squares[drag.square])
	}
	b.drawStamp(p, g)
}

// drawGlow draws the jade glow of the piece picked, out from x, y. Its
// colours are made again only when how much of it shows changes.
func (b *boardView) drawGlow(p *ui.Painter, x, y, out, opacity float32) {
	from := b.skin.Marks.Glow.Stops
	if b.glowOf != b.skin || b.glowAt != opacity || len(b.glow) != len(from) {
		b.glow = append(b.glow[:0], from...)
		for i := range b.glow {
			b.glow[i].Color = b.glow[i].Color.Alpha(opacity)
		}
		b.glowOf, b.glowAt = b.skin, opacity
	}
	p.FillRadialGradient(disc(x, y, out), ui.RadialGradient{Stops: b.glow, Radius: out}, out)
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

// drawPiece draws a piece off the board with its middle at x, y, lift above
// what it lies on.
func (b *boardView) drawPiece(p *ui.Painter, k, x, y, lift float32, c board.Cell) {
	b.drawMan(p, k, 1, x, y, lift, true, c)
}

// drawMan draws a piece k times its own size, its character letter times
// that, the middle of its face at x, y. shadow is whether it casts its own,
// lift above what it lies on: a piece standing on a board does not, the board
// draws the shadows of all of them first.
func (b *boardView) drawMan(p *ui.Painter, k, letter, x, y, lift float32, shadow bool, c board.Cell) {
	look := &b.skin.Red
	if c.Piece.Color == rules.Black {
		look = &b.skin.Black
	}
	z := float32(theme.PieceRadius) * k
	if shadow {
		sh := look.Shadow
		p.Shadow(disc(x, y, z), z, sh.X*k, sh.Y*k+lift*1.4, sh.Blur*k+lift, 0, sh.Color)
	}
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
	l := b.name(string(pieceNames[c.Piece.Color][c.Piece.Kind-rules.King]), z*size*letter)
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
