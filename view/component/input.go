package component

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// inputLook is the look of a text input. A border takes room inside the box,
// so the padding gives way to the thicker one and the text stays in place.
var inputLook = s.Of(
	s.Height(44), s.Radius(theme.RadiusMd), s.Overflow(s.Clip), s.Background(theme.Paper),
	TextStyle(theme.Text14), s.TextColor(theme.Ink), s.PlaceholderColor(theme.InkMuted), s.CaretColor(theme.Ink),
	inputBorder(1, theme.Line),
	s.Focused(inputBorder(2, theme.Ink)),
	s.Disabled(s.Background(theme.SurfaceSoft), s.TextColor(theme.BtnSecondaryDisabledText), s.PlaceholderColor(theme.BtnSecondaryDisabledText)),
	s.Invalid(inputBorder(2, theme.Danger)),
)

// inputOver is the gold edge of an input under the mouse.
var inputOver = s.Hover(s.BorderColor(theme.HoverEdge))

// StillInput leaves the mouse's edge out of a TextInput on a game's panel.
var StillInput = s.Of(s.Hover(s.BorderColor(theme.Line)), s.Focused(s.BorderColor(theme.Ink)), s.Invalid(s.BorderColor(theme.Danger)))

func inputBorder(width float32, c s.Color) s.Attr {
	return s.Of(s.BorderWidth(width), s.BorderColor(c), s.PaddingX(theme.Space12-width))
}

// TextInput is a one-line input editing value, as wide as its parent. While
// err, which may be nil, gives a text, the input shows as wrong with that text
// below it. onSubmit, when
// not nil, runs on Enter. The keyboard, the greatest length, Disabled and the
// like are set on the element it returns.
func TextInput[P ui.StringValue](value *ui.Signal[string], placeholder P, err func() string, onSubmit func()) *ui.TextInputElement {
	var in *ui.TextInputElement
	ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space4)).Children(func() {
		in = ui.TextInputBase(value).Placeholder(placeholder)
		// A window that is not the active one shows no hover, as Feedback has it.
		active := ui.Current().WindowActive()
		in.Style(inputLook, s.Dynamic(func() s.Attr {
			if active.Get() {
				return inputOver
			}
			return s.Of()
		})).DimDisabled(false).FocusRing(false)
		if onSubmit != nil {
			in.OnSubmit(onSubmit)
			in.OnKey(onePress)
		}
		if err != nil {
			in.Error(err)
			// Assistive technology has the text from the input already.
			ui.Text(err).AccessHidden(true).Hidden(func() bool { return err() == "" }).
				Style(TextStyle(theme.Text12), s.FontWeight(s.Bold), s.TextColor(theme.Danger))
		}
	})
	return in
}
