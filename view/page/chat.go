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
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

var chatIcon = icon("M4 5h14v11H9l-4.5 4v-4H4z")

// bubbleTime is how long a message shows at its sender's plate.
const bubbleTime = 3 * time.Second

// The quick phrases and the report reasons, as spec/codes.md §7 lists them;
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
// key with its unread mark, the chat sheet, a bubble at the board's corner on
// the sender's side for each new message, the report sheet and the card
// (playercard.go). bubble puts a side's bubble in its place; card opens the
// card of a side.
type gameChat struct {
	key     func()
	panel   func() // the chat in place, for the right column of a wide window
	bubble  func(side func() rules.Color)
	card    func(side rules.Color)
	spots   *[2]plateSpot // the opponent's plate and the user's, where a card opens from
	showing func() bool   // whether a card is open
}

func newGameChat(e Env, game *ui.Signal[online.Snapshot], layout func() gameLayout, covered func() bool) gameChat {
	wide := func() bool { return layout().band == bandWide }
	c := ui.Current()
	open, reporting := ui.NewSignal(false), ui.NewSignal(false)
	// In a wide window the chat is in sight all the time, and the sheet is not
	// used; but not while something lies over it (covered: the sandbox's
	// moves). The panel stays then, with what is written in it, and the core
	// counts what arrives as unread. It also gives up the keyboard, so that
	// nothing typed or entered goes to a field nobody sees.
	inSight := ui.NewMemo(func() bool { return open.Get() || wide() && !covered() })
	ui.Watch(inSight.Get, func(now, _ bool) { e.Core.SetChatOpen(now) })
	ui.Watch(func() bool { return wide() && covered() }, func(now, _ bool) {
		if now {
			c.Blur()
		}
	})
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

	component.FixedSheet(open, e.overlay, func() string { return locales.ChatTitle(opponent().Name) }, func() {
		chatBody(e, open, func() skin.Chat { return sheetChat(e) }, muteText(locales.Mute), reportText, mute, report)
	})
	var g gameChat
	g.spots = &[2]plateSpot{}
	g.showing = playerCard(e, game, layout, g.spots, muteText(locales.MuteMessages), reportText, mute, report)
	g.panel = func() {
		// The same panel as the left column's, in the skin's colours.
		look := func() skin.Chat { return e.Skin.Get().Chat }
		ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Padding(theme.Space12, theme.Space16, theme.Space16), s.BorderWidth(1),
			s.Dynamic(func() s.Attr {
				k := e.Skin.Get().Side
				return s.Of(s.Background(k.Face), s.BorderColor(k.Edge), s.Radius(k.Radius))
			})).Children(func() {
			// The title, whom the chat is with, and the key to the sheet that
			// holds blocking and reporting.
			ui.Row().Style(s.NoShrink(true), s.Height(theme.ChatHead), s.Align(s.Center), s.Gap(theme.Space4), s.MarginRight(-theme.Space12)).Children(func() {
				text(locales.Chat, theme.Text16, theme.Ink).Style(s.FontWeight(s.Semibold), s.NoShrink(true), s.Dynamic(func() s.Attr { return s.TextColor(look().Text) }))
				text(func() string {
					switch {
					case cs().Muted:
						return locales.Muted()
					case cs().Text:
						return locales.ChatFriend(opponent().Name)
					}
					return locales.ChatOpponent(opponent().Name)
				}, theme.Text12, theme.InkMuted).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.SingleLine(true), s.TextAlign(s.End), s.FontWeight(s.Medium),
					s.Dynamic(func() s.Attr { return s.TextColor(look().Sub) }))
				component.Pressable(func() { open.Set(true) }).Label(locales.ChatMore).Tooltip(locales.ChatMore).
					Style(s.NoShrink(true), s.Size(s.Px(theme.SideKey), s.Px(theme.SideKey)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					component.IconLit(s.Insets(theme.Space4))
					ui.Icon(moreIcon).Style(component.Dip(), s.Size(s.Px(theme.MenuKeyIcon), s.Px(theme.MenuKeyIcon)), s.Dynamic(func() s.Attr { return s.TextColor(look().Text) }))
				})
			})
			ui.Box().AccessHidden(true).Style(s.NoShrink(true), s.Height(1), s.Dynamic(func() s.Attr { return s.Background(look().Line) }))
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
	g.bubble = func(side func() rules.Color) {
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
					// Clear of the tools on the user's side.
					v := layout()
					right, y := float32(theme.Space4), v.aboveY()
					if mine() {
						right, y = theme.ChatBubbleTools, v.tools
					}
					return s.Of(colors, s.Position(s.Absolute), s.Top(y-theme.ChatBubbleHeight/2), s.Right(v.edge()+right))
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
	return skin.Chat{Text: theme.Ink, Sub: theme.InkMuted, Line: theme.LineCard, Theirs: theme.SurfaceSoft, TheirsText: theme.Ink,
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
		ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(theme.Space8)).Hidden(open == nil).Children(func() {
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
		text(locales.QuickPhrases, theme.Text12, theme.InkMuted).Hidden(func() bool { return cs().Text && open != nil }).Style(sub)
		// Each phrase answers the mouse by itself. In place they are in two
		// columns of one width; on the sheet each is as wide as its words.
		ui.ScrollView().Style(s.Shrink(1), s.MinHeight(theme.ChatMessage+2)).Children(func() {
			phrase := func(code string) {
				label := func() string { return codeName("quick_", code) }
				key := component.Pressable(func() { sendQuick(code) }).Label(label)
				pill, size := s.Of(s.PaddingX(theme.Space12), s.Radius(theme.RadiusFull)), theme.Text14
				if open == nil {
					key.Style(s.Grow(1), s.Basis(0), s.MinWidth(0))
					pill, size = s.Of(s.Grow(1), s.MinWidth(0), s.PaddingX(theme.Space4), s.Justify(s.Center), s.Radius(theme.ChatKeyRadius)), theme.Text12
				}
				key.Children(func() {
					ui.Row().Style(component.Dip(), s.Height(theme.ChatMessage+2), s.Align(s.Center), s.BorderWidth(1), pill,
						s.Dynamic(func() s.Attr { k := look(); return s.Of(s.BorderColor(k.PhraseEdge), s.Background(k.Phrase)) })).Children(func() {
						if open == nil {
							component.ActionLit(e.keys, s.Radius(theme.ChatKeyRadius))
						} else {
							component.KeyLit(s.Radius(theme.RadiusFull))
						}
						text(label, size, theme.Ink).AccessHidden(true).Style(main, s.SingleLine(true), s.FontWeight(s.Medium))
					})
				})
			}
			if open == nil {
				ui.Column().Style(s.Gap(theme.ChatKeyRadius)).Children(func() {
					for i := 0; i+1 < len(quickCodes); i += 2 {
						ui.Row().Style(s.Gap(theme.Space8)).Children(func() {
							phrase(quickCodes[i])
							phrase(quickCodes[i+1])
						})
					}
				})
				return
			}
			ui.Row().Style(s.Wrap(true), s.Gap(theme.Space8)).Children(func() {
				for _, code := range quickCodes {
					phrase(code)
				}
			})
		})
		ui.Show(func() bool { return !cs().Text && open != nil }, func() {
			text(locales.QuickOnly, theme.Text12, theme.InkMuted).Style(s.AlignSelf(s.Center), sub)
		})
		ui.Show(func() bool { return cs().Text && open == nil }, func() { chatEntry(e, look, draft, count, sendText) })
		ui.Show(func() bool { return cs().Text && open != nil }, func() {
			ui.Row().Style(s.NoShrink(true), s.Align(s.Start), s.Gap(theme.Space8)).Children(func() {
				ui.Box().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
					component.TextInput(draft, locales.ChatPlaceholder, nil, sendText).Label(locales.ChatInput)
					ui.Text(func() string { return locales.ChatCount(count()) }).Style(component.TextStyle(theme.Text10), s.Position(s.Absolute), s.Right(theme.Space8), s.Bottom(theme.Space4),
						s.Width(theme.ChatCount), s.TextAlign(s.End), s.Dynamic(func() s.Attr {
							if count() > chat.MaxText {
								return s.TextColor(theme.GameChatOver)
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

// chatEntry is where a friend game's text is written in the chat of a wide
// window (visual spec 3.6.2): a field of a few lines with its count, and the
// key that sends. Enter sends and Shift+Enter breaks the line; while an input
// method composes, Enter is its own. A text that is blank or too long cannot
// be sent.
func chatEntry(e Env, look func() skin.Chat, draft *ui.Signal[string], count func() int, send func()) {
	off := func() bool { return strings.TrimSpace(draft.Get()) == "" || count() > chat.MaxText }
	active := ui.Current().WindowActive()
	ring := s.Of(s.BorderColor(theme.GameChatFieldHover), s.Shadow(s.BoxShadow{Spread: 1, Color: theme.GameChatFieldRing}))
	ui.Box().Style(s.NoShrink(true), s.Height(theme.ChatEntry)).Children(func() {
		var in *ui.TextAreaElement
		in = ui.TextAreaBase(draft).Placeholder(locales.ChatPlaceholder).OnTextKey(func(k ui.TextKey) bool {
			if k.Key != ui.KeyEnter || k.Mods != 0 || in.Composing() {
				return false
			}
			send()
			return true
		})
		in.Label(locales.ChatInput).FocusRing(false).Style(s.Size(s.Fill, s.Fill), s.MinHeight(0), component.TextStyle(theme.Text14), s.FixedLineHeight(18),
			s.Padding(theme.Space4, 7, 14), s.Radius(theme.ChatKeyRadius), s.Background(theme.GameChatField), s.BorderWidth(1), s.BorderColor(theme.GameChatFieldEdge),
			s.Focused(ring), s.Dynamic(func() s.Attr {
				if active.Get() {
					return s.Of(s.TextColor(look().TheirsText), s.Hover(ring))
				}
				return s.TextColor(look().TheirsText)
			}))
		ui.Text(func() string { return locales.ChatCount(count()) }).AccessHidden(true).Style(component.TextStyle(theme.Text10), s.Position(s.Absolute), s.Right(10), s.Bottom(theme.Space4),
			s.Dynamic(func() s.Attr {
				if count() > chat.MaxText {
					return s.TextColor(theme.GameChatOver)
				}
				return s.TextColor(look().Sub)
			}))
	})
	ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(theme.Space8)).Children(func() {
		text(locales.ChatHint, theme.Text10, theme.InkMuted).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Dynamic(func() s.Attr { return s.TextColor(look().Sub) }))
		component.Pressable(send).Label(locales.Send).KeepFocus().Disabled(off).Style(s.NoShrink(true), s.Size(s.Px(theme.ChatSendWidth), s.Px(theme.ChatSendHeight))).Children(func() {
			ui.Row().Style(component.Dip(), s.Size(s.Fill, s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Radius(theme.ChatKeyRadius), s.Background(theme.GameChatSend),
				s.BorderWidth(1), s.Disabled(s.Opacity(theme.GameKeyOff)), s.Dynamic(func() s.Attr { return s.BorderColor(look().Line) })).Children(func() {
				component.KeyLit(s.Radius(theme.ChatKeyRadius))
				text(locales.Send, theme.Text14, theme.GameChatSendText).AccessHidden(true).Style(s.FontWeight(s.Semibold))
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
			return k.Theirs, k.TheirsText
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
