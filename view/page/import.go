package page

import (
	"errors"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/core/local"
	"github.com/nova-digital-tech/xiaoju-clients/core/record"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// importIcon is 导入 of the visual draft, in its own 18-unit box.
var importIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 18 18" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M1 11v5h16v-5M9 1v10M5 7l4 4 4-4"/></svg>`))

var importTexts = map[record.ImportCode]func() string{
	record.ImportFile:     locales.ImportNotPgn,
	record.ImportEmpty:    locales.ImportEmpty,
	record.ImportTooLarge: locales.ImportTooLarge,
	record.ImportEncoding: locales.ImportEncoding,
	record.ImportUnknown:  locales.ImportUnknown,
	record.ImportSyntax:   locales.ImportSyntax,
	record.ImportMany:     locales.ImportMany,
	record.ImportGame:     locales.ImportOtherGame,
	record.ImportNotation: locales.ImportNotation,
	record.ImportResult:   locales.ImportResult,
}

// importTextsAt are the reasons that name the move.
var importTextsAt = map[record.ImportCode]func(int) string{
	record.ImportNumber:    locales.ImportNumber,
	record.ImportMove:      locales.ImportMove,
	record.ImportAmbiguous: locales.ImportAmbiguous,
	record.ImportOver:      locales.ImportOver,
}

// importProblem says why a file was not imported.
func importProblem(err error) string {
	var e *record.ImportError
	switch {
	case !errors.As(err, &e):
		return locales.ImportUnreadable()
	case e.Code == record.ImportSetup:
		return setupTexts[local.SetupCodeOf(e.Err)]()
	case importTextsAt[e.Code] != nil:
		return importTextsAt[e.Code](e.Ply)
	}
	return importTexts[e.Code]()
}

// importGame makes the panels of an import: the game read, to be named and
// saved, and why a file was refused. start asks for a file; a guest is told to
// log in first.
func importGame(e Env) (start func()) {
	c := ui.Current()
	open, failing, guest := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	game := ui.NewSignal(&record.Imported{})
	name, problem, saveFailed := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal(false)
	picking, left := false, false
	ui.OnCleanup(func() { left = true })

	start = func() {
		switch {
		case picking || open.Peek():
			return
		case e.me().Guest:
			guest.Set(true)
			return
		}
		picking = true
		id := e.me().ID
		e.PickGame(func(g *record.Imported, err error) {
			picking = false
			if left || e.me().ID != id {
				return
			}
			switch {
			case err != nil:
				problem.Set(importProblem(err))
				failing.Set(true)
			case g != nil:
				game.Set(g)
				name.Set(firstRunes(g.Name, 100)) // the user shortens it to maxSavedName
				saveFailed.Set(false)
				open.Set(true)
			}
		})
	}

	var saving *record.Imported // the game last sent
	ask := onAnswer(e, func(r record.Snapshot) {
		if !open.Peek() || game.Peek() != saving {
			return // given up meanwhile; the list has it if it was kept
		}
		if r.SavedID == "" {
			saveFailed.Set(true) // the preview and the name stay for another try
			return
		}
		open.Set(false)
		e.Core.OpenSavedGame(r.SavedID)
		e.Open(core.PageSavedGames, r.SavedID)
	})
	busy := func() bool { return e.Record.Get().Busy }
	trimmed := func() string { return strings.TrimSpace(name.Get()) }
	save := func() {
		n := strings.TrimSpace(name.Peek())
		if n == "" || units(n) > maxSavedName || e.Record.Peek().Busy || !open.Peek() {
			return
		}
		saveFailed.Set(false)
		saving = game.Peek()
		in := saving.RecordInput
		in.Name = n
		ask(func() { e.Core.SaveImportedGame(in) })
	}

	savedGuestSheet(guest, component.AppOverlay, func() { e.LogIn(core.PageSavedGames) })
	component.ConfirmDialog(failing, component.Confirm{Title: locales.ImportFailed,
		Text:   func() string { return problem.Get() + "\n" + locales.NothingImported() },
		Cancel: locales.Cancel, Confirm: locales.PickAgain, OnConfirm: start})
	component.FixedSheet(open, component.AppOverlay, locales.ImportTitle, func() {
		g := game.Peek()
		start, _ := local.ReadPosition(g.StartFEN) // valid, as record.Import checked
		label(locales.ImportName).AccessHidden(true).Style(s.Margin(theme.Space12, 0, theme.Space8))
		ui.Box().Style(s.NoShrink(true)).Children(func() {
			in := component.TextInput(name, locales.SavedName, func() string {
				switch {
				case units(trimmed()) > maxSavedName:
					return locales.ImportNameLong(maxSavedName)
				case saveFailed.Get():
					return locales.SaveFailed()
				}
				return ""
			}, save)
			in.Label(locales.ImportName)
			in.ReturnKey(ui.ReturnDone).Disabled(busy).Style(s.PaddingRight(theme.Space32))
			ui.Icon(renameIcon).Style(s.Position(s.Absolute), s.Top(theme.Space12+2), s.Right(theme.Space12), s.Size(s.Px(theme.Space16), s.Px(theme.Space16)), s.TextColor(theme.InkMuted))
		})
		// The keyboard of a small phone leaves room for the name and the button.
		ui.Show(func() bool { v := c.SafeArea().Get(); return c.Size().Get().Height-v.Top-v.Bottom >= theme.ImportLow }, func() {
			preview(e, start, theme.ImportBoard, component.AppOverlay, false, locales.ImportStart, func() string {
				return locales.ImportSummary(sideName(start.Side), len(g.Moves))
			})
		})
		note, ink := func() string { return locales.ImportSource(shortFile(g.File)) }, theme.InkMuted
		if g.Annotated {
			note, ink = locales.ImportMainOnly, theme.Danger
		}
		text(note, theme.Text12, ink).Style(s.NoShrink(true), s.SingleLine(true), s.TextAlign(s.Center), s.MarginTop(theme.Space8))
		component.PrimaryButton(component.Normal, func() string {
			switch {
			case saveFailed.Get():
				return locales.Retry()
			case g.Annotated:
				return locales.ImportSaveMain()
			}
			return locales.ImportSave()
		}, save).KeepFocus().Style(s.NoShrink(true), s.Width(s.Fill), s.MarginTop(theme.Space12)).
			Disabled(func() bool { n := trimmed(); return n == "" || units(n) > maxSavedName || busy() })
	})
	return start
}

// firstRunes is text cut to n characters.
func firstRunes(text string, n int) string {
	if r := []rune(text); len(r) > n {
		return string(r[:n])
	}
	return text
}

// shortFile is a file's name with the middle of a long one left out, so that
// its end shows.
func shortFile(name string) string {
	if r := []rune(name); len(r) > 22 {
		return string(r[:16]) + "…" + string(r[len(r)-5:])
	}
	return name
}

// importKey is 导入 at the right of the list's header.
func importKey(start func()) {
	component.Pressable(start).Label(locales.ImportGame).Style(s.NoShrink(true), s.MinWidth(theme.ImportKey), s.Height(s.Fill), s.PaddingRight(theme.Space20)).Children(func() {
		ui.Row().Style(component.Sink, s.Height(s.Fill), s.Align(s.Center), s.Justify(s.End), s.Gap(theme.Space4)).Children(func() {
			ui.Icon(importIcon).Style(s.NoShrink(true), s.Size(s.Px(theme.ImportIcon), s.Px(theme.ImportIcon)), s.TextColor(theme.Ink))
			text(locales.ImportGame, theme.Text14, theme.Ink).AccessHidden(true).Style(s.FontWeight(s.Semibold), s.NoWrap(true))
		})
	})
}

// pastePosition makes the panels of 粘贴局面: the position copied, to be set up
// in place of the editor's, and why what was copied is none. start reads the
// clipboard.
func pastePosition(e Env) (start func()) {
	c := ui.Current()
	open, failing := ui.NewSignal(false), ui.NewSignal(false)
	position, problem := ui.NewSignalFunc(local.EditorSnapshot{}, nil), ui.NewSignal("")
	start = func() {
		text := c.Clipboard().Text()
		p, err := local.ReadPosition(text)
		if err == nil {
			position.Set(p)
			open.Set(true)
			return
		}
		why := locales.ClipboardNoFen
		var se *local.SetupError
		if errors.As(err, &se) && se.Code != local.SetupFEN {
			why = setupTexts[se.Code]
		} else if strings.TrimSpace(text) != "" {
			why = locales.PasteBadFen
		}
		problem.Set(why())
		failing.Set(true)
	}
	component.ConfirmDialog(failing, component.Confirm{Title: locales.PasteFailed,
		Text:   func() string { return problem.Get() + "\n" + locales.PositionKept() },
		Cancel: locales.Cancel, Confirm: locales.PasteAgain, OnConfirm: start, Look: e.overlay})
	component.FixedSheet(open, e.overlay, locales.PastePosition, func() {
		p := position.Peek()
		preview(e, p, theme.PasteBoard, e.overlay, p.Side == rules.Red, locales.ClipboardPosition, func() string { return locales.SideFirst(sideName(p.Side)) })
		label(locales.ReplaceWarning, e.overlay).Style(s.TextAlign(s.Center), s.MarginTop(theme.Space8))
		component.SkinButton(e.overlay, component.Primary, component.Normal, locales.ReplacePosition, func() {
			if open.Peek() { // pressed already; the panel is going
				open.Set(false)
				e.Core.EditorReplace(p.FEN())
			}
		}).Style(s.NoShrink(true), s.Width(s.Fill), s.MarginTop(theme.Space12))
	})
	return start
}

// preview is a board that only shows p, Red at the bottom, under a line of
// what it is and who moves first. The board is height high and gives way first
// where the window is low. red has the line in Red's colour.
func preview(e Env, p local.EditorSnapshot, height float32, look func() skin.Overlay, red bool, what, note func() string) {
	b := board.Snapshot{Selected: board.NoSquare, Turn: p.Side}
	for i, q := range p.Squares {
		b.Squares[i].Piece = q
	}
	ui.Row().Style(s.NoShrink(true), s.Margin(theme.Space12, 0, theme.Space8), s.Gap(theme.Space8)).Children(func() {
		label(what, look).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.SingleLine(true))
		n := label(note, look)
		if red {
			n.Style(s.Dynamic(func() s.Attr {
				if look().Own {
					return s.TextColor(e.Skin.Get().Replay.Red)
				}
				return s.TextColor(theme.Danger)
			}))
		}
	})
	ui.Box().Style(s.Height(height), s.MinHeight(0), s.Shrink(1)).Children(func() {
		component.Board(func() board.Snapshot { return b }, e.Skin.Get, func() bool { return false }, nil, nil, nil, nil)
	})
}

// label is a small line of a panel, in the muted colour of its look.
func label(t func() string, look ...func() skin.Overlay) ui.Element {
	return ui.Text(t).Style(component.TextStyle(theme.ReplayNote), s.NoShrink(true), s.Dynamic(func() s.Attr {
		if len(look) > 0 {
			if o := look[0](); o.Own {
				return s.TextColor(o.Sub)
			}
		}
		return s.TextColor(theme.InkMuted)
	}))
}
