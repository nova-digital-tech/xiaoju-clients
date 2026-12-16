package component

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

const (
	segmentedHeight = 36
	segmentInset    = 2
)

// Segmented is a choice of one of a few options side by side (分段选择), as
// wide as its parent. name gives an option's text.
func Segmented[T comparable](label func() string, value *ui.Signal[T], options []T, name func(T) string) ui.Element {
	return ui.Row().Role(ui.RoleRadioGroup).Label(label).Style(s.Height(segmentedHeight), s.Padding(segmentInset), s.Gap(2*segmentInset),
		s.Radius(theme.RadiusMd), s.Background(theme.SurfaceSoft)).Children(func() {
		for _, o := range options {
			chosen := func() bool { return value.Get() == o }
			text := func() string { return name(o) }
			Pressable(func() { value.Set(o) }).Role(ui.RoleRadio).Checked(chosen).Label(text).
				Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center),
					s.Radius(theme.RadiusMd-segmentInset), s.Dynamic(func() s.Attr {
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
