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

	// The porcelain board of 海棠春晓, drawn 36 apart in the draft: its edges
	// from the outermost lines, with the files' numbers inside the lower one,
	// and what is seen below it.
	PorcelainSides   = 28 * BoardPitch / 36.0
	PorcelainBottom  = 41 * BoardPitch / 36.0
	PorcelainBase    = 4 * BoardPitch / 36.0
	PorcelainNumbers = 23.5 * BoardPitch / 36.0
	PorcelainRadius  = 16.5
	// Inwards from its edge: the gold line, the crimson band, the second gold
	// line, the face; and the thin frame on the face.
	PorcelainGold      = 2
	PorcelainBand      = 4.1
	PorcelainFace      = 5.7
	PorcelainFrame     = 8.4
	PorcelainFrameLine = 0.7
	PorcelainBlossom   = 0.68 // the blossom on the river, of a pitch
	PorcelainRiverText = 0.46 * BoardPitch

	BoardOutlineGap = 4 // between the outermost lines and the line around them
	BoardOutline    = 1.4
	BoardLineWidth  = 1
	BoardStartGap   = 3 // the angles where cannons and pawns start
	BoardStartEnd   = 10
	BoardStartWidth = 0.9

	BoardRiverText    = 19
	BoardRiverSpacing = 4
	BoardNumberText   = 9.5

	// A piece off the board is PieceRadius. On a board its face is PieceShare
	// of the pitch across, whatever the skin, and its character follows only
	// PieceLetterFollow of the change (piece and selection 组合一, 2026-12-30).
	PieceRadius       = 15.2
	PieceShare        = 0.82
	PieceLetterFollow = 0.44
	// A porcelain piece is drawn 36 apart in the draft, 15.7 there.
	PorcelainPitch       = 36
	PorcelainPieceRadius = 15.7
	// BoardGrow is how much larger than its layout a main board is, where
	// there is room: once, by the layout.
	BoardGrow      = 1.03
	PieceFace      = 0.86       // of the radius, inside the rim
	PieceText      = 1.1        // of the radius
	PieceThickness = 0.23       // of the radius: the side below the face
	PieceSideEdge  = 0.07       // of the radius: the dark foot of the side
	PorcelainSide  = 2.6 / 17.5 // of the radius: the side of a porcelain piece, without a foot
	PorcelainText  = 1.2        // of the radius
	PorcelainEdge  = 0.7        // the line around its face and its side
	PorcelainDot   = 0.14       // of the radius, in the middle of a dark porcelain piece
	PieceBlossom   = 1.37       // of the radius: the blossom on a dark one, across
	PieceRimEdge   = 0.6
	PieceFaceEdge  = 0.7
	PieceBevel     = 0.8 // the shade and the light that sink the face
	PieceTextLight = 0.7 // below the character
	PieceDot       = 0.2 // of the radius, in the middle of a dark piece
	PieceLift      = 4   // when moving or dragged

	MarkFromRadius    = 5 // where the last move started
	MarkFromWidth     = 1.4
	MarkLastReach     = 0.5 * BoardPitch // the corners around where it ended
	MarkLastLength    = 5
	MarkLastWidth     = 2
	MarkSelectRadius  = 17.5
	MarkSelectWidth   = 2.4
	MarkTargetRadius  = 4.9
	MarkTargetEdge    = 1.45
	MarkCaptureReach  = 16 // the four corners around a piece that can be taken, at the piece's scale
	MarkCaptureLength = 6
	MarkCaptureWidth  = 2
	MarkCheckRadius   = 18.5
	MarkCheckWidth    = 2.4
	MarkCheck2Radius  = 21.5
	MarkCheck2Width   = 1
	MarkCheck2Dash    = 3 // and the gaps

	// The red light inside the board's edge in the user's last seconds.
	// The seconds on the river while the glow shows: CountSize of a pitch
	// large, the digits about 0.7 of it high, dimming to CountDim, with a paper
	// outline CountOutline wide.
	CountSize    = 0.97
	CountDim     = 0.4
	CountOutline = 1.6

	GlowBlur   = 26
	GlowSpread = 4

	PieceShake = 4 // how far aside the piece picked goes when told to go where it cannot

	// The piece selected is pressed and then held up, at its own size, over
	// the glow that stays on its point. It goes up PieceHoldMost; under a piece
	// straight above it on the screen only as far as leaves PieceHoldGap
	// between them; in the top row of the screen what its skin allows.
	PieceHoldMost    = 4 // as high as a piece moving (PieceLift)
	PieceHoldGap     = 0.8
	PieceHoldTop     = 4
	PorcelainHoldTop = 4
	PiecePressScale  = 0.945 // the least it is pressed to
	PiecePressAt     = 0.32  // of the press's time
	HoldRing         = 16.2  // the thin ring of the glow, at the piece's scale
	HoldRingWidth    = 1.08
	HoldRingOpacity  = 0.65
	HoldGlow         = 5.6  // the glow past the ring
	HoldGlowLift     = 0.18 // and of the lift
	HoldGlowOpacity  = 0.75
	HoldGlowDim      = 0.025 // less for each unit of lift
	// The shadow a piece on the board casts, drawn under all the pieces: the
	// face's shape, PieceShadowFlat as high, right and below its side.
	PieceShadowX           = 1.6
	PieceShadowY           = 2.7
	PieceShadowHeldY       = 4
	PieceShadowFlat        = 0.93
	PieceShadowBlur        = 3.2 // twice the draft's deviation
	PieceShadowHeldBlur    = 7
	PieceShadowOpacity     = 0.42
	PorcelainShadowOpacity = 0.24
	PieceShadowHeldOpacity = 0.47

	// The text of a move refused for the king, on the river.
	RefusalWidth   = 132
	RefusalHeight  = 36
	RefusalOpacity = 0.65 // of the toast's ground, itself 0.92: 0.6 in all

	// A seal pressed on the board (將軍, 絕殺): how high, and where its middle
	// is in columns and rows of the view, which a turned board keeps.
	StampCheckHeight = 3 * BoardPitch
	StampCheckCol    = 7
	StampCheckRow    = 1.5

	// The handicap board (四行让子盘, plan A): four ranks, 9.2 pitches wide
	// and 4.3 high; the first file and the soldiers' rank are 0.6 of a pitch
	// from the edges, which leaves 0.7 under the back rank.
	HandicapWide   = 9.2
	HandicapHigh   = 4.3
	HandicapMargin = 0.6
	HandicapPitch  = 34 // at the designed width, 312.8
	HandicapRadius = 7
	HandicapEdge   = 2
	HandicapRise   = 1.5 // a piece under the mouse
	// A piece's shadow on it: one to the right, and this much of the piece's
	// thickness down.
	HandicapShadowRight = 1 // a piece's shadow lies this far right of it
	HandicapShadowDown  = 0.65
	// 让 on a piece marked as given: a veil over the piece and a badge at its
	// upper right.
	HandicapBadgeAt   = 0.76   // of the piece's radius, right and up from its middle
	HandicapBadge     = 0.19   // the badge's radius, of the pitch
	HandicapBadgeEdge = 1      // the line around it
	HandicapBadgeText = 0.2945 // of the pitch: 1.55 badge radii
)

// PieceRing is a ring on a piece. Radius is a fraction of its face's; a ring
// with a Dash is dotted.
type PieceRing struct{ Radius, Width, Dash, Gap, Opacity float32 }

var (
	PieceRings     = []PieceRing{{0.92, 0.5, 0, 0, 0.6}, {0.84, 1.3, 0.5, 1.2, 0.45}, {0.76, 0.5, 0, 0, 0.6}}
	PieceDarkRings = []PieceRing{{0.93, 1.28, 0, 0, 0.85}, {0.83, 1.6, 0.64, 1.28, 0.7}, {0.73, 0.96, 0, 0, 0.8}}
	PorcelainRings = []PieceRing{{0.84, 0.7, 0, 0, 1}} // of a porcelain piece, dark or not
)
