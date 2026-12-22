package local

// The editor, the sandbox and replay (client doc §6, 对局的种类). Like the
// rest of the package, their types are not safe for concurrent use; the core
// calls them from its queue.

import (
	"errors"
	"slices"
	"strconv"
	"strings"

	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-core/rules"
)

// setCount is how many pieces of each kind one side has in a set.
var setCount = [8]int{rules.King: 1, rules.Advisor: 2, rules.Bishop: 2, rules.Knight: 2, rules.Rook: 2, rules.Cannon: 2, rules.Pawn: 5}

// SetupCode says why a position set up in the editor cannot start. The UI
// turns it into text.
type SetupCode string

// One code for each reason of rules.ValidateSetup.
const (
	SetupFEN             SetupCode = "fen"
	SetupKingCount       SetupCode = "king-count"
	SetupKingPlace       SetupCode = "king-place"
	SetupPieceCount      SetupCode = "piece-count"
	SetupAdvisorPlace    SetupCode = "advisor-place"
	SetupBishopPlace     SetupCode = "bishop-place"
	SetupPawnPlace       SetupCode = "pawn-place"
	SetupKingsFacing     SetupCode = "kings-facing"
	SetupOpponentInCheck SetupCode = "opponent-in-check"
)

// SetupError is a failed validation: the reason and the squares to mark.
type SetupError struct {
	Code    SetupCode
	Squares []rules.Square
}

func (e *SetupError) Error() string { return "local: invalid setup: " + string(e.Code) }

// EditorSnapshot is the editor's data for the UI.
type EditorSnapshot struct {
	Active    bool // the editor is open; the zero EditorSnapshot means none
	Squares   [rules.Squares]rules.Piece
	Side      rules.Color // the side to move first
	Remaining [2][8]int   // by colour and kind: how many more can be placed
	Flipped   bool        // Black is at the bottom
	Error     *SetupError // the last failed Start, until the next change
	Start     string      // the position the last Start validated, until the next change
}

// FEN writes the position as it stands, Red at the bottom however the board
// is turned. Whether a game can start from it is for Start to say.
func (s EditorSnapshot) FEN() string { return writeFEN(s.Squares, s.Side) }

// Clone returns a copy that shares nothing with s.
func (s EditorSnapshot) Clone() EditorSnapshot {
	s.Error = s.Error.clone()
	return s
}

func (e *SetupError) clone() *SetupError {
	if e == nil {
		return nil
	}
	c := *e
	c.Squares = slices.Clone(e.Squares)
	return &c
}

// Editor sets up a position freely (product doc §8.1). The two kings are
// always on the board: they can be moved but not removed.
type Editor struct {
	board   [rules.Squares]rules.Piece
	side    rules.Color
	flipped bool
	err     *SetupError
	start   string
}

// changed forgets the result of the last Start.
func (e *Editor) changed() { e.err, e.start = nil, "" }

// NewEditor returns an editor with only the two kings, on their usual
// squares, Red to move.
func NewEditor() *Editor {
	e := &Editor{}
	e.board[rules.NewSquare(4, 0)] = rules.Piece{Kind: rules.King, Color: rules.Red}
	e.board[rules.NewSquare(4, rules.Ranks-1)] = rules.Piece{Kind: rules.King, Color: rules.Black}
	return e
}

// EditorFrom returns an editor holding the position fen, such as one carried
// from replay. It returns the error of rules.ParseFEN.
func EditorFrom(fen string) (*Editor, error) {
	p, err := rules.ParseFEN(fen)
	if err != nil {
		return nil, err
	}
	e := &Editor{side: p.SideToMove()}
	for s := range e.board {
		e.board[s] = p.PieceAt(rules.Square(s))
	}
	return e, nil
}

// maxFEN is far above the length of any FEN: a clipboard can hold a book.
const maxFEN = 512

// ReadPosition reads the FEN someone copied, here or in another program, into
// the snapshot of an editor holding it. The error is a *SetupError: a game must
// be able to start from the position.
func ReadPosition(text string) (EditorSnapshot, error) {
	if len(text) > maxFEN {
		return EditorSnapshot{}, &SetupError{Code: SetupFEN}
	}
	fen := board.CleanFEN(text)
	if err := rules.ValidateSetup(fen); err != nil {
		return EditorSnapshot{}, &SetupError{Code: SetupCodeOf(err)}
	}
	e, err := EditorFrom(fen)
	if err != nil {
		return EditorSnapshot{}, err
	}
	return e.Snapshot(), nil
}

func (e *Editor) remaining(p rules.Piece) int {
	n := setCount[p.Kind]
	for _, q := range e.board {
		if q == p {
			n--
		}
	}
	return max(n, 0)
}

// Place puts p on the empty square s. It reports false, changing nothing, for
// a square off the board or taken, or a piece none of which is left.
func (e *Editor) Place(p rules.Piece, s rules.Square) bool {
	if !s.Valid() || e.board[s] != (rules.Piece{}) || p.Kind == rules.NoKind || int(p.Kind) >= len(setCount) || p.Color > rules.Black || e.remaining(p) == 0 {
		return false
	}
	e.board[s] = p
	e.changed()
	return true
}

// Move moves the piece on from to the empty square to. It reports false,
// changing nothing, when from has no piece or to is off the board or taken.
func (e *Editor) Move(from, to rules.Square) bool {
	if !from.Valid() || !to.Valid() || from == to || e.board[from] == (rules.Piece{}) || e.board[to] != (rules.Piece{}) {
		return false
	}
	e.board[to], e.board[from] = e.board[from], rules.Piece{}
	e.changed()
	return true
}

// Remove takes the piece off s. It reports false, changing nothing, for an
// empty square or a king.
func (e *Editor) Remove(s rules.Square) bool {
	if !s.Valid() || e.board[s].Kind == rules.NoKind || e.board[s].Kind == rules.King {
		return false
	}
	e.board[s] = rules.Piece{}
	e.changed()
	return true
}

// SetSide chooses the side that moves first.
func (e *Editor) SetSide(c rules.Color) {
	if c <= rules.Black {
		e.side = c
		e.changed()
	}
}

// Standard replaces the position with the standard start, Red to move.
func (e *Editor) Standard() {
	s, _ := EditorFrom(rules.StartFEN)
	e.board, e.side = s.board, s.side
	e.changed()
}

// Replace sets up the position fen in place of the editor's, on the board
// turned as it is. It returns the error of rules.ParseFEN, changing nothing.
func (e *Editor) Replace(fen string) error {
	n, err := EditorFrom(fen)
	if err == nil {
		e.board, e.side = n.board, n.side
		e.changed()
	}
	return err
}

// Clear removes every piece but the kings, which stay where they are.
func (e *Editor) Clear() {
	for s, p := range e.board {
		if p.Kind != rules.King {
			e.board[s] = rules.Piece{}
		}
	}
	e.changed()
}

// Flip turns the board round for the viewer.
func (e *Editor) Flip() { e.flipped = !e.flipped }

// Start validates the position with rules.ValidateSetup. It returns the
// position to start the game from, or a *SetupError; the snapshot shows
// either until the next change. The error is the caller's own copy.
func (e *Editor) Start() (fen string, err error) {
	e.changed()
	if e.err = setupError(e.board, e.side); e.err != nil {
		return "", e.err.clone()
	}
	e.start = writeFEN(e.board, e.side)
	return e.start, nil
}

// Snapshot returns the editor's data for the UI.
func (e *Editor) Snapshot() EditorSnapshot {
	s := EditorSnapshot{Active: true, Squares: e.board, Start: e.start, Side: e.side, Flipped: e.flipped, Error: e.err}
	for c := rules.Red; c <= rules.Black; c++ {
		for k := rules.King; k <= rules.Pawn; k++ {
			s.Remaining[c][k] = e.remaining(rules.Piece{Kind: k, Color: c})
		}
	}
	return s.Clone()
}

// writeFEN writes a board and side to move as a FEN with fresh counters.
func writeFEN(b [rules.Squares]rules.Piece, side rules.Color) string {
	var sb strings.Builder
	for r := rules.Ranks - 1; r >= 0; r-- {
		empty := 0
		for f := range rules.Files {
			p := b[rules.NewSquare(f, r)]
			if p.Kind == rules.NoKind {
				empty++
				continue
			}
			if empty > 0 {
				sb.WriteString(strconv.Itoa(empty))
				empty = 0
			}
			sb.WriteString(p.String())
		}
		if empty > 0 {
			sb.WriteString(strconv.Itoa(empty))
		}
		if r > 0 {
			sb.WriteByte('/')
		}
	}
	if side == rules.Red {
		sb.WriteString(" w - - 0 1")
	} else {
		sb.WriteString(" b - - 0 1")
	}
	return sb.String()
}

// ownRank is the rank of s counted from c's back rank.
func ownRank(s rules.Square, c rules.Color) int {
	if c == rules.Black {
		return rules.Ranks - 1 - s.Rank()
	}
	return s.Rank()
}

// SetupCodeOf is the code of a reason of rules.ValidateSetup.
func SetupCodeOf(err error) SetupCode {
	for _, r := range []struct {
		err  error
		code SetupCode
	}{
		{rules.ErrKingCount, SetupKingCount}, {rules.ErrKingPlace, SetupKingPlace}, {rules.ErrPieceCount, SetupPieceCount},
		{rules.ErrAdvisorPlace, SetupAdvisorPlace}, {rules.ErrBishopPlace, SetupBishopPlace}, {rules.ErrPawnPlace, SetupPawnPlace},
		{rules.ErrKingsFacing, SetupKingsFacing}, {rules.ErrOpponentInCheck, SetupOpponentInCheck},
	} {
		if errors.Is(err, r.err) {
			return r.code
		}
	}
	return SetupFEN
}

// setupError validates b with side to move and names the squares behind the
// reason. Which squares a piece can reach stays the rule package's
// knowledge: a piece is marked when a board with only it and the kings is
// refused for the same reason.
func setupError(b [rules.Squares]rules.Piece, side rules.Color) *SetupError {
	err := rules.ValidateSetup(writeFEN(b, side))
	if err == nil {
		return nil
	}
	var kings []rules.Square
	for s, p := range b {
		if p.Kind == rules.King {
			kings = append(kings, rules.Square(s))
		}
	}
	// pieces lists the squares of the pieces for which keep reports true.
	pieces := func(keep func(rules.Square, rules.Piece) bool) []rules.Square {
		var ss []rules.Square
		for s, p := range b {
			if p.Kind != rules.NoKind && keep(rules.Square(s), p) {
				ss = append(ss, rules.Square(s))
			}
		}
		return ss
	}
	// alone reports whether p on s with only the kings is refused with err.
	alone := func(s rules.Square, p rules.Piece) bool {
		var one [rules.Squares]rules.Piece
		for _, k := range kings {
			one[k] = b[k]
		}
		one[s] = p
		return errors.Is(rules.ValidateSetup(writeFEN(one, rules.Red)), err)
	}
	var count [2][8]int
	for _, p := range b {
		count[p.Color][p.Kind]++
	}
	e := &SetupError{Code: SetupCodeOf(err)}
	switch e.Code {
	case SetupKingCount:
		e.Squares = pieces(func(_ rules.Square, p rules.Piece) bool {
			return p.Kind == rules.King && count[p.Color][rules.King] > 1
		})
	case SetupKingPlace:
		e.Squares = pieces(func(s rules.Square, p rules.Piece) bool {
			return p.Kind == rules.King && (s.File() < 3 || s.File() > 5 || ownRank(s, p.Color) > 2)
		})
	case SetupPieceCount:
		e.Squares = pieces(func(_ rules.Square, p rules.Piece) bool { return count[p.Color][p.Kind] > setCount[p.Kind] })
	case SetupAdvisorPlace:
		e.Squares = pieces(func(s rules.Square, p rules.Piece) bool { return p.Kind == rules.Advisor && alone(s, p) })
	case SetupBishopPlace:
		e.Squares = pieces(func(s rules.Square, p rules.Piece) bool { return p.Kind == rules.Bishop && alone(s, p) })
	case SetupPawnPlace:
		// A pawn before the river must be alone on its file among its side's.
		home := func(s rules.Square, p rules.Piece) bool { return p.Kind == rules.Pawn && ownRank(s, p.Color) <= 4 }
		e.Squares = pieces(func(s rules.Square, p rules.Piece) bool {
			if p.Kind != rules.Pawn {
				return false
			}
			if alone(s, p) {
				return true
			}
			return home(s, p) && len(pieces(func(t rules.Square, q rules.Piece) bool {
				return t != s && q == p && t.File() == s.File() && home(t, q)
			})) > 0
		})
	case SetupKingsFacing:
		e.Squares = kings
	case SetupOpponentInCheck:
		e.Squares = pieces(func(_ rules.Square, q rules.Piece) bool { return q.Kind == rules.King && q.Color != side })
	}
	return e
}
