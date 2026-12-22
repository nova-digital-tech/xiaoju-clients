package component

import (
	"math"

	s "github.com/egoist/mygo/style"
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

// cut ends a stroke between two points of a polyline.
var cut = [2]float32{float32(math.NaN()), float32(math.NaN())}

// DrawPlayerCard draws the face of the player card in r: its two lines, and
// the frets in three corners where the skin has no crab apple. The close key
// is in the fourth.
func DrawPlayerCard(p *ui.Painter, r ui.Rect, c skin.PlayerCard) {
	p.FillGradient(r, ui.LinearGradient{From: c.From, To: c.To, Angle: 167}, c.Radius)
	p.Border(r, c.Edge, 1.4, c.Radius)
	const in = 5
	p.Border(ui.Rect{X: r.X + in, Y: r.Y + in, W: r.W - 2*in, H: r.H - 2*in}, c.Inner, 1, c.Radius-theme.PlayerCardInnerInset)
	if c.Branch.A > 0 {
		return
	}
	const at = 10
	fret := [][2]float32{{0, 16}, {0, 0}, {16, 0}, cut, {4, 11}, {4, 4}, {11, 4}, {11, 8}, {8, 8}}
	stroke(p, r.X+at, r.Y+at, 1, 1, fret, c.Edge)
	stroke(p, r.X+at, r.Y+r.H-at, 1, -1, fret, c.Edge)
	stroke(p, r.X+r.W-at, r.Y+r.H-at, -1, -1, fret, c.Edge)
}

// stroke draws line from x, y, turned over where sx or sy is -1.
func stroke(p *ui.Painter, x, y, sx, sy float32, line [][2]float32, c s.Color) {
	at := make([][2]float32, len(line))
	for i, q := range line {
		at[i] = [2]float32{x + sx*q[0], y + sy*q[1]}
	}
	p.StrokePolyline(at, 1.15, c)
}

// The branch and the leaves of the crab apple at the left of the avatar, and
// turned over at its right.
var (
	branches = mirrored(`fill="none" stroke="currentColor" stroke-width="1.1" stroke-linecap="round"`, `M-42 20Q-22 17 6-20M-17 6Q-30 3-33-5M-7-5Q0 0 13-3`)
	leaves   = mirrored(`fill="currentColor"`, `M-24 3q-1-13-13-17Q-37-2-24 3M-8-6Q4 4 16-4Q6-10-8-6`)
)

const branchHalf = 46

func mirrored(look, d string) (out [2]*ui.SVG) {
	for i, turn := range []string{"1 1", "-1 1"} {
		out[i] = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="-46 -46 92 92" ` + look + `><path transform="scale(` + turn + `)" d="` + d + `"/></svg>`))
	}
	return out
}

// DrawCardAvatar draws the frame of the player card's avatar, radius across
// from x, y, and the ornaments at its sides.
func DrawCardAvatar(p *ui.Painter, x, y, radius float32, c skin.PlayerCard) {
	p.Fill(disc(x, y, radius), c.Frame, radius)
	ring(p, x, y, radius, 1.3, c.Edge)
	if c.Branch.A > 0 {
		for i, side := range []float32{-1, 1} {
			cx, cy := x+side*67, y+10
			p.Icon(branches[i], disc(cx, cy, branchHalf), c.Branch)
			p.Icon(leaves[i], disc(cx, cy, branchHalf), c.Leaf)
			for _, b := range []struct {
				x, y, scale float32
				petal       s.Color
			}{{-16, 5, 0.83, c.Petal}, {5, -19, 0.52, c.PetalLight}} {
				bx, by, eye := cx-side*b.x, cy+b.y, 2.3*b.scale
				drawBlossom(p, bx, by, 24*b.scale, b.petal)
				p.Fill(disc(bx, by, eye), c.Eye, eye)
			}
		}
		return
	}
	for _, side := range []float32{-1, 1} {
		stroke(p, x, y+1, side, 1, [][2]float32{{48, 0}, {62, 0}, {66, -4}, {70, 0}, {66, 4}, {62, 0}, cut, {70, 0}, {99, 0}, cut, {76, -4}, {89, -4}, cut, {76, 4}, {89, 4}}, c.Edge.Alpha(0.68))
	}
}

// DrawCardRing draws the ring at the edge of the avatar's picture.
func DrawCardRing(p *ui.Painter, r ui.Rect, c skin.PlayerCard) {
	p.Border(grownBy(r, 0.75), c.Ring, 1.5, r.H/2+0.75)
}

func grownBy(r ui.Rect, d float32) ui.Rect {
	return ui.Rect{X: r.X - d, Y: r.Y - d, W: r.W + 2*d, H: r.H + 2*d}
}

// DrawCardRule draws the line under the player's rank, with a small lozenge
// in its middle.
func DrawCardRule(p *ui.Painter, r ui.Rect, c skin.PlayerCard) {
	x, y := r.X+r.W/2, r.Y+r.H/2
	p.Line(r.X, y, x-9, y, 1, c.Line)
	p.Line(x+9, y, r.X+r.W, y, 1, c.Line)
	p.StrokePolyline([][2]float32{{x, y - 4}, {x + 4, y}, {x, y + 4}, {x - 4, y}, {x, y - 4}}, 1, c.Edge)
}
