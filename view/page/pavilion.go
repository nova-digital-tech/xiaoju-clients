package page

import (
	"math"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// The pavilion by the water (一亭候友, visual draft matchPavilion), the scene of
// matching and of the rooms: one player sits in it and waits, a second sits
// down across the table when there is one. It is drawn around its middle in a
// box of theme.PavilionBoxW by PavilionBoxH.

// pavilionShapes is the drawing's geometry, made once and never changed.
type pavilionShapes struct {
	oval                       *ui.Path
	sun                        *ui.Path
	ridges                     [3]*ui.Path
	mist                       *ui.Path
	water, bank, pine          *ui.Path
	ripples                    [][2]float32
	needles                    [30]*ui.Path
	roof                       [2]*ui.Path
	tiles                      [][2]float32
	eave                       *ui.Path
	base, pillars, beam, table [][2]float32
	strings, reeds             [][2]float32
	lantern                    *ui.Path
	player                     *ui.Path
	head, knot                 *ui.Path
}

// oval is the path of an ellipse.
func oval(cx, cy, rx, ry float32) *ui.Path {
	const k = 0.5523
	return (&ui.Path{}).MoveTo(cx+rx, cy).
		CubeTo(cx+rx, cy+k*ry, cx+k*rx, cy+ry, cx, cy+ry).CubeTo(cx-k*rx, cy+ry, cx-rx, cy+k*ry, cx-rx, cy).
		CubeTo(cx-rx, cy-k*ry, cx-k*rx, cy-ry, cx, cy-ry).CubeTo(cx+k*rx, cy-ry, cx+rx, cy-k*ry, cx+rx, cy).Close()
}

// segments are straight lines for StrokePolyline, each from a to b.
func segments(lines ...[4]float32) (pts [][2]float32) {
	for i, l := range lines {
		if i > 0 {
			pts = append(pts, [2]float32{nan, nan})
		}
		pts = append(pts, [2]float32{l[0], l[1]}, [2]float32{l[2], l[3]})
	}
	return pts
}

var pavilionArt = sync.OnceValue(func() *pavilionShapes {
	a := &pavilionShapes{
		oval: oval(0, 0, theme.PavilionOvalW, theme.PavilionOvalH),
		sun:  (&ui.Path{}).Circle(78, -71, 26),
		ridges: [3]*ui.Path{
			drawing("M-210 -24L-130 -77L-107 -58L-63 -94L-29 -68L-3 -81L61 -37L99 -59L150 -45L200 -79L210 110H-210Z"),
			drawing("M-210 -35L-153 -10L-111 -41L-70 -26L-17 -50L47 -9L118 -67L131 -58L168 -86L210 -16L210 110H-210Z"),
			drawing("M-210 -27L-133 -54L-86 -11L-42 9L62 10L151 -32L210 -17L210 110H-210Z"),
		},
		mist:  drawing("M-220 -33Q-143 -17 -35 -23T218 -34L218 7H-220Z"),
		water: drawing("M-200 11Q0 3 200 11V140H-200Z"),
		bank:  drawing("M-190 110L-131 55L-98 42L-54 55L-23 61L68 61L108 70L130 84L-60 89Z"),
		pine:  drawing("M-120 60Q-88 28 -107 -6L-126 -39L-83 -83L-118 -37L-102 -21L-77 -36L-56 -36L-77 -33L-99 -15Q-71 23 -106 61Z"),
		roof: [2]*ui.Path{
			drawing("M-72 0Q-29 -2 0 -29Q26 -4 72 0L49 9H-49Z"),
			drawing("M-74 -6Q-61 3 -37 -9Q-15 -17 0 -32Q21 -10 49 -5Q65 -1 74 -6L66 1Q30 2 0 -25Q-30 2 -66 1Z"),
		},
		eave:    drawing("M-65 3Q0 9 65 3"),
		base:    segments([4]float32{-62, 60, 62, 60}, [4]float32{-70, 65, 70, 65}),
		pillars: segments([4]float32{-49, -13, -49, 59}, [4]float32{-37, -13, -37, 59}, [4]float32{37, -13, 37, 59}, [4]float32{49, -13, 49, 59}),
		beam:    segments([4]float32{0, -57, 0, -70}, [4]float32{-46, -5, 46, -5}),
		table:   segments([4]float32{-20, 42, 20, 42}, [4]float32{-14, 42, -14, 58}, [4]float32{14, 42, 14, 58}, [4]float32{-34, 53, -19, 53}, [4]float32{19, 53, 34, 53}),
		strings: segments([4]float32{-58, -13, -58, 10}, [4]float32{58, -13, 58, 10}),
		reeds:   segments([4]float32{-75, 75, 88, 75}, [4]float32{-25, 80, 109, 80}, [4]float32{-105, 85, 17, 85}),
		lantern: oval(0, 12, 5, 8),
		player:  drawing("M-13 0Q-9 -9 -9 -19Q-8 -29 2 -26L9 -19L22 -16L19 -12L6 -13L12 0Z"),
		head:    (&ui.Path{}).Circle(0, -31, 6),
		knot:    (&ui.Path{}).Circle(-3, -37, 3),
	}
	var ripples, tiles [][4]float32
	for i := range 31 {
		x, y := float32(i*83%300-160), 17+float32(i)*3.5
		ripples = append(ripples, [4]float32{x, y, x + float32(15+i%6*6), y})
	}
	for i := range 13 {
		n := float32(i - 6)
		tiles = append(tiles, [4]float32{n * 4, -11, n * 9, 3})
	}
	a.ripples, a.tiles = segments(ripples...), segments(tiles...)
	for i := range a.needles {
		f := float64(i)
		a.needles[i] = oval([3]float32{-84, -131, -69}[i%3]+17*float32(math.Cos(f*2.4)), [3]float32{-80, -51, -38}[i%3]+7*float32(math.Sin(f*4)), float32(12+i%9), float32(3+i%6))
	}
	return a
})

// pavilionMask fades the drawing out at the top and the bottom of its oval.
var pavilionMask = func() ui.Mask {
	const top = (theme.PavilionBoxH/2.0 - theme.PavilionOvalH) / theme.PavilionBoxH
	const fade = theme.PavilionFade * 2 * theme.PavilionOvalH / theme.PavilionBoxH
	return ui.Mask{Image: ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
		{Color: theme.Ink.Alpha(0), At: top}, {Color: theme.Ink, At: top + fade}, {Color: theme.Ink, At: 1 - top - fade}, {Color: theme.Ink.Alpha(0), At: 1 - top},
	}}}
}()

const (
	mistTurn    = 7 * time.Second // there and back
	mistRate    = 30              // frames a second: it drifts 4 points in one
	arriveAfter = 180 * time.Millisecond
	arriveTakes = 500 * time.Millisecond
	arriveRise  = 6
)

// arrive is how who joins comes in: the second player, and the avatars.
var arrive = s.Of(ui.Animate(&ui.Transition{Opacity: true, Pose: true, Animation: ui.Animation{Duration: arriveTakes, Delay: arriveAfter}}),
	s.Enter(s.Opacity(0), s.Y(arriveRise)))

// inPavilion draws in the drawing's own measures, cut to its oval.
func inPavilion(p *ui.Painter, r ui.Rect, draw func(a *pavilionShapes)) {
	a, k := pavilionArt(), r.W/theme.PavilionBoxW
	p.Transform(ui.Matrix{A: k, D: k, X: r.X + r.W/2, Y: r.Y + r.H/2}, func() {
		p.ClipPath(a.oval, func() { draw(a) })
	})
}

// washed is a colour of the drawing as it shows on the page's paper: all of the
// drawing is at theme.PavilionInk. What is drawn with it hides what lies under
// it, as one shape hides another inside the drawing.
func washed(c s.Color) s.Color { return theme.Page.Mix(c, theme.PavilionInk) }

// pavilion is the scene in the page's stage: place gives its middle and how
// large it is. joined says a second player sits in it. It is three layers, so
// that only the mist is drawn again as it drifts: the sky and the far hills,
// the mist over them, and everything nearer. The mist drifts while live says
// the page is to be seen and the system does not ask for less motion.
func pavilion(place func() (cx, cy, k float32), joined, live func() bool) {
	whole := s.Of(s.Position(s.Absolute), s.Insets(0))
	layer := func(look s.Attr, draw func(p *ui.Painter, a *pavilionShapes)) ui.Element {
		return ui.Box().Style(whole, look).Mask(pavilionMask).Draw(func(p *ui.Painter, r ui.Rect) {
			inPavilion(p, r, func(a *pavilionShapes) { draw(p, a) })
		})
	}
	ui.Box().AccessHidden(true).Style(at(func() ui.Rect {
		cx, cy, k := place()
		return ui.Rect{X: cx - theme.PavilionBoxW*k/2, Y: cy - theme.PavilionBoxH*k/2, W: theme.PavilionBoxW * k, H: theme.PavilionBoxH * k}
	})).Children(func() {
		// The sky ends where the water begins: nothing of it lies under the water's fading foot.
		layer(s.Opacity(theme.PavilionInk), func(p *ui.Painter, a *pavilionShapes) {
			p.Clip(ui.Rect{X: -theme.PavilionBoxW, Y: -theme.PavilionBoxH, W: 2 * theme.PavilionBoxW, H: theme.PavilionBoxH + pavilionShore}, 0, func() {
				p.FillPath(a.sun, theme.PavilionSun)
				for i, ridge := range a.ridges {
					p.FillPath(ridge, theme.PavilionRidges[i])
				}
			})
		})
		// Paper over the hills at the mist's share shows what the mist inside the
		// drawing would: the page is paper behind it.
		var from time.Time
		paint(ui.Box().Style(whole), live, func(p *ui.Painter, r ui.Rect, live bool) {
			at := float32(0) // how far the mist is on its way, 0 to 1
			if live && !p.ReduceMotion() {
				if from.IsZero() {
					from = p.Now()
				}
				q := float32(p.Now().Sub(from)%mistTurn) / float32(mistTurn)
				q = 1 - float32(math.Abs(float64(2*q-1)))
				at = q * q * (3 - 2*q)
				p.AnimationFrameRate(mistRate)
			}
			inPavilion(p, r, func(a *pavilionShapes) {
				p.Transform(ui.Matrix{A: 1, D: 1, X: theme.PavilionMistWay * at}, func() {
					p.FillPath(a.mist, theme.Page.Alpha(theme.PavilionMist+(theme.PavilionMistLow-theme.PavilionMist)*at))
				})
			})
		})
		layer(s.Of(), func(p *ui.Painter, a *pavilionShapes) {
			p.FillPath(a.water, washed(theme.PavilionWater))
			p.StrokePolyline(a.ripples, 0.7, washed(theme.PavilionRipple))
			p.FillPath(a.bank, washed(theme.PavilionBank))
			p.FillPath(a.pine, washed(theme.Ink))
			for i, n := range a.needles {
				c := theme.PavilionNeedles[0]
				if i%4 == 0 {
					c = theme.PavilionNeedles[1]
				}
				p.FillPath(n, washed(c))
			}
			p.Transform(ui.Matrix{A: 1, D: 1, X: pavilionRight}, func() {
				p.StrokePolyline(a.base, 4, washed(theme.PavilionBase))
				p.StrokePolyline(a.pillars, 4, washed(theme.PavilionPillar))
				for _, m := range []ui.Matrix{{A: 1, D: 1, Y: -17}, {A: 0.65, D: 0.65, Y: -40}} {
					p.Transform(m, func() {
						p.FillPath(a.roof[0], washed(theme.PavilionRoof[0]))
						p.FillPath(a.roof[1], washed(theme.PavilionRoof[1]))
						p.StrokePolyline(a.tiles, 0.55, washed(theme.PavilionTile))
						p.StrokePath(a.eave, 2, washed(theme.PavilionEave))
					})
				}
				p.StrokePolyline(a.beam, 3, washed(theme.Ink))
				p.StrokePolyline(a.strings, 1, washed(theme.PavilionString))
				for _, x := range []float32{-58, 58} {
					p.Transform(ui.Matrix{A: 1, D: 1, X: x, Y: -13}, func() { p.FillPath(a.lantern, washed(theme.PavilionLantern)) })
				}
				p.StrokePolyline(a.table, 4, washed(theme.PavilionTable))
				p.Transform(ui.Matrix{A: 1, D: 1, X: -25, Y: 52}, func() { drawPlayer(p, a, washed(theme.PavilionPlayers[0])) })
			})
			p.StrokePolyline(a.reeds, 1.5, washed(theme.PavilionReeds))
		})
		ui.Show(joined, func() {
			ui.Box().Style(whole, arrive).Children(func() {
				layer(s.Of(), func(p *ui.Painter, a *pavilionShapes) {
					p.Transform(ui.Matrix{A: -1, D: 1, X: pavilionRight + 25, Y: 52}, func() { drawPlayer(p, a, washed(theme.PavilionPlayers[1])) })
				})
			})
		})
	})
}

const (
	pavilionRight = 13 // the pavilion stands this far right of the drawing's middle
	pavilionShore = 11 // where the water begins, under the middle
)

func drawPlayer(p *ui.Painter, a *pavilionShapes, c s.Color) {
	p.FillPath(a.player, c)
	p.FillPath(a.head, c)
	p.FillPath(a.knot, c)
}

// seated is a player's avatar in its ring of paper, r its radius around
// (x, y) of the stage, with the seal of the side when side is red or black.
func seated(place func() (x, y, r float32), avatar func() *string, side func() string) {
	const ring = theme.MatchRing + 0.5
	ui.Box().AccessHidden(true).Style(at(func() ui.Rect {
		x, y, r := place()
		return ui.Rect{X: x - r - ring, Y: y - r - ring, W: 2 * (r + ring), H: 2 * (r + ring)}
	})).Children(func() {
		ui.Box().Style(s.Position(s.Absolute), s.Insets(0), s.Padding(ring-1), s.Radius(theme.RadiusFull), s.Background(theme.Paper),
			s.BorderWidth(1), s.BorderColor(theme.MatchAvatarRing)).Children(func() {
			component.AvatarSized(func() float32 { _, _, r := place(); return 2 * r }, avatar)
		})
		ui.Show(func() bool { return side() != "" }, func() {
			const seal = theme.MatchSeal + 0.5
			ui.Row().Style(s.Position(s.Absolute), s.Size(s.Px(2*seal), s.Px(2*seal)), s.Align(s.Center), s.Justify(s.Center), s.Radius(theme.RadiusFull),
				s.BorderWidth(1), s.BorderColor(theme.Paper), s.Dynamic(func() s.Attr {
					_, _, r := place()
					bg := theme.Ink
					if side() == "red" {
						bg = theme.SealRed
					}
					return s.Of(s.Left(r+ring+r*0.81-seal), s.Top(r+ring+r*0.72-seal), s.Background(bg))
				})).Children(func() {
				text(func() string {
					if side() == "red" {
						return locales.SealRed()
					}
					return locales.SealBlack()
				}, theme.Text12, theme.BtnText).Style(s.FontWeight(s.Semibold), s.FixedLineHeight(14))
			})
		})
	})
}

// verse is the saying of matching and of a room, between two rules: its
// baseline is 5 under y of the stage, which is where the rules are.
func verse(saying func() string, place func() (cx, y float32, small bool), birds func() ui.Rect) {
	// How the saying is set: 楷 with wide spacing in Chinese; in Latin letters
	// the titles' serif, close set. Too wide for the page between its margins,
	// it is set smaller until it fits.
	type setting struct {
		step           theme.TextStyle
		size, tracking float32
		wide           float32
	}
	set := ui.NewMemo(func() setting {
		cx, _, small := place()
		v := setting{step: theme.Kai16, tracking: theme.VerseTracking}
		switch latin := latinText(); {
		case latin && small:
			v.step, v.tracking = theme.VerseLatinSmall, theme.VerseTrackingLatin
		case latin:
			v.step, v.tracking = theme.VerseLatin, theme.VerseTrackingLatin
		case small:
			v.step = theme.VerseSmall
		}
		room, words := 2*(cx-pageSide(2*cx)), saying()
		// The birds of a room's hills fly beside the saying, not through it:
		// where they are level with it, it ends short of them.
		if b := birds(); b.W > 0 {
			_, y, _ := place()
			if top := y + 5 - baseline(v.step); b.Y < top+v.step.LineHeight && b.Y+b.H > top && b.X > cx {
				room = min(room, 2*(b.X-theme.Space4-cx))
			}
		}
		measure := func() float32 {
			return wide(words, component.TextStyle(v.step), s.FontSize(v.size), s.LetterSpacing(v.tracking))
		}
		for v.size = v.step.Size; ; v.size -= 0.5 {
			if v.wide = measure(); v.wide <= room || v.size <= theme.VerseLeast {
				return v
			}
		}
	}).Get
	ui.Row().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Justify(s.Center), s.Dynamic(func() s.Attr {
		_, y, _ := place()
		v := set()
		return s.Top(y + 5 - baseline(v.step, s.FontSize(v.size)))
	})).Children(func() {
		// Never cut: it is measured to fit.
		ui.Text(saying).Style(s.TextColor(theme.InkMuted), s.NoWrap(true), s.Dynamic(func() s.Attr {
			v := set()
			return s.Of(component.TextStyle(v.step), s.FontSize(v.size), s.LetterSpacing(v.tracking))
		}))
	})
	// The rules end 10 from the text, whatever its language, and inside the
	// page's margins; where the text leaves no room for them there are none.
	rule := func(sign float32) {
		ui.Box().AccessHidden(true).Style(s.Background(theme.MatchVerseLine), at(func() ui.Rect {
			cx, y, _ := place()
			from, to := set().wide/2+10, min(theme.VerseRule, cx-pageSide(2*cx))
			if to-from < theme.VerseRuleLeast {
				return ui.Rect{X: cx, Y: y}
			}
			return ui.Rect{X: cx + min(sign*from, sign*to), Y: y - theme.RuleWidth/2, W: to - from, H: theme.RuleWidth}
		}))
	}
	rule(-1)
	rule(1)
}

// latinText reports whether the texts are in Latin letters, not Chinese.
func latinText() bool { return !strings.HasPrefix(i18n.Locale(), "zh") }

// wide is how wide words are on one line in a style, by the font's own measures.
func wide(words string, style ...s.Attr) float32 {
	return ui.ShapeText(words, s.Of(s.Of(style...), s.NoWrap(true)), 0).Width
}

// fitted is the size, from most down to least by halves, at which words in a
// style are no wider than room; least where they never are.
func fitted(words string, room, most, least float32, style ...s.Attr) float32 {
	for size := most; ; size -= 0.5 {
		if size <= least || wide(words, s.Of(style...), s.FontSize(size)) <= room {
			return max(size, least)
		}
	}
}

// baseline is how far under its top a line of text in step has its baseline,
// by the font's own measures.
func baseline(step theme.TextStyle, more ...s.Attr) float32 {
	l := ui.ShapeText("棋", s.Of(component.TextStyle(step), s.Of(more...)), 0)
	if len(l.Lines) == 0 {
		return step.LineHeight * 0.75
	}
	return l.Lines[0].Baseline
}

// lineAt is one line of text across the stage, in the middle between the
// page's sides, with its baseline at y.
func lineAt[T ui.StringValue](t T, step theme.TextStyle, c s.Color, y func() float32, more ...s.Attr) ui.Element {
	var el ui.Element
	ui.Row().Style(s.Position(s.Absolute), s.Left(theme.Space12), s.Right(theme.Space12), s.Justify(s.Center),
		s.Dynamic(func() s.Attr { return s.Top(y() - baseline(step, more...)) })).Children(func() {
		// Never cut with "…": a line too wide for the page shows as one, and a test finds it.
		el = text(t, step, c).Style(s.NoWrap(true), s.Of(more...))
	})
	return el
}

// pageSide is the margin at the sides of an upright page w wide (visual
// draft, sizeMetrics).
func pageSide(w float32) float32 {
	t := clamp((w-320)/40, 0, 1)
	return max((w-theme.HomeColumn)/2, min(24, 0.05*w-2*(1-t)))
}
