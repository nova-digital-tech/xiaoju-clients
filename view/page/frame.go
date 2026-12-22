package page

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// How a page with a board is laid out for the window's size (product doc
// §19): the phone's portrait layout, the same spread wider, or three columns.
const (
	bandNarrow = iota
	bandMedium
	bandWide
)

// boardAspect is about the board's width for its height, with its table.
const boardAspect = 0.9

func bandOf(w, h float32) int {
	switch {
	case w > h && wideFit(w, h) >= theme.WideLeast:
		return bandWide
	case w >= theme.MediumWidth:
		return bandMedium
	}
	return bandNarrow
}

// wideFit is how many times its size the wide layout fits in a window.
func wideFit(w, h float32) float32 {
	return min(w/theme.WideWidth, h/theme.WideHeight)
}

// WideZoom is the zoom of a page with a board in a desktop window w by h: the
// wide layout grows and shrinks with the window, the others keep their size.
func WideZoom(w, h float32) float32 {
	if bandOf(w, h) != bandWide {
		return 1
	}
	return min(wideFit(w, h), theme.WideMost)
}

// WindowSize is the window's own size, whatever its zoom: Size is in zoomed
// units. It is rounded, or a window right at a limit would come out on its
// other side once zoomed, and the layout would change back and forth.
func WindowSize(c *ui.Context) (w, h float32) {
	v := c.Size().Get() // changes with the zoom too
	z := float64(ui.Untrack(c.Zoom))
	round := func(n float32) float32 { return float32(math.Round(float64(n)*z*100) / 100) }
	return round(v.Width), round(v.Height)
}

// band follows the window's size.
func band() func() int {
	c := ui.Current()
	return ui.NewMemo(func() int { return bandOf(WindowSize(c)) }).Get
}

// plateRow holds the two plates of a game: half the row each, and from
// bandMedium on at most theme.PlateMax wide, at the row's two ends.
// It lies over the board, on which the messages at the plates may hang.
func plateRow(band func() int, plates func()) {
	ui.Row().Style(s.Gap(theme.Space8), s.NoShrink(true), s.ZIndex(1), s.Dynamic(func() s.Attr {
		if band() == bandNarrow {
			return s.Of()
		}
		return s.Justify(s.SpaceBetween)
	})).Children(plates)
}

// plateBox is a plate's place in plateRow; more is what hangs below it.
func plateBox(band func() int, plate func()) {
	ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Dynamic(func() s.Attr {
		if band() == bandNarrow {
			return s.Of()
		}
		return s.MaxWidth(theme.PlateMax)
	})).Children(plate)
}

// columns are the three columns of a wide window: the game's label with the
// settings key, then top, the status, the actions and bottom in the left one; the board in
// the middle, as high as the window, with above over it and below under it
// (the captured pieces and the board's tools); right in the last, which
// stays empty when right is nil, so that the board keeps the middle.
// The left column is a panel of the skin. A Stacked skin has both side panels
// lower than the window, and during a game the status between two large plates
// with the actions at the end.
type columns struct {
	title       func() string
	leave       func() // of the arrow 退出棋局 at the left of title; nil for none
	setting     func()
	top, bottom func(plateForm) // the plates; nil for a page without players
	actions     func()          // what can be done in the game, gone once it ended
	status      func() string   // nil for none
	note        func() string   // the smaller line under status, nil for none
	board       func()
	above       func() // nil for none
	below       func()
	right       func()
	// In place of the settings key, the status and the note once ended, the
	// result; both nil for a page without one.
	ended  func() bool
	result func()
	// The player card takes the place of the status while card is true: it is
	// laid over slot, the middle of the left column. Both nil for none.
	card func() bool
	slot *ui.Element
}

func threeColumns(e Env, c columns) {
	window := ui.Current().Size()
	// The columns take the draft's window at most, in the middle; the scene
	// fills the rest.
	size := ui.NewMemo(func() ui.Size {
		v := window.Get()
		return ui.Size{Width: min(v.Width, theme.WideWidth), Height: min(v.Height, theme.WideHeight)}
	})
	// Each side column takes what the board at full height leaves.
	side := func() s.Attr {
		v := size.Get()
		if e.Skin.Get().Stacked {
			return s.Of(s.Width(max(theme.SideColumn, theme.PanelColumn-(theme.WideWidth-v.Width)/2)),
				s.MarginTop(theme.PanelTop), s.MarginBottom(theme.PanelBottom))
		}
		return s.Width(max(theme.SideColumn, (v.Width-boardAspect*v.Height)/2-theme.Space16))
	}
	stage := ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Justify(s.Center), s.Align(s.Center))
	stage.Children(func() { columnRow(e, c, size.Get, side) })
}

func columnRow(e Env, c columns, size func() ui.Size, side func() s.Attr) {
	stacked := func() bool { return e.Skin.Get().Stacked }
	playing := func() bool { return c.ended == nil || !c.ended() }
	cards := func() bool { return stacked() && playing() }
	carding := func() bool { return c.card != nil && c.card() }
	// middle is the room of the status, empty while the card lies on it.
	middle := func(look ...s.Attr) ui.Element {
		el := ui.Column().Style(s.Justify(s.Center), s.Align(s.Center), s.Dynamic(func() s.Attr {
			if carding() {
				return s.Opacity(0)
			}
			return s.Of()
		})).Style(look...)
		if c.slot != nil {
			el.Ref(c.slot)
		}
		return el
	}
	line := func(more ...s.Attr) {
		ui.Box().AccessHidden(true).Style(s.NoShrink(true), s.Height(1), s.Dynamic(func() s.Attr { return s.Background(e.Skin.Get().Side.Line) })).Style(more...)
	}
	status := func(size theme.TextStyle) {
		rule := func() {
			ui.Box().AccessHidden(true).Style(s.Grow(1), s.Basis(0), s.MaxWidth(theme.StatusRule), s.Height(1), s.Dynamic(func() s.Attr { return s.Background(e.Skin.Get().Side.Rule) }))
		}
		if c.status != nil {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(theme.Space24), s.PaddingX(theme.Space20)).Children(func() {
				ui.Show(stacked, rule)
				ui.Text(c.status).Style(component.TextStyle(size), s.FontWeight(s.Semibold), s.TextAlign(s.Center),
					s.Dynamic(func() s.Attr { return s.TextColor(e.Skin.Get().Side.Text) }))
				ui.Show(stacked, rule)
			})
		}
		if c.note != nil {
			ui.Text(c.note).Style(component.TextStyle(theme.Text12), s.TextAlign(s.Center),
				s.Dynamic(func() s.Attr { return s.TextColor(e.Skin.Get().Side.Sub) }))
		}
	}
	plateAt := func(plate func(plateForm), form plateForm) {
		if plate != nil {
			plate(form)
		}
	}
	ui.Row().Style(s.Width(s.Fill), s.MaxWidth(theme.WideWidth), s.MaxHeight(theme.WideHeight), s.Grow(1), s.MinHeight(0), s.Justify(s.Center), s.Align(s.Stretch), s.Dynamic(func() s.Attr {
		if stacked() {
			return s.Of(s.Padding(theme.Space16, theme.PanelEdge), s.Gap(theme.PanelGap))
		}
		return s.Of(s.Padding(theme.Space16), s.Gap(theme.Space16))
	})).Children(func() {
		ui.Column().Style(s.NoShrink(true), s.BorderWidth(1), s.Dynamic(side), s.Dynamic(func() s.Attr {
			k := e.Skin.Get().Side
			panel := s.Of(s.Radius(k.Radius), s.Background(k.Face), s.BorderColor(k.Edge))
			switch {
			case cards():
				return s.Of(panel, s.Padding(5, 15, theme.PanelAction-1))
			case stacked():
				return s.Of(panel, s.Padding(5, 15, 15), s.Gap(theme.Space8))
			}
			return s.Of(panel, s.Padding(theme.Space12), s.Gap(theme.Space8))
		})).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.NoShrink(true)).Children(func() {
				ui.Row().Style(s.Grow(1), s.Basis(0)).Children(func() {
					ui.Show(func() bool { return c.leave != nil && playing() }, func() { sideKey(e, exitIcon, locales.LeaveGame, c.leave) })
				})
				modeLabel(e, c.title, true)
				ui.Row().Style(s.Grow(1), s.Basis(0), s.Justify(s.End)).Children(func() {
					ui.Show(func() bool { return c.setting != nil && playing() }, func() { sideKey(e, gearIcon, locales.GameSettings, c.setting) })
				})
			})
			ui.Show(stacked, func() {
				line(s.Dynamic(func() s.Attr {
					if playing() {
						return s.MarginTop(theme.Space8)
					}
					return s.Of()
				}))
			})
			ui.Show(cards, func() {
				// Where a window is lower than the draft's, the room gives way.
				room := func(height float32) s.Attr { return s.Of(s.Height(height), s.MinHeight(0), s.Shrink(1)) }
				// With the card open the plates are lower, and it has the room.
				either := func(height, tight float32) s.Attr {
					return s.Dynamic(func() s.Attr {
						if carding() {
							return room(tight)
						}
						return room(height)
					})
				}
				ui.Box().Style(either(theme.PanelPlate, theme.PanelPlateTight))
				plateAt(c.top, plateCard)
				middle(either(theme.PanelStatus, theme.PanelCard), s.Gap(theme.Space4)).Children(func() { status(theme.StatusPanel) })
				plateAt(c.bottom, plateCard)
				ui.Box().Style(s.Grow(1)) // a second row of actions takes this room first
				line()
				ui.Box().Style(room(theme.PanelAction))
				ui.Column().Style(s.NoShrink(true), s.Gap(theme.Space8)).Children(c.actions)
			}, func() {
				plateAt(c.top, plateLong)
				middle(s.Grow(1), s.MinHeight(0), s.Gap(theme.Space8)).Children(func() {
					ui.Show(playing, func() { status(theme.Text14) }, c.result)
				})
				ui.Show(playing, c.actions)
				plateAt(c.bottom, plateLong)
			})
		})
		// As wide as the board comes out at the height the rows around it
		// leave, so that those rows end where the board does.
		// The board, with the rows around it, lies on the skin's table.
		const pad = theme.Space12
		rows := float32(2*theme.Space16 + 2*pad)
		if c.below != nil {
			rows += theme.ToolKey + theme.Space8
		}
		table := ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.Space8), s.Padding(pad), s.Dynamic(func() s.Attr {
			k, rows := e.Skin.Get(), rows
			if c.above != nil {
				rows += component.CapturedHeight(k) + theme.Space8
			}
			return s.MaxWidth(component.BoardAspect(k)*(size().Height-rows) + 2*pad)
		}))
		paint(table, func() skin.Table { return e.Skin.Get().Table }, func(p *ui.Painter, r ui.Rect, t skin.Table) {
			if len(t.Top.Stops) == 0 {
				return // a skin without a table: the board lies on the scene
			}
			p.FillGradient(r, t.Top, theme.RadiusMd)
			p.Border(r, t.Edge, 1, theme.RadiusMd)
			p.Border(grow(r, -theme.Space4), t.Inlay, 1, theme.RadiusMd-theme.Space4)
		})
		table.Children(func() {
			if c.above != nil {
				c.above()
			}
			ui.Box().Style(s.Grow(1), s.MinHeight(0)).Children(c.board)
			if c.below != nil {
				c.below()
			}
		})
		ui.Column().Style(s.NoShrink(true), s.Dynamic(side)).Children(func() {
			if c.right != nil {
				c.right()
			}
		})
	})
}

// exitIcon is the arrow of 退出棋局.
var exitIcon = icon("M14 5l-6 6 6 6")

// sideKey is a key at the top of the left column: a thin ring in the middle of
// what takes a press, which reaches over the row and the panel's padding.
func sideKey(e Env, glyph *ui.SVG, label func() string, onClick func()) {
	const ring = theme.SideKeyRing
	component.Pressable(onClick).Label(label).Tooltip(label).Style(s.NoShrink(true), s.Size(s.Px(theme.SideKey), s.Px(theme.SideKey)), s.Margin(-2, -5), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		face := ui.Row().Style(component.Sink, s.Size(s.Px(ring), s.Px(ring)), s.Align(s.Center), s.Justify(s.Center))
		text := func() s.Color { return e.Skin.Get().Side.Text }
		paint(face, text, func(p *ui.Painter, r ui.Rect, c s.Color) { p.Border(r, c.Alpha(0.55), 1, r.H/2) })
		face.Children(func() {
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

// portrait is a game's page in the portrait layouts: the label, the plates,
// the board with the pieces the opponent took over it, and under it the
// user's with the board's tools, then the bottom keys. A Stacked skin has the
// opponent's plate over the board with those pieces and the user's under it,
// all as wide as the board, and what height is left goes between the parts.
// Changing the skin moves the parts; the board stays the same element.
type portrait struct {
	title        func() string
	theirs, mine func(plateForm) // the plates; nil for a page without players
	above        func()          // nil for none
	below        func()
	keys         func()
	board        func()
}

// stacked is whether the portrait page is laid out so now.
func (r *ending) stacked(e Env) bool { return e.Skin.Get().Stacked && !r.ended() }

// portraitRows is how much of a portrait window's height the page takes
// beside its board during a game: its padding, the label, the plates, the
// taken pieces, the tools and the keys, with the gaps between.
func portraitRows(k *skin.Skin, players bool) float32 {
	if !k.Stacked {
		rows := float32(theme.Space8 + theme.Space16 + theme.ToolKey + theme.ToolHeight + 3*theme.Space8)
		if players {
			rows += theme.PlateHeight + theme.CapturedPiece + 2*theme.Space8
		}
		return rows + theme.Title12.LineHeight
	}
	rows := theme.Text14.LineHeight + 2*theme.Space8 + 3*theme.Space4 + theme.StackGap + theme.StackBelow + theme.StackBelowGap + k.KeySize
	if players {
		rows += 2*theme.PlateHeightLong + 2*theme.StackGap + component.CapturedHeight(k) + theme.StackAbove
	}
	return rows
}

func portraitPage(e Env, layout func() int, res *ending, parts resultParts, g portrait) {
	stacked := func() bool { return res.stacked(e) }
	rows := func() float32 { return portraitRows(e.Skin.Get(), g.theirs != nil) }
	// spare takes its share of the height a stacked page has left.
	spare := func(share float32) {
		ui.Show(stacked, func() { ui.Box().Style(s.Grow(share), s.MinHeight(theme.Space4)) })
	}
	ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Dynamic(func() s.Attr {
		if stacked() {
			return s.Padding(theme.Space8)
		}
		return s.Of(s.Padding(theme.Space8, theme.Space8, theme.Space16), s.Gap(theme.Space8))
	})).Children(func() {
		modeLabel(e, g.title, false)
		spare(4)
		ui.Column().Style(s.Dynamic(func() s.Attr {
			if stacked() {
				return s.Of(s.NoShrink(true), s.Gap(theme.StackGap), s.AlignSelf(s.Center), s.Width(res.boardWidth(e, rows())))
			}
			return s.Of(s.Grow(1), s.MinHeight(0), s.Gap(theme.Space8))
		})).Children(func() {
			long := func(plate func(plateForm)) {
				ui.Box().Style(s.NoShrink(true), s.PaddingX(theme.PlateInsetLong)).Children(func() { plate(plateLong) })
			}
			if g.theirs != nil {
				ui.Show(stacked, func() { long(g.theirs) }, func() {
					plateRow(layout, func() {
						plateBox(layout, func() { g.theirs(plateShort) })
						plateBox(layout, func() { g.mine(plateShort) })
					})
				})
			}
			ui.Box().Style(s.Dynamic(func() s.Attr {
				if stacked() {
					return s.NoShrink(true)
				}
				return s.Of(s.Grow(1), s.MinHeight(0))
			})).Children(func() { res.boardArea(e, layout, rows, parts, g.above, g.board) })
			ui.Show(res.ended, func() { res.panel(e, layout, parts) }, func() {
				// What takes a press of the tools is higher than the row, and
				// reaches to the board's edge.
				ui.Column().Style(s.NoShrink(true), s.Justify(s.Center), s.Dynamic(func() s.Attr {
					if stacked() {
						const over = (theme.ToolKey - theme.StackBelow) / 2
						return s.Of(s.Height(theme.ToolKey), s.Margin(-over, -theme.Space4, theme.StackBelowGap-over))
					}
					return s.Of()
				})).Children(g.below)
			})
			if g.mine != nil {
				ui.Show(stacked, func() { long(g.mine) })
			}
		})
		spare(4)
		ui.Show(func() bool { return !res.ended() }, func() {
			ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(theme.Space8), s.Dynamic(func() s.Attr {
				if stacked() {
					return s.PaddingX(theme.Space8)
				}
				return s.PaddingX(theme.Space4)
			})).Children(g.keys)
		})
		spare(3)
	})
}

// narrowColumn keeps a page without the scene (its board, then its controls)
// from spreading over a wide window: at most theme.BoardColumn, in the middle.
func narrowColumn() s.Attr {
	return s.Of(s.Width(s.Fill), s.MaxWidth(theme.BoardColumn), s.AlignSelf(s.Center))
}
