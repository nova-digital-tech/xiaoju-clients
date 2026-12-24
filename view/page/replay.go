package page

import (
	"math"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core"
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
	firstIcon    = replayIcon(`fill="none"`, "M5 5V19M19 5L9 12L19 19Z")
	stepBackIcon = replayIcon(`fill="none"`, "M17 5L7 12l10 7z")
	stepIcon     = replayIcon(`fill="none"`, "M7 5l10 7L7 19z")
	lastIcon     = replayIcon(`fill="none"`, "M5 5l10 7L5 19zM19 5v14")
	playIcon     = replayIcon(`fill="currentColor"`, "M7 4L19 12L7 20Z")
	haltIcon     = replayIcon(`fill="currentColor"`, "M6 6H18V18H6Z")
	saveIcon     = replayIcon(`fill="none"`, "M12 6Q8 3 2 4V19Q9 18 12 21Q15 18 22 19V4Q16 3 12 6V21")
	branchIcon   = replayIcon(`fill="none"`, "M6 17a2.4 2.4 0 1 1-4.8 0a2.4 2.4 0 1 1 4.8 0M6 15l5-5 3 2 6-9m-5 1 5-1 1 5")
	chooseIcon   = replayIcon(`fill="none"`, "M6 9l6 6 6-6")
)

func replayIcon(fill, path string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" ` + fill + ` stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="` + path + `"/></svg>`))
}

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

// Replay is the replay of the local record id (P27). The row or the result that
// opens the page opens the core's replay; package view closes it once the page
// has left the stack.
func Replay(e Env, id int) {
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
	}, func(name string) { e.Core.SaveRecord(id, name) }, func() { e.LogIn(core.PageRecords, "") })
	p.over = append(p.over, p.save.open, p.save.guest)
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
	if p.trial.Peek() {
		p.e.Core.SandboxJump(n)
		return
	}
	p.stop()
	p.e.Core.ReplayJump(n)
}

func (p *replay) stepBy(d int) {
	p.listing.Set(false)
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
	p.e.Core.ReplayToSandbox()
	p.trial.Set(true)
}

// endTrial drops the moves tried; the replay is as it was left.
func (p *replay) endTrial() {
	if p.trial.Peek() {
		p.trial.Set(false)
		p.listing.Set(false)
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

// upright is the head and the foot of an upright page.
func (p *replay) upright() {
	ui.Show(p.trying, p.trialUpright, func() {
		p.head(p.title, func(place func() spot) { p.described(place, p.about, p.length) })
		p.face(p.in(studyLayout.footRect))
		ui.Show(p.empty, p.positionUpright, p.gameUpright)
	})
}

// columns are the two of a wide window.
func (p *replay) columns() {
	ui.Show(p.trying, p.trialWide, func() {
		p.leftColumn(p.title)
		p.described(p.detail, p.about, p.length)
		ui.Show(p.empty, p.positionWide, p.gameWide)
	})
	ui.Show(p.empty, p.positionInfo, p.movesColumn)
}

func (p *replay) gameUpright() {
	p.movesKey()
	// The room over the three rows, which has the move shown where that fits.
	extra := func(l studyLayout) float32 {
		if l.foot > 169 {
			return l.foot - 150
		}
		return 0
	}
	row := func(i int) func() ui.Rect {
		return p.in(func(l studyLayout) ui.Rect { return l.footRow(i, extra(l)) })
	}
	ui.Show(func() bool { return extra(p.l()) > 19 }, func() {
		line := func(size float32) func() spot {
			return func() spot {
				l := p.l()
				f := l.footRect()
				return spot{f.X + 16, f.Y + extra(l), f.W - 32, size}
			}
		}
		p.word(p.moveName, toneText, s.Start, line(14)).Style(s.FontWeight(s.Semibold))
		p.sided(func() string {
			if p.target() {
				return locales.StopsAt(p.until.Get())
			}
			return p.state()
		}, toneSub, s.End, line(13))
	})
	p.progress(row(0))
	p.row(row(1), func() {
		p.jump(0, firstIcon)
		p.jump(1, stepBackIcon)
		p.playKey().Style(share(2.3))
		p.jump(2, stepIcon)
		p.jump(3, lastIcon)
	})
	p.row(row(2), func() {
		for _, k := range p.actions() {
			k.Style(share(1))
		}
	})
}

func (p *replay) gameWide() {
	p.status(p.state, 0.193)
	p.progress(p.sideRow(0.48))
	p.row(p.sideRow(0.58), func() {
		for i, glyph := range []*ui.SVG{firstIcon, stepBackIcon, stepIcon, lastIcon} {
			p.jump(i, glyph)
		}
	})
	p.playKey().Style(at(p.sideRow(0.68)))
	p.sideWord(0.825, 1, toneSub, func() string {
		if p.target() {
			return locales.StopsAt(p.until.Get())
		}
		return locales.StopHint()
	})
	p.row(p.sideRow(0.87), func() {
		for _, k := range p.actions() {
			k.Style(share(1))
		}
	})
	p.noteBox(0.305, p.nowText, p.moveName, studyLayout.titleSize)
}

// positionUpright and positionWide are a position kept without moves, which
// has nothing to play.
func (p *replay) positionUpright() {
	line := func(down, size float32) func() spot {
		return func() spot {
			f := p.l().footRect()
			return spot{f.X + 9, f.Y + f.H*0.28 + down, f.W - 18, size}
		}
	}
	p.word(locales.PositionOnly, toneText, s.Center, line(0, 17)).Style(s.FontWeight(s.Semibold))
	p.sided(func() string { return locales.PositionOnlyNote(sideName(p.board().Turn)) }, toneSub, s.Center, line(25, 13))
	p.row(p.in(func(l studyLayout) ui.Rect {
		r := l.footRow(2, 0)
		r.Y = l.footTop + l.foot - r.H - 9
		return r
	}), func() {
		for _, k := range p.actions() {
			k.Style(share(1))
		}
	})
}

func (p *replay) positionWide() {
	p.status(p.first, 0.193)
	p.noteBox(0.305, locales.GameKind, locales.PositionOnly, studyLayout.titleSize)
	p.sideWord(0.59, 0, toneSub, locales.NoMovesNote)
	p.sideWord(0.65, 0, toneSub, locales.TryKeepsGame)
	for i, k := range p.actions() {
		k.Style(at(p.sideRow(0.76 + 0.11*float32(i))))
	}
}

// positionInfo is the right column of a position without moves.
func (p *replay) positionInfo() {
	p.column(func(l studyLayout) float32 { return l.right }, locales.PositionInfo, 0)
	men := func(c rules.Color) string {
		n := 0
		for _, m := range p.board().Squares {
			if m.Piece.Kind != rules.NoKind && m.Piece.Color == c {
				n++
			}
		}
		return locales.PieceCount(n)
	}
	for i, row := range [][2]func() string{
		{locales.PositionKind, locales.Endgame},
		{locales.FirstSide, func() string { return sideName(p.board().Turn) }},
		{locales.MovesKey, func() string { return locales.MoveCount(0) }},
		{locales.SideRed, func() string { return men(rules.Red) }},
		{locales.SideBlack, func() string { return men(rules.Black) }},
	} {
		place := func() spot {
			l := p.l()
			r := l.sideRow(0.22 + 0.138*float32(i))
			return spot{r.X + l.right - l.left, r.Y, r.W, l.sideSize()}
		}
		p.sided(row[0], toneSub, s.Start, place)
		p.sided(row[1], toneText, s.End, place)
		p.rule(func() (float32, float32, float32) { v := place(); return v.x, v.y + 20, v.w })
	}
	p.word(locales.NoMoves, toneSub, s.Center, func() spot {
		l := p.l()
		return spot{l.right, l.sideY(0.92), l.side(), l.sideSize()}
	})
}

// progress is the number of the move shown, the bar and the speed.
func (p *replay) progress(r func() ui.Rect) {
	step := func() string {
		if t := p.until.Get(); t != noTarget {
			return locales.ReplayUntil(t)
		}
		return locales.ReplayStep(p.at(), p.total())
	}
	part := func(of func(ui.Rect) ui.Rect) s.Attr { return at(func() ui.Rect { return of(r()) }) }
	small := func() float32 { return theme.ReplayNote.Size }
	p.key(workKey{label: func() string { return locales.PickStep() + " · " + step() }, shown: step, after: chooseIcon, face: lineFace, size: small, do: func() {
		p.stop()
		p.asking.Set(true)
	}}).Style(part(func(r ui.Rect) ui.Rect { r.W = theme.ResearchStep; return r }))
	speed := func() string { return strconv.FormatFloat(replaySpeeds[p.speed.Get()], 'g', -1, 64) + "×" }
	p.key(workKey{label: func() string { return locales.ReplaySpeed() + " · " + speed() }, shown: speed, face: lineFace, size: small, do: p.faster}).
		Style(part(func(r ui.Rect) ui.Rect {
			return ui.Rect{X: r.X + r.W - theme.ResearchSpeed, Y: r.Y, W: theme.ResearchSpeed, H: r.H}
		}))

	bar := ui.SliderBase(p.bar, 0, func() float64 { return float64(max(1, p.total())) }, ui.SliderOptions{Step: 1}).
		Label(locales.ReplayProgress).Value(step)
	bar.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerPress {
			p.stop()
		}
	})
	const left, right = theme.ResearchStep + 8, theme.ResearchSpeed + 10
	bar.Style(part(func(r ui.Rect) ui.Rect { return ui.Rect{X: r.X + left, Y: r.Y, W: r.W - left - right, H: r.H} }))
	type progress struct {
		theme.ResearchColors
		done, stop float32 // stop is 0 without a target
	}
	paint(bar, func() progress {
		v, all := progress{ResearchColors: p.skin().ResearchColors}, float32(max(1, p.total()))
		v.done = float32(p.bar.Get()) / all
		if p.target() {
			v.stop = float32(p.until.Get()) / all
		}
		return v
	}, func(pt *ui.Painter, b ui.Rect, k progress) {
		const thick = theme.ResearchTrack
		track := ui.Rect{X: b.X, Y: b.Y + (b.H-thick)/2, W: b.W, H: thick}
		pt.Fill(track, k.Edge, thick/2)
		pt.Fill(ui.Rect{X: track.X, Y: track.Y, W: track.W * k.done, H: thick}, k.Primary, thick/2)
		ball := func(at, d float32, c s.Color) {
			r := ui.Rect{X: b.X + b.W*at - d, Y: b.Y + b.H/2 - d, W: 2 * d, H: 2 * d}
			pt.Fill(r, c, d)
			pt.Border(r, k.Panel, 1, d)
		}
		ball(k.done, theme.ResearchKnob, k.Primary)
		if k.stop > 0 {
			ball(k.stop, theme.ResearchStop, k.Accent)
		}
	})
}

// jump is the key i of the four that go through the moves, with its icon alone.
func (p *replay) jump(i int, glyph *ui.SVG) {
	label := []func() string{locales.ReplayFirst, locales.ReviewPrev, locales.ReviewNext, locales.ReplayLast}[i]
	p.key(workKey{label: label, glyph: icons(glyph), alone: true, face: lineFace, do: func() { p.step(i) }}).
		Style(share(1)).Disabled(func() bool { return p.stuck(i) })
}

func (p *replay) playKey() ui.Element {
	return p.key(workKey{label: func() string {
		switch {
		case p.playing.Get():
			return locales.PausePlay()
		case p.at() == p.total():
			return locales.ReplayAgain()
		}
		return locales.AutoPlay()
	}, glyph: func() *ui.SVG {
		if p.playing.Get() {
			return haltIcon
		}
		return playIcon
	}, face: mainFace, do: p.play})
}

// length is the day the game was played and how many moves it has.
func (p *replay) length() string {
	var ms int64
	if p.book != nil {
		ms = p.book.game().PlayedAt
	} else {
		ms = p.game().PlayedAt
	}
	r := p.e.Replay.Get()
	switch endgame := r.Active && r.Total == 0; {
	case ms == 0 && endgame: // an imported game can have no date
		return locales.Endgame()
	case ms == 0:
		return locales.GameLength(r.Total)
	case endgame:
		return locales.EndgameDate(playedAt(ms))
	}
	return locales.ReplayDate(playedAt(ms), r.Total)
}

// actions are 录入棋谱, which keeps the whole game, or a saved game's 棋谱管理,
// and 从这里下.
func (p *replay) actions() [2]ui.Element {
	label, press, off := locales.ManageSaved, func() { p.book.managing.Set(true) }, func() bool { return p.e.Record.Get().Busy }
	if p.book == nil {
		label, press, off = p.save.label, p.save.press, p.save.done.Get
	}
	save := p.key(workKey{label: label, glyph: icons(saveIcon), face: plainFace, do: func() {
		p.stop()
		press()
	}}).Disabled(off)
	from := p.key(workKey{label: locales.PlayFromHere, glyph: icons(branchIcon), face: mainFace, do: p.tryFrom}).
		Disabled(func() bool { return !p.e.Replay.Get().Active })
	return [2]ui.Element{save, from}
}

// targetDialog asks for a move by its number, to jump to or to play to.
func (p *replay) targetDialog() {
	p.dialog(p.asking, locales.PickStep, theme.ReplayDialog, func(panel ui.Element) {
		r := p.e.Replay.Peek()
		value, problem := ui.NewSignal(strconv.Itoa(min(r.Total, r.Ply+4))), ui.NewSignal("")
		// number reads the input, false when it is no move of the game.
		number := func() (int, bool) {
			n, err := strconv.Atoi(strings.TrimSpace(value.Peek()))
			if err != nil || n < 0 || n > r.Total {
				problem.Set(locales.StepInvalid(r.Total))
				return 0, false
			}
			return n, true
		}
		jump := func() {
			if n, ok := number(); ok {
				p.asking.Set(false)
				p.seek(n)
			}
		}
		playTo := func() {
			n, ok := number()
			switch {
			case !ok:
			case n <= p.e.Replay.Peek().Ply:
				problem.Set(locales.StepBehind())
			default:
				p.asking.Set(false)
				p.run(n)
			}
		}
		panel.Style(s.Padding(theme.Space20, theme.Space16, theme.Space16))
		p.text(locales.PickStep, theme.Title18, inkText).Style(s.TextAlign(s.Center), s.LetterSpacing(1))
		p.text(func() string { return locales.PickStepNote(r.Ply, r.Total) }, theme.ReplayNote, inkSub).Style(s.TextAlign(s.Center), s.MarginBottom(theme.Space12))
		in := component.TextInput(value, locales.TargetStep, nil, jump)
		in.Label(locales.TargetStep).Error(problem.Get)
		in.Keyboard(ui.KeyboardNumber).MaxLength(5).ReturnKey(ui.ReturnGo).OnChange(func() { problem.Set("") })
		in.SetTextSelection(0, len(value.Peek()))
		in.AutoFocus()
		ui.Text(problem.Get).AccessHidden(true).Style(component.TextStyle(theme.Text12), s.MinHeight(theme.Space24), s.PaddingY(3), s.TextAlign(s.Center), s.FontWeight(s.Semibold),
			p.ink(inkRed))
		ui.Row().Style(s.Gap(theme.Space8)).Children(func() {
			p.choice(locales.Cancel, false, func() { p.asking.Set(false) }).Style(s.Grow(2))
			p.choice(locales.JumpToStep, false, jump).Style(s.Grow(3))
			p.choice(locales.PlayToStep, true, playTo).Style(s.Grow(3))
		})
	})
}
