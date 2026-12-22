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
// settings key, then top, the status and bottom in the left one; the board in
// the middle, as high as the window, with above over it and below under it
// (the captured pieces and the board's tools); right in the last, which
// stays empty when right is nil, so that the board keeps the middle.
// The left column is a panel of the skin.
type columns struct {
	title       func() string
	setting     func()
	top, bottom func()
	status      func() string // nil for none
	note        func() string // the smaller line under status, nil for none
	board       func()
	above       func() // nil for none
	below       func()
	right       func()
	// In place of the settings key, the status and the note once ended, the
	// result; both nil for a page without one.
	ended  func() bool
	result func()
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
		return s.Width(max(theme.SideColumn, (v.Width-boardAspect*v.Height)/2-theme.Space16))
	}
	stage := ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Justify(s.Center), s.Align(s.Center))
	stage.Children(func() { columnRow(e, c, size.Get, side) })
}

func columnRow(e Env, c columns, size func() ui.Size, side func() s.Attr) {
	playing := func() bool { return c.ended == nil || !c.ended() }
	ui.Row().Style(s.Width(s.Fill), s.MaxWidth(theme.WideWidth), s.MaxHeight(theme.WideHeight), s.Grow(1), s.MinHeight(0), s.Padding(theme.Space16), s.Gap(theme.Space16), s.Justify(s.Center), s.Align(s.Stretch)).Children(func() {
		ui.Column().Style(s.NoShrink(true), s.Gap(theme.Space8), s.Padding(theme.Space12), s.Radius(theme.RadiusMd), s.BorderWidth(1), s.Dynamic(side), s.Dynamic(func() s.Attr {
			k := e.Skin.Get().Side
			return s.Of(s.Background(k.Face), s.BorderColor(k.Edge))
		})).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.NoShrink(true)).Children(func() {
				ui.Box().Style(s.Grow(1), s.Basis(0))
				modeLabel(e, c.title)
				ui.Row().Style(s.Grow(1), s.Basis(0), s.Justify(s.End)).Children(func() {
					ui.Show(func() bool { return c.setting != nil && playing() }, func() {
						menuKey(func() skin.Button { return e.Skin.Get().Key }, gearIcon, locales.GameSettings, c.setting)
					})
				})
			})
			c.top()
			ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Justify(s.Center), s.Align(s.Center), s.Gap(theme.Space8)).Children(func() {
				ui.Show(playing, func() {
					if c.status != nil {
						ui.Text(c.status).Style(component.TextStyle(theme.Text14), s.FontWeight(s.Semibold), s.TextAlign(s.Center),
							s.Dynamic(func() s.Attr { return s.TextColor(e.Skin.Get().Side.Text) }))
					}
					if c.note != nil {
						ui.Text(c.note).Style(component.TextStyle(theme.Text12), s.TextAlign(s.Center),
							s.Dynamic(func() s.Attr { return s.TextColor(e.Skin.Get().Side.Sub) }))
					}
				}, c.result)
			})
			c.bottom()
		})
		// As wide as the board comes out at the height the rows around it
		// leave, so that those rows end where the board does.
		// The board, with the rows around it, lies on the skin's table.
		const pad = theme.Space12
		rows := float32(2*theme.Space16 + 2*pad)
		if c.above != nil {
			rows += theme.CapturedPiece + theme.Space8
		}
		if c.below != nil {
			rows += theme.ToolKey + theme.Space8
		}
		table := ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.Space8), s.Padding(pad), s.Dynamic(func() s.Attr {
			v := size()
			most := component.BoardAspect * (v.Height - rows)
			if e.Skin.Get().Scene.Faded != nil {
				// The whole stone of the faded picture shows, at most
				// StonePlace wide and the window's height but its edges,
				// and the side columns keep off it.
				stone := min(theme.StonePlace, (v.Height-2*theme.Space24)/theme.StoneAspect)
				board := min(most, theme.StoneBoard*stone)
				// Lower or raise the board so that the stone's middle,
				// just under the grid's, is the window's.
				var above, below float32
				if c.above != nil {
					above = theme.CapturedPiece + theme.Space8
				}
				if c.below != nil {
					below = theme.ToolKey + theme.Space8
				}
				g := component.BoardGrid(ui.Rect{W: board, H: board / component.BoardAspect})
				shift := 2*(board/component.BoardAspect/2-(g.Y+g.H/2)-theme.StoneGridRise*board/(theme.StoneBoard*358)) + below - above
				top, bottom := pad+max(0, shift), pad+max(0, -shift)
				return s.Of(s.MaxWidth(stone+2*pad), s.Padding(top, pad+(stone-board)/2, bottom))
			}
			return s.MaxWidth(most + 2*pad)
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

// actionRow shows a game menu's items as buttons in a row, for a wide
// window: all but the settings, which have their key at the top, leaving,
// which closing the window or the result's 退出 does there, and those gone.
// The ones that end the game are in the danger colour.
func actionRow(items []menuItem) {
	ui.Row().Style(s.NoShrink(true), s.Gap(theme.Space8)).Children(func() {
		for _, it := range items {
			if it.icon == gearIcon || it.icon == logOutIcon {
				continue
			}
			key := func() {
				make := component.PrimaryButton[func() string]
				if it.danger {
					make = component.DangerButton[func() string]
				}
				b := make(component.Normal, it.label, it.do).Style(s.Grow(1), s.Basis(s.Auto))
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
