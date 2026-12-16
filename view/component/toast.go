package component

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

const toastHeight = 36

var toastLook = s.Of(
	s.MinHeight(toastHeight), s.MaxWidth(280), s.Justify(s.Center),
	s.PaddingX(theme.Space16), s.PaddingY((toastHeight-theme.Text14.LineHeight)/2),
	s.Radius(theme.RadiusSm), s.Background(theme.Toast),
	ui.Animate(&ui.Transition{Opacity: true, Animation: ui.Animation{Duration: 200 * time.Millisecond}}),
	s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)),
)

// Toasts is where toasts show, in the middle of the window, and how they
// look. The window's view calls it once, before the first ShowToast.
func Toasts() {
	ui.ToastViewportBase(func(v ui.Element) {
		v.Style(s.Margin(s.AutoMargin))
	}, func(t ui.ToastParts) {
		t.Root.Style(toastLook).Children(func() {
			ui.Text(t.Title).Style(textStyle(theme.Text14), s.TextColor(theme.Paper), s.LetterSpacing(1), s.TextAlign(s.Center))
		})
	})
}

// ShowToast shows text for 2 seconds in the window c, in place of the toast
// showing.
func ShowToast(c *ui.Context, text string) {
	c.AddToast(ui.Toast{ID: "toast", Title: text, Timeout: 2 * time.Second})
}
