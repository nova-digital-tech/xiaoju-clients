package theme

// The sizes of the editor (P22) below its board, from the visual draft. The
// Design System has no tokens for them, as for the board's.
const (
	TrayRow     = 44   // a row of a side's pieces
	TraySlot    = 50   // the room of one piece in its row
	TrayPiece   = 28   // a piece's diameter
	TrayLabel   = 46   // the room of 红 or 黑 before the pieces
	TrayCount   = 15   // the diameter of the badge of how many are left
	TrayGone    = 0.28 // the opacity of a piece none of which is left
	TrayPick    = 18.5 // the ring of a piece picked in a tray
	TrayPickW   = 2.2
	RemoveIcon  = 22
	EditorError = 18.5 // the ring of a piece to change before the game starts
	// How far above a finger a dragged piece is drawn, in pitches of the
	// board, so that the finger does not hide it.
	DragAbove = 1.2
)
