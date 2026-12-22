package theme

// The sizes of the board and the pieces, from the visual draft
// (materials/design/ui/v1.0.html in the workspace), where the lines are
// BoardPitch apart. A board is drawn at the scale that fits and everything on it
// scales along. The Design System has no tokens for them, so they are kept here
// and not in tokens.json, which is replaced by its copy.
const (
	BoardPitch = 35

	// From the outermost lines to the edges of the board.
	BoardSides  = 0.6 * BoardPitch
	BoardTop    = 0.63 * BoardPitch
	BoardBottom = 0.675 * BoardPitch

	BoardThickness   = 16 // seen below the board
	BoardShadowDrop  = 4
	BoardShadowBlur  = 8
	BoardRadius      = 5
	BoardEdge        = 1.2
	BoardSideRadius  = 4
	BoardHighlight   = 1.3
	BoardFrameInset  = 8 // the thin frame inside the edge
	BoardFrame       = 1
	BoardFrame2Inset = 10.5
	BoardFrame2      = 0.5
	BoardCorner      = 22 // how far the metal corners reach
	BoardCornerWidth = 6
	BoardCornerEdge  = 0.8

	BoardOutlineGap = 4 // between the outermost lines and the line around them
	BoardOutline    = 1.4
	BoardLineWidth  = 1
	BoardStartGap   = 3 // the angles where cannons and pawns start
	BoardStartEnd   = 10
	BoardStartWidth = 0.9

	BoardRiverText    = 19
	BoardRiverSpacing = 4
	BoardNumberText   = 9.5

	PieceRadius    = 15.2
	PieceFace      = 0.86 // of the radius, inside the rim
	PieceText      = 1.1  // of the radius
	PieceThickness = 0.23 // of the radius: the side below the face
	PieceSideEdge  = 0.07 // of the radius: the dark foot of the side
	PieceThinSide  = 0.1  // of the radius: the side of a piece of one colour, without a foot
	PieceRimEdge   = 0.6
	PieceFaceEdge  = 0.7
	PieceBevel     = 0.8 // the shade and the light that sink the face
	PieceTextLight = 0.7 // below the character
	PieceDot       = 0.2 // of the radius, in the middle of a dark piece without a rim
	PieceLift      = 4   // when selected or moving

	MarkFromRadius    = 5 // where the last move started
	MarkFromWidth     = 1.4
	MarkLastReach     = 18 // the corners around where it ended
	MarkLastLength    = 5
	MarkLastWidth     = 2
	MarkSelectRadius  = 17.5
	MarkSelectWidth   = 2.4
	MarkTargetRadius  = 5.2
	MarkTargetEdge    = 1.4
	MarkCaptureRadius = 18
	MarkCaptureWidth  = 1.8
	MarkCaptureDash   = 4
	MarkCaptureGap    = 2
	MarkCheckRadius   = 18.5
	MarkCheckWidth    = 2.4
	MarkCheck2Radius  = 21.5
	MarkCheck2Width   = 1
	MarkCheck2Dash    = 3 // and the gaps

	// The red light inside the board's edge in the user's last seconds.
	// The seconds on the river while the glow shows: CountSize of a pitch
	// large, the digits about 0.7 of it high, dimming to CountDim.
	CountSize = 0.97
	CountDim  = 0.4

	GlowBlur   = 26
	GlowSpread = 4

	PieceShake = 4 // how far aside the piece picked goes when told to go where it cannot

	// The piece selected: held up, a little larger, over a shadow that stays
	// on the board.
	PieceHold        = 8
	PieceHoldScale   = 1.06
	PieceHoldShadowX = 4
	PieceHoldShadowY = 9
	// its ring lies on the edge of the face, clear of the side and the shadow
	MarkHeldWidth = 2.2
	// The thin piece of one colour is held lower, at its own size.
	PieceThinHold        = 4
	PieceThinHoldShadowX = 3.2
	PieceThinHoldShadowY = 5.6

	// The text of a move refused for the king, on the river.
	RefusalWidth   = 132
	RefusalHeight  = 36
	RefusalOpacity = 0.65 // of the toast's ground, itself 0.92: 0.6 in all

	// The seals pressed on the board (將軍, 絕殺): how high, and where their
	// middles are in columns and rows of the view, which a turned board keeps.
	StampCheckHeight = 3 * BoardPitch
	StampCheckCol    = 7
	StampCheckRow    = 1.5
	StampMateHeight  = 3.4 * BoardPitch
	StampMateCol     = 6.9
	StampMateRow     = 7.2

	// 让 on a piece marked as given in a handicap: a veil over the piece and
	// a badge at its upper right.
	HandicapVeil      = 0.6 // the veil's opacity
	HandicapBadgeAt   = 0.8 // of the piece's radius, right and up from its middle
	HandicapBadge     = 8   // the badge's radius
	HandicapBadgeEdge = 1.2
	HandicapBadgeText = 10
	HandicapHalfPitch = 34 // the half board of the settings, at the designed width
)

// PieceRing is a ring on a piece. Radius is a fraction of its face's; a ring
// with a Dash is dotted.
type PieceRing struct{ Radius, Width, Dash, Gap, Opacity float32 }

var (
	PieceRings     = []PieceRing{{0.92, 0.5, 0, 0, 0.6}, {0.84, 1.3, 0.5, 1.2, 0.45}, {0.76, 0.5, 0, 0, 0.6}}
	PieceDarkRings = []PieceRing{{0.93, 1.28, 0, 0, 0.85}, {0.83, 1.6, 0.64, 1.28, 0.7}, {0.73, 0.96, 0, 0, 0.8}}
	PieceFlatRings = []PieceRing{{0.8, 0.9, 0, 0, 1}} // of a piece without a rim, dark or not
)
