package component

import (
	"math"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// countdown draws, while left gives a number above zero, that number in the
// middle of the river of a board as large as the element: bright each time it
// changes, dimming until the next, as BoardGlow does (visual spec 3.13). A
// paper outline keeps it readable over the pieces beside the river.
func countdown(look func() *skin.Skin, left func() int) ui.Element {
	var n int
	var start time.Time
	var shaped *ui.TextLayout
	var scale float32
	var k *skin.Skin
	box := ui.Box().AccessHidden(true)
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		g := fit(k, r)
		if n <= 0 || g.k <= 0 {
			return
		}
		if start.IsZero() {
			start = p.Now()
		}
		alpha := float32(1)
		if !p.ReduceMotion() {
			alpha = theme.CountDim
			if t := float32(p.Now().Sub(start)) / float32(time.Second); t < 1 {
				alpha += (1 - theme.CountDim) * (1 - t)
				p.AnimationFrame()
			}
		}
		if shaped == nil || scale != g.k {
			shaped, scale = ui.ShapeText(strconv.Itoa(n), s.Of(TextStyle(theme.Text14), s.FontWeight(s.Bold), s.FontSize(theme.CountSize*theme.BoardPitch*g.k)), 0), g.k
		}
		x, y := g.point(4, 4.5)
		x, y = x-shaped.Width/2, y-shaped.Height/2
		// Painter.Text has no stroke: the outline is the number put down around
		// itself. The copies overlap, so each is fainter than the number.
		for i := range 8 {
			sin, cos := math.Sincos(float64(i) * math.Pi / 4)
			p.Text(shaped, x+theme.CountOutline*g.k*float32(cos), y+theme.CountOutline*g.k*float32(sin), theme.Paper.Alpha(alpha*alpha))
		}
		p.Text(shaped, x, y, theme.SealRed.Alpha(alpha))
	})
	ui.Effect(func() {
		k = look()
		box.Repaint()
	})
	ui.Effect(func() {
		if v := left(); v != n {
			n, start, shaped = v, time.Time{}, nil
			box.Repaint()
		}
	})
	return box
}
