package page

import (
	"strings"

	qr "github.com/piglig/go-qr/v2"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/lan"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// The pages of Wi-Fi play (product doc §4.5) that online play does not have.
// They are a first, plain version: their look is still to be designed.

// ways is the choice between playing online and over Wi-Fi, as two cards. goOnline
// decides on the first, which needs an account.
func ways(wifi *ui.Signal[bool], goOnline func()) {
	card := func(near bool, title, note func() string, onClick func()) {
		on := func() bool { return wifi.Get() == near }
		ink := func(off s.Color) s.Attr {
			return s.Dynamic(func() s.Attr {
				if on() {
					return s.TextColor(theme.Paper)
				}
				return s.TextColor(off)
			})
		}
		component.Pressable(onClick).Role(ui.RoleRadio).Checked(on).Label(title).Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
			ui.Column().Style(component.Sink, s.Grow(1), s.Padding(theme.Space12), s.Gap(theme.Space4), s.Align(s.Center), s.Radius(theme.RadiusMd),
				s.BorderWidth(theme.RuleWidth), s.Shadow(theme.ShadowCard), s.Dynamic(func() s.Attr {
					if on() {
						return s.Of(s.Background(theme.Ink), s.BorderColor(theme.Ink))
					}
					return s.Of(s.Background(theme.Paper), s.BorderColor(theme.LineCard))
				})).Children(func() {
				text(title, theme.Text16, theme.Ink).Style(s.FontWeight(s.Semibold), s.SingleLine(true), ink(theme.Ink))
				text(note, theme.Text12, theme.InkMuted).Style(s.SingleLine(true), ink(theme.InkMuted))
			})
		})
	}
	ui.Row().Role(ui.RoleRadioGroup).Label(locales.WayLabel).Style(s.Gap(theme.Space12), s.MarginBottom(theme.Space16)).Children(func() {
		card(false, locales.WayOnline, locales.WayOnlineNote, goOnline)
		card(true, func() string { return "Wi-Fi" }, locales.WayWifiNote, func() { wifi.Set(true) })
	})
}

// JoinWifi joins a friend's Wi-Fi room (P15): a phone scans the QR code of the
// host's 邀请, or the address is typed, which is all a computer offers. While the
// host is looked for the page says so, and leaving it stops that.
func JoinWifi(e Env) {
	c := ui.Current()
	scanning := ui.NewSignal(e.Phone())
	failed := ui.NewSignal("") // why the last try did not work, in place of the camera or at the input
	version := ui.NewSignal(false)
	address := ui.NewSignal("")
	joining := func() bool { return e.Wifi.Get().Joining }
	asked := false // a try is under way: how it ends is for this page
	try := func(text, none string) {
		if asked && e.Wifi.Peek().Joining {
			return
		}
		addrs := lan.Addrs(text)
		if len(addrs) == 0 {
			failed.Set(none)
			return
		}
		failed.Set("")
		asked = true
		e.Core.JoinWifi(addrs)
	}
	ui.WatchFunc(e.Wifi.Get, func(now, _ core.Wifi) {
		if !asked || now.Active {
			return
		}
		asked = false
		switch now.Failed {
		case "": // the user gave up
		case protocol.CodeUnsupportedVersion:
			failed.Set(locales.WifiVersionTitle())
			version.Set(true)
		case protocol.CodeRoomFull:
			failed.Set(locales.CodeRoomFull())
		default:
			failed.Set(locales.WifiNotFound())
		}
	}, nil)
	ui.OnCleanup(e.Core.CancelJoinWifi) // does nothing once in the room

	component.ConfirmDialog(version, component.Confirm{Title: locales.WifiVersionTitle, Text: locales.WifiVersionText,
		Confirm: locales.GotIt, OnConfirm: func() { version.Set(false) }})
	component.Header(locales.JoinRoom, e.Router.Back, nil)
	ui.Show(joining, func() {
		blank(func() {
			text(locales.JoiningWifi, theme.Text14, theme.InkMuted).Style(s.TextAlign(s.Center))
			component.SecondaryButton(component.Normal, locales.Cancel, e.Core.CancelJoinWifi).Style(s.MarginTop(theme.Space16))
		})
	}, func() {
		scroll(func() {
			ui.Column().Style(s.Grow(1), s.Padding(theme.Space16, theme.Space20), s.Gap(theme.Space16)).Children(func() {
				if e.Phone() {
					component.Segmented(locales.JoinBy, scanning, []bool{true, false}, func(scan bool) string {
						if scan {
							return locales.ScanCode()
						}
						return locales.TypeAddress()
					})
					ui.Watch(scanning.Get, func(_, _ bool) { failed.Set("") })
				}
				ui.Show(scanning.Get, func() {
					ui.Show(func() bool { return failed.Get() == "" }, func() {
						camera(e, func(text string) { c.Post(func() { try(text, locales.ScanOther()) }) })
					}, func() {
						// The camera is off meanwhile: the code still before it would be read again at once.
						blank(func() {
							text(failed.Get, theme.Text14, theme.Danger).Style(s.TextAlign(s.Center))
							component.PrimaryButton(component.Normal, locales.ScanAgain, func() { failed.Set("") }).Style(s.MarginTop(theme.Space16))
						})
					})
				}, func() {
					submit := func() { try(address.Peek(), locales.RoomAddressWrong()) }
					text(locales.RoomAddressNote, theme.Text14, theme.InkMuted)
					in := component.TextInput(address, locales.RoomAddressPlaceholder, failed.Get, submit)
					in.Label(locales.RoomAddress)
					in.Keyboard(ui.KeyboardURL).OnChange(func() { failed.Set("") })
					component.PrimaryButton(component.Normal, locales.Join, submit).KeepFocus()
				})
			})
		})
	})
}

// camera is the picture of the phone's camera, which reads the QR codes in it.
func camera(e Env, onCode func(text string)) {
	view, stop, err := e.Scan(onCode)
	if err == nil {
		ui.OnCleanup(stop)
		ui.Box().Label(locales.ScanCode).Style(s.Grow(1), s.MinHeight(theme.ScanHeight), s.Align(s.Stretch)).Children(func() {
			ui.WebView(view).Style(s.Width(s.Fill), s.Height(s.Fill))
		})
		text(locales.ScanHint, theme.Text14, theme.Ink).Style(s.TextAlign(s.Center))
	}
	// The system does not tell of a refusal, so this shows all the time.
	text(locales.ScanNoPicture, theme.Text12, theme.InkMuted).Style(s.TextAlign(s.Center))
}

// wifiPlaque says how a Wi-Fi room stands, in the place of the room number; while
// the host waits for a friend it has 邀请.
func wifiPlaque(host, joined func() bool, onInvite func()) {
	of := func(open, full, guest func() string) func() string {
		return func() string {
			switch {
			case !host():
				return guest()
			case joined():
				return full()
			}
			return open()
		}
	}
	ui.Row().Style(plaqueLook, s.Gap(theme.Space12)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(theme.Space4)).Children(func() {
			text(of(locales.WifiRoomOpen, locales.WifiFriendIn, locales.WifiYouIn), theme.Title18, theme.Ink)
			text(of(locales.WifiRoomOpenNote, locales.WifiFriendInNote, locales.WifiYouInNote), theme.Text12, theme.InkMuted)
		})
		ui.Show(func() bool { return host() && !joined() }, func() {
			component.SecondaryButton(component.Small, locales.Invite, onInvite)
		})
	})
}

// inviteSheet shows the host's address, as a QR code and to be typed. Without one
// the device is in no local network.
func inviteSheet(e Env, open *ui.Signal[bool]) {
	c := ui.Current()
	invite := ui.NewMemo(func() string { return lan.Invite(e.Wifi.Get().Addrs) })
	some := func() bool { return invite.Get() != "" }
	picture := ui.NewMemo(func() *ui.Bitmap {
		// Black on white, with the margin the standard asks for: a camera must read it.
		code, err := qr.Encode(invite.Get(), qr.WithECC(qr.ECCMedium))
		if err != nil {
			return nil // too long, which a few addresses never are
		}
		png, err := code.PNG(qr.WithScale(theme.QRModule))
		if err != nil {
			return nil
		}
		return bitmap(png)
	})
	component.Sheet(open, locales.InviteFriend, func() {
		ui.Column().Style(s.PaddingTop(theme.Space16), s.Align(s.Center), s.Gap(theme.Space12)).Children(func() {
			ui.Show(some, func() {
				ui.Image(func() ui.ImageSource { return picture.Get() }).Label(locales.InviteCode).Style(s.Size(s.Px(theme.QRSize), s.Px(theme.QRSize)))
				text(locales.InviteHint, theme.Text12, theme.InkMuted).Style(s.TextAlign(s.Center))
				text(func() string { return strings.ReplaceAll(invite.Get(), ",", "\n") }, theme.Text16, theme.Ink).Style(s.FontWeight(s.Semibold), s.TextAlign(s.Center))
			}, func() {
				text(locales.NoWifi, theme.Text16, theme.Ink).Style(s.FontWeight(s.Semibold))
				text(locales.NoWifiText, theme.Text14, theme.InkMuted).Style(s.TextAlign(s.Center))
			})
		})
	}, func() {
		ui.Show(some, func() {
			component.SecondaryButton(component.Normal, locales.CopyAddress, func() {
				c.WriteClipboard(ui.Untrack(invite.Get))
				component.ShowToast(c, locales.AddressCopied())
			}).Style(s.MarginTop(theme.Space16), s.Width(s.Fill))
		})
	})
}
