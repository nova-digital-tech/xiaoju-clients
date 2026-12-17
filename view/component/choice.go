package component

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

const (
	choiceHeight = 85
	choiceInset  = 11 // from the card's edge to the picture
)

// Choice is what a ChoiceCard shows.
type Choice struct {
	Picture  func() // makes the picture at the left, 65 high at most
	Title    func() string
	Text     func() string
	Note     func() string // at the right, such as 「使用中」
	Selected func() bool
}

// ChoiceCard is one of a few cards to choose from, as wide as its parent.
// Pressing it only calls onClick; Selected says which card is chosen.
// Disabled is set on the element it returns.
func ChoiceCard(c Choice, onClick func()) ui.Element {
	off := s.Disabled(s.TextColor(theme.BtnSecondaryDisabledText))
	return Pressable(onClick).Role(ui.RoleRadio).Checked(c.Selected).Label(c.Title).Description(c.Text).
		Style(s.Width(s.Fill), s.Height(choiceHeight), s.NoShrink(true)).Children(func() {
		ui.Row().Style(Sink, s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Gap(theme.Space16), s.Radius(theme.RadiusMd), s.Background(theme.Paper),
			s.Dynamic(func() s.Attr {
				width, colour := float32(1), theme.Line
				if c.Selected() {
					width, colour = 1.6, theme.Ink
				}
				return s.Of(s.BorderWidth(width), s.BorderColor(colour), s.PaddingX(choiceInset-width))
			})).Children(func() {
			ui.Box().AccessHidden(true).Style(s.NoShrink(true), s.Disabled(s.Opacity(0.4))).Children(c.Picture)
			ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
				ui.Text(c.Title).Style(TextStyle(theme.Text16), s.SingleLine(true), s.TextColor(theme.Ink), off)
				ui.Text(c.Text).Style(TextStyle(theme.Text12), s.TextColor(theme.InkMuted), off)
			})
			ui.Text(c.Note).Style(TextStyle(theme.Text12), s.NoShrink(true), s.Dynamic(func() s.Attr {
				if c.Selected() {
					return s.Of(s.TextColor(theme.GoldText), s.FontWeight(s.Semibold))
				}
				return s.TextColor(theme.InkMuted)
			}), off)
		})
	})
}
