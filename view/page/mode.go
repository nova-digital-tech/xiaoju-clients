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
	c := ui.Current()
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
	ui.Shortcut(0, ui.KeyBack, back)
	ui.Shortcut(ui.Cmd, ui.KeyBracketLeft, back)
	ui.Shortcut(ui.Alt, ui.KeyLeft, back)

	component.Header(modeTitle(game, mode), back, nil)
	ui.Show(func() bool { return !waiting() }, func() {
		scroll(func() {
			ui.Column().Style(s.Grow(1), s.Padding(theme.Space24, theme.Space20), s.Gap(theme.Space24)).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(theme.Space12)).Children(func() {
					framedAvatar(theme.ModeAvatar, theme.ModeFrame, func() *string { return e.me().Avatar })
					text(func() string { return shownName(e.me().Name, e.me().Guest) }, theme.Text16, theme.Ink).Style(s.SingleLine(true))
				})
				if rated {
					rating(e, game, func() protocol.Strength { return of(e.me().Ratings) })
				}
				if !rated {
					freeRecord(func() *protocol.FreeRecord {
						if e.me().Guest {
							return nil
						}
						r := of(e.me().Ratings).Free
						return &r
					})
				}
				rulesNote(game, rated, rule.Get, func() int { return of(e.me().Ratings).PlacementTotal })
			})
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
	ui.Show(waiting, func() { wait(c, state.Get, rule.Get, e.Core.CancelMatch) })
}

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

// freeRecord is the account's record of free games (product doc §6, P34); a guest has none.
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
		component.Pressable(func() { open.Set(!open.Peek()) }).Label(locales.Rules).Style(s.Height(theme.ModeNoteHead), s.PaddingX(theme.Space16)).Children(func() {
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
						return []string{locales.JieqiDark(), locales.JieqiMove(), locales.JieqiFree(), locales.JieqiCaptured(), locales.JieqiDraw()}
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

// wait is matching (P17): the time waited, counted on this device's clock
// from when the server queued the account, and the way to leave the queue.
func wait(c *ui.Context, m func() match.Snapshot, rule func() *protocol.ModeRule, cancel func()) {
	now := ui.NewSignal(c.Now())
	ui.Effect(func() {
		now.Get()
		ui.OnCleanup(c.After(time.Second, func() { now.Set(c.Now()) }))
	})
	cancelling := func() bool { return m().State == match.Cancelling }
	ui.Column().Style(s.Grow(1), s.Padding(theme.ModeWaitTop, theme.Space20, theme.Space24), s.Align(s.Center), s.Gap(theme.Space8)).Children(func() {
		text(func() string {
			if r := rule(); r != nil {
				return locales.RuleSummary(span(r.BaseMs, locales.NoTimeLimit), span(r.MoveLimitMs, locales.NoMoveLimit))
			}
			return ""
		}, theme.Text12, theme.InkMuted)
		text(func() string { return waited(m().Since, now.Get()) }, theme.Numeral36, theme.Ink)
		text(func() string {
			if cancelling() {
				return locales.Cancelling()
			}
			return locales.Matching()
		}, theme.Text14, theme.InkMuted)
		ui.Box().Style(s.Grow(1))
		component.SecondaryButton(component.Normal, locales.CancelMatch, cancel).Style(s.Width(s.Fill)).Disabled(cancelling)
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
