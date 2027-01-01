package page

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// panels draws the dialogs and the menu over the pages round one board
// (surface). In an upright page they are laid out for one theme.PopupWidth
// wide and shown as much larger or smaller as it is; in a wide window they keep
// their size.
type panels struct {
	e    Env // whose sheets and dialogs lie as the page's own do
	c    *ui.Context
	l    func() studyLayout
	wide func() bool
	// The size of a key's label, in an upright page and in a wide window.
	keyText, keyTextWide float32
}

func newPanels(e Env, keyText, keyTextWide float32) panels {
	size := pageRoom()
	l := ui.NewMemo(func() studyLayout {
		v := size()
		return studyLayoutOf(v.Width, v.Height, e.Skin.Get().Stacked)
	}).Get
	p := panels{e: e, c: ui.Current(), l: l, wide: func() bool { return l().band == bandWide }, keyText: keyText, keyTextWide: keyTextWide}
	safe := p.c.SafeArea()
	p.e.spot = func() skin.Spot {
		if p.wide() {
			return skin.Spot{Middle: true}
		}
		in := safe.Get()
		return skin.Spot{Zoom: l().popup(), High: p.c.Size().Get().Height - in.Top - in.Bottom - 2*theme.SheetEdge}
	}
	return p
}

// popup is how large a panel over the page is shown.
func (l studyLayout) popup() float32 {
	if l.band == bandWide {
		return 1
	}
	return min(l.w/theme.PopupWidth, l.h/theme.PopupHeight, theme.PopupMost)
}

// high is the height of a row of a panel, high of its own units, that still
// takes a press where the panel is shown smaller.
func (p panels) high(high float32) s.Attr {
	return s.Dynamic(func() s.Attr { return s.Height(max(high, theme.ReplayKey/p.l().popup())) })
}

func (p panels) look() skin.Replay { return p.e.Skin.Get().Replay }

// ink colours an element with one of the skin's colours of the replay.
func (p panels) ink(c func(skin.Replay) s.Color) s.Attr {
	return s.Dynamic(func() s.Attr { return s.TextColor(c(p.look())) })
}

func inkText(k skin.Replay) s.Color   { return k.Text }
func inkSub(k skin.Replay) s.Color    { return k.Sub }
func inkAccent(k skin.Replay) s.Color { return k.Accent }
func inkRed(k skin.Replay) s.Color    { return k.Red }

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

// choice is a key of a dialog; main is the one it is for.
func (p panels) choice(label func() string, main bool, onClick func()) ui.Element {
	return component.Pressable(onClick).Label(label).Style(p.high(theme.ReplayKey), s.MinWidth(0)).Children(func() {
		ui.Row().Style(component.Sink, s.Grow(1), s.Height(s.Fill), s.PaddingX(theme.Space8), s.Align(s.Center), s.Justify(s.Center), s.Radius(theme.ReplayKeyRadius),
			s.Disabled(s.Opacity(theme.ReplayOff)), s.Dynamic(func() s.Attr {
				k := p.look()
				if main {
					return s.Of(s.Background(k.Primary), s.TextColor(k.OnMain))
				}
				return s.Of(s.Background(k.Wash), s.TextColor(k.Text), s.BorderWidth(1), s.BorderColor(k.Edge))
			})).Children(func() {
			component.KeyLit(s.Radius(theme.ReplayKeyRadius))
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
	return component.Pressable(onClick).Label(label).Style(s.NoShrink(true), p.high(theme.ReplayKey), s.MinWidth(width)).Children(func() {
		ui.Row().Style(component.Sink, s.Size(s.Fill, s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(theme.Space4), s.Disabled(s.Opacity(theme.ReplayOff))).Children(func() {
			component.IconLit()
			content()
		})
	})
}

// dialog is a panel in the middle of what the keyboard leaves of the window.
func (p panels) dialog(open *ui.Signal[bool], label func() string, width float32, body func(panel ui.Element)) {
	safe := p.c.SafeArea()
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Background(theme.Scrim), s.Align(s.Center), s.Justify(s.Center), s.Dynamic(func() s.Attr {
			v := safe.Get()
			return s.Padding(v.Top, 0, v.Bottom)
		}))
		p.panel(panel).Label(label).Style(s.Width(width), s.Dynamic(func() s.Attr { return s.Scale(p.l().popup()) }))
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

// nameField is where a dialog asks for the name of a saved game, with what is wrong under it;
// edited hears of a change, and enter is the key 完成.
func (p panels) nameField(name *ui.Signal[string], problem func() string, edited func(), busy func() bool, enter func()) {
	in := component.TextInput(name, locales.SavedName, nil, enter)
	in.Label(locales.SavedName).Error(problem)
	in.MaxLength(maxSavedName).ReturnKey(ui.ReturnDone).OnChange(edited).Disabled(busy)
	in.AutoFocus()
	ui.Text(problem).AccessHidden(true).Style(component.TextStyle(theme.Text12), s.Height(theme.Space32), s.PaddingY(theme.Space8), s.TextAlign(s.Center), s.FontWeight(s.Semibold),
		p.ink(inkRed))
}
