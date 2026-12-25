package page

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/account"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// Start shows while the core looks for a session (P01).
func Start() {
	ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center)).Children(logo)
}

// AfterStart is the page that follows Start, given the core's account: the
// guide for a user who has neither an account nor a nickname on this device.
func AfterStart(a account.Snapshot) core.Page {
	if a.State == account.SignedOut && a.Local.Name == "" {
		return core.PageGuide
	}
	return core.PageHome
}

// Guide is the first page of a new user (product doc §4.1): to log in, or to
// play on this device without an account.
func Guide(e Env) {
	agree := consent(e)
	scroll(func() {
		ui.Column().Style(s.Grow(1), s.Padding(theme.Space32, theme.Space20, 0)).Children(func() {
			text(locales.GuideWelcome, theme.Title22, theme.Ink).Style(s.TextAlign(s.Center))
			text(locales.GuideLine, theme.Text14, theme.InkMuted).Style(s.MarginTop(theme.Space8), s.TextAlign(s.Center))
			ui.Column().Style(s.Grow(1), s.Justify(s.Center), s.PaddingY(theme.Space24)).Children(logo)
			choice := func(title, note func() string, to core.Page) {
				component.Pressable(func() { agree(func() { e.Open(to, "") }) }).Label(title).Style(s.MarginBottom(theme.Space12)).Children(func() {
					ui.Row().Style(component.Sink, s.Grow(1), s.Padding(theme.Space16, theme.Space20), s.Align(s.Center), s.Gap(theme.Space12), s.Radius(theme.RadiusMd),
						s.BorderWidth(theme.TicketBorder), s.BorderColor(theme.LineCard), s.Background(theme.Paper), s.Shadow(theme.ShadowCard)).Children(func() {
						ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(theme.Space4)).Children(func() {
							text(title, theme.Title18, theme.Ink)
							text(note, theme.Text12, theme.InkMuted)
						})
						ui.Icon(nextIcon).Style(s.Size(s.Px(theme.RowArrow), s.Px(theme.RowArrow)), s.NoShrink(true), s.TextColor(theme.Ink))
					})
				})
			}
			choice(locales.GuideLogIn, locales.GuideLogInNote, core.PageLogin)
			choice(locales.GuidePlay, locales.GuidePlayNote, core.PageProfileSetup)
			text(locales.GuideLater, theme.Text12, theme.InkMuted).Style(s.MarginY(theme.Space8), s.TextAlign(s.Center))
		})
		agreement(e)
	})
}
