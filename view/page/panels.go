package page

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// panels draws the floating panels, their keys and dialogs of the pages that
// lie on the skin's scene: a replay, a saved game and the simulation.
type panels struct {
	e      Env
	c      *ui.Context
	layout func() int
	wide   func() bool
	// The size of a key's label, in an upright page and in a wide window.
	keyText, keyTextWide float32
}

func newPanels(e Env, keyText, keyTextWide float32) panels {
	layout := band()
	return panels{e: e, c: ui.Current(), layout: layout, wide: func() bool { return layout() == bandWide }, keyText: keyText, keyTextWide: keyTextWide}
}

// ground is the skin's scene behind the page.
func (p panels) ground() {
	paint(ui.Box().AccessHidden(true).Style(toScreenEdges()), func() sceneView { return sceneView{p.e.Skin.Get().Scene, p.layout()} }, func(pt *ui.Painter, r ui.Rect, look sceneView) {
		pt.FillGradient(r, look.Back, 0)
		pt.Image(look.picture(), r, ui.Cover)
		pt.Fill(r, p.e.Skin.Peek().Replay.Veil, 0)
	})
}

// side is the place of a side panel. A window smaller than the draft's takes
// from the side panels and from the room over and under them.
func (p panels) side() s.Attr {
	size := p.c.Size()
	return s.Dynamic(func() s.Attr {
		v := size.Get()
		edge := max(theme.ReplaySideEdge, theme.ReplaySideTop-max(0, theme.WideHeight-v.Height)/2)
		return s.Of(s.Width(max(theme.SideColumn, theme.ReplaySide-max(0, theme.WideWidth-v.Width)/2)), s.MarginY(edge))
	})
}

func (p panels) look() skin.Replay { return p.e.Skin.Get().Replay }

// ink colours an element with one of the skin's colours of the replay.
func (p panels) ink(c func(skin.Replay) s.Color) s.Attr {
	return s.Dynamic(func() s.Attr { return s.TextColor(c(p.look())) })
}

func inkText(k skin.Replay) s.Color   { return k.Text }
func inkSub(k skin.Replay) s.Color    { return k.Sub }
func inkAccent(k skin.Replay) s.Color { return k.Accent }

func (p panels) text(t func() string, step theme.TextStyle, c func(skin.Replay) s.Color) ui.Element {
	return ui.Text(t).Style(component.TextStyle(step), p.ink(c), s.SingleLine(true))
}

// panel gives el the face of a panel.
func (p panels) panel(el ui.Element) ui.Element {
	return el.Style(s.NoShrink(true), s.BorderWidth(1), s.Dynamic(func() s.Attr {
		k := p.look()
		return s.Of(s.Background(k.Panel), s.BorderColor(k.Edge), s.Radius(k.Radius))
	}))
}

func (p panels) line() {
	ui.Box().AccessHidden(true).Style(s.NoShrink(true), s.Height(1), s.Dynamic(func() s.Attr { return s.Background(p.look().Edge) }))
}

// key is a key with a face and, when glyph is not nil, an icon before its label.
func (p panels) key(label func() string, glyph func() *ui.SVG, icon, radius float32, main bool, onClick func()) ui.Element {
	return p.keyWhen(label, glyph, icon, radius, func() bool { return main }, onClick)
}

// keyWhen is a key with the look of the main one while main is true.
func (p panels) keyWhen(label func() string, glyph func() *ui.SVG, icon, radius float32, main func() bool, onClick func()) ui.Element {
	return component.Pressable(onClick).Label(label).Style(s.Height(theme.ReplayKey)).Children(func() {
		ui.Row().Style(component.Sink, s.Grow(1), s.Height(s.Fill), s.PaddingX(theme.Space8), s.Align(s.Center), s.Justify(s.Center), s.Gap(theme.Space8), s.Radius(radius),
			s.Disabled(s.Opacity(theme.ReplayOff)), s.Dynamic(func() s.Attr {
				k := p.look()
				if main() {
					return s.Of(s.Background(k.Primary), s.TextColor(k.OnMain))
				}
				return s.Of(s.Background(k.Wash), s.TextColor(k.Text), s.BorderWidth(1), s.BorderColor(k.Edge))
			})).Children(func() {
			if glyph != nil {
				ui.Icon(glyph).Style(s.Size(s.Px(icon), s.Px(icon)), s.NoShrink(true))
			}
			ui.Text(label).AccessHidden(true).Style(component.TextStyle(theme.ReplayLabel), s.NoWrap(true), s.Dynamic(func() s.Attr {
				if p.wide() {
					return s.FontSize(p.keyTextWide)
				}
				return s.FontSize(p.keyText)
			}))
		})
	})
}

// plainKey is a key without a face, of what content makes.
func (p panels) plainKey(label func() string, width float32, onClick func(), content func()) ui.Element {
	return component.Pressable(onClick).Label(label).Style(s.NoShrink(true), s.Height(theme.ReplayKey), s.MinWidth(width)).Children(func() {
		ui.Row().Style(component.Sink, s.Size(s.Fill, s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(theme.Space4), s.Disabled(s.Opacity(theme.ReplayOff))).Children(content)
	})
}

// dialog is a panel in the middle of what the keyboard leaves of the window.
func (p panels) dialog(open *ui.Signal[bool], label func() string, width float32, scrim func(skin.Replay) s.Color, body func(panel ui.Element)) {
	safe := p.c.SafeArea()
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Align(s.Center), s.Justify(s.Center), s.Dynamic(func() s.Attr {
			v := safe.Get()
			return s.Of(s.Padding(v.Top, theme.Space16, v.Bottom), s.Background(scrim(p.look())))
		}))
		p.panel(panel).Label(label).Style(s.Width(s.Fill), s.MaxWidth(width))
		body(panel)
	})
}

// heading is the title of a dialog: larger in a wide window.
func (p panels) heading(label func() string) {
	p.text(label, theme.ReplayLabel, inkText).Style(s.TextAlign(s.Center), s.Dynamic(func() s.Attr {
		if p.wide() {
			return s.FontSize(theme.Title18.Size)
		}
		return s.Of()
	}))
}
