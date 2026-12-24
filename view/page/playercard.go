package page

import (
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core/chat"
	"github.com/nova-digital-tech/xiaoju-clients/core/online"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// playerCard is the card 棋手资料 while the core has one open: the player's
// avatar, nickname, rank with its badge (none for a guest), and the record in
// this game's kind; on the opponent's card, blocking and, in a matched game,
// reporting (product doc §11.1). It lies in the middle of the window, or in a
// wide one between the plates of the left panel and in its scale, with nothing
// dimmed. The game goes on under it, and its end closes it. A press outside
// closes it and reaches nothing. It returns whether the card is open.
func playerCard(e Env, game *ui.Signal[online.Snapshot], layout func() gameLayout, muteText, reportText func() string, mute, report func()) func() bool {
	wide := func() bool { return layout().band == bandWide }
	open := ui.NewSignal(false)
	// card is the open one, and stays while it fades out.
	card := ui.NewSignal[*chat.Card](nil)
	ui.Watch(func() *chat.Card { return e.Chat.Get().Card }, func(now, _ *chat.Card) {
		if now != nil {
			card.Set(now)
		}
		open.Set(now != nil)
	})
	hide := func() {
		if e.Chat.Peek().Card != nil {
			e.Core.HidePlayer()
		}
	}
	ui.Watch(open.Get, func(now, before bool) {
		if !now && before {
			hide()
		}
	})
	ui.Watch(func() bool { return game.Get().Over }, func(now, _ bool) {
		if now {
			open.Set(false)
		}
	})
	ui.OnCleanup(hide)

	look := func() skin.PlayerCard { return e.Skin.Get().PlayerCard }
	ink := func(of func(skin.PlayerCard) s.Color) s.Attr {
		return s.Dynamic(func() s.Attr { return s.TextColor(of(look())) })
	}
	stacked := func() bool { return wide() && e.Skin.Get().Stacked }
	c := ui.Current()
	safe := c.SafeArea()
	// In a low window the card is smaller, and then scrolls.
	low := func() bool {
		return !wide() && layout().h < theme.PlayerCardLow
	}
	who := func() rules.Color {
		g := game.Get()
		if c := card.Get(); c != nil && g.Players[rules.Black].ID == c.ID {
			return rules.Black
		}
		return rules.Red
	}
	// The game's picture of the player shows until the profile came.
	player := func() online.Player { return game.Get().Players[who()] }
	mine := func() bool { return who() == game.Get().You }
	guest := func() bool {
		c := card.Get()
		return player().Guest || c != nil && c.Profile != nil && c.Profile.Guest
	}
	rating := func() *protocol.PublicRating {
		c := card.Get()
		if c == nil || c.Profile == nil {
			return nil
		}
		if game.Get().Game == online.GameJieqi {
			return &c.Profile.Ratings.Jieqi
		}
		return &c.Profile.Ratings.Xiangqi
	}
	frame := func() float32 {
		if low() {
			return theme.PlayerCardFrameLow
		}
		return theme.PlayerCardFrame
	}
	gap := func(high, less float32) {
		ui.Box().Style(s.NoShrink(true), s.Dynamic(func() s.Attr {
			if low() {
				return s.Height(less)
			}
			return s.Height(high)
		}))
	}

	avatar := func() {
		row := ui.Row().Style(s.NoShrink(true), s.Justify(s.Center), s.Align(s.Center), s.Dynamic(func() s.Attr { return s.Height(frame()) }))
		paint(row, func() skin.PlayerCard { frame(); return look() }, func(p *ui.Painter, r ui.Rect, k skin.PlayerCard) {
			component.DrawCardAvatar(p, r.X+r.W/2, r.Y+r.H/2, r.H/2, k)
		})
		row.Children(func() {
			ui.Box().Children(func() {
				component.AvatarSized(func() float32 { return frame() - 2*theme.PlayerCardRim }, func() *string { a := player().Avatar; return &a })
				paint(ui.Box().AccessHidden(true).Style(s.Position(s.Absolute), s.Insets(0)), look, component.DrawCardRing)
			})
		})
	}
	rank := func() {
		ui.Row().Style(s.NoShrink(true), s.Height(theme.PlayerCardRank), s.Align(s.Center), s.Justify(s.Center), s.Gap(theme.Space4)).Children(func() {
			say := func(what func() string) {
				ui.Text(what).Style(component.TextStyle(theme.PlayerCardRankText), s.SingleLine(true), ink(func(k skin.PlayerCard) s.Color { return k.Rank }))
			}
			ui.Show(guest, func() { say(locales.Guest) }, func() {
				component.RankBadge(ui.Untrack(func() string { return game.Get().Game }), func() *int {
					if l := player().Level; l > 0 {
						return &l
					}
					return nil
				}, theme.PlayerCardBadge)
				say(func() string {
					if l := player().Level; l > 0 {
						return rankName(game.Get().Game, l)
					}
					return locales.Unrated()
				})
			})
		})
	}
	counts := func() {
		row := ui.Row().Style(s.NoShrink(true), s.Height(theme.PlayerCardCounts), s.PaddingX(theme.PlayerCardColumns))
		paint(row, look, func(p *ui.Painter, r ui.Rect, k skin.PlayerCard) {
			for i := 1; i < 4; i++ {
				x := r.X + theme.PlayerCardColumns + (r.W-2*theme.PlayerCardColumns)*float32(i)/4
				p.Line(x, r.Y+theme.Space4, x, r.Y+theme.Space4+theme.PlayerCardCountRule, 1, k.Line)
			}
		})
		row.Children(func() {
			for _, n := range []struct {
				label func() string
				value func(*protocol.PublicRating) int
				color func(skin.PlayerCard) s.Color
			}{
				{locales.CardGames, func(r *protocol.PublicRating) int { return r.Games }, func(k skin.PlayerCard) s.Color { return k.Text }},
				{locales.CardWins, func(r *protocol.PublicRating) int { return r.Wins }, func(k skin.PlayerCard) s.Color { return k.Won }},
				{locales.CardDraws, func(r *protocol.PublicRating) int { return r.Draws }, func(k skin.PlayerCard) s.Color { return k.Drawn }},
				{locales.CardLosses, func(r *protocol.PublicRating) int { return r.Losses }, func(k skin.PlayerCard) s.Color { return k.Sub }},
			} {
				value := func() string {
					if r := rating(); r != nil {
						return strconv.Itoa(n.value(r))
					}
					return "–"
				}
				ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Align(s.Center)).Children(func() {
					ui.Text(value).Style(s.NoWrap(true), ink(n.color), s.Dynamic(func() s.Attr {
						if len(value()) > theme.PlayerCardLongCount && rating() != nil {
							return component.TextStyle(theme.PlayerCardCountLong)
						}
						return component.TextStyle(theme.PlayerCardCount)
					}))
					ui.Text(n.label).Style(component.TextStyle(theme.Text12), s.NoWrap(true), ink(func(k skin.PlayerCard) s.Color { return k.Sub }))
				})
			}
		})
	}
	keys := func() {
		face := func() skin.Overlay {
			k := look()
			key := func(face, edge, ink s.Color) skin.Button {
				return skin.Button{Face: ui.LinearGradient{From: face, To: face}, Edge: edge, Ink: ink, Radius: k.ButtonRadius}
			}
			return skin.Overlay{Own: true, Secondary: key(k.Mute, k.MuteEdge, k.Text), Danger: key(k.Report, k.ReportEdge, k.ReportInk)}
		}
		key := func(kind component.ButtonKind, label func() string, do func()) ui.Element {
			return component.SkinButton(face, kind, component.Step, label, do).Style(s.Height(theme.SideKey), s.Grow(1), s.Basis(0), s.MinWidth(0))
		}
		ui.Row().Style(s.NoShrink(true), s.Gap(theme.PlayerCardEdge), s.PaddingX(theme.PlayerCardInset)).Children(func() {
			key(component.Secondary, muteText, mute)
			ui.Show(func() bool { return e.Chat.Get().CanReport }, func() {
				key(component.Danger, reportText, func() {
					if open.Peek() {
						open.Set(false)
						report()
					}
				}).Disabled(func() bool { v := e.Chat.Get(); return v.Reporting || v.Reported })
			})
		})
	}

	fade := ui.Animate(&ui.Transition{Opacity: true, Pose: true, Animation: ui.Animation{Duration: 180 * time.Millisecond}})
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Placer(cardPlace{panel: panel, layout: layout, safe: safe.Peek}).
			Style(fade, s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)), s.Dynamic(func() s.Attr {
				if wide() {
					return s.Of()
				}
				return s.Background(look().Scrim)
			}))
		ui.Effect(func() {
			layout()
			safe.Get()
			low()
			mine()
			game.Get()
			backdrop.Relayout()
		})
		panel.Label(locales.PlayerCard).Style(s.Shadow(theme.ShadowPlayerCard), s.Dynamic(func() s.Attr { return s.Radius(look().Radius) }),
			s.Origin(0, 0), s.Dynamic(func() s.Attr { return s.Scale(cardScale(layout())) }), fade, s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)))
		paint(panel, look, component.DrawPlayerCard)
		// The first to have the focus, so that Enter held or pressed again blocks nobody.
		component.Pressable(func() { open.Set(false) }).Label(locales.Close).Style(s.Position(s.Absolute), s.Top(3), s.Right(3), s.ZIndex(1),
			s.Size(s.Px(theme.SideKey), s.Px(theme.SideKey)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			const d = 2 * theme.PlayerCardClose
			key := ui.Row().Style(component.Sink, s.Size(s.Px(d), s.Px(d)), s.Align(s.Center), s.Justify(s.Center))
			paint(key, look, func(p *ui.Painter, r ui.Rect, k skin.PlayerCard) { p.Border(r, k.Close, 1, r.H/2) })
			key.Children(func() {
				ui.Icon(closeIcon).Style(s.Size(s.Px(18), s.Px(18)), ink(func(k skin.PlayerCard) s.Color { return k.Sub }))
			})
		})
		ui.ScrollView().Style(s.Shrink(1), s.MinHeight(0)).Children(func() {
			ui.Column().Children(func() {
				long := func() bool { return stacked() && !mine() }
				ui.Box().Style(s.NoShrink(true), s.Dynamic(func() s.Attr {
					switch {
					case low():
						return s.Height(theme.Space12)
					case long():
						return s.Height(theme.PlayerCardTop - 7)
					}
					return s.Height(theme.PlayerCardTop)
				}))
				avatar()
				gap(theme.Space8, theme.Space4)
				ui.Text(func() string { return shownName(player().Name, player().Guest) }).Style(component.TextStyle(theme.PlayerCardNameText), s.NoShrink(true), s.SingleLine(true), s.TextAlign(s.Center),
					s.MarginX(theme.PlayerCardInset), ink(func(k skin.PlayerCard) s.Color { return k.Text }))
				rank()
				gap(5, 0)
				paint(ui.Box().AccessHidden(true).Style(s.NoShrink(true), s.Height(theme.PlayerCardRule), s.MarginX(theme.PlayerCardInset)), look, component.DrawCardRule)
				gap(theme.Space8, theme.Space4)
				counts()
				ui.Show(func() bool { return !mine() }, func() {
					ui.Box().Style(s.NoShrink(true), s.Dynamic(func() s.Attr {
						if low() || long() {
							return s.Height(theme.PlayerCardGapLong)
						}
						return s.Height(theme.PlayerCardGap)
					}))
					keys()
				})
				gap(theme.PlayerCardFoot, theme.Space12)
			})
		})
	})
	return open.Get
}

// cardScale is the scale of the card: the left panel's in a wide window.
func cardScale(l gameLayout) float32 {
	if l.band == bandWide {
		return l.unit
	}
	return 1
}

// cardPlace places the player card on its backdrop, as high as it is or as
// the room there is allows.
type cardPlace struct {
	panel  ui.Element
	layout func() gameLayout
	safe   func() ui.Insets
}

func (l cardPlace) ContentSize() (w, h float32) { return 0, 0 }

func (l cardPlace) Place(w, h float32) {
	in, v := l.safe(), ui.Untrack(l.layout)
	const edge = theme.PlayerCardEdge
	room := ui.Rect{X: in.Left + edge, Y: in.Top + edge, W: w - in.Left - in.Right - 2*edge, H: h - in.Top - in.Bottom - 2*edge}
	most, k := float32(theme.PlayerCardWidth), cardScale(v)
	if v.band == bandWide {
		most = theme.PlayerCardWide
		if v.stacked {
			most = theme.PlayerCardWideLong
		}
		// Its middle is the draft's, 309 down the panel.
		const high = theme.PlayerCardRoom
		room = ui.Rect{X: in.Left + v.left, Y: in.Top + v.panelTop + (309-high/2)*k, W: theme.PanelWidth * k, H: high * k}
	}
	cw := min(most, room.W/k)
	_, ch := l.panel.MeasureWithin(cw, 1e30)
	ch = min(ch, room.H/k)
	l.panel.Place(room.X+(room.W-cw*k)/2, room.Y+(room.H-ch*k)/2, cw, ch)
}
