package component

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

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
