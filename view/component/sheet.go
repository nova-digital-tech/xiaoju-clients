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
var closeIcon = LineIcon(22, 1.55, "M5 5l12 12M17 5L5 17")

// Sheet is a panel (底部弹层) that comes up from the bottom of the window while
// open is true, with a title and what body makes. The close button, a press
// outside it and Escape, which is also Android's Back, close it. It floats
// theme.SheetEdge from the window's edges, the system's bars and the keyboard.
// In a low window the body scrolls; the title and what foot makes stay.
func Sheet(open *ui.Signal[bool], title func() string, body func(), foot ...func()) {
	SkinSheet(open, nil, title, body, foot...)
}

// AppOverlay is the app's own look of a panel, off the game pages.
func AppOverlay() skin.Overlay { return skin.Overlay{} }

// SkinSheet is a Sheet over a game, in the skin's look when that has its own;
// a nil look is the app's.
func SkinSheet(open *ui.Signal[bool], look func() skin.Overlay, title func() string, body func(), foot ...func()) {
	FixedSheet(open, look, title, func() {
		ui.ScrollView().Style(s.Shrink(1), s.MinHeight(0)).Children(body)
		for _, f := range foot {
			ui.Column().Style(s.NoShrink(true)).Children(f)
		}
	})
}

// FixedSheet is a SkinSheet whose body does not scroll as a whole: it gives
// way itself where the window is low.
func FixedSheet(open *ui.Signal[bool], look func() skin.Overlay, title func() string, body func()) {
	key, wash, sink := Pressable, s.Of(), Sink
	if look == nil { // the app's own: with the mouse's feedback
		look, key = AppOverlay, Key
		wash, sink = Feedback(false, s.Background(theme.HoverIconWash), s.Background(theme.HoverIconWash)), Dip()
	}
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
		backdrop.Style(s.Justify(s.End), s.Align(s.Stretch), s.Dynamic(func() s.Attr {
			// The insets hold the keyboard while it is up, else the system's bar.
			const edge = theme.SheetEdge
			v, spot := safe.Get(), look().Spot
			place := s.Of(s.Padding(edge+v.Top, edge+v.Right, edge+v.Bottom, edge+v.Left), s.Background(theme.Scrim))
			switch {
			case spot.Middle:
				return s.Of(place, s.Justify(s.Center))
			case spot.Width > 0:
				return s.Of(place, s.PaddingLeft(v.Left+spot.Left), s.PaddingBottom(v.Bottom+spot.Foot))
			}
			return place
		}), fade, s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)))
		panel.Label(title).Style(s.Width(s.Fill), s.MaxWidth(theme.SheetMax), s.AlignSelf(s.Center), s.Shrink(1), s.MinHeight(0),
			s.Padding(0, theme.SheetInset-1, theme.SheetInset-1), s.BorderWidth(1),
			s.Dynamic(func() s.Attr {
				if o := look(); o.Own {
					return s.Of(s.Background(o.Face), s.BorderColor(o.SheetEdge), s.Radius(o.SheetRadius))
				}
				return s.Of(s.Background(theme.Paper), s.BorderColor(theme.DialogBorder), s.Radius(theme.RadiusSheet))
			}), s.Shadow(theme.ShadowSheet), s.Dynamic(func() s.Attr {
				switch spot := look().Spot; {
				case spot.Width > 0:
					return s.Of(s.Width(spot.Width), s.AlignSelf(s.Start))
				case spot.Zoom > 0:
					return s.Of(spot.Attr(0.5, 1), s.Width(theme.PopupSheet), s.MaxHeight(spot.High/spot.Zoom))
				}
				return s.Of()
			}), fade, s.Enter(s.Y(120)), s.Exit(s.Y(120)))
		ui.Box().AccessHidden(true).Style(s.Size(s.Px(36), s.Px(3)), s.Position(s.Absolute), s.Top(theme.SheetBar), s.Left(s.Percent(50)), s.MarginLeft(-18),
			s.Radius(theme.RadiusFull), s.Background(theme.Ink.Alpha(0.3)))
		ui.Row().Style(s.NoShrink(true), s.Height(theme.SheetTop-1), s.PaddingTop(theme.SheetBar+2), s.Align(s.Center)).Children(func() {
			ui.Text(title).Style(TextStyle(theme.Text16), text, s.FontWeight(s.Semibold), s.LetterSpacing(1), s.Grow(1), s.Basis(0), s.SingleLine(true))
			// What takes a press reaches over the line and the inset.
			key(func() { open.Set(false) }).Label(locales.Close).Style(s.NoShrink(true), s.Size(s.Px(headerHeight), s.Px(headerHeight)),
				s.Align(s.Center), s.Justify(s.Center), s.Margin(0, -(headerHeight-theme.SheetClose)/2, 0, 0)).Children(func() {
				ui.Row().Style(sink, s.Size(s.Px(theme.SheetClose), s.Px(theme.SheetClose)), s.Align(s.Center), s.Justify(s.Center),
					s.Radius(theme.RadiusFull), s.BorderWidth(1), s.BorderColor(theme.BtnSecondaryBorder), wash).Children(func() {
					ui.Icon(closeIcon).Style(s.Size(s.Px(16), s.Px(16)), text)
				})
			})
		})
		ui.Box().Style(s.NoShrink(true), s.Height(1), s.Dynamic(func() s.Attr { return s.Background(in(theme.LineCard, func(o skin.Overlay) s.Color { return o.Line })) }))
		body()
	})
}
