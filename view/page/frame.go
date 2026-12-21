package page

import (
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
	case w >= theme.WideWidth:
		return bandWide
	case w >= theme.MediumWidth:
		return bandMedium
	}
	return bandNarrow
}

// band follows the window's size.
func band() func() int {
	size := ui.Current().Size()
	return ui.NewMemo(func() int { v := size.Get(); return bandOf(v.Width, v.Height) }).Get
}

// plateRow holds the two plates of a game: half the row each, and from
// bandMedium on at most theme.PlateMax wide, at the row's two ends.
func plateRow(band func() int, plates func()) {
	ui.Row().Style(s.Gap(theme.Space8), s.NoShrink(true), s.Dynamic(func() s.Attr {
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

// topRows are what a portrait page has over its board: the game's name, the
// two plates, and in a skin with a status strip the round with whose turn it
// is, or the newest message (said, nil for none). In a skin with a wide look
// a window of the middle band has the name, the round and the status
// between its two plates instead. round is "" once the game is over.
func topRows(e Env, layout func() int, title func() string, theirs, mine func(), round, status, said func() string) {
	look := func() skin.Wide { return wideLook(e) }
	ui.Show(func() bool { return layout() == bandMedium && e.Skin.Get().Wide != nil }, func() {
		ui.Row().Style(s.NoShrink(true), s.Align(s.Start), s.Gap(theme.Space8), s.PaddingX(theme.Space16), s.PaddingTop(theme.Space8)).Children(func() {
			ui.Column().Style(s.Width(theme.MidPlateWidth), s.NoShrink(true)).Children(theirs)
			ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.Space4)).Children(func() {
				ink := func(of func(skin.Wide) s.Color) s.Attr {
					return s.Dynamic(func() s.Attr { return s.TextColor(of(look())) })
				}
				text := ink(func(k skin.Wide) s.Color { return k.Text })
				ui.Text(title).Style(component.TextStyle(theme.Kai18), s.FontSize(theme.MidTitle), s.FontWeight(s.Semibold), s.SingleLine(true), text)
				ui.Text(round).Style(component.TextStyle(theme.Kai16), s.FontSize(theme.Text14.Size), s.SingleLine(true), ink(func(k skin.Wide) s.Color { return k.Sub }))
				ui.Text(status).Style(component.TextStyle(theme.Kai18), s.FontSize(theme.MidStatus), s.FontWeight(s.Semibold), s.LetterSpacing(2), s.SingleLine(true), text)
			})
			ui.Column().Style(s.Width(theme.MidPlateWidth), s.NoShrink(true)).Children(mine)
		})
	}, func() {
		modeLabel(e, title)
		plateRow(layout, func() {
			plateBox(layout, theirs)
			plateBox(layout, mine)
		})
		statusStrip(e, func() string {
			if r := round(); r != "" {
				return r + " · " + status()
			}
			return status()
		}, said)
	})
}

// columns are the three columns of a wide window: the game's label with the
// settings key, then top, the status and bottom in the left one; the board in
// the middle, as high as the window, with above over it and below under it
// (the captured pieces and the board's tools); right in the last, which
// stays empty when right is nil, so that the board keeps the middle.
// The left column is a panel of the skin; a skin with a wide look of its own
// (skin.Wide) has wideColumns in their place.
type columns struct {
	title       func() string
	setting     func()
	top, bottom func()
	status      func() string // nil for none
	round       func() string // the game's round, over status in a skin with a wide look; nil for none
	note        func() string // the smaller line under status, nil for none
	board       func()
	above       func() // nil for none
	below       func()
	right       func()
}

func threeColumns(e Env, c columns) {
	ui.Show(func() bool { return e.Skin.Get().Wide != nil }, func() { wideColumns(e, c) }, func() { panelColumns(e, c) })
}

// panelColumns are the columns with the skin's panel at the left.
func panelColumns(e Env, c columns) {
	size := ui.Current().Size()
	// Each side column takes what the board at full height leaves.
	side := func() s.Attr {
		v := size.Get()
		return s.Width(min(theme.SideMax, max(theme.SideColumn, (v.Width-boardAspect*v.Height)/2-theme.Space16)))
	}
	ui.Row().Style(s.Grow(1), s.MinHeight(0), s.Padding(theme.Space16), s.Gap(theme.Space16), s.Justify(s.Center), s.Align(s.Stretch)).Children(func() {
		ui.Column().Style(s.NoShrink(true), s.Gap(theme.Space8), s.Padding(theme.Space12), s.Radius(theme.RadiusMd), s.BorderWidth(1), s.Dynamic(side), s.Dynamic(func() s.Attr {
			k := e.Skin.Get().Side
			return s.Of(s.Background(k.Face), s.BorderColor(k.Edge))
		})).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.NoShrink(true)).Children(func() {
				ui.Box().Style(s.Grow(1), s.Basis(0))
				modeLabel(e, c.title)
				ui.Row().Style(s.Grow(1), s.Basis(0), s.Justify(s.End)).Children(func() {
					if c.setting != nil {
						menuKey(func() skin.Button { return e.Skin.Get().Key }, gearIcon, locales.GameSettings, c.setting)
					}
				})
			})
			c.top()
			ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Justify(s.Center), s.Align(s.Center), s.Gap(theme.Space8)).Children(func() {
				if c.status != nil {
					ui.Text(c.status).Style(component.TextStyle(theme.Text14), s.FontWeight(s.Semibold), s.TextAlign(s.Center),
						s.Dynamic(func() s.Attr { return s.TextColor(e.Skin.Get().Side.Text) }))
				}
				if c.note != nil {
					ui.Text(c.note).Style(component.TextStyle(theme.Text12), s.TextAlign(s.Center),
						s.Dynamic(func() s.Attr { return s.TextColor(e.Skin.Get().Side.Sub) }))
				}
			})
			c.bottom()
		})
		// As wide as the board comes out at the height the rows around it
		// leave, so that those rows end where the board does.
		// The board, with the rows around it, lies on the skin's table.
		rows := float32(2 * theme.Space16)
		if c.above != nil {
			rows += theme.CapturedPiece + theme.Space8
		}
		if c.below != nil {
			rows += theme.ToolKey + theme.Space8
		}
		const pad = theme.Space12
		table := ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.Space8), s.Padding(pad), s.Dynamic(func() s.Attr {
			return s.MaxWidth(component.BoardAspect*(size.Get().Height-rows-2*pad) + 2*pad)
		}))
		paint(table, e.Skin.Get, func(p *ui.Painter, r ui.Rect, k *skin.Skin) {
			t := k.Table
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

// onStone holds a portrait page's board with the rows over and under it,
// which rows makes. Where the scene has a stone for the board
// (skin.Scene.Grid) they keep theme.StoneMargin of the page's width free at
// each side, so that the stone's banks and the water show.
func onStone(e Env, rows func()) {
	size := ui.Current().Size()
	ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Gap(theme.Space8), s.Dynamic(func() s.Attr {
		if e.Skin.Get().Scene.Grid.W == 0 {
			return s.Of()
		}
		return s.PaddingX(max(0, size.Get().Width*theme.StoneMargin-theme.Space8))
	})).Children(rows)
}

// boardSkin is the skin a game's board is drawn in: bare where the scene has
// a stone for it.
func boardSkin(e Env, _ func() int) func() *skin.Skin {
	return func() *skin.Skin {
		if k := e.Skin.Get(); k.OnStone != nil {
			return k.OnStone
		} else {
			return k
		}
	}
}

// actionRow shows a game menu's items as buttons in a row, for a wide
// window: all but the settings, which have their key at the top, leaving,
// which closing the window or the result's 退出 does there, and those gone.
// The ones that end the game are in the danger colour.
func actionRow(e Env, items []menuItem) {
	ui.Row().Style(s.NoShrink(true), s.Gap(theme.Space8)).Children(func() {
		for _, it := range items {
			if it.icon == gearIcon || it.icon == logOutIcon {
				continue
			}
			key := func() {
				if e.Skin.Peek().Wide != nil { // shortcut: the look is taken when the page is built
					wideKey(e, it)
					return
				}
				// In a skin with its own buttons only what ends the game stands out.
				kind := primary
				if it.danger {
					kind = danger
				} else if e.Skin.Peek().Overlay.Own {
					kind = secondary
				}
				b := gameButton(e, kind, component.Normal, it.label, it.do).Style(s.Grow(1), s.Basis(s.Auto))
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
	})
}

// narrowColumn keeps a page without the scene (its board, then its controls)
// from spreading over a wide window: at most theme.BoardColumn, in the middle.
func narrowColumn() s.Attr {
	return s.Of(s.Width(s.Fill), s.MaxWidth(theme.BoardColumn), s.AlignSelf(s.Center))
}
