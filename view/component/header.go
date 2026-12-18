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
)

// backIcon is the icon 「返回」 of the visual draft.
var backIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 22 22" fill="none" stroke="currentColor" stroke-width="1.55" stroke-linecap="round" stroke-linejoin="round"><path d="M14 4l-7 7 7 7"/></svg>`))

// Header is the top of a page: its title in the middle, the back button when
// onBack is not nil, and what action makes on the right (a HeaderAction), nil
// for nothing.
func Header[T ui.StringValue](title T, onBack, action func()) ui.Element {
	return HeaderWith(locales.Back, title, onBack, action)
}

// HeaderWith is a Header whose back button is named by back, for a page that
// speaks another language than the app (the log-in pages).
func HeaderWith[T ui.StringValue](back func() string, title T, onBack, action func()) ui.Element {
	return ui.Row().Style(s.Height(headerHeight), s.NoShrink(true), s.Align(s.Center)).Children(func() {
		ui.Row().Style(s.Position(s.Absolute), s.Insets(0), s.PaddingX(headerSide), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Text(title).Style(TextStyle(theme.Title18), s.TextColor(theme.Ink), s.LetterSpacing(1), s.SingleLine(true))
		})
		if onBack != nil {
			// The icon's drawing starts at the page's margin.
			Pressable(onBack).Label(back).Style(s.Width(52), s.Height(s.Fill)).Children(func() {
				ui.Icon(backIcon).Style(Sink, s.Width(iconSize), s.Height(iconSize), s.TextColor(theme.Ink))
			})
		}
		ui.Box().Style(s.Grow(1))
		if action != nil {
			action()
		}
	})
}

// HeaderAction is the text button at the right of a Header.
func HeaderAction[T ui.StringValue](label T, onClick func()) ui.Element {
	return Pressable(onClick).Style(s.Height(s.Fill), s.PaddingLeft(theme.Space8), s.PaddingRight(theme.Space20)).Children(func() {
		ui.Text(label).Style(Sink, TextStyle(theme.Text14), s.FontWeight(s.Semibold), s.NoWrap(true),
			s.TextColor(theme.Ink), s.Disabled(s.TextColor(theme.BtnSecondaryDisabledText)))
	})
}
