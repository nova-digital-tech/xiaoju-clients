package component

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

const (
	headerHeight = 44
	// headerSide is the room kept on both sides of the title for the back
	// button and the action.
	headerSide = 72
	iconSize   = 22

	// The risky key at a header's left (Design System, FriendsPage: the host's
	// 解散房间): 94 by 44 at least, the icon 7 in, the words 5 after it.
	riskKeyWidth  = 94
	riskKeyIcon   = 20
	riskKeyLeft   = 7
	riskKeyGap    = 5
	riskKeyRight  = 6
	riskKeyRadius = 6
)

// backIcon is the icon 「返回」 of the visual draft.
var backIcon = LineIcon(22, 1.55, "M14 4l-7 7 7 7")

// Header is the top of a page: its title in the middle, the back button when
// onBack is not nil, and what action makes on the right (a HeaderAction), nil
// for nothing.
func Header[T ui.StringValue](title T, onBack, action func()) ui.Element {
	var left func()
	if onBack != nil {
		left = func() { HeaderBack(onBack) }
	}
	return HeaderWith(title, func() float32 { return headerSide }, left, action)
}

// HeaderWith is Header with whatever left makes in the back button's place,
// and side kept free on both sides of the title, which stays in the middle of
// the window.
func HeaderWith[T ui.StringValue](title T, side func() float32, left, action func()) ui.Element {
	return ui.Row().Style(s.Height(headerHeight), s.NoShrink(true), s.Align(s.Center)).Children(func() {
		ui.Row().Style(s.Position(s.Absolute), s.Insets(0), s.Dynamic(func() s.Attr { return s.PaddingX(side()) }), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Text(title).Style(TextStyle(theme.Title18), s.TextColor(theme.Ink), s.LetterSpacing(1), s.SingleLine(true))
		})
		if left != nil {
			left()
		}
		ui.Box().Style(s.Grow(1))
		if action != nil {
			action()
		}
	})
}

// HeaderBack is the back button of a Header.
func HeaderBack(onBack func()) ui.Element {
	// The icon's drawing starts at the page's margin.
	return Key(onBack).Label(locales.Back).Style(s.Width(52), s.Height(s.Fill)).Children(func() {
		IconWash(theme.HoverIconDisc)
		ui.Icon(backIcon).Style(Dip(), s.Width(iconSize), s.Height(iconSize), s.TextColor(theme.Ink))
	})
}

// exitIcon is the door with an arrow out of it.
var exitIcon = LineIcon(riskKeyIcon, 1.55, "M10 2H3v16h7M7 10h12m-5-5 5 5-5 5")

// HeaderRisk is a risky action at the left of a Header, in the back button's
// place: the exit icon and the label are one key, named by the label. What it does
// is asked about before it is done.
func HeaderRisk[T ui.StringValue](label T, onClick func()) ui.Element {
	ink := s.Of(s.TextColor(theme.NavDanger), s.Disabled(s.TextColor(theme.BtnSecondaryDisabledText)))
	return Key(onClick).Style(s.Height(s.Fill), s.MinWidth(riskKeyWidth), s.NoShrink(true), s.Align(s.Start), s.Justify(s.Start)).Children(func() {
		OptionWash(func() s.Color { return theme.HoverOptionWashDanger }, s.Insets(0), s.Radius(riskKeyRadius))
		ui.Row().Style(Dip(), s.Height(s.Fill), s.Align(s.Center), s.Gap(riskKeyGap), s.PaddingLeft(riskKeyLeft), s.PaddingRight(riskKeyRight)).Children(func() {
			ui.Icon(exitIcon).Style(s.Width(riskKeyIcon), s.Height(riskKeyIcon), s.NoShrink(true), ink)
			ui.Text(label).Style(TextStyle(theme.Text14), s.FontWeight(s.Medium), s.NoWrap(true), ink)
		})
	})
}

// HeaderAction is the text button at the right of a Header.
func HeaderAction[T ui.StringValue](label T, onClick func()) ui.Element {
	return Key(onClick).Style(s.Height(s.Fill), s.PaddingLeft(theme.Space8), s.PaddingRight(theme.Space20)).Children(func() {
		PlainWash(s.Insets(theme.Space8, theme.Space12, theme.Space8, 0))
		ui.Text(label).Style(Dip(), TextStyle(theme.Text14), s.FontWeight(s.Semibold), s.NoWrap(true),
			s.TextColor(theme.Ink), s.Disabled(s.TextColor(theme.BtnSecondaryDisabledText)))
	})
}
