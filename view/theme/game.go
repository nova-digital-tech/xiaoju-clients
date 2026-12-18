package theme

// The sizes of the game page around the board and of the controls it shares,
// from the visual spec (3.1, 3.4, 3.5) and the visual draft, at the width the
// pages are designed for. The Design System has no tokens for them, as for the
// board's.
const (
	PlateHeight = 60

	// An avatar's diameter with its ring, and how wide the ring is.
	PlateAvatarShanting     = 55
	PlateAvatarRingShanting = 4.5
	PlateAvatarQingxi       = 42
	PlateAvatarRingQingxi   = 2.2
	PlateAvatarRingTurn     = 3.2 // in 青溪石枰, of the player to move

	PlateHaloGap = 3 // between the ring and the halo of the player to move
	PlateHalo    = 1.6

	ToolHeight = 40
	// The pieces each side has taken, in a row: one's diameter, and how much
	// of it the next covers.
	CapturedPiece   = 20
	CapturedOverlap = 4
	MenuKeyIcon     = 22 // on the menu key at the lower left, ToolHeight across
	ResultCard      = 300
	// The seal of the result card (胜, 负, 和) and its character.
	ResultSeal     = 64
	ResultSealText = 40
	ToolBase       = 3 // the thickness seen below a button
	ToolInset      = 2 // from a button's edge to the thin line inside it

	SegmentedHeight = 36
	SegmentedInset  = 2
)
