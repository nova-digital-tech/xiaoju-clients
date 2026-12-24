package page

import (
	"strings"
	"unicode"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/core/record"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// The icons of 棋谱管理, as the visual draft draws them.
var (
	renameIcon = manageIcon("M14 5l5 5M4 20l5-1L21 7l-5-5L4 14Z")
	exportIcon = manageIcon("M12 3v12m-5-5 5 5 5-5M4 15v5h16v-5")
	studyIcon  = manageIcon("M3 3h18v18H3zM9 3v18M15 3v18M3 9h18M3 15h18")
	binIcon    = manageIcon("M3 6h18M9 6V3h6v3M6 6l1 15h10l1-15M10 10v7m4-7v7")
)

func manageIcon(path string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="` + path + `"/></svg>`))
}

// savedBook is the saved game a replay shows (P29) and what 棋谱管理 does with
// it (P31).
type savedBook struct {
	p    *replay
	id   string
	game func() protocol.Record // the zero Record before it arrived

	managing, renaming, deleting *ui.Signal[bool]
	renameFailed                 *ui.Signal[bool]
	exporting                    bool // the system asks where the file goes
	rename                       func(name string)
}

// savedGame is the detail of the saved game id (P29). The row that opens the
// page opens the core's replay; package view closes it once the page has left
// the stack.
func savedGame(e Env, id string) {
	p := newReplay(e)
	e = p.e
	last := protocol.Record{} // stays while the page of a game deleted goes
	b := &savedBook{p: p, id: id,
		game: ui.NewMemoFunc(func() protocol.Record {
			if d := e.Record.Get().Detail; d != nil && d.ID == id {
				last = *d
			}
			return last
		}, nil).Get,
		managing: ui.NewSignal(false), renaming: ui.NewSignal(false), deleting: ui.NewSignal(false), renameFailed: ui.NewSignal(false),
	}
	p.book = b
	p.over = append(p.over, b.managing, b.renaming, b.deleting)

	asked := ""
	ask := onAnswer(e, func(r record.Snapshot) {
		if r.Detail != nil && r.Detail.ID == id && r.Detail.Name == asked {
			b.renaming.Set(false)
			return
		}
		b.renameFailed.Set(true) // what was typed stays for another try
	})
	b.rename = func(name string) {
		if name = strings.TrimSpace(name); name == "" || units(name) > maxSavedName || e.Record.Peek().Busy {
			return
		}
		if name == b.game().Name {
			b.renaming.Set(false)
			return
		}
		asked = name
		b.renameFailed.Set(false)
		ask(func() { e.Core.RenameSavedGame(id, name) })
	}
	askDelete := onAnswer(e, func(r record.Snapshot) {
		if (r.Detail == nil || r.Detail.ID != id) && !p.left.Peek() {
			e.Router.Back()
		}
	})
	component.ConfirmDialog(b.deleting, component.Confirm{Title: locales.DeleteSavedTitle, Text: locales.DeleteSavedText,
		Cancel: locales.Cancel, Confirm: locales.Delete, Danger: true, Look: e.overlay,
		OnConfirm: func() {
			if !e.Record.Peek().Busy {
				askDelete(func() { e.Core.DeleteSavedGame(id) })
			}
		}})
	b.manageDialog()
	b.renameDialog()
	p.page()
}

// arrived is whether both the saved game and its replay are the page's: another
// game's answer may come late, and a replay is not yet closed or not yet open.
func (b *savedBook) arrived() bool {
	d := b.p.e.Record.Get().Detail
	return d != nil && d.ID == b.id && b.p.e.Replay.Get().Active
}

// waiting is the page until the saved game has arrived, or failed to.
func (p *replay) waiting() {
	failed := func() bool { r := p.e.Record.Get(); return r.OpenFailed == p.book.id && !r.Busy }
	ui.Show(p.wide, func() { p.leftColumn(p.source) }, func() { p.head(p.source, func(func() spot) {}) })
	ui.Column().PassThrough(true).Style(s.Position(s.Absolute), s.Insets(0), s.Align(s.Center), s.Justify(s.Center), s.PaddingX(theme.Space16)).Children(func() {
		p.panel(ui.Column()).Style(s.Width(s.Fill), s.MaxWidth(theme.ManageDialog), s.Padding(theme.Space24, theme.Space16), s.Gap(theme.Space16)).Children(func() {
			p.text(func() string {
				if failed() {
					return locales.SavedOpenFailed()
				}
				return locales.LoadingSaved()
			}, theme.ReplayLabel, inkText).Role(ui.RoleStatus).Style(s.TextAlign(s.Center))
			ui.Show(failed, func() {
				p.choice(locales.Retry, true, func() { p.e.Core.OpenSavedGame(p.book.id) })
			})
		})
	})
}

// manageDialog is 棋谱管理 (P31).
func (b *savedBook) manageDialog() {
	p := b.p
	p.dialog(b.managing, locales.ManageSaved, theme.ManageDialog, func(panel ui.Element) {
		panel.Style(s.Padding(theme.Space24-1, theme.SheetInset-1, theme.Space12-1))
		p.heading(locales.ManageSaved)
		ui.Text(func() string { return b.game().Name }).Style(component.TextStyle(theme.Text14), p.ink(inkSub), s.TextAlign(s.Center), s.MaxLines(2), s.Margin(6, 0, 13))
		row := func(glyph *ui.SVG, label func() string, note string, danger bool, do func()) {
			ink, mark := inkText, inkAccent
			if danger {
				ink, mark = inkRed, inkRed
				p.line()
			}
			component.Pressable(func() {
				if b.managing.Peek() { // pressed already; the dialog is going
					b.managing.Set(false)
					do()
				}
			}).Label(func() string { return strings.TrimSpace(label() + " " + note) }).Style(s.NoShrink(true), p.high(theme.ManageRow+1)).Children(func() {
				ui.Row().Style(component.Sink, s.Size(s.Fill, s.Fill), s.PaddingX(theme.Space12), s.Gap(14), s.Align(s.Center)).Children(func() {
					ui.Icon(glyph).Style(s.NoShrink(true), s.Size(s.Px(theme.ManageIcon), s.Px(theme.ManageIcon)), p.ink(mark))
					p.text(label, theme.Text14, ink).AccessHidden(true).Style(s.Grow(1), s.Basis(0), s.FontWeight(s.Medium), s.Dynamic(func() s.Attr {
						if p.wide() {
							return s.FontSize(theme.Text16.Size)
						}
						return s.Of()
					}))
					if note != "" {
						p.text(func() string { return note }, theme.Text12, inkSub).AccessHidden(true).Style(s.NoShrink(true))
					}
					if !danger {
						ui.Icon(nextIcon).Style(s.NoShrink(true), s.Size(s.Px(theme.RowArrow), s.Px(theme.RowArrow)), p.ink(inkSub))
					}
				})
			})
		}
		row(renameIcon, locales.Rename, "", false, func() {
			b.renameFailed.Set(false)
			b.renaming.Set(true)
		})
		row(exportIcon, locales.ExportSaved, "PGN", false, b.export)
		row(studyIcon, locales.ToEditor, "", false, func() {
			p.e.Core.ReplayToStudy()
			p.e.Open(core.PageGame, EditorArg)
		})
		row(binIcon, locales.DeleteSavedGame, "", true, func() { b.deleting.Set(true) })
		p.line()
		component.Pressable(func() { b.managing.Set(false) }).Label(locales.Cancel).Style(s.NoShrink(true), p.high(theme.ManageRow)).Children(func() {
			ui.Row().Style(component.Sink, s.Size(s.Fill, s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				p.text(locales.Cancel, theme.Text14, inkSub).AccessHidden(true)
			})
		})
	})
}

// renameDialog is 修改名称 (P31). It stays open, with what was typed, until the
// server took the name.
func (b *savedBook) renameDialog() {
	p := b.p
	busy := func() bool { return p.e.Record.Get().Busy }
	p.dialog(b.renaming, locales.Rename, theme.ManageDialog, func(panel ui.Element) {
		panel.Style(s.Padding(theme.Space24-1, theme.SheetInset-1, theme.Space20))
		name := ui.NewSignal(ui.Untrack(b.game).Name)
		problem := func() string {
			if b.renameFailed.Get() {
				return locales.SaveFailed()
			}
			return ""
		}
		save := func() { b.rename(name.Peek()) }
		p.heading(locales.Rename)
		ui.Box().Style(s.Height(theme.Space12))
		in := component.TextInput(name, locales.SavedName, nil, save)
		in.Label(locales.SavedName).Error(problem)
		in.MaxLength(maxSavedName).ReturnKey(ui.ReturnDone).OnChange(func() { b.renameFailed.Set(false) }).Disabled(busy)
		in.AutoFocus()
		ui.Text(problem).AccessHidden(true).Style(component.TextStyle(theme.Text12), s.Height(theme.Space32), s.PaddingY(theme.Space8), s.TextAlign(s.Center), s.FontWeight(s.Semibold),
			p.ink(inkRed))
		ui.Row().Style(s.NoShrink(true), s.Gap(theme.Space12)).Children(func() {
			p.choice(locales.Cancel, false, func() { b.renaming.Set(false) }).Style(share(1))
			p.choice(locales.Save, true, save).KeepFocus().Style(share(1)).
				Disabled(func() bool { return busy() || strings.TrimSpace(name.Get()) == "" })
		})
	})
}

// export hands the whole saved game to the system's save dialog as a PGN file.
func (b *savedBook) export() {
	if b.exporting {
		return
	}
	say := func(t string) { component.ShowToast(b.p.c, t) }
	g := b.game()
	data, err := record.Export(g)
	if err != nil {
		say(locales.ExportFailed())
		return
	}
	b.exporting = true
	b.p.e.SaveFile(fileName(g.Name, locales.PageSavedGames())+".pgn", data, func(saved bool, err error) {
		b.exporting = false
		switch {
		case err != nil:
			say(locales.ExportFailed())
		case saved:
			say(locales.Exported())
		default:
			say(locales.ExportCanceled())
		}
	})
}

// maxFileName is how many bytes of a name a file's keeps: file systems take 255,
// the extension and a number the system may add included.
const maxFileName = 200

// fileName is name without what a file's name may not hold on some system, or
// other when nothing is left.
func fileName(name, other string) string {
	name = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || strings.ContainsRune(`/\:*?"<>|`, r) {
			return '_'
		}
		return r
	}, name)
	for len(name) > maxFileName {
		_, last := utf8.DecodeLastRuneInString(name)
		name = name[:len(name)-last]
	}
	if name = strings.Trim(name, " ."); name == "" {
		return other
	}
	// Windows keeps these for devices, whatever follows a dot.
	switch base, _, _ := strings.Cut(strings.ToUpper(name), "."); strings.TrimRight(base, " 123456789") {
	case "CON", "PRN", "AUX", "NUL", "COM", "LPT":
		return "_" + name
	}
	return name
}
