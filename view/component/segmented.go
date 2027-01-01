package component

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// Segmented is a choice of one of a few options side by side (分段选择), as
// wide as its parent. name gives an option's text.
func Segmented[T comparable](label func() string, value *ui.Signal[T], options []T, name func(T) string) ui.Element {
	return segmented(plainSegments, label, value.Get, value.Set, options, name)
}

// FormSegmented is a Segmented in a card of settings (Design System, RoomForm):
// the option chosen is dark green, the others in ink.
func FormSegmented[T comparable](label func() string, value *ui.Signal[T], options []T, name func(T) string) ui.Element {
	return segmented(formSegments, label, value.Get, value.Set, options, name)
}

// segments is the look of a Segmented.
type segments struct {
	track, on, ink  s.Color
	radius, inset   float32
	weight, onHeavy s.Attr
}

var (
	plainSegments = segments{theme.SurfaceSoft, theme.Ink, theme.InkMuted, theme.RadiusMd, theme.SegmentedInset, s.Of(), s.FontWeight(s.Semibold)}
	formSegments  = segments{theme.RoomSegTrack, theme.RoomSegOn, theme.Ink, 7, 3, s.FontWeight(s.Medium), s.FontWeight(s.Medium)}
)

// Switch is a setting that is on or off. The visual spec (3.12) has no toggle:
// it is a Segmented of two, on first, named by onText and offText. onChange
// gets the new value, and is not called for the one it already has.
func Switch(label func() string, on func() bool, onText, offText func() string, onChange func(bool)) ui.Element {
	set := func(v bool) {
		if v != ui.Untrack(on) {
			onChange(v)
		}
	}
	return segmented(plainSegments, label, on, set, []bool{true, false}, func(v bool) string {
		if v {
			return onText()
		}
		return offText()
	}).Style(s.Width(theme.SwitchWidth))
}

func segmented[T comparable](look segments, label func() string, value func() T, set func(T), options []T, name func(T) string) ui.Element {
	return ui.Row().Role(ui.RoleRadioGroup).Label(label).Style(s.Height(theme.SegmentedHeight), s.Padding(look.inset), s.Gap(2*theme.SegmentedInset),
		s.Radius(look.radius), s.Background(look.track)).Children(func() {
		for _, o := range options {
			chosen := func() bool { return value() == o }
			text := func() string { return name(o) }
			item := Key(func() { set(o) }).Children(func() {
				OptionWash(func() s.Color {
					if chosen() {
						return theme.HoverOptionWashOnInk
					}
					return theme.HoverOptionWash
				}, s.Radius(look.radius-2))
			})
			item.Role(ui.RoleRadio).Checked(chosen).Label(text).
				Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center),
					s.Radius(look.radius-2), look.weight, s.Dynamic(func() s.Attr {
						if chosen() {
							return s.Of(s.Background(look.on), s.TextColor(theme.Paper), look.onHeavy)
						}
						return s.TextColor(look.ink)
					})).Children(func() {
				ui.Text(text).Style(s.FontSize(theme.Text14.Size), s.FixedLineHeight(theme.Text14.LineHeight), s.SingleLine(true))
			})
		}
	})
}
