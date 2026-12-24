package theme

// The sizes of the pieces to place in the editor (P22), from the visual draft,
// whose piece is TrayUnit from its middle to its edge.
const (
	TrayUnit     = 32
	TrayMost     = 52 // the most a piece's room counts, and in a wide window
	TrayMostWide = 65
	TrayCountX   = 12 // the badge of how many are left, from the piece's middle
	TrayCountY   = -10
	TrayCountR   = 6.6
	TrayDigits   = 10
	TrayPickR    = 7 // the radius of the face under a piece picked
	// How far above a finger a dragged piece is drawn, in pitches of the
	// board, so that the finger does not hide it.
	DragAbove = 1.2
)
