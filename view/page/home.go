package page

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// Home is the home page (P04): the account and the five entries. Until the
// pages behind them are built, the entries say so; the one of xiangqi leads to
// the settings of a game against the computer meanwhile.
func Home(e Env) {
	c := ui.Current()
	closed := func() { component.ShowToast(c, locales.NotOpen()) }
	guest := func() bool { return e.me().Guest }
	setup := ui.NewSignal(false)
	computerSheet(e, setup)

	scroll(func() {
		ui.Column().Style(s.Grow(1), s.Padding(theme.Space12, theme.Space20, theme.Space16)).Children(func() {
			ui.Row().Style(s.MinHeight(48), s.Align(s.Center), s.Gap(theme.Space8)).Children(func() {
				ui.Box().Style(s.Padding(3), s.NoShrink(true), s.Radius(theme.RadiusFull), s.BorderWidth(1), s.BorderColor(theme.WoodLine), s.Background(theme.BoardWoodDark)).Children(func() {
					component.Avatar(38, func() *string { return e.me().Avatar })
				})
				text(func() string { return e.me().Name }, theme.Text16, theme.Ink).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.SingleLine(true))
				ui.Show(guest, func() {
					component.SecondaryButton(component.Small, locales.LogIn, func() { e.Open(core.PageLogin, "") }).Style(s.NoShrink(true))
				})
			})

			ui.Row().Style(s.Align(s.Center), s.Gap(theme.Space8), s.Margin(theme.Space16, 0, theme.Space8)).Children(func() {
				ui.Box().Style(s.Size(s.Px(20), s.Px(1)), s.Background(theme.InkMuted))
				text(locales.HomePlay, theme.Text12, theme.InkMuted).Style(s.LetterSpacing(4))
			})
			shanting := theme.Skins["shanting"]
			card(locales.PageXiangqi, locales.HomeXiangqiNote, "帥", shanting.PieceRed, e, func(r protocol.Ratings) protocol.Strength { return r.Xiangqi }, func() { setup.Set(true) })
			card(locales.PageJieqi, locales.HomeJieqiNote, "", theme.PieceHiddenBlack, e, func(r protocol.Ratings) protocol.Strength { return r.Jieqi }, closed)

			row(peopleIcon, locales.PageFriend, locales.HomeFriendNote, closed)
			row(editIcon, locales.HomeEditor, locales.HomeEditorNote, closed)
			ui.Row().Style(rowLook).Children(func() {
				rowTitle(bookIcon, locales.HomeGames)
				rowLink(locales.HomeRecords, closed)
				ui.Box().Style(s.Size(s.Px(1), s.Px(18)), s.Background(theme.InkMuted))
				rowLink(locales.HomeSavedGames, closed).Style(s.PaddingRight(0))
			})

			ui.Box().Style(s.Grow(1), s.MinHeight(theme.Space16))
			text(locales.Proverb, theme.Kai16, theme.InkMuted).Style(s.AlignSelf(s.Center), s.LetterSpacing(1), s.TextAlign(s.Center))
			text(locales.ProverbLabel, theme.Text10, theme.InkMuted).Style(s.AlignSelf(s.Center), s.FontWeight(s.Regular))
		})
	})
}

const (
	cardTop  = 92 // the part of a card above its dashed line
	cardStub = 36
	notch    = 8 // the radius of the cuts at the ends of the dashed line
)

// card is the entry of xiangqi or jieqi, a ticket (入口票据卡, visual spec 3.2)
// with the player's rating on its stub.
// shortcut: the stub shows the score without the rank, whose names are in no catalog yet.
func card(title, note func() string, glyph string, ink s.Color, e Env, of func(protocol.Ratings) protocol.Strength, onClick func()) {
	component.Pressable(onClick).Label(title).Style(s.MarginBottom(theme.Space12)).Children(func() {
		ui.Column().Style(component.Sink, s.Grow(1), s.Radius(theme.RadiusMd), s.BorderWidth(1), s.BorderColor(theme.LineCard),
			s.Background(theme.Paper), s.Shadow(theme.ShadowCard)).Draw(drawNotches).Children(func() {
			ui.Row().Style(s.Height(cardTop), s.PaddingLeft(theme.Space24), s.PaddingRight(theme.Space16), s.Align(s.Center), s.Gap(theme.Space24)).Children(func() {
				piece(glyph, ink)
				ui.Column().Style(s.Grow(1), s.Basis(0), s.Gap(theme.Space4)).Children(func() {
					text(title, theme.Title18, theme.Ink)
					text(note, theme.Text12, theme.InkMuted)
				})
				ui.Icon(nextIcon).Style(s.Size(s.Px(16), s.Px(16)), s.TextColor(theme.Ink))
			})
			ui.Row().Style(s.Height(cardStub), s.PaddingX(theme.Space20), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
				text(func() string {
					if e.me().Guest {
						return locales.GuestNoRating()
					}
					return locales.RatingNow()
				}, theme.Text12, theme.InkMuted)
				text(func() string {
					me := e.me()
					if me.Guest {
						return ""
					}
					if score := of(me.Ratings).Score; score != nil {
						return locales.RatingScore(*score)
					}
					return locales.Unrated()
				}, theme.Text12, theme.Ink)
			})
		})
	})
}

// drawNotches draws the dashed line above a card's stub and cuts its ends.
func drawNotches(p *ui.Painter, r ui.Rect) {
	y := r.Y + cardTop
	p.StrokePath((&ui.Path{}).MoveTo(r.X+14, y).LineTo(r.X+r.W-14, y).Dash(0, 4, 4), 1, theme.BtnSecondaryBorder)
	p.Clip(r, theme.RadiusMd, func() {
		for _, x := range []float32{r.X, r.X + r.W} {
			cut := ui.Rect{X: x - notch, Y: y - notch, W: 2 * notch, H: 2 * notch}
			p.Fill(cut, theme.Page, notch)
			p.Border(cut, theme.LineCard, 1, notch)
		}
	})
}

// piece is the mark of a card: a piece with its character, or face down
// without one.
func piece(glyph string, ink s.Color) {
	const size = 48
	ui.Row().AccessHidden(true).Style(s.Size(s.Px(size), s.Px(size)), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
		s.Radius(theme.RadiusFull), s.Shadow(theme.ShadowPiece)).Draw(func(p *ui.Painter, r ui.Rect) {
		p.FillRadialGradient(r, ui.RadialGradient{Stops: []ui.GradientStop{{Color: theme.BoardWoodLight}, {Color: theme.BoardWoodDark, At: 1}}}, size/2)
		width := float32(1)
		if glyph == "" {
			width = 4
		}
		p.Border(ui.Rect{X: r.X + 5, Y: r.Y + 5, W: r.W - 10, H: r.H - 10}, ink, width, size/2)
	}).Children(func() {
		// The character scales with the piece and is outside the type scale.
		ui.Text(glyph).Style(component.Font(theme.FamilyKai), s.FontSize(size*0.5), s.FontWeight(s.Medium), s.TextColor(ink))
	})
}

var rowLook = s.Of(s.Height(52), s.Align(s.Center), s.BorderWidth(0, 0, 1), s.BorderColor(theme.Line))

// row is an entry in the list below the cards.
func row(icon *ui.SVG, title, note func() string, onClick func()) {
	component.Pressable(onClick).Label(title).Style(rowLook).Children(func() {
		ui.Row().Style(component.Sink, s.Grow(1), s.Align(s.Center), s.Gap(theme.Space12)).Children(func() {
			rowTitle(icon, title)
			text(note, theme.Text12, theme.InkMuted)
			ui.Icon(nextIcon).Style(s.Size(s.Px(16), s.Px(16)), s.TextColor(theme.Ink))
		})
	})
}

func rowTitle(icon *ui.SVG, title func() string) {
	ui.Row().Style(s.Grow(1), s.Align(s.Center), s.Gap(theme.Space12), s.PaddingLeft(theme.Space4)).Children(func() {
		ui.Icon(icon).Style(s.Size(s.Px(22), s.Px(22)), s.TextColor(theme.Ink))
		text(title, theme.Text16, theme.Ink).Style(s.SingleLine(true))
	})
}

// rowLink is one of the two entries at the right of 「我的对局」.
func rowLink(label func() string, onClick func()) ui.Element {
	return component.Pressable(onClick).Style(s.Height(44), s.PaddingX(theme.Space8)).Children(func() {
		text(label, theme.Text14, theme.Ink).Style(component.Sink, s.FontWeight(s.Semibold), s.NoWrap(true))
	})
}

var (
	nextIcon   = icon("M8 5l6 6-6 6")
	peopleIcon = icon("M3 19q0-6 6-6t6 6m-2-14a3 3 0 1 1-6 0a3 3 0 0 1 6 0m2 6q5 0 5 5")
	editIcon   = icon("M2 18l2-5L15 2l4 4L8 17z M4 13l4 4")
	bookIcon   = icon("M3 3h7q2 0 2 2 0-2 2-2h5v15h-5q-2 0-2 2 0-2-2-2H3zM12 5v14")
)
