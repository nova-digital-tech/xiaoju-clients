package component

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// The seals pressed on the board as a move lands: 將軍 for check, 絕殺 for
// checkmate. Their characters are traditional in every language, as the
// pieces' are.
const (
	stampCheck = "將軍"
	stampMate  = "絕殺"

	stampPress  = 120 * time.Millisecond // down from larger and half clear
	stampSettle = 100 * time.Millisecond // a small rebound
	stampFade   = 250 * time.Millisecond
	// StampCheckStay and StampMateStay are how long each stays before it fades.
	StampCheckStay = 700 * time.Millisecond
	StampMateStay  = 1200 * time.Millisecond
	// StampMateTime is from the landing of a checkmate to the end of its seal:
	// a page shows the result after it.
	StampMateTime = stampPress + stampSettle + StampMateStay
)

// stamp is a seal on the board, from start on.
type stamp struct {
	mate, lost bool // lost: the user was checkmated, and the seal has the colour of a loss
	start      time.Time
}

// drawStamp draws the seal of this frame and ends it when its time is over.
// It is part of the men's drawing, so taps go through it to the pieces.
func (b *boardView) drawStamp(p *ui.Painter, g grid) {
	st := b.stamp
	if st == nil {
		return
	}
	if st.start.IsZero() {
		st.start = p.Now()
	}
	stay := StampCheckStay
	if st.mate {
		stay = StampMateStay
	}
	e := p.Now().Sub(st.start)
	scale, alpha := float32(1), float32(1)
	switch still := stampPress + stampSettle; {
	case e >= still+stay+stampFade || p.ReduceMotion() && e >= still+stay:
		b.stamp = nil
		return
	case p.ReduceMotion() || e >= still && e < still+stay:
		p.RepaintAfter(still + stay - e)
	case e < stampPress:
		t := float32(e) / float32(stampPress)
		scale, alpha = 1.7-0.7*t, 0.5+0.5*t
		p.AnimationFrame()
	case e < still:
		t := float64(e-stampPress) / float64(stampSettle)
		scale = 1 - 0.05*float32(math.Sin(math.Pi*t))
		p.AnimationFrame()
	default:
		alpha = 1 - float32(e-still-stay)/float32(stampFade)
		p.AnimationFrame()
	}
	// Places are in columns and rows of the view: a turned board keeps them.
	if st.mate {
		face := theme.SealRed
		if st.lost {
			face = b.skin.Seals[1]
		}
		x, y := g.point(theme.StampMateCol, theme.StampMateRow)
		p.Transform(ui.Rotation(-3).Then(ui.Scaling(scale, scale)).Around(x, y), func() {
			drawStone(p, x, y, theme.StampMateHeight*g.k, face.Alpha(alpha), b.skin.Seal.Alpha(alpha), b.stampName)
		})
		return
	}
	x, y := g.point(theme.StampCheckCol, theme.StampCheckRow)
	p.Transform(ui.Rotation(-4).Then(ui.Scaling(scale, scale)).Around(x, y), func() {
		drawSplash(p, x, y, theme.StampCheckHeight*g.k, theme.SealRed, b.skin.Seal.Alpha(alpha), alpha, b.stampName)
	})
}

// drawStone draws the seal of an uneven upright stone (seal.html, sealStone)
// h high with its middle at x, y: the face, an inner line broken in places and
// two characters one over the other.
// shortcut: smooth edges, the draft's noise filter is not drawn; roughen them as the result seal does if it looks too clean.
func drawStone(p *ui.Painter, x, y, h float32, face, paper s.Color, shape func(string, float32) *ui.TextLayout) {
	k := h / 120 // the draft's box is 86 by 120
	stone := func(scale float32) *ui.Path {
		at := func(px, py float32) (float32, float32) {
			return x + (px-41.5)*scale*k, y + (py-60.5)*scale*k
		}
		pa := &ui.Path{}
		pa.MoveTo(at(41, 5))
		for _, c := range [][6]float32{
			{58, 2, 70, 13, 71, 33}, {72, 48, 79, 57, 78, 78}, {77, 101, 62, 117, 42, 116},
			{22, 115, 8, 101, 9, 77}, {10, 59, 5, 50, 11, 32}, {15, 16, 26, 7, 41, 5},
		} {
			x1, y1 := at(c[0], c[1])
			x2, y2 := at(c[2], c[3])
			x3, y3 := at(c[4], c[5])
			pa.CubeTo(x1, y1, x2, y2, x3, y3)
		}
		return pa.Close()
	}
	p.FillPath(stone(1), face)
	p.StrokePath(stone(0.86).Dash(0, 60*k, 4*k, 44*k, 3*k, 80*k, 6*k, 36*k, 4*k, 500*k), 1.5*k, paper)
	stampText(p, stampMate, x, y+2.5*k, 38*k, 40*k, paper, shape)
}

// drawSplash draws the seal of spilt ink (seal.html, sealSplash) h high with
// the middle of its body at x, y: a pale ring, the body with lumps on one
// side, drops flying that way, and two characters one over the other. It is
// the same every time.
// shortcut: the pale ring is two flat shapes, not blurred, and the edges are smooth; MyGo has no filter for either.
func drawSplash(p *ui.Painter, x, y, h float32, ink, paper s.Color, alpha float32, shape func(string, float32) *ui.TextLayout) {
	const turn, toward = 2 * math.Pi, 0.55 // toward: where the drops fly, in radians
	k := h / 200                           // the draft's box is 210 by 200, the body's middle at 92, 100
	seed := uint32(58)
	r := func() float64 {
		seed = seed*1664525 + 1013904223
		return float64(seed) / (1 << 32)
	}
	// blob is a closed curve through n points around cx, cy, each rx, ry away
	// give or take amp.
	blob := func(cx, cy, rx, ry float64, n int, amp float64) *ui.Path {
		pts := make([][2]float32, n)
		t0 := r() * turn
		for i := range pts {
			a := t0 + float64(i)/float64(n)*turn + (r()-0.5)*0.25
			d := 1 + (r()-0.5)*amp
			pts[i] = [2]float32{x + float32(cx+math.Cos(a)*rx*d)*k, y + float32(cy+math.Sin(a)*ry*d)*k}
		}
		mid := func(a, b [2]float32) (float32, float32) { return (a[0] + b[0]) / 2, (a[1] + b[1]) / 2 }
		pa := &ui.Path{}
		pa.MoveTo(mid(pts[n-1], pts[0]))
		for i, pt := range pts {
			mx, my := mid(pt, pts[(i+1)%n])
			pa.QuadTo(pt[0], pt[1], mx, my)
		}
		return pa.Close()
	}
	tx, ty := math.Cos(toward), math.Sin(toward)
	p.FillPath(blob(0, 0, 58, 68, 9, 0.34), ink.Alpha(0.16*alpha))
	p.FillPath(blob(tx*12, ty*12, 54, 62, 8, 0.36), ink.Alpha(0.18*alpha))
	body := ink.Alpha(alpha)
	p.FillPath(blob(0, 0, 40, 54, 9, 0.2), body)
	for range 5 {
		a, d := toward+(r()-0.5)*2.2, 0.6+r()*0.3
		p.FillPath(blob(math.Cos(a)*40*d, math.Sin(a)*54*d, 13+r()*13, 13+r()*13, 7, 0.4), body)
	}
	drop := func(a, q, rad, clear float64) {
		p.FillPath((&ui.Path{}).Circle(x+float32(math.Cos(a)*46*q)*k, y+float32(math.Sin(a)*58*q)*k, float32(rad)*k), ink.Alpha(float32(clear)*alpha))
	}
	for range 17 {
		a, q := toward+(r()-0.5)*1.1, 1.2+r()*r()*1.1
		rad := max(0.7, (4.6-q*2.1)*(0.5+r()))
		drop(a, q, rad, 0.55+r()*0.35)
	}
	for range 3 {
		a, q := toward+turn/4+(r()-0.5)*2, 1.25+r()*0.3
		drop(a, q, 0.7+r()*1.1, 0.6)
	}
	stampText(p, stampCheck, x, y+3*k, 44*k, 44*k, paper, shape)
}

// stampText draws the two characters of a seal one over the other around x,
// y, size high and pitch apart.
func stampText(p *ui.Painter, text string, x, y, size, pitch float32, c s.Color, shape func(string, float32) *ui.TextLayout) {
	for i, ch := range []rune(text) {
		l := shape(string(ch), size)
		p.Text(l, x-l.Width/2, y+(float32(i)-0.5)*pitch-l.Height/2, c)
	}
}

// stampName shapes a character of a seal once for each scale, apart from the
// pieces' names: 將 is on a piece too, smaller.
func (b *boardView) stampName(ch string, size float32) *ui.TextLayout {
	key := "seal:" + ch
	l := b.names[key]
	if l == nil {
		l = ui.ShapeText(ch, s.Of(Font(theme.FamilyKai), s.FontSize(size), s.FontWeight(s.Medium)), 0)
		b.names[key] = l
	}
	return l
}
