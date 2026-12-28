package page

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// hillsLook is how the ink hills at the foot of an upright page are drawn
// (Design System, PortraitHills): w wide in the middle of the page and h high
// over the end of what the page shows; none when h is 0.
type hillsLook struct {
	w, h  float32
	ink   float32 // 1, or theme.HillsWeak
	birds bool
	shift float32 // of the birds to the right, in the drawing's box
}

// hillsUnder are the hills of a page w wide and u high whose text ends at
// after: the standard ones, or the weak ones of a page of forms and settings.
func hillsUnder(w, u, after float32, weak bool) hillsLook {
	hw := min(theme.HillsWidth, w)
	h := float32(math.Floor(float64(min(theme.HillsHeight, hw*theme.HillsShare, u-after-theme.HillsGap))))
	if h < theme.HillsLeast {
		return hillsLook{}
	}
	l := hillsLook{w: hw, h: h, ink: 1, birds: h >= theme.HillsBirdsMin}
	if weak {
		l.ink = theme.HillsWeak
	}
	return l
}

// matchHills are the hills of matching and of a room, as wide as the page.
func matchHills(w, u float32, room bool) hillsLook {
	l := hillsLook{w: w, h: min(w*theme.MatchHillsWide, u*theme.MatchHillsHigh), ink: 1, birds: true}
	if room {
		l.shift = theme.RoomBirdsShift
	}
	return l
}

// hills draws the ink hills at the foot of what is being built, a page or the
// column of one that ends where the page does, behind what is built after
// them: they take no room and no press. look gets the size of that, between
// the system's bars. The hills stand on its end and their feet go on to the
// bottom of the screen, which makes them longer and not higher. A keyboard
// lies over them.
func hills(look func(w, u float32) hillsLook) {
	type place struct {
		hillsLook
		u, bar float32
	}
	bar := footBar()
	el := ui.Box().AccessHidden(true).Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Dynamic(func() s.Attr { return s.Bottom(-bar()) }))
	size := el.Size()
	paint(el, func() place {
		z, bar := size.Get(), bar()
		return place{look(z.Width, z.Height-bar), z.Height - bar, bar}
	}, func(p *ui.Painter, r ui.Rect, v place) {
		if v.h > 0 {
			drawHills(p, ui.Rect{X: r.X + (r.W-v.w)/2, Y: r.Y + v.u - v.h, W: v.w, H: v.h + v.bar}, v.hillsLook)
		}
	})
}

// footBar is the height of the system's bar under the page, which the hills'
// feet go down into; none while the keyboard is up.
func footBar() func() float32 {
	c := ui.Current()
	return ui.NewMemo(func() float32 {
		if in := c.SafeArea().Get().Bottom; in < keyboardLeast {
			return in
		}
		return 0
	}).Get
}

// birdsOf is the box of the two birds of hills v on a page u high over a bar,
// from the page's left and top; empty without birds.
func birdsOf(pageW float32, v hillsLook, u, bar float32) ui.Rect {
	if !v.birds || v.h <= 0 {
		return ui.Rect{}
	}
	const left, right, top, bottom = 202, 237, 5, 20 // of birdPath, in the drawing's box
	x, y := v.w/theme.HillsBox, (v.h+bar)/theme.HillsRise
	return ui.Rect{X: (pageW-v.w)/2 + (left+v.shift)*x, Y: u - v.h + top*y, W: (right - left) * x, H: (bottom - top) * y}
}

// hillsAfter are the hills under a text built after them in the same column:
// standard, or weak. What it returns takes the element that holds the text.
func hillsAfter(weak bool) (text func(ui.Element)) {
	return hillsBy(weak, func(_, text float32) float32 { return text })
}

// hillsOver are the hills of a page whose text ends over a part that takes the
// rest of the page, its saying, down to pad over the page's end. What it
// returns takes that part.
func hillsOver(weak bool, pad float32) (rest func(ui.Element)) {
	return hillsBy(weak, func(u, rest float32) float32 { return u - pad - rest })
}

func hillsBy(weak bool, after func(u, measured float32) float32) func(ui.Element) {
	var part ui.Reader[ui.Size]
	built := ui.NewSignal(false)
	hills(func(w, u float32) hillsLook {
		if !built.Get() {
			return hillsLook{}
		}
		return hillsUnder(w, u, after(u, part.Get().Height), weak)
	})
	return func(el ui.Element) {
		part = el.Size()
		built.Set(true)
	}
}

func drawHills(p *ui.Painter, r ui.Rect, v hillsLook) {
	p.Transform(ui.Matrix{A: r.W / theme.HillsBox, D: r.H / theme.HillsRise, X: r.X, Y: r.Y}, func() {
		all := theme.HillsOpacity * v.ink
		for i, share := range []float32{0.16, 0.18, 0.22} {
			p.FillPathGradient(hillPaths[i], ui.LinearGradient{Angle: 180,
				From: theme.HomeHills.Alpha(all * share * theme.HillsInk), To: theme.HomeHills.Alpha(all * share * theme.HillsInkFoot)})
		}
		if v.birds {
			p.Transform(ui.Matrix{A: 1, D: 1, X: v.shift}, func() {
				p.StrokePath(birdPath, 1, theme.HomeHills.Alpha(all*theme.HillsBirds))
			})
		}
	})
}

// drawing parses the path of a drawing that is part of the program.
func drawing(d string) *ui.Path {
	p, err := ui.ParsePath(d)
	if err != nil {
		panic(err)
	}
	return p
}

var (
	hillPaths = [...]*ui.Path{
		drawing("M0 40Q28 29 45 32T91 23Q125 1 147 19T183 31Q205 41 234 24T278 20Q318 36 360 12V102H0Z"),
		drawing("M0 28Q15 19 39 32T83 42Q116 48 142 33T189 30Q213 46 231 36Q261 24 288 40Q319 53 360 26V102H0Z"),
		drawing("M0 37Q34 48 56 48T99 54Q151 71 185 52T257 43Q302 55 321 44T360 39V102H0Z"),
	}
	birdPath = drawing("M202 20q4-4 8 0q3-5 8-5M225 12q3-4 6-1q2-4 6-4").Cap(ui.RoundCap)
)
