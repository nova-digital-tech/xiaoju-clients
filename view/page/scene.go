package page

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// toScreenEdges is the place of what lies behind a page, up to the edges of
// the screen.
func toScreenEdges() s.Attr {
	safe := ui.Current().SafeArea()
	return s.Of(s.Position(s.Absolute), s.Dynamic(func() s.Attr {
		in := safe.Get()
		return s.Insets(-in.Top, -in.Right, -in.Bottom, -in.Left)
	}))
}

// sceneView is what a page's scene is drawn from.
type sceneView struct {
	skin.Scene
	band int
}

// scenes are the pictures of the skin in use, those shown so far. They stay
// decoded between games and as a window is resized back and forth. A page keeps
// none of its own: the router keeps pages the user left.
var scenes struct {
	of            *skin.Picture // the skin's upright picture, telling whose they are
	upright, wide *ui.Bitmap
}

// ForgetScenes lets go of the pictures no page shows, when the system is short
// of memory. The next game decodes its own again.
func ForgetScenes() { scenes.of, scenes.upright, scenes.wide = nil, nil, nil }

// picture is the picture of the scene in the page's layout.
func (v sceneView) picture() *ui.Bitmap {
	if scenes.of != v.Picture {
		ForgetScenes()
		scenes.of = v.Picture
	}
	from, kept := v.Picture, &scenes.upright
	if v.Wide != nil && v.band == bandWide {
		from, kept = v.Wide, &scenes.wide
	}
	if *kept == nil {
		*kept = from.Bitmap()
	}
	return *kept
}

// gameScene is what a game's scene is drawn from: the page's place on the
// screen is that of its insets.
type gameScene struct {
	sceneView
	table skin.Table
	l     gameLayout
	in    ui.Insets
	ended bool
}

func gameSceneOf(e Env, layout func() gameLayout, res *ending) func() gameScene {
	safe := ui.Current().SafeArea()
	return func() gameScene {
		k, l := e.Skin.Get(), layout()
		return gameScene{sceneView{k.Scene, l.band}, k.Table, l, safe.Get(), res.ended()}
	}
}

// scene is what lies behind the game, drawn at once up to the edges of the
// screen: the picture, on a dark one the shade at its top and bottom in the
// upright layouts, and the skin's table under the board. Behind the game's
// end, once res shows it, there is no table.
func scene(e Env, layout func() gameLayout, res *ending) {
	back := ui.Box().AccessHidden(true).Style(toScreenEdges())
	paint(back, gameSceneOf(e, layout, res), func(p *ui.Painter, r ui.Rect, v gameScene) {
		res.still = p.ReduceMotion()
		p.FillGradient(r, v.Back, 0)
		p.Image(v.picture(), r, ui.Cover)
		if v.ended {
			return
		}
		if v.Fade.A > 0 && v.l.band != bandWide {
			drawFade(p, r, v.Fade)
		}
		drawTable(p, tableAt(r.X+v.in.Left+v.l.w/2, r.Y+v.in.Top, v.l.k, v.l.top, v.l.tools), v.table)
	})
	res.wash(e, layout)
}

// drawFade shades the top and the bottom of the screen r.
func drawFade(p *ui.Painter, r ui.Rect, c s.Color) {
	top := min(220, r.H/3)
	p.FillGradient(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: top}, ui.LinearGradient{From: c.Alpha(0.55), To: c.Alpha(0), Angle: 180}, 0)
	const low = 124
	p.FillGradient(ui.Rect{X: r.X, Y: r.Y + r.H - low, W: r.W, H: low}, ui.LinearGradient{From: c.Alpha(0), To: c.Alpha(0.6), Angle: 180}, 0)
}

// lamps are the light of the two lamps in the picture of an upright layout,
// over the board and under the plates. They follow how the picture is cut.
func lamps(e Env, layout func() gameLayout, res *ending) {
	el := ui.Box().AccessHidden(true).Style(toScreenEdges())
	paint(el, gameSceneOf(e, layout, res), func(p *ui.Painter, r ui.Rect, v gameScene) {
		if v.Lamp.A > 0 && !v.ended && v.l.band != bandWide {
			drawLamps(p, r, v.in, v.Lamp, v.l.titleY, v.l.start-5)
		}
	})
}

// drawLamps lights the lamps of the screen r, no higher than least and no
// lower than most in the page.
func drawLamps(p *ui.Painter, r ui.Rect, in ui.Insets, c s.Color, least, most float32) {
	const picW, picH, lampX, lampY = 864, 1536, 365, 638 // the picture, and a lamp from its middle
	w := r.W - in.Left - in.Right
	cover := max(w/picW, r.H/picH)
	x := clamp(w/2-lampX*cover, 12, 54)
	y := r.Y + in.Top + clamp(r.H/2-in.Top-lampY*cover, least, max(least, most))
	d := clamp(w*70/360, 62, 112)
	for _, x := range []float32{r.X + in.Left + x, r.X + in.Left + w - x} {
		p.FillRadialGradient(ui.Rect{X: x - d, Y: y - d, W: 2 * d, H: 2 * d},
			ui.RadialGradient{Radius: d, Stops: []ui.GradientStop{{Color: c.Alpha(0.55)}, {Color: c.Alpha(0), At: 1}}}, d)
	}
}

// tableAt is the place of the table's drawing, 360 by 490 of its own units,
// around a board k times its size whose row of tools has its middle at tools.
// What the table has beside the board stops growing with it.
func tableAt(cx, y, k, top, tools float32) ui.Rect {
	lip := 30 * clamp(k, 0.92, 1.35)
	bottom := tools + 18*min(1.25, k)
	return ui.Rect{X: cx - 180*k, Y: y + top - lip, W: 360 * k, H: bottom - top + lip + 15*min(1.28, k)}
}

// drawTable draws the table in at, whose units it stretches to fill.
// shortcut: no grain on the wood, MyGo has no noise; draw a picture of it if the plain top looks flat.
func drawTable(p *ui.Painter, at ui.Rect, t skin.Table) {
	if len(t.Top.Stops) == 0 {
		return // a skin without a table: the board lies on the scene
	}
	kx, ky := at.W/360, at.H/490
	rect := func(x, y, w, h float32) ui.Rect {
		return ui.Rect{X: at.X + x*kx, Y: at.Y + (y-139)*ky, W: w * kx, H: h * ky}
	}
	const left, width, top, bottom = 5, 350, 139, 602
	p.Transform(ui.Scaling(1, 0.18).Around(at.X+at.W/2, at.Y+(bottom+60-139)*ky), func() {
		d := 190 * kx
		p.FillRadialGradient(ui.Rect{X: at.X + at.W/2 - d, Y: at.Y + (bottom+60-139)*ky - d, W: 2 * d, H: 2 * d},
			ui.RadialGradient{Radius: d, Stops: []ui.GradientStop{{Color: t.Floor}, {Color: t.Floor, At: 0.8}, {Color: t.Floor.Alpha(0), At: 1}}}, d)
	})
	for _, x := range []float32{left + 2, left + width - 18} {
		leg := rect(x, bottom+18, 16, 90)
		p.FillGradient(leg, t.Leg, 2*kx)
		p.Border(leg, t.LegEdge, 1, 2*kx)
		p.Fill(rect(x+1.5, bottom+18, 2, 90), t.LegLight, 0)
	}
	apron := rect(left+5, bottom+6, width-10, 20)
	p.FillGradient(apron, t.Apron, 3*kx)
	p.Border(apron, t.LegEdge, 1, 3*kx)
	side := rect(left, bottom-2, width, 10)
	p.Fill(side, t.Side, 5*kx)
	p.Border(side, t.LegEdge, 1, 5*kx)

	face, r := rect(left, top, width, bottom-top), 9*kx
	p.FillGradient(face, t.Top, r)
	p.FillRadialGradient(face, t.Light, r)
	p.Border(face, t.Edge, 1, r)
	for _, part := range []float32{0.33, 0.67} { // the planks
		x := left + width*part
		p.Fill(rect(x, top+2, 1, bottom-top-4), t.Groove.Alpha(0.3), 0)
		p.Fill(rect(x+1, top+2, 0.8, bottom-top-4), t.Seam, 0)
	}
	p.Border(rect(left+7, top+7, width-14, bottom-top-14), t.Inlay, 1, 5*kx)
	p.Border(rect(left+9.5, top+9.5, width-19, bottom-top-19), t.Groove.Alpha(0.45), 0.8, 4*kx)
	light := rect(left+9, top+1, width-18, 0)
	p.Line(light.X, light.Y, light.X+light.W, light.Y, 1.4, t.Highlight)
}

// drawTray draws the small tray the board lies on once the game ended, around
// its lines grid.
func drawTray(p *ui.Painter, grid ui.Rect, t skin.Table) {
	k := grid.W / (8 * theme.BoardPitch)
	r := ui.Rect{X: grid.X - 31*k, Y: grid.Y - 37*k, W: 342 * k, H: 407 * k}
	p.FillGradient(r, t.Top, 10*k)
	p.Border(r, t.Edge, 1, 10*k)
	p.Border(grow(r, -5*k), t.Inlay, 1, 8*k)
}
