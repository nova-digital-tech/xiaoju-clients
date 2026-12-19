package page

import (
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
)

// Update shows the server's word on this client's version over every page (API doc §3.7):
// below the minimum, a dialog that only offers 去升级 and cannot be closed; with a newer
// version to download, a question once per start, which the user may put off.
func Update(c *ui.Context, v func() core.AppVersion) {
	required, available := ui.NewSignal(false), ui.NewSignal(false)
	asked := false
	ui.Watch(v, func(v, _ core.AppVersion) {
		switch {
		case v.TooOld:
			available.Set(false)
			required.Set(true)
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
	component.ConfirmDialog(available, component.Confirm{
		Title: locales.UpdateAvailable, Text: func() string { return locales.UpdateAvailableText(v().Latest) },
		Cancel: locales.UpdateLater, Confirm: locales.UpdateNow, OnConfirm: download,
	})
}
