package page

import (
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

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
		in.Style(component.StillInput)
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
