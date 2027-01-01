package page

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// gameFrame is what a game's page shows around its board. gamePage puts each
// part where the window's layout has it.
type gameFrame struct {
	title          func() string
	leave, setting func()
	them, you      func() rules.Color
	plate          func(side func() rules.Color, form plateForm)
	status, note   func() string // whose turn it is, and the line under it
	board          func()
	tools          func() // the board's own tools (棋盘功能区)
	trial          *trial // the sandbox on the board; nil for a game without one
	items          []menuItem
	menu           *ui.Signal[bool]
	chat           *gameChat // nil for a game without one
}

// gamePage is a game's page in every layout and, once res shows it, its end.
// Every part has its place from the layout alone, so that a window dragged
// from one layout to another keeps the board and what it is doing.
func gamePage(e Env, layout func() gameLayout, res *ending, parts resultParts, g gameFrame) {
	look := e.Skin.Get
	stacked := func() bool { return look().Stacked }
	wide := func() bool { return layout().band == bandWide }
	playing := func() bool { return !res.ended() }
	upright := func() bool { return playing() && !wide() }
	aside := func() bool { return playing() && wide() }
	carding := func() bool { return g.chat != nil && g.chat.showing() }
	// trying is the sandbox on the board: the page around it says so, and the
	// board, the plates and the scene stay where they are.
	trying := func() bool { return g.trial != nil && g.trial.on() }
	// strip is where the sandbox's line lies under the board of an upright
	// window: at the board's right, where 沙盘 was.
	strip := func() ui.Rect {
		l := layout()
		w, h := max(0, min(theme.TrialStripMost, l.w-2*l.edge()-theme.TrialStripRoom)), float32(theme.TrialStrip)
		if l.stacked {
			h = theme.TrialStripLong
		}
		return ui.Rect{X: l.w - l.edge() - w, Y: l.tools - h/2, W: w, H: h}
	}
	// panel is a place in the left panel of a wide window, in the panel's units.
	panel := func(x, y, w, h float32) func() (ui.Rect, float32) {
		return func() (ui.Rect, float32) {
			l := layout()
			return ui.Rect{X: l.left + x*l.unit, Y: l.panelTop + y*l.unit, W: w, H: h}, l.unit
		}
	}

	scene(e, layout, res)
	ui.Box().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
		res.boardArea(e, layout, parts, g.board)
		ui.Show(playing, func() {
			row := func(by func() rules.Color, mine bool) {
				ui.Box().Style(scaled(func() (ui.Rect, float32) {
					l, k := layout(), look()
					z, h, y := l.around(), component.CapturedHeight(k), l.aboveY()
					w := l.w - 2*l.edge()
					if mine { // the tools are at its end, or the sandbox's line
						y, w = l.tools, w-theme.CapturedTools*z
						if trying() && l.band != bandWide {
							w = max(0, l.w-2*l.edge()-strip().W-theme.Space8)
						}
					}
					x := l.edge() + theme.CapturedLeft*z
					if k.Grouped { // which has room of its own at its ends
						x = l.edge() + z
					}
					return ui.Rect{X: x, Y: y - h*z/2, W: w / z, H: h}, z
				})).Children(func() { captured(e, parts.board, by) })
			}
			row(g.them, false)
			row(g.you, true)
			const pad = (theme.ToolKey - theme.ToolSmall) / 2
			ui.Box().Style(s.Position(s.Absolute), s.Origin(1, 0), s.Dynamic(func() s.Attr {
				l := layout()
				z := max(l.around(), theme.SideKey/float32(theme.ToolKey)) // no smaller than a finger takes
				return s.Of(s.Right(l.edge()+(theme.Space4-pad)*z), s.Top(l.tools-theme.ToolKey*z/2), s.Scale(z))
			})).Children(func() { ui.Show(func() bool { return !trying() }, g.tools) })
			ui.Show(func() bool { return trying() && !wide() }, func() {
				ui.Box().Style(at(strip)).Children(func() {
					trialStrip(e, func() float32 { return max(1, min(theme.TrialStripText, strip().W/15)) })
				})
			})
		})

		// The left panel lies under the title and the plates.
		ui.Show(wide, func() {
			face := ui.Box().AccessHidden(true).Style(at(func() ui.Rect {
				l := layout()
				if res.ended() {
					r := l.result()
					return ui.Rect{X: r.x + 32*r.z, Y: r.y + 84*r.z, W: 298 * r.z, H: 674 * r.z}
				}
				return ui.Rect{X: l.left, Y: l.panelTop, W: theme.PanelWidth * l.unit, H: theme.PanelHeight * l.unit}
			}))
			type panelView struct {
				skin.Side
				unit  float32
				lines bool
			}
			paint(face, func() panelView { return panelView{look().Side, layout().unit, stacked() && playing()} }, func(p *ui.Painter, r ui.Rect, k panelView) {
				p.Fill(r, k.Face, k.Radius*k.unit)
				p.Border(r, k.Edge, 1, k.Radius*k.unit)
				if !k.lines {
					return
				}
				for _, y := range []float32{54, 543} {
					p.Line(r.X+16*k.unit, r.Y+y*k.unit, r.X+276*k.unit, r.Y+y*k.unit, 1, k.Line)
				}
			})
		})
		ui.Box().Style(s.Position(s.Absolute), s.Origin(0.5, 0), s.Align(s.Center), s.Justify(s.Center), s.Height(theme.TitleRow), s.Dynamic(func() s.Attr {
			l := layout()
			x, y, z := l.w/2, l.titleY, float32(1)
			r := l.result()
			switch {
			case res.ended():
				x, y, z = r.x+r.titleX*r.z, r.y+r.titleY*r.z, r.z
			case l.band == bandWide && l.stacked:
				x, y, z = l.left+theme.PanelWidth/2*l.unit, l.panelTop+27*l.unit, l.unit
			case l.band == bandWide:
				x, y, z = l.left+theme.PanelWidth/2*l.unit, l.panelTop+28*l.unit, 1.1*l.unit
			case l.band == bandMedium && !l.stacked:
				z = 1.1
			}
			const w = theme.PanelWidth
			return s.Of(s.Left(x-w/2), s.Top(y-theme.TitleRow*z/2), s.Width(w), s.Scale(z))
		})).Children(func() {
			// In an upright window the opponent's move is said where the mode's name is.
			ui.Show(func() bool { return trying() && upright() && g.trial.notice() }, func() { trialNotice(e) },
				func() { modeLabel(e, g.title, func() bool { return wide() && playing() }) })
		})
		lamps(e, layout, res)

		for _, mine := range []bool{false, true} {
			side := g.them
			if mine {
				side = g.you
			}
			ui.Show(aside, func() {
				ui.Box().Style(scaled(func() (ui.Rect, float32) {
					y := float32(70)
					if mine {
						y = 408
					}
					return panel(16, y, 260, theme.PlateCardHeight)()
				})).Children(func() { g.plate(side, plateCard) })
			})
			ui.Show(func() bool { return upright() && stacked() }, func() {
				ui.Box().Style(at(func() ui.Rect {
					l := layout()
					w, y := min(l.span, l.w-28), l.start
					if mine {
						y = l.bottom
					}
					return ui.Rect{X: (l.w - w) / 2, Y: y, W: w, H: l.plate}
				})).Children(func() { g.plate(side, plateLong) })
			})
			ui.Show(func() bool { return !playing() || !stacked() && !wide() }, func() {
				const w, h = theme.PlateWidth, theme.PlateHeight
				ui.Box().Style(scaled(func() (ui.Rect, float32) {
					l := layout()
					if res.ended() {
						r := l.result()
						at, z := r.theirs, r.plate*r.z*theme.ResultPlate
						if mine {
							at = r.mine
						}
						return ui.Rect{X: r.x + (at.X+2)*r.z, Y: r.y + at.Y*r.z, W: w, H: h}, z
					}
					d := max((w+4)*l.pz, min(310, l.span/2))
					x := l.w/2 - d
					if mine {
						x = l.w/2 + d - w*l.pz
					}
					return ui.Rect{X: x, Y: l.start, W: w, H: h}, l.pz
				})).Children(func() { g.plate(side, plateShort) })
			})
		}

		ui.Show(aside, func() {
			key := func(x, y float32, glyph *ui.SVG, label func() string, do func()) {
				ui.Box().Style(scaled(panel(x, y, theme.SideKey, theme.SideKey))).Children(func() { sideKey(e, glyph, label, do) })
			}
			// The sandbox is left by 返回实战 alone, and has the column's middle.
			ui.Show(func() bool { return !trying() }, func() {
				key(10, 6, exitIcon, locales.LeaveGame, g.leave)
				key(238, 6, gearIcon, locales.GameSettings, g.setting)
			})
			ui.Show(trying, func() {
				ui.Box().Style(scaled(panel(16, 226, 260, 150))).Children(func() { trialSide(e, g.trial) })
			})
			// The card of a player lies where the status is, and the actions stay.
			ui.Show(func() bool { return !carding() && !trying() }, func() {
				ui.Column().Style(scaled(func() (ui.Rect, float32) {
					if stacked() {
						return panel(16, 264, 260, 78)()
					}
					return panel(16, 274, 260, 78)()
				}), s.Align(s.Center), s.Gap(theme.Space4)).Children(func() { sideStatus(e, g.status, g.note) })
			})
			ui.Column().Style(scaled(panel(16, 506, 260, 104)), s.Justify(s.End)).Children(func() {
				ui.Show(trying, func() { trialKeys(e, g.trial) }, func() { actionRow(e, g.items) })
			})
		})
		right := func() (ui.Rect, float32) {
			l := layout()
			return ui.Rect{X: l.right, Y: l.panelTop, W: theme.PanelWidth, H: theme.PanelHeight}, l.unit
		}
		ui.Show(func() bool { return wide() && g.chat != nil }, func() {
			c := ui.Current()
			ui.Column().Style(scaled(func() (ui.Rect, float32) {
				l := layout()
				v, unit := ui.Rect{X: l.right, Y: l.panelTop, W: theme.PanelWidth, H: theme.PanelHeight}, l.unit
				if res.ended() {
					r := l.result()
					v, unit = ui.Rect{X: r.x + 950*r.z, Y: r.y + 42*r.z, W: 298, H: 716}, r.z
				}
				// Its input stays over a keyboard.
				in := c.SafeArea().Get()
				v.H = min(v.H, (c.Size().Get().Height-in.Top-in.Bottom-v.Y)/unit)
				return v, unit
			}), s.Dynamic(func() s.Attr {
				// It stays, with what is written in it, under the sandbox's moves.
				if trying() && playing() {
					return s.Opacity(0)
				}
				return s.Of()
			})).IgnoreInput(trying).AccessHidden(trying).Children(g.chat.panel)
		})
		// The trial moves take the right column, in a game without a chat too.
		ui.Show(func() bool { return aside() && trying() }, func() {
			ui.Box().Style(scaled(right)).Children(func() { trialLog(e) })
		})

		ui.Show(upright, func() {
			key := func(chat bool, make func()) {
				const d = theme.SideKey
				ui.Box().Style(s.Align(s.Center), s.Justify(s.Center), at(func() ui.Rect {
					l := layout()
					x := l.w/2 - l.keyX
					if chat {
						x = l.w/2 + l.keyX
					}
					return ui.Rect{X: x - d/2, Y: l.keyY - d/2, W: d, H: d}
				})).Children(make)
			}
			// The sandbox has its three keys where the menu and the chat are.
			ui.Show(func() bool { return !trying() }, func() {
				key(false, func() { gameMenu(e, g.menu, g.items, 3) })
				if g.chat != nil {
					key(true, g.chat.key)
					g.chat.bubble(g.them)
					g.chat.bubble(g.you)
				}
			})
			ui.Show(trying, func() {
				ui.Box().Style(at(func() ui.Rect {
					l := layout()
					w := max(0, min(l.span, l.w-2*theme.Space8))
					return ui.Rect{X: (l.w - w) / 2, Y: min(l.h-theme.SideKey, l.keyY-theme.SideKey/2), W: w, H: theme.SideKey}
				})).Children(func() { trialKeys(e, g.trial) })
			})
		})
		ui.Show(res.ended, func() { res.panel(e, layout, parts) })
	})
}

// captured is the row of the pieces side by took.
func captured(e Env, now func() board.Snapshot, by func() rules.Color) {
	component.Captured(func() string { return locales.CapturedBy(sideName(by())) }, func() []board.Cell {
		var taken []board.Cell
		for _, c := range now().Captured {
			if c.Piece.Color != by() {
				taken = append(taken, c)
			}
		}
		return taken
	}, e.Skin.Get)
}

// sideStatus is the game's status in the left panel of a wide window, between
// short lines on a Stacked skin, with note smaller under it.
func sideStatus(e Env, status, note func() string) {
	rule := func() {
		ui.Box().AccessHidden(true).Style(s.Grow(1), s.Basis(0), s.MaxWidth(theme.StatusRule), s.Height(1), s.Dynamic(func() s.Attr { return s.Background(e.Skin.Get().Side.Rule) }))
	}
	stacked := func() bool { return e.Skin.Get().Stacked }
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(theme.Space24), s.PaddingX(theme.Space20)).Children(func() {
		ui.Show(stacked, rule)
		ui.Text(status).Style(component.TextStyle(theme.StatusPanel), s.FontWeight(s.Semibold), s.TextAlign(s.Center),
			s.Dynamic(func() s.Attr { return s.TextColor(e.Skin.Get().Side.Text) }))
		ui.Show(stacked, rule)
	})
	ui.Text(note).Style(component.TextStyle(theme.Text12), s.TextAlign(s.Center),
		s.Dynamic(func() s.Attr { return s.TextColor(e.Skin.Get().Side.Sub) }))
}

// exitIcon is the arrow of 退出棋局.
var exitIcon = icon("M14 5l-6 6 6 6")

// sideKey is a key at the top of the left column: a thin ring in the middle of
// what takes a press.
func sideKey(e Env, glyph *ui.SVG, label func() string, onClick func()) {
	const ring = theme.SideKeyRing
	component.Pressable(onClick).Label(label).Tooltip(label).Style(s.NoShrink(true), s.Size(s.Px(theme.SideKey), s.Px(theme.SideKey)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		face := ui.Row().Style(component.Sink, s.Size(s.Px(ring), s.Px(ring)), s.Align(s.Center), s.Justify(s.Center))
		text := func() s.Color { return e.Skin.Get().Side.Text }
		paint(face, text, func(p *ui.Painter, r ui.Rect, c s.Color) { p.Border(r, c.Alpha(0.55), 1, r.H/2) })
		face.Children(func() {
			component.IconLit(s.Radius(theme.RadiusFull))
			ui.Icon(glyph).Style(s.Size(s.Px(theme.MenuKeyIcon), s.Px(theme.MenuKeyIcon)), s.Dynamic(func() s.Attr { return s.TextColor(text()) }))
		})
	})
}

// actionRow shows a game menu's items as buttons in a row, for a wide
// window: all but the settings and leaving, which have their keys at the top,
// and those gone.
// The ones that end the game are in the danger colour.
func actionRow(e Env, items []menuItem) {
	keys := func(size component.ButtonSize, look func() skin.Overlay, basis s.Attr) {
		for _, it := range items {
			if it.icon == gearIcon || it.icon == logOutIcon {
				continue
			}
			key := func() {
				kind := component.Primary
				if it.danger {
					kind = component.Danger
				}
				b := component.SkinButton(look, kind, size, it.label, it.do).Style(s.Grow(1), basis)
				if it.off != nil {
					b.Disabled(func() bool { return it.off() != "" })
				}
			}
			if it.gone == nil {
				key()
				continue
			}
			ui.Show(func() bool { return !it.gone() }, key)
		}
	}
	ui.Show(func() bool { return e.Skin.Get().Stacked }, func() {
		// Of one width in the panel; three long labels take a second row.
		ui.Row().Style(s.NoShrink(true), s.Wrap(true), s.Gap(theme.Space12)).Children(func() {
			keys(component.Tight, func() skin.Overlay {
				k := e.Skin.Get()
				o := k.Overlay
				o.Primary, o.Danger = k.Side.Action, k.Side.End
				return o
			}, s.Basis(0))
		})
	}, func() {
		ui.Row().Style(s.NoShrink(true), s.Gap(theme.Space8)).Children(func() { keys(component.Normal, e.overlay, s.Basis(s.Auto)) })
	})
}
