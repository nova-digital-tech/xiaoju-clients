package page

import (
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
)

// Update shows the server's word on this client's version over every page (API doc §3.7):
// below the minimum, with an account a dialog that only offers 去升级 and cannot be closed;
// without one outdated, which can be closed, as what works on this device still does, and
// which opens again at a log-in (put runs when it is closed). With a newer version to
// download it asks once per start, and the user may put that off.
func Update(c *ui.Context, v func() core.AppVersion, signedIn func() bool, outdated *ui.Signal[bool], put func()) {
	required, available := ui.NewSignal(false), ui.NewSignal(false)
	asked := false
	type state struct {
		core.AppVersion
		signedIn bool
	}
	ui.Watch(func() state { return state{v(), signedIn()} }, func(v, was state) {
		required.Set(v.TooOld && v.signedIn)
		switch {
		case v.TooOld:
			available.Set(false)
			outdated.Set(!v.signedIn && (outdated.Peek() || !was.TooOld))
		case v.Latest != "" && v.DownloadURL != "" && !asked:
			asked = true
			available.Set(true)
		}
	})
	download := func() {
		if u := ui.Untrack(v).DownloadURL; u != "" {
			c.OpenURL(u)
		}
	}
	component.ConfirmDialog(required, component.Confirm{
		Title: locales.UpdateRequired, Text: locales.UpdateRequiredText, Confirm: locales.UpdateNow,
		Disabled: func() bool { return v().DownloadURL == "" }, OnConfirm: download,
	})
	component.ConfirmDialog(outdated, component.Confirm{
		Title: locales.UpdateRequired, Text: locales.UpdateLocalText, Cancel: locales.UpdateLater, Confirm: locales.UpdateNow,
		Disabled: func() bool { return v().DownloadURL == "" }, OnCancel: put, OnConfirm: download,
	})
	component.ConfirmDialog(available, component.Confirm{
		Title: locales.UpdateAvailable, Text: func() string { return locales.UpdateAvailableText(v().Latest) },
		Cancel: locales.UpdateLater, Confirm: locales.UpdateNow, OnConfirm: download,
	})
}
