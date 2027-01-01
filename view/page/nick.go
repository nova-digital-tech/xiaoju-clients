package page

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// nickRest is how long the mouse rests on a cut name before the whole of it
// shows (visual spec 3.6.2). A finger takes the system's long press.
const nickRest = 400 * time.Millisecond

// nick is a player's name on a plate, on one line, which the plate's width
// may cut: MyGo ends it in "…" by the font's own measure, and tells (cut).
type nick struct {
	e    Env
	text ui.Element
	name func() string
	cut  func() bool
}

func nickname(e Env, name func() string, look ...s.Attr) nick {
	text := ui.Text(name).Style(s.SingleLine(true), s.Of(look...))
	return nick{e, text, name, text.Truncated().Get}
}

// tip has who, the avatar and the name together, show the cut name whole by
// it, in the look of the player's card: as the mouse has rested on who, or as
// a finger long-presses it, which then clicks nothing. A name that is not cut
// has no tip, and a long press there is the click it was. The tip goes as the
// pointer leaves, as a finger lifts, on a press, and with the plate. click
// may be nil.
//
// The name itself hears nothing: in MyGo beta.20 a text that hears the
// pointer, or has a Tooltip, takes a finger's tap from the key it is in.
func (n nick) tip(who ui.Element, click func()) {
	c := ui.Current()
	shown := ui.NewSignal(false)
	var rest func() // cancels the wait for the mouse to have rested
	hide := func() {
		if rest != nil {
			rest()
			rest = nil
		}
		shown.Set(false)
	}
	who.OnHover(func(in bool) {
		hide()
		if in && ui.Untrack(n.cut) {
			rest = c.After(nickRest, func() {
				rest = nil
				shown.Set(true)
			})
		}
	})
	who.OnPress(func(down bool) {
		if down {
			hide()
		}
	})
	who.OnLongPress(func() {
		switch {
		case ui.Untrack(n.cut):
			shown.Set(true)
		case click != nil:
			click()
		}
	})
	// A screen tells of the finger itself; where one does not, the next press
	// anywhere ends the tip.
	who.OnTouch(func(t ui.Touch) {
		if t.Phase == ui.TouchEnded || t.Phase == ui.TouchCanceled {
			hide()
		}
	})
	ui.OnCleanup(hide)
	ui.Show(func() bool { return shown.Get() && n.cut() }, func() {
		ui.AttachTo(n.text, ui.Placement{Side: ui.SideTop, Offset: 6, EdgeMargin: theme.Space8}, func(panel ui.Element) {
			panel.Role(ui.RoleTooltip).IgnoreInput(true).OnPressOutside(hide).Style(s.Padding(theme.Space8, 13), s.Radius(theme.RadiusMd), s.BorderWidth(1), s.Dynamic(func() s.Attr {
				k := n.e.Skin.Get().PlayerCard
				return s.Of(s.Background(k.Bg), s.BorderColor(k.Edge), s.Shadow(s.BoxShadow{Y: 3, Blur: 10, Color: theme.NickHintShadow}))
			}))
			ui.Text(n.name).Style(component.TextStyle(theme.Text14), s.NoWrap(true), s.Dynamic(func() s.Attr { return s.TextColor(n.e.Skin.Get().PlayerCard.Text) }))
		})
	})
}
