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

// plateSpot is a player's plate as it shows now, and the avatar on it: where
// the player's card opens from.
type plateSpot struct {
	box, face, key ui.Element
	cut            func() bool   // the plate cuts the name
	name           func() string // the whole of it
}

// playerCard is the card 棋手资料 while the core has one open: the player's
// record in this game's kind and, on the opponent's, blocking and, in a
// matched game, reporting (product doc §11.1, visual spec 3.16). It opens from
// the player's plate, which with its clocks stays as it is: in a wide window
// the plate's edge goes on around it, over the middle of the left column (B);
// in an upright one it is a card of its own that points at the avatar (C).
// Nothing is dimmed and the game goes on under it; the game's end closes it. A
// press outside closes it and reaches nothing, but one on the other player's
// plate, which shows that player's card in its place. spots are the two plates, the
// user's second. A name its plate cuts is whole at the card's top; one the
// plate shows whole is not said again. It returns whether the card is open.
func playerCard(e Env, game *ui.Signal[online.Snapshot], layout func() gameLayout, spots *[2]plateSpot, muteText, reportText func() string, mute, report func()) func() bool {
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
	who := func() rules.Color {
		g := game.Get()
		if c := card.Get(); c != nil && g.Players[rules.Black].ID == c.ID {
			return rules.Black
		}
		return rules.Red
	}
	mine := func() bool { return who() == game.Get().You }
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
	// named is the player's whole name, while the plate cuts it; else "".
	named := func() string {
		spot := spots[0]
		if mine() {
			spot = spots[1]
		}
		if spot.cut == nil || !spot.cut() {
			return ""
		}
		return spot.name()
	}
	head := func() float32 {
		if named() == "" {
			return 0
		}
		return theme.PlayerCardName
	}
	// shape is how the card lies, from the plate as it shows now.
	c := ui.Current()
	shape := func() (at ui.Rect, v component.CardShape) {
		l, me := ui.Untrack(layout), ui.Untrack(mine)
		spot := spots[0]
		if me {
			spot = spots[1]
		}
		if !spot.box.Valid() {
			return at, v
		}
		p, face := spot.box.Bounds(), spot.face.Bounds()
		v.Wide = l.band == bandWide
		v.Head = ui.Untrack(head)
		at.H = theme.PlayerCardHeight + v.Head
		if !me {
			at.H = theme.PlayerCardHeightKeys + v.Head
		}
		if v.Wide {
			// The plate's own width, in the panel's scale.
			v.Scale, v.Up = l.unit, me
			at.W, at.X = p.W/v.Scale, p.X
			at.Y = p.Y + p.H - theme.PlayerCardJoin
			if v.Up {
				at.Y = p.Y - at.H*v.Scale + theme.PlayerCardJoin
			}
		} else {
			w := c.Size().Peek().Width
			v.Scale, v.Up = min(theme.PlayerCardMost, (w-2*theme.PlayerCardEdge)/theme.PlayerCardWidth), me && l.stacked
			at.W, at.X = theme.PlayerCardWidth, p.X
			if me && !l.stacked {
				at.X = p.X + p.W - at.W*v.Scale
			}
			at.X = max(theme.PlayerCardEdge, min(w-at.W*v.Scale-theme.PlayerCardEdge, at.X))
			at.Y = p.Y + p.H + theme.PlayerCardAway
			if v.Up {
				at.Y = p.Y - at.H*v.Scale - theme.PlayerCardAway
			} else if low := c.Size().Peek().Height - at.H*v.Scale - theme.PlayerCardEdge; low > 0 {
				at.Y = min(at.Y, low) // with the name's row it is higher: a low window still holds it
			}
		}
		v.Arrow = max(theme.PlayerCardArrowEdge, min(at.W-theme.PlayerCardArrowEdge, (face.X+face.W/2-at.X)/v.Scale))
		return at, v
	}
	// lies is shape as the card was last placed: what it is drawn by.
	lies := ui.NewSignalFunc(component.CardShape{Scale: 1}, func(a, b component.CardShape) bool { return a == b })
	// swap is where the other player's button is, in the card's own measure.
	swap := ui.NewSignalFunc(ui.Rect{}, func(a, b ui.Rect) bool { return a == b })

	counts := func() {
		ui.Row().Style(s.Position(s.Absolute), s.Dynamic(func() s.Attr { return s.Top(theme.PlayerCardCountsTop + head()) }), s.Left(theme.PlayerCardColumns), s.Right(theme.PlayerCardColumns)).Children(func() {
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
					ui.Text(n.label).Style(component.TextStyle(theme.Text12), s.FontWeight(s.Medium), s.NoWrap(true), ink(func(k skin.PlayerCard) s.Color { return k.Sub }))
				})
			}
		})
	}
	keys := func() {
		face := func() skin.Overlay {
			k := look()
			o := skin.Overlay{Own: true, Keys: e.keys(), Secondary: skin.Button{Face: ui.LinearGradient{From: k.Mute, To: k.Mute}, Edge: k.Edge, Ink: k.Text, Radius: theme.PlayerCardKeyRadius}}
			o.Danger, o.Keys.RiskEdge = skin.Button{Radius: theme.PlayerCardKeyRadius}, k.ReportEdge
			return o
		}
		key := func(kind component.ButtonKind, label func() string, do func()) ui.Element {
			return component.SkinButton(face, kind, component.Step, label, do).Style(s.Height(theme.SideKey), s.Grow(1), s.Basis(0), s.MinWidth(0))
		}
		ui.Row().Style(s.Position(s.Absolute), s.Dynamic(func() s.Attr { return s.Top(theme.PlayerCardKeysTop + head()) }), s.Left(theme.PlayerCardColumns+1), s.Right(theme.PlayerCardColumns+1), s.Gap(theme.Space8)).Children(func() {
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

	moved := func(d time.Duration) s.Attr {
		return ui.Animate(&ui.Transition{Opacity: true, Pose: true, Animation: ui.Animation{Duration: d}})
	}
	comes, goes := moved(theme.PlayerCardIn), moved(theme.PlayerCardOut)
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Placer(cardPlace{panel: panel, shape: shape, lies: lies, swap: swap, other: func() ui.Element {
			if ui.Untrack(mine) {
				return spots[0].key
			}
			return spots[1].key
		}})
		ui.Effect(func() {
			layout()
			c.SafeArea().Get()
			mine()
			game.Get()
			head()
			backdrop.Relayout()
		})
		panel.Label(locales.PlayerCard).Style(s.Origin(0, 0), s.Dynamic(func() s.Attr { return s.Scale(lies.Get().Scale) }))
		// B is uncovered from the edge it shares with the plate: a window that
		// clips comes from over the plate while the card inside it goes the other
		// way as far, and so stays where it is. C fades in, growing from its
		// arrow. With less motion asked for the card is there at once. MyGo
		// plays s.Enter on the panel alone, so what is inside follows phase, and a window that turns while the card
		// shows leaves it as it opened.
		// phase is where the card's own motion is: coming until a frame has
		// shown it, going once it is closed.
		shown := ui.NewSignal(false)
		ui.AfterFrame(func() { shown.Set(true) })
		phase := func() int {
			switch {
			case !open.Get():
				return cardGoes
			case !shown.Get():
				return cardComes
			}
			return cardShows
		}
		// Which way it moves follows the card as it lies, so that another
		// player's card shown in its place goes its own way.
		wide := ui.Untrack(layout).band == bandWide
		timed := s.Dynamic(func() s.Attr {
			if phase() == cardGoes {
				return goes
			}
			return comes
		})
		moves := func(way float32) s.Attr {
			return s.Of(timed, s.Dynamic(func() s.Attr {
				v, now := lies.Get(), phase()
				switch {
				case c.Preferences().ReduceMotion:
					return s.Of()
				case v.Wide:
					d := theme.PlayerCardHeightKeys + v.Head
					if mine() {
						d = theme.PlayerCardHeight + v.Head
					}
					if !v.Up {
						d = -d
					}
					if now == cardShows {
						d = 0
					}
					return s.Y(way * d)
				case way > 0:
					return s.Of()
				}
				k, to := float32(1), float32(0)
				switch now {
				case cardComes:
					k = theme.PlayerCardFrom
				case cardGoes:
					k = theme.PlayerCardTo
				}
				if v.Up {
					to = 1
				}
				return s.Of(s.Origin(v.Arrow/theme.PlayerCardWidth, to), s.Scale(k))
			}))
		}
		window, inner := moves(1), moves(-1)
		switch {
		case ui.Untrack(func() bool { return c.Preferences().ReduceMotion }):
		case wide:
			// The panel only waits for the card inside it to go.
			panel.Style(goes, s.Exit(s.Opacity(theme.PlayerCardStays)))
			window = s.Of(s.Overflow(s.Clip), window)
		default:
			panel.Style(comes, s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0), goes))
		}
		var body ui.Element
		ui.Box().Style(s.Size(s.Fill, s.Fill), window).Children(func() {
			body = ui.Box().Style(s.Size(s.Fill, s.Fill), inner)
		})
		type face struct {
			skin.PlayerCard
			component.CardShape
		}
		paint(body, func() face { return face{look(), lies.Get()} }, func(p *ui.Painter, r ui.Rect, f face) { component.DrawPlayerCard(p, r, f.PlayerCard, f.CardShape) })
		body.Children(func() {
			// The first to have the focus, so that Enter held or pressed again blocks nobody.
			component.Pressable(func() { open.Set(false) }).Label(locales.Close).Style(s.Position(s.Absolute), s.Top(1), s.Right(0), s.ZIndex(1),
				s.Size(s.Px(theme.PlayerCardClose), s.Px(theme.PlayerCardClose)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				component.IconLit(s.Insets(7))
				ui.Icon(closeIcon).Style(component.Dip(), s.Size(s.Px(18), s.Px(18)), ink(func(k skin.PlayerCard) s.Color { return k.Sub }))
			})
			ui.Text(func() string {
				if game.Get().Game == online.GameJieqi {
					return locales.JieqiRecord()
				}
				return locales.XiangqiRecord()
			}).Style(s.Position(s.Absolute), s.Dynamic(func() s.Attr { return s.Top(theme.PlayerCardTitleTop + head()) }), s.Left(0), s.Right(0), s.TextAlign(s.Center), component.TextStyle(theme.PlayerCardTitle),
				s.SingleLine(true), ink(func(k skin.PlayerCard) s.Color { return k.Rank }))
			ui.Show(func() bool { return named() != "" }, func() {
				ui.Text(named).Style(s.Position(s.Absolute), s.Top(theme.Space8+2), s.Left(theme.PlayerCardClose-theme.Space12), s.Right(theme.PlayerCardClose), s.TextAlign(s.Center),
					component.TextStyle(theme.Text14), s.FontWeight(s.Semibold), s.SingleLine(true), ink(func(k skin.PlayerCard) s.Color { return k.Text }))
			})
			counts()
			ui.Show(func() bool { return !mine() }, keys)
		})
		// Over the other player's plate, where a press shows that player's card
		// in this one's place.
		other := func() online.Player {
			g := game.Get()
			if who() == rules.Red {
				return g.Players[rules.Black]
			}
			return g.Players[rules.Red]
		}
		component.Pressable(func() { e.Core.ShowPlayer(other().ID) }).Label(func() string { return locales.PlayerOf(other().Name) }).
			Style(s.Position(s.Absolute), s.Dynamic(func() s.Attr {
				r := swap.Get()
				return s.Of(s.Left(r.X), s.Top(r.Y), s.Width(r.W), s.Height(r.H))
			}))
	})
	return open.Get
}

const (
	cardComes = iota
	cardShows
	cardGoes
)

// cardPlace places the player card on its backdrop, by the plate it opens
// from.
type cardPlace struct {
	panel ui.Element
	shape func() (ui.Rect, component.CardShape)
	lies  *ui.Signal[component.CardShape]
	swap  *ui.Signal[ui.Rect]
	other func() ui.Element
}

func (l cardPlace) ContentSize() (w, h float32) { return 0, 0 }

func (l cardPlace) Place(w, h float32) {
	at, v := l.shape()
	if v.Scale == 0 {
		return
	}
	l.lies.Set(v)
	if k := l.other(); k.Valid() {
		b := k.Bounds()
		l.swap.Set(ui.Rect{X: (b.X - at.X) / v.Scale, Y: (b.Y - at.Y) / v.Scale, W: b.W / v.Scale, H: b.H / v.Scale})
	}
	l.panel.Place(at.X, at.Y, at.W, at.H)
}
