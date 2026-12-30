package component

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// Confirm is what a ConfirmDialog says and does.
type Confirm struct {
	Title func() string
	Text  func() string // nil for a title alone

	// Cancel and Confirm are the labels of the two buttons. Without Cancel the dialog
	// has one button, cannot be dismissed, and stays open when it is pressed.
	Cancel, Confirm func() string
	// Danger gives the confirm button the look of what cannot be undone.
	Danger bool
	// Disabled keeps the confirm button from being pressed; nil for never.
	Disabled func() bool
	// Note is a small line above the buttons, such as a countdown; nil or ""
	// for none.
	Note func() string
	// Dismiss makes Escape and the system's Back only close the dialog,
	// without OnCancel: for a dialog whose cancel button does something of
	// its own.
	Dismiss bool

	// Look is the skin's, for a dialog over a game; nil for the app's own.
	Look func() skin.Overlay

	// Cancel comes first in the dialog, so it has the focus as it opens.

	// Each runs once, after the dialog closed itself. Escape, which is
	// also Android's Back, cancels. Either may be nil.
	OnCancel, OnConfirm func()
}

const dialogWidth = 300

var dialogLook = s.Of(
	s.Width(dialogWidth), s.Padding(theme.Space32, theme.Space20, theme.Space24+buttonEdge), s.Align(s.Center),
	s.Radius(theme.RadiusSm), s.Shadow(theme.ShadowDialog),
)

// ConfirmDialog asks a question over the window while open is true. A press
// outside it does nothing: the question needs an answer.
func ConfirmDialog(open *ui.Signal[bool], d Confirm) {
	look := d.Look
	if look == nil {
		look = AppOverlay
	}
	ink := func(c s.Color, of func(skin.Overlay) s.Color) s.Attr {
		return s.Dynamic(func() s.Attr {
			if o := look(); o.Own {
				return s.TextColor(of(o))
			}
			return s.TextColor(c)
		})
	}
	sub := ink(theme.InkMuted, func(o skin.Overlay) s.Color { return o.Sub })
	answer := func(then func()) func() {
		return func() {
			if !open.Peek() {
				return // answered already; the dialog is fading out
			}
			if d.Cancel == nil {
				if then != nil {
					then()
				}
				return
			}
			open.Set(false)
			if then != nil {
				then()
			}
		}
	}
	cancel, confirm := answer(d.OnCancel), answer(d.OnConfirm)
	escape := cancel
	if d.Cancel == nil {
		escape = func() {}
	} else if d.Dismiss {
		escape = answer(nil)
	}
	ui.DialogBase(open, func(_, panel ui.Element) {
		// The panel covers the window, so that no press is outside it.
		panel.Role(ui.RoleAlertDialog).Label(d.Title).OverlayShortcut(0, ui.KeyEscape, escape)
		if d.Dismiss {
			panel.OverlayShortcut(0, ui.KeyBack, escape)
		}
		panel.Style(s.Size(s.Fill, s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Dynamic(func() s.Attr {
			if o := look(); o.Own {
				return s.Background(o.Scrim)
			}
			return s.Background(theme.Scrim)
		}),
			ui.Animate(&ui.Transition{Opacity: true, Animation: ui.Animation{Duration: 240 * time.Millisecond}}),
			s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)))
		if d.Text != nil {
			panel.Description(d.Text)
		}
		own := func() bool { return look().Own }
		box := ui.Column().Style(dialogLook, s.Dynamic(func() s.Attr { return look().Spot.Attr(0.5, 0.5) }), s.Dynamic(func() s.Attr {
			if o := look(); o.Own {
				return s.Of(s.Background(o.Face), s.BorderWidth(theme.OverlayEdge), s.BorderColor(o.Edge), s.Radius(theme.RadiusMd))
			}
			return s.Of(s.Background(theme.Paper), s.BorderWidth(1), s.BorderColor(theme.LineCard))
		}))
		framed := func(draw func(*ui.Painter, ui.Rect)) func(*ui.Painter, ui.Rect) {
			return func(p *ui.Painter, r ui.Rect) {
				if !ui.Untrack(own) {
					draw(p, r)
				}
			}
		}
		box.Draw(framed(drawFrame)).Children(func() {
			ui.Text(d.Title).Style(TextStyle(theme.Title18), ink(theme.Ink, func(o skin.Overlay) s.Color { return o.Text }), s.LetterSpacing(1), s.TextAlign(s.Center))
			ui.Box().Style(s.Size(s.Px(104), s.Px(8)), s.Margin(theme.Space12, 0, 0)).Draw(framed(drawDivider))
			if d.Text != nil {
				ui.Text(d.Text).Style(TextStyle(theme.Text14), sub, s.TextAlign(s.Center), s.MarginTop(theme.Space16))
			}
			if d.Note != nil {
				ui.Show(func() bool { return d.Note() != "" }, func() {
					ui.Text(d.Note).Style(TextStyle(theme.Text12), sub, s.TextAlign(s.Center), s.MarginTop(theme.Space8))
				})
			}
			// Labels too long to stand side by side, as English ones may be, wrap
			// the buttons onto two lines. Cancel then fills its line, while beside
			// the other its share of the room left is next to nothing.
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.GapX(theme.Space12), s.GapY(theme.Space12+buttonEdge), s.MarginTop(theme.Space20)).Children(func() {
				if d.Cancel != nil {
					SkinButton(d.Look, Secondary, Normal, d.Cancel, cancel).Style(s.MinWidth(92), s.MaxWidth(s.Fill), s.Basis(s.Auto), s.Grow(1))
				}
				kind := Primary
				if d.Danger {
					kind = Danger
				}
				b := SkinButton(d.Look, kind, Normal, d.Confirm, confirm).Style(s.MaxWidth(s.Fill), s.Basis(s.Auto), s.Grow(10000))
				if d.Disabled != nil {
					b.Disabled(d.Disabled)
				}
			})
		})
	})
}

// drawFrame draws the thin line inside the dialog's edge and the fret (回纹)
// in its four corners, as the visual draft does.
func drawFrame(p *ui.Painter, r ui.Rect) {
	p.Border(ui.Rect{X: r.X + 8, Y: r.Y + 8, W: r.W - 16, H: r.H - 16}, theme.Gold.Alpha(0.5), 1, theme.RadiusSm/2)
	const in = 13
	for _, c := range [4][4]float32{
		{r.X + in, r.Y + in, 1, 1}, {r.X + r.W - in, r.Y + in, -1, 1},
		{r.X + in, r.Y + r.H - in, 1, -1}, {r.X + r.W - in, r.Y + r.H - in, -1, -1},
	} {
		x, y, dx, dy := c[0], c[1], c[2], c[3]
		p.StrokePolyline([][2]float32{{x, y + dy*14}, {x, y}, {x + dx*14, y}}, 1, theme.Gold)
		p.StrokePolyline([][2]float32{{x + dx*4, y + dy*10}, {x + dx*4, y + dy*4}, {x + dx*10, y + dy*4}, {x + dx*10, y + dy*8}}, 1, theme.Gold)
	}
}

// drawDivider draws the line below the title, a diamond in its middle.
func drawDivider(p *ui.Painter, r ui.Rect) {
	x, y := r.X+r.W/2, r.Y+r.H/2
	p.Line(r.X, y, x-14, y, 1, theme.Gold.Alpha(0.5))
	p.Line(x+14, y, r.X+r.W, y, 1, theme.Gold.Alpha(0.5))
	p.StrokePolyline([][2]float32{{x, y - 4}, {x + 4, y}, {x, y + 4}, {x - 4, y}, {x, y - 4}}, 1, theme.Gold)
}
