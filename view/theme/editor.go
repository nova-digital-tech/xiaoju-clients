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
)

// The gestures of the editor (product doc 8.1, visual spec 3.18), in DIPs
// where no unit is named. They are the editor's alone: the board of a game
// keeps its own.
const (
	// How far a press moves before it drags. A finger is less steady than a
	// mouse, whose distance is the game board's.
	EditorMouseSlop = 5
	EditorTouchSlop = 10
	// How far above a finger a dragged piece is drawn, in pitches of the
	// board, so that the finger does not hide it; and the least and the most
	// of it, which a small or a large board would pass.
	DragAbove     = 0.85
	DragAboveMin  = 24
	DragAboveMost = 44
	// A point takes a press this far outside the outer lines, in pitches.
	EditorEdge     = 0.5
	EditorEdgeMin  = 12
	EditorEdgeMost = 28
	// The point aimed at is kept this far past the middle between two points,
	// in pitches, so that a finger trembling there does not move the ring.
	EditorStick     = 0.12
	EditorStickMin  = 2
	EditorStickMost = 6
	// The ring of a piece of the board while it is pressed, of the selection
	// mark's width; and the ring of the point aimed at under a finger, of
	// that mark's radius, so that it shows round the finger.
	EditorPressRing = 0.5
	EditorTouchRing = 1.3
)
