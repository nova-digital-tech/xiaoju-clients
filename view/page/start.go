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

// Guide is the page of the first start (P01): the logo over a scene, the two ways
// on, and the agreements. Its sizes follow the window's height as the visual
// draft's guidePage does, from 548 up to 840.
func Guide(e Env) {
	agree := consent(e)
	size := pageRoom()
	grown := func() float32 { return clamp((size().Height-homeLeast)/292, 0, 1) }
	by := func(of func(f float32) s.Attr) s.Attr { return s.Dynamic(func() s.Attr { return of(grown()) }) }
	way := func(b ui.Element, note func() string, under float32) {
		b.Style(s.Width(s.Fill), by(func(f float32) s.Attr { return s.Height(46 + 8*f) }))
		text(note, theme.Text12, theme.InkMuted).Style(s.TextAlign(s.Center), s.MarginTop(theme.Space8), by(func(f float32) s.Attr { return s.MarginBottom(under + 15*f) }))
	}
	scroll(func() {
		ui.Column().Style(s.Grow(1), s.Align(s.Center), by(func(f float32) s.Attr { return s.PaddingTop(30 + 42*f) })).Children(func() {
			ui.Image(logoImage).AccessHidden(true).Style(s.NoShrink(true), by(func(f float32) s.Attr { return s.Size(s.Px(76+36*f), s.Px(76+36*f)) }))
			ui.Image(wordmark).Label("小J对弈").Style(s.NoShrink(true), s.Size(s.Px(106.4), s.Px(34.7)), s.MarginTop(theme.Space12))
			text(locales.GuideLine, theme.Text14, theme.Ink).Style(s.FontSize(15), s.FontWeight(s.Medium), s.MarginTop(theme.Space12), s.TextAlign(s.Center))
			// The scene runs out at its top and bottom into the page.
			ui.Box().Style(s.Grow(1), s.Width(s.Fill), s.MaxWidth(theme.HomeColumn+2*theme.Space20), s.MinHeight(theme.GuideScene), s.MarginY(theme.Space8)).Children(func() {
				landscape(sceneWifi).Style(s.Position(s.Absolute), s.Insets(0)).Mask(ui.Mask{Image: ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
					{Color: theme.Ink.Alpha(0)}, {Color: theme.Ink, At: 0.3}, {Color: theme.Ink, At: 0.68}, {Color: theme.Ink.Alpha(0), At: 1}}}})
				ui.Show(func() bool { return e.Link.Get().Down }, func() {
					ui.Row().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(0), s.Justify(s.Center)).Children(func() {
						text(locales.GuideOffline, theme.Text12, theme.Paper).Style(s.FontSize(13), s.FontWeight(s.Medium), s.Padding(theme.Space4, theme.Space16),
							s.Radius(theme.RadiusFull), s.Background(theme.Ink), s.TextAlign(s.Center))
					})
				})
			})
			column(func() {
				ui.Column().Style(s.PaddingX(theme.Space20)).Children(func() {
					way(component.PrimaryButton(component.Normal, locales.LogInOrSignUp, func() { agree(func() { e.Open(core.PageLogin, "") }) }), locales.GuideLogInNote, 9)
					way(component.SecondaryButton(component.Normal, locales.GuidePlay, func() { agree(func() { e.Open(core.PageProfileSetup, "") }) }), locales.GuidePlayNote, 0)
				})
			}).Style(s.Grow(0))
		})
		agreement(e)
	})
}
