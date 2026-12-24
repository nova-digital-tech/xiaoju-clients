package theme

// The sizes of the box of pieces of the editor (P22), from the visual draft.
// Its colours are tokens of the Design System.
const (
	TrayHeight     = 108 // the box of an upright page, and in a wide window
	TrayHeightWide = 444
	TrayRadius     = 12
	TrayInset      = 4  // from its edge to the line inside
	TrayPad        = 9  // from its edge to what is in it
	TrayRow        = 45 // a side's pieces, and one of its two rows in a wide window
	TrayRowWide    = 75
	TrayLabel      = 34 // the room of 红 or 黑 before the pieces
	TrayPiece      = 30 // a piece's diameter
	TrayPieceWide  = 50
	TrayCount      = 15 // the diameter of the badge of how many are left
	TrayCountWide  = 20
	TrayGone       = 0.24 // the opacity of a piece none of which is left
	TrayPick       = 4    // from a piece picked in the box to the ring round it
	TrayPickW      = 2
	RemoveIcon     = 22
	// How far above a finger a dragged piece is drawn, in pitches of the
	// board, so that the finger does not hide it.
	DragAbove = 1.2
)
