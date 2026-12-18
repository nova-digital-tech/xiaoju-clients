package component

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// nextIcon is the icon 「进入」 of the visual draft.
var nextIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 22 22" fill="none" stroke="currentColor" stroke-width="1.55" stroke-linecap="round" stroke-linejoin="round"><path d="M8 5l6 6-6 6"/></svg>`))

// checkIcon marks the option chosen in a list, as the visual draft's language list does.
var checkIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 22 22" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M4 11l5 5 9-10"/></svg>`))

// Row is what a ListRow shows.
type Row struct {
	Icon *ui.SVG // nil for none
	// Picture stands in place of Icon, shown as it is: never coloured.
	Picture ui.ImageSource
	// Round puts the icon or the picture on a light round base, as the
	// log-in methods have it (visual spec 3.6).
	Round bool
	Label func() string
	Value func() string // the note at the right; nil for none
	Arrow bool
	// Danger gives the label the colour of what cannot be undone.
	Danger bool
	// Checked, when set, makes the line one option of a list to choose from,
	// with a check mark at the right while it is chosen.
	Checked func() bool
}

// ListRow is a line of a list (列表行), as wide as its parent, with a thin line
// below it. A nil onClick makes a line that only shows something. Disabled is
// set on the element it returns.
func ListRow(r Row, onClick func()) ui.Element {
	ink := theme.Ink
	if r.Danger {
		ink = theme.Danger
	}
	off := s.Disabled(s.TextColor(theme.BtnSecondaryDisabledText))
	line := ui.Box()
	if onClick != nil {
		line = Pressable(onClick)
	}
	if r.Checked != nil {
		line.Role(ui.RoleRadio).Checked(r.Checked).Label(r.Label)
	}
	return line.Style(s.Width(s.Fill), s.Height(theme.RowHeight), s.NoShrink(true)).Children(func() {
		ui.Row().Style(Sink, s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Gap(theme.Space12)).Children(func() {
			mark := func() {
				size := s.Size(s.Px(theme.RowIcon), s.Px(theme.RowIcon))
				switch {
				case r.Picture != nil:
					ui.Image(func() ui.ImageSource { return r.Picture }).AccessHidden(true).Style(size, s.NoShrink(true))
				case r.Icon != nil:
					ui.Icon(r.Icon).Style(size, s.NoShrink(true), s.TextColor(theme.Ink), off)
				}
			}
			if r.Round {
				ui.Row().Style(s.Size(s.Px(theme.RowBase), s.Px(theme.RowBase)), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
					s.Radius(theme.RadiusFull), s.BorderWidth(1), s.BorderColor(theme.Line), s.Background(theme.Paper)).Children(mark)
			} else {
				mark()
			}
			ui.Text(r.Label).Style(TextStyle(theme.Text16), s.MinWidth(0), s.SingleLine(true), s.TextColor(ink), off)
			// The label keeps its room; a long value is cut.
			if r.Value != nil {
				ui.Text(r.Value).Style(TextStyle(theme.Text14), s.Grow(1), s.Basis(0), s.MinWidth(0), s.SingleLine(true),
					s.TextAlign(s.End), s.TextColor(theme.InkMuted), off)
			} else {
				ui.Box().Style(s.Grow(1))
			}
			if r.Checked != nil {
				ui.Show(r.Checked, func() {
					ui.Icon(checkIcon).Style(s.Size(s.Px(theme.RowIcon), s.Px(theme.RowIcon)), s.NoShrink(true), s.TextColor(theme.Ink), off)
				})
			}
			if r.Arrow {
				ui.Icon(nextIcon).Style(s.Size(s.Px(theme.RowArrow), s.Px(theme.RowArrow)), s.NoShrink(true), s.TextColor(theme.Ink), off)
			}
		})
		ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(0), s.Height(theme.RowLine), s.Background(theme.Line))
	})
}
