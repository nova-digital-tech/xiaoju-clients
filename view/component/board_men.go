package component

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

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
