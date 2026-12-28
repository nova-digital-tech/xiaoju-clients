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

// Xiangqi is the xiangqi page (P08): the rated entry, then free play and the
// game against the computer, whose settings (P10) open over it.
func Xiangqi(e Env) {
	hub(e, hubGame{
		id: "xiangqi", page: core.PageXiangqi, title: locales.PageXiangqi, rated: locales.XiangqiRated, ratedNote: locales.XiangqiRatedNote,
		saying: locales.ProverbXiangqi, of: func(r protocol.Ratings) protocol.Strength { return r.Xiangqi }, computer: true,
	})
}

// Jieqi is the jieqi page (P11): the rated entry and free play.
func Jieqi(e Env) {
	hub(e, hubGame{
		id: "jieqi", page: core.PageJieqi, title: locales.PageJieqi, rated: locales.JieqiRated, ratedNote: locales.JieqiRatedNote,
		saying: locales.ProverbJieqi, of: func(r protocol.Ratings) protocol.Strength { return r.Jieqi },
	})
}

// hubGame is what the pages of xiangqi and jieqi differ in.
type hubGame struct {
	id                      string    // the game of the mode page's argument
	page                    core.Page // this page, where log-in returns to
	title, rated, ratedNote func() string
	saying                  func() string
	of                      func(protocol.Ratings) protocol.Strength
	computer                bool // offers the game against the computer
}

func hub(e Env, g hubGame) {
	// play goes to a mode's page, which needs an account (product doc §4.5).
	play := func(mode string, title, why func() string) func() {
		login := ui.NewSignal(false)
		open := func() { e.Open(core.PageMode, g.id+"/"+mode) }
		loginSheet(login, component.AppOverlay, title, why, func() {
			e.LogIn(func() {
				e.Open(g.page, "")
				open()
			})
		})
		return e.online(login, open)
	}
	rated := play("rated", locales.LoginRatedTitle, locales.LoginRatedText)
	free := play("free", locales.LoginFreeTitle, locales.LoginFreeText)
	setup := ui.NewSignal(false)
	if g.computer {
		computerSheet(e, setup)
	}
	rest := hillsOver(false, theme.Space16)
	component.Header(g.title, e.Router.Back, nil)
	scroll(func() {
		ui.Column().Style(s.Grow(1), s.Padding(theme.Space24, theme.Space20, theme.Space16)).Children(func() {
			rateTicket(e, g, rated)
			section(locales.HubPractice).Style(s.MarginTop(theme.Space32))
			ui.Box().Style(s.Height(theme.RowLine), s.MarginTop(theme.Space8), s.Background(theme.Line))
			row(peopleIcon, locales.FreePlay, e.orDown(locales.FreePlayNote), free)
			if g.computer {
				row(gridIcon, locales.ComputerGame, locales.ComputerNote, func() { setup.Set(true) })
			}
			rest(ui.Column().Style(s.Grow(1)).Children(func() { proverb(g.saying) }))
		})
	})
}

// rateTicket is the rated entry, a ticket (入口票据卡, visual spec 3.2): the
// account's rank and score, and the best rank on its stub. Without an
// account there is an empty place for the badge and a hint to log in.
func rateTicket(e Env, g hubGame, onClick func()) {
	strength := func() protocol.Strength { return g.of(e.me().Ratings) }
	rank := func(level *int) string {
		if level == nil {
			return locales.Unrated()
		}
		return rankName(g.id, *level)
	}
	component.Pressable(onClick).Label(g.rated).Children(func() {
		ticketCard(func() float32 { return theme.TicketTopRow }).Children(func() {
			ui.Row().Style(s.Height(theme.TicketTopRow), s.PaddingLeft(theme.Space24), s.PaddingRight(theme.Space16), s.Align(s.Center), s.Gap(theme.Space20)).Children(func() {
				ui.Show(e.signedIn, func() {
					component.RankBadge(g.id, func() *int { return strength().Level }, theme.TicketMark)
				}, func() {
					ui.Box().Style(s.Size(s.Px(theme.TicketMark), s.Px(theme.TicketMark)), s.NoShrink(true)).Draw(drawEmptyMark)
				})
				ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(theme.Space4)).Children(func() {
					text(g.rated, theme.Title18, theme.Ink)
					text(e.orDown(g.ratedNote), theme.Text12, theme.InkMuted)
					ui.Row().Style(s.MarginTop(theme.Space8), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(theme.Space8)).Children(func() {
						ui.Show(e.signedIn, func() {
							text(func() string { return rank(strength().Level) }, theme.Text16, theme.Ink).Style(s.SingleLine(true))
							text(func() string {
								if score := strength().Score; score != nil {
									return locales.RatingScore(*score)
								}
								return ""
							}, theme.Title18, theme.Ink).Style(s.NoShrink(true))
						})
					})
				})
				ui.Icon(nextIcon).Style(s.Size(s.Px(theme.RowArrow), s.Px(theme.RowArrow)), s.NoShrink(true), s.TextColor(theme.Ink))
			})
			ui.Row().Style(s.Height(theme.TicketStub), s.PaddingX(theme.Space20), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
				text(func() string {
					if !e.signedIn() {
						return locales.RatingLogIn()
					}
					return locales.BestRank()
				}, theme.Text12, theme.InkMuted)
				text(func() string {
					if !e.signedIn() {
						return ""
					}
					return rank(strength().BestLevel)
				}, theme.Text12, theme.Ink)
			})
		})
	})
}

// drawEmptyMark is the dashed square in the place of the rank badge.
func drawEmptyMark(p *ui.Painter, r ui.Rect) {
	box := (&ui.Path{}).MoveTo(r.X, r.Y).LineTo(r.X+r.W, r.Y).LineTo(r.X+r.W, r.Y+r.H).LineTo(r.X, r.Y+r.H).Close()
	p.StrokePath(box.Dash(0, theme.TicketMarkDash, theme.TicketMarkGap), theme.RuleWidth, theme.InkMuted.Alpha(theme.TicketMarkOpacity))
}

var gridIcon = icon("M3 3h15v16H3z M8 3v16m5-16v16M3 8h15M3 14h15")
