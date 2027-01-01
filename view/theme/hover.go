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

	// The mouse on a board (visual spec 3.6.2). A piece that can be picked
	// rises, its shadow lower and darker; a point the picked piece can go to
	// grows over a jade bed; a piece it can take has its corners closer, darker
	// and thicker. Lengths are in the board's unit.
	HoverPieceTime     = 95 * time.Millisecond
	HoverPieceUp       = 1.25
	HoverShadowDown    = 1
	HoverShadowOpacity = 0.6
	HoverTargetGrow    = 1.3
	HoverBed           = 8
	HoverBedOpacity    = 0.26
	HoverCaptureShrink = 0.96
	HoverCaptureDark   = 0.8
	HoverCaptureWidth  = 2.7
	HoverPlace         = 0.36 // of the pitch: the ring on a point that takes the editor's piece
	HoverStillLight    = 0.07 // with less motion asked for: lighter in place of moving

	// The keys of a game's pages (visual spec 3.6.2).
	GameHoverTime  = 100 * time.Millisecond
	GameKeyLight   = 0.13 // lighter under the mouse
	GameKeyDark    = 0.1  // darker while pressed
	GameKeyOff     = 0.42 // a key that ends or destroys, disabled
	GameIconRadius = 8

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
