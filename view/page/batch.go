package page

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core/local"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/core/record"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// batch is the import of a file with several games (product doc §9.2): they
// are listed, the new ones chosen, and those chosen are saved one by one.
// Nothing is sent before the user confirms.
type batch struct {
	e      Env
	job    *savedJob
	file   *ui.Signal[string] // "" while there is no import
	games  *ui.Signal[[]batchGame]
	picked *ui.Set[int] // by place in the file

	unchecked  *ui.Signal[bool] // which games are saved already is not known
	confirming *ui.Signal[bool]
	previewing *ui.Signal[bool]
	refused    *ui.Signal[bool] // why the game looked at cannot be imported
	at         *ui.Signal[int]  // the game looked at
	result     *ui.Signal[bool]
	reasons    *ui.Signal[bool]
	sums       *ui.Signal[batchSums]
}

// batchGame is a game of the file, with what is known of it by now.
type batchGame struct {
	*record.Imported
	name        string
	kept, saved bool // on the server before, and by this import
}

// batchSums are what an import came to. failed were refused, with why the
// last one was; left were not sent, as the user stopped.
type batchSums struct {
	failed, left int
	why          string
}

func newBatch(e Env, job *savedJob) *batch {
	b := &batch{e: e, job: job, file: ui.NewSignal(""), games: ui.NewSignalFunc[[]batchGame](nil, nil), picked: ui.NewSet[int](),
		unchecked: ui.NewSignal(false), confirming: ui.NewSignal(false), previewing: ui.NewSignal(false), refused: ui.NewSignal(false),
		at: ui.NewSignal(0), result: ui.NewSignal(false), reasons: ui.NewSignal(false), sums: ui.NewSignal(batchSums{})}
	b.panels()
	return b
}

func (b *batch) open() bool { return b.file.Get() != "" }

// begin lists games, those of one file, and looks for the ones saved already.
func (b *batch) begin(games []*record.Imported) {
	list := make([]batchGame, len(games))
	for i, g := range games {
		list[i] = batchGame{Imported: g, name: firstRunes(g.Name, 100)}
		if g.Name == "" {
			list[i].name = locales.GameNo(i + 1)
		}
	}
	b.picked.Clear()
	b.games.Set(list)
	b.file.Set(games[0].File)
	b.check(func() {
		for i, g := range b.games.Peek() {
			b.picked.Set(i, g.Err == nil && !g.kept)
		}
	})
}

// close gives the import up. What it saved stays.
func (b *batch) close() {
	b.job.stop()
	b.file.Set("")
	b.games.Set(nil)
	b.picked.Clear()
	for _, p := range []*ui.Signal[bool]{b.unchecked, b.confirming, b.previewing, b.refused, b.result, b.reasons} {
		p.Set(false)
	}
}

// inputs are the games at the places given, as they are sent.
func (b *batch) inputs(places []int) []protocol.RecordInput {
	in := make([]protocol.RecordInput, len(places))
	for k, i := range places {
		g := b.games.Peek()[i]
		in[k] = g.RecordInput
		in[k].Name = g.name
	}
	return in
}

// places are the games of the file that ok holds for, in its order.
func (b *batch) places(ok func(i int, g batchGame) bool) (places []int) {
	for i, g := range b.games.Get() {
		if ok(i, g) {
			places = append(places, i)
		}
	}
	return places
}

func (b *batch) mark(places []int, set func(k int, g *batchGame)) {
	games := slices.Clone(b.games.Peek())
	for k, i := range places {
		set(k, &games[i])
	}
	b.games.Set(games)
}

// check finds which of the games not saved by this import are on the server,
// then runs then.
func (b *batch) check(then func()) {
	places := ui.Untrack(func() []int { return b.places(func(_ int, g batchGame) bool { return g.Err == nil && !g.saved }) })
	if len(places) == 0 {
		return
	}
	b.unchecked.Set(true)
	in := b.inputs(places)
	b.job.run(func(tag int) { b.e.Core.CheckImport(tag, in) }, func(j record.Job) {
		if j.Failed {
			return
		}
		b.unchecked.Set(false)
		b.mark(places, func(k int, g *batchGame) { g.kept = j.Duplicate[k] })
		then()
	})
}

func (b *batch) chosen() []int {
	return b.places(func(i int, _ batchGame) bool { return b.picked.Has(i) })
}

func (b *batch) bad() []int { return b.places(func(_ int, g batchGame) bool { return g.Err != nil }) }

// send saves the games chosen, one after another.
func (b *batch) send() {
	places := ui.Untrack(b.chosen)
	if len(places) == 0 || b.job.running.Peek() || !b.open() {
		return
	}
	in := b.inputs(places)
	b.job.run(func(tag int) { b.e.Core.ImportGames(tag, in) }, func(j record.Job) {
		b.mark(places, func(k int, g *batchGame) { g.saved = j.Saved[k] })
		sums := batchSums{left: len(places) - j.Done}
		for k, i := range places {
			if j.Saved[k] {
				b.picked.Delete(i)
			} else if k < j.Done {
				sums.failed++
			}
		}
		if sums.failed > 0 {
			sums.why = b.e.CodeText(j.Code)
		}
		b.sums.Set(sums)
		b.confirming.Set(false)
		b.result.Set(true)
	})
}

// again sends what is still to be saved. A game whose answer was lost can be
// on the server all the same, so the list is fetched anew and compared first.
func (b *batch) again() {
	before := b.games.Peek()
	b.e.Core.ListSavedGames()
	b.confirming.Set(true)
	b.check(func() {
		places := ui.Untrack(b.chosen)
		b.mark(places, func(k int, g *batchGame) {
			if g.kept && !before[places[k]].kept {
				g.saved = true
				b.picked.Delete(places[k])
			}
		})
		if len(ui.Untrack(b.chosen)) == 0 {
			b.sums.Set(batchSums{})
			b.confirming.Set(false)
			b.result.Set(true)
			return
		}
		b.send()
	})
}

// finish goes back to the list, which is fetched anew.
func (b *batch) finish() {
	b.close()
	b.e.Core.ListSavedGames()
}

func (b *batch) view() {
	can := func(_ int, g batchGame) bool { return g.Err == nil && !g.saved }
	all := func() bool {
		places := b.places(can)
		return len(places) > 0 && len(places) == len(b.chosen())
	}
	choiceHeader(locales.ImportTitle, b.close, all, func() {
		on := !ui.Untrack(all)
		for _, i := range ui.Untrack(func() []int { return b.places(can) }) {
			b.picked.Set(i, on)
		}
	}, func() bool { return b.unchecked.Get() || len(b.places(can)) == 0 })
	ui.Row().Style(s.NoShrink(true), s.Height(theme.SavedFile), s.Margin(theme.Space8, theme.SavedFootEdge), s.PaddingX(theme.Space12), s.Align(s.Center), s.Gap(theme.Space12),
		s.Radius(theme.RadiusMd), s.BorderWidth(1), s.BorderColor(theme.Line), s.Background(theme.SurfaceSoft)).Children(func() {
		ui.Icon(bookIcon).Style(s.NoShrink(true), s.Size(s.Px(theme.RowIcon), s.Px(theme.RowIcon)), s.TextColor(theme.Ink))
		ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
			text(func() string { return shortFile(b.file.Get()) }, theme.Text14, theme.Ink).Style(s.FontWeight(s.Semibold), s.SingleLine(true))
			text(func() string {
				switch {
				case !b.unchecked.Get():
					return locales.BatchCount(len(b.games.Get()), len(b.chosen()), len(b.bad()))
				case b.job.running.Get():
					return locales.BatchChecking()
				}
				return locales.BatchCheckFailed()
			}, theme.Text12, theme.InkMuted).Style(s.SingleLine(true))
		})
		ui.Show(func() bool { return b.unchecked.Get() && !b.job.running.Get() }, func() {
			component.SecondaryButton(component.Small, locales.Retry, func() {
				b.check(func() {
					for i, g := range b.games.Peek() {
						b.picked.Set(i, g.Err == nil && !g.saved && !g.kept)
					}
				})
			}).Style(s.NoShrink(true))
		})
	})
	ui.List(b.rows, func(r batchRow) int { return r.at }, func(r batchRow, _ ui.ListRow) { b.row(r) }).
		Label(locales.ImportTitle).Style(s.Grow(1), s.MinHeight(0), s.PaddingX(theme.Space20))
	footKey(func() string { return locales.ImportPicked(len(b.chosen())) }, func() { b.confirming.Set(true) }).
		Disabled(func() bool { return b.unchecked.Get() || len(b.chosen()) == 0 })
}

// batchRow is a line of the list.
type batchRow struct {
	at              int
	name, line, tag string
	bad, saved      bool
}

func (b *batch) rows() []batchRow {
	games := b.games.Get()
	rows := make([]batchRow, len(games))
	for i, g := range games {
		r := batchRow{at: i, name: g.name, bad: g.Err != nil, saved: g.saved}
		switch {
		case r.bad:
			r.line, r.tag = dayLine(g.PlayedAt, locales.CannotRead()), locales.TagBad()
		default:
			r.line = dayLine(g.PlayedAt, plyLine(len(g.Moves)))
			switch {
			case g.saved:
				r.tag = locales.TagDone()
			case g.kept:
				r.tag = locales.TagKept()
			case g.Annotated:
				r.tag = locales.TagMain()
			}
		}
		rows[i] = r
	}
	return rows
}

// row is one game: its mark chooses it, the rest of it shows the game, or why
// it cannot be imported.
func (b *batch) row(r batchRow) {
	on := func() bool { return b.picked.Has(r.at) }
	ui.Row().Style(s.Width(s.Fill), s.Height(theme.SavedRowHeight), s.Align(s.Center)).Children(func() {
		pickedFace(on)
		const wide = theme.SavedCheck + theme.SavedCheckGap
		switch {
		case r.bad:
			ui.Row().AccessHidden(true).Style(s.NoShrink(true), s.Width(wide)).Children(func() {
				ui.Icon(crossIcon).Style(s.Size(s.Px(theme.SavedCheck), s.Px(theme.SavedCheck)), s.TextColor(theme.Danger))
			})
		case r.saved:
			ui.Box().Style(s.NoShrink(true), s.Width(wide))
		default:
			// What takes the press reaches past the mark, to the window's edge.
			component.Key(func() { b.picked.Toggle(r.at) }).Label(locales.PickName(r.name)).Role(ui.RoleCheckBox).Checked(on).Disabled(b.unchecked.Get).
				Style(s.NoShrink(true), s.Width(wide+theme.SavedPick), s.Height(s.Fill), s.Margin(0, 0, 0, -theme.SavedPick), s.PaddingLeft(theme.SavedPick), s.Align(s.Center), s.Justify(s.Start)).
				Children(func() { component.RowWash(false); checkMark(on) })
		}
		component.Key(func() {
			b.at.Set(r.at)
			if r.bad {
				b.refused.Set(true)
			} else {
				b.previewing.Set(true)
			}
		}).Label(r.name).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(s.Fill)).Children(func() {
			component.RowWash(false)
			ui.Row().Style(component.Sink, s.Size(s.Fill, s.Fill), s.Align(s.Center)).Children(func() {
				rowText(r.name, r.line)
				if r.tag != "" {
					c := theme.GoldText
					if r.bad {
						c = theme.Danger
					}
					text(r.tag, theme.Text12, c).Style(s.NoShrink(true), s.FontWeight(s.Semibold), s.MarginLeft(theme.Space12))
				}
				rowArrow()
			})
		})
		rowLine(wide).Hidden(on)
	})
}

// looked is the game looked at.
func (b *batch) looked() batchGame {
	if i, games := b.at.Get(), b.games.Get(); i < len(games) {
		return games[i]
	}
	return batchGame{Imported: &record.Imported{}}
}

func (b *batch) problem() string {
	if err := b.looked().Err; err != nil {
		return importProblem(err)
	}
	return ""
}

func (b *batch) panels() {
	c := ui.Current()
	component.ConfirmDialog(b.refused, component.Confirm{Title: locales.CannotImport,
		Text:    func() string { return b.problem() + "\n" + locales.OthersFine() },
		Confirm: locales.BackToList, OnConfirm: func() { b.refused.Set(false) }})

	component.FixedSheet(b.previewing, nil, func() string { return b.looked().name }, func() {
		i := b.at.Peek()
		g := b.games.Peek()[i]
		start, _ := local.ReadPosition(g.StartFEN) // valid, as record.Import checked
		ui.Show(func() bool { v := c.SafeArea().Get(); return c.Size().Get().Height-v.Top-v.Bottom >= theme.ImportLow }, func() {
			preview(b.e, start, theme.ImportBoard, component.AppOverlay, start.Side == rules.Red, locales.ImportStart, func() string {
				return locales.ImportSummary(sideName(start.Side), len(g.Moves))
			})
		})
		if g.Annotated {
			text(locales.ImportMainOnly, theme.Text12, theme.Danger).Style(s.NoShrink(true), s.SingleLine(true), s.AlignSelf(s.Center), s.MarginTop(theme.Space8))
		}
		component.PrimaryButton(component.Normal, func() string {
			switch {
			case g.saved:
				return locales.TagDone()
			case b.picked.Has(i):
				return locales.UnpickThis()
			}
			return locales.PickThis()
		}, func() {
			if b.previewing.Peek() { // pressed already; the panel is going
				b.picked.Toggle(i)
				b.previewing.Set(false)
			}
		}).Style(s.NoShrink(true), s.Width(s.Fill), s.MarginTop(theme.Space12)).Disabled(func() bool { return g.saved || b.unchecked.Get() })
	})

	// Closed while games are being saved, the import stops after the one
	// under way, and says what it came to.
	stop := func() {
		if b.unchecked.Peek() {
			b.job.stop() // nothing was sent yet, and nothing will be
			return
		}
		b.e.Core.StopSavedGames()
	}
	ui.Watch(b.confirming.Get, func(open, _ bool) {
		if !open && b.job.running.Peek() {
			stop()
		}
	})
	component.Sheet(b.confirming, locales.ConfirmImport, func() {
		n := func() int { return len(b.chosen()) }
		of := func(ok func(batchGame) bool) int {
			return len(b.places(func(i int, g batchGame) bool { return b.picked.Has(i) && ok(g) }))
		}
		fact(locales.FactPicked, func() string { return locales.GamesN(n()) })
		fact(locales.FactDup, func() string {
			if d := of(func(g batchGame) bool { return g.kept }); d > 0 {
				return locales.DupAgain(d)
			}
			return locales.DupNone()
		})
		fact(locales.FactBad, func() string { return locales.GamesN(len(b.bad())) })
		fact(locales.FactNotes, func() string {
			if of(func(g batchGame) bool { return g.Annotated }) > 0 {
				return locales.ImportSaveMain()
			}
			return locales.NotesNone()
		})
	}, func() {
		note(func() string {
			if b.unchecked.Get() && !b.job.running.Get() {
				return locales.BatchCheckFailed()
			}
			return ""
		})
		jobFoot(b.job, func(done, total int) string {
			if b.unchecked.Get() {
				return locales.BatchChecking()
			}
			return locales.Importing(done, total)
		}, stop, func() {
			component.PrimaryButton(component.Normal, func() string {
				if b.unchecked.Get() {
					return locales.Retry()
				}
				return locales.ConfirmImportN(len(b.chosen()))
			}, func() {
				if !b.confirming.Peek() {
					return
				}
				if b.unchecked.Peek() {
					b.again()
					return
				}
				b.send()
			}).Style(s.Width(s.Fill)).Disabled(func() bool { return len(b.chosen()) == 0 })
		})
	})
	b.resultDialogs()
}

// resultDialogs say what an import came to, and why games were left out.
func (b *batch) resultDialogs() {
	rest := func() int { v := b.sums.Get(); return v.failed + v.left }
	counts := func() string {
		saved := len(b.places(func(_ int, g batchGame) bool { return g.saved }))
		bad, v := len(b.bad()), b.sums.Get()
		say := locales.ImportedCount(saved) + "\n" + locales.LeftCount(len(b.games.Get())-saved-bad-rest(), bad)
		if v.failed > 0 {
			say += "\n" + locales.FailedCount(v.failed, v.why)
		}
		if v.left > 0 {
			say += "\n" + locales.StoppedCount(v.left)
		}
		return say
	}
	// The dialog's keys differ by what there is to do next.
	when := func(open *ui.Signal[bool], is func() bool, d component.Confirm) {
		shown := ui.NewSignal(false)
		ui.Watch(func() bool { return open.Get() && is() }, func(on, _ bool) { shown.Set(on) })
		confirm, cancel := d.OnConfirm, d.OnCancel
		d.OnConfirm = func() { open.Set(false); confirm() }
		if d.Cancel != nil {
			d.OnCancel = func() { open.Set(false); cancel() }
		}
		component.ConfirmDialog(shown, d)
	}
	look := func() {
		b.at.Set(ui.Untrack(b.bad)[0])
		b.reasons.Set(true)
	}
	when(b.result, func() bool { return rest() > 0 }, component.Confirm{Title: locales.ImportPart, Text: counts,
		Cancel: locales.BackToList, OnCancel: func() {},
		Confirm: func() string { return locales.RetryCount(rest()) }, OnConfirm: b.again})
	when(b.result, func() bool { return rest() == 0 && len(b.bad()) > 0 }, component.Confirm{Title: locales.ImportDone, Text: counts,
		Cancel: locales.BadReasons, OnCancel: look, Confirm: locales.Finish, OnConfirm: b.finish})
	when(b.result, func() bool { return rest() == 0 && len(b.bad()) == 0 }, component.Confirm{Title: locales.ImportDone, Text: counts,
		Confirm: locales.Finish, OnConfirm: b.finish})

	why := func() string { return b.looked().name + "\n" + b.problem() }
	back := func() { b.result.Set(true) }
	when(b.reasons, func() bool { return len(b.bad()) > 1 }, component.Confirm{Title: locales.BadReasons, Text: why,
		Cancel: locales.BackToCounts, OnCancel: back, Confirm: locales.NextBad, OnConfirm: func() {
			bad := ui.Untrack(b.bad)
			b.at.Set(bad[(slices.Index(bad, b.at.Peek())+1)%len(bad)])
			b.reasons.Set(true)
		}})
	when(b.reasons, func() bool { return len(b.bad()) == 1 }, component.Confirm{Title: locales.BadReasons, Text: why,
		Confirm: locales.BackToCounts, OnConfirm: back})
}
