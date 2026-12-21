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
	SkinSheet(nil, open, title, body)
}

// SkinSheet is Sheet over a game: a skin with its own overlays
// (skin.Overlay.Own) has the sheet in its look. look may be nil.
func SkinSheet(look func() *skin.Skin, open *ui.Signal[bool], title func() string, body func()) {
	// The app's look, or the skin's.
	o := func() skin.Overlay {
		if look != nil {
			if k := look(); k.Overlay.Own {
				return k.Overlay
			}
		}
		return skin.Overlay{Scrim: theme.Scrim, Face: theme.Paper, Edge: theme.LineCard, Text: theme.Ink}
	}
	corner := func() float32 {
		if look != nil {
			if k := look(); k.Overlay.Own {
				return k.Corner
			}
		}
		return theme.RadiusMd
	}
	ink := s.Dynamic(func() s.Attr { return s.TextColor(o().Text) })
	safe := ui.Current().SafeArea()
	fade := ui.Animate(&ui.Transition{Opacity: true, Pose: true, Animation: ui.Animation{Duration: 240 * time.Millisecond}})
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Justify(s.End), s.Align(s.Stretch), s.Dynamic(func() s.Attr { return s.Background(o().Scrim) }), fade, s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)))
		panel.Label(title).Style(s.Width(s.Fill), s.MaxWidth(theme.SheetMax), s.AlignSelf(s.Center), s.PaddingX(theme.Space20),
			s.Dynamic(func() s.Attr { return s.Of(s.Radius(corner(), corner(), 0, 0), s.Background(o().Face)) }), s.Shadow(theme.ShadowSheet), fade, s.Enter(s.Y(120)), s.Exit(s.Y(120)),
			s.Dynamic(func() s.Attr { return s.PaddingBottom(theme.Space24 + safe.Get().Bottom) }))
		ui.Box().Style(s.Size(s.Px(36), s.Px(4)), s.AlignSelf(s.Center), s.MarginTop(theme.Space8),
			s.Radius(theme.RadiusFull), s.Dynamic(func() s.Attr { return s.Background(o().Text.Alpha(0.3)) }))
		ui.Row().Style(s.Height(headerHeight), s.Align(s.Center)).Children(func() {
			ui.Text(title).Style(TextStyle(theme.Title18), ink, s.LetterSpacing(1), s.Grow(1))
			Pressable(func() { open.Set(false) }).Label(locales.Close).Style(s.Size(s.Px(headerHeight), s.Px(headerHeight)),
				s.Align(s.Center), s.Justify(s.Center), s.Margin(0, -(headerHeight-closeSize)/2, 0, 0)).Children(func() {
				ui.Row().Style(Sink, s.Size(s.Px(closeSize), s.Px(closeSize)), s.Align(s.Center), s.Justify(s.Center),
					s.Radius(theme.RadiusFull), s.BorderWidth(1), s.Dynamic(func() s.Attr {
						if look != nil && look().Overlay.Own {
							return s.BorderColor(o().Edge)
						}
						return s.BorderColor(theme.BtnSecondaryBorder)
					})).Children(func() {
					ui.Icon(closeIcon).Style(s.Size(s.Px(16), s.Px(16)), ink)
				})
			})
		})
		ui.Box().Style(s.Height(1), s.Dynamic(func() s.Attr { return s.Background(o().Edge) }))
		body()
	})
}
