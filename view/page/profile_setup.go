package page

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// ProfileSetup is the profile a new account confirms at its first log-in (P32).
func ProfileSetup(e Env) {
	f := newProfileForm(e, func() { e.Go(core.PageHome, "") })
	choose := ui.NewSignal(false)
	avatarSheet(choose, f.avatar)
	scroll(func() {
		ui.Column().Style(s.Padding(theme.Space32*2, theme.Space20, theme.Space24), s.Align(s.Center)).Children(func() {
			text(locales.Welcome, theme.Title22, theme.Ink)
			text(locales.WelcomeHint, theme.Text12, theme.InkMuted).Style(s.MarginTop(theme.Space4))

			component.Pressable(func() { choose.Set(true) }).Label(locales.ChangeAvatar).Disabled(f.saving.Get).Style(s.MarginTop(theme.Space32)).Children(func() {
				ui.Column().Style(component.Sink, s.Align(s.Center), s.Gap(theme.Space12)).Children(func() {
					ui.Box().Children(func() {
						component.Avatar(88, func() *string { a := f.avatar.Get(); return &a }).Style(s.BorderWidth(1), s.BorderColor(theme.Line))
						badge(swapIcon, 24).Style(s.Right(0), s.Bottom(0))
					})
					text(locales.ChangeAvatar, theme.Text12, theme.Ink).Style(s.FontWeight(s.Semibold))
				})
			})

			ui.Box().Style(s.Width(s.Fill), s.MarginTop(theme.Space24)).Children(func() {
				f.nameInput()
			})
			ui.Row().Style(s.Width(s.Fill), s.MarginTop(theme.Space8), s.Gap(theme.Space8)).Children(func() {
				text(locales.NicknameLater, theme.Text12, theme.InkMuted).Style(s.Grow(1), s.Basis(0))
				f.nameCount()
			})
			component.PrimaryButton(component.Normal, locales.EnterApp, f.save).KeepFocus().Style(s.Width(s.Fill), s.MarginTop(theme.Space24)).
				Disabled(func() bool { return !f.valid() })
		})
	})
}

// avatarSheet offers the preset avatars; a press chooses one and closes it.
func avatarSheet(open *ui.Signal[bool], avatar *ui.Signal[string]) {
	component.Sheet(open, locales.ChooseAvatar, func() {
		ui.Row().Role(ui.RoleRadioGroup).Label(locales.ChooseAvatar).Style(s.Justify(s.SpaceAround), s.PaddingTop(theme.Space24)).Children(func() {
			for _, o := range []struct {
				code string
				name func() string
			}{{component.AvatarMale, locales.AvatarMale}, {component.AvatarFemale, locales.AvatarFemale}} {
				chosen := func() bool { return avatar.Get() == o.code }
				component.Pressable(func() { avatar.Set(o.code); open.Set(false) }).Role(ui.RoleRadio).Checked(chosen).Label(o.name).Children(func() {
					ui.Column().Style(component.Sink, s.Align(s.Center), s.Gap(theme.Space8)).Children(func() {
						ui.Box().Style(s.Padding(3), s.Radius(theme.RadiusFull), s.BorderWidth(2), s.Dynamic(func() s.Attr {
							if chosen() {
								return s.BorderColor(theme.Ink)
							}
							return s.BorderColor(theme.Paper)
						})).Children(func() {
							component.Avatar(64, func() *string { return &o.code })
							badge(checkIcon, 18).Style(s.Right(0), s.Bottom(0)).Hidden(func() bool { return !chosen() })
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
	swapIcon  = icon("M3 8h16l-4-4M19 14H3l4 4")
	crossIcon = icon("M6 6l10 10M16 6L6 16")
)
