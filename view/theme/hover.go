package theme

import (
	"time"

	"github.com/egoist/mygo/style"
)

// The mouse's feedback off the game pages (visual spec 3.6.1, as the visual
// draft's desktopFeedback has it). Its colours are the tokens hover-*.
const (
	HoverIn    = 120 * time.Millisecond // the mouse comes onto something
	HoverOut   = 150 * time.Millisecond // and leaves it
	HoverPress = 70 * time.Millisecond

	// A list row: ink across it, none at its ends.
	HoverRowSide    = 0.06 // at 27% and 73% of its width
	HoverRowPeak    = 0.07 // in its middle
	HoverRowPress   = 0.09 // more ink while pressed
	HoverArrowShift = 2    // the arrow at its end moves right

	// An avatar: a warm light around it, the face lighter, smaller while pressed.
	HoverAvatarReach = 8 // the light, beyond the avatar's edge
	HoverAvatarLight = 0.055
	HoverAvatarPress = 0.96

	HoverCardEdge = 1.5
	HoverIconDisc = 36 // the round base under an icon, at most
	HoverOption   = 5  // the corners of the wash under an option

	// How much lighter a button's face is under the mouse, and while pressed.
	LitPrimary   = 1.09
	LitSecondary = 0.96
	LitDanger    = 0.92
	LitPressed   = 0.94
)

// HoverCardLift is the shadow a card gains under the mouse.
var HoverCardLift = style.BoxShadow{Y: 2, Blur: 2, Color: HoverCardShadow}

// Lit is c with its light multiplied by k, as CSS's brightness() does.
func Lit(c style.Color, k float32) style.Color {
	of := func(v uint8) uint8 { return uint8(min(float32(v)*k+0.5, 255)) }
	c.R, c.G, c.B = of(c.R), of(c.G), of(c.B)
	return c
}
