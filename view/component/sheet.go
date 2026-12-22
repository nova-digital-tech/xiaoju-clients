package component

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// closeIcon is the icon 「关闭」 of the visual draft.
var closeIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 22 22" fill="none" stroke="currentColor" stroke-width="1.55" stroke-linecap="round" stroke-linejoin="round"><path d="M5 5l12 12M17 5L5 17"/></svg>`))

const closeSize = 28

// Sheet is a panel (底部弹层) that comes up from the bottom of the window while
// open is true, with a title and what body makes. The close button, a press
// outside it and Escape, which is also Android's Back, close it.
func Sheet(open *ui.Signal[bool], title func() string, body func()) {
	SkinSheet(open, AppOverlay, title, body)
}

// AppOverlay is the app's own look of a panel, off the game pages.
func AppOverlay() skin.Overlay { return skin.Overlay{} }

// SkinSheet is a Sheet over a game, in the skin's look when that has its own.
func SkinSheet(open *ui.Signal[bool], look func() skin.Overlay, title func() string, body func()) {
	// in is c, or in a skin with its own look what of picks.
	in := func(c s.Color, of func(skin.Overlay) s.Color) s.Color {
		if o := look(); o.Own {
			return of(o)
		}
		return c
	}
	text := s.Dynamic(func() s.Attr { return s.TextColor(in(theme.Ink, func(o skin.Overlay) s.Color { return o.Text })) })
	safe := ui.Current().SafeArea()
	fade := ui.Animate(&ui.Transition{Opacity: true, Pose: true, Animation: ui.Animation{Duration: 240 * time.Millisecond}})
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Justify(s.End), s.Align(s.Stretch), s.Dynamic(func() s.Attr { return s.Background(in(theme.Scrim, func(o skin.Overlay) s.Color { return o.Scrim })) }), fade, s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)))
		panel.Label(title).Style(s.Width(s.Fill), s.MaxWidth(theme.SheetMax), s.AlignSelf(s.Center), s.PaddingX(theme.Space20), s.Radius(theme.RadiusMd, theme.RadiusMd, 0, 0),
			s.Dynamic(func() s.Attr {
				if o := look(); o.Own {
					return s.Of(s.Background(o.Face), s.BorderWidth(theme.OverlayEdge), s.BorderColor(o.Edge))
				}
				return s.Background(theme.Paper)
			}), s.Shadow(theme.ShadowSheet), fade, s.Enter(s.Y(120)), s.Exit(s.Y(120)),
			s.Dynamic(func() s.Attr { return s.PaddingBottom(theme.Space24 + safe.Get().Bottom) }))
		ui.Box().Style(s.Size(s.Px(36), s.Px(4)), s.AlignSelf(s.Center), s.MarginTop(theme.Space8),
			s.Radius(theme.RadiusFull), s.Background(theme.Ink.Alpha(0.3)))
		ui.Row().Style(s.Height(headerHeight), s.Align(s.Center)).Children(func() {
			ui.Text(title).Style(TextStyle(theme.Title18), text, s.LetterSpacing(1), s.Grow(1))
			Pressable(func() { open.Set(false) }).Label(locales.Close).Style(s.Size(s.Px(headerHeight), s.Px(headerHeight)),
				s.Align(s.Center), s.Justify(s.Center), s.Margin(0, -(headerHeight-closeSize)/2, 0, 0)).Children(func() {
				ui.Row().Style(Sink, s.Size(s.Px(closeSize), s.Px(closeSize)), s.Align(s.Center), s.Justify(s.Center),
					s.Radius(theme.RadiusFull), s.BorderWidth(1), s.BorderColor(theme.BtnSecondaryBorder)).Children(func() {
					ui.Icon(closeIcon).Style(s.Size(s.Px(16), s.Px(16)), text)
				})
			})
		})
		ui.Box().Style(s.Height(1), s.Dynamic(func() s.Attr { return s.Background(in(theme.LineCard, func(o skin.Overlay) s.Color { return o.Line })) }))
		body()
	})
}
