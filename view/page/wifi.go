package page

import (
	"fmt"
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

// byAddress is how a room not listed is joined on this device.
func byAddress(e Env) func() string {
	if e.Phone() {
		return locales.JoinWifiNote
	}
	return locales.TypeAddress
}

// door is the way into a room: its addresses, and what is known of it before.
type door struct {
	addrs    []string
	password string
	locked   bool // asks for a password
	wait     bool // the host is away: try until it is back
}

// passwordInput is the input of a room's password.
func passwordInput(value *ui.Signal[string], hint, err func() string, onSubmit func()) *ui.TextInputElement {
	in := component.TextInput(value, hint, err, onSubmit)
	in.Keyboard(ui.KeyboardNumber)
	return in
}

// joinWifi is the joining of a Wi-Fi room from the page around it, which shows
// content, or that the host is looked for. try joins a room, and asks for the password
// when the room does; failed is why the last try did not work. Leaving the page gives up.
func joinWifi(e Env, content func(try func(door), failed *ui.Signal[string])) {
	failed := ui.NewSignal("")
	version := ui.NewSignal(false)
	asked := ui.NewSignal(false) // a try is under way: how it ends is for this page
	var last door
	password, wrong := ui.NewSignal(""), ui.NewSignal("") // wrong: why the password did not do
	asking := ui.NewSignal(false)
	ask := func(why string) {
		password.Set("")
		wrong.Set(why)
		asking.Set(true)
	}
	try := func(d door) {
		if asked.Peek() {
			return
		}
		failed.Set("")
		last = d
		if d.locked && d.password == "" {
			ask("")
			return
		}
		asked.Set(true)
		e.Core.JoinWifi(d.addrs, d.password, d.wait)
	}
	enter := func() {
		if !asking.Peek() {
			return
		}
		if len(password.Peek()) != lan.PasswordLen {
			wrong.Set(locales.WifiPasswordShort())
			return
		}
		asking.Set(false)
		last.password = password.Peek()
		try(last)
	}
	component.Sheet(asking, locales.EnterPassword, func() {
		ui.Column().Style(s.PaddingTop(theme.Space20)).Children(func() {
			passwordInput(password, locales.EnterPasswordHint, wrong.Get, enter).Label(locales.WifiPassword).OnChange(func() {
				wrong.Set("")
				password.Set(digits(password.Peek(), lan.PasswordLen))
			})
		})
	}, func() {
		component.PrimaryButton(component.Normal, locales.Join, enter).KeepFocus().Style(s.MarginTop(theme.Space20))
	})
	ui.WatchFunc(e.Wifi.Get, func(now, _ core.Wifi) {
		if !asked.Peek() || now.Active {
			return
		}
		asked.Set(false)
		switch now.Failed {
		case "": // the user gave up
		case protocol.CodeUnsupportedVersion:
			failed.Set(locales.WifiVersionTitle())
			version.Set(true)
		case protocol.CodeWrongPassword:
			if last.password == "" {
				ask("") // the user could not know
			} else {
				ask(locales.PasswordWrong())
			}
		case protocol.CodePasswordLock:
			ask(locales.PasswordLocked())
		case protocol.CodeRoomFull:
			failed.Set(locales.CodeRoomFull())
		default:
			failed.Set(locales.WifiNotFound())
		}
	}, nil)
	ui.OnCleanup(e.Core.CancelJoinWifi) // does nothing once in the room

	component.ConfirmDialog(version, component.Confirm{Title: locales.WifiVersionTitle, Text: locales.WifiVersionText,
		Confirm: locales.GotIt, OnConfirm: func() { version.Set(false) }})
	ui.Show(func() bool { return asked.Get() && e.Wifi.Get().Joining }, func() {
		blank(func() {
			text(func() string {
				if e.Wifi.Get().Waiting {
					return locales.WaitingHost()
				}
				return locales.JoiningWifi()
			}, theme.Text14, theme.InkMuted).Style(s.TextAlign(s.Center))
			component.SecondaryButton(component.Normal, locales.Cancel, e.Core.CancelJoinWifi).Style(s.MarginTop(theme.Space16))
		})
	}, func() { content(try, failed) })
}

// NearbyRooms is the list of the Wi-Fi rooms open nearby (P15), which fills by
// itself; a room not in it is joined by scanning or typing its address.
func NearbyRooms(e Env) {
	component.Header(locales.PageNearby, e.Router.Back, nil)
	e.Core.LookNearby()
	ui.OnCleanup(e.Core.StopNearby)
	create := ui.NewSignal(false)
	createSheet(e, create, false, true)
	rooms := func() []lan.Card { return e.Nearby.Get().Rooms }
	note := func(t func() string) {
		text(t, theme.Text14, theme.InkMuted).Style(s.TextAlign(s.Center))
	}
	joinWifi(e, func(try func(door), failed *ui.Signal[string]) {
		scroll(func() {
			ui.Column().Style(s.Grow(1), s.Padding(theme.Space16, theme.Space20), s.Gap(theme.Space12)).Children(func() {
				ui.Show(func() bool { return failed.Get() != "" }, func() { text(failed.Get, theme.Text14, theme.Danger) })
				ui.Show(func() bool { return !e.Nearby.Get().Denied }, func() { text(locales.NearbyLooking, theme.Text12, theme.InkMuted) })
				ui.Show(func() bool { return len(rooms()) > 0 }, func() {
					// Keyed by the serial too: a changed room is a new row.
					ui.For(rooms, func(r lan.Card) string { return fmt.Sprint(r.ID, r.Serial) }, func(r lan.Card) { nearbyRow(r, func() { try(door{addrs: r.Addrs, locked: r.Locked, wait: r.Away}) }) })
					ui.Box().Style(s.Grow(1))
				}, func() {
					blank(func() {
						ui.Show(func() bool { return e.Nearby.Get().Denied }, func() {
							text(locales.NearbyDenied, theme.Title18, theme.Ink).Style(s.TextAlign(s.Center))
							note(locales.NearbyDeniedText)
						}, func() {
							text(locales.NearbyEmpty, theme.Title18, theme.Ink).Style(s.TextAlign(s.Center))
							note(locales.NearbyEmptyText)
							component.PrimaryButton(component.Normal, locales.NearbyCreate, func() { create.Set(true) }).Style(s.MarginY(theme.Space8))
							text(locales.NearbyHotspot, theme.Text12, theme.InkMuted).Style(s.TextAlign(s.Center))
						})
					})
				})
				text(locales.NearbyMissing, theme.Text12, theme.InkMuted).Style(s.TextAlign(s.Center))
				component.SecondaryButton(component.Normal, byAddress(e), func() { e.Open(core.PageJoinWifi, "") })
			})
		})
	})
}

// nearbyRow is a room of the list: its host, its game and 加入, or why not.
func nearbyRow(r lan.Card, join func()) {
	taken := func() string { return "" }
	switch {
	case r.Playing:
		taken = locales.NearbyPlaying
	case r.Full:
		taken = locales.NearbyFull
	}
	rules := func() string {
		parts := []string{roomGameName(r.Settings.Game), minutes(r.Settings.BaseMs), locales.MoveLimitRule(seconds(r.Settings.MoveLimitMs))}
		if n := len(r.Settings.Handicap); n > 0 {
			parts = append(parts, locales.RoomHandicap(n))
		}
		return strings.Join(parts, " · ")
	}
	ui.Row().Style(plaqueLook, s.Gap(theme.Space12)).Children(func() {
		component.Avatar(theme.NearbyAvatar, func() *string {
			if r.Host.Avatar == "" {
				return nil
			}
			return &r.Host.Avatar
		})
		ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(theme.Space4)).Children(func() {
			text(func() string { return r.Host.Name }, theme.Text16, theme.Ink).Style(s.FontWeight(s.Semibold), s.SingleLine(true))
			text(rules, theme.Text12, theme.InkMuted)
			var notes []func() string
			if r.Locked && !r.Full {
				notes = append(notes, locales.PasswordNeeded)
			}
			if r.Away {
				notes = append(notes, locales.HostStepped)
			}
			if len(notes) > 0 {
				text(func() string {
					var parts []string
					for _, n := range notes {
						parts = append(parts, n())
					}
					return strings.Join(parts, " · ")
				}, theme.Text12, theme.Ink)
			}
		})
		if r.Full {
			text(taken, theme.Text14, theme.InkMuted)
		} else {
			component.SecondaryButton(component.Small, locales.Join, join).Label(func() string { return locales.JoinRoomOf(r.Host.Name) })
		}
	})
}

// JoinWifi joins a friend's Wi-Fi room that is not listed: a phone scans the QR code
// of the host's 邀请, or the address is typed, which is all a computer offers.
func JoinWifi(e Env) {
	c := ui.Current()
	scanning := ui.NewSignal(e.Phone())
	address := ui.NewSignal("")
	component.Header(locales.JoinRoom, e.Router.Back, nil)
	joinWifi(e, func(join func(door), failed *ui.Signal[string]) {
		try := func(text, none string) {
			if addrs, password := lan.Invited(text); len(addrs) > 0 {
				join(door{addrs: addrs, password: password})
			} else {
				failed.Set(none)
			}
		}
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
func wifiPlaque(e Env, host, joined func() bool, onInvite func()) {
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
			text(of(func() string {
				if e.Nearby.Get().Can {
					return locales.WifiRoomSeenNote()
				}
				return locales.WifiRoomOpenNote()
			}, locales.WifiFriendInNote, locales.WifiYouInNote), theme.Text12, theme.InkMuted)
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
	invite := ui.NewMemo(func() string { return lan.Invite(e.Wifi.Get().Addrs, "") })
	some := func() bool { return invite.Get() != "" }
	picture := ui.NewMemo(func() *ui.Bitmap {
		// Black on white, with the margin the standard asks for: a camera must read it.
		code, err := qr.Encode(lan.Invite(e.Wifi.Get().Addrs, e.Wifi.Get().Password), qr.WithECC(qr.ECCMedium))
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
				ui.Show(func() bool { return e.Wifi.Get().Password != "" }, func() {
					text(func() string { return locales.PasswordIs(e.Wifi.Get().Password) }, theme.Text16, theme.Ink).Style(s.FontWeight(s.Semibold))
				})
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
