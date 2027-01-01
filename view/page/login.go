package page

import (
	"regexp"
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/account"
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
	keep  [2]int // the digits a remembered number shows at its two ends
}

var countries = []*country{
	{"+86", locales.PhoneChina, 11, regexp.MustCompile(`^1\d{10}$`), [2]int{3, 4}},
	{"+65", locales.PhoneSingapore, 8, regexp.MustCompile(`^[89]\d{7}$`), [2]int{2, 2}},
}

func countryOf(code string) *country {
	for _, c := range countries {
		if c.code == code {
			return c
		}
	}
	return nil
}

// hidden is the national number of p with its middle hidden, and masked that
// after its country's code, as +86 138****5628: all that is shown, or said to
// assistive technology, of a number this device remembers or sent a code to.
func hidden(p account.Phone) string {
	c := countryOf(p.Code)
	if c == nil || len(p.Number) != c.len {
		return "****"
	}
	return p.Number[:c.keep[0]] + "****" + p.Number[len(p.Number)-c.keep[1]:]
}

func masked(p account.Phone) string { return p.Code + " " + hidden(p) }

// The sizes of the phone field and of the list it opens (visual spec 3.19).
const (
	phoneRadius  = 6
	phoneCode    = 70 // the room of the country code, to the line after it
	phoneText    = 82 // where the number starts
	historyGap   = 7
	historyRow   = 59
	historyShort = 54  // in a window less than historyTall high
	historyTall  = 600 //
	regionWidth  = 184
)

// Phone is log-in by phone number and SMS code (P03). The numbers that logged
// in on this device before are offered first (account.Remembered): the last
// one stands in the field, with its middle hidden, and the field opens the
// list of them. A code is sent only when the user asks for one.
func Phone(e Env) {
	c := ui.Current()
	agree := consent(e)
	room := pageRoom()
	none := account.Phone{}
	saved := func() []account.Remembered { return e.Account.Get().History }
	last := func() account.Phone {
		if l := e.Account.Peek().History; len(l) > 0 {
			return l[0].Phone
		}
		return none
	}
	// picked is the remembered number chosen; none while one is typed.
	picked := ui.NewSignal(last())
	phone, code := ui.NewSignal(""), ui.NewSignal("")
	from, choosing, listing := ui.NewSignal(countries[0]), ui.NewSignal(false), ui.NewSignal(false)
	remember := ui.NewSignal(true)
	sentTo := ui.NewSignal("")  // with its middle hidden
	tried := ui.NewSignal(none) // the number of the last log-in asked for
	typed := ""                 // the number as last typed
	if e.Account.Peek().HistoryUnread {
		e.Core.ReadHistory() // says so when it still cannot be read
	}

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

	// number is the one to log in with, as the server takes it.
	number := func() account.Phone {
		if p := picked.Get(); p != none {
			return p
		}
		return account.Phone{Code: from.Get().code, Number: phone.Get()}
	}
	phoneOK := func() bool {
		p := number()
		o := countryOf(p.Code)
		return o != nil && o.valid.MatchString(p.Number)
	}
	// A code the server refused is not sent again as it is. The refusal of a
	// log-in asked for with another number says nothing of this one.
	wrong := func() bool { return e.WrongCode.Get() && tried.Get() == number() }
	ready := func() bool { return phoneOK() && validCode.MatchString(code.Get()) && !wrong() }
	logIn := func() {
		if ready() {
			p, keep := number(), remember.Peek()
			agree(func() {
				tried.Set(p)
				e.Core.LoginSms(p, code.Peek(), keep)
			})
		}
	}

	// changed ends what belongs to the number it was typed or sent for.
	changed := func() {
		code.Set("")
		sentTo.Set("")
		e.WrongCode.Set(false)
	}
	pick := func(p account.Phone) {
		if picked.Peek() != p {
			picked.Set(p)
			changed()
		}
	}
	other := func() {
		pick(none)
		typed = ""
		phone.Set("")
		from.Set(countries[0])
	}
	// A number removed is not the one chosen any more: the last to log in is, or
	// none. Removing another changes nothing here.
	ui.Watch(func() bool {
		p := picked.Get()
		return p == none || slices.ContainsFunc(saved(), func(r account.Remembered) bool { return r.Phone == p })
	}, func(there, _ bool) {
		if !there {
			pick(last())
		}
	})
	ui.Watch(func() bool { return len(saved()) == 0 }, func(empty, _ bool) {
		if empty {
			listing.Set(false) // nothing left to list
		}
	})
	// Once logged in, nothing typed stays on the page for the next to see it.
	ui.Watch(func() bool { return e.Account.Get().State == account.SignedIn }, func(in, _ bool) {
		if in {
			other()
			pick(last())
			remember.Set(true)
		}
	})

	removing, askRemove, askClear := ui.NewSignal(none), ui.NewSignal(false), ui.NewSignal(false)
	component.ConfirmDialog(askRemove, component.Confirm{
		Title: locales.PhoneRemoveTitle, Text: func() string { return locales.PhoneRemoveText(masked(removing.Get())) },
		Cancel: locales.Cancel, Confirm: locales.PhoneRemoveDo, Danger: true,
		OnConfirm: func() { e.Core.ForgetPhone(removing.Peek()) },
	})
	component.ConfirmDialog(askClear, component.Confirm{
		Title: locales.PhoneClearTitle, Text: locales.PhoneClearText,
		Cancel: locales.Cancel, Confirm: locales.PhoneClearDo, Danger: true,
		OnConfirm: e.Core.ForgetPhones,
	})

	open := func() bool { return listing.Get() || choosing.Get() }
	edge := s.Dynamic(func() s.Attr {
		if open() {
			return s.BorderColor(theme.LoginFieldOpen)
		}
		return s.Of()
	})
	arrow := func() *ui.SVG {
		if listing.Get() {
			return upIcon
		}
		return downIcon
	}
	line := func() {
		ui.Box().AccessHidden(true).Style(s.Size(s.Px(1), s.Px(22)), s.NoShrink(true), s.Background(theme.Line))
	}
	// While a list is open, what is under the field does not show (its room
	// stays, so nothing moves), and the list has the window to itself.
	under := s.Dynamic(func() s.Attr {
		if open() {
			return s.Opacity(0)
		}
		return s.Of()
	})

	component.Header(locales.PhoneLogIn, e.Router.Back, nil)
	scroll(func() {
		hillsAfter(true)(ui.Column().Style(s.Width(s.Fill), s.MaxWidth(theme.HomeColumn+2*theme.Space20), s.AlignSelf(s.Center), s.Padding(theme.Space24, theme.Space20, theme.Space24)).Children(func() {
			text(locales.PhoneHint, theme.Text12, theme.InkMuted)

			field := ui.Box().Style(s.MarginTop(theme.Space12), s.Height(44))
			field.Children(func() {
				ui.Show(func() bool { return picked.Get() == none }, func() {
					in := component.TextInput(phone, locales.PhoneNumber, nil, nil)
					in.Keyboard(ui.KeyboardPhone).Autofill(ui.AutofillPhone).OnChange(func() {
						was, v := typed, strings.TrimSpace(phone.Peek())
						for _, o := range countries { // Autofill may give the country code
							if rest, ok := strings.CutPrefix(v, o.code); ok {
								from.Set(o)
								v = rest
							}
						}
						typed = component.OnlyDigits(v, from.Peek().len)
						phone.Set(typed)
						if typed != was {
							changed()
						}
					})
					in.Style(s.Radius(phoneRadius), s.PaddingLeft(phoneText-1), s.Focused(s.PaddingLeft(phoneText-2)), edge, s.Dynamic(func() s.Attr {
						if len(saved()) > 0 {
							return s.PaddingRight(44)
						}
						return s.Of()
					}))
					component.Key(func() { choosing.Set(true) }).Label(func() string { return from.Get().name() }).
						Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Size(s.Px(phoneCode), s.Px(44)), s.Align(s.Center), s.Justify(s.Center), s.Gap(theme.Space4)).Children(func() {
						component.PlainWash(s.Insets(theme.Space4))
						text(func() string { return from.Get().code }, theme.Text14, theme.Ink).Style(s.FontWeight(s.Semibold))
						ui.Icon(downIcon).Style(s.Size(s.Px(12), s.Px(12)), s.TextColor(theme.Ink))
					})
					ui.Box().Style(s.Position(s.Absolute), s.Left(phoneCode), s.Top(11)).Children(line)
					ui.Show(func() bool { return len(saved()) > 0 }, func() {
						component.Key(func() { listing.Set(true) }).Label(locales.PhoneSaved).
							Style(s.Position(s.Absolute), s.Right(0), s.Top(0), s.Size(s.Px(44), s.Px(44)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
							component.IconWash(36)
							ui.Icon(arrow).Style(s.Size(s.Px(12), s.Px(12)), s.TextColor(theme.Ink))
						})
					})
				}, func() {
					// A remembered number is no text to read whole, select or copy: the
					// field is a key that opens the list.
					component.Key(func() { listing.Set(true) }).Label(func() string { return locales.PhoneSavedNow(masked(picked.Get())) }).Expanded(listing.Get).
						Style(s.Width(s.Fill), s.Height(44), s.Align(s.Center), s.Radius(phoneRadius), s.Overflow(s.Clip), s.Background(theme.Paper), s.BorderWidth(1), s.BorderColor(theme.Line), edge).Children(func() {
						component.PlainWash()
						ui.Row().Style(s.Width(phoneCode-1), s.NoShrink(true), s.Justify(s.Center)).Children(func() {
							text(func() string { return picked.Get().Code }, theme.Text14, theme.Ink).Style(s.FontWeight(s.Semibold))
						})
						line()
						text(func() string { return hidden(picked.Get()) }, theme.Text15, theme.Ink).
							Style(s.FontWeight(s.Medium), s.Grow(1), s.Basis(0), s.MinWidth(0), s.SingleLine(true), s.PaddingLeft(phoneText-phoneCode))
						ui.Row().Style(s.Size(s.Px(44), s.Px(44)), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
							ui.Icon(arrow).Style(s.Size(s.Px(12), s.Px(12)), s.TextColor(theme.Ink))
						})
					})
				})
			})
			panel := s.Of(s.BorderWidth(1), s.BorderColor(theme.LoginMenuBorder))
			component.Dropdown(field, choosing, locales.PhoneCountry, ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: historyGap - 1},
				s.Of(panel, s.Width(regionWidth), s.Radius(theme.RadiusMd), s.Background(theme.LoginRegionBg), s.Padding(theme.Space4)), func() {
					ui.Column().Style(s.Gap(2)).Role(ui.RoleRadioGroup).Label(locales.PhoneCountry).FocusGroup(ui.Vertical).Children(func() {
						for _, o := range countries {
							row := component.Key(func() {
								if from.Peek() != o {
									from.Set(o)
									typed = component.OnlyDigits(phone.Peek(), o.len)
									phone.Set(typed)
									changed()
								}
								choosing.Set(false)
							}).Role(ui.RoleRadio).Checked(func() bool { return from.Get() == o }).Label(o.name)
							row.Style(s.Height(44), s.Align(s.Center), s.Justify(s.SpaceBetween), s.PaddingX(11)).Children(func() {
								component.PlainWash()
								text(func() string { return strings.TrimSuffix(o.name(), " "+o.code) }, theme.Text14, theme.Ink)
								text(o.code, theme.Text14, theme.Ink).Style(s.FontWeight(s.Medium))
							})
							if from.Peek() == o {
								row.AutoFocus()
							}
						}
					})
				})
			component.Dropdown(field, listing, locales.PhoneSaved, ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: historyGap, MatchWidth: true},
				s.Of(panel, s.Radius(9), s.Background(theme.LoginHistoryBg), s.Padding(5, 0, 5), s.Shadow(s.BoxShadow{Y: 4, Color: theme.LoginMenuShadow})), func() {
					high := func() float32 {
						if room().Height < historyTall {
							return historyShort
						}
						return historyRow
					}
					ui.Column().FocusGroup(ui.Vertical).Children(func() {
						ui.For(saved, func(r account.Remembered) account.Remembered { return r }, func(r account.Remembered) {
							on := func() bool { return picked.Get() == r.Phone }
							ui.Row().Style(s.Align(s.Center), s.Padding(0, 7, 0, 9), s.Dynamic(func() s.Attr { return s.Height(high()) })).Children(func() {
								// The avatar, the name, the number and the room around them choose alike.
								key := component.Key(func() {
									pick(r.Phone)
									listing.Set(false)
								})
								if now := picked.Peek(); r.Phone == now || now == none && r.Phone == last() {
									key.AutoFocus() // the keyboard starts in the list, on the number chosen
								}
								key.Label(func() string {
									if on() {
										return locales.PhoneSavedPicked(r.Name, masked(r.Phone))
									}
									return locales.PhoneSavedRow(r.Name, masked(r.Phone))
								}).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.AlignSelf(s.Stretch), s.Margin(2, 0), s.Align(s.Center), s.Padding(0, theme.Space8, 0, 6), s.Gap(10), s.Radius(5),
									s.Dynamic(func() s.Attr {
										if on() {
											return s.Background(theme.LoginHistoryOn)
										}
										return s.Of()
									})).Children(func() {
									component.PlainWash()
									avatar := r.Avatar
									ui.Row().AccessHidden(true).Style(s.Size(s.Px(38), s.Px(38)), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(theme.RadiusFull), s.Background(theme.LoginAvatarRing)).Children(func() {
										component.Avatar(36, func() *string { return &avatar })
									})
									ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
										text(r.Name, theme.Text15, theme.Ink).Style(s.SingleLine(true))
										text(masked(r.Phone), theme.Text12, theme.InkMuted).Style(s.FontSize(13), s.SingleLine(true))
									})
									ui.Icon(checkIcon).Style(s.Size(s.Px(16), s.Px(16)), s.NoShrink(true), s.TextColor(theme.LoginHistoryCheck)).Hidden(func() bool { return !on() })
								})
								// Removing is a key of its own, beside the one that chooses.
								component.Key(func() {
									removing.Set(r.Phone)
									askRemove.Set(true)
								}).Label(locales.PhoneRemove(r.Name)).Style(s.Size(s.Px(44), s.Px(44)), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
									component.OptionWash(func() s.Color { return theme.HoverOptionWashDanger }, s.Insets(theme.Space4), s.Radius(theme.RadiusFull))
									ui.Icon(closeIcon).Style(s.Size(s.Px(14), s.Px(14)), s.TextColor(theme.InkMuted), component.Feedback(false, s.TextColor(theme.Danger), s.TextColor(theme.Danger)))
								})
							})
							ui.Box().AccessHidden(true).Style(s.Height(1), s.MarginX(10), s.Background(theme.LoginHistoryLine))
						})
						component.Key(func() {
							other()
							listing.Set(false)
						}).Style(s.Height(44), s.MarginX(9), s.Align(s.Center), s.Justify(s.Center), s.Gap(theme.Space12)).Children(func() {
							component.PlainWash()
							ui.Icon(plusIcon).Style(s.Size(s.Px(12), s.Px(12)), s.TextColor(theme.Ink))
							text(locales.PhoneOther, theme.Text14, theme.Ink).Style(s.FontWeight(s.Medium))
						})
					})
				})

			ui.Column().Style(under).Children(func() {
				ui.Row().Style(s.MarginTop(theme.Space12), s.Gap(theme.Space8), s.Align(s.Start)).Children(func() {
					ui.Box().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
						refused := func() string {
							if wrong() {
								return locales.CodeInvalidCode()
							}
							return ""
						}
						in := component.TextInput(code, locales.SmsCode, refused, logIn)
						in.Style(s.Radius(phoneRadius))
						in.Keyboard(ui.KeyboardNumber).Autofill(ui.AutofillOneTimeCode).OnChange(func() {
							e.WrongCode.Set(false)
							code.Set(component.OnlyDigits(code.Peek(), codeLen))
							logIn() // once the code is whole
						})
					})
					send := component.SecondaryButton(component.Small, func() string {
						if n := wait(); n > 0 {
							return locales.ResendIn(n)
						}
						return locales.GetCode()
					}, func() {
						p := number()
						sentTo.Set(masked(p))
						e.Core.SendSmsCode(p.Full(), protocol.PurposeLogin)
					})
					send.Disabled(func() bool { return !phoneOK() || wait() > 0 || e.Account.Get().Busy }).Style(s.MinWidth(116), s.NoShrink(true), s.MarginTop(theme.Space4))
				})
				text(func() string { return locales.CodeSent(sentTo.Get()) }, theme.Text12, theme.InkMuted).Style(s.MarginTop(theme.Space4)).
					Hidden(func() bool { return sentTo.Get() == "" || wait() == 0 || wrong() })

				component.PrimaryButton(component.Normal, locales.LogIn, logIn).KeepFocus().Style(s.MarginTop(theme.Space16)).
					Disabled(func() bool { return !ready() })
				text(locales.CodeAutoLogIn, theme.Text12, theme.InkMuted).Style(s.AlignSelf(s.Center), s.MarginTop(theme.Space12), s.TextAlign(s.Center))

				// Shown whatever the device: the numbers are kept in the app's own
				// files, which are always there.
				ui.Row().Style(s.Wrap(true), s.Justify(s.SpaceBetween), s.Align(s.Center), s.GapX(theme.Space12)).Children(func() {
					ui.CheckboxBase(remember).Label(locales.PhoneRemember).Style(component.Hand, s.MinHeight(44), s.Align(s.Center), s.Gap(6)).Children(func() {
						checkBox(remember)
						text(locales.PhoneRemember, theme.Text12, theme.InkMuted)
					})
					component.Key(func() { askClear.Set(true) }).Style(s.MinHeight(44), s.Align(s.Center)).Hidden(func() bool { return len(saved()) == 0 }).Children(func() {
						component.OptionWash(func() s.Color { return theme.HoverOptionWashDanger }, s.Insets(theme.Space8, -theme.Space8))
						text(locales.PhoneClear, theme.Text12, theme.InkMuted)
					})
				})
			})
		}))
		ui.Column().Style(under).Children(func() { agreement(e) })
	})
}

var (
	upIcon   = icon("M6 13l5-5 5 5")
	plusIcon = icon("M11 4v14M4 11h14")
)

// checkBox is the square of a check box that follows on.
func checkBox(on *ui.Signal[bool]) {
	ui.Box().Style(s.Size(s.Px(14), s.Px(14)), s.NoShrink(true), s.Radius(theme.RadiusSm-1), s.BorderWidth(1), s.BorderColor(theme.InkMuted), s.Background(theme.Paper),
		s.Dynamic(func() s.Attr {
			if on.Get() {
				return s.Of(s.Background(theme.Ink), s.BorderColor(theme.Ink))
			}
			return s.Of()
		})).Children(func() {
		ui.Icon(checkIcon).Style(s.Size(s.Px(12), s.Px(12)), s.TextColor(theme.Paper)).Hidden(func() bool { return !on.Get() })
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
		checkBox(e.Agreed)
		ui.Row().Style(s.Wrap(true), s.GapX(theme.Space4)).Children(func() {
			text(locales.AgreeRead, theme.Text12, theme.InkMuted)
			text(locales.TermsOfService, theme.Text12, theme.Ink).Style(s.FontWeight(s.Semibold))
			text(locales.PrivacyPolicy, theme.Text12, theme.Ink).Style(s.FontWeight(s.Semibold))
		})
	})
}

var checkIcon = icon("M4 11l5 5 9-10")
