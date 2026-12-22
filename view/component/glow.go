package component

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// BoardGlow lies over a Board of the same size and draws, while left gives a
// number above zero, a red light inside the board's edge that flares each
// time the number changes and dims until the next: the user's last seconds.
// It takes no taps and covers nothing in the middle.
func BoardGlow(look func() *skin.Skin, left func() int) ui.Element {
	var n int
	var start time.Time
	var k *skin.Skin
	box := ui.Box().AccessHidden(true).Style(s.Position(s.Absolute), s.Insets(0))
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		g := fit(k, r)
		if n <= 0 || g.k <= 0 {
			return
		}
		if start.IsZero() {
			start = p.Now()
		}
		clear := float32(0.3)
		if t := float32(p.Now().Sub(start)) / float32(time.Second); t < 1 && !p.ReduceMotion() {
			clear += 0.6 * (1 - t)
			p.AnimationFrame()
		}
		p.InsetShadow(g.face(k), k.Board.Radius*g.k, 0, 0, theme.GlowBlur*g.k, theme.GlowSpread*g.k, theme.SealRed.Alpha(clear))
	})
	ui.Effect(func() {
		k = look()
		box.Repaint()
	})
	ui.Effect(func() {
		if v := left(); v != n {
			n, start = v, time.Time{}
			box.Repaint()
		}
	})
	return box
}
