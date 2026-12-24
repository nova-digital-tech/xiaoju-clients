package page

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core/local"
	"github.com/nova-digital-tech/xiaoju-clients/core/record"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// menuPanel is the menu: 摆棋操作 or 模拟操作.
func (p *study) menuPanel(paste func()) {
	size, safe := p.c.Size(), p.c.SafeArea()
	ui.DialogBase(p.menu, func(backdrop, panel ui.Element) {
		editing := ui.Untrack(p.editing)
		title := locales.PlayMenu
		if editing {
			title = locales.EditMenu
		}
		backdrop.Style(s.Background(theme.Scrim), s.Justify(s.End), s.Dynamic(func() s.Attr {
			in := safe.Get()
			if p.wide() {
				v := p.l().menuSpot()
				return s.Of(s.Align(s.Start), s.Padding(in.Top+theme.ReplayEdge, 0, in.Bottom+v.Foot, in.Left+v.Left))
			}
			return s.Of(s.Align(s.Center), s.Padding(in.Top+theme.ReplayEdge, 0, in.Bottom+13*p.l().popup()))
		}))
		p.panel(panel).Label(title).Style(s.MinHeight(0), s.PaddingBottom(theme.Space12-1), s.Dynamic(func() s.Attr {
			if p.wide() {
				return s.Of(s.Shrink(1), s.Width(p.l().menuSpot().Width), s.Scale(1))
			}
			in, k := safe.Get(), p.l().popup()
			return s.Of(s.Width(theme.PopupSheet), s.Scale(k), s.Origin(0.5, 1), s.MaxHeight((size.Get().Height-in.Top-in.Bottom-2*theme.ReplayEdge)/k))
		}))
		ui.Row().Style(s.NoShrink(true), s.Height(53), s.Padding(0, 5, 0, 20), s.Align(s.Center)).Children(func() {
			p.text(title, theme.Title18, inkText).Style(s.Grow(1), s.Basis(0), s.LetterSpacing(1))
			p.plainKey(locales.Close, theme.ReplayKey, func() { p.menu.Set(false) }, func() {
				ui.Icon(closeIcon).Style(s.Size(s.Px(theme.ReplayPlayIcon), s.Px(theme.ReplayPlayIcon)), p.ink(inkText))
			})
		})
		row := func(glyph *ui.SVG, label, note func() string, danger bool, do func()) {
			ink := inkText
			if danger {
				ink = inkRed
			}
			component.Pressable(func() {
				if p.menu.Peek() { // pressed already; the menu is going
					p.menu.Set(false)
					do()
				}
			}).Label(label).Style(s.NoShrink(true), p.high(theme.StudyMenuRow), s.PaddingX(17)).Children(func() {
				ui.Box().AccessHidden(true).Style(s.Position(s.Absolute), s.Insets(0, 17), s.Bottom(s.Auto), s.Height(1), s.Dynamic(func() s.Attr { return s.Background(p.look().Edge) }))
				ui.Row().Style(component.Sink, s.Grow(1), s.PaddingX(2), s.Align(s.Center), s.Gap(14)).Children(func() {
					ui.Icon(glyph).Style(s.NoShrink(true), s.Size(s.Px(theme.StudyMenuIcon), s.Px(theme.StudyMenuIcon)), p.ink(ink))
					p.text(label, theme.StudyItem, ink).AccessHidden(true).Style(s.Grow(1), s.Basis(0))
					if note != nil {
						p.text(note, theme.ReplayNote, inkSub).AccessHidden(true).Style(s.NoShrink(true), s.PaddingRight(9))
					}
				})
			})
		}
		fen := func() string { return "FEN" }
		ui.ScrollView().Style(s.Shrink(1), s.MinHeight(0)).Children(func() {
			row(keepIcon, locales.SaveStudy, nil, false, func() { p.askSave(StudySaving{}, nil) })
			row(flipIcon, locales.FlipBoard, func() string {
				if p.s.Get().Editor.Flipped {
					return locales.BoardFlipped()
				}
				return ""
			}, false, p.e.Core.StudyFlip)
			row(copyIcon, locales.CopyPosition, fen, false, p.copyFEN)
			if editing {
				row(pasteIcon, locales.PastePosition, fen, false, paste)
			} else {
				row(againIcon, locales.Restart, nil, false, func() { p.finish(local.StudyRestart) })
			}
			row(gearIcon, locales.BoardSettings, func() string { return "›" }, false, func() { p.setting.Set(true) })
			if editing {
				row(trashIcon, locales.ClearBoard, nil, true, func() {
					if !p.s.Peek().Editor.Bare() {
						p.clearing.Set(true)
					}
				})
			}
		})
	})
}

// ask is a dialog with a title and what body makes under it.
func (p *study) ask(open *ui.Signal[bool], title func() string, body func()) {
	p.dialog(open, title, theme.StudyDialog, func(panel ui.Element) {
		panel.Style(s.Padding(theme.Space20, theme.Space20-1), s.Align(s.Stretch))
		p.text(title, theme.StudyConfirm, inkText).Style(s.TextAlign(s.Center), s.LetterSpacing(1))
		body()
	})
}

func (p *study) note(t func() string, step theme.TextStyle, c func(skin.Replay) s.Color, over float32) {
	ui.Text(t).Style(component.TextStyle(step), p.ink(c), s.TextAlign(s.Center), s.MarginTop(over))
}

// answers are the keys of a question: 取消, which closes it, and yes.
func (p *study) answers(open *ui.Signal[bool], yes func() string, main bool, do func()) {
	ui.Row().Style(s.NoShrink(true), s.Gap(10)).Children(func() {
		p.choice(locales.Cancel, false, func() { open.Set(false) }).Style(share(2))
		p.choice(yes, main, func() {
			if open.Peek() { // pressed already; the dialog is going
				do()
				open.Set(false)
			}
		}).Style(share(3))
	})
}

// questions are what the page asks before it drops or replaces something.
func (p *study) questions() {
	simple := func(open *ui.Signal[bool], title, text, yes func() string, do func()) {
		p.ask(open, title, func() {
			p.note(text, theme.Text14, inkSub, theme.Space12)
			ui.Box().Style(s.Height(theme.Space24))
			p.answers(open, yes, true, do)
		})
	}
	simple(p.clearing, locales.ClearTitle, locales.ClearText, locales.ClearConfirm, p.e.Core.StudyClear)
	simple(p.standard, locales.StandardTitle, locales.StandardText, locales.StandardConfirm, p.e.Core.StudyStandard)

	p.ask(p.branching, locales.BranchTitle, func() {
		n := p.s.Peek().Replacing
		p.note(func() string { return locales.BranchText(n) }, theme.Text14, inkSub, theme.Space12)
		ui.Box().Style(s.Height(theme.Space24))
		p.answers(p.branching, locales.BranchConfirm, true, func() { p.e.Core.StudyBranch(true) })
		if !ui.Untrack(p.e.me).Guest {
			p.plainKey(locales.SaveLineFirst, theme.ReplayKey, func() { p.askSave(StudySaving{Whole: true}, p.branching) }, func() {
				p.text(locales.SaveLineFirst, theme.Text14, inkAccent).AccessHidden(true).Style(s.FontWeight(s.Semibold))
			}).Style(s.MarginTop(theme.Space8))
		}
	})

	or := func(end, again, leave func() string) func() string {
		return func() string {
			switch next := p.next.Get(); {
			case next.Leave:
				return leave()
			case next.Then == local.StudyRestart:
				return again()
			}
			return end()
		}
	}
	p.ask(p.ending, or(locales.FinishTitle, locales.RestudyTitle, locales.QuitTitle), func() {
		st, guest := p.s.Peek(), ui.Untrack(p.e.me).Guest
		total := func(text func(int) string) func() string { return func() string { return text(st.Total) } }
		p.note(or(total(locales.FinishText), total(locales.RestudyText), total(locales.QuitText)), theme.Text14, inkText, theme.Space12)
		why, save := locales.UnsavedMoves, or(locales.SaveAndEnd, locales.SaveAndRestart, locales.SaveAndQuit)
		switch {
		case guest:
			why, save = locales.UnsavedGuest, locales.LoginToSave
		case st.Ply < st.Total:
			why = locales.UnsavedAhead
		}
		p.note(why, theme.ReplayNote, inkSub, theme.Space8)
		ui.Box().Style(s.Height(theme.Space20))
		p.choice(save, true, func() { p.askSave(p.next.Peek(), p.ending) })
		ui.Box().Style(s.Height(14))
		ui.Row().Style(s.NoShrink(true), s.Gap(theme.Space12)).Children(func() {
			p.choice(locales.Cancel, false, func() { p.ending.Set(false) }).Style(share(1))
			p.choice(or(locales.EndNow, locales.RestartNow, locales.QuitNow), false, func() {
				if p.ending.Peek() {
					p.ending.Set(false)
					p.goOn(p.next.Peek())
				}
			}).Style(share(1))
		})
	})

	// Closed without an answer, the game goes on.
	p.ask(p.resuming, locales.ResumeTitle, func() {
		st := p.s.Peek()
		what, loss := locales.ResumeSetup, locales.ResumeClear
		if st.Total > 0 {
			what, loss = func() string { return locales.ResumeText(st.Total, st.Ply) }, locales.ResumeLoss
		}
		p.note(what, theme.Text14, inkText, theme.Space12)
		if st.Total == 0 || st.Unsaved {
			p.note(loss, theme.ReplayNote, inkSub, theme.Space8)
		}
		ui.Box().Style(s.Height(theme.Space20))
		ui.Row().Style(s.NoShrink(true), s.Gap(theme.Space12)).Children(func() {
			p.choice(locales.SetUpAgain, false, func() {
				if p.resuming.Peek() {
					p.resuming.Set(false)
					if st.Playing {
						p.e.Core.StudyEnd()
					}
					if st.Total == 0 {
						p.e.Core.StudyClear()
					}
				}
			}).Style(share(1))
			p.choice(locales.ResumeStudy, true, func() { p.resuming.Set(false) }).Style(share(1))
		})
	})
}

// saveDialog is 保存棋谱. It stays, with the name typed, until the server keeps
// the game; the core then ends or restarts it. Closed before that, it goes
// back to the question it came from.
func (p *study) saveDialog() {
	e := p.e
	busy := func() bool { return e.Record.Get().Busy }
	problem := ui.NewSignal("")
	ask := onAnswer(e, func(r record.Snapshot) {
		if r.SavedID == "" {
			problem.Set(locales.SaveFailed())
			return
		}
		what := p.save.Peek()
		if what.Then != local.StudyStay || what.Leave {
			p.came = nil
		}
		p.saving.Set(false)
		if what.Leave {
			p.leave()
		}
		p.say(locales.SavedToast)
	})
	ui.Watch(p.saving.Get, func(now, _ bool) {
		switch {
		case now:
			problem.Set("")
		case e.Record.Peek().Busy:
			p.saving.Set(true) // what is under way cannot be called back
		case p.came != nil:
			from := p.came
			from.Set(true)
			p.came = nil
		}
	})
	p.ask(p.saving, locales.SaveStudy, func() {
		st, what := p.s.Peek(), p.save.Peek()
		n := st.Ply
		if what.Whole {
			n = st.Total
		}
		name := ui.NewSignal(locales.SavePositionName())
		if st.Playing {
			name = ui.NewSignal(locales.SaveStudyName(n))
		}
		submit := func() {
			n := strings.TrimSpace(name.Peek())
			if n == "" {
				problem.Set(locales.NameMissing())
				return
			}
			if e.Record.Peek().Busy || !p.saving.Peek() {
				return
			}
			problem.Set("")
			what := p.save.Peek()
			ask(func() { e.Core.StudySave(n, what.Whole, what.Then) })
		}
		p.note(func() string {
			switch {
			case what.Whole:
				return locales.SaveScopeWhole(n)
			case n == 0:
				return locales.SaveScopePosition(sideName(st.First))
			}
			return locales.SaveScopeStep(sideName(st.First), n)
		}, theme.Text14, inkSub, theme.Space8)
		ui.Box().Style(s.Height(theme.Space12))
		in := component.TextInput(name, locales.SavedName, nil, submit)
		in.Label(locales.SavedName).Error(problem.Get)
		in.MaxLength(maxSavedName).ReturnKey(ui.ReturnDone).OnChange(func() { problem.Set("") }).Disabled(busy)
		in.AutoFocus()
		ui.Text(problem.Get).AccessHidden(true).Style(component.TextStyle(theme.Text12), s.Height(theme.Space32), s.PaddingY(theme.Space8), s.TextAlign(s.Center), s.FontWeight(s.Semibold),
			p.ink(inkRed))
		label := locales.SaveToMine
		switch {
		case what.Leave:
			label = locales.SaveAndQuit
		case what.Then == local.StudyEnd:
			label = locales.SaveAndEnd
		case what.Then == local.StudyRestart:
			label = locales.SaveAndRestart
		}
		ui.Row().Style(s.NoShrink(true), s.Gap(10)).Children(func() {
			p.choice(locales.Cancel, false, func() { p.saving.Set(false) }).Style(share(2)).Disabled(busy)
			p.choice(label, true, submit).KeepFocus().Style(share(3)).Disabled(busy)
		})
	})
}
