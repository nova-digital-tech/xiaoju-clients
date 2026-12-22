package page

import (
	"strings"
	"unicode/utf16"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/core/record"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// maxSavedName is the greatest length of a saved game's name, in UTF-16 units (see units),
// as the visual draft counts it; the server sets no limit.
const maxSavedName = 20

var deleteIcon = icon("M4 6h14M9 6V4h4v2M6 6l1 13h8l1-13")

// onAnswer returns ask, which runs a saved-game request and, once the records
// module has answered it, calls then with the records snapshot. A request the
// core ignored leaves nothing waiting for good: the next ask replaces it.
func onAnswer(e Env, then func(record.Snapshot)) (ask func(do func())) {
	sent, seen := false, false
	ui.WatchFunc(e.Record.Get, func(now, _ record.Snapshot) {
		switch {
		case !sent:
		case now.Busy:
			seen = true
		case seen:
			sent, seen = false, false
			then(now)
		}
	}, nil)
	return func(do func()) {
		sent, seen = true, false
		do()
	}
}

// guestSheet tells a guest who chose what needs a formal account to log in,
// and why (P33), with the way to the log-in page.
func guestSheet(open *ui.Signal[bool], look func() skin.Overlay, title, why func() string, login func()) {
	component.SkinSheet(open, look, title, func() {
		ui.Column().Style(s.PaddingTop(theme.Space20), s.Gap(theme.Space20)).Children(func() {
			text(why, theme.Text14, theme.InkMuted).Style(s.AlignSelf(s.Center), s.TextAlign(s.Center))
			component.SkinButton(look, component.Primary, component.Normal, locales.LogInOrSignUp, func() {
				if open.Peek() { // pressed already; the sheet is sliding out
					open.Set(false)
					login()
				}
			})
		})
	})
}

// savedGuestSheet is guestSheet for the saved games.
func savedGuestSheet(open *ui.Signal[bool], look func() skin.Overlay, login func()) {
	guestSheet(open, look, locales.GuestSavedTitle, locales.GuestSavedText, login)
}

// saveGame is 录入棋谱 (P30): the sheet that names a game and keeps it on the
// server, and whether it was kept. A guest gets the log-in prompt instead and
// nothing is sent.
type saveGame struct {
	e                         Env
	open, guest, done, failed *ui.Signal[bool]
	name                      *ui.Signal[string]
	def                       func() string
}

// newSaveGame makes the sheets. def is the name offered; summary the line
// under the input; save keeps the game under the name given; login is where a
// guest goes to log in.
func newSaveGame(e Env, def, summary func() string, save func(name string), login func()) *saveGame {
	g := &saveGame{e: e, open: ui.NewSignal(false), guest: ui.NewSignal(false), done: ui.NewSignal(false), failed: ui.NewSignal(false), name: ui.NewSignal(""), def: def}
	c := ui.Current()
	ask := onAnswer(e, func(r record.Snapshot) {
		if r.SavedID == "" {
			g.failed.Set(true) // what was typed stays for another try
			return
		}
		g.done.Set(true)
		g.open.Set(false)
		c.Post(func() { component.ShowToast(c, locales.SavedToast()) })
	})
	trimmed := func() string { return strings.TrimSpace(g.name.Get()) }
	submit := func() {
		n := strings.TrimSpace(g.name.Peek())
		if n == "" || e.Record.Peek().Busy || !g.open.Peek() {
			return
		}
		g.failed.Set(false)
		ask(func() { save(n) })
	}
	savedGuestSheet(g.guest, e.overlay, login)
	component.SkinSheet(g.open, e.overlay, locales.SaveGame, func() {
		ui.Column().Style(s.PaddingTop(theme.Space16), s.Gap(theme.Space8)).Children(func() {
			in := component.TextInput(g.name, locales.SavedName, func() string {
				if g.failed.Get() {
					return locales.SaveFailed()
				}
				return ""
			}, submit)
			in.MaxLength(maxSavedName).ReturnKey(ui.ReturnDone).Disabled(func() bool { return e.Record.Get().Busy })
			ui.Row().Style(s.Align(s.Center), s.Gap(theme.Space8)).Children(func() {
				text(summary, theme.Text12, theme.InkMuted).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.SingleLine(true)).
					Hidden(g.failed.Get)
				ui.Box().Style(s.Grow(1)).Hidden(func() bool { return !g.failed.Get() })
				text(func() string { return locales.NicknameCount(units(trimmed()), maxSavedName) }, theme.Text12, theme.InkMuted).Style(s.NoShrink(true))
			})
			component.SkinButton(e.overlay, component.Primary, component.Normal, func() string {
				if g.failed.Get() {
					return locales.Retry()
				}
				return locales.Save()
			}, submit).KeepFocus().Style(s.Width(s.Fill), s.MarginTop(theme.Space8)).
				Disabled(func() bool { return trimmed() == "" || e.Record.Get().Busy })
		})
	})
	return g
}

// press is a press on 录入棋谱.
func (g *saveGame) press() {
	switch {
	case g.e.me().Guest:
		g.guest.Set(true)
	case g.done.Peek():
	default:
		if !g.failed.Peek() {
			g.name.Set(g.def())
		}
		g.open.Set(true)
	}
}

// label is the button's: 录入棋谱, then 已录入 ✓ once the game is kept.
func (g *saveGame) label() string {
	if g.done.Get() {
		return locales.GameSaved()
	}
	return locales.SaveGame()
}

// button is 录入棋谱 as a secondary button of size.
func (g *saveGame) button(size component.ButtonSize) ui.Element {
	return component.SkinButton(g.e.overlay, component.Secondary, size, g.label, g.press).Disabled(g.done.Get)
}

// reset forgets a game kept and a name typed, for the next game.
func (g *saveGame) reset() {
	g.done.Set(false)
	g.failed.Set(false)
}

// sourceTitle is the kind of game a saved game came from.
func sourceTitle(source string) string {
	if f := map[string]func() string{
		protocol.SourceRated:      locales.XiangqiRated,
		protocol.SourceFree:       locales.ModeXiangqiFree,
		protocol.SourceFriend:     locales.PageFriend,
		protocol.SourceComputer:   locales.ComputerGame,
		protocol.SourceSimulation: locales.Simulation,
	}[source]; f != nil {
		return f()
	}
	return ""
}

// units is the length of s as the name field counts it (MyGo's MaxLength):
// in UTF-16 code units, so an emoji counts two.
func units(s string) int { return len(utf16.Encode([]rune(s))) }

// savedName is the name offered for a game played against opponent, or of
// the kind title when there is none, on the day ms. It fits the name field:
// a name or title too long is cut, with an ellipsis, and the date kept.
func savedName(opponent, title string, ms int64) string {
	date := playedAt(ms)
	say, who := locales.SavedNameOf, []rune(title)
	if opponent != "" {
		say, who = locales.SavedNameWith, []rune(opponent)
	}
	name := say(string(who), date)
	for n := len(who) - 1; n >= 0 && units(name) > maxSavedName; n-- {
		name = say(string(who[:n])+"…", date)
	}
	return name
}

// SavedGames is the saved games page (P28) without arg, and with a saved
// game's id its detail (P29, P31).
func SavedGames(e Env, arg string) {
	if arg != "" {
		savedGame(e, arg)
		return
	}
	savedList(e)
}

// savedList is the account's saved games on the server, newest first; more
// load as the list comes near its end (product doc §9.2).
func savedList(e Env) {
	e.Core.ListSavedGames()
	snap := e.Record
	// Until the first page is answered the list is not known to be empty; the
	// end of another request (a save still under way) is not that answer.
	answered := ui.NewSignal(false)
	ui.WatchFunc(snap.Get, func(now, prev record.Snapshot) {
		if prev.Listing && !now.Listing {
			answered.Set(true)
		}
	}, nil)
	// A first page that failed is not an empty list: it offers a retry.
	failed := func() bool { r := snap.Get(); return r.ListFailed && !r.Listing && !r.Busy && len(r.Saved) == 0 }
	none := func() bool {
		r := snap.Get()
		return answered.Get() && !r.Listing && !r.ListFailed && len(r.Saved) == 0
	}
	ui.Column().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
		component.Header(locales.PageSavedGames, e.Router.Back, nil)
		ui.Show(none, func() {
			ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(theme.Space8), s.PaddingX(theme.Space20)).Children(func() {
				ui.Icon(bookIcon).Style(s.Size(s.Px(theme.RowIcon), s.Px(theme.RowIcon)), s.TextColor(theme.InkMuted))
				text(locales.NoSavedGames, theme.Text16, theme.Ink)
				text(locales.NoSavedGamesNote, theme.Text12, theme.InkMuted).Style(s.TextAlign(s.Center))
				component.PrimaryButton(component.Normal, locales.SeeRecords, func() {
					e.Core.ShowRecords(0)
					e.Go(core.PageRecords, "") // in place of this list: Back goes home
				}).Style(s.MarginTop(theme.Space16))
			})
		})
		ui.Show(failed, func() {
			ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(theme.Space8), s.PaddingX(theme.Space20)).Children(func() {
				text(locales.SavedLoadFailed, theme.Text16, theme.Ink)
				component.PrimaryButton(component.Normal, locales.Retry, e.Core.ListSavedGames).Style(s.MarginTop(theme.Space16)).
					Disabled(func() bool { return snap.Get().Busy })
			})
		})
		ui.Show(func() bool { return !none() && !failed() }, func() {
			ui.List(func() []protocol.RecordSummary { return snap.Get().Saved }, func(r protocol.RecordSummary) string { return r.ID },
				func(r protocol.RecordSummary, _ ui.ListRow) { savedRow(e, r) }).
				NearEnd(2).EndReached(func(int) {
				if snap.Peek().More {
					e.Core.MoreSavedGames()
				}
			}).Label(locales.PageSavedGames).Style(s.Grow(1), s.MinHeight(0), s.PaddingX(theme.Space20))
		})
	})
}

// savedRow is one saved game: its name, the day it was played and its kind.
// It opens the detail.
func savedRow(e Env, r protocol.RecordSummary) {
	component.Pressable(func() {
		e.Core.OpenSavedGame(r.ID)
		e.Open(core.PageSavedGames, r.ID)
	}).Label(r.Name).Style(s.Width(s.Fill), s.Height(theme.SavedRowHeight)).Children(func() {
		ui.Row().Style(component.Sink, s.Size(s.Fill, s.Fill), s.Align(s.Center), s.Gap(theme.Space8)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(theme.Space4)).Children(func() {
				text(r.Name, theme.Text16, theme.Ink).Style(s.FontWeight(s.Semibold), s.SingleLine(true))
				text(locales.SavedLine(playedAt(r.PlayedAt), sourceTitle(r.Source)), theme.Text12, theme.InkMuted).Style(s.SingleLine(true))
			})
			ui.Icon(nextIcon).Style(s.Size(s.Px(theme.RowArrow), s.Px(theme.RowArrow)), s.TextColor(theme.InkMuted), s.NoShrink(true))
		})
		ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(0), s.Height(theme.RowLine), s.Background(theme.Line))
	})
}

// savedGame is the detail of the saved game id (P29): the replay as a local
// record's, with 沙盘, and under ··· the name changed in place, 局面推演 and
// deleting after a question (P31). The row that opens the page opens the
// core's replay; package view closes it once the page has left the stack.
func savedGame(e Env, id string) {
	detail := ui.NewMemoFunc(func() protocol.Record {
		if d := e.Record.Get().Detail; d != nil && d.ID == id {
			return *d
		}
		return protocol.Record{}
	}, nil)
	renaming, more, deleting := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	name := ui.NewSignal("")
	trimmed := func() string { return strings.TrimSpace(name.Get()) }

	askRename := onAnswer(e, func(r record.Snapshot) {
		if r.Detail != nil && r.Detail.ID == id && r.Detail.Name == strings.TrimSpace(name.Peek()) {
			renaming.Set(false)
		}
	})
	rename := func() {
		n := strings.TrimSpace(name.Peek())
		if n == "" || e.Record.Peek().Busy {
			return
		}
		if n == detail.Peek().Name {
			renaming.Set(false)
			return
		}
		askRename(func() { e.Core.RenameSavedGame(id, n) })
	}
	cancel := func() {
		if !e.Record.Peek().Busy {
			renaming.Set(false)
		}
	}
	askDelete := onAnswer(e, func(r record.Snapshot) {
		if r.Detail == nil || r.Detail.ID != id {
			e.Router.Back()
		}
	})
	component.ConfirmDialog(deleting, component.Confirm{Title: locales.DeleteSavedTitle, Text: locales.DeleteSavedText,
		Cancel: locales.Cancel, Confirm: locales.Delete, Danger: true, Look: e.overlay,
		OnConfirm: func() { askDelete(func() { e.Core.DeleteSavedGame(id) }) }})

	rp := func() board.Snapshot { return e.Replay.Get().Board }
	// The core opens no sandbox before the saved game's replay is.
	loaded := func() bool { return e.Replay.Get().Active && detail.Get().ID != "" }
	sandboxKey := sandbox(e, e.Core.ReplayToSandbox, nil, loaded)
	toEditor := func() {
		e.Core.ReplayToEditor()
		e.Open(core.PageGame, EditorArg)
	}
	veil(e)
	ui.Column().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
		ui.Show(renaming.Get, func() {
			ui.Shortcut(0, ui.KeyBack, cancel)
			ui.Shortcut(ui.Cmd, ui.KeyBracketLeft, cancel)
			ui.Shortcut(ui.Alt, ui.KeyLeft, cancel)
			component.Header(locales.SavedGameTitle, nil, func() {
				component.HeaderAction(locales.Cancel, cancel).Disabled(func() bool { return e.Record.Get().Busy }).
					Style(s.Position(s.Absolute), s.Left(0), s.PaddingLeft(theme.Space20), s.PaddingRight(theme.Space8))
				component.HeaderAction(locales.Save, rename).KeepFocus().Disabled(func() bool { return trimmed() == "" || e.Record.Get().Busy })
			})
			ui.Row().Style(s.Align(s.Center), s.Gap(theme.Space8), s.PaddingX(theme.Space20)).Children(func() {
				ui.Box().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
					in := component.TextInput(name, locales.SavedName, nil, rename)
					in.MaxLength(maxSavedName).ReturnKey(ui.ReturnDone).Disabled(func() bool { return e.Record.Get().Busy })
					in.AutoFocus()
				})
				text(func() string { return locales.NicknameCount(units(trimmed()), maxSavedName) }, theme.Text12, theme.InkMuted).Style(s.NoShrink(true))
			})
		}, func() {
			component.Header(locales.SavedGameTitle, e.Router.Back, nil)
			text(func() string {
				d := detail.Get()
				if d.ID == "" {
					return ""
				}
				return locales.SavedSummary(d.Name, len(d.Moves))
			}, theme.Text14, theme.InkMuted).Style(s.SingleLine(true), s.PaddingX(theme.Space20))
		})
		ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Padding(theme.Space8, theme.Space16, theme.Space16), s.Gap(theme.Space8)).Children(func() {
			ui.Box().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
				ui.Show(func() bool { return e.Replay.Get().Active }, func() {
					component.Board(rp, e.Skin.Get, func() bool { return e.Settings.Get().Coordinates }, nil, e.Lifted, e.Landed, e.Refused)
				})
			})
			toolRow(func() {
				text(func() string { r := e.Replay.Get(); return locales.ReplayPly(r.Ply, r.Total) }, theme.Text12, theme.InkMuted).Style(s.NoWrap(true))
			}, sandboxKey)
			ui.Row().Style(s.NoShrink(true), s.Gap(theme.Space8), s.Align(s.Center)).Children(func() {
				toolMenu(e, more, moreIcon, locales.EditorMore, []menuItem{
					{icon: editIcon, label: locales.Rename, do: func() {
						if d := detail.Peek(); d.ID != "" { // not before the saved game arrived
							name.Set(d.Name)
							renaming.Set(true)
						}
					}},
					{icon: gridIcon, label: locales.ToEditor, do: func() {
						if e.Replay.Peek().Active {
							toEditor()
						}
					}},
					{icon: deleteIcon, label: locales.DeleteSavedGame, danger: true, do: func() { deleting.Set(true) }},
				}, 2)
				stepKeys(e)
			})
		})
	})
}

// stepKeys are the keys that step through a replay.
func stepKeys(e Env) {
	step := func(label func() string, do func(), off func() bool) {
		component.SkinButton(e.overlay, component.Secondary, component.Step, label, do).Label(label).Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Disabled(off)
	}
	atStart := func() bool { return e.Replay.Get().Ply == 0 }
	atEnd := func() bool { r := e.Replay.Get(); return r.Ply >= r.Total }
	step(locales.ReplayFirst, e.Core.ReplayFirst, atStart)
	step(locales.ReviewPrev, e.Core.ReplayPrev, atStart)
	step(locales.ReviewNext, e.Core.ReplayNext, atEnd)
	step(locales.ReplayLast, e.Core.ReplayLast, atEnd)
}
