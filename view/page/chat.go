package page

import (
	"math"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/i18n"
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

var chatIcon = icon("M4 5h14v11H9l-4.5 4v-4H4z")

// bubbleTime is how long a message shows at its sender's plate.
const bubbleTime = 3 * time.Second

// The quick phrases and the report reasons, as api/codes.md §7 lists them;
// their texts are the catalogs' quick_<code> and reason_<code>.
var (
	quickCodes  = []string{"hello", "good-move", "wait", "rematch", "thanks", "misclick"}
	reasonCodes = []string{"cheating", "abuse", "stalling"}
)

// codeName is the text of the catalog key prefix + code, in the current
// language.
func codeName(prefix, code string) string {
	key := prefix + strings.ReplaceAll(code, "-", "_")
	return i18n.Say(func(lang string) string { return locales.Catalog.Format(lang, key, nil) })
}

// said is what a message says in the current language; an emoji has no text
// until its picture exists.
func said(m chat.Message) string {
	switch m.Kind {
	case chat.KindText:
		return m.Text
	case chat.KindQuick:
		return codeName("quick_", m.Code)
	}
	return ""
}

// gameChat is the chat of an online game (P35) and the player card: the chat
// key with its unread mark, the chat sheet, a bubble at the sender's plate
// for each new message, the report sheet and the card. key puts the chat key
// in its place; bubble puts a side's bubble below its plate, or in a row beside it. card opens the
// card of a side.
type gameChat struct {
	key    func()
	panel  func() // the chat in place, for the right column of a wide window
	bubble func(side func() rules.Color, inRow bool)
	card   func(side rules.Color)
}

func newGameChat(e Env, game *ui.Signal[online.Snapshot], wide func() bool) gameChat {
	c := ui.Current()
	open, reporting := ui.NewSignal(false), ui.NewSignal(false)
	// In a wide window the chat is in sight all the time, and the sheet is not used.
	ui.Watch(func() bool { return open.Get() || wide() }, func(now, _ bool) { e.Core.SetChatOpen(now) })
	ui.Watch(wide, func(now, _ bool) {
		if now {
			open.Set(false)
		}
	})
	ui.OnCleanup(func() { e.Core.SetChatOpen(false) })
	cs := func() chat.Snapshot { return e.Chat.Get() }
	opponent := func() online.Player { g := game.Get(); return g.Players[g.You.Opponent()] }

	// The bubbles: each side's newest message, for bubbleTime.
	// The zero Message is none.
	var bubbles [2]*ui.Signal[chat.Message]
	var stops [2]func()
	for i := range bubbles {
		bubbles[i], stops[i] = ui.NewSignal(chat.Message{}), func() {}
	}
	ui.OnCleanup(func() { stops[0](); stops[1]() })
	seen := len(e.Chat.Peek().Messages)
	ui.WatchFunc(func() chat.Snapshot { return e.Chat.Get() }, func(now, _ chat.Snapshot) {
		if len(now.Messages) < seen { // another game
			seen = 0
		}
		you := game.Peek().You
		for _, m := range now.Messages[seen:] {
			side := you.Opponent()
			if m.Mine {
				side = you
			}
			bubbles[side].Set(m)
			stops[side]()
			stops[side] = c.After(bubbleTime, func() { bubbles[side].Set(chat.Message{}) })
		}
		seen = len(now.Messages)
		if now.Muted {
			bubbles[you.Opponent()].Set(chat.Message{})
		}
	}, nil)

	// A report the server took is confirmed once.
	first := true
	ui.Watch(func() bool { return cs().Reported }, func(now, before bool) {
		if now && !before && !first {
			component.ShowToast(c, locales.ReportSent())
		}
		first = false
	})
	component.SkinSheet(reporting, e.overlay, locales.ReportTitle, func() {
		ui.Column().Children(func() {
			for _, code := range reasonCodes {
				component.ListRow(component.Row{Label: func() string { return codeName("reason_", code) }}, func() {
					if reporting.Peek() {
						reporting.Set(false)
						e.Core.ReportOpponent(code, "")
					}
				})
			}
		})
	})
	report := func() { open.Set(false); reporting.Set(true) }
	mute := func() { e.Core.MuteChat(!e.Chat.Peek().Muted) }
	muteText := func(on func() string) func() string {
		return func() string {
			if cs().Muted {
				return locales.Unmute()
			}
			return on()
		}
	}
	reportText := func() string {
		if cs().Reported {
			return locales.Reported()
		}
		return locales.Report()
	}

	component.FixedSheet(open, e.overlay, func() string { return locales.ChatTitle(shownName(opponent().Name, opponent().Guest)) }, func() {
		chatBody(e, open, func() skin.Chat { return sheetChat(e) }, muteText(locales.Mute), reportText, mute, report)
	})
	playerCard(e, game, muteText(locales.MuteMessages), reportText, mute, report)

	g := gameChat{}
	g.panel = func() {
		// The same panel as the left column's, in the skin's colours.
		look := func() skin.Chat { return e.Skin.Get().Chat }
		ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Padding(theme.Space12, theme.Space16, theme.Space16), s.BorderWidth(1),
			s.Dynamic(func() s.Attr {
				k := e.Skin.Get().Side
				return s.Of(s.Background(k.Face), s.BorderColor(k.Edge), s.Radius(k.Radius))
			})).Children(func() {
			text(func() string { return locales.ChatTitle(shownName(opponent().Name, opponent().Guest)) }, theme.Title18, theme.Ink).
				Style(s.SingleLine(true), s.Dynamic(func() s.Attr { return s.TextColor(look().Text) }))
			chatBody(e, nil, look, muteText(locales.Mute), reportText, mute, report)
		})
	}
	g.key = func() {
		ui.Box().Style(s.NoShrink(true)).Children(func() {
			label := func() string {
				if cs().Unread > 0 {
					return locales.ChatUnread()
				}
				return locales.Chat()
			}
			menuKey(e, func() skin.Button {
				if open.Get() {
					return e.Skin.Get().KeyOn
				}
				return e.Skin.Get().Key
			}, chatIcon, label, func() { open.Set(true) })
			ui.Show(func() bool { return cs().Unread > 0 }, func() {
				ui.Box().AccessHidden(true).Style(s.Position(s.Absolute), s.Top(theme.Space4), s.Right(theme.Space4),
					s.Size(s.Px(theme.ChatUnreadDot), s.Px(theme.ChatUnreadDot)), s.Radius(theme.RadiusFull), s.BorderWidth(1),
					s.Dynamic(func() s.Attr { l := e.Skin.Get().Unread; return s.Of(s.Background(l.Face.From), s.BorderColor(l.Edge)) }))
			})
		})
	}
	g.bubble = func(side func() rules.Color, inRow bool) {
		text := func() string { return said(bubbles[side()].Get()) }
		mine := func() bool { return side() == game.Get().You }
		look := func() skin.Label {
			if mine() {
				return e.Skin.Get().Mine
			}
			return e.Skin.Get().Theirs
		}
		ui.Show(func() bool { return text() != "" }, func() {
			cut := func() string {
				r := []rune(text())
				if len(r) > theme.ChatBubbleChars {
					return string(r[:theme.ChatBubbleChars-1]) + "…"
				}
				return string(r)
			}
			ui.Row().Role(ui.RoleStatus).Label(text).Style(s.NoShrink(true), s.Height(theme.ChatBubbleHeight), s.PaddingX(theme.Space12), s.Align(s.Center), s.Radius(theme.RadiusFull), s.BorderWidth(1), s.Shadow(theme.ShadowDialog),
				s.Dynamic(func() s.Attr {
					l := look()
					colors := s.Of(s.Background(l.Face.From), s.BorderColor(l.Edge))
					switch {
					case inRow:
						return colors
					case mine():
						return s.Of(colors, s.Position(s.Absolute), s.Top(theme.PlateHeight+theme.ChatBubbleRise), s.Right(0))
					}
					return s.Of(colors, s.Position(s.Absolute), s.Top(theme.PlateHeight+theme.ChatBubbleRise), s.Left(0))
				})).Children(func() {
				ui.Text(cut).AccessHidden(true).Style(component.TextStyle(theme.Text12), s.NoWrap(true), s.Dynamic(func() s.Attr { return s.TextColor(look().Text) }))
			})
		})
	}
	g.card = func(side rules.Color) { e.Core.ShowPlayer(game.Peek().Players[side].ID) }
	return g
}

// sheetChat is the chat's colours on the sheet: on paper, unless the skin's
// panels have a look of their own.
func sheetChat(e Env) skin.Chat {
	if e.overlay().Own {
		return e.Skin.Get().Chat
	}
	return skin.Chat{Text: theme.Ink, Sub: theme.InkMuted, Line: theme.LineCard, Theirs: theme.SurfaceSoft,
		Mine: theme.Ink, MineText: theme.Paper, Phrase: theme.SurfaceSoft, PhraseEdge: theme.Line}
}

// chatBody is what the chat sheet holds: blocking and, in a matched game,
// reporting; the messages; the quick phrases; and in a friend game a line of
// text with its count. A quick phrase sent closes the sheet, as the draft
// does; a text keeps it open, so that a text the filter refuses shows there,
// apart from the messages, with why it was not sent.
// A nil open is the chat in place: nothing closes, and the messages take the
// room there is. look gives the colours: the sheet's, or a skin's panel's.
func chatBody(e Env, open *ui.Signal[bool], look func() skin.Chat, muteText, reportText func() string, mute, report func()) {
	ink := func(c func(skin.Chat) s.Color) s.Attr {
		return s.Dynamic(func() s.Attr { return s.TextColor(c(look())) })
	}
	main, sub := ink(func(k skin.Chat) s.Color { return k.Text }), ink(func(k skin.Chat) s.Color { return k.Sub })
	cs := func() chat.Snapshot { return e.Chat.Get() }
	sendQuick := func(code string) {
		if open == nil {
			e.Core.SendChat(chat.KindQuick, code)
		} else if open.Peek() {
			open.Set(false)
			e.Core.SendChat(chat.KindQuick, code)
		}
	}
	draft := ui.NewSignal("")
	count := func() int { return utf8.RuneCountInString(draft.Get()) }
	sendText := func() {
		if t := strings.TrimSpace(draft.Peek()); t != "" && utf8.RuneCountInString(draft.Peek()) <= chat.MaxText {
			draft.Set("")
			e.Core.SendChat(chat.KindText, t)
		}
	}
	// In a low window, as over the keyboard, the messages and then the phrases
	// give way; the input stays.
	body, room := s.Of(s.Shrink(1), s.MinHeight(0)), s.Of(s.Height(theme.ChatList), s.Shrink(8), s.MinHeight(0))
	if open == nil {
		body, room = s.Of(s.Grow(1), s.MinHeight(0)), s.Of(s.Grow(1), s.Basis(0), s.MinHeight(0))
	}
	ui.Column().Style(s.Gap(theme.Space12), s.PaddingTop(theme.Space8), body).Children(func() {
		ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(theme.Space8)).Children(func() {
			text(locales.Muted, theme.Text12, theme.InkMuted).Hidden(func() bool { return !cs().Muted }).Style(s.Grow(1), sub)
			ui.Box().Style(s.Grow(1)).Hidden(func() bool { return cs().Muted })
			ui.Show(func() bool { return cs().CanReport }, func() {
				component.SkinButton(e.overlay, component.Secondary, component.Small, reportText, report).Disabled(func() bool { v := cs(); return v.Reporting || v.Reported })
			})
			component.SkinButton(e.overlay, component.Secondary, component.Small, muteText, mute)
		})

		// The messages, each refused text after the message it followed.
		type item struct {
			key     string
			m       chat.Message
			refused *chat.Refusal
		}
		items := func() []item {
			v := cs()
			var out []item
			r := 0
			for i := 0; i <= len(v.Messages); i++ {
				for ; r < len(v.Refused) && v.Refused[r].After <= i; r++ {
					out = append(out, item{key: v.GameID + "/r" + strconv.Itoa(r), refused: &v.Refused[r]})
				}
				if i < len(v.Messages) {
					out = append(out, item{key: v.GameID + "/" + strconv.Itoa(i), m: v.Messages[i]})
				}
			}
			return out
		}
		list := ui.NewScrollState()
		ui.Watch(func() int { return len(cs().Messages) + len(cs().Refused) }, func(int, int) { list.ScrollTo(0, math.MaxFloat32) })
		ui.ScrollView().TrackScroll(list).Style(room).Children(func() {
			ui.Column().Style(s.Gap(theme.Space8)).Children(func() {
				ui.Show(func() bool { return len(cs().Messages)+len(cs().Refused) == 0 }, func() {
					text(locales.NoMessages, theme.Text12, theme.InkMuted).Style(s.AlignSelf(s.Center), s.PaddingTop(theme.Space24), sub)
				})
				ui.For(items, func(it item) string { return it.key }, func(it item) {
					if it.refused != nil {
						refused(*it.refused, func() skin.Chat {
							if e.overlay().Own {
								return look()
							}
							return sheetChat(e)
						})
						return
					}
					message(it.m, look)
				})
			})
		})

		ui.Box().Style(s.NoShrink(true), s.Height(1), s.Dynamic(func() s.Attr { return s.Background(look().Line) }))
		text(locales.QuickPhrases, theme.Text12, theme.InkMuted).Hidden(func() bool { return cs().Text }).Style(sub)
		ui.ScrollView().Style(s.Shrink(1), s.MinHeight(theme.ChatMessage+2)).Children(func() {
			ui.Row().Style(s.Wrap(true), s.Gap(theme.Space8)).Children(func() {
				for _, code := range quickCodes {
					label := func() string { return codeName("quick_", code) }
					component.Pressable(func() { sendQuick(code) }).Label(label).Children(func() {
						ui.Row().Style(component.Sink, s.Height(theme.ChatMessage+2), s.PaddingX(theme.Space12), s.Align(s.Center),
							s.Radius(theme.RadiusFull), s.BorderWidth(1),
							s.Dynamic(func() s.Attr { k := look(); return s.Of(s.BorderColor(k.PhraseEdge), s.Background(k.Phrase)) })).Children(func() {
							text(label, theme.Text14, theme.Ink).AccessHidden(true).Style(main)
						})
					})
				}
			})
		})
		ui.Show(func() bool { return !cs().Text }, func() {
			text(locales.QuickOnly, theme.Text12, theme.InkMuted).Style(s.AlignSelf(s.Center), sub)
		})
		ui.Show(func() bool { return cs().Text }, func() {
			ui.Row().Style(s.NoShrink(true), s.Align(s.Start), s.Gap(theme.Space8)).Children(func() {
				ui.Box().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
					component.TextInput(draft, locales.ChatPlaceholder, nil, sendText).Label(locales.ChatInput)
					ui.Text(func() string { return locales.ChatCount(count()) }).Style(component.TextStyle(theme.Text10), s.Position(s.Absolute), s.Right(theme.Space8), s.Bottom(theme.Space4),
						s.Width(theme.ChatCount), s.TextAlign(s.End), s.Dynamic(func() s.Attr {
							if count() > chat.MaxText {
								return s.TextColor(theme.Danger)
							}
							return s.TextColor(theme.InkMuted)
						}))
				})
				component.SkinButton(e.overlay, component.Primary, component.Normal, locales.Send, sendText).KeepFocus().Disabled(func() bool {
					return strings.TrimSpace(draft.Get()) == "" || count() > chat.MaxText
				})
			})
		})
	})
}

// message is one message in the chat: the opponent's on the left, light; the
// user's on the right, dark.
func message(m chat.Message, look func() skin.Chat) {
	side := s.Justify(s.Start)
	if m.Mine {
		side = s.Justify(s.End)
	}
	colors := func() (bg, ink s.Color) {
		if k := look(); m.Mine {
			return k.Mine, k.MineText
		} else {
			return k.Theirs, k.Text
		}
	}
	ui.Row().Style(s.Width(s.Fill), side).Children(func() {
		ui.Row().Style(s.MinHeight(theme.ChatMessage), s.MaxWidth(s.Percent(80)), s.Padding(theme.Space4, theme.Space12), s.Align(s.Center),
			s.Radius(theme.ChatMessage/2), s.Dynamic(func() s.Attr { bg, _ := colors(); return s.Background(bg) })).Children(func() {
			text(func() string { return said(m) }, theme.Text14, theme.Ink).Style(s.Dynamic(func() s.Attr { _, ink := colors(); return s.TextColor(ink) }))
		})
	})
}

// refused is a text of the user's the filter refused: on the right, faded,
// with why it was not sent below it in red.
func refused(r chat.Refusal, look func() skin.Chat) {
	ui.Column().Style(s.Width(s.Fill), s.Align(s.End), s.Gap(theme.Space4)).Children(func() {
		ui.Row().Style(s.MinHeight(theme.ChatMessage), s.MaxWidth(s.Percent(80)), s.Padding(theme.Space4, theme.Space12), s.Align(s.Center),
			s.Radius(theme.ChatMessage/2), s.Dynamic(func() s.Attr { return s.Background(look().Mine) }), s.Opacity(theme.ChatRefused)).Children(func() {
			text(r.Text, theme.Text14, theme.Paper).Style(s.Dynamic(func() s.Attr { return s.TextColor(look().MineText) }))
		})
		text(func() string { return codeName("code_", r.Code) }, theme.Text10, theme.Danger)
	})
}

// playerCard is the sheet 棋手资料 while the core has a card open: the
// player's avatar, nickname, rank with its badge (none for a guest), and the
// record in this game's kind; on the opponent's card, blocking and, in a
// matched game, reporting (product doc §11.1).
func playerCard(e Env, game *ui.Signal[online.Snapshot], muteText, reportText func() string, mute, report func()) {
	card := func() *chat.Card { return e.Chat.Get().Card }
	open := ui.NewSignal(false)
	ui.Watch(func() bool { return card() != nil }, func(now, _ bool) { open.Set(now) })
	ui.Watch(open.Get, func(now, before bool) {
		if !now && before && e.Chat.Peek().Card != nil {
			e.Core.HidePlayer()
		}
	})
	// who is the side the card is of; the game's picture of the player shows
	// until the profile came.
	who := func() rules.Color {
		g := game.Get()
		if c := card(); c != nil && g.Players[rules.Black].ID == c.ID {
			return rules.Black
		}
		return rules.Red
	}
	player := func() online.Player { return game.Get().Players[who()] }
	mine := func() bool { return who() == game.Get().You }
	rating := func() *protocol.PublicRating {
		c := card()
		if c == nil || c.Profile == nil {
			return nil
		}
		if game.Get().Game == online.GameJieqi {
			return &c.Profile.Ratings.Jieqi
		}
		return &c.Profile.Ratings.Xiangqi
	}
	guest := func() bool {
		c := card()
		return player().Guest || c != nil && c.Profile != nil && c.Profile.Guest
	}
	component.SkinSheet(open, e.overlay, locales.PlayerCard, func() {
		ui.Column().Style(s.Gap(theme.Space16), s.PaddingTop(theme.Space16)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(theme.Space12)).Children(func() {
				component.Avatar(theme.CardAvatar, func() *string { a := player().Avatar; return &a })
				ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(theme.Space4)).Children(func() {
					text(func() string { return shownName(player().Name, player().Guest) }, theme.Title18, theme.Ink).Style(s.SingleLine(true))
					ui.Show(func() bool { return !guest() }, func() {
						ui.Row().Style(s.Align(s.Center), s.Gap(theme.Space8)).Children(func() {
							component.RankBadge(ui.Untrack(func() string { return game.Get().Game }), func() *int {
								if l := player().Level; l > 0 {
									return &l
								}
								return nil
							}, theme.CardBadge)
							text(func() string {
								if l := player().Level; l > 0 {
									return rankName(game.Get().Game, l)
								}
								return locales.Unrated()
							}, theme.Text12, theme.InkMuted)
						})
					})
					ui.Show(guest, func() { text(locales.Guest, theme.Text12, theme.InkMuted) })
				})
			})
			ui.Box().Style(s.Height(1), s.Background(theme.LineCard))
			ui.Row().Children(func() {
				stats := []struct {
					label func() string
					value func(r *protocol.PublicRating) int
					color s.Color
					own   func(skin.Overlay) s.Color
				}{
					{locales.CardGames, func(r *protocol.PublicRating) int { return r.Games }, theme.Ink, func(o skin.Overlay) s.Color { return o.Text }},
					{locales.CardWins, func(r *protocol.PublicRating) int { return r.Wins }, theme.Danger, func(o skin.Overlay) s.Color { return o.Won }},
					{locales.CardDraws, func(r *protocol.PublicRating) int { return r.Draws }, theme.Gold, func(o skin.Overlay) s.Color { return o.Drawn }},
					{locales.CardLosses, func(r *protocol.PublicRating) int { return r.Losses }, theme.InkMuted, func(o skin.Overlay) s.Color { return o.Lost }},
				}
				for _, st := range stats {
					ui.Column().Style(s.Grow(1), s.Basis(0), s.Align(s.Center), s.Gap(theme.Space4)).Children(func() {
						text(func() string {
							if r := rating(); r != nil {
								return strconv.Itoa(st.value(r))
							}
							return "–"
						}, theme.Title22, st.color).Style(s.Dynamic(func() s.Attr {
							if o := e.overlay(); o.Own {
								return s.TextColor(st.own(o))
							}
							return s.TextColor(st.color)
						}))
						text(st.label, theme.Text12, theme.InkMuted)
					})
				}
			})
		})
	}, func() {
		ui.Show(func() bool { return !mine() }, func() {
			ui.Row().Style(s.Gap(theme.Space12), s.MarginTop(theme.Space16)).Children(func() {
				component.SkinButton(e.overlay, component.Secondary, component.Normal, muteText, mute).Style(s.Grow(1), s.Basis(0))
				ui.Show(func() bool { return e.Chat.Get().CanReport }, func() {
					component.SkinButton(e.overlay, component.Secondary, component.Normal, reportText, func() { open.Set(false); report() }).
						Disabled(func() bool { v := e.Chat.Get(); return v.Reporting || v.Reported }).Style(s.Grow(1), s.Basis(0))
				})
			})
		})
	})
}
