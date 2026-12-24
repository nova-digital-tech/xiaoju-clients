package page

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core/record"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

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
			return fileName(locales.FileAll(c.Now().Format("20060102")), "") + ".pgn"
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
