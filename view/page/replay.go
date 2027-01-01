package page

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/core/record"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// replayPace is how long a move stays at speed 1 when the replay plays.
const replayPace = 1500 * time.Millisecond

// replaySpeeds are the speeds in the order the key goes through them.
var replaySpeeds = [...]float64{1, 2, 0.5}

// noTarget is a replay that plays to the end of the game.
const noTarget = -1

// The icons of the replay, as the visual draft draws them.
var (
	firstIcon    = replayIcon("M5 5V19M19 5L9 12L19 19Z")
	stepBackIcon = replayIcon("M17 5L7 12l10 7z")
	stepIcon     = replayIcon("M7 5l10 7L7 19z")
	lastIcon     = replayIcon("M5 5l10 7L5 19zM19 5v14")
	playIcon     = component.FilledIcon(24, 1.8, "M7 4L19 12L7 20Z")
	haltIcon     = component.FilledIcon(24, 1.8, "M6 6H18V18H6Z")
	saveIcon     = replayIcon("M12 6Q8 3 2 4V19Q9 18 12 21Q15 18 22 19V4Q16 3 12 6V21")
	branchIcon   = replayIcon("M6 17a2.4 2.4 0 1 1-4.8 0a2.4 2.4 0 1 1 4.8 0M6 15l5-5 3 2 6-9m-5 1 5-1 1 5")
	chooseIcon   = replayIcon("M6 9l6 6 6-6")
)

func replayIcon(path string) *ui.SVG { return component.LineIcon(24, 1.8, path) }

// replay is the replay of a local record (P27) or of a saved game (P29): the
// board, the keys that play the game and step through it, its moves, 录入棋谱 or
// 棋谱管理, and 从这里下, which tries moves from the position shown. Its state is the page's, whatever the layout
// and the skin. The one timer is wait's.
type replay struct {
	surface
	game func() record.Game // the record of P27
	book *savedBook         // the saved game of P29, nil on P27

	speed   *ui.Signal[int] // of replaySpeeds
	playing *ui.Signal[bool]
	until   *ui.Signal[int] // the move to stop at, or noTarget
	cancel  func()          // of the move that waits, nil for none

	trial  *ui.Signal[bool] // 从这里下 was pressed
	asking *ui.Signal[bool] // the dialog that picks a move is open
	bar    *ui.Signal[float64]
	left   *ui.Signal[bool] // another page is in front
	save   *saveGame        // P27's
}

func newReplay(e Env) *replay {
	p := &replay{
		speed: ui.NewSignal(0), playing: ui.NewSignal(false), until: ui.NewSignal(noTarget),
		trial: ui.NewSignal(false), asking: ui.NewSignal(false),
		bar: ui.NewSignal(0.0), left: ui.NewSignal(false),
	}
	p.surface = newSurface(e, p, theme.ReplayNote.Size, theme.ReplayLabel.Size)
	p.over = []*ui.Signal[bool]{p.asking}
	return p
}

// replayRecord is the replay of the local record id (P27). The row or the result that
// opens the page opens the core's replay; package view closes it once the page
// has left the stack.
func replayRecord(e Env, id int) {
	last := record.Game{} // stays while another page of the records is shown
	p := newReplay(e)
	e = p.e
	p.game = ui.NewMemoFunc(func() record.Game {
		for _, g := range e.Record.Get().Games {
			if g.ID == id {
				last = g
			}
		}
		return last
	}, nil).Get
	p.save = newSaveGame(e, func() string {
		g := p.game()
		return savedName(opponent(g), sourceTitle(g.Source), g.PlayedAt)
	}, func() string {
		g := p.game()
		return locales.SavedSummary(recordTitle(g), len(g.Moves))
	}, func(name string) { e.Core.SaveRecord(id, name) }, func() {
		// The account takes the records of this device over under new ids: the
		// core finds the game again, and the move shown.
		g, ply := p.game(), e.Replay.Peek().Ply
		e.LogIn(func() {
			e.goOn(pendingSave, g.PlayedAt)
			e.Core.ReplayRecordLike(g)
			e.Core.ReplayJump(ply)
		})
	})
	if e.goesOn(pendingSave, ui.Untrack(p.game).PlayedAt) {
		p.save.press()
	}
	p.over = append(p.over, p.save.open, p.save.login)
	p.page()
}

// page makes the page of the replay.
func (p *replay) page() {
	p.lifecycle()
	p.attend()
	p.keys()
	p.targetDialog()

	p.ground()
	ui.Show(p.ready, func() {
		p.stage(func(sq rules.Square) {
			if p.trial.Peek() {
				p.e.Core.SandboxTap(sq)
			}
		}, func() {}, p.columns, p.upright)
	}, p.waiting)
}

// lifecycle stops the replay whenever the page is out of sight, and gives up a
// trial once the page is left.
func (p *replay) lifecycle() {
	stop := func(now, was bool) {
		if now {
			p.stop()
		}
	}
	ui.Watch(p.c.WindowHidden().Get, stop)
	ui.Watch(p.e.Suspends.Get, func(_, _ int) { p.stop() })
	ui.Watch(func() bool { return !p.e.Replay.Get().Active }, stop)
	ui.Watch(p.listing.Get, stop)
	leave := func() {
		p.stop()
		p.listing.Set(false)
		for _, o := range p.over {
			o.Set(false)
		}
		p.endTrial()
	}
	// The router keeps a page it left.
	path := ui.Untrack(p.e.Router.Path)
	ui.Watch(func() bool { return p.e.Router.Path() != path }, func(gone, _ bool) {
		p.left.Set(gone)
		if gone {
			leave()
		}
	})
	ui.OnCleanup(leave)

	// The bar follows the move shown, and a drag of it goes to a move.
	ui.Watch(func() int { return p.e.Replay.Get().Ply }, func(n, _ int) { p.bar.Set(float64(n)) })
	ui.Watch(func() int { return int(math.Round(p.bar.Get())) }, func(n, _ int) {
		if n != p.e.Replay.Peek().Ply {
			p.seek(n)
		}
	})
}

// keys are the keyboard's: Space plays, and the arrows step through the game or
// the moves tried.
func (p *replay) keys() {
	step := func(i int) func() {
		return func() {
			if p.free() {
				p.step(i)
			}
		}
	}
	ui.Shortcut(0, ui.KeyLeft, step(1))
	ui.Shortcut(0, ui.KeyRight, step(2))
	ui.Shortcut(0, ui.KeySpace, func() {
		if p.free() && !p.trial.Peek() {
			p.play()
		}
	})
}

func (p *replay) back() {
	if p.trial.Peek() {
		p.endTrial()
		return
	}
	p.e.Router.Back()
}

// play is a press on the main key: 自动播放, 停止, or 重播 at the end.
func (p *replay) play() {
	r := p.e.Replay.Peek()
	switch {
	case p.playing.Peek():
		p.stop()
		return
	case r.Total == 0:
		return
	case r.Ply == r.Total:
		p.e.Core.ReplayFirst()
	}
	p.run(noTarget)
}

// run plays from the move shown to the move until.
func (p *replay) run(until int) {
	p.until.Set(until)
	p.playing.Set(true)
	p.wait()
}

// wait has the next move come at the speed chosen, in place of one that waits.
func (p *replay) wait() {
	p.drop()
	p.cancel = p.c.After(time.Duration(float64(replayPace)/replaySpeeds[p.speed.Peek()]), func() {
		p.cancel = nil
		r := p.e.Replay.Peek()
		end := r.Total
		if t := p.until.Peek(); t != noTarget {
			end = min(end, t)
		}
		if r.Ply < end {
			p.e.Core.ReplayJump(r.Ply + 1)
		}
		if r.Ply+1 >= end {
			p.stop()
			return
		}
		p.wait()
	})
}

func (p *replay) drop() {
	if p.cancel != nil {
		p.cancel()
		p.cancel = nil
	}
}

// stop pauses the replay at the move shown and forgets where it was to stop.
func (p *replay) stop() {
	p.drop()
	p.playing.Set(false)
	p.until.Set(noTarget)
}

func (p *replay) seek(n int) {
	p.listing.Set(false)
	p.turned() // another position under a press that is held
	if p.trial.Peek() {
		p.e.Core.SandboxJump(n)
		return
	}
	p.stop()
	p.e.Core.ReplayJump(n)
}

func (p *replay) stepBy(d int) {
	p.listing.Set(false)
	p.turned() // another position under a press that is held
	if p.trial.Peek() {
		p.e.Core.SandboxStep(d)
		return
	}
	p.stop()
	p.e.Core.ReplayStep(d)
}

// faster goes to the next speed; a replay that plays goes on.
func (p *replay) faster() {
	p.speed.Set((p.speed.Peek() + 1) % len(replaySpeeds))
	if p.playing.Peek() {
		p.wait()
	}
}

// tryFrom is 从这里下: the core's sandbox opens on the position shown.
func (p *replay) tryFrom() {
	p.stop()
	p.turned()
	p.e.Core.ReplayToSandbox()
	p.trial.Set(true)
}

// endTrial drops the moves tried; the replay is as it was left.
func (p *replay) endTrial() {
	if p.trial.Peek() {
		p.trial.Set(false)
		p.listing.Set(false)
		p.turned()
		p.e.Core.CloseSandbox()
	}
}

// ready is whether the game to show has arrived.
func (p *replay) ready() bool { return p.book == nil || p.left.Get() || p.book.arrived() }

// empty is whether the game is a position without moves, which has nothing to
// play; a trial from it is as any other.
func (p *replay) empty() bool {
	r := p.e.Replay.Get()
	return r.Active && r.Total == 0 && !p.trying()
}

// trying is whether the board shows the trial.
func (p *replay) trying() bool { return p.trial.Get() && p.e.Sandbox.Get().Active }

func (p *replay) board() board.Snapshot {
	if p.trying() {
		return p.e.Sandbox.Get().Board
	}
	return p.e.Replay.Get().Board
}

// moves are the moves of the list as the current language writes them, and who
// made the first.
func (p *replay) moves() ([]string, rules.Color) {
	names, first := p.e.Replay.Get().Moves, p.e.Replay.Get().First
	if p.trying() {
		sb := p.e.Sandbox.Get()
		names, first = sb.Moves, sb.First
	}
	return names[script()], first
}

// at is the number of the move shown, 0 for none.
func (p *replay) at() int {
	if p.trying() {
		return p.e.Sandbox.Get().Ply
	}
	return p.e.Replay.Get().Ply
}

func (p *replay) from() int { return p.e.Replay.Get().Ply }

func (p *replay) source() string {
	if p.book != nil {
		return locales.SavedGameTitle()
	}
	return locales.ReplayTitle()
}

// title is a saved game's name, which is the user's own words.
func (p *replay) title() string {
	if p.book != nil {
		return p.book.game().Name
	}
	return locales.ReplayTitle()
}

// about is what game this is.
func (p *replay) about() string {
	if p.book != nil {
		return locales.PageSavedGames()
	}
	return recordTitle(p.game())
}

func (p *replay) first() string { return locales.SideFirst(sideName(p.board().Turn)) }

// target is the move a replay under way stops at, or that nobody asked it to.
func (p *replay) target() bool { return p.until.Get() != noTarget }
