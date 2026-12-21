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

func inputBorder(width float32, c s.Color) s.Attr {
	return s.Of(s.BorderWidth(width), s.BorderColor(c), s.PaddingX(theme.Space12-width))
}

// TextArea is an input of several lines editing value, as wide as its parent
// and lines lines high. Enter runs onSubmit; Shift+Enter starts a line.
func TextArea[P ui.StringValue](value *ui.Signal[string], placeholder P, lines int, onSubmit func()) *ui.TextAreaElement {
	in := ui.TextAreaBase(value).Placeholder(placeholder).Lines(lines, lines)
	in.Style(inputLook, s.Height(s.Auto), s.PaddingY(theme.Space8), s.Width(s.Fill)).DimDisabled(false).FocusRing(false)
	in.OnKey(func(k ui.KeyEvent) bool {
		if k.Key != ui.KeyEnter || k.Mods&ui.Shift != 0 {
			return false
		}
		if !k.Repeat && !in.Composing() { // Enter also ends a word being composed
			onSubmit()
		}
		return !in.Composing()
	})
	return in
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
		in.Style(inputLook).DimDisabled(false).FocusRing(false)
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
