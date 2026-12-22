package page

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// Home is the home page (P04): the account and the five entries.
func Home(e Env) {
	guest := func() bool { return e.me().Guest }
	menu := ui.NewSignal(false)
	savedLogin := ui.NewSignal(false)
	savedGuestSheet(savedLogin, component.AppOverlay, func() { e.LogIn(core.PageSavedGames) })

	scroll(func() {
		ui.Column().Style(s.Grow(1), s.Padding(theme.Space12, theme.Space20, theme.Space16)).Children(func() {
			ui.Row().Style(s.MinHeight(48), s.Align(s.Center), s.Gap(theme.Space8)).Children(func() {
				avatar := component.Pressable(func() { menu.Set(true) }).Label(locales.Account).Style(s.NoShrink(true)).Children(func() {
					accountAvatar(e).Style(component.Sink)
				})
				accountMenu(e, avatar, menu)
				ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(theme.Space4)).Children(func() {
					text(func() string { return shownName(e.me().Name, e.me().Guest) }, theme.Text16, theme.Ink).Style(s.FontWeight(s.Semibold), s.SingleLine(true))
					ui.Show(func() bool { return !guest() }, func() {
						ui.Row().Style(s.Align(s.Center), s.Gap(theme.Space4)).Children(func() {
							rank(e, "象", theme.SealRed, "xiangqi", func(r protocol.Ratings) protocol.Strength { return r.Xiangqi })
							ui.Box().Style(s.Width(theme.Space8))
							rank(e, "揭", theme.Ink, "jieqi", func(r protocol.Ratings) protocol.Strength { return r.Jieqi })
						})
					})
				})
				ui.Show(guest, func() {
					component.SecondaryButton(component.Small, locales.LogIn, func() { e.Open(core.PageLogin, "") }).Style(s.NoShrink(true))
				})
				// The second way into the account menu, which the avatar alone does not show.
				component.Pressable(func() { menu.Set(true) }).Label(locales.Account).Style(s.Size(s.Px(44), s.Px(44)), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Row().Style(component.Sink, s.Size(s.Px(34), s.Px(34)), s.Radius(theme.RadiusFull), s.Background(theme.Paper),
						s.BorderWidth(1), s.BorderColor(theme.BtnSecondaryBorder), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						ui.Icon(slidersIcon).Style(s.Size(s.Px(22), s.Px(22)), s.TextColor(theme.Ink))
					})
				})
			})

			section(locales.HomePlay).Style(s.Margin(theme.Space16, 0, theme.Space8))
			// The pieces of the game page, in the default skin: the home page has no skin.
			king := board.Cell{Piece: rules.Piece{Color: rules.Red, Kind: rules.King}}
			card(locales.PageXiangqi, locales.HomeXiangqiNote, king, e, func(r protocol.Ratings) protocol.Strength { return r.Xiangqi }, func() { e.Open(core.PageXiangqi, "") })
			card(locales.PageJieqi, locales.HomeJieqiNote, board.Cell{Piece: rules.Piece{Color: rules.Black}, Dark: true}, e, func(r protocol.Ratings) protocol.Strength { return r.Jieqi }, func() { e.Open(core.PageJieqi, "") })

			row(peopleIcon, locales.PageFriend, locales.HomeFriendNote, func() { e.Open(core.PageFriend, "") })
			row(editIcon, locales.HomeEditor, locales.HomeEditorNote, func() {
				_ = e.Core.OpenEditor("") // only a position carried in can fail to parse
				e.Open(core.PageGame, EditorArg)
			})
			ui.Row().Style(rowLook).Children(func() {
				rowTitle(bookIcon, locales.HomeGames)
				rowLink(locales.HomeRecords, func() { OpenRecords(e) })
				ui.Box().Style(s.Size(s.Px(1), s.Px(18)), s.Background(theme.InkMuted))
				rowLink(locales.HomeSavedGames, func() {
					if guest() {
						savedLogin.Set(true)
					} else {
						e.Open(core.PageSavedGames, "")
					}
				}).Style(s.PaddingRight(0))
			})

			proverb(locales.Proverb)
		})
	})
}

// proverb is the saying at the foot of a page, pushed to the bottom.
func proverb(saying func() string) {
	ui.Box().Style(s.Grow(1), s.MinHeight(theme.Space16))
	ui.Row().Style(s.AlignSelf(s.Center), s.Align(s.Center), s.Gap(theme.Space16)).Children(func() {
		ui.Box().Style(s.Size(s.Px(theme.ProverbRule), s.Px(theme.RuleWidth)), s.Background(theme.BtnSecondaryBorder))
		text(saying, theme.Kai16, theme.Ink).Style(s.LetterSpacing(3), s.TextAlign(s.Center))
		ui.Box().Style(s.Size(s.Px(theme.ProverbRule), s.Px(theme.RuleWidth)), s.Background(theme.BtnSecondaryBorder))
	})
	text(locales.ProverbLabel, theme.Text10, theme.InkMuted).Style(s.AlignSelf(s.Center), s.FontWeight(s.Regular))
}

// section is a section's title after a short rule.
func section(label func() string) ui.Element {
	return ui.Row().Style(s.Align(s.Center), s.Gap(theme.Space8)).Children(func() {
		ui.Box().Style(s.Size(s.Px(theme.SectionRule), s.Px(theme.RuleWidth)), s.Background(theme.InkMuted))
		text(label, theme.Text12, theme.InkMuted).Style(s.LetterSpacing(4))
	})
}

// seal is a game's seal (象, 揭) as side wide, with its character in textStyle
// at size.
func seal(side float32, mark string, c s.Color, textStyle theme.TextStyle, size float32) ui.Element {
	return ui.Box().Style(s.Size(s.Px(side), s.Px(side)), s.NoShrink(true), s.Rotate(theme.SealTilt), s.Align(s.Center), s.Justify(s.Center)).Draw(func(p *ui.Painter, r ui.Rect) {
		// the outline of the draft's small seal, on its 20-unit square: sides a little uneven
		pts := [...][2]float32{{2, 1.7}, {10, 1.1}, {15.6, 1.5}, {18.5, 4.6}, {18.8, 10}, {18.1, 18.4}, {10, 18.9}, {1.6, 18.2}, {1.2, 10}}
		path := &ui.Path{}
		for i, pt := range pts {
			x, y := r.X+pt[0]*r.W/20, r.Y+pt[1]*r.H/20
			if i == 0 {
				path.MoveTo(x, y)
			} else {
				path.LineTo(x, y)
			}
		}
		p.FillPath(path.Close(), c)
	}).Children(func() {
		text(mark, textStyle, theme.BtnText).Style(s.FontSize(size), s.LineHeight(size+1), s.FontWeight(s.Bold))
	})
}

// rank is a game's small seal and the account's rank in it, 未定级 before one
// (visual spec: 首页账户区 shows no badge).
func rank(e Env, mark string, c s.Color, game string, of func(protocol.Ratings) protocol.Strength) {
	seal(16, mark, c, theme.Kai12, 11)
	text(func() string {
		if l := of(e.me().Ratings).Level; l != nil {
			return rankName(game, *l)
		}
		return locales.Unrated()
	}, theme.Text12, theme.Ink).Style(s.FontWeight(s.Semibold), s.SingleLine(true))
}

// accountAvatar is the account's avatar on the home page and in its menu.
func accountAvatar(e Env) ui.Element {
	return framedAvatar(theme.AccountAvatar, theme.AccountFrame, func() *string { return e.me().Avatar })
}

// framedAvatar is an avatar in its wooden ring, frame wide inside the border.
func framedAvatar(diameter, frame float32, avatar func() *string) ui.Element {
	return ui.Box().Style(s.Padding(frame), s.NoShrink(true), s.Radius(theme.RadiusFull), s.BorderWidth(theme.AccountFrameBorder), s.BorderColor(theme.WoodLine), s.Background(theme.BoardWoodDark)).Children(func() {
		component.Avatar(diameter, avatar)
	})
}

// card is the entry of xiangqi or jieqi, with the player's rating on its stub.
// shortcut: the stub shows the score without the rank (rankName); add it with the rating pages.
func card(title, note func() string, mark board.Cell, e Env, of func(protocol.Ratings) protocol.Strength, onClick func()) {
	ticket(title, note, func() { component.Piece(cardPiece, skin.Of(""), mark) }, func() string {
		if e.me().Guest {
			return locales.GuestNoRating()
		}
		return locales.RatingNow()
	}, func() string {
		me := e.me()
		if me.Guest {
			return ""
		}
		if score := of(me.Ratings).Score; score != nil {
			return locales.RatingScore(*score)
		}
		return locales.Unrated()
	}, onClick)
}

// ticket is an entry ticket (入口票据卡, visual spec 3.2): mark, the title and
// a note above the dashed line, and two texts on the stub below it.
func ticket(title, note func() string, mark func(), stubLeft, stubRight func() string, onClick func()) {
	component.Pressable(onClick).Label(title).Style(s.MarginBottom(theme.Space12)).Children(func() {
		ui.Column().Style(component.Sink, s.Grow(1), s.Radius(theme.RadiusMd), s.BorderWidth(theme.TicketBorder), s.BorderColor(theme.LineCard),
			s.Background(theme.Paper), s.Shadow(theme.ShadowCard)).Draw(notches(theme.TicketTop)).Children(func() {
			ui.Row().Style(s.Height(theme.TicketTop), s.PaddingLeft(theme.Space24), s.PaddingRight(theme.Space16), s.Align(s.Center), s.Gap(theme.Space24)).Children(func() {
				mark()
				ui.Column().Style(s.Grow(1), s.Basis(0), s.Gap(theme.Space4)).Children(func() {
					text(title, theme.Title18, theme.Ink)
					text(note, theme.Text12, theme.InkMuted)
				})
				ui.Icon(nextIcon).Style(s.Size(s.Px(16), s.Px(16)), s.TextColor(theme.Ink))
			})
			ui.Row().Style(s.Height(theme.TicketStub), s.PaddingX(theme.Space20), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
				text(stubLeft, theme.Text12, theme.InkMuted)
				text(stubRight, theme.Text12, theme.Ink)
			})
		})
	})
}

// notches draws the dashed line at the top of a ticket's stub, top below the
// inside of its border, and cuts its ends.
func notches(top float32) func(p *ui.Painter, r ui.Rect) {
	return func(p *ui.Painter, r ui.Rect) {
		const n = theme.TicketNotch
		y := r.Y + theme.TicketBorder + top // the top of the stub
		p.StrokePath((&ui.Path{}).MoveTo(r.X+theme.TicketInset, y).LineTo(r.X+r.W-theme.TicketInset, y).Dash(0, theme.TicketDash, theme.TicketDash), theme.RuleWidth, theme.BtnSecondaryBorder)
		p.Clip(r, theme.RadiusMd, func() {
			for _, x := range []float32{r.X, r.X + r.W} {
				cut := ui.Rect{X: x - n, Y: y - n, W: 2 * n, H: 2 * n}
				p.Fill(cut, theme.Page, n)
				p.Border(cut, theme.LineCard, theme.TicketBorder, n)
			}
		})
	}
}

// cardPiece is how large the piece of a card is.
const cardPiece = 48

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
	nextIcon    = icon("M8 5l6 6-6 6")
	peopleIcon  = icon("M3 19q0-6 6-6t6 6m-2-14a3 3 0 1 1-6 0a3 3 0 0 1 6 0m2 6q5 0 5 5")
	editIcon    = icon("M2 18l2-5L15 2l4 4L8 17z M4 13l4 4")
	slidersIcon = icon("M4 8h5m4 0h5M4 14h2m4 0h8M11 6.5a1.5 1.5 0 1 0 .01 0M8 12.5a1.5 1.5 0 1 0 .01 0")
	bookIcon    = icon("M3 3h7q2 0 2 2 0-2 2-2h5v15h-5q-2 0-2 2 0-2-2-2H3zM12 5v14")
)
