package page

import (
	"fmt"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/core/record"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// Records is the records page (P26) without arg, and with a record's id the
// replay of that record (P27).
func Records(e Env, arg string) {
	if id, err := strconv.Atoi(arg); err == nil {
		Replay(e, id)
		return
	}
	recordList(e)
}

// OpenRecords opens the records page on its first page, from the home page.
func OpenRecords(e Env) {
	e.Core.ShowRecords(0)
	e.Open(core.PageRecords, "")
}

// recordList is the local records of the account, newest first, a page at a
// time (product doc §9.1).
func recordList(e Env) {
	snap := e.Record
	none := func() bool { return snap.Get().Total == 0 }
	ui.Column().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
		component.Header(func() string {
			if n := snap.Get().Total; n > 0 {
				return locales.RecordsCount(n)
			}
			return locales.PageRecords()
		}, e.Router.Back, nil)
		ui.Show(none, func() {
			ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(theme.Space8), s.PaddingX(theme.Space20)).Children(func() {
				ui.Icon(menuIcon).Style(s.Size(s.Px(theme.RowIcon), s.Px(theme.RowIcon)), s.TextColor(theme.InkMuted))
				text(locales.NoRecords, theme.Text16, theme.Ink)
				text(locales.NoRecordsNote, theme.Text12, theme.InkMuted).Style(s.TextAlign(s.Center))
				component.PrimaryButton(component.Normal, locales.PlayAGame, e.Router.Back).Style(s.MarginTop(theme.Space16))
			})
		})
		ui.Show(func() bool { return !none() }, func() {
			ui.Column().Style(s.Grow(1), s.MinHeight(0), s.PaddingX(theme.Space20)).Children(func() {
				ui.For(func() []record.Game { return snap.Get().Games }, func(g record.Game) int { return g.ID }, func(g record.Game) {
					recordRow(e, g)
				})
			})
			ui.Show(func() bool { return snap.Get().Pages > 1 }, func() { pager(e, snap) })
		})
	})
}

// pager is the row of 上一页 and 下一页 under the list.
func pager(e Env, snap *ui.Signal[record.Snapshot]) {
	ui.Box().Style(s.NoShrink(true), s.Height(theme.RowLine), s.MarginX(theme.Space20), s.Background(theme.Line))
	ui.Row().Style(s.NoShrink(true), s.Height(theme.RowHeight), s.Margin(0, theme.Space20, theme.Space16), s.Align(s.Center)).Children(func() {
		turn := func(label func() string, d int, off func() bool) {
			component.Pressable(func() {
				if !off() {
					e.Core.ShowRecords(snap.Peek().Page + d)
				}
			}).Label(label).Disabled(off).Style(s.Grow(1), s.Basis(0), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Text(label).Style(component.Sink, component.TextStyle(theme.Text14), s.FontWeight(s.Semibold), s.TextColor(theme.Ink), s.Disabled(s.TextColor(theme.BtnSecondaryDisabledText)))
			})
		}
		turn(locales.PrevPage, -1, func() bool { return snap.Get().Page == 0 })
		text(func() string { p := snap.Get(); return fmt.Sprintf("%d / %d", p.Page+1, p.Pages) }, theme.Text14, theme.InkMuted)
		turn(locales.NextPage, 1, func() bool { p := snap.Get(); return p.Page >= p.Pages-1 })
	})
}

// recordRow is one record: who and what, when, the user's side, the number of
// moves and the result's seal. It opens the replay.
func recordRow(e Env, g record.Game) {
	component.Pressable(func() {
		e.Core.ReplayRecord(g.ID)
		e.Open(core.PageRecords, strconv.Itoa(g.ID))
	}).Style(s.Height(theme.RowHeight)).Children(func() {
		ui.Row().Style(component.Sink, s.Size(s.Fill, s.Fill), s.Align(s.Center), s.Gap(theme.Space8)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
				text(recordTitle(g), theme.Text16, theme.Ink).Style(s.SingleLine(true))
				text(locales.RecordLine(playedAt(g.PlayedAt, "01/02 15:04"), playedSide(g.Side), len(g.Moves)), theme.Text12, theme.InkMuted).Style(s.SingleLine(true))
			})
			// The score change of a rated game, before the seal: a gain in
			// 印朱 (文字), a loss in 灰青 (visual spec 3.2).
			if d := g.RatingChange; d != nil && g.Source == protocol.SourceRated {
				c := theme.InkMuted
				if *d > 0 {
					c = theme.SealRedText
				}
				text(fmt.Sprintf("%+d", *d), theme.Text12, c).Style(s.FontWeight(s.Semibold), s.NoShrink(true))
			}
			if o := outcomeOf(g); o >= 0 {
				recordSeal(o)
			}
		})
		ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(0), s.Height(theme.RowLine), s.Background(theme.Line))
	})
}

// recordTitle is the kind of game and the opponent. A game against the
// computer names none: its kind says who the opponent was.
func recordTitle(g record.Game) string {
	mode := map[string]func() string{
		protocol.SourceRated:    locales.XiangqiRated,
		protocol.SourceFree:     locales.ModeXiangqiFree,
		protocol.SourceFriend:   locales.PageFriend,
		protocol.SourceComputer: locales.ComputerGame,
	}[g.Source]
	title := ""
	if mode != nil {
		title = mode()
	}
	if o := opponent(g); o != "" {
		title += " · " + o
	}
	return title
}

func opponent(g record.Game) string {
	if g.Side == "red" {
		return g.Players.Black
	}
	return g.Players.Red
}

func playedSide(side string) string {
	if side == "red" {
		return locales.PlayedRed()
	}
	return locales.PlayedBlack()
}

// playedAt is the device's local time of ms in layout.
func playedAt(ms int64, layout string) string { return time.UnixMilli(ms).Format(layout) }

// outcomeOf is how g ended for the user (won, lost, drawn), -1 when it did
// not end.
func outcomeOf(g record.Game) int {
	switch r := g.Result; {
	case r.Reason == nil:
		return -1
	case r.Winner == nil:
		return drawn
	case *r.Winner == g.Side:
		return won
	}
	return lost
}

// sealColor is the colour of the list's seal by outcome: 胜 印朱, 负 黛青,
// 和 石青 (visual spec 3.2).
var sealColor = [...]s.Color{won: theme.SealRed, lost: theme.Ink, drawn: theme.Skins["shanting"].Azure}

// recordSeal is the small result seal at a row's right: a square of its
// colour, leaning, with a light inner frame and the character.
func recordSeal(outcome int) {
	ui.Box().Label(sealText[outcome]).Style(s.Size(s.Px(theme.RecordSeal), s.Px(theme.RecordSeal)), s.NoShrink(true),
		s.Rotate(theme.RecordSealTilt), s.Align(s.Center), s.Justify(s.Center)).Draw(func(p *ui.Painter, r ui.Rect) {
		p.Fill(r, sealColor[outcome], theme.RadiusSm)
		p.Border(grow(r, -theme.RecordSealInset), theme.BtnInnerLine, 1, theme.RadiusSm)
	}).Children(func() {
		ui.Text(sealText[outcome]).AccessHidden(true).Style(component.Font(theme.FamilyKai), s.FontSize(theme.RecordSealText), s.FontWeight(s.Bold), s.TextColor(theme.BtnText))
	})
}

// Replay is the replay of the local record id (P27): the board, 局面推演, the
// move shown, 沙盘, and the keys that step through the game. It has no menu.
// The row that opens the page opens the core's replay; package view closes it
// once the page has left the stack.
func Replay(e Env, id int) {
	game := ui.NewMemoFunc(func() record.Game {
		for _, g := range e.Record.Get().Games {
			if g.ID == id {
				return g
			}
		}
		return record.Game{}
	}, nil)
	rp := func() board.Snapshot { return e.Replay.Get().Board }
	sandboxKey := sandbox(e, e.Core.ReplayToSandbox, func() bool { return false })
	toEditor := func() {
		e.Core.ReplayToEditor()
		e.Open(core.PageGame, EditorArg)
	}
	ui.Column().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
		component.Header(locales.ReplayTitle, e.Router.Back, nil)
		ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Padding(0, theme.Space16, theme.Space16), s.Gap(theme.Space8)).Children(func() {
			text(func() string {
				g := game.Get()
				return locales.ReplayInfo(recordTitle(g), playedAt(g.PlayedAt, "01/02"), len(g.Moves))
			}, theme.Text14, theme.InkMuted).Style(s.SingleLine(true), s.PaddingX(theme.Space4))
			ui.Box().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
				ui.Show(func() bool { return e.Replay.Get().Active }, func() {
					component.Board(rp, e.Skin.Get, func() bool { return e.Settings.Get().Coordinates }, nil, e.Lifted, e.Landed)
				})
			})
			toolRow(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(theme.Space12)).Children(func() {
					component.SecondaryButton(component.Small, locales.ToEditor, toEditor).Disabled(func() bool { return !e.Replay.Get().Active })
					text(func() string { r := e.Replay.Get(); return locales.ReplayPly(r.Ply, r.Total) }, theme.Text12, theme.InkMuted).Style(s.NoWrap(true))
				})
			}, sandboxKey)
			ui.Row().Style(s.NoShrink(true), s.Gap(theme.Space8)).Children(func() {
				step := func(label func() string, do func(), off func() bool) {
					component.SecondaryButton(component.Step, label, do).Label(label).Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Disabled(off)
				}
				atStart := func() bool { return e.Replay.Get().Ply == 0 }
				atEnd := func() bool { r := e.Replay.Get(); return r.Ply >= r.Total }
				step(locales.ReplayFirst, e.Core.ReplayFirst, atStart)
				step(locales.ReviewPrev, e.Core.ReplayPrev, atStart)
				step(locales.ReviewNext, e.Core.ReplayNext, atEnd)
				step(locales.ReplayLast, e.Core.ReplayLast, atEnd)
			})
		})
	})
}
