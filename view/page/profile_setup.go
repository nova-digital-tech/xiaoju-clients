package page

import (
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// maxName is the greatest length of a nickname, in characters; the server
// checks it with the other rules (name-invalid).
const maxName = 12

// ProfileSetup is the profile a new account confirms at its first log-in (P32).
func ProfileSetup(e Env) {
	me := ui.Untrack(e.me)
	first := component.AvatarMale
	if me.Avatar != nil {
		first = *me.Avatar
	}
	name, avatar := ui.NewSignal(me.Name), ui.NewSignal(first)
	trimmed := func() string { return strings.TrimSpace(name.Get()) }
	valid := func() bool { n := utf8.RuneCountInString(trimmed()); return n > 0 && n <= maxName }

	// saved says the account holds what the page shows.
	saved := func() bool {
		me := e.me()
		return me.Name == trimmed() && me.Avatar != nil && *me.Avatar == avatar.Get()
	}
	saving := false
	// The account after the request: as asked, or unchanged when it failed,
	// which the core has told with a toast.
	ui.Effect(func() {
		if busy := e.Account.Get().Busy; saving && !busy {
			saving = false
			if ui.Untrack(saved) {
				e.Go(core.PageHome)
			}
		}
	})
	enter := func() {
		switch {
		case !valid() || saving:
		case saved():
			e.Go(core.PageHome)
		default:
			saving = true
			e.Core.SetProfile(trimmed(), avatar.Peek())
		}
	}

	choose := ui.NewSignal(false)
	avatarSheet(choose, avatar)
	scroll(func() {
		ui.Column().Style(s.Padding(theme.Space32*2, theme.Space20, theme.Space24), s.Align(s.Center)).Children(func() {
			text(locales.Welcome, theme.Title22, theme.Ink)
			text(locales.WelcomeHint, theme.Text12, theme.InkMuted).Style(s.MarginTop(theme.Space4))

			component.Pressable(func() { choose.Set(true) }).Label(locales.ChangeAvatar).Style(s.MarginTop(theme.Space32)).Children(func() {
				ui.Column().Style(component.Sink, s.Align(s.Center), s.Gap(theme.Space12)).Children(func() {
					ui.Box().Children(func() {
						component.Avatar(88, func() *string { a := avatar.Get(); return &a }).Style(s.BorderWidth(1), s.BorderColor(theme.Line))
						badge(swapIcon, 24).Style(s.Right(0), s.Bottom(0))
					})
					text(locales.ChangeAvatar, theme.Text12, theme.Ink).Style(s.FontWeight(s.Semibold))
				})
			})

			ui.Box().Style(s.Width(s.Fill), s.MarginTop(theme.Space24)).Children(func() {
				in := component.TextInput(name, locales.Nickname, nil, enter)
				in.ReturnKey(ui.ReturnDone)
				in.MaxLength(maxName) // typing stops at the limit; a name the account came with may be longer
				in.Style(s.PaddingRight(44), s.Focused(s.PaddingRight(43)))
				component.Pressable(func() { name.Set(""); in.Focus() }).Label(locales.Clear).Hidden(func() bool { return name.Get() == "" }).
					Style(s.Position(s.Absolute), s.Right(0), s.Top(0), s.Size(s.Px(44), s.Px(44)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Row().Style(s.Size(s.Px(16), s.Px(16)), s.Align(s.Center), s.Justify(s.Center), s.Radius(theme.RadiusFull), s.Background(theme.Line)).Children(func() {
						ui.Icon(crossIcon).Style(s.Size(s.Px(12), s.Px(12)), s.TextColor(theme.Paper))
					})
				})
			})
			ui.Row().Style(s.Width(s.Fill), s.MarginTop(theme.Space8), s.Gap(theme.Space8)).Children(func() {
				text(locales.NicknameLater, theme.Text12, theme.InkMuted).Style(s.Grow(1), s.Basis(0))
				text(func() string { return locales.NicknameCount(utf8.RuneCountInString(trimmed()), maxName) }, theme.Text12, theme.InkMuted).
					Style(s.Dynamic(func() s.Attr {
						if utf8.RuneCountInString(trimmed()) > maxName {
							return s.TextColor(theme.Danger)
						}
						return s.Of()
					}))
			})
			component.PrimaryButton(component.Normal, locales.EnterApp, enter).Style(s.Width(s.Fill), s.MarginTop(theme.Space24)).
				Disabled(func() bool { return !valid() })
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
