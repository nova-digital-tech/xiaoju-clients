package page

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// The icons of the game menu, as the visual draft draws them.
var (
	menuIcon    = icon("M4 6h14M4 11h14M4 16h14")
	undoIcon    = icon("M7 8h7a5 5 0 0 1 0 10H8M10 4 6 8l4 4")
	restartIcon = icon("M4 11a7 7 0 1 0 2.2-5.1M4 3v4.5h4.5")
	resignIcon  = icon("M5 20V3M5 4h11l-2.5 4 2.5 4H5")
)

// menuItem is a line of the game menu.
type menuItem struct {
	icon   *ui.SVG
	label  func() string
	danger bool
	// off is why the item cannot be used now, "" when it can; nil for an item
	// always usable. An item that cannot be used is grey, its reason beside it.
	off func() string
	do  func()
}

// gameMenu is the menu key at the lower left of a game and its menu (棋局菜单),
// which opens upwards. From end on, the items are those that end the game,
// apart from the rest (product doc §11.1).
func gameMenu(e Env, items []menuItem, end int) {
	open := ui.NewSignal(false)
	look := func() skin.Button { return e.Skin.Get().Key }
	var key ui.Element
	key = component.Pressable(func() { open.Set(!open.Peek()) }).Label(locales.GameMenu).
		Style(s.Size(s.Px(theme.ToolHeight), s.Px(theme.ToolHeight)), s.NoShrink(true)).Children(func() {
		face := ui.Row().Style(component.Sink, s.Size(s.Fill, s.Fill), s.Align(s.Center), s.Justify(s.Center))
		paint(face, look, func(p *ui.Painter, r ui.Rect, k skin.Button) {
			p.Fill(ui.Rect{X: r.X, Y: r.Y + theme.ToolBase, W: r.W, H: r.H}, k.Base, theme.RadiusSm)
			p.FillGradient(r, k.Face, theme.RadiusSm)
			p.Border(r, k.Edge, 1, theme.RadiusSm)
			p.Border(grow(r, -theme.ToolInset), k.Inner, 1, theme.RadiusSm/2)
		})
		face.Children(func() {
			ui.Icon(menuIcon).Style(s.Size(s.Px(theme.MenuKeyIcon), s.Px(theme.MenuKeyIcon)), s.Dynamic(func() s.Attr { return s.TextColor(look().Ink) }))
		})
	})
	component.Menu(key, open, locales.GameMenu, func() {
		for i, it := range items {
			if i == end && i > 0 {
				ui.Box().Style(s.Height(theme.Space8), s.NoShrink(true))
			}
			row := component.Row{Icon: it.icon, Label: it.label, Value: it.off, Danger: it.danger}
			line := component.ListRow(row, func() {
				if open.Peek() { // a menu fading out takes no second press
					open.Set(false)
					it.do()
				}
			})
			if it.off != nil {
				line.Disabled(func() bool { return it.off() != "" })
			}
		}
	})
}

// boardPrefs are the board's settings, shared by the settings page and the
// settings inside a game: the move sound, the coordinates and the skin.
func boardPrefs(e Env) {
	pref(locales.MoveSound, func() ui.Element {
		return component.Switch(locales.MoveSound, func() bool { return e.Settings.Get().MoveSound }, locales.SwitchOn, locales.SwitchOff, e.Core.SetMoveSound)
	})
	pref(locales.Coordinates, func() ui.Element {
		return component.Switch(locales.Coordinates, func() bool { return e.Settings.Get().Coordinates }, locales.Show, locales.Hide, e.Core.SetCoordinates)
	})
	skins(e)
}

// boardSettings is the sheet 棋盘设置 over a game while open. A change shows at
// once, and the game goes on below it.
func boardSettings(e Env, open *ui.Signal[bool]) {
	component.Sheet(open, locales.BoardSettings, func() {
		ui.Column().Children(func() { boardPrefs(e) })
	})
}

// resultCard shows over the final board, while open, the seal of how the game
// ended for the user (胜, 负, 和), the result with its reason, and what to do
// next. Escape, which is also Android's Back, goes back.
func resultCard(e Env, open *ui.Signal[bool], seal, result func() string, again, back func()) {
	press := func(then func()) func() {
		return func() {
			if open.Peek() { // not again while it fades out
				then()
			}
		}
	}
	again, back = press(again), press(back)
	o := func() skin.Overlay { return e.Skin.Get().Overlay }
	ui.DialogBase(open, func(_, panel ui.Element) {
		// The panel covers the window, so that the board takes no press, and
		// lets the final board show through.
		panel.Role(ui.RoleAlertDialog).Label(result).OverlayShortcut(0, ui.KeyEscape, back)
		panel.Style(s.Size(s.Fill, s.Fill), s.Align(s.Center), s.Justify(s.Center),
			s.Dynamic(func() s.Attr { return s.Background(o().Faint) }),
			ui.Animate(&ui.Transition{Opacity: true, Animation: ui.Animation{Duration: 240 * time.Millisecond}}),
			s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)))
		ui.Column().Style(s.Width(theme.ResultCard), s.MaxWidth(s.Fill), s.Padding(theme.Space24, theme.Space20, theme.Space16), s.Align(s.Center), s.Gap(theme.Space12),
			s.Radius(theme.RadiusMd), s.BorderWidth(1), s.Shadow(theme.ShadowDialog),
			s.Dynamic(func() s.Attr { return s.Of(s.Background(o().Face), s.BorderColor(o().Edge)) })).Children(func() {
			ui.Row().AccessHidden(true).Style(s.MinWidth(theme.ResultSeal), s.Height(theme.ResultSeal), s.PaddingX(theme.Space8), s.Align(s.Center), s.Justify(s.Center),
				s.Radius(theme.RadiusSm), s.Background(theme.SealRed)).Children(func() {
				ui.Text(seal).Style(component.Font(theme.FamilyKai), s.FontSize(theme.ResultSealText), s.TextColor(theme.Paper), s.NoWrap(true))
			})
			ui.Text(result).Style(component.TextStyle(theme.Text14), s.TextAlign(s.Center), s.Dynamic(func() s.Attr { return s.TextColor(o().Text) }))
			component.PrimaryButton(component.Normal, locales.PlayAgain, again).Style(s.Width(s.Fill), s.MarginTop(theme.Space8))
			component.Pressable(back).Label(locales.Back).Style(s.Height(theme.ToolHeight), s.PaddingX(theme.Space20), s.Justify(s.Center)).Children(func() {
				ui.Text(locales.Back).Style(component.Sink, component.TextStyle(theme.Text14), s.FontWeight(s.Semibold), s.Dynamic(func() s.Attr { return s.TextColor(o().Text) }))
			})
		})
	})
}
