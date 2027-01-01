package view

import (
	"runtime"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/camera"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
)

// keepAwake keeps the screen on until release. Tests replace it.
var keepAwake = func() (release func()) { return mygo.Power.KeepAwake(locales.PageWifiRoom(), true) }

// networkSettings is page.Env.NetworkSettings: iOS opens the app's own page of
// Settings, macOS the list of Local Network; Android asks no such permission, and
// Windows and Linux do not look for rooms nearby. Tests replace it.
//
// The system's own name for the page on iOS is "app-settings:" with nothing
// after it, which MyGo does not open since beta.20: it wants something after
// the colon.
var networkSettings = settingsPages[runtime.GOOS]

var settingsPages = map[string]string{
	"ios":    "app-settings://",
	"darwin": "x-apple.systempreferences:com.apple.preference.security?Privacy_LocalNetwork",
}

// scan is page.Env.Scan. Tests replace it.
var scan = func(onCode func(string)) (ui.NativeWebView, func(), error) {
	cam, err := camera.New(mygo.Windows()[0], camera.Options{OnCode: func(c camera.Code) { onCode(c.Text) }})
	if err != nil {
		return nil, nil, err
	}
	return cam, cam.Destroy, nil
}

// wifi follows Wi-Fi play. The screen stays on meanwhile: a phone that locks itself
// loses the connection, and the host's takes the game with it. What ended or
// prevented it is told here, but for joining, whose page tells it, and a game under
// way, which ends as void.
func (a *App) wifi(now, was core.Wifi) {
	if on := now.Active && (!now.Joining || now.Waiting); on && a.awake == nil {
		a.awake = keepAwake()
	} else if !on && a.awake != nil {
		a.awake()
		a.awake = nil
	}
	if now.Failed == "" || was.Joining {
		return
	}
	if o := a.Online.Peek(); o.Active && o.Result.Reason == protocol.ReasonVoid {
		return
	}
	text := locales.WifiHostFailed
	if was.Active {
		text = locales.WifiLost
	}
	component.ShowToast(a.window, text())
}
