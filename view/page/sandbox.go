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
// leaving the page, discards the copy.
func sandbox(e Env, toSandbox func(), over func() bool) (key func()) {
	open := ui.NewSignal(false)
	ui.Watch(open.Get, func(now, was bool) {
		if was && !now {
			e.Core.CloseSandbox()
		}
	})
	ui.Watch(over, func(now, _ bool) {
		if now {
			open.Set(false)
		}
	})
	ui.OnCleanup(func() {
		if open.Peek() {
			e.Core.CloseSandbox()
		}
	})
	sandboxPanel(e, open)
	return func() {
		toolKey(func() skin.ToolMenu { return e.Skin.Get().Menu }, menuItem{icon: sandboxIcon, label: locales.Sandbox}, func() {
			toSandbox()
			open.Set(true)
		})
	}
}

// sandboxPanel is the sandbox over the page while open: its board, 撤回 and
// 重置. The close button, a press outside it and Escape, which is also
// Android's Back, close it.
func sandboxPanel(e Env, open *ui.Signal[bool]) {
	sb := func() board.Snapshot { return e.Sandbox.Get().Board }
	fresh := func() bool { return !e.Sandbox.Get().CanUndo }
	fade := ui.Animate(&ui.Transition{Opacity: true, Pose: true, Animation: ui.Animation{Duration: 240 * time.Millisecond}})
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		shut := func() { open.Set(false) }
		backdrop.Style(s.Align(s.Center), s.Justify(s.Center), s.PaddingX(theme.Space8), s.Background(theme.Scrim), fade, s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)))
		panel.Label(locales.Sandbox).Style(s.Width(s.Fill), s.Height(theme.SandboxHeight), s.Padding(0, theme.Space12, theme.Space16), s.Gap(theme.Space8),
			s.Radius(theme.RadiusMd), s.Background(theme.Paper), s.Shadow(theme.ShadowDialog), fade, s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)))
		ui.Row().Style(s.Height(theme.ToolKey), s.Align(s.Center), s.NoShrink(true)).Children(func() {
			text(locales.Sandbox, theme.Title18, theme.Ink).Style(s.Grow(1))
			component.Pressable(shut).Label(locales.Close).Style(s.Size(s.Px(theme.ToolHeight), s.Px(theme.ToolHeight)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Icon(closeIcon).Style(component.Sink, s.Size(s.Px(theme.ToolKeyIcon), s.Px(theme.ToolKeyIcon)), s.TextColor(theme.Ink))
			})
		})
		ui.Box().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Show(func() bool { return e.Sandbox.Get().Active }, func() {
				component.Board(sb, e.Skin.Get, func() bool { return e.Settings.Get().Coordinates }, e.Core.SandboxTap, e.Lifted, e.Landed)
			})
		})
		ui.Row().Style(s.Gap(theme.Space20), s.PaddingX(theme.Space20), s.NoShrink(true)).Children(func() {
			component.SecondaryButton(component.Normal, locales.SandboxUndo, e.Core.SandboxUndo).Style(s.Grow(1), s.Basis(0)).Disabled(fresh)
			component.SecondaryButton(component.Normal, locales.SandboxReset, e.Core.SandboxReset).Style(s.Grow(1), s.Basis(0)).Disabled(fresh)
		})
	})
}
