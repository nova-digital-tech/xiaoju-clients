// Package component holds the parts the pages are built from (visual spec,
// chapter 三). A component takes values and callbacks and knows nothing of the
// core; its size and colours are those of the spec.
package component

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// ButtonSize is the size of a button.
type ButtonSize int

const (
	Normal ButtonSize = iota // 44 high
	Small                    // 36 high: copy, get a code, invite
	Step                     // 40 high, no letter spacing: the step keys of a replay
)

// buttonEdge is the height of the solid edge below a button. It lies outside
// the button's own height.
const buttonEdge = 3

// buttonLook is what differs between the kinds of button.
type buttonLook struct {
	face s.Attr
	// inner says the face has the light frame inside, while enabled.
	inner bool
}

var (
	primaryLook = buttonLook{inner: true, face: s.Of(
		s.Background(theme.Ink), s.TextColor(theme.BtnText), edge(theme.BtnEdge),
		s.Disabled(s.Background(theme.BtnDisabled), edge(theme.BtnDisabledEdge)),
	)}
	dangerLook = buttonLook{inner: true, face: s.Of(
		s.Background(theme.Danger), s.TextColor(theme.BtnText), edge(theme.BtnDangerEdge),
		s.Disabled(s.Background(theme.BtnDangerDisabled), edge(theme.BtnDangerDisabledEdge)),
	)}
	secondaryLook = buttonLook{face: s.Of(
		s.Background(theme.Paper), s.TextColor(theme.Ink), edge(theme.BtnSecondaryEdge),
		s.BorderWidth(1), s.BorderColor(theme.BtnSecondaryBorder),
		s.Disabled(s.TextColor(theme.BtnSecondaryDisabledText), edge(theme.BtnSecondaryDisabledEdge),
			s.BorderColor(theme.BtnSecondaryDisabledBorder)),
	)}
)

func edge(c s.Color) s.Attr { return s.Shadow(s.BoxShadow{Y: buttonEdge, Color: c}) }

// Sink moves what is inside a Pressable down while it is pressed.
var Sink = s.Of(
	s.GroupPressed(s.Y(2)),
	ui.Animate(&ui.Transition{Pose: true, Animation: ui.Animation{Duration: 100 * time.Millisecond}}),
)

// PrimaryButton is the button of a page's main action. Disabled, Style (its
// width) and the like are set on the element it returns.
func PrimaryButton[T ui.StringValue](size ButtonSize, label T, onClick func()) ui.Element {
	return button(primaryLook, size, label, onClick)
}

// DangerButton is the button of an action that ends or removes something.
func DangerButton[T ui.StringValue](size ButtonSize, label T, onClick func()) ui.Element {
	return button(dangerLook, size, label, onClick)
}

// SecondaryButton is the button of any other action.
func SecondaryButton[T ui.StringValue](size ButtonSize, label T, onClick func()) ui.Element {
	return button(secondaryLook, size, label, onClick)
}

// SkinButton is a flat button in a skin's own look, which look gives: its
// face, its edge and its ink. One that cannot be used is fainter.
func SkinButton[T ui.StringValue](look func() skin.Button, size ButtonSize, label T, onClick func()) ui.Element {
	height, text, _ := size.metrics()
	// The face, not the button, fades: a state style on the button itself
	// does not take.
	return Pressable(onClick).Style(s.Height(height)).Children(func() {
		face := ui.Row().Style(Sink, s.Grow(1), s.Height(s.Fill), s.PaddingX(theme.Space12), s.Align(s.Center), s.Justify(s.Center), s.Disabled(s.Opacity(theme.SkinButtonOff)))
		var now skin.Button
		face.Draw(func(p *ui.Painter, r ui.Rect) {
			p.FillGradient(r, now.Face, now.Radius)
			p.Border(r, now.Edge, 1, now.Radius)
		})
		ui.Effect(func() {
			now = look()
			face.Repaint()
		})
		face.Children(func() {
			ui.Text(label).Style(TextStyle(text), s.FontWeight(s.Semibold), s.SingleLine(true), s.Dynamic(func() s.Attr { return s.TextColor(look().Ink) }))
		})
	})
}

// metrics are a size's height, text and letter spacing.
func (size ButtonSize) metrics() (height float32, text theme.TextStyle, spacing float32) {
	switch size {
	case Small:
		return 36, theme.Text14, 1
	case Step:
		return 40, theme.Text14, 0
	}
	return 44, theme.Text16, 2
}

func button[T ui.StringValue](look buttonLook, size ButtonSize, label T, onClick func()) ui.Element {
	height, text, spacing := size.metrics()
	return Pressable(onClick).Style(s.Height(height)).Children(func() {
		face := ui.Row().Style(look.face, Sink, s.Grow(1), s.Height(s.Fill), s.PaddingX(theme.Space12),
			s.Align(s.Center), s.Justify(s.Center), s.Radius(theme.RadiusSm))
		if look.inner {
			face.Draw(func(p *ui.Painter, r ui.Rect) {
				if !p.Disabled() {
					const in = 3.5
					p.Border(ui.Rect{X: r.X + in, Y: r.Y + in, W: r.W - 2*in, H: r.H - 2*in}, theme.BtnInnerLine, 1, theme.RadiusSm/2)
				}
			})
		}
		face.Children(func() {
			ui.Text(label).Style(TextStyle(text), s.FontWeight(s.Semibold), s.LetterSpacing(spacing), s.SingleLine(true))
		})
	})
}

// Pressable is a button without a look. It stays in place while what is inside
// it sinks, so that a press at its very edge still ends on it.
func Pressable(onClick func()) ui.Element {
	return ui.ButtonBase().Group().DimDisabled(false).OnClick(onClick).OnKey(onePress)
}

// onePress takes the repeats of Enter held down: that is still one press.
func onePress(k ui.KeyEvent) bool { return k.Key == ui.KeyEnter && k.Repeat }
