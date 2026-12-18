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
		id: "xiangqi", page: core.PageXiangqi, mark: "象", markColor: theme.SealRed, title: locales.PageXiangqi, rated: locales.XiangqiRated, ratedNote: locales.XiangqiRatedNote,
		saying: locales.ProverbXiangqi, of: func(r protocol.Ratings) protocol.Strength { return r.Xiangqi }, computer: true,
	})
}

// Jieqi is the jieqi page (P11): the rated entry and free play.
func Jieqi(e Env) {
	hub(e, hubGame{
		id: "jieqi", page: core.PageJieqi, mark: "揭", markColor: theme.Ink, title: locales.PageJieqi, rated: locales.JieqiRated, ratedNote: locales.JieqiRatedNote,
		saying: locales.ProverbJieqi, of: func(r protocol.Ratings) protocol.Strength { return r.Jieqi },
	})
}

// hubGame is what the pages of xiangqi and jieqi differ in.
type hubGame struct {
	id                      string    // the game of the mode page's argument
	page                    core.Page // this page, where log-in returns to
	mark                    string    // the character of the game's seal
	markColor               s.Color
	title, rated, ratedNote func() string
	saying                  func() string
	of                      func(protocol.Ratings) protocol.Strength
	computer                bool // offers the game against the computer
}

func hub(e Env, g hubGame) {
	login := ui.NewSignal(false)
	guestRatingSheet(e, login, g.page)
	setup := ui.NewSignal(false)
	if g.computer {
		computerSheet(e, setup)
	}
	component.Header(g.title, e.Router.Back, nil)
	scroll(func() {
		ui.Column().Style(s.Grow(1), s.Padding(theme.Space24, theme.Space20, theme.Space16)).Children(func() {
			rateTicket(e, g, func() {
				// A guest takes no part in rated play (product doc §4.5).
				if e.me().Guest {
					login.Set(true)
				} else {
					e.Open(core.PageMode, g.id+"/rated")
				}
			})
			section(locales.HubPractice).Style(s.MarginTop(theme.Space32))
			ui.Box().Style(s.Height(theme.RowLine), s.MarginTop(theme.Space8), s.Background(theme.Line))
			row(peopleIcon, locales.FreePlay, locales.FreePlayNote, func() { e.Open(core.PageMode, g.id+"/free") })
			if g.computer {
				row(gridIcon, locales.ComputerGame, locales.ComputerNote, func() { setup.Set(true) })
			}
			proverb(g.saying)
		})
	})
}

// rateTicket is the rated entry, a ticket (入口票据卡, visual spec 3.2): the
// account's rank and score, and the best rank on its stub. A guest sees an
// empty place for the badge and is told to log in.
// shortcut: an account sees the game's seal where the draft has the rank badge; put the badge (E17) there.
func rateTicket(e Env, g hubGame, onClick func()) {
	strength := func() protocol.Strength { return g.of(e.me().Ratings) }
	guest := func() bool { return e.me().Guest }
	rank := func(level *int) string {
		if level == nil {
			return locales.Unrated()
		}
		return rankName(g.id, *level)
	}
	component.Pressable(onClick).Label(g.rated).Children(func() {
		ui.Column().Style(component.Sink, s.Grow(1), s.Radius(theme.RadiusMd), s.BorderWidth(theme.TicketBorder), s.BorderColor(theme.LineCard),
			s.Background(theme.Paper), s.Shadow(theme.ShadowCard)).Draw(notches(theme.TicketTopRow)).Children(func() {
			ui.Row().Style(s.Height(theme.TicketTopRow), s.PaddingLeft(theme.Space24), s.PaddingRight(theme.Space16), s.Align(s.Center), s.Gap(theme.Space20)).Children(func() {
				ui.Show(guest, func() {
					ui.Box().Style(s.Size(s.Px(theme.TicketMark), s.Px(theme.TicketMark)), s.NoShrink(true)).Draw(drawEmptyMark)
				})
				ui.Show(func() bool { return !guest() }, func() {
					seal(theme.TicketMark, g.mark, g.markColor, theme.Kai16, theme.TicketSealText)
				})
				ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(theme.Space4)).Children(func() {
					text(g.rated, theme.Title18, theme.Ink)
					text(g.ratedNote, theme.Text12, theme.InkMuted)
					ui.Row().Style(s.MarginTop(theme.Space8), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(theme.Space8)).Children(func() {
						ui.Show(guest, func() { text(locales.Guest, theme.Text14, theme.InkMuted) })
						ui.Show(func() bool { return !guest() }, func() {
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
					if guest() {
						return locales.GuestNoRating()
					}
					return locales.BestRank()
				}, theme.Text12, theme.InkMuted)
				text(func() string {
					if guest() {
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

// guestRatingSheet tells a guest who chose rated play to log in, and why (P33),
// with the way to the log-in page, after which the user comes back to this
// page, back.
func guestRatingSheet(e Env, open *ui.Signal[bool], back core.Page) {
	component.Sheet(open, locales.GuestRatingTitle, func() {
		ui.Column().Style(s.PaddingTop(theme.Space20), s.Gap(theme.Space20)).Children(func() {
			text(locales.GuestRatingText, theme.Text14, theme.InkMuted).Style(s.AlignSelf(s.Center), s.TextAlign(s.Center))
			component.PrimaryButton(component.Normal, locales.LogInOrSignUp, func() {
				if open.Peek() { // pressed already; the sheet is sliding out
					open.Set(false)
					e.LogIn(back)
				}
			})
		})
	})
}

var gridIcon = icon("M3 3h15v16H3z M8 3v16m5-16v16M3 8h15M3 14h15")
