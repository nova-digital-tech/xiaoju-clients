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
	closeIcon   = icon("M5 5l12 12M17 5L5 17")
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

// gameMenu is the menu key at the lower left of a game and the column of tool
// keys (工具键菜单) that rises from it, on a tray. From end on, the keys are
// those that end the game, apart from the rest (product doc §11.1). While it
// is open the menu key shows 关闭 in its place; a press on it, outside the
// tray, or Escape closes it. open is whether it is open.
func gameMenu(e Env, open *ui.Signal[bool], items []menuItem, end int) {
	key := menuKey(func() skin.Button { return e.Skin.Get().Key }, menuIcon, locales.GameMenu, func() { open.Set(true) })
	look := func() skin.ToolMenu { return e.Skin.Get().Menu }
	fade := ui.Animate(&ui.Transition{Opacity: true, Pose: true, Animation: ui.Animation{Duration: 160 * time.Millisecond}})
	ui.DialogBase(open, func(backdrop, dialog ui.Element) {
		shut := func() { open.Set(false) }
		backdrop.Style(s.Background(theme.Scrim), fade, s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)))
		backdrop.OnPointer(func(ev ui.PointerEvent) {
			if ev.Kind == ui.PointerPress {
				shut()
			}
		})
		dialog.Label(locales.GameMenu).OverlayShortcut(0, ui.KeyEscape, shut)
		// The panel lies over the menu key: the tray, then the key, now 关闭.
		ui.AttachTo(key, ui.Placement{Side: ui.SideTop, Align: s.Start, Offset: -theme.ToolHeight, EdgeMargin: -1}, func(panel ui.Element) {
			panel.Role(ui.RoleGroup).Label(locales.GameMenu).Style(s.Gap(theme.Space4), s.Align(s.Start))
			tray := ui.Column().Style(s.Padding(theme.ToolTrayPadding), s.Gap(theme.ToolKeyGap), s.Align(s.Stretch), fade, s.Enter(s.Opacity(0), s.Y(theme.MenuRise)), s.Exit(s.Opacity(0)))
			paint(tray, look, func(p *ui.Painter, r ui.Rect, k skin.ToolMenu) {
				p.Shadow(r, theme.RadiusMd, 0, theme.Space4, theme.Space8, 0, theme.ToolShadow.Alpha(0.35))
				p.Fill(r, k.Tray, theme.RadiusMd)
				p.Border(r, k.TrayEdge, 1, theme.RadiusMd)
				p.Line(r.X+theme.Space8, r.Y+1.5, r.X+r.W-theme.Space8, r.Y+1.5, 1, k.Line)
			})
			tray.Children(func() {
				for i, it := range items {
					if i == end && i > 0 {
						line := ui.Box().AccessHidden(true).Style(s.Height(theme.ToolGroupGap-theme.ToolKeyGap), s.NoShrink(true))
						paint(line, look, func(p *ui.Painter, r ui.Rect, k skin.ToolMenu) {
							p.Line(r.X+1, r.Y+r.H/2, r.X+r.W-1, r.Y+r.H/2, 1, k.Line)
						})
					}
					toolKey(look, it, func() {
						if open.Peek() { // a menu fading out takes no second press
							shut()
							it.do()
						}
					})
				}
			})
			menuKey(func() skin.Button { return e.Skin.Get().KeyOn }, closeIcon, locales.Close, shut)
		})
	})
}

// menuKey is the key at the lower left, in the look of k.
func menuKey(k func() skin.Button, glyph *ui.SVG, label func() string, onClick func()) ui.Element {
	return component.Pressable(onClick).Label(label).
		Style(s.Size(s.Px(theme.ToolHeight), s.Px(theme.ToolHeight)), s.NoShrink(true)).Children(func() {
		face := ui.Row().Style(component.Sink, s.Size(s.Fill, s.Fill), s.Align(s.Center), s.Justify(s.Center))
		paint(face, k, drawKey)
		face.Children(func() {
			ui.Icon(glyph).Style(s.Size(s.Px(theme.MenuKeyIcon), s.Px(theme.MenuKeyIcon)), s.Dynamic(func() s.Attr { return s.TextColor(k().Ink) }))
		})
	})
}

// drawKey draws a raised key: its base below, its face, its edge and the thin
// line inside. A look without a face draws nothing.
func drawKey(p *ui.Painter, r ui.Rect, k skin.Button) {
	p.Fill(ui.Rect{X: r.X, Y: r.Y + theme.ToolBase, W: r.W, H: r.H}, k.Base, theme.RadiusSm)
	p.FillGradient(r, k.Face, theme.RadiusSm)
	p.Border(r, k.Edge, 1, theme.RadiusSm)
	p.Border(grow(r, -theme.ToolInset), k.Inner, 1, theme.RadiusSm/2)
}

// toolKey is a key of the menu: its icon above its label. A key that cannot
// be used is grey, with its reason on a tag at its top right.
func toolKey(look func() skin.ToolMenu, it menuItem, onClick func()) {
	off := func() bool { return it.off != nil && it.off() != "" }
	k := func() skin.Button {
		if off() {
			return look().KeyOff
		}
		return look().Key
	}
	ink := func() s.Color {
		if it.danger && !off() {
			return look().Danger
		}
		return k().Ink
	}
	key := component.Pressable(onClick).Label(it.label).Style(s.Height(theme.ToolKey), s.MinWidth(theme.ToolKey), s.NoShrink(true))
	if it.off != nil {
		key.Disabled(off)
	}
	key.Children(func() {
		face := ui.Column().Style(component.Sink, s.Size(s.Fill, s.Fill), s.PaddingX(theme.ToolTrayPadding), s.Align(s.Center), s.Justify(s.Center), s.Gap(theme.Space4))
		paint(face, k, drawKey)
		face.Children(func() {
			ui.Icon(it.icon).Style(s.Size(s.Px(theme.ToolKeyIcon), s.Px(theme.ToolKeyIcon)), s.Dynamic(func() s.Attr { return s.TextColor(ink()) }))
			ui.Text(it.label).AccessHidden(true).Style(component.TextStyle(theme.Text10), s.FontWeight(s.Semibold), s.NoWrap(true), s.Dynamic(func() s.Attr { return s.TextColor(ink()) }))
		})
		if it.off == nil {
			return
		}
		ui.Show(off, func() {
			tag := ui.Row().Style(s.Position(s.Absolute), s.Top(-theme.ToolNoteRise), s.Right(-theme.Space4), s.Height(theme.ToolNoteHeight),
				s.PaddingX(theme.Space4), s.Align(s.Center), s.Radius(theme.RadiusFull), s.BorderWidth(1),
				s.Dynamic(func() s.Attr { return s.BorderColor(look().Note.Edge) }))
			paint(tag, func() skin.Label { return look().Note }, func(p *ui.Painter, r ui.Rect, l skin.Label) { p.FillGradient(r, l.Face, r.H/2) })
			tag.Children(func() {
				ui.Text(it.off).Style(component.TextStyle(theme.Text10), s.NoWrap(true), s.Dynamic(func() s.Attr { return s.TextColor(look().Note.Text) }))
			})
		})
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

// The ways a game ends for the user, which index skin.Skin.Seals.
const (
	won = iota
	lost
	drawn
)

var sealText = [...]func() string{won: locales.SealWin, lost: locales.SealLoss, drawn: locales.SealDraw}

// resultCard shows over the final board, while open, the seal of how the game
// ended for the user (outcome: won, lost or drawn), the result with its
// reason, and what to do next. Escape, which is also Android's Back, goes back.
func resultCard(e Env, open *ui.Signal[bool], outcome func() int, result func() string, again, back func()) {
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
			// A square seal, leaning a little, with a thin frame inside.
			seal := ui.Row().Label(func() string { return sealText[outcome()]() }).Style(s.MinWidth(theme.ResultSeal), s.Height(theme.ResultSeal), s.PaddingX(theme.Space8), s.Align(s.Center), s.Justify(s.Center),
				s.Rotate(theme.ResultSealTilt))
			paint(seal, func() [2]s.Color { k := e.Skin.Get(); return [2]s.Color{k.Seals[outcome()], k.Seal} }, func(p *ui.Painter, r ui.Rect, c [2]s.Color) {
				p.Fill(r, c[0], theme.RadiusSm/2)
				p.Border(grow(r, -theme.ResultSealFrame), c[1].Alpha(0.6), 1, theme.RadiusSm/2)
			})
			seal.Children(func() {
				ui.Text(func() string { return sealText[outcome()]() }).Style(component.Font(theme.FamilyKai), s.FontSize(theme.ResultSealText), s.NoWrap(true),
					s.Dynamic(func() s.Attr { return s.TextColor(e.Skin.Get().Seal) }))
			})
			ui.Text(result).Style(component.TextStyle(theme.Text14), s.TextAlign(s.Center), s.Dynamic(func() s.Attr { return s.TextColor(o().Text) }))
			component.PrimaryButton(component.Normal, locales.PlayAgain, again).Style(s.Width(s.Fill), s.MarginTop(theme.Space8))
			component.Pressable(back).Label(locales.Back).Style(s.Height(theme.ToolHeight), s.PaddingX(theme.Space20), s.Justify(s.Center)).Children(func() {
				ui.Text(locales.Back).Style(component.Sink, component.TextStyle(theme.Text14), s.FontWeight(s.Semibold), s.Dynamic(func() s.Attr { return s.TextColor(o().Text) }))
			})
		})
	})
}
