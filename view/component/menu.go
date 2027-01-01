package component

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// Menu opens in place below anchor, the element that was tapped, while open is
// true, and holds what body makes, most often ListRows. Where there is no room
// below, it opens above. A press outside it and Escape, which is also
// Android's Back, close it; the press reaches nothing under the menu. A row
// that is chosen closes the menu itself, by setting open.
func Menu(anchor ui.Element, open *ui.Signal[bool], title func() string, body func()) {
	menu(anchor, open, title, ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: theme.Space4, EdgeMargin: theme.Space20}, s.MinWidth(theme.MenuMinWidth), body)
}

// EndMenu is a Menu as wide as width, for an anchor at the window's right.
func EndMenu(anchor ui.Element, open *ui.Signal[bool], title func() string, width float32, body func()) {
	menu(anchor, open, title, ui.Placement{Side: ui.SideBottom, Align: s.End, EdgeMargin: theme.SavedMenuEdge}, s.Width(width), body)
}

func menu(anchor ui.Element, open *ui.Signal[bool], title func() string, at ui.Placement, width s.Attr, body func()) {
	dropdown(anchor, open, title, at, s.Background(theme.Scrim), s.Of(width, s.PaddingX(theme.Space16), s.Radius(theme.RadiusMd), s.Background(theme.Paper),
		s.BorderWidth(theme.MenuBorder), s.BorderColor(theme.LineCard), s.Shadow(theme.ShadowDialog)), body)
}

// Dropdown is a Menu with a look of its own and nothing dimmed around it: the
// list a field opens under itself. It closes as a Menu does.
func Dropdown(anchor ui.Element, open *ui.Signal[bool], title func() string, at ui.Placement, look s.Attr, body func()) {
	dropdown(anchor, open, title, at, s.Of(), look, body)
}

func dropdown(anchor ui.Element, open *ui.Signal[bool], title func() string, at ui.Placement, scrim, look s.Attr, body func()) {
	fade := ui.Animate(&ui.Transition{Opacity: true, Pose: true, Animation: ui.Animation{Duration: 160 * time.Millisecond}})
	// A popover alone lets the press outside it through to the page. The dialog
	// is the scrim that takes it; its own panel stays empty, and what shows is
	// attached to the anchor, above the scrim.
	ui.DialogBase(open, func(backdrop, dialog ui.Element) {
		backdrop.Style(scrim, fade, s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)))
		// A press on the anchor does not count as outside what is attached to it.
		backdrop.OnPointer(func(ev ui.PointerEvent) {
			if ev.Kind == ui.PointerPress {
				open.Set(false)
			}
		})
		dialog.Label(title)
		ui.AttachTo(anchor, at, func(panel ui.Element) {
			panel.Role(ui.RoleGroup).Label(title).Style(look, fade, s.Enter(s.Opacity(0), s.Y(-theme.MenuRise)), s.Exit(s.Opacity(0)))
			body()
		})
	})
}
