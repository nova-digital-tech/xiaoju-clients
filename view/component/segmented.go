package component

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// Segmented is a choice of one of a few options side by side (分段选择), as
// wide as its parent. name gives an option's text.
func Segmented[T comparable](label func() string, value *ui.Signal[T], options []T, name func(T) string) ui.Element {
	return segmented(label, value.Get, value.Set, options, name, false)
}

// Switch is a setting that is on or off. The visual spec (3.12) has no toggle:
// it is a Segmented of two, on first, named by onText and offText. onChange
// gets the new value, and is not called for the one it already has.
func Switch(label func() string, on func() bool, onText, offText func() string, onChange func(bool)) ui.Element {
	return switchOf(label, on, onText, offText, onChange, false)
}

// SkinSwitch is a Switch on a game's panel: without the mouse's feedback.
func SkinSwitch(label func() string, on func() bool, onText, offText func() string, onChange func(bool)) ui.Element {
	return switchOf(label, on, onText, offText, onChange, true)
}

func switchOf(label func() string, on func() bool, onText, offText func() string, onChange func(bool), still bool) ui.Element {
	set := func(v bool) {
		if v != ui.Untrack(on) {
			onChange(v)
		}
	}
	return segmented(label, on, set, []bool{true, false}, func(v bool) string {
		if v {
			return onText()
		}
		return offText()
	}, still).Style(s.Width(theme.SwitchWidth))
}

func segmented[T comparable](label func() string, value func() T, set func(T), options []T, name func(T) string, still bool) ui.Element {
	return ui.Row().Role(ui.RoleRadioGroup).Label(label).Style(s.Height(theme.SegmentedHeight), s.Padding(theme.SegmentedInset), s.Gap(2*theme.SegmentedInset),
		s.Radius(theme.RadiusMd), s.Background(theme.SurfaceSoft)).Children(func() {
		for _, o := range options {
			chosen := func() bool { return value() == o }
			text := func() string { return name(o) }
			item := Pressable(func() { set(o) })
			if !still {
				item.Style(Hand).Children(func() {
					OptionWash(func() s.Color {
						if chosen() {
							return theme.HoverOptionWashOnInk
						}
						return theme.HoverOptionWash
					}, s.Radius(theme.RadiusMd-theme.SegmentedInset))
				})
			}
			item.Role(ui.RoleRadio).Checked(chosen).Label(text).
				Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center),
					s.Radius(theme.RadiusMd-theme.SegmentedInset), s.Dynamic(func() s.Attr {
						if chosen() {
							return s.Of(s.Background(theme.Ink), s.TextColor(theme.Paper), s.FontWeight(s.Semibold))
						}
						return s.TextColor(theme.InkMuted)
					})).Children(func() {
				ui.Text(text).Style(s.FontSize(theme.Text14.Size), s.FixedLineHeight(theme.Text14.LineHeight), s.SingleLine(true))
			})
		}
	})
}
