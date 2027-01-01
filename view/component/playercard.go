package component

import (
	"math"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// DrawAvatarFrame draws what is under the picture of an avatar on a plate, in
// the frame's square r: its shadow, and its face with the outer ring.
func DrawAvatarFrame(p *ui.Painter, r ui.Rect, c skin.PlateAvatar) {
	p.Fill(ui.Rect{X: r.X, Y: r.Y + theme.PlateAvatarDrop, W: r.W, H: r.H}, c.Shadow, r.H/2)
	p.Fill(r, c.Face, r.H/2)
	p.Border(r, c.Edge, theme.PlateAvatarEdge, r.H/2)
}

// DrawAvatarLight draws what is over the picture: the inner ring and the
// light on the frame's upper edge.
func DrawAvatarLight(p *ui.Painter, r ui.Rect, c skin.PlateAvatar) {
	x, y, out := r.X+r.W/2, r.Y+r.H/2, r.W/2
	ring(p, x, y, out-theme.PlateAvatarIn, theme.PlateAvatarEdge, c.Inner)
	const from, to, steps = 220.5 * math.Pi / 180, 311.5 * math.Pi / 180, 24
	arc := make([][2]float32, steps+1)
	for i := range arc {
		sin, cos := math.Sincos(from + (to-from)*float64(i)/steps)
		arc[i] = [2]float32{x + (out-theme.PlateAvatarArc)*float32(cos), y + (out-theme.PlateAvatarArc)*float32(sin)}
	}
	p.StrokePolyline(arc, 1.6, c.Light)
}

// DrawInfoBadge draws the round badge with an i around x, y: the player's
// card can be opened.
func DrawInfoBadge(p *ui.Painter, x, y, radius float32, c skin.PlateAvatar) {
	p.Fill(disc(x, y+1, radius+0.85), c.Shadow, radius+0.85)
	p.Fill(disc(x, y, radius), c.Badge, radius)
	ring(p, x, y, radius+0.6, 1.15, c.BadgeEdge)
	p.Fill(disc(x, y-3, 1.08), c.BadgeInk, 1.08)
	p.Line(x-1.4, y-0.4, x+0.05, y-0.4, 1.65, c.BadgeInk)
	p.Line(x+0.05, y-1.2, x+0.05, y+3.6, 1.65, c.BadgeInk)
	p.Line(x-1.9, y+3.6, x+2, y+3.6, 1.65, c.BadgeInk)
}

// CardShape is how the player card lies by the plate it opens from.
type CardShape struct {
	Wide  bool    // B: the plate's edge goes on around it; else C, a card of its own
	Up    bool    // it is over the plate
	Arrow float32 // C's arrow, from the card's left, in its own units
	Scale float32 // how large it is shown
	Head  float32 // the room of the player's whole name over the title, 0 for none
}

// DrawPlayerCard draws the face of the player card in r (visual spec 3.16):
// joined to the plate (B) or with an arrow to the avatar (C), the short lines
// beside its title, the line under it and those between the four counts.
func DrawPlayerCard(p *ui.Painter, r ui.Rect, c skin.PlayerCard, v CardShape) {
	const edge = 1.2
	near := r.Y // the side at the plate
	if v.Up {
		near = r.Y + r.H
	}
	if !v.Wide {
		p.Shadow(r, c.Radius, 0, 5, 5, 0, theme.PlayerCardShadow)
	}
	p.Fill(r, c.Bg, c.Radius)
	p.Border(r, c.Edge, edge, c.Radius)
	if v.Wide {
		// Square where it meets the plate, and open there.
		y := near
		if v.Up {
			y -= theme.PlayerCardJoined
		}
		p.Fill(ui.Rect{X: r.X, Y: y, W: r.W, H: theme.PlayerCardJoined}, c.Bg, 0)
		p.Line(r.X+edge/2, y, r.X+edge/2, y+theme.PlayerCardJoined, edge, c.Edge)
		p.Line(r.X+r.W-edge/2, y, r.X+r.W-edge/2, y+theme.PlayerCardJoined, edge, c.Edge)
	} else {
		const in = 4
		p.Border(ui.Rect{X: r.X + in, Y: r.Y + in, W: r.W - 2*in, H: r.H - 2*in}, c.Line, 0.7, theme.PlayerCardKeyRadius)
		const d = theme.PlayerCardArrow
		tip := near - d
		if v.Up {
			tip = near + d
		}
		x := r.X + v.Arrow
		var arrow ui.Path
		arrow.MoveTo(x-d, near)
		arrow.LineTo(x, tip)
		arrow.LineTo(x+d, near)
		p.FillPath(arrow.Close(), c.Bg)
		p.StrokePolyline([][2]float32{{x - d, near}, {x, tip}, {x + d, near}}, edge, c.Edge)
	}
	mid, top := r.X+r.W/2, r.Y+v.Head
	for _, side := range []float32{-1, 1} {
		p.Line(mid+side*45, top+23, mid+side*65, top+23, 1, c.Edge)
	}
	p.Line(r.X+16, top+theme.PlayerCardHead, r.X+r.W-16, top+theme.PlayerCardHead, 1, c.Line)
	for i := 1; i < 4; i++ {
		x := r.X + theme.PlayerCardColumns + (r.W-2*theme.PlayerCardColumns)*float32(i)/4
		p.Line(x, top+58, x, top+96, 1, c.Line)
	}
}
