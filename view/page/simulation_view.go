package page

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core/local"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// upright is the head and the foot of an upright page.
func (p *study) upright() {
	ui.Show(p.editing, p.setupUpright, func() { ui.Show(p.trying, p.trialUpright, p.gameUpright) })
}

// columns are the two of a wide window.
func (p *study) columns() {
	ui.Show(p.editing, p.setupWide, func() {
		ui.Show(p.trying, p.trialWide, p.gameWide)
		p.movesColumn()
	})
}

func (p *study) setupUpright() {
	p.face(p.in(studyLayout.headRect))
	p.backKey()
	line := func(down float32, size func(studyLayout) float32) func() spot {
		return func() spot {
			l := p.l()
			h := l.headRect()
			return spot{h.X + 48, h.Y + h.H/2 + down, h.W - 48 - 164, size(l)}
		}
	}
	small := func(studyLayout) float32 { return 12 }
	p.word(locales.Simulation, toneText, s.Start, line(-2, studyLayout.titleSize)).Style(s.FontWeight(s.Semibold))
	p.word(locales.EditorTitle, toneSub, s.Start, line(17, small))
	p.word(locales.FirstSide, toneSub, s.End, func() spot {
		h := p.l().headRect()
		return spot{h.X + h.W - 170, h.Y + h.H/2 + 5, 40, 13}
	}).AccessHidden(true)
	p.firstSide(p.in(func(l studyLayout) ui.Rect {
		h := l.headRect()
		return ui.Rect{X: h.X + h.W - theme.ResearchFirst - 11, Y: h.Y + (h.H-theme.ResearchKey)/2, W: theme.ResearchFirst, H: theme.ResearchKey}
	}))

	p.face(p.in(studyLayout.footRect))
	for c := rules.Red; c <= rules.Black; c++ {
		ui.Box().Style(at(p.in(func(l studyLayout) ui.Rect {
			r := l.footRow(int(c), 0)
			r.Y--
			return r
		}))).Children(func() { p.ed.Tray(c, 6, theme.TrayMost) })
	}
	p.row(p.foot(2), func() {
		p.menuKey().Style(share(0.64))
		p.undoKey().Style(share(0.85))
		p.standardKey().Style(share(1.23))
		p.primary(locales.StartSimulation, p.start).Style(share(1.42))
	})
}

func (p *study) setupWide() {
	p.leftColumn(locales.Simulation)
	p.status(locales.EditorTitle, 0.20)
	p.sideWord(0.28, 0, toneSub, locales.FirstMover).AccessHidden(true)
	p.firstSide(p.sideRow(0.31))
	p.noteBox(0.45, locales.SetupNote, func() string {
		switch onBoard, inTray := p.ed.Picked(); {
		case onBoard:
			return locales.SetupMovePicked()
		case inTray:
			return locales.SetupPlacePicked()
		}
		return locales.SetupPick()
	}, studyLayout.sideSize)
	p.row(p.sideRow(0.66), func() {
		p.menuKey().Style(share(0.64))
		p.undoKey().Style(share(0.85))
	})
	p.standardKey().Style(at(p.sideRow(0.765)))
	p.primary(locales.StartSimulation, p.start).Style(at(p.sideRow(0.87)))

	right := func(l studyLayout) float32 { return l.right }
	p.column(right, locales.TrayTitle, 0)
	for c := rules.Red; c <= rules.Black; c++ {
		top := 0.20 + 0.39*float32(c)
		p.sided(func() string { return sideName(c) }, toneText, s.Center, func() spot {
			l := p.l()
			return spot{l.right, l.sideY(top), l.side(), l.sideSize()}
		}).Style(s.FontWeight(s.Semibold))
		for _, x := range []float32{0.066, 0.66} {
			p.rule(func() (float32, float32, float32) {
				l := p.l()
				return l.right + l.side()*x, l.sideY(top) - 5, l.side() * (0.34 - 0.066)
			})
		}
		ui.Box().Style(at(p.in(func(l studyLayout) ui.Rect {
			r := l.sideRow(top + 0.035)
			r.X += l.right - l.left
			r.H = l.sideRect(0).H * 0.30
			return r
		}))).Children(func() { p.ed.Tray(c, 3, theme.TrayMostWide) })
	}
}

func (p *study) gameUpright() {
	p.head(locales.Simulation, func(place func() spot) {
		p.sided(func() string { return p.state() + " · " + p.count() }, toneSub, s.Center, place)
	})
	p.face(p.in(studyLayout.footRect))
	p.word(func() string {
		if p.at() == 0 {
			return locales.StartPosition()
		}
		return locales.LastMove() + "　" + p.moveName()
	}, toneText, s.Start, func() spot {
		r := p.l().footRow(0, 0)
		return spot{r.X + 5, r.Y + r.H/2 + 5, r.W - 60, p.fs()}
	}).Style(s.FontWeight(s.Semibold))
	ui.Show(p.canTry, func() {
		p.sandboxKey(func() (x, y, k float32) {
			r := p.l().footRow(0, 0)
			return r.X + r.W - 24, r.Y + r.H/2, min(1.06, r.H/theme.ToolKey) // not onto the row under it
		})
	})
	p.row(p.foot(1), func() { p.steps(0, 4) })
	p.row(p.foot(2), func() {
		p.menuKey().Style(share(0.44))
		p.plain(locales.MovesKey, p.toggleMoves).Expanded(p.listing.Get).Style(share(1))
		p.endKey().Style(share(1))
	})
}

func (p *study) gameWide() {
	p.leftColumn(locales.Simulation)
	p.status(p.state, 0.193)
	p.word(p.count, toneSub, s.Center, p.detail)
	p.row(p.sideRow(0.52), func() { p.steps(0, 2) })
	p.row(p.sideRow(0.625), func() { p.steps(2, 4) })
	ui.Show(p.canTry, func() {
		p.sideWord(0.79, 1, toneSub, locales.SandboxAnyStep)
		p.sandboxKey(func() (x, y, k float32) {
			l := p.l()
			ref := refOf(l.stacked)
			k = clamp(l.k, 0.93, 1.35)
			return l.w/2 + ref.w*l.k/2 - 17*k, l.top + ref.h*l.k + 26*k, k
		})
	})
	p.row(p.sideRow(0.87), func() {
		p.menuKey().Style(share(0.35))
		p.endKey().Style(share(1))
	})
	p.noteBox(0.305, p.nowText, p.moveName, studyLayout.titleSize)
}

// sandboxKey is 沙盘 as a game's page has it, its middle at x, y and k times
// its size. A longer word in another language makes it wider to the left.
func (p *study) sandboxKey(place func() (x, y, k float32)) {
	const d, more = theme.ToolKey, 2 * theme.ToolKey
	ui.Row().PassThrough(true).Style(s.Align(s.Center), s.Justify(s.End), at(func() ui.Rect {
		x, y, _ := place()
		return ui.Rect{X: x - d/2 - more, Y: y - d/2, W: d + more, H: d}
	}), s.Dynamic(func() s.Attr { _, _, k := place(); return s.Of(s.Scale(k), s.Origin((more+d/2)/(d+more), 0.5)) })).Children(func() {
		boardTool(p.e, sandboxIcon, locales.Sandbox, func() bool { return false }, func() { p.turned(); p.e.Core.StudyToSandbox() })
	})
}

// firstSide is who moves first.
func (p *study) firstSide(r func() ui.Rect) {
	ui.Row().Role(ui.RoleRadioGroup).Label(locales.FirstSide).Style(at(r), s.Align(s.Stretch), s.Gap(theme.ResearchKeyGap)).Children(func() {
		for _, c := range []rules.Color{rules.Red, rules.Black} {
			chosen := func() bool { return p.s.Get().Editor.Side == c }
			p.key(workKey{label: func() string { return locales.SideFirst(sideName(c)) }, shown: func() string { return sideName(c) },
				face: func(k theme.ResearchColors) keyFace {
					switch {
					case chosen() && c == rules.Red:
						return keyFace{k.Red, k.Red, k.OnRed, theme.ResearchRed}
					case chosen():
						return mainFace(k)
					}
					f := plainFace(k)
					if c == rules.Red {
						f.ink = k.RedIdle
					}
					return f
				}, do: func() { p.e.Core.StudySetSide(c) }}).Role(ui.RoleRadio).Checked(chosen).Style(share(1))
		}
	})
}

// endKey is 结束模拟, in the red of a key that ends or destroys.
func (p *study) endKey() ui.Element {
	return p.key(workKey{label: locales.EndSimulation, risk: true, face: func(theme.ResearchColors) keyFace {
		k := p.e.keys()
		return keyFace{k.Risk, k.RiskEdge, theme.GameRiskText, theme.ResearchMain}
	}, do: func() { p.finish(local.StudyEnd) }})
}

func (p *study) menuKey() ui.Element {
	return p.key(workKey{label: locales.MenuKey, glyph: icons(menuIcon), alone: true, face: plainFace, do: func() { p.menu.Set(true) }})
}

// undoKey is 撤销, and 移走 while a piece of the board that can go is picked.
func (p *study) undoKey() ui.Element {
	return p.plain(func() string {
		if p.ed.CanRemove() {
			return locales.EditorRemove()
		}
		return locales.EditorUndo()
	}, func() {
		if ui.Untrack(p.ed.CanRemove) {
			p.ed.Remove()
			return
		}
		p.e.Core.StudyUndo()
	}).Disabled(func() bool { return !p.ed.CanRemove() && !p.s.Get().Editor.CanUndo })
}

func (p *study) standardKey() ui.Element {
	return p.plain(locales.StandardStart, func() {
		ed := p.s.Peek().Editor
		if ed.Bare() || ed.Squares == standardSquares {
			p.e.Core.StudyStandard()
		} else {
			p.standard.Set(true)
		}
	})
}

// menuSpot is where the menu and what it opens lie over the left column of a
// wide window.
func (l studyLayout) menuSpot() skin.Spot {
	return skin.Spot{Left: l.left + theme.StudyMenuEdge, Foot: l.panelTop + theme.StudyMenuFoot, Width: l.side() - 2*theme.StudyMenuEdge}
}

func (p *study) columnLook() skin.Overlay {
	o := p.e.overlay()
	if p.wide() {
		o.Spot = p.l().menuSpot()
	}
	return o
}
