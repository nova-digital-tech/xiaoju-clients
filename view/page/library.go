package page

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/assets"
	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/core/record"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

var (
	bookImage      = ui.MustParseSVG(assets.Book)
	bookStartImage = ui.MustParseSVG(assets.BookStart)
	searchIcon     = icon("M9.5 15a5.5 5.5 0 1 0 0-11a5.5 5.5 0 0 0 0 11M13.5 13.5l5 5")
	exportAllIcon  = savedMenuIcon("M1 11v5h16v-5M9 12V1M5 5l4-4 4 4")
	pickIcon       = savedMenuIcon("M2 4v12h14V8M6 7l3 3 8-9")
	pickedIcon     = icon("M6 11l4 4 6-7")
)

// savedMenuIcon is an icon of the list's menu, in the visual draft's own
// 18-unit box.
func savedMenuIcon(path string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 18 18" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="` + path + `"/></svg>`))
}

// library is the list of the account's saved games (P28, product doc §9.2):
// by month, with a search, games chosen to export, and the import of a file.
type library struct {
	e         Env
	job       *savedJob
	items     *ui.Memo[[]libraryItem]
	searching *ui.Signal[bool]
	query     *ui.Signal[string]
	choosing  *ui.Signal[bool]
	picked    *ui.Set[string] // by id, whatever is searched for
	answered  *ui.Signal[bool]
	exporting *ui.Signal[bool] // the panel of an export
	failed    *ui.Signal[bool] // that export
	saving    *ui.Signal[bool] // the system asks where the file goes
	batch     *batch
	start     func() // asks for a file to import
}

// libraryItem is a line of the list: a month, or a saved game.
type libraryItem struct {
	key, name, line string
	month, position bool // position: a game without moves
}

func newLibrary(e Env) *library {
	l := &library{e: e, job: newSavedJob(e), searching: ui.NewSignal(false), query: ui.NewSignal(""), choosing: ui.NewSignal(false),
		picked: ui.NewSet[string](), answered: ui.NewSignal(false), exporting: ui.NewSignal(false), failed: ui.NewSignal(false), saving: ui.NewSignal(false)}
	l.items = ui.NewMemoFunc(l.lines, slices.Equal)
	l.batch = newBatch(e, l.job)
	return l
}

// games are the saved games loaded, the latest played first, those without a
// date last.
func (l *library) games() []protocol.RecordSummary {
	games := slices.Clone(l.e.Record.Get().Saved)
	slices.SortStableFunc(games, func(a, b protocol.RecordSummary) int { return cmp.Compare(b.PlayedAt, a.PlayedAt) })
	return games
}

// complete says that every saved game is in the list.
func (l *library) complete() bool {
	r := l.e.Record.Get()
	return l.answered.Get() && !r.Listing && !r.ListFailed && !r.More
}

// matches are the ids of the games the search finds, all without one.
func (l *library) matches() (ids []string) {
	for _, it := range l.items.Get() {
		if !it.month {
			ids = append(ids, it.key)
		}
	}
	return ids
}

func (l *library) lines() (items []libraryItem) {
	want := strings.ToLower(strings.TrimSpace(l.query.Get()))
	plies := l.e.Record.Get().Plies
	month := ""
	for _, g := range l.games() {
		if !strings.Contains(strings.ToLower(g.Name), want) {
			continue
		}
		m := locales.NoDate()
		if g.PlayedAt != 0 {
			m = locales.SavedMonth(playedAt(g.PlayedAt))
		}
		if m != month {
			month = m
			items = append(items, libraryItem{key: "month " + m, name: m, month: true})
		}
		// The list does not say how many moves a game has: until it was read,
		// its kind stands there.
		n, known := plies[g.ID]
		kind := sourceTitle(g.Source)
		if known {
			kind = plyLine(n)
		}
		items = append(items, libraryItem{key: g.ID, name: g.Name, line: dayLine(g.PlayedAt, kind), position: known && n == 0})
	}
	return items
}

func plyLine(n int) string {
	if n == 0 {
		return locales.StartOnly()
	}
	return locales.GameLength(n)
}

// dayLine is the day ms and what follows it.
func dayLine(ms int64, then string) string {
	if ms == 0 {
		return locales.NoDate() + " · " + then
	}
	return locales.SavedLine(playedAt(ms), then)
}

// chosen are the games picked that are still in the list, in its order.
func (l *library) chosen() (games []protocol.RecordSummary) {
	for _, g := range l.games() {
		if l.picked.Has(g.ID) {
			games = append(games, g)
		}
	}
	return games
}

func (l *library) unchoose() {
	l.choosing.Set(false)
	l.picked.Clear()
}

func (l *library) endSearch() {
	l.searching.Set(false)
	l.query.Set("")
}

// back closes one thing at a time, then leaves the page. An open panel takes
// the key itself.
func (l *library) back() {
	switch {
	case l.batch.open():
		l.batch.close()
	case l.searching.Peek():
		l.endSearch()
	case l.choosing.Peek():
		l.unchoose()
	default:
		l.e.Router.Back()
	}
}

// whole runs then if every saved game is in the list; if not it says so, and
// asks for the rest where that had failed.
func (l *library) whole(then func()) {
	if ui.Untrack(l.complete) {
		then()
		return
	}
	if r := l.e.Record.Peek(); r.MoreFailed {
		l.e.Core.MoreSavedGames()
	}
	component.ShowToast(ui.Current(), locales.SavedWait())
}

func (l *library) view() {
	e, snap := l.e, l.e.Record
	e.Core.ListSavedGames()
	// Until the first page is answered the list is not known to be empty; the
	// end of another request (a save still under way) is not that answer.
	ui.WatchFunc(snap.Get, func(now, prev record.Snapshot) {
		if prev.Listing && !now.Listing {
			l.answered.Set(true)
		}
	}, nil)
	giveUp := func() {
		l.exporting.Set(false)
		l.batch.close()
	}
	ui.Watch(func() string { return e.me().ID }, func(_, prev string) {
		if prev != "" { // another account's games
			l.unchoose()
			l.endSearch()
			giveUp()
		}
	})
	// The router keeps a page it left.
	path := ui.Untrack(e.Router.Path)
	ui.Watch(func() bool { return e.Router.Path() != path }, func(gone, _ bool) {
		if gone {
			giveUp()
		}
	})
	for _, k := range []struct {
		mods ui.Modifiers
		key  ui.Key
	}{{0, ui.KeyBack}, {0, ui.KeyEscape}, {ui.Cmd, ui.KeyBracketLeft}, {ui.Alt, ui.KeyLeft}} {
		ui.Shortcut(k.mods, k.key, l.back)
	}
	l.start = importGame(e, l.batch.begin)
	l.exportPanel()

	// A first page that failed is not an empty list: it offers a retry.
	failed := func() bool { r := snap.Get(); return r.ListFailed && !r.Listing && !r.Busy && len(r.Saved) == 0 }
	none := func() bool { return l.complete() && len(snap.Get().Saved) == 0 }
	ui.Column().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
		ui.Show(l.batch.open, l.batch.view, func() {
			ui.Show(l.choosing.Get, l.choosingHeader, func() {
				component.Header(locales.PageSavedGames, l.back, l.menu)
			})
			ui.Show(none, l.empty)
			ui.Show(failed, func() {
				ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(theme.Space8), s.PaddingX(theme.Space20)).Children(func() {
					text(locales.SavedLoadFailed, theme.Text16, theme.Ink)
					component.PrimaryButton(component.Normal, locales.Retry, e.Core.ListSavedGames).Style(s.MarginTop(theme.Space16)).
						Disabled(func() bool { return snap.Get().Busy })
				})
			})
			ui.Show(func() bool { return !none() && !failed() }, l.list)
			ui.Show(l.choosing.Get, func() {
				footKey(func() string { return locales.ExportPicked(len(l.chosen())) }, func() { l.exporting.Set(true) }).
					Disabled(func() bool { return len(l.chosen()) == 0 })
			})
		})
	})
}

// footKey is the main key at the foot of the list.
func footKey(label func() string, press func()) (key ui.Element) {
	ui.Box().Style(s.NoShrink(true), s.Height(theme.RowLine), s.Background(theme.Line))
	ui.Column().Style(s.NoShrink(true), s.Padding(theme.Space12, theme.SavedFootEdge, theme.Space20), s.Background(theme.Paper)).Children(func() {
		key = component.PrimaryButton(component.Normal, label, press).Style(s.Width(s.Fill))
	})
	return key
}

func (l *library) empty() {
	ui.Column().Style(s.Grow(1), s.Align(s.Center), s.PaddingX(theme.Space20)).Children(func() {
		ui.Box().Style(s.Grow(1)) // half as much above as below
		book(false)
		text(locales.NoSavedGames, theme.Title18, theme.Ink).Style(s.MarginTop(theme.Space24))
		text(locales.NoSavedGamesNote, theme.Text12, theme.InkMuted).Style(s.TextAlign(s.Center), s.MarginTop(theme.Space8))
		component.PrimaryButton(component.Normal, locales.ImportTitle, func() { l.start() }).Style(s.Width(theme.SavedEmptyKey), s.MarginTop(theme.Space24))
		ui.Box().Style(s.Grow(2))
	})
}

func book(position bool) {
	ui.Image(func() ui.ImageSource {
		if position {
			return bookStartImage
		}
		return bookImage
	}).AccessHidden(true).Style(s.NoShrink(true), s.Size(s.Px(theme.SavedBook), s.Px(theme.SavedBookHigh)))
}

// menu is 「⋯」 at the right of the header, with what it opens.
func (l *library) menu() {
	open := ui.NewSignal(false)
	key := component.Pressable(func() { open.Set(true) }).Label(locales.EditorMore).Style(s.NoShrink(true), s.Width(theme.SavedKey+theme.Space12), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center))
	key.Children(func() {
		ui.Icon(moreIcon).Style(component.Sink, s.Size(s.Px(theme.RowIcon), s.Px(theme.RowIcon)), s.TextColor(theme.Ink))
	})
	none := func() bool { return len(l.e.Record.Get().Saved) == 0 }
	never := func() bool { return false }
	component.EndMenu(key, open, locales.EditorMore, theme.SavedMenu, func() {
		row := func(glyph *ui.SVG, label func() string, off func() bool, line bool, press func()) {
			component.Pressable(func() {
				if open.Peek() { // a menu fading out takes no second press
					open.Set(false)
					press()
				}
			}).Label(label).Disabled(off).Style(s.Width(s.Fill), s.Height(theme.SavedMenuRow)).Children(func() {
				grey := s.Disabled(s.TextColor(theme.BtnSecondaryDisabledText))
				ui.Row().Style(component.Sink, s.Size(s.Fill, s.Fill), s.Align(s.Center), s.Gap(theme.Space16)).Children(func() {
					ui.Icon(glyph).Style(s.NoShrink(true), s.Size(s.Px(theme.SavedMenuIcon), s.Px(theme.SavedMenuIcon)), s.TextColor(theme.Ink), grey)
					text(label, theme.Text14, theme.Ink).AccessHidden(true).Style(s.FontWeight(s.Semibold), s.SingleLine(true), grey)
				})
				if line {
					rowLine(0)
				}
			})
		}
		row(importIcon, locales.ImportTitle, never, true, func() { l.start() })
		row(exportAllIcon, locales.ExportAll, none, true, func() {
			l.whole(func() {
				l.endSearch()
				l.picked.Replace(ui.Untrack(l.matches)...)
				l.choosing.Set(true)
				l.exporting.Set(true)
			})
		})
		row(pickIcon, locales.PickSaved, none, false, func() { l.choosing.Set(true) })
	})
}

// rowLine is the thin line under a row, from left on.
func rowLine(left float32) ui.Element {
	return ui.Box().Style(s.Position(s.Absolute), s.Left(left), s.Right(0), s.Bottom(0), s.Height(theme.RowLine), s.Background(theme.Line))
}

// choiceHeader is the header while games are chosen: 取消, how many or what,
// and 全选.
func choiceHeader(title func() string, cancel func(), all func() bool, toggle func(), off func() bool) {
	ui.Row().Style(s.NoShrink(true), s.Height(theme.SavedKey), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
		ui.Row().Style(s.Position(s.Absolute), s.Insets(0), s.PaddingX(theme.SavedKey*2), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			text(title, theme.Title18, theme.Ink).Style(s.SingleLine(true))
		})
		component.HeaderAction(locales.Cancel, cancel).Style(s.PaddingLeft(theme.Space20))
		component.HeaderAction(func() string {
			if all() {
				return locales.PickNone()
			}
			return locales.PickAll()
		}, toggle).Disabled(off)
	})
}

func (l *library) choosingHeader() {
	all := func() bool {
		ids := l.matches()
		return len(ids) > 0 && l.complete() && !slices.ContainsFunc(ids, func(id string) bool { return !l.picked.Has(id) })
	}
	choiceHeader(func() string { return locales.PickedCount(len(l.chosen())) }, l.unchoose, all, func() {
		// Games the search leaves out stay as they are.
		l.whole(func() {
			on := !ui.Untrack(all)
			for _, id := range ui.Untrack(l.matches) {
				l.picked.Set(id, on)
			}
		})
	}, func() bool { return len(l.matches()) == 0 })
}

func (l *library) list() {
	ui.Column().Style(s.NoShrink(true), s.Height(theme.SavedKey), s.MarginX(theme.Space20), s.Justify(s.Center)).Children(func() {
		ui.Show(l.searching.Get, l.searchField, l.count)
		rowLine(0)
	})
	ui.Show(func() bool { return len(l.items.Get()) == 0 && l.query.Get() != "" }, func() {
		text(locales.NoMatch, theme.Text14, theme.InkMuted).Style(s.AlignSelf(s.Center), s.MarginTop(theme.Space32+theme.Space20))
	})
	ui.List(l.items, func(it libraryItem) string { return it.key }, func(it libraryItem, _ ui.ListRow) {
		if it.month {
			ui.Row().Style(s.Height(theme.SavedMonth), s.Align(s.Center), s.Gap(theme.Space8)).Children(func() {
				ui.Box().Style(s.Size(s.Px(theme.SavedMonthBar), s.Px(theme.SavedMonthMark)), s.Background(theme.Gold))
				text(it.name, theme.Text12, theme.GoldText).Style(s.FontWeight(s.Semibold))
			})
			return
		}
		l.row(it)
	}).Label(locales.PageSavedGames).Style(s.Grow(1), s.MinHeight(0), s.PaddingX(theme.Space20))
}

// count is how many games there are, or are loaded so far, and 搜索.
func (l *library) count() {
	ui.Row().Style(s.Height(s.Fill), s.Align(s.Center)).Children(func() {
		n := func() int { return len(l.e.Record.Get().Saved) }
		ui.Show(l.complete, func() {
			// The number is larger than the words around it.
			part := func(of func(before, number, after string) string) func() string {
				return func() string {
					all, number := locales.SavedTotal(n()), strconv.Itoa(n())
					before, after, ok := strings.Cut(all, number)
					if !ok {
						return of(all, "", "")
					}
					return of(strings.TrimSpace(before), number, strings.TrimSpace(after))
				}
			}
			ui.Row().Style(s.Align(s.Baseline), s.Gap(theme.Space4)).Children(func() {
				before := part(func(b, _, _ string) string { return b })
				text(before, theme.Text12, theme.InkMuted).Hidden(func() bool { return before() == "" })
				text(part(func(_, n, _ string) string { return n }), theme.Text14, theme.Ink).Style(s.FontWeight(s.Semibold))
				text(part(func(_, _, a string) string { return a }), theme.Text12, theme.InkMuted)
			})
		}, func() {
			ui.Show(func() bool { return l.e.Record.Get().MoreFailed }, func() {
				component.Pressable(l.e.Core.MoreSavedGames).Label(locales.SavedMoreFailed).Style(s.Height(s.Fill), s.Align(s.Center)).Children(func() {
					text(locales.SavedMoreFailed, theme.Text12, theme.Danger).AccessHidden(true)
				})
			}, func() {
				text(func() string {
					if n() == 0 {
						return ""
					}
					return locales.SavedLoaded(n())
				}, theme.Text12, theme.InkMuted)
			})
		})
		ui.Box().Style(s.Grow(1))
		component.Pressable(func() { l.searching.Set(true) }).Label(locales.Search).Style(s.NoShrink(true), s.Height(s.Fill), s.MinWidth(theme.SavedKey)).Children(func() {
			ui.Row().Style(component.Sink, s.Height(s.Fill), s.Align(s.Center), s.Gap(theme.Space8)).Children(func() {
				ui.Icon(searchIcon).Style(s.NoShrink(true), s.Size(s.Px(theme.RowIcon), s.Px(theme.RowIcon)), s.TextColor(theme.Ink))
				text(locales.Search, theme.Text12, theme.Ink).AccessHidden(true).Style(s.FontWeight(s.Semibold))
			})
		})
	})
}

func (l *library) searchField() {
	ui.Row().Style(s.Height(s.Fill), s.Align(s.Center)).Children(func() {
		ui.Box().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
			in := component.TextInput(l.query, locales.SearchSaved, nil, nil)
			in.Label(locales.SearchSaved)
			in.ReturnKey(ui.ReturnSearch)
			in.Style(s.Height(theme.SavedSearch))
			in.AutoFocus()
		})
		component.Pressable(l.endSearch).Label(locales.Cancel).Style(s.NoShrink(true), s.Height(s.Fill), s.MinWidth(theme.SavedKey), s.PaddingLeft(theme.Space12), s.Align(s.Center), s.Justify(s.End)).Children(func() {
			text(locales.Cancel, theme.Text14, theme.Ink).AccessHidden(true).Style(component.Sink, s.FontWeight(s.Semibold), s.NoWrap(true))
		})
	})
}

// row is one saved game. It opens the detail, or is chosen while games are;
// a long press starts that.
func (l *library) row(it libraryItem) {
	on := func() bool { return l.choosing.Get() && l.picked.Has(it.key) }
	line := component.Pressable(func() {
		if l.choosing.Peek() {
			l.picked.Toggle(it.key)
			return
		}
		l.e.Core.OpenSavedGame(it.key)
		l.e.Open(core.PageSavedGames, it.key)
	}).Label(it.name).Checked(on).OnLongPress(func() {
		l.choosing.Set(true)
		l.picked.Add(it.key)
	})
	line.Style(s.Width(s.Fill), s.Height(theme.SavedRowHeight)).Children(func() {
		pickedFace(on)
		ui.Row().Style(component.Sink, s.Size(s.Fill, s.Fill), s.Align(s.Center)).Children(func() {
			ui.Show(l.choosing.Get, func() { checkMark(on).Style(s.MarginRight(theme.SavedCheckGap)) })
			book(it.position)
			rowText(it.name, it.line).Style(s.MarginLeft(theme.SavedBookGap))
			ui.Show(func() bool { return !l.choosing.Get() }, rowArrow)
		})
		rowLine(theme.SavedBook + theme.SavedBookGap).Hidden(on)
	})
}

// rowText is the two lines of a game: its name, and what is said of it.
func rowText(name, line string) ui.Element {
	return ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
		text(name, theme.Text15, theme.Ink).Style(s.SingleLine(true))
		text(line, theme.Text12, theme.InkMuted).Style(s.SingleLine(true))
	})
}

func rowArrow() {
	ui.Icon(nextIcon).Style(s.NoShrink(true), s.Size(s.Px(theme.RowArrow), s.Px(theme.RowArrow)), s.TextColor(theme.Ink), s.MarginLeft(theme.Space8))
}

// pickedFace is what lies under a row chosen.
func pickedFace(on func() bool) {
	ui.Box().Hidden(func() bool { return !on() }).Style(s.Position(s.Absolute), s.Left(-theme.SavedPick), s.Right(-theme.SavedPick),
		s.Top(theme.SavedPickInset), s.Bottom(theme.SavedPickInset), s.Radius(theme.RadiusMd), s.Background(theme.ListSelected))
}

func checkMark(on func() bool) ui.Element {
	return ui.Row().Style(s.NoShrink(true), s.Size(s.Px(theme.SavedCheck), s.Px(theme.SavedCheck)), s.Align(s.Center), s.Justify(s.Center),
		s.Radius(theme.RadiusFull), s.BorderWidth(theme.SavedCheckEdge), s.Dynamic(func() s.Attr {
			if on() {
				return s.Of(s.BorderColor(theme.Ink), s.Background(theme.Ink))
			}
			return s.BorderColor(theme.ListCheckBorder)
		})).Children(func() {
		ui.Show(on, func() {
			ui.Icon(pickedIcon).Style(s.NoShrink(true), s.Size(s.Px(theme.SavedCheck), s.Px(theme.SavedCheck)), s.TextColor(theme.Paper))
		})
	})
}

// exportPanel confirms the export of the games chosen, shows how far it is,
// and hands the file to the system.
func (l *library) exportPanel() {
	e, c := l.e, ui.Current()
	name := func() string {
		games := l.chosen()
		switch {
		case len(games) == 1:
			return fileName(games[0].Name, locales.PageSavedGames()) + ".pgn"
		case l.complete() && len(games) == len(e.Record.Get().Saved):
			return fileName(locales.FileAll(time.Now().Format("20060102")), "") + ".pgn"
		}
		return fileName(locales.FileSome(len(games)), "") + ".pgn"
	}
	ui.Watch(l.exporting.Get, func(open, _ bool) {
		l.failed.Set(false)
		if !open {
			l.job.stop()
		}
	})
	export := func() {
		games := ui.Untrack(l.chosen)
		if len(games) == 0 || l.job.running.Peek() || l.saving.Peek() || !l.exporting.Peek() {
			return
		}
		l.failed.Set(false)
		file, ids := ui.Untrack(name), make([]string, len(games))
		for i, g := range games {
			ids[i] = g.ID
		}
		l.job.run(func(tag int) { e.Core.ExportSavedGames(tag, ids) }, func(j record.Job) {
			if j.Failed {
				l.failed.Set(true)
				return
			}
			l.saving.Set(true)
			e.SaveFile(file, j.Data, func(saved bool, err error) {
				l.saving.Set(false)
				switch {
				case err != nil: // the choice stays for another try
					l.failed.Set(true)
				case saved:
					l.exporting.Set(false)
					l.unchoose()
					component.ShowToast(c, locales.ExportedCount(len(ids)))
				default:
					l.exporting.Set(false)
					component.ShowToast(c, locales.ExportCanceled())
				}
			})
		})
	}
	component.Sheet(l.exporting, func() string {
		if l.complete() && len(l.chosen()) == len(e.Record.Get().Saved) {
			return locales.ExportAllTitle()
		}
		return locales.ExportPickedTitle()
	}, func() {
		n := func() int { return len(l.chosen()) }
		fact(locales.FactPicked, func() string { return locales.GamesN(n()) })
		fact(locales.FactFormat, func() string { return "PGN" })
		fact(locales.FactWay, func() string {
			if n() == 1 {
				return locales.WaySingle()
			}
			return locales.WayMerged()
		})
		fact(locales.FactFile, func() string { return shortFile(name()) })
	}, func() {
		note(func() string {
			if l.failed.Get() {
				return locales.ExportFailed()
			}
			return ""
		})
		jobFoot(l.job, locales.ReadingGames, func() { l.exporting.Set(false) }, func() {
			component.PrimaryButton(component.Normal, func() string {
				if l.failed.Get() {
					return locales.Retry()
				}
				return locales.ConfirmExport()
			}, export).Style(s.Width(s.Fill)).Disabled(func() bool { return len(l.chosen()) == 0 || l.saving.Get() })
		})
	})
}

// fact is a line of a panel that confirms: what, and how much of it.
func fact(label, value func() string) {
	ui.Row().Style(s.NoShrink(true), s.Height(theme.SavedFact), s.Align(s.Center), s.Gap(theme.Space16)).Children(func() {
		ui.Text(label).Style(component.TextStyle(theme.ReplayNote), s.FontWeight(s.Regular), s.NoShrink(true), s.TextColor(theme.InkMuted))
		ui.Text(value).Style(component.TextStyle(theme.ReplayNote), s.FontWeight(s.Semibold), s.Grow(1), s.Basis(0), s.MinWidth(0), s.SingleLine(true), s.TextAlign(s.End), s.TextColor(theme.Ink))
	})
}

// note is what went wrong, over the keys of a panel; "" for nothing.
func note(of func() string) {
	text(of, theme.Text12, theme.Danger).Hidden(func() bool { return of() == "" }).Style(s.AlignSelf(s.Center), s.TextAlign(s.Center), s.MarginTop(theme.Space8))
}

// jobFoot is the foot of a panel: key, and while the work goes on how far it
// is, with 停止.
func jobFoot(j *savedJob, say func(done, total int) string, stop, key func()) {
	ui.Column().Style(s.PaddingTop(theme.Space12)).Children(func() {
		ui.Show(j.running.Get, func() {
			text(func() string { d := j.done.Get(); return say(d[0], d[1]) }, theme.Text14, theme.InkMuted).Style(s.AlignSelf(s.Center), s.MarginBottom(theme.Space8))
			component.SecondaryButton(component.Normal, locales.Stop, stop).Style(s.Width(s.Fill))
		}, key)
	})
}

// savedJob is the page's work on many saved games (record.Job): one at a
// time, whose end is told once, and never to a page left meanwhile.
type savedJob struct {
	e       Env
	tag     int // of the work awaited; 0 for none
	then    func(record.Job)
	running *ui.Signal[bool]
	done    *ui.Signal[[2]int] // and of how many
}

// jobTag tells the work of one page from that of the page before it.
var jobTag int

func newSavedJob(e Env) *savedJob {
	j := &savedJob{e: e, running: ui.NewSignal(false), done: ui.NewSignal([2]int{})}
	ui.WatchFunc(e.Record.Get, func(now, _ record.Snapshot) {
		if j.tag == 0 || now.Job.Tag != j.tag {
			return
		}
		j.done.Set([2]int{now.Job.Done, now.Job.Total})
		if !now.Job.Running {
			then := j.then
			j.end()
			e.Core.StopSavedGames() // the core keeps no file for longer
			then(now.Job)
		}
	}, nil)
	ui.OnCleanup(j.stop)
	return j
}

func (j *savedJob) end() {
	j.tag, j.then = 0, nil
	j.running.Set(false)
}

func (j *savedJob) run(do func(tag int), then func(record.Job)) {
	jobTag++
	j.tag, j.then = jobTag, then
	j.done.Set([2]int{})
	j.running.Set(true)
	do(j.tag)
}

// stop gives the work up: then is not called.
func (j *savedJob) stop() {
	if j.tag != 0 {
		j.end()
		j.e.Core.StopSavedGames()
	}
}
