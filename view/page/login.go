package page

import (
	"regexp"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// PhoneArg is the argument of the log-in page that shows Phone.
const PhoneArg = "phone"

// The log-in pages say their copy in the system's language, whatever was
// chosen in the settings (product doc §15.3): l is that language's catalog.

// Login is the log-in page (P02). One-tap, WeChat and QQ log-in have no
// button: no platform offers them yet (platform/native.Login), which leaves
// the phone number as the main way in.
func Login(e Env) {
	l := locales.In(e.SystemLanguage())
	agree := consent(e, l)
	var back, guest func()
	if ui.Untrack(e.Router.CanGoBack) {
		back = e.Router.Back // a guest who came from the home page
	}
	if e.Account.Peek().Me == nil {
		guest = func() {
			component.HeaderAction(l.GuestLogIn, func() { agree(e.Core.LoginGuest) })
		}
	}
	component.HeaderWith(l.Back, "", back, guest)
	scroll(func() {
		ui.Box().Style(s.Grow(1), s.MinHeight(theme.Space24))
		logo()
		text(l.Slogan, theme.Text14, theme.InkMuted).Style(s.AlignSelf(s.Center), s.MarginTop(theme.Space12))
		ui.Box().Style(s.Grow(2), s.MinHeight(theme.Space32))
		component.PrimaryButton(component.Normal, l.PhoneLogIn, func() {
			e.WrongCode.Set(false) // a code refused on an earlier visit
			e.Open(core.PageLogin, PhoneArg)
		}).
			Style(s.MarginX(theme.Space20))
		ui.Box().Style(s.Grow(3), s.MinHeight(theme.Space32))
		agreement(e, l)
	})
}

const (
	phoneLen = 11
	codeLen  = 6
)

var (
	validPhone = regexp.MustCompile(`^1\d{10}$`)
	validCode  = regexp.MustCompile(`^\d{6}$`)
)

// digits keeps the digits of what was typed or pasted, n at most. Autofill may
// give a phone number with its country code.
func digits(v string, n int) string {
	v = strings.TrimPrefix(strings.TrimSpace(v), "+86")
	v = strings.Map(func(r rune) rune {
		if r < '0' || r > '9' {
			return -1
		}
		return r
	}, v)
	return v[:min(len(v), n)]
}

// Phone is log-in by phone number and SMS code (P03).
func Phone(e Env) {
	l := locales.In(e.SystemLanguage())
	c := ui.Current()
	agree := consent(e, l)
	phone, code := ui.NewSignal(""), ui.NewSignal("")
	sentTo := ui.NewSignal("")

	// The seconds until another code may be asked for, counted down each second.
	tick := ui.NewSignal(0)
	wait := func() int {
		tick.Get()
		return int((max(e.Account.Get().SmsResendAt.Sub(c.Now()), 0) + time.Second - 1) / time.Second)
	}
	ui.Effect(func() {
		if wait() > 0 {
			ui.OnCleanup(c.After(time.Second, func() { tick.Update(func(n int) int { return n + 1 }) }))
		}
	})

	phoneOK := func() bool { return validPhone.MatchString(phone.Get()) }
	ready := func() bool { return phoneOK() && validCode.MatchString(code.Get()) }
	logIn := func() {
		if ready() {
			agree(func() { e.Core.LoginSms(phone.Peek(), code.Peek()) })
		}
	}

	component.HeaderWith(l.Back, l.PhoneLogIn, e.Router.Back, nil)
	scroll(func() {
		ui.Column().Style(s.Padding(theme.Space24, theme.Space20, theme.Space24)).Children(func() {
			text(l.PhoneHint, theme.Text12, theme.InkMuted)

			ui.Box().Style(s.MarginTop(theme.Space12)).Children(func() {
				const prefix = 64 // the room of +86 and the line after it
				in := component.TextInput(phone, l.PhoneNumber, nil, nil)
				in.Keyboard(ui.KeyboardPhone).Autofill(ui.AutofillPhone).OnChange(func() { phone.Set(digits(phone.Peek(), phoneLen)) })
				in.Style(s.PaddingLeft(prefix-1), s.Focused(s.PaddingLeft(prefix-2)))
				ui.Row().AccessHidden(true).Style(s.Position(s.Absolute), s.Left(theme.Space12), s.Top(0), s.Height(44), s.Align(s.Center), s.Gap(theme.Space12)).Children(func() {
					text("+86", theme.Text14, theme.Ink).Style(s.FontWeight(s.Semibold))
					ui.Box().Style(s.Size(s.Px(1), s.Px(theme.Space24)), s.Background(theme.Line))
				})
			})

			ui.Row().Style(s.MarginTop(theme.Space12), s.Gap(theme.Space8), s.Align(s.Start)).Children(func() {
				ui.Box().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
					wrong := func() string {
						if e.WrongCode.Get() {
							return l.CodeInvalidCode()
						}
						return ""
					}
					in := component.TextInput(code, l.SmsCode, wrong, logIn)
					in.Keyboard(ui.KeyboardNumber).Autofill(ui.AutofillOneTimeCode).OnChange(func() {
						e.WrongCode.Set(false)
						code.Set(digits(code.Peek(), codeLen))
						logIn() // once the code is whole
					})
				})
				send := component.SecondaryButton(component.Small, func() string {
					if n := wait(); n > 0 {
						return l.ResendIn(n)
					}
					return l.GetCode()
				}, func() {
					sentTo.Set(phone.Peek())
					e.Core.SendSmsCode(phone.Peek(), protocol.PurposeLogin)
				})
				send.Disabled(func() bool { return !phoneOK() || wait() > 0 }).Style(s.MinWidth(116), s.NoShrink(true), s.MarginTop(theme.Space4))
			})
			text(func() string {
				n := sentTo.Get()
				if len(n) != phoneLen {
					return ""
				}
				return l.CodeSent(n[:3] + " " + n[3:7] + " " + n[7:])
			}, theme.Text12, theme.InkMuted).Style(s.MarginTop(theme.Space4)).
				Hidden(func() bool { return sentTo.Get() == "" || wait() == 0 || e.WrongCode.Get() })

			component.PrimaryButton(component.Normal, l.LogIn, logIn).Style(s.MarginTop(theme.Space16)).
				Disabled(func() bool { return !ready() })
			text(l.CodeAutoLogIn, theme.Text12, theme.InkMuted).Style(s.AlignSelf(s.Center), s.MarginTop(theme.Space12), s.TextAlign(s.Center))
		})
		agreement(e, l)
	})
}

// consent returns a function that runs a log-in once the user has agreed to
// the two agreements, asking first when they have not (product doc §4.1).
func consent(e Env, l locales.Messages) (agree func(logIn func())) {
	open := ui.NewSignal(false)
	var pending func()
	component.ConfirmDialog(open, component.Confirm{
		Title: l.AgreeTitle, Text: l.AgreeText,
		Cancel: l.Disagree, Confirm: l.AgreeAndLogIn,
		OnConfirm: func() {
			e.Agreed.Set(true)
			pending()
		},
	})
	return func(logIn func()) {
		if e.Agreed.Peek() {
			logIn()
			return
		}
		pending = logIn
		open.Set(true)
	}
}

// agreement is the line with the check box for the two agreements. Their names
// are no links yet: the texts wait for legal review (product doc §19).
func agreement(e Env, l locales.Messages) {
	label := func() string {
		return l.AgreeRead() + " " + l.TermsOfService() + " " + l.PrivacyPolicy()
	}
	ui.CheckboxBase(e.Agreed).Label(label).Style(s.AlignSelf(s.Center), s.MinHeight(44), s.PaddingX(theme.Space20), s.Gap(theme.Space8),
		s.Margin(0, 0, theme.Space12)).Children(func() {
		ui.Box().Style(s.Size(s.Px(14), s.Px(14)), s.NoShrink(true), s.Radius(theme.RadiusSm-1), s.BorderWidth(1), s.BorderColor(theme.InkMuted), s.Background(theme.Paper),
			s.Dynamic(func() s.Attr {
				if e.Agreed.Get() {
					return s.Of(s.Background(theme.Ink), s.BorderColor(theme.Ink))
				}
				return s.Of()
			})).Children(func() {
			ui.Icon(checkIcon).Style(s.Size(s.Px(12), s.Px(12)), s.TextColor(theme.Paper)).Hidden(func() bool { return !e.Agreed.Get() })
		})
		ui.Row().Style(s.Wrap(true), s.GapX(theme.Space4)).Children(func() {
			text(l.AgreeRead, theme.Text12, theme.InkMuted)
			text(l.TermsOfService, theme.Text12, theme.Ink).Style(s.FontWeight(s.Semibold))
			text(l.PrivacyPolicy, theme.Text12, theme.Ink).Style(s.FontWeight(s.Semibold))
		})
	})
}

var checkIcon = icon("M4 11l5 5 9-10")
