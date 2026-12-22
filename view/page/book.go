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
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// The icons of 棋谱管理 and the book of the left panel, as the visual draft
// draws them.
var (
	renameIcon = manageIcon("M14 5l5 5M4 20l5-1L21 7l-5-5L4 14Z")
	exportIcon = manageIcon("M12 3v12m-5-5 5 5 5-5M4 15v5h16v-5")
	studyIcon  = manageIcon("M3 3h18v18H3zM9 3v18M15 3v18M3 9h18M3 15h18")
	binIcon    = manageIcon("M3 6h18M9 6V3h6v3M6 6l1 15h10l1-15M10 10v7m4-7v7")
	coverIcon  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 204 72" fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round">` +
		`<g opacity=".55"><path d="M1 44h37q7 0 7-5t-7-5q-5-14-15-3M12 39h22M28 49h36M61 55H48M203 44h-37q-7 0-7-5t7-5q5-14 15-3M192 39h-22M176 49h-36M143 55h13"/><circle cx="102" cy="36" r="34" stroke-dasharray="1 3"/></g>` +
		`<g transform="rotate(-9 102 36)"><rect x="82" y="13" width="40" height="47" rx="3" fill="currentColor" fill-opacity=".1" stroke-width="1.6"/><path d="M82 56h40M89 13v43M80 19h6m-6 8h6m-6 8h6m-6 8h6m-6 8h6" stroke-width="1.4"/><rect x="106" y="18" width="11" height="24" fill="currentColor" stroke="none" rx="1"/><path d="M92 49l6-6 7 7 4-3 6 5H92" opacity=".75"/></g></svg>`))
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
	ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Align(s.Center), s.Padding(theme.ReplayEdge)).Children(func() {
		p.panel(ui.Row()).Style(s.Width(s.Fill), s.MaxWidth(theme.BoardColumn), s.Height(theme.ReplayTop), s.PaddingX(6), s.Align(s.Center)).Children(func() {
			p.backKey()
			p.text(p.title, theme.ReplayLabel, inkText).Style(s.Grow(1), s.Basis(0), s.TextAlign(s.Center))
			ui.Box().Style(s.NoShrink(true), s.Width(theme.ReplayKey))
		})
		ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			p.panel(ui.Column()).Style(s.Width(s.Fill), s.MaxWidth(theme.ManageDialog), s.Padding(theme.Space24, theme.Space16), s.Gap(theme.Space16)).Children(func() {
				p.text(func() string {
					if failed() {
						return locales.SavedOpenFailed()
					}
					return locales.LoadingSaved()
				}, theme.ReplayLabel, inkText).Role(ui.RoleStatus).Style(s.TextAlign(s.Center))
				ui.Show(failed, func() {
					p.key(locales.Retry, nil, 0, theme.ReplayKeyRadius, true, func() { p.e.Core.OpenSavedGame(p.book.id) })
				})
			})
		})
	})
}

// bookCover is what the left panel of a wide window shows in place of the
// players: a book, the game's name, the day and the length.
func (p *replay) bookCover(room func(height float32)) {
	room(31)
	ui.Box().AccessHidden(true).Style(s.NoShrink(true), s.AlignSelf(s.Center), s.Size(s.Px(theme.ReplayBookWide), s.Px(theme.ReplayBookHigh))).Children(func() {
		ui.Icon(coverIcon).Style(s.Size(s.Fill, s.Fill), p.ink(inkAccent))
		// 棋谱 on the book's label, turned with it.
		ui.Column().Style(s.Position(s.Absolute), s.Left(105), s.Top(18.5), s.Width(theme.ReplaySeal), s.Align(s.Center), s.Rotate(-9)).Children(func() {
			for _, r := range []string{"棋", "谱"} {
				p.text(func() string { return r }, theme.ReplaySealText, func(k skin.Replay) s.Color { return k.List.Alpha(1) })
			}
		})
	})
	long := func() bool { return units(p.book.game().Name) > theme.ReplayLongName }
	ui.Column().Style(s.NoShrink(true), s.Height(76), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		// The user's own words: the serif font of the app holds only the app's.
		sans := component.Font(theme.Text14.Family)
		ui.Text(func() string { return p.book.game().Name }).Style(p.ink(inkText), s.LetterSpacing(1), s.TextAlign(s.Center), s.MaxLines(2), s.Dynamic(func() s.Attr {
			if long() {
				return s.Of(component.TextStyle(theme.ReplayLong), sans, s.MaxWidth(theme.ReplayLongWidth))
			}
			return s.Of(component.TextStyle(theme.ReplayName), sans)
		}))
	})
	p.text(p.length, theme.ReplayNote, inkSub).Style(s.TextAlign(s.Center), s.NoShrink(true))
	room(28)
}

func manageScrim(k skin.Replay) s.Color { return k.Manage }

// heading is the title of a dialog: larger in a wide window.
func (p *replay) heading(label func() string) {
	p.text(label, theme.ReplayLabel, inkText).Style(s.TextAlign(s.Center), s.Dynamic(func() s.Attr {
		if p.wide() {
			return s.FontSize(theme.Title18.Size)
		}
		return s.Of()
	}))
}

// manageDialog is 棋谱管理 (P31).
func (b *savedBook) manageDialog() {
	p := b.p
	p.dialog(b.managing, locales.ManageSaved, theme.ManageDialog, manageScrim, func(panel ui.Element) {
		panel.Style(s.Padding(theme.Space24-1, theme.SheetInset-1, theme.Space12-1))
		p.heading(locales.ManageSaved)
		ui.Text(func() string { return b.game().Name }).Style(component.TextStyle(theme.Text14), p.ink(inkSub), s.TextAlign(s.Center), s.MaxLines(2), s.Margin(6, 0, 13))
		row := func(glyph *ui.SVG, label func() string, note string, danger bool, do func()) {
			ink, mark := inkText, inkAccent
			if danger {
				ink = func(k skin.Replay) s.Color { return k.Red }
				mark = ink
				p.line()
			}
			component.Pressable(func() {
				if b.managing.Peek() { // pressed already; the dialog is going
					b.managing.Set(false)
					do()
				}
			}).Label(func() string { return strings.TrimSpace(label() + " " + note) }).Style(s.NoShrink(true), s.Height(theme.ManageRow+1)).Children(func() {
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
			p.e.Core.ReplayToEditor()
			p.e.Open(core.PageGame, EditorArg)
		})
		row(binIcon, locales.DeleteSavedGame, "", true, func() { b.deleting.Set(true) })
		p.line()
		component.Pressable(func() { b.managing.Set(false) }).Label(locales.Cancel).Style(s.NoShrink(true), s.Height(theme.ManageRow)).Children(func() {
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
	p.dialog(b.renaming, locales.Rename, theme.ManageDialog, manageScrim, func(panel ui.Element) {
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
			p.ink(func(k skin.Replay) s.Color { return k.Red }))
		pair(func() [2]ui.Element {
			return [2]ui.Element{
				p.key(locales.Cancel, nil, 0, theme.ReplayKeyRadius, false, func() { b.renaming.Set(false) }).Style(s.Basis(0)),
				p.key(locales.Save, nil, 0, theme.ReplayKeyRadius, true, save).KeepFocus().Style(s.Basis(0)).
					Disabled(func() bool { return busy() || strings.TrimSpace(name.Get()) == "" }),
			}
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
