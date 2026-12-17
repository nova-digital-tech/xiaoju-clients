package page

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// Bindings is the page of the account's log-in methods (P06). It only shows
// them: the server gives the methods, never the phone number, and binding and
// unbinding are not decided.
func Bindings(e Env) {
	method := func(icon *ui.SVG, label func() string, code string) {
		component.ListRow(component.Row{Icon: icon, Label: label, Value: func() string {
			if slices.Contains(e.me().Bindings, code) {
				return locales.Bound()
			}
			return locales.NotBound()
		}}, nil)
	}
	component.Header(locales.PageBindings, e.Router.Back, nil)
	scroll(func() {
		ui.Column().Style(s.Padding(theme.Space24, theme.Space20)).Children(func() {
			ui.Show(func() bool { return e.Account.Get().WeChat }, func() { method(wechatIcon, locales.MethodWeChat, protocol.MethodWeChat) })
			ui.Show(func() bool { return e.Account.Get().QQ }, func() { method(qqIcon, locales.MethodQQ, protocol.MethodQQ) })
			method(phoneIcon, locales.MethodPhone, protocol.MethodPhone)
		})
	})
}

var (
	wechatIcon = icon("M8 3a6.5 5.2 0 1 0 2.6 10L14 15l-.8-3.2A6.5 5.2 0 0 0 8 3 M15 9a5.5 4.4 0 1 1-2 8.3L10 19l.7-2.6")
	qqIcon     = icon("M11 3a7 7 0 1 0 .01 0M14 15l4 4")
	phoneIcon  = icon("M6 2h10v18H6z M10 17h2")
)
