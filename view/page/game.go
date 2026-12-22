package page

import (
	"math"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// The icons of the game menu, as the visual draft draws them.
var (
	menuIcon    = icon("M4 6h14M4 11h14M4 16h14")
	undoIcon    = icon("M7 8h7a5 5 0 0 1 0 10H8M10 4 6 8l4 4")
	restartIcon = icon("M4 11a7 7 0 1 0 2.2-5.1M4 3v4.5h4.5")
	resignIcon  = icon("M5 20V3M5 4h11l-2.5 4 2.5 4H5")
	closeIcon   = icon("M5 5l12 12M17 5L5 17")
	reviewIcon  = icon("M4 11a7 7 0 1 0 2.2-5.1M4 3v4.5h4.5M11 7.5V11l2.5 1.8")
)

// exits are the questions of a game page about ending the game under way:
// 退出棋局, 认输 and, on a desktop, quitting the app with the window's close
// button. Only one is open at a time; cancelling, or Escape, sends nothing and
// leaves the clock running (product doc §12.2).
type exits struct {
	leaving, resigning, closing *ui.Signal[bool]
	underWay                    func() bool
	others                      func() // closes what else the page asks
}

// exitTexts is what the questions say about this game, line by line; "" for
// none.
type exitTexts struct {
	rated    func() string // of the first two: that the result counts
	goes     func() string // of leaving: what becomes of the room
	closeApp func() string
}

// newExits makes the questions, over the window. Leaving and resigning wait
// while disabled, saying note; both nil for a game that needs no server.
func newExits(e Env, underWay func() bool, others func(), t exitTexts, disabled func() bool, note func() string, leave, resign func()) *exits {
	x := &exits{ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false), underWay, others}
	ask := func(open *ui.Signal[bool], c component.Confirm) {
		c.Cancel, c.Danger, c.Look = locales.KeepPlaying, true, e.overlay
		component.ConfirmDialog(open, c)
	}
	lines := func(parts ...func() string) func() string {
		return func() string {
			var out []string
			for _, p := range parts {
				if p == nil {
					continue
				}
				if l := p(); l != "" {
					out = append(out, l)
				}
			}
			return strings.Join(out, "\n")
		}
	}
	ask(x.leaving, component.Confirm{Title: locales.LeaveTitle, Text: lines(locales.LeaveText, t.rated, t.goes), Confirm: locales.LeaveConfirm,
		Disabled: disabled, Note: note, OnConfirm: leave})
	ask(x.resigning, component.Confirm{Title: locales.ResignTitle, Text: lines(locales.ResignText, t.rated), Confirm: locales.ResignConfirm,
		Disabled: disabled, Note: note, OnConfirm: resign})
	ask(x.closing, component.Confirm{Title: locales.CloseAppTitle, Text: t.closeApp, Confirm: locales.CloseApp, OnConfirm: e.Quit})
	e.BeforeClose(func() bool { return x.may(x.closing) })
	ui.OnCleanup(func() { e.BeforeClose(nil) })
	return x
}

// may is whether nothing is at stake; else it asks open's question in place of
// any other.
func (x *exits) may(open *ui.Signal[bool]) bool {
	if !x.underWay() {
		return true
	}
	x.shut()
	open.Set(true)
	return false
}

// shut closes every question: another is asked, or the game ended.
func (x *exits) shut() {
	x.leaving.Set(false)
	x.resigning.Set(false)
	x.closing.Set(false)
	x.others()
}

// menuItem is a line of the game menu.
type menuItem struct {
	icon   *ui.SVG
	label  func() string
	danger bool
	// off is why the item cannot be used now, "" when it can; nil for an item
	// always usable. An item that cannot be used is grey, its reason beside it.
	off func() string
	do  func()
	// note is a word beside an item that can be used.
	note string
	// gone is whether the game never has the item (a takeback in a rated
	// game): the menu shows it grey, a wide window's row of keys leaves it out.
	gone func() bool
}

// gameMenu is the menu key at the lower left of a game and the column of tool
// keys (工具键菜单) that rises from it, on a tray. From end on, the keys are
// those that end the game, apart from the rest (product doc §11.1). While it
// is open the menu key shows 关闭 in its place; a press on it, outside the
// tray, or Escape closes it. open is whether it is open.
func gameMenu(e Env, open *ui.Signal[bool], items []menuItem, end int) {
	toolMenu(e, open, menuIcon, locales.GameMenu, items, end)
}

// toolMenu is gameMenu with the key's glyph and label, which name the menu.
func toolMenu(e Env, open *ui.Signal[bool], glyph *ui.SVG, label func() string, items []menuItem, end int) {
	key := menuKey(e, func() skin.Button { return e.Skin.Get().Key }, glyph, label, func() { open.Set(true) })
	look := func() skin.ToolMenu { return e.Skin.Get().Menu }
	fade := ui.Animate(&ui.Transition{Opacity: true, Pose: true, Animation: ui.Animation{Duration: 160 * time.Millisecond}})
	ui.DialogBase(open, func(backdrop, dialog ui.Element) {
		shut := func() { open.Set(false) }
		backdrop.Style(s.Dynamic(func() s.Attr { return s.Background(e.overlay().Scrim) }), fade, s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)))
		backdrop.OnPointer(func(ev ui.PointerEvent) {
			if ev.Kind == ui.PointerPress {
				shut()
			}
		})
		dialog.Label(label).OverlayShortcut(0, ui.KeyEscape, shut)
		// The panel lies over the menu key: the tray, then the key, now 关闭.
		ui.AttachTo(key, ui.Placement{Side: ui.SideTop, Align: s.Start, Offset: -ui.Untrack(e.Skin.Get).KeySize, EdgeMargin: -1}, func(panel ui.Element) {
			panel.Role(ui.RoleGroup).Label(label).Style(s.Gap(theme.Space4), s.Align(s.Start))
			tray := ui.Column().Style(s.Padding(theme.ToolTrayPadding), s.Gap(theme.ToolKeyGap), s.Align(s.Stretch), fade, s.Enter(s.Opacity(0), s.Y(theme.MenuRise)), s.Exit(s.Opacity(0)))
			paint(tray, look, func(p *ui.Painter, r ui.Rect, k skin.ToolMenu) {
				p.Shadow(r, theme.RadiusMd, 0, theme.Space4, theme.Space8, 0, theme.ToolShadow.Alpha(0.35))
				p.Fill(r, k.Tray, theme.RadiusMd)
				p.Border(r, k.TrayEdge, 1, theme.RadiusMd)
				p.Line(r.X+theme.Space8, r.Y+1.5, r.X+r.W-theme.Space8, r.Y+1.5, 1, k.Line)
			})
			tray.Children(func() {
				for i, it := range items {
					if i == end && i > 0 {
						line := ui.Box().AccessHidden(true).Style(s.Height(theme.ToolGroupGap-theme.ToolKeyGap), s.NoShrink(true))
						paint(line, look, func(p *ui.Painter, r ui.Rect, k skin.ToolMenu) {
							p.Line(r.X+1, r.Y+r.H/2, r.X+r.W-1, r.Y+r.H/2, 1, k.Line)
						})
					}
					toolKey(look, it, func() {
						if open.Peek() { // a menu fading out takes no second press
							shut()
							it.do()
						}
					})
				}
			})
			menuKey(e, func() skin.Button { return e.Skin.Get().KeyOn }, closeIcon, locales.Close, shut)
		})
	})
}

// menuKey is the key at the lower left, in the look of k.
func menuKey(e Env, k func() skin.Button, glyph *ui.SVG, label func() string, onClick func()) ui.Element {
	return component.Pressable(onClick).Label(label).
		Style(s.NoShrink(true), s.Dynamic(func() s.Attr {
			look := e.Skin.Get()
			return s.Of(s.Size(s.Px(look.KeySize), s.Px(look.KeySize)), s.Padding(look.KeyInset))
		})).Children(func() {
		face := ui.Row().Style(component.Sink, s.Size(s.Fill, s.Fill), s.Align(s.Center), s.Justify(s.Center))
		paint(face, k, drawKey)
		face.Children(func() {
			ui.Icon(glyph).Style(s.Size(s.Px(theme.MenuKeyIcon), s.Px(theme.MenuKeyIcon)), s.Dynamic(func() s.Attr { return s.TextColor(k().Ink) }))
		})
	})
}

// drawKey draws a raised key: its base below, its face, its edge and the thin
// line inside. A look without a face draws nothing.
func drawKey(p *ui.Painter, r ui.Rect, k skin.Button) {
	radius := float32(theme.RadiusSm)
	if k.Radius > 0 {
		radius = min(k.Radius, r.H/2)
	}
	depth := float32(theme.ToolBase)
	if k.Depth > 0 {
		depth = k.Depth
	}
	p.Fill(ui.Rect{X: r.X, Y: r.Y + depth, W: r.W, H: r.H}, k.Base, radius)
	p.FillGradient(r, k.Face, radius)
	p.Border(r, k.Edge, 1, radius)
	p.Border(grow(r, -theme.ToolInset), k.Inner, 1, theme.RadiusSm/2)
}

// toolKey is a key of the menu: its icon above its label. A key that cannot
// be used is grey, with its reason on a tag at its top right.
func toolKey(look func() skin.ToolMenu, it menuItem, onClick func()) ui.Element {
	off := func() bool { return it.off != nil && it.off() != "" }
	k := func() skin.Button {
		if off() {
			return look().KeyOff
		}
		return look().Key
	}
	ink := func() s.Color {
		if it.danger && !off() {
			return look().Danger
		}
		return k().Ink
	}
	key := component.Pressable(onClick).Label(it.label).Style(s.Height(theme.ToolKey), s.MinWidth(theme.ToolKey), s.NoShrink(true))
	note := func() string {
		if off() {
			return it.off()
		}
		return it.note
	}
	if it.off != nil {
		key.Disabled(off)
	}
	return key.Children(func() {
		face := ui.Column().Style(component.Sink, s.Size(s.Fill, s.Fill), s.PaddingX(theme.ToolTrayPadding), s.Align(s.Center), s.Justify(s.Center), s.Gap(theme.Space4))
		paint(face, k, drawKey)
		face.Children(func() {
			ui.Icon(it.icon).Style(s.Size(s.Px(theme.ToolKeyIcon), s.Px(theme.ToolKeyIcon)), s.Dynamic(func() s.Attr { return s.TextColor(ink()) }))
			ui.Text(it.label).AccessHidden(true).Style(component.TextStyle(theme.Text10), s.FontWeight(s.Semibold), s.NoWrap(true), s.Dynamic(func() s.Attr { return s.TextColor(ink()) }))
		})
		if it.off == nil && it.note == "" {
			return
		}
		ui.Show(func() bool { return note() != "" }, func() {
			tag := ui.Row().Style(s.Position(s.Absolute), s.Top(-theme.ToolNoteRise), s.Right(-theme.Space4), s.Height(theme.ToolNoteHeight),
				s.PaddingX(theme.Space4), s.Align(s.Center), s.Radius(theme.RadiusFull), s.BorderWidth(1),
				s.Dynamic(func() s.Attr { return s.BorderColor(look().Note.Edge) }))
			paint(tag, func() skin.Label { return look().Note }, func(p *ui.Painter, r ui.Rect, l skin.Label) { p.FillGradient(r, l.Face, r.H/2) })
			tag.Children(func() {
				ui.Text(note).Style(component.TextStyle(theme.Text10), s.NoWrap(true), s.Dynamic(func() s.Attr { return s.TextColor(look().Note.Text) }))
			})
		})
	})
}

// boardPrefs are the board's settings, shared by the settings page and the
// settings inside a game: the move sound, the piece voice, on a phone the
// vibration, the coordinates and the skin.
func boardPrefs(e Env) {
	pref(locales.MoveSound, func() ui.Element {
		return component.Switch(locales.MoveSound, func() bool { return e.Settings.Get().MoveSound }, locales.SwitchOn, locales.SwitchOff, e.Core.SetMoveSound)
	})
	pref(locales.PieceVoice, func() ui.Element {
		return component.Switch(locales.PieceVoice, func() bool { return e.Settings.Get().PieceVoice }, locales.SwitchOn, locales.SwitchOff, e.Core.SetPieceVoice)
	})
	if e.Phone() { // only a phone vibrates
		pref(locales.Vibrate, func() ui.Element {
			return component.Switch(locales.Vibrate, func() bool { return e.Settings.Get().Vibrate }, locales.SwitchOn, locales.SwitchOff, e.Core.SetVibrate)
		})
	}
	pref(locales.Coordinates, func() ui.Element {
		return component.Switch(locales.Coordinates, func() bool { return e.Settings.Get().Coordinates }, locales.Show, locales.Hide, e.Core.SetCoordinates)
	})
	skins(e)
}

// boardSettings is the sheet 棋盘设置 over a game while open. A change shows at
// once, and the game goes on below it.
func boardSettings(e Env, open *ui.Signal[bool]) {
	component.SkinSheet(open, e.overlay, locales.BoardSettings, func() {
		ui.Column().Children(func() { boardPrefs(e) })
	})
}

// mateWait is how long a result waits after a checkmate: the move comes down
// (the slower pace's 600 ms) and the seal 絕殺 has its time on the board.
const mateWait = 600*time.Millisecond + component.StampMateTime

// afterSeal returns what a page calls as its game ends or starts again, to
// show or hide its result: at once, but after a checkmate only when the seal
// has had its time.
func afterSeal(show func(bool)) func(now bool, st rules.Status) {
	c := ui.Current()
	stop := func() {}
	ui.OnCleanup(func() { stop() })
	playing := false // the page has shown the game going on: a game found over has no seal to wait for
	return func(now bool, st rules.Status) {
		stop()
		stop = func() {}
		if now && playing && st.Over && st.Reason == rules.ReasonCheckmate {
			playing = false
			stop = c.After(mateWait, func() { show(true) })
			return
		}
		playing = !now
		show(now)
	}
}

// sealLook is what the result seal is drawn from: its colour, the colour of
// its paper marks, and the outcome, which picks its roughness.
type sealLook struct {
	face, paper s.Color
	outcome     int
}

// drawSeal draws the large seal of seal.html (sealSquare) in r, on the
// draft's 100-unit square: an uneven square with its top-right corner gone, an
// inner frame broken in places, a few stray strokes outside, and spots where
// the ink did not take. The draft roughens it all with a noise filter, which
// MyGo lacks: here every line is cut into short pieces moved a little at
// random, the same each time, and each outcome has its own roughness.
func drawSeal(p *ui.Painter, r ui.Rect, l sealLook) {
	seed := uint32(3 + 5*l.outcome)
	rnd := func() float32 { // -1 to 1
		seed = seed*1664525 + 1013904223
		return float32(seed>>8)/(1<<23) - 1
	}
	k := r.W / 100
	at := func(x, y float32) (float32, float32) { return r.X + x*k, r.Y + y*r.H/100 }
	// rough is the line through pts (x, y pairs) cut into pieces of step,
	// each end moved across the line by a wave of up to amp: two slow waves
	// of random phase, for the lumps of a stamped edge;
	// bite is how often a point is pushed further in, as a chip off the edge.
	// A closed line goes clockwise, so that in is to the right of the way.
	rough := func(closed bool, step, amp, bite float32, pts ...float32) *ui.Path {
		var pa ui.Path
		p1, p2 := float64(rnd())*math.Pi, float64(rnd())*math.Pi
		var u float64 // how far along the line
		n := len(pts) / 2
		ends := n - 1
		if closed {
			ends = n
		}
		for e := 0; e < ends; e++ {
			x0, y0 := pts[2*e], pts[2*e+1]
			x1, y1 := pts[2*((e+1)%n)], pts[2*((e+1)%n)+1]
			dx, dy := x1-x0, y1-y0
			d := float32(math.Hypot(float64(dx), float64(dy)))
			nx, ny := -dy/d, dx/d
			parts := max(1, int(d/step))
			for i := 0; i < parts || (!closed && e == ends-1 && i == parts); i++ {
				t := float32(i) / float32(parts)
				w := 0.6*math.Sin(u*2*math.Pi/15+p1) + 0.4*math.Sin(u*2*math.Pi/7+p2)
				off := amp * float32(w)
				if rnd() > 1-2*bite {
					off = amp * 2.2
				}
				x, y := at(x0+dx*t+nx*off, y0+dy*t+ny*off)
				if e == 0 && i == 0 {
					pa.MoveTo(x, y)
				} else {
					pa.LineTo(x, y)
				}
				u += float64(d) / float64(parts)
			}
		}
		if closed {
			pa.Close()
		}
		return &pa
	}
	p.FillPath(rough(true, 1.5, 1.2, 0.015,
		13, 14, 50, 11.5, 79, 12.6, 81.5, 15.5, 84, 18.6, 86.3, 21.6, 88.2, 24.6, 89, 50, 87.5, 88, 51, 89.5, 12, 87.5, 10.5, 52), l.face)
	frame := rough(true, 1.5, 0.7, 0, 19, 19.5, 50, 17.5, 81.5, 19, 83, 50, 82, 82, 50, 83.5, 18, 82, 17, 50)
	p.StrokePath(frame.Dash(0, 46*k, 4*k, 30*k, 3*k, 58*k, 6*k, 24*k, 3*k, 70*k, 5*k, 40*k, 400*k), 1.5*k, l.paper.Alpha(0.85))
	p.StrokePath(rough(false, 1.5, 0.5, 0, 20, 6.5, 62, 4.5).Dash(0, 14*k, 5*k, 20*k, 60*k), 2*k, l.face)
	p.StrokePath(rough(false, 1.5, 0.5, 0, 94.5, 34, 95.5, 74).Dash(0, 18*k, 6*k, 9*k, 60*k), 2*k, l.face)
	p.StrokePath(rough(false, 1.5, 0.5, 0, 5, 40, 5.5, 62), 1.6*k, l.face)
	// Spots where the ink did not take: small uneven blots of paper.
	for range 26 {
		cx, cy, size := 16+68*(rnd()+1)/2, 16+68*(rnd()+1)/2, 0.35+0.45*(rnd()+1)
		var pts []float32
		for a := range 6 {
			ang := float64(a) * math.Pi / 3
			rad := size * (1 + 0.35*rnd())
			pts = append(pts, cx+rad*float32(math.Cos(ang)), cy+rad*float32(math.Sin(ang)))
		}
		p.FillPath(rough(true, 100, 0, 0, pts...), l.paper.Alpha(0.8))
	}
}
