package board

import "github.com/nova-digital-tech/xiaoju-core/rules"

// Motion is how a move is called: 进, 退, 平, 出 (a rook or knight off its
// starting square), 架中 (a cannon across to the middle file) or 吃 (a
// capture, said with the piece taken: 吃马).
type Motion int

const (
	NoMotion Motion = iota
	Advance
	Retreat
	Across
	Out
	Center
	Capture
)

// Call is what a voice says of a move: the piece as it moved, or for a
// capture the piece taken (NoKind for a dark one), its colour and the motion.
// The UI turns it into a sound; the zero Call says nothing.
type Call struct {
	Kind   rules.Kind
	Color  rules.Color
	Motion Motion
}

// start is the starting position, for the kind a dark jieqi piece moves as
// and for whether a rook or knight leaves its starting square.
var start, _ = rules.ParseFEN(rules.StartFEN)

// callOf is the call of move m, from was the piece on m.From before it and
// taken what stood on m.To. A dark jieqi piece is called as the piece it
// moves as, the one that starts on its square.
// shortcut: 出车/跳马 is said whenever a rook or knight leaves its starting
// square, also when it came back there; a record of first moves would fix it.
func callOf(m rules.Move, from, taken Cell) Call {
	if from.Empty() {
		return Call{}
	}
	c := Call{Kind: from.Piece.Kind, Color: from.Piece.Color}
	if from.Dark {
		c.Kind = start.PieceAt(m.From).Kind
	}
	dr := m.To.Rank() - m.From.Rank()
	forward := c.Color == rules.Red && dr > 0 || c.Color == rules.Black && dr < 0
	switch {
	case !taken.Empty():
		c = Call{Kind: taken.Piece.Kind, Color: taken.Piece.Color, Motion: Capture}
	case (c.Kind == rules.Rook || c.Kind == rules.Knight) && start.PieceAt(m.From) == rules.Piece{Kind: c.Kind, Color: c.Color}:
		c.Motion = Out
	case dr == 0 && c.Kind == rules.Cannon && m.To.File() == rules.Files/2:
		c.Motion = Center
	case dr == 0:
		c.Motion = Across
	case forward:
		c.Motion = Advance
	default:
		c.Motion = Retreat
	}
	return c
}
