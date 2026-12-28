package page

import (
	"regexp"
	"slices"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/assets"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// Bindings is the page of the account's log-in methods (P06). It only shows
// them: binding and unbinding are not decided. A bound phone shows as the
// server masked it; the number itself never reaches the client.
func Bindings(e Env) {
	method := func(icon *ui.SVG, picture ui.ImageSource, label func() string, code string) {
		component.ListRow(component.Row{Icon: icon, Picture: picture, Round: true, Label: label, Value: func() string {
			if slices.Contains(e.me().Bindings, code) {
				return locales.Bound()
			}
			return locales.NotBound()
		}}, nil)
	}
	component.Header(locales.PageBindings, e.Router.Back, nil)
	scroll(func() {
		hillsAfter(true)(ui.Column().Style(s.Padding(theme.Space24, theme.Space20)).Children(func() {
			ui.Show(func() bool { return e.Account.Get().WeChat }, func() { method(nil, wechatSymbol(), locales.MethodWeChat, protocol.MethodWeChat) })
			ui.Show(func() bool { return e.Account.Get().QQ }, func() { method(nil, qqSymbol(), locales.MethodQQ, protocol.MethodQQ) })
			component.ListRow(component.Row{Icon: phoneIcon, Round: true, Label: locales.MethodPhone, Value: func() string { return phoneValue(e.me()) }}, nil)
		}))
	})
}

// maskedPhone is a phone as the server masks it: 138****5678 of mainland
// China, +65 ****5678 of Singapore.
var maskedPhone = regexp.MustCompile(`^(1[0-9]{2}|\+65 )\*{4}[0-9]{4}$`)

// phoneValue is what the phone's row shows of an account: that none is bound,
// whatever number an older reply left; the masked number of a bound one; or
// only that it is bound, where the server sent none or anything else, a whole
// number above all, which must not show.
func phoneValue(me protocol.Me) string {
	switch {
	case !slices.Contains(me.Bindings, protocol.MethodPhone):
		return locales.NotBound()
	case maskedPhone.MatchString(me.MaskedPhone):
		return me.MaskedPhone
	}
	return locales.Bound()
}

var (
	// Decoded when an account bound to them is shown, not as the app starts.
	wechatSymbol = sync.OnceValue(func() *ui.Bitmap { return bitmap(assets.WeChatSymbol) })
	qqSymbol     = sync.OnceValue(func() *ui.Bitmap { return bitmap(assets.QQSymbol) })
	phoneIcon    = icon("M7.5 2h7a2.5 2.5 0 0 1 2.5 2.5v13a2.5 2.5 0 0 1-2.5 2.5h-7A2.5 2.5 0 0 1 5 17.5v-13A2.5 2.5 0 0 1 7.5 2z M9 17h4")
)
