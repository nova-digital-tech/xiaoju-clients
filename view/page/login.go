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

// Login is the log-in page (P02). One-tap, WeChat and QQ log-in have no
// button: no platform offers them yet (platform/native.Login), which leaves
// the phone number as the main way in.
func Login(e Env) {
	component.Header("", e.Router.Back, nil)
	scroll(func() {
		ui.Box().Style(s.Grow(1), s.MinHeight(theme.Space24))
		logo()
		text(locales.Slogan, theme.Text14, theme.InkMuted).Style(s.AlignSelf(s.Center), s.MarginTop(theme.Space12))
		ui.Box().Style(s.Grow(2), s.MinHeight(theme.Space32))
		component.PrimaryButton(component.Normal, locales.PhoneLogIn, func() {
			e.WrongCode.Set(false) // a code refused on an earlier visit
			e.Open(core.PageLogin, PhoneArg)
		}).
			Style(s.MarginX(theme.Space20))
		ui.Box().Style(s.Grow(3), s.MinHeight(theme.Space32))
		agreement(e)
	})
}

const codeLen = 6

var validCode = regexp.MustCompile(`^\d{6}$`)

// country is one whose phone numbers can log in (product doc §4.1).
type country struct {
	code  string
	name  func() string
	len   int
	valid *regexp.Regexp
	split []int // where a number is written with spaces
}

var countries = []*country{
	{"+86", locales.PhoneChina, 11, regexp.MustCompile(`^1\d{10}$`), []int{3, 7}},
	{"+65", locales.PhoneSingapore, 8, regexp.MustCompile(`^[89]\d{7}$`), []int{4}},
}

// spaced is number, one of c, as it is written.
func (c *country) spaced(number string) string {
	from, out := 0, c.code
	for _, to := range append(c.split, len(number)) {
		out += " " + number[from:to]
		from = to
	}
	return out
}

// digits keeps the digits of what was typed or pasted, n at most.
func digits(v string, n int) string {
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
	c := ui.Current()
	agree := consent(e)
	phone, code := ui.NewSignal(""), ui.NewSignal("")
	from, choosing := ui.NewSignal(countries[0]), ui.NewSignal(false)
	sentTo := ui.NewSignal("") // as written
	typed := ""                // the number as last typed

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

	phoneOK := func() bool { return from.Get().valid.MatchString(phone.Get()) }
	full := func() string { return from.Peek().code + phone.Peek() } // as the server takes it
	// A code the server refused is not sent again as it is.
	ready := func() bool { return phoneOK() && validCode.MatchString(code.Get()) && !e.WrongCode.Get() }
	logIn := func() {
		if ready() {
			agree(func() { e.Core.LoginSms(full(), code.Peek()) })
		}
	}

	// changed ends what belongs to the number it was typed for.
	changed := func() {
		code.Set("")
		e.WrongCode.Set(false)
	}
	component.Sheet(choosing, locales.PhoneCountry, func() {
		ui.Column().Role(ui.RoleRadioGroup).Label(locales.PhoneCountry).Children(func() {
			for _, o := range countries {
				component.ListRow(component.Row{Label: o.name, Checked: func() bool { return from.Get() == o }}, func() {
					if from.Peek() != o {
						from.Set(o)
						typed = digits(phone.Peek(), o.len)
						phone.Set(typed)
						changed()
					}
					choosing.Set(false)
				})
			}
		})
	})
	component.Header(locales.PhoneLogIn, e.Router.Back, nil)
	scroll(func() {
		ui.Column().Style(s.Padding(theme.Space24, theme.Space20, theme.Space24)).Children(func() {
			text(locales.PhoneHint, theme.Text12, theme.InkMuted)

			ui.Box().Style(s.MarginTop(theme.Space12)).Children(func() {
				const prefix = 84 // the room of the country code and the line after it
				in := component.TextInput(phone, locales.PhoneNumber, nil, nil)
				in.Keyboard(ui.KeyboardPhone).Autofill(ui.AutofillPhone).OnChange(func() {
					was, v := typed, strings.TrimSpace(phone.Peek())
					for _, o := range countries { // Autofill may give the country code
						if rest, ok := strings.CutPrefix(v, o.code); ok {
							from.Set(o)
							v = rest
						}
					}
					typed = digits(v, from.Peek().len)
					phone.Set(typed)
					if typed != was {
						changed()
					}
				})
				in.Style(s.PaddingLeft(prefix-1), s.Focused(s.PaddingLeft(prefix-2)))
				component.Key(func() { choosing.Set(true) }).Label(func() string { return from.Get().name() }).Style(s.Position(s.Absolute), s.Left(theme.Space12), s.Top(0), s.Height(44), s.Align(s.Center), s.Gap(theme.Space8)).Children(func() {
					component.PlainWash(s.Insets(theme.Space8, theme.Space4, theme.Space8, -theme.Space4))
					text(func() string { return from.Get().code }, theme.Text14, theme.Ink).Style(s.FontWeight(s.Semibold))
					ui.Icon(downIcon).Style(s.Size(s.Px(12), s.Px(12)), s.TextColor(theme.InkMuted))
					ui.Box().Style(s.Size(s.Px(1), s.Px(theme.Space24)), s.Background(theme.Line))
				})
			})

			ui.Row().Style(s.MarginTop(theme.Space12), s.Gap(theme.Space8), s.Align(s.Start)).Children(func() {
				ui.Box().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
					wrong := func() string {
						if e.WrongCode.Get() {
							return locales.CodeInvalidCode()
						}
						return ""
					}
					in := component.TextInput(code, locales.SmsCode, wrong, logIn)
					in.Keyboard(ui.KeyboardNumber).Autofill(ui.AutofillOneTimeCode).OnChange(func() {
						e.WrongCode.Set(false)
						code.Set(digits(code.Peek(), codeLen))
						logIn() // once the code is whole
					})
				})
				send := component.SecondaryButton(component.Small, func() string {
					if n := wait(); n > 0 {
						return locales.ResendIn(n)
					}
					return locales.GetCode()
				}, func() {
					sentTo.Set(from.Peek().spaced(phone.Peek()))
					e.Core.SendSmsCode(full(), protocol.PurposeLogin)
				})
				send.Disabled(func() bool { return !phoneOK() || wait() > 0 }).Style(s.MinWidth(116), s.NoShrink(true), s.MarginTop(theme.Space4))
			})
			text(func() string { return locales.CodeSent(sentTo.Get()) }, theme.Text12, theme.InkMuted).Style(s.MarginTop(theme.Space4)).
				Hidden(func() bool { return sentTo.Get() == "" || wait() == 0 || e.WrongCode.Get() })

			component.PrimaryButton(component.Normal, locales.LogIn, logIn).KeepFocus().Style(s.MarginTop(theme.Space16)).
				Disabled(func() bool { return !ready() })
			text(locales.CodeAutoLogIn, theme.Text12, theme.InkMuted).Style(s.AlignSelf(s.Center), s.MarginTop(theme.Space12), s.TextAlign(s.Center))
		})
		agreement(e)
	})
}

// consent returns a function that runs what follows once the user has agreed to
// the two agreements, asking first when they have not (product doc §4.1). The
// device keeps that they did.
func consent(e Env) (agree func(then func())) {
	open := ui.NewSignal(false)
	var pending func()
	goOn := func(then func()) {
		if !e.Account.Peek().Local.Agreed {
			e.Core.Agree()
		}
		then()
	}
	component.ConfirmDialog(open, component.Confirm{
		Title: locales.AgreeTitle, Text: locales.AgreeText,
		Cancel: locales.Disagree, Confirm: locales.AgreeAndGoOn,
		OnConfirm: func() {
			e.Agreed.Set(true)
			goOn(pending)
		},
	})
	return func(then func()) {
		if e.Agreed.Peek() {
			goOn(then)
			return
		}
		pending = then
		open.Set(true)
	}
}

// agreement is the line with the check box for the two agreements. Their names
// are no links yet: the texts wait for legal review (product doc §19).
func agreement(e Env) {
	label := func() string {
		return locales.AgreeRead() + " " + locales.TermsOfService() + " " + locales.PrivacyPolicy()
	}
	ui.CheckboxBase(e.Agreed).Label(label).Style(component.Hand, s.AlignSelf(s.Center), s.MinHeight(44), s.PaddingX(theme.Space20), s.Gap(theme.Space8),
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
			text(locales.AgreeRead, theme.Text12, theme.InkMuted)
			text(locales.TermsOfService, theme.Text12, theme.Ink).Style(s.FontWeight(s.Semibold))
			text(locales.PrivacyPolicy, theme.Text12, theme.Ink).Style(s.FontWeight(s.Semibold))
		})
	})
}

var checkIcon = icon("M4 11l5 5 9-10")
