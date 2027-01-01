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
	Tight                    // 44 high, no letter spacing: several in a side panel
)

// buttonEdge is the height of the solid edge below a button. It lies outside
// the button's own height.
const buttonEdge = 3

// buttonLook is what differs between the kinds of button.
type buttonLook struct {
	face s.Attr
	// inner says the face has the light frame inside, while enabled.
	inner bool
	// skin, when not nil, gives the look of a skin's own panels, if it has one.
	skin func() (skin.Button, bool)
	// lit, when not 0, is how much lighter the face, whose ground is ground, is
	// under the mouse: a button off the game pages (visual spec 3.6.1).
	ground s.Color
	lit    float32
	// keys, when not nil, makes it a button of a game's page (visual spec
	// 3.6.2); risk says it ends or destroys.
	keys func() skin.Keys
	risk bool
}

// ButtonKind says which of the three buttons SkinButton makes.
type ButtonKind int

const (
	Primary ButtonKind = iota
	Secondary
	Danger
)

var (
	primaryLook = buttonLook{inner: true, ground: theme.Ink, lit: theme.LitPrimary, face: s.Of(
		s.Background(theme.Ink), s.TextColor(theme.BtnText), edge(theme.BtnEdge),
		s.Disabled(s.Background(theme.BtnDisabled), edge(theme.BtnDisabledEdge)),
	)}
	dangerLook = buttonLook{inner: true, ground: theme.Danger, lit: theme.LitDanger, face: s.Of(
		s.Background(theme.Danger), s.TextColor(theme.BtnText), edge(theme.BtnDangerEdge),
		s.Disabled(s.Background(theme.BtnDangerDisabled), edge(theme.BtnDangerDisabledEdge)),
	)}
	secondaryLook = buttonLook{ground: theme.Paper, lit: theme.LitSecondary, face: s.Of(
		s.Background(theme.Paper), s.TextColor(theme.Ink), edge(theme.BtnSecondaryEdge),
		s.BorderWidth(1), s.BorderColor(theme.BtnSecondaryBorder),
		s.Disabled(s.TextColor(theme.BtnSecondaryDisabledText), edge(theme.BtnSecondaryDisabledEdge),
			s.BorderColor(theme.BtnSecondaryDisabledBorder)),
	)}
)

var looks = [...]buttonLook{Primary: primaryLook, Secondary: secondaryLook, Danger: dangerLook}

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

// SecondaryButton is the button of any other action.
func SecondaryButton[T ui.StringValue](size ButtonSize, label T, onClick func()) ui.Element {
	return button(secondaryLook, size, label, onClick)
}

// SkinButton is a button on a game's page or panel: of the kind's own look,
// or of what look, which reads signals, gives for it. A nil look makes a
// button of the app's own pages, with their mouse feedback.
func SkinButton[T ui.StringValue](look func() skin.Overlay, kind ButtonKind, size ButtonSize, label T, onClick func()) ui.Element {
	if look == nil {
		return button(looks[kind], size, label, onClick)
	}
	base := looks[kind]
	base.lit = 0 // a game's page has its own mouse feedback
	base.keys, base.risk = func() skin.Keys { return look().Keys }, kind == Danger
	base.skin = func() (skin.Button, bool) {
		o := look()
		return [...]skin.Button{Primary: o.Primary, Secondary: o.Secondary, Danger: o.Danger}[kind], o.Own
	}
	return button(base, size, label, onClick).Style(s.Dynamic(func() s.Attr {
		if z := look().Spot.Zoom; z > 0 && z < 1 { // shown smaller, it takes a press as before
			return s.HitSlop(theme.ResearchKey * (1/z - 1) / 2)
		}
		return s.HitSlop(0)
	}))
}

func button[T ui.StringValue](look buttonLook, size ButtonSize, label T, onClick func()) ui.Element {
	height, text, spacing := float32(44), theme.Text16, float32(2)
	if size == Small {
		height, text, spacing = 36, theme.Text14, 1
	}
	if size == Step {
		height, text, spacing = 40, theme.Text14, 0
	}
	pad := float32(theme.Space12)
	if size == Tight {
		spacing, pad = 0, theme.Space4
	}
	key := Pressable(onClick)
	return key.Style(s.Height(height)).Children(func() {
		sink := Dip()
		face := ui.Row().Style(look.face, sink, s.Grow(1), s.Height(s.Fill), s.PaddingX(pad),
			s.Align(s.Center), s.Justify(s.Center), s.Radius(theme.RadiusSm))
		if look.lit != 0 {
			face.Style(FaceLit(look.ground, look.lit))
		}
		own := false
		if look.skin != nil {
			face.Style(s.Dynamic(func() s.Attr {
				b, ok := look.skin()
				if own = ok; !ok {
					return s.Of()
				}
				flat := s.Of(s.Background(b.Face.From), s.TextColor(b.Ink), s.BorderWidth(1), s.BorderColor(b.Edge), s.Radius(b.Radius), s.Shadow(s.BoxShadow{}))
				return s.Of(flat, s.Disabled(flat, s.Opacity(theme.ResultKeyOff)))
			}))
		}
		if look.inner {
			face.Draw(func(p *ui.Painter, r ui.Rect) {
				if !p.Disabled() && !own {
					const in = 3.5
					p.Border(ui.Rect{X: r.X + in, Y: r.Y + in, W: r.W - 2*in, H: r.H - 2*in}, theme.BtnInnerLine, 1, theme.RadiusSm/2)
				}
			})
		}
		face.Children(func() {
			if look.keys != nil {
				round := s.Dynamic(func() s.Attr {
					if b, ok := look.skin(); ok && b.Radius != 0 {
						return s.Radius(b.Radius)
					}
					return s.Radius(theme.RadiusSm)
				})
				if look.risk {
					RiskLit(look.keys, round)
				} else {
					KeyLit(round)
				}
			}
			ui.Text(label).Style(TextStyle(text), s.FontWeight(s.Semibold), s.LetterSpacing(spacing), s.SingleLine(true))
		})
		if look.risk {
			face.Style(RiskOff, s.Dynamic(func() s.Attr {
				if _, own := look.skin(); own {
					return s.Of() // flat, as the skin's other keys
				}
				return edge(look.keys().RiskEdge)
			}))
		}
	})
}

// PrimaryPlate has the look of a PrimaryButton and takes no press: it says what
// is about to happen by itself, as a countdown.
func PrimaryPlate[T ui.StringValue](label T) ui.Element {
	return ui.Row().Style(primaryLook.face, s.Height(44), s.PaddingX(theme.Space12), s.Align(s.Center), s.Justify(s.Center), s.Radius(theme.RadiusSm)).
		Draw(func(p *ui.Painter, r ui.Rect) {
			const in = 3.5
			p.Border(ui.Rect{X: r.X + in, Y: r.Y + in, W: r.W - 2*in, H: r.H - 2*in}, theme.BtnInnerLine, 1, theme.RadiusSm/2)
		}).Children(func() {
		ui.Text(label).Style(TextStyle(theme.Text16), s.FontWeight(s.Semibold), s.LetterSpacing(2), s.SingleLine(true))
	})
}

// UnreadyButton is a room's main button while the room cannot start: off, and
// lighter than a button that is only disabled (btn-unready).
func UnreadyButton[T ui.StringValue](label T) ui.Element {
	return Pressable(func() {}).Disabled(true).Style(s.Height(44)).Children(func() {
		ui.Row().Style(s.Grow(1), s.Height(s.Fill), s.PaddingX(theme.Space12), s.Align(s.Center), s.Justify(s.Center), s.Radius(theme.RadiusSm),
			s.Background(theme.BtnUnready), s.BorderWidth(1), s.BorderColor(theme.BtnSecondaryDisabledBorder)).Children(func() {
			ui.Text(label).Style(TextStyle(theme.Text16), s.FontWeight(s.Semibold), s.LetterSpacing(2), s.SingleLine(true), s.TextColor(theme.BtnUnreadyText))
		})
	})
}

// Pressable is a button without a look, under the mouse's hand. It stays in place while what is inside
// it sinks, so that a press at its very edge still ends on it.
func Pressable(onClick func()) ui.Element {
	return ui.ButtonBase().Group().DimDisabled(false).OnClick(onClick).OnKey(onePress).Style(Hand)
}

// onePress takes the repeats of Enter held down: that is still one press.
func onePress(k ui.KeyEvent) bool { return k.Key == ui.KeyEnter && k.Repeat }
