package page

import (
	"math"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/local"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// Xiangqi is the xiangqi page (P08): the cards of the rated games, of free
// play and of the game against the computer, whose settings (P10) open over it.
func Xiangqi(e Env) {
	hub(e, hubGame{
		id: "xiangqi", page: core.PageXiangqi, title: locales.PageXiangqi, rated: locales.XiangqiRated, ratedNote: locales.XiangqiRatedNote,
		saying: locales.ProverbXiangqi, of: func(r protocol.Ratings) protocol.Strength { return r.Xiangqi }, computer: true,
	})
}

// Jieqi is the jieqi page (P11): the cards of the rated games and of free play.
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

// hubLayout is how the cards lie on a page w wide and u high, header
// included (Design System, HubPage): all of it follows one ratio, and no size
// is kept for a device.
type hubLayout struct {
	side         float32
	gap          float32 // between cards
	first        float32 // the first card's top, from the page's top
	card         float32 // a card's height
	title, small float32 // the sizes of a card's title and of the two lines under it
}

func hubLayoutOf(w, u float32, pair bool) hubLayout {
	q := clamp((u-theme.HubLow)/theme.HubGrow, 0, 1)
	round := func(v float32) float32 { return float32(math.Round(float64(v))) }
	l := hubLayout{side: pageSide(w), gap: round(theme.HubGap + theme.HubGapUp*q), card: round(theme.HubCard + theme.HubCardUp*q), title: theme.HubTitle + round(q), small: theme.HubLarge}
	if pair {
		l.card = round(theme.HubPair + theme.HubPairUp*q)
	}
	if w < theme.HubWide {
		l.small = theme.HubSmall
	}
	l.first = theme.HubFirst + l.gap
	return l
}

func hub(e Env, g hubGame) {
	// play goes to a mode's page, which needs an account (product doc §4.5).
	play := func(mode string, title, why func() string) func() {
		login := ui.NewSignal(false)
		open := func() { e.Open(core.PageMode, g.id+"/"+mode) }
		loginSheet(login, nil, title, why, func() {
			e.LogIn(func() {
				e.Open(g.page, "")
				open()
			})
		})
		return e.online(login, open)
	}
	strength := func() protocol.Strength { return g.of(e.me().Ratings) }
	// The cards, all of one rank: what each says of the account is this
	// game's own, and without an account it says what logging in gives.
	type entry struct {
		component.Mode
		open func()
	}
	// rated is the rank of the account in this game, named by name; the
	// score follows it as the card's tail.
	rated := func(name func(string, int) string) string {
		switch v := strength(); {
		case !e.signedIn():
			return locales.RatingLogIn()
		case v.Level == nil:
			return locales.Unrated()
		default:
			return name(g.id, *v.Level)
		}
	}
	modes := []entry{
		{component.Mode{Kind: component.ModeRated, Title: g.rated, Note: e.orDown(g.ratedNote),
			Summary: func() string { return rated(rankName) }, Short: func() string { return rated(rankShort) },
			Tail: func() string {
				if v := strength(); e.signedIn() && v.Level != nil && v.Score != nil {
					return locales.HubScore(*v.Score)
				}
				return ""
			}}, play("rated", locales.LoginRatedTitle, locales.LoginRatedText)},
		{component.Mode{Kind: component.ModeFree, Title: locales.FreePlay, Note: e.orDown(locales.FreePlayNote), Summary: func() string {
			if !e.signedIn() {
				return locales.HubFreeLogIn()
			}
			free := strength().Free
			return locales.HubFreeRecord(free.Games, free.Wins)
		}}, play("free", locales.LoginFreeTitle, locales.LoginFreeText)},
	}
	if g.computer {
		setup := ui.NewSignal(false)
		computerSheet(e, setup)
		// The levels there are: all of them by name, or from the first to the
		// last where the names are long.
		modes = append(modes, entry{component.Mode{Kind: component.ModeComputer, Title: locales.ComputerGame, Note: locales.ComputerNote, Summary: func() string {
			names := make([]string, len(local.Levels))
			for i, level := range local.Levels {
				names[i] = levelName(level)
			}
			return strings.Join(names, " · ")
		}, Short: func() string {
			return locales.HubLevelRange(levelName(local.Levels[0]), levelName(local.Levels[len(local.Levels)-1]))
		}}, func() { setup.Set(true) }})
	}
	size := pageRoom()
	l := ui.NewMemo(func() hubLayout {
		v := size()
		return hubLayoutOf(v.Width, v.Height, len(modes) == 2)
	}).Get
	rest := hillsOver(false, theme.Space16)
	component.Header(g.title, e.Router.Back, nil)
	scroll(func() {
		ui.Column().Style(s.Grow(1), s.PaddingBottom(theme.Space16), s.Dynamic(func() s.Attr { return s.PaddingX(l().side) })).Children(func() {
			// 选择对战模式, its base line HubLabel over the first card.
			ui.Row().Style(s.NoShrink(true), s.Align(s.End), s.Dynamic(func() s.Attr {
				return s.Of(s.Height(l().first-theme.RoomBar), s.PaddingBottom(theme.HubLabel-(theme.Text12.LineHeight-theme.Text12.Size)/2-theme.Text12.Size*0.2))
			})).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(theme.Space8)).Children(func() {
					ui.Box().Style(s.Size(s.Px(theme.HubRule), s.Px(theme.RuleWidth)), s.Background(theme.InkMuted))
					text(locales.HubModes, theme.Text12, theme.InkMuted).Style(s.FontWeight(s.Semibold), s.LetterSpacing(theme.HubLabelSpace))
				})
			})
			for i, m := range modes {
				component.ModeCard(m.Mode, func() float32 { return l().title }, func() float32 { return l().small }, m.open).
					Style(s.Dynamic(func() s.Attr { return s.Of(s.Height(l().card), s.MarginTop(min(float32(i), 1)*l().gap)) }))
			}
			rest(ui.Column().Style(s.Grow(1)).Children(func() { proverb(g.saying) }))
		})
	})
}
