package page

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// accountMenu is the menu that opens below anchor, the avatar of the home page
// (product doc P04), with the question that 退出登录 asks first.
func accountMenu(e Env, anchor ui.Element, open *ui.Signal[bool]) {
	asking := ui.NewSignal(false)
	component.ConfirmDialog(asking, component.Confirm{
		Title: locales.LogOutTitle, Text: locales.LogOutText,
		Cancel: locales.Cancel, Confirm: locales.LogOut, Danger: true,
		OnConfirm: e.Core.Logout, // the core then sends the UI on
	})
	// choose closes the menu and goes on; a menu fading out takes no second press.
	choose := func(then func()) func() {
		return func() {
			if open.Peek() {
				open.Set(false)
				then()
			}
		}
	}
	to := func(p core.Page) func() { return choose(func() { e.Open(p, "") }) }

	component.Menu(anchor, open, locales.Account, func() {
		signedIn := ui.Untrack(e.signedIn) // it changes only with a log-in, which leaves this page
		ui.Row().Style(s.PaddingY(theme.Space12), s.Align(s.Center), s.Gap(theme.Space12)).Children(func() {
			accountAvatar(e)
			ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
				text(func() string { return e.me().Name }, theme.Text16, theme.Ink).Style(s.SingleLine(true))
				if signedIn {
					text(func() string { return userNumber(e) }, theme.Text12, theme.InkMuted)
				} else {
					text(locales.LocalNote, theme.Text12, theme.InkMuted)
				}
			})
		})
		if !signedIn {
			component.ListRow(component.Row{Icon: userIcon, Label: locales.LogInOrSignUp, Arrow: true}, to(core.PageLogin))
			component.ListRow(component.Row{Icon: penIcon, Label: locales.AvatarAndNickname, Arrow: true}, to(core.PageProfile))
			component.ListRow(component.Row{Icon: gearIcon, Label: locales.PageSettings, Arrow: true}, to(core.PageSettings))
			return
		}
		component.ListRow(component.Row{Icon: userIcon, Label: locales.PageProfile, Arrow: true}, to(core.PageProfile))
		component.ListRow(component.Row{Icon: shieldIcon, Label: locales.PageBindings, Arrow: true}, to(core.PageBindings))
		component.ListRow(component.Row{Icon: gearIcon, Label: locales.PageSettings, Arrow: true}, to(core.PageSettings))
		component.ListRow(component.Row{Icon: logOutIcon, Label: locales.LogOut, Danger: true}, choose(func() { asking.Set(true) }))
	})
}

var (
	userIcon   = icon("M11 11a4 4 0 1 0 0-8a4 4 0 0 0 0 8M3 20q0-7 8-7t8 7")
	shieldIcon = icon("M11 2l8 3v6q0 6-8 9-8-3-8-9V5z M7.5 11l2.5 2.5 4.5-4.5")
	gearIcon   = icon("M11 8a3 3 0 1 0 .01 0M11 2v3M11 17v3M2 11h3M17 11h3M4.6 4.6l2.1 2.1M15.3 15.3l2.1 2.1M4.6 17.4l2.1-2.1M15.3 6.7l2.1-2.1")
	penIcon    = icon("M4 18l1-4L15 4l3 3L8 17zM13 6l3 3")
	logOutIcon = icon("M13 3H5v16h8M10 11h10M16 7l4 4-4 4")
)

// userNumber is the line of the account's user number, as 「编号 XJ K7M 3PQ9」
// (product doc 用户编号), "" for an account that has none.
func userNumber(e Env) string {
	n := e.me().Number
	if len(n) != 7 {
		return ""
	}
	return locales.UserNumber("XJ " + n[:3] + " " + n[3:])
}
