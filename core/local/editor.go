package local

// The editor, the sandbox and replay (client doc §6, 对局的种类). Like the
// rest of the package, their types are not safe for concurrent use; the core
// calls them from its queue.

import (
	"errors"
	"slices"
	"sync/atomic"

	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-core/rules"
)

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

// SetupError is a failed validation.
type SetupError struct{ Code SetupCode }

func (e *SetupError) Error() string { return "local: invalid setup: " + string(e.Code) }

// EditorSnapshot is the editor's data for the UI.
type EditorSnapshot struct {
	Squares   [rules.Squares]rules.Piece
	Side      rules.Color // the side to move first
	Remaining [2][8]int   // by colour and kind: how many more can be placed
	Flipped   bool        // Black is at the bottom
	CanUndo   bool
	// Replaced counts the times the whole position was set anew (Standard,
	// Clear, Replace): what the user had picked on the old one is stale.
	Replaced int
	// Error is why the last piece was refused, until the next change; else
	// why no game can start from the position as it stands.
	Error *SetupError
	// Problem is why no game can start from the position; nil when one can.
	Problem *SetupError
}

// FEN writes the position as it stands, Red at the bottom however the board
// is turned. Whether a game can start from it is for Error to say.
func (s EditorSnapshot) FEN() string { return rules.BoardFEN(s.Squares, s.Side) }

// maxUndo is how many changes of the editor can be taken back.
const maxUndo = 50

// setup is a position set up: what an undo brings back.
type setup struct {
	board [rules.Squares]rules.Piece
	side  rules.Color
}

// problem is why no game can start from the position, nil when one can.
func (p setup) problem() *SetupError {
	if err := rules.ValidateSetup(rules.BoardFEN(p.board, p.side)); err != nil {
		return &SetupError{Code: SetupCodeOf(err)}
	}
	return nil
}

// Editor sets up a position freely (product doc §8.1). The two kings are
// always on the board: they can be moved but not removed.
type Editor struct {
	setup
	past    []setup // the positions before each change, the latest last
	flipped bool
	sets    int         // EditorSnapshot.Replaced
	refused *SetupError // the piece just placed or moved cannot stand there
}

// change makes a change of the position and keeps the one before it.
func (e *Editor) change(f func()) {
	was := e.setup
	f()
	e.refused = nil
	if e.setup != was {
		e.past = append(e.past, was)
		e.past = e.past[max(0, len(e.past)-maxUndo):]
	}
}

// Undo takes back the last change of the pieces or the side to move first. It
// reports false when there is none.
func (e *Editor) Undo() bool {
	n := len(e.past)
	if n == 0 {
		return false
	}
	e.setup, e.past, e.refused = e.past[n-1], e.past[:n-1], nil
	return true
}

// Bare reports whether only the two kings are on the board.
func (s EditorSnapshot) Bare() bool {
	for _, p := range s.Squares {
		if p.Kind != rules.NoKind && p.Kind != rules.King {
			return false
		}
	}
	return true
}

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
	e := &Editor{setup: setup{side: p.SideToMove()}}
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
	n := rules.SetCount(p.Kind)
	for _, q := range e.board {
		if q == p {
			n--
		}
	}
	return max(n, 0)
}

// Stands says why p cannot stand on s by its kind alone, nil when it can: a
// king or an advisor outside the palace, a bishop or a pawn where it never
// comes. It is the rule Place and Move refuse by, whatever else is on the
// board. Which squares a piece can reach stays the rule package's knowledge:
// it is asked about a board of only the piece and the kings, once for each
// piece and square, and the answer kept (it depends on nothing else), so that
// the UI can ask for every point a drag or the mouse passes.
func Stands(p rules.Piece, s rules.Square) *SetupError {
	if !s.Valid() || p.Color > rules.Black || p.Kind < rules.King || p.Kind > rules.Pawn {
		return &noPlace // not a piece, or not a square: it stands nowhere, and the rule is not asked
	}
	at := &standing[p.Color][p.Kind][s]
	v := at.Load()
	if v == 0 {
		v = 1
		if err := stands(p, s); err != nil {
			v = 2 + uint32(slices.Index(placeCodes[:], err.Code))
		}
		at.Store(v) // asked twice at once, the two answers are the same
	}
	if v == 1 {
		return nil
	}
	return &placeErrors[v-2]
}

// standing is what Stands found, by colour, kind and square: 0 not asked yet,
// 1 can stand, 2 and up cannot, by placeCodes.
var (
	standing    [2][rules.Pawn + 1][rules.Squares]atomic.Uint32
	placeCodes  = [...]SetupCode{SetupKingPlace, SetupAdvisorPlace, SetupBishopPlace, SetupPawnPlace}
	placeErrors = [...]SetupError{{SetupKingPlace}, {SetupAdvisorPlace}, {SetupBishopPlace}, {SetupPawnPlace}}
	noPlace     = SetupError{SetupFEN} // no such position
)

// stands is Stands, asked of the rule package.
func stands(p rules.Piece, s rules.Square) *SetupError {
	var one setup
	for c := rules.Red; c <= rules.Black; c++ {
		k, at := rules.Piece{Kind: rules.King, Color: c}, rules.NewSquare(4, int(c)*(rules.Ranks-1))
		if at == s {
			at-- // still in the palace
		}
		if p != k {
			one.board[at] = k
		}
	}
	one.board[s] = p
	if err := one.problem(); err != nil && slices.Contains(placeCodes[:], err.Code) {
		return err
	}
	return nil
}

// refuse reports whether p cannot stand on s, and keeps why.
func (e *Editor) refuse(p rules.Piece, s rules.Square) bool {
	if err := Stands(p, s); err != nil {
		e.refused = &SetupError{Code: err.Code} // a new one each time: the UI says it each time
		return true
	}
	return false
}

// Place puts p on the empty square s. It reports false, changing nothing, for
// a square off the board, taken, or one p never reaches, or a piece none of
// which is left.
func (e *Editor) Place(p rules.Piece, s rules.Square) bool {
	if !s.Valid() || e.board[s] != (rules.Piece{}) || p.Color > rules.Black || e.remaining(p) == 0 {
		return false
	}
	if e.refuse(p, s) {
		return false
	}
	e.change(func() { e.board[s] = p })
	return true
}

// Move moves the piece on from to the empty square to. It reports false,
// changing nothing, when from has no piece or to is off the board, taken, or a
// square the piece never reaches.
func (e *Editor) Move(from, to rules.Square) bool {
	if !from.Valid() || !to.Valid() || from == to || e.board[from] == (rules.Piece{}) || e.board[to] != (rules.Piece{}) {
		return false
	}
	if e.refuse(e.board[from], to) {
		return false
	}
	e.change(func() { e.board[to], e.board[from] = e.board[from], rules.Piece{} })
	return true
}

// Remove takes the piece off s. It reports false, changing nothing, for an
// empty square or a king.
func (e *Editor) Remove(s rules.Square) bool {
	if !s.Valid() || e.board[s].Kind == rules.NoKind || e.board[s].Kind == rules.King {
		return false
	}
	e.change(func() { e.board[s] = rules.Piece{} })
	return true
}

// SetSide chooses the side that moves first.
func (e *Editor) SetSide(c rules.Color) {
	if c <= rules.Black {
		e.change(func() { e.side = c })
	}
}

// Standard replaces the position with the standard start, Red to move.
func (e *Editor) Standard() {
	s, _ := EditorFrom(rules.StartFEN)
	e.sets++
	e.change(func() { e.setup = s.setup })
}

// Replace sets up the position fen in place of the editor's, on the board
// turned as it is. It returns the error of rules.ParseFEN, changing nothing.
func (e *Editor) Replace(fen string) error {
	n, err := EditorFrom(fen)
	if err == nil {
		e.sets++
		e.change(func() { e.setup = n.setup })
	}
	return err
}

// Clear removes every piece but the kings, which stay where they are.
func (e *Editor) Clear() {
	e.sets++
	e.change(func() {
		for s, p := range e.board {
			if p.Kind != rules.King {
				e.board[s] = rules.Piece{}
			}
		}
	})
}

// Flip turns the board round for the viewer.
func (e *Editor) Flip() { e.flipped = !e.flipped }

// Snapshot returns the editor's data for the UI.
func (e *Editor) Snapshot() EditorSnapshot {
	s := EditorSnapshot{Squares: e.board, Side: e.side, Flipped: e.flipped, CanUndo: len(e.past) > 0, Replaced: e.sets, Error: e.refused, Problem: e.problem()}
	if s.Error == nil {
		s.Error = s.Problem
	}
	for c := rules.Red; c <= rules.Black; c++ {
		for k := rules.King; k <= rules.Pawn; k++ {
			s.Remaining[c][k] = e.remaining(rules.Piece{Kind: k, Color: c})
		}
	}
	return s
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
