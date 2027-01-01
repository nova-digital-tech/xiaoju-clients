package page

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// ProfileSetup confirms the nickname and the avatar (P32): of a new account at
// its first log-in, or before the first use without an account.
func ProfileSetup(e Env) {
	a, me := e.Account.Peek(), ui.Untrack(e.me)
	home := func() { e.Go(core.PageHome, "") }
	if a.Me == nil {
		// After a log-out the account's own are offered, the avatar when it is
		// one of the presets.
		if l := a.Local; l.Name == "" && l.WasName != "" {
			me.Name = l.WasName
			if preset(l.WasAvatar) {
				me.Avatar = &l.WasAvatar
			}
		}
		if ui.Untrack(e.Router.CanGoBack) {
			component.Header("", e.Router.Back, nil)
		}
		localFields(newProfileForm(e, me, home), locales.LocalNameTitle, locales.LocalNameStart)
		return
	}
	note := locales.NicknameLater
	// A preset avatar and a name of the server's making give way to what the
	// user chose on this device before; those WeChat or QQ gave do not.
	if l := a.Local; l.Name != "" && (me.Avatar == nil || preset(*me.Avatar)) {
		me.Name, me.Avatar = l.Name, &l.Avatar
		note = locales.NicknameUsed
	}
	profileFields(newProfileForm(e, me, home), locales.Welcome, locales.WelcomeHint, note, locales.EnterApp)
}

// localProfile changes the nickname and the avatar used without an account.
func localProfile(e Env) {
	component.Header(locales.AvatarAndNickname, e.Router.Back, nil)
	localFields(newProfileForm(e, ui.Untrack(e.me), e.Router.Back), nil, locales.Save)
}

// profileFields are the avatar and the nickname of f, to be kept with the
// button save; title is nil under a header that has one.
func profileFields(f *profileForm, title, hint, note, save func() string) {
	choose := ui.NewSignal(false)
	avatarSheet(choose, f.avatar)
	scroll(func() {
		ui.Column().Style(s.Padding(theme.Space32*2, theme.Space20, theme.Space24), s.Align(s.Center)).Children(func() {
			text(title, theme.Title22, theme.Ink).Style(s.TextAlign(s.Center))
			text(hint, theme.Text12, theme.InkMuted).Style(s.MarginTop(theme.Space4), s.TextAlign(s.Center))

			component.Key(func() { choose.Set(true) }).Label(locales.ChangeAvatar).Disabled(f.saving.Get).Style(s.MarginTop(theme.Space32)).Children(func() {
				ui.Column().Style(s.Align(s.Center), s.Gap(theme.Space12)).Children(func() {
					component.AvatarFace(func() {
						component.Avatar(88, func() *string { a := f.avatar.Get(); return &a }).Style(s.BorderWidth(1), s.BorderColor(theme.Line))
						badge(swapIcon, 24).Style(s.Right(0), s.Bottom(0))
					})
					text(locales.ChangeAvatar, theme.Text12, theme.Ink).Style(s.FontWeight(s.Semibold))
				})
			})

			ui.Box().Style(s.Width(s.Fill), s.MarginTop(theme.Space24)).Children(func() {
				f.nameInput(false)
			})
			ui.Row().Style(s.Width(s.Fill), s.MarginTop(theme.Space8), s.Gap(theme.Space8)).Children(func() {
				text(note, theme.Text12, theme.InkMuted).Style(s.Grow(1), s.Basis(0))
				f.nameCount()
			})
			component.PrimaryButton(component.Normal, save, f.save).KeepFocus().Style(s.Width(s.Fill), s.MarginTop(theme.Space24)).
				Disabled(func() bool { return !f.valid() })
		})
	})
}

// localFields is the form of the profile this device keeps (P02): the three
// preset avatars to choose from and a nickname, another at a press. title is nil
// where the page's header says what it is.
func localFields(f *profileForm, title, save func() string) {
	size := pageRoom()
	radius := func() float32 {
		return min(39, (min(size().Width, theme.HomeColumn+2*theme.Space20)-2*theme.Space20)/9)
	}
	scroll(func() {
		column(func() {
			under := hillsAfter(true)
			under(ui.Column().Style(s.Padding(0, theme.Space20, theme.Space24), s.Align(s.Center), s.Dynamic(func() s.Attr {
				return s.PaddingTop(max(min(224, size().Height*0.29)-74, theme.Space16)) // the draft's title, less the header and its own ascent
			})).Children(func() {
				if title != nil {
					text(title, theme.Title22, theme.Ink).Style(s.TextAlign(s.Center), s.MarginBottom(theme.Space8))
				}
				text(locales.LocalNameHint, theme.Text14, theme.InkMuted).Style(s.TextAlign(s.Center))
				ui.Row().Role(ui.RoleRadioGroup).Label(locales.ChooseAvatar).Style(s.MarginTop(theme.Space24), s.Justify(s.Center), s.Dynamic(func() s.Attr {
					return s.Gap(min((size().Width-2*theme.Space20)*0.31, theme.PickGap) - 2*(radius()+theme.PickRing))
				})).Children(func() {
					for _, o := range presets {
						chosen := func() bool { return f.avatar.Get() == o.code }
						component.Key(func() { f.avatar.Set(o.code) }).Role(ui.RoleRadio).Checked(chosen).Label(o.name).Disabled(f.saving.Get).Children(func() {
							component.AvatarFace(func() {
								ui.Box().Style(s.Radius(theme.RadiusFull), s.Background(theme.Paper), s.Dynamic(func() s.Attr {
									if chosen() {
										return s.Of(s.BorderWidth(2), s.BorderColor(theme.AvatarPick), s.Padding(theme.PickRing-2))
									}
									return s.Of(s.BorderWidth(1), s.BorderColor(theme.AvatarPickIdle), s.Padding(theme.PickRing-1))
								})).Children(func() {
									component.AvatarSized(func() float32 { return 2 * radius() }, func() *string { return &o.code })
									badge(checkIcon, theme.PickCheck).Style(s.Right(0), s.Bottom(0)).Hidden(func() bool { return !chosen() })
								})
							})
						})
					}
				})
				ui.Box().Style(s.Width(s.Fill), s.MarginTop(theme.Space32)).Children(func() { f.nameInput(true) })
				text(locales.LocalNameNote, theme.Text12, theme.InkMuted).Style(s.FontSize(13), s.MarginTop(theme.Space12), s.TextAlign(s.Center))
				component.PrimaryButton(component.Normal, save, f.save).KeepFocus().Style(s.Width(s.Fill), s.MarginTop(theme.Space12)).
					Disabled(func() bool { return !f.valid() })
			}))
		})
	})
}

// presets are the avatars to choose from.
var presets = []struct {
	code string
	name func() string
}{{component.AvatarMale, locales.AvatarMale}, {component.AvatarFemale, locales.AvatarFemale}, {component.AvatarTraveler, locales.AvatarTraveler}}

func preset(avatar string) bool {
	for _, o := range presets {
		if o.code == avatar {
			return true
		}
	}
	return false
}

// avatarSheet offers the preset avatars; a press chooses one and closes it.
func avatarSheet(open *ui.Signal[bool], avatar *ui.Signal[string]) {
	component.Sheet(open, locales.ChooseAvatar, func() {
		ui.Row().Role(ui.RoleRadioGroup).Label(locales.ChooseAvatar).Style(s.Justify(s.SpaceAround), s.PaddingTop(theme.Space24)).Children(func() {
			for _, o := range presets {
				chosen := func() bool { return avatar.Get() == o.code }
				component.Key(func() { avatar.Set(o.code); open.Set(false) }).Role(ui.RoleRadio).Checked(chosen).Label(o.name).Children(func() {
					ui.Column().Style(s.Align(s.Center), s.Gap(theme.Space8)).Children(func() {
						component.AvatarFace(func() {
							ui.Box().Style(s.Padding(3), s.Radius(theme.RadiusFull), s.BorderWidth(2), s.Dynamic(func() s.Attr {
								if chosen() {
									return s.BorderColor(theme.Ink)
								}
								return s.BorderColor(theme.Paper)
							})).Children(func() {
								component.Avatar(64, func() *string { return &o.code })
								badge(checkIcon, 18).Style(s.Right(0), s.Bottom(0)).Hidden(func() bool { return !chosen() })
							})
						})
						text(o.name, theme.Text14, theme.Ink)
					})
				})
			}
		})
	})
}

// badge is a small round mark at the edge of an avatar.
func badge(icon *ui.SVG, size float32) ui.Element {
	return ui.Row().Style(s.Position(s.Absolute), s.Size(s.Px(size), s.Px(size)), s.Align(s.Center), s.Justify(s.Center),
		s.Radius(theme.RadiusFull), s.BorderWidth(1), s.BorderColor(theme.Paper), s.Background(theme.Ink)).Children(func() {
		ui.Icon(icon).Style(s.Size(s.Px(size*0.6), s.Px(size*0.6)), s.TextColor(theme.Paper))
	})
}

var (
	swapIcon    = icon("M3 8h16l-4-4M19 14H3l4 4")
	shuffleIcon = icon("M19 8A9 9 0 1 0 19 15M19 1V8H12")
	crossIcon   = icon("M6 6l10 10M16 6L6 16")
)
