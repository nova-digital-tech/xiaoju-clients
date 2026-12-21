package page

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// sandboxIcon is the draft's icon of 沙盘 among the board's tools.
var sandboxIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 14" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round"><circle cx="3" cy="10" r="1.7"/><path d="M5 9l3-3 2 1 3-5m-3 1 3-1 1 3"/></svg>`))

// sandbox makes the panel of the sandbox (P24) over a xiangqi game and
// returns the key 沙盘 that opens it, for the right end of the row under the
// board. The key has toSandbox open the core's sandbox on the position the
// game shows; both sides are moved there by the rules, with 撤回, 重置 and
// closing (product doc §8.3, §11.3). The game under it goes on; once it is
// over the panel closes, so that its result shows. Closing the panel, or
// leaving the page, discards the copy. While ready, when not nil, is false
// the key does nothing.
func sandbox(e Env, toSandbox func(), over, ready func() bool) (key func()) {
	open := ui.NewSignal(false)
	ui.Watch(open.Get, func(now, was bool) {
		if was && !now {
			e.Core.CloseSandbox()
		}
	})
	if over != nil {
		ui.Watch(over, func(now, _ bool) {
			if now {
				open.Set(false)
			}
		})
	}
	ui.OnCleanup(func() {
		if open.Peek() {
			e.Core.CloseSandbox()
		}
	})
	sandboxPanel(e, open)
	return func() {
		boardTool(e, sandboxIcon, locales.Sandbox, open.Get, func() {
			if ready == nil || ready() {
				toSandbox()
				open.Set(true)
			}
		})
	}
}

// toolLook is how a tool beside the board is drawn.
type toolLook struct {
	skin.Button
	ring bool
}

// boardTool is a tool beside the board (棋盘小工具, visual spec 3): a key with
// its icon above its label, or in a skin with ToolRing an ink circle around
// the icon with the label below. on is whether what it opens is open.
func boardTool(e Env, glyph *ui.SVG, label func() string, on func() bool, onClick func()) {
	look := func() toolLook {
		k := e.Skin.Get()
		if on() {
			return toolLook{k.ToolOn, k.ToolRing}
		}
		return toolLook{k.Tool, k.ToolRing}
	}
	ring := func() bool { return look().ring }
	component.Pressable(onClick).Label(label).Style(s.MinWidth(theme.ToolKey), s.MinHeight(theme.ToolKey), s.NoShrink(true)).Children(func() {
		face := ui.Column().Style(component.Sink, s.Size(s.Fill, s.Fill), s.PaddingX(theme.ToolTrayPadding), s.Align(s.Center), s.Justify(s.Center), s.Gap(theme.Space4))
		paint(face, look, func(p *ui.Painter, r ui.Rect, l toolLook) {
			if !l.ring {
				drawKey(p, r, l.Button)
			}
		})
		face.Children(func() {
			circle := ui.Row().Style(s.Align(s.Center), s.Justify(s.Center), s.Dynamic(func() s.Attr {
				if ring() {
					return s.Size(s.Px(theme.ToolRing), s.Px(theme.ToolRing))
				}
				return s.Size(s.Px(theme.ToolKeyIcon), s.Px(theme.ToolKeyIcon))
			}))
			paint(circle, look, func(p *ui.Painter, r ui.Rect, l toolLook) {
				if l.ring {
					p.FillGradient(r, l.Face, r.H/2)
					p.Border(r, l.Edge, theme.ToolRingLine, r.H/2)
				}
			})
			circle.Children(func() {
				ui.Icon(glyph).Style(s.Size(s.Px(theme.ToolKeyIcon), s.Px(theme.ToolKeyIcon)), s.Dynamic(func() s.Attr { return s.TextColor(look().Ink) }))
			})
			ui.Text(label).AccessHidden(true).Style(s.NoWrap(true), s.Dynamic(func() s.Attr {
				if ring() {
					// Below the circle, on the scene: in ink whether open or not.
					return s.Of(component.TextStyle(theme.Kai12), s.FontWeight(s.Bold), s.TextColor(e.Skin.Get().Tool.Ink))
				}
				return s.Of(component.TextStyle(theme.Text10), s.FontWeight(s.Semibold), s.TextColor(look().Ink))
			}))
		})
	})
}

// sandboxPanel is the sandbox over the page while open: its board, 撤回 and
// 重置. The close button, a press outside it and Escape, which is also
// Android's Back, close it.
func sandboxPanel(e Env, open *ui.Signal[bool]) {
	sb := func() board.Snapshot { return e.Sandbox.Get().Board }
	// 重置 also drops a piece picked up before the first trial move.
	noUndo := func() bool { return !e.Sandbox.Get().CanUndo }
	noReset := func() bool { sb := e.Sandbox.Get(); return !sb.CanUndo && sb.Board.Selected == board.NoSquare }
	fade := ui.Animate(&ui.Transition{Opacity: true, Pose: true, Animation: ui.Animation{Duration: 240 * time.Millisecond}})
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		shut := func() { open.Set(false) }
		backdrop.Style(s.Align(s.Center), s.Justify(s.Center), s.PaddingX(theme.Space8), s.Dynamic(func() s.Attr { return s.Background(e.Skin.Get().Overlay.Scrim) }), fade, s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)))
		panel.Label(locales.Sandbox).Style(s.Width(s.Fill), s.MaxWidth(theme.SandboxMax), s.Height(theme.SandboxHeight), s.Padding(0, theme.Space12, theme.Space16), s.Gap(theme.Space8),
			s.BorderWidth(1), s.Shadow(theme.ShadowDialog), fade, s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)),
			s.Dynamic(func() s.Attr {
				k := e.Skin.Get()
				return s.Of(s.Radius(k.Corner), s.Background(k.Overlay.Face), s.BorderColor(k.Overlay.Edge))
			}))
		ui.Row().Style(s.Height(theme.ToolKey), s.Align(s.Center), s.NoShrink(true)).Children(func() {
			text(locales.Sandbox, theme.Title18, theme.Ink).Style(s.Grow(1))
			component.Pressable(shut).Label(locales.Close).Style(s.Size(s.Px(theme.ToolHeight), s.Px(theme.ToolHeight)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Icon(closeIcon).Style(component.Sink, s.Size(s.Px(theme.ToolKeyIcon), s.Px(theme.ToolKeyIcon)), s.TextColor(theme.Ink))
			})
		})
		ui.Box().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Show(func() bool { return e.Sandbox.Get().Active }, func() {
				component.Board(sb, e.Skin.Get, func() bool { return e.Settings.Get().Coordinates }, e.Core.SandboxTap, e.Lifted, e.Landed, e.Refused)
			})
		})
		ui.Row().Style(s.Gap(theme.Space20), s.PaddingX(theme.Space20), s.NoShrink(true)).Children(func() {
			gameButton(e, secondary, component.Normal, locales.SandboxUndo, e.Core.SandboxUndo).Style(s.Grow(1), s.Basis(0)).Disabled(noUndo)
			gameButton(e, secondary, component.Normal, locales.SandboxReset, e.Core.SandboxReset).Style(s.Grow(1), s.Basis(0)).Disabled(noReset)
		})
	})
}
