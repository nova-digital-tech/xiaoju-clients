package page

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core/account"
	"github.com/nova-digital-tech/xiaoju-clients/core/match"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// Mode is the page of a matched mode, arg "<game>/<mode>": the rating page
// (P09, P12) or the free page (P34), each with its 「玩法」, and matching (P17)
// in its place while the account waits in this mode's queue.
func Mode(e Env, arg string) {
	game, mode, _ := strings.Cut(arg, "/")
	rated := mode == "rated"
	of := func(r protocol.Ratings) protocol.Strength {
		if game == "jieqi" {
			return r.Jieqi
		}
		return r.Xiangqi
	}
	// The times come with the modes, read once at sign-in; when that failed,
	// this page reads them again.
	if !ui.Untrack(e.Mode.Get).Loaded && ui.Untrack(e.Account.Get).State == account.SignedIn {
		e.Core.LoadModes()
	}
	rule := ui.NewMemo(func() *protocol.ModeRule {
		for _, r := range e.Mode.Get().Rules {
			if r.Game == game && r.Mode == mode {
				return &r
			}
		}
		return nil
	})
	state := ui.NewMemo(func() match.Snapshot {
		if m := e.Match.Get(); m.Game == game && m.Mode == mode {
			return m
		}
		return match.Snapshot{}
	})
	waiting := func() bool { return e.Starting.Get() || state.Get().State != match.Idle }
	// While waiting, Back leaves the queue and the page stays (visual draft, P17).
	back := func() {
		if ui.Untrack(waiting) {
			e.Core.CancelMatch()
		} else {
			e.Router.Back()
		}
	}
	backKeys(back)

	// 改为人机对战 leaves the queue first and opens the settings of a game against
	// the computer only on the core's word that this cancel took the account
	// out of the queue (match.Snapshot.Left). A wait that ends any other way
	// drops the wish: a game found, a lost connection, a cancel refused, the
	// end of the session. So does a page nobody sees any more.
	bot, wantBot := ui.NewSignal(false), false
	if game == "xiangqi" {
		computerSheet(e, bot)
		seen := e.seen()
		type left struct {
			state match.State
			n     int
		}
		ui.Watch(func() left { return left{state.Get().State, e.Match.Get().Left} }, func(now, was left) {
			if wantBot && was.state == match.Cancelling && now.state == match.Idle && now.n == was.n+1 && ui.Untrack(seen) {
				bot.Set(true)
			}
			if now.state != match.Cancelling {
				wantBot = false
			}
		})
		ui.Watch(seen, func(now, _ bool) {
			if !now {
				wantBot = false
			}
		})
	}

	// The hills of matching, or the weak ones under 「玩法」 where they fit over the key.
	high := ui.NewSignal(float32(0)) // of the text, once it is laid out
	hills(func(w, u float32) hillsLook {
		switch {
		case waiting():
			return matchHills(w, u, false)
		case high.Get() == 0:
			return hillsLook{}
		}
		after := theme.RoomBar + high.Get() - theme.Space24
		if after+theme.Space8 > u-modeFoot {
			return hillsLook{}
		}
		return hillsUnder(w, u, after, true)
	})
	component.Header(func() string {
		if waiting() {
			return locales.PageMatch()
		}
		return modeTitle(game, mode)()
	}, back, nil)
	ui.Show(func() bool { return !waiting() }, func() {
		scroll(func() {
			body := ui.Column().Style(s.Padding(theme.Space24, theme.Space20), s.Gap(theme.Space24)).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(theme.Space12)).Children(func() {
					framedAvatar(theme.ModeAvatar, theme.ModeFrame, func() *string { return e.me().Avatar })
					text(func() string { return e.me().Name }, theme.Text16, theme.Ink).Style(s.SingleLine(true))
				})
				if rated {
					rating(e, game, func() protocol.Strength { return of(e.me().Ratings) })
				}
				if !rated {
					freeRecord(func() *protocol.FreeRecord {
						r := of(e.me().Ratings).Free
						return &r
					})
				}
				rulesNote(game, rated, rule.Get, func() int { return of(e.me().Ratings).PlacementTotal })
			}).Size()
			ui.Watch(func() float32 { return body.Get().Height }, func(h, _ float32) { high.Set(h) })
		})
		start := locales.StartMatch
		if rated {
			start = locales.StartRated
		}
		ui.Box().Style(s.Padding(theme.Space12, theme.Space20, theme.Space24)).Children(func() {
			component.PrimaryButton(component.Normal, start, func() {
				// The core ignores a start while it waits in another queue.
				if e.Match.Peek().State == match.Idle {
					e.Starting.Set(true)
				}
				e.Core.StartMatch(game, mode)
			}).Style(s.Width(s.Fill))
		})
	})
	ui.Show(waiting, func() {
		wait(e, game, mode, func() waitView {
			v := waitView{Snapshot: state.Get()}
			if e.Found != nil {
				v.found = e.Found()
			}
			return v
		}, e.Core.CancelMatch, func() {
			wantBot = true
			e.Core.CancelMatch()
		})
	})
}

// modeFoot is the room of the key at the foot of a mode page.
const modeFoot = 68

// modeTitle is the name of a mode, the page's title; a friend game's is 好友对战.
func modeTitle(game, mode string) func() string {
	switch {
	case mode == "friend":
		return locales.PageFriend
	case game == "jieqi" && mode == "rated":
		return locales.JieqiRated
	case game == "jieqi":
		return locales.ModeJieqiFree
	case mode == "rated":
		return locales.XiangqiRated
	}
	return locales.ModeXiangqiFree
}

// rating is the account's rank with its badge and score, then its best rank;
// before placement 未定级 with the progress, and no score (product doc §10.1).
func rating(e Env, game string, of func() protocol.Strength) {
	placed := func() bool { r := of(); return r.Score != nil && r.Level != nil }
	ui.Column().Style(s.Align(s.Center), s.Gap(theme.Space8)).Children(func() {
		component.RankBadge(game, func() *int {
			if placed() {
				return of().Level
			}
			return nil
		}, theme.ModeBadge)
		ui.Row().Style(s.Align(s.Center), s.Gap(theme.Space12)).Children(func() {
			text(func() string {
				if placed() {
					return rankName(game, *of().Level)
				}
				return locales.Unrated()
			}, theme.Text16, theme.Ink)
			text(func() string {
				r := of()
				if placed() {
					return locales.RatingScore(*r.Score)
				}
				return locales.Placement(r.PlacementGames, r.PlacementTotal)
			}, theme.Title22, theme.Ink)
		})
	})
	ui.Show(placed, func() {
		ui.Row().Style(s.Height(theme.RowHeight), s.Align(s.Center), s.Justify(s.SpaceBetween), s.BorderWidth(theme.RowLine, 0), s.BorderColor(theme.Line)).Children(func() {
			text(locales.BestRank, theme.Text14, theme.InkMuted)
			text(func() string {
				if b := of().BestLevel; b != nil {
					return rankName(game, *b)
				}
				return ""
			}, theme.Text14, theme.Ink)
		})
	})
}

// freeRecord is the account's record of free games (product doc §6, P34).
func freeRecord(of func() *protocol.FreeRecord) {
	ui.Show(func() bool { return of() != nil }, func() {
		ui.Row().Style(s.Height(theme.RowHeight), s.Align(s.Center), s.Justify(s.SpaceBetween), s.BorderWidth(theme.RowLine, 0), s.BorderColor(theme.Line)).Children(func() {
			text(locales.FreeRecord, theme.Text14, theme.InkMuted)
			text(func() string {
				r := of()
				if r == nil || r.Games == 0 {
					return locales.NoFreeGames()
				}
				return locales.GameRecord(r.Games, r.Wins, r.Draws, r.Losses)
			}, theme.Text14, theme.Ink)
		})
	})
}

// rulesNote is the mode's 「玩法」, folded to one line, opened in place
// (product doc §5.4): the rules of a game, how jieqi is played on jieqi's
// pages, the scoring on rating pages. The times and the takeback are the
// server's; placement is the number of rated games that place a player.
func rulesNote(game string, rated bool, rule func() *protocol.ModeRule, placement func() int) {
	open := ui.NewSignal(false)
	label := func() string {
		if open.Get() {
			return locales.RulesHide()
		}
		if r := rule(); r != nil {
			return locales.RuleSummary(span(r.BaseMs, locales.NoTimeLimit), span(r.MoveLimitMs, locales.NoMoveLimit))
		}
		return ""
	}
	ui.Column().Style(s.Radius(theme.RadiusMd), s.Background(theme.Paper), s.BorderWidth(theme.RowLine), s.BorderColor(theme.LineCard)).Children(func() {
		component.Key(func() { open.Set(!open.Peek()) }).Label(locales.Rules).Style(s.Height(theme.ModeNoteHead), s.PaddingX(theme.Space16)).Children(func() {
			component.RowWash(false)
			ui.Row().Style(component.Sink, s.Grow(1), s.Align(s.Center), s.Gap(theme.Space12)).Children(func() {
				text(locales.Rules, theme.Text14, theme.Ink).Style(s.FontWeight(s.Semibold), s.NoShrink(true))
				text(label, theme.Text12, theme.InkMuted).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.SingleLine(true))
				ui.Icon(downIcon).Style(s.Size(s.Px(theme.ModeNoteArrow), s.Px(theme.ModeNoteArrow)), s.NoShrink(true), s.TextColor(theme.InkMuted),
					s.Dynamic(func() s.Attr {
						if open.Get() {
							return s.Rotate(180)
						}
						return s.Rotate(0)
					}))
			})
		})
		ui.Show(open.Get, func() {
			ui.Column().Style(s.Padding(theme.Space4, theme.Space16, theme.Space16), s.Gap(theme.Space16)).Children(func() {
				if game == "jieqi" {
					rulesPart(locales.RulesJieqi, func() []string {
						return []string{locales.JieqiDark(), locales.JieqiMove(), locales.JieqiFree(), locales.JieqiCaptured(), locales.JieqiPerpetualCheck(), locales.JieqiDraw()}
					})
				}
				rulesPart(locales.RulesPlay, func() []string { return playRules(rule(), rated) })
				if rated {
					rulesPart(locales.RulesScore, func() []string {
						return []string{locales.ScoreOnly(), locales.ScorePlacement(placement()), locales.ScoreHow(), locales.ScoreRank(), locales.ScoreSeparate()}
					})
				}
			})
		})
	})
}

// playRules is the rules of a game in a mode: the times and the takeback,
// which are left out until the server's rules are known, then the rest.
func playRules(r *protocol.ModeRule, rated bool) []string {
	var lines []string
	if r != nil {
		if r.MoveLimitMs == 0 {
			lines = append(lines, locales.RuleTimeNoStep(span(r.BaseMs, locales.NoTimeLimit)))
		} else {
			lines = append(lines, locales.RuleTime(span(r.BaseMs, locales.NoTimeLimit), span(r.MoveLimitMs, locales.NoMoveLimit)))
		}
	}
	lines = append(lines, locales.RuleDraw())
	if r != nil {
		if r.Takeback {
			lines = append(lines, locales.RuleUndo())
		} else {
			lines = append(lines, locales.RuleNoUndo())
		}
	}
	lines = append(lines, locales.RuleTimeout(), locales.RuleDisconnect(), locales.RuleLeave())
	if !rated {
		lines = append(lines, locales.RuleUnrated())
	}
	return lines
}

// rulesPart is a titled part of 「玩法」, one line per rule.
func rulesPart(title func() string, lines func() []string) {
	ui.Column().Style(s.Gap(theme.Space4)).Children(func() {
		text(title, theme.Text14, theme.Ink).Style(s.FontWeight(s.Semibold))
		ui.For(lines, func(l string) string { return l }, func(l string) {
			ui.Row().Style(s.Gap(theme.Space4)).Children(func() {
				text("·", theme.Text14, theme.Ink).AccessHidden(true)
				text(l, theme.Text14, theme.Ink).Style(s.Grow(1), s.Basis(0), s.MinWidth(0))
			})
		})
	})
}

// waitView is what matching shows.
type waitView struct {
	match.Snapshot
	// found is the game the wait ended with, shown before it opens. The server
	// starts the clocks with game-start (ws.md), so a game found opens at once
	// and the core never gives this: it is for a time to get ready, should the
	// protocol get one, and for the page shown alone.
	found *MatchFound
}

// MatchFound is a game found, with the time left to get ready for it.
type MatchFound struct {
	Opponent protocol.Player
	Red      bool      // this account plays Red
	StartAt  time.Time // when the game opens, on this device's clock
}

// The stages of a wait, by the time waited: the server tells nothing of them.
// It does pair within a range that grows with the wait (xiaoju, driver/match),
// which is what 正在扩大匹配范围 says; whether and when a pair is found is the
// server's alone.
const (
	matchWideAfter = 20 * time.Second
	matchLongAfter = 60 * time.Second
)

type waitPhase int

const (
	waitSearching waitPhase = iota
	waitWide
	waitLong
	waitCancelling
	waitFound
)

func waitPhaseOf(v waitView, now time.Time) waitPhase {
	switch since := v.Since; {
	case v.found != nil:
		return waitFound
	case v.State == match.Cancelling:
		return waitCancelling
	case since.IsZero():
		return waitSearching
	case now.Sub(since) >= matchLongAfter:
		return waitLong
	case now.Sub(since) >= matchWideAfter:
		return waitWide
	}
	return waitSearching
}

// matchLayout is where matching has its parts in a page w wide and u high,
// its header included (visual draft, match).
type matchLayout struct {
	w, u, cx, side float32
	k, cy          float32 // the pavilion
	sy, by         float32 // the lines under it, and the key
	small          bool
}

func matchLayoutOf(w, u float32) matchLayout {
	k := max(0.1, min(w/360, (u-theme.MatchPlate)/theme.MatchPavilionH, theme.PavilionMost))
	cy := 80 + (u-300)*0.5
	return matchLayout{w: w, u: u, cx: w / 2, side: pageSide(w), k: k, cy: cy, sy: cy + 136*k + 20, by: u - theme.MatchFoot, small: u < theme.RoomLow}
}

// middle is how far under its middle a line of text of size has its baseline
// in the draft.
func middle(size float32) float32 { return size * 0.34 }

// wait is matching (P17, 一亭候友): the pavilion with the one who waits, the
// time waited and how the wait stands, and the key that ends it. bot leaves
// the queue for a game against the computer; only a long wait in xiangqi
// offers it.
func wait(e Env, game, mode string, v func() waitView, cancel, bot func()) {
	c, size, seen := ui.Current(), pageRoom(), e.seen()
	l := ui.NewMemo(func() matchLayout { z := size(); return matchLayoutOf(z.Width, z.Height) }).Get
	// The time shown follows the clock once a second while the page is to be seen.
	now := ui.NewSignal(c.Now())
	ui.Watch(seen, func(is, _ bool) {
		if is {
			now.Set(c.Now())
		}
	})
	ui.Effect(func() {
		if !seen() {
			return
		}
		now.Get()
		wake := time.Second
		if f := v().found; f != nil {
			// The countdown changes on the seconds of the time it counts to.
			if d := f.StartAt.Sub(c.Now()) % time.Second; d > 0 {
				wake = d
			}
		}
		ui.OnCleanup(c.After(wake, func() { now.Set(c.Now()) }))
	})
	phase := ui.NewMemo(func() waitPhase { return waitPhaseOf(v(), now.Get()) }).Get
	found := func() bool { return phase() == waitFound }
	// The one found, kept while the Show takes its lines away.
	met := ui.NewMemo(func() MatchFound {
		if f := v().found; f != nil {
			return *f
		}
		return MatchFound{}
	}).Get
	y := func(of func(l matchLayout) float32) func() float32 {
		return func() float32 { return of(l()) - theme.RoomBar }
	}
	ui.Box().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
		lineAt(func() string {
			kind := locales.MatchFree
			if mode == "rated" {
				kind = locales.MatchRated
			}
			return locales.MatchCaption(roomGameName(game), kind())
		}, theme.Text12, theme.InkMuted, y(func(matchLayout) float32 { return theme.MatchCaption + middle(12) }))
		pavilion(func() (float32, float32, float32) { l := l(); return l.cx, l.cy - theme.RoomBar, l.k }, found, seen)
		ui.Show(found, func() {
			ui.Box().Style(s.Position(s.Absolute), s.Insets(0), arrive).Children(func() {
				seat := func(sign float32, avatar func() *string, red func() bool) {
					seated(func() (float32, float32, float32) {
						l := l()
						return l.cx + sign*min(l.w*0.329, theme.MatchAvatarGap), l.sy + 6 - theme.RoomBar, min(theme.MatchAvatar, l.w*0.064)
					}, avatar, func() string {
						if red() {
							return "red"
						}
						return "black"
					})
				}
				seat(-1, func() *string { return e.me().Avatar }, func() bool { return met().Red })
				seat(1, func() *string { return met().Opponent.Avatar }, func() bool { return !met().Red })
			})
			lineAt(locales.MatchFound, theme.Title18, theme.SealRedText, y(func(l matchLayout) float32 { return l.sy + 4 + middle(18) }))
			// Who plays which side: the words about the sides show whole, in each
			// language's own order, and only the nickname between them is cut.
			// The line that fits between the two avatars is where the draft has
			// it; a longer one goes down, clear of them, and takes the page's width.
			sides := ui.NewMemo(func() [2]string {
				const name = "\x00" // where the nickname goes in the sentence
				whole := locales.MatchMeBlack(name)
				if met().Red {
					whole = locales.MatchMeRed(name)
				}
				before, after, _ := strings.Cut(whole, name)
				// A space at the end of a text is not drawn: one that does not break is.
				const space, kept = " ", "\u00a0"
				if strings.HasSuffix(before, space) {
					before = strings.TrimSuffix(before, space) + kept
				}
				if strings.HasPrefix(after, space) {
					after = kept + strings.TrimPrefix(after, space)
				}
				return [2]string{before, after}
			}).Get
			line := component.TextStyle(theme.Text14)
			ui.Row().Style(s.Justify(s.Center), at(func() ui.Rect {
				l := l()
				gap, r := min(l.w*0.329, theme.MatchAvatarGap), min(theme.MatchAvatar, l.w*0.064)
				top := l.sy + 38 + middle(14) - baseline(theme.Text14) - theme.RoomBar
				// Between the avatars, their rings and the seal that stands out of the left one.
				between := 2 * (gap - r - theme.MatchRing - theme.MatchSeal - theme.Space4)
				if words := sides(); wide(words[0]+met().Opponent.Name+words[1], line) <= between {
					return ui.Rect{X: l.cx - between/2, Y: top, W: between, H: theme.Text14.LineHeight}
				}
				under := l.sy + 6 - theme.RoomBar + r + theme.MatchRing + theme.Space4 // under the avatars and their seals
				return ui.Rect{X: l.side, Y: max(top, under), W: l.w - 2*l.side, H: theme.Text14.LineHeight}
			})).Children(func() {
				part := func(i int) {
					text(func() string { return sides()[i] }, theme.Text14, theme.InkMuted).Style(s.NoWrap(true), s.NoShrink(true))
				}
				part(0)
				text(func() string { return met().Opponent.Name }, theme.Text14, theme.InkMuted).Style(s.SingleLine(true), s.MinWidth(0))
				part(1)
			})
		}, func() {
			lineAt(func() string { return waited(v().Since, now.Get()) }, theme.MatchClock, theme.Ink, y(func(l matchLayout) float32 { return l.sy + 9 }))
			lineAt(func() string {
				switch phase() {
				case waitCancelling:
					return locales.MatchCancelling()
				case waitLong:
					return locales.MatchLong()
				case waitWide:
					return locales.MatchWide()
				}
				return locales.Matching()
			}, theme.Text16, theme.Ink, y(func(l matchLayout) float32 { return l.sy + 32 + middle(16) }), s.FontWeight(s.Medium))
			note := y(func(l matchLayout) float32 { return l.sy + 61 + middle(14) })
			ui.Show(func() bool { return phase() == waitWide }, func() { lineAt(locales.MatchWideNote, theme.Text14, theme.InkMuted, note) })
			ui.Show(func() bool { return phase() == waitLong }, func() {
				if game != "xiangqi" {
					lineAt(locales.MatchLongNote, theme.Text14, theme.InkMuted, note)
					return
				}
				component.Key(bot).Label(locales.MatchBot).Style(s.Align(s.Center), s.Justify(s.Center), at(func() ui.Rect {
					l := l()
					return ui.Rect{X: l.cx - theme.MatchBotW/2, Y: l.sy + 61 - theme.MatchBotH/2 - theme.RoomBar, W: theme.MatchBotW, H: theme.MatchBotH}
				})).Children(func() {
					component.PlainWash()
					text(locales.MatchBot, theme.Text14, theme.SealRedText).Style(component.Sink, s.FontWeight(s.Semibold), s.SingleLine(true))
				})
			})
		})
		verse(func() string {
			if found() {
				return locales.ProverbMatch()
			}
			return locales.Proverb()
		}, func() (float32, float32, bool) {
			l := l()
			return l.cx, l.by - theme.MatchVerse - theme.RoomBar, l.small
		}, func() ui.Rect { return ui.Rect{} }) // matching's birds fly over the saying's middle, as drawn
		ui.Column().Style(at(func() ui.Rect {
			l := l()
			return ui.Rect{X: l.side, Y: l.by - theme.RoomBar, W: l.w - 2*l.side, H: 44}
		})).Children(func() {
			ui.Show(found, func() {
				component.PrimaryPlate(func() string {
					now.Get()
					left := met().StartAt.Sub(c.Now())
					return locales.StartsIn(int(max(0, (left+time.Second-1)/time.Second)))
				})
			}, func() {
				cancelling := func() bool { return phase() == waitCancelling }
				component.SecondaryButton(component.Normal, func() string {
					if cancelling() {
						return locales.CancellingKey()
					}
					return locales.CancelMatch()
				}, cancel).Disabled(cancelling)
			})
		})
	})
}

// waited is the time from since to now as mm:ss; 0:00 before the server has
// queued the account (since is zero) or when the clocks disagree.
func waited(since, now time.Time) string {
	d := now.Sub(since)
	if since.IsZero() || d < 0 {
		d = 0
	}
	sec := int(d / time.Second)
	return fmt.Sprintf("%02d:%02d", sec/60, sec%60)
}

// span is a time of the server's in minutes and seconds, as exact as it is
// given (1 分 30 秒, 45.5 秒); none for 0.
func span(ms int64, none func() string) string {
	m, rest := ms/60000, ms%60000
	sec := strconv.FormatFloat(float64(rest)/1000, 'f', -1, 64)
	switch {
	case ms == 0:
		return none()
	case rest == 0:
		return locales.Minutes(int(m))
	case m == 0:
		return locales.SpanSeconds(sec)
	}
	return locales.SpanMinutesSeconds(int(m), sec)
}

var downIcon = icon("M6 9l5 5 5-5")
