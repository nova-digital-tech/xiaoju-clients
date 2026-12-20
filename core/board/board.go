// Package board holds the one shape of board data the UI knows and the
// interaction on it: selecting a piece, showing where it can go, moving and
// clearing the selection (client doc §6, 对局的种类). Online games, local games
// and the sandbox share it; each keeps its own rule-package game, plays the
// moves Tap returns on it, and calls Update after every change of that game.
package board

import (
	"slices"

	"github.com/nova-digital-tech/xiaoju-core/rules"
	"github.com/nova-digital-tech/xiaoju-core/rules/jieqi"
)

// Cell is a piece as the viewer sees it. A hidden dark piece has its colour,
// the kind rules.NoKind and Dark set; an empty square is the zero Cell.
type Cell struct {
	Piece rules.Piece
	Dark  bool
}

// Empty reports whether no piece is there.
func (c Cell) Empty() bool { return c.Piece.Kind == rules.NoKind && !c.Dark }

// NoSquare is the value of Snapshot.Selected when nothing is selected.
const NoSquare rules.Square = -1

// Snapshot is the board data the UI draws. Squares are indexed by
// rules.Square; ToView places them on the screen.
type Snapshot struct {
	Squares  [rules.Squares]Cell
	LastMove rules.Move // valid only when HasLast
	HasLast  bool
	Call     Call           // what a voice says of LastMove; zero after anything but one move
	InCheck  bool           // the side to move is in check
	Selected rules.Square   // NoSquare when nothing is selected
	Targets  []rules.Square // where the selected piece can go
	// Refused counts the taps that asked the selected piece to go where it
	// cannot; the piece stays selected. KingBound is true when the last of
	// them was refused for the user's own king.
	Refused   int
	KingBound bool
	Captured  []Cell // pieces taken so far, in order; a piece was taken by the opponent of its colour
	Turn      rules.Color
	CanMove   bool // the user may move now: it is a side the user plays, and the game is not over
	// Sending: the user's move is with the server, and may not be on the
	// board yet. Only an online game sets it, and not once it has ended or
	// the connection is lost.
	Sending bool
	Status  rules.Status
	// Lost: the game is over and a side the user plays lost it to one the
	// user does not play.
	Lost    bool
	Flipped bool // Black is at the bottom
}

// Clone returns a copy that shares nothing with s.
func (s Snapshot) Clone() Snapshot {
	s.Targets = slices.Clone(s.Targets)
	s.Captured = slices.Clone(s.Captured)
	return s
}

// Event is something a change of the game did, for sound and animation.
type Event int

const (
	EventMove Event = iota + 1
	EventCapture
	EventCheck
	EventEnd
)

// game is what a board reads of a rule-package game; rules.Game and
// jieqi.VisibleGame both have it.
type game interface {
	PieceAt(rules.Square) rules.Piece
	SideToMove() rules.Color
	InCheck() bool
	LegalMoves() []rules.Move
	Moves() []rules.Move
	Status() rules.Status
}

// Board is the board of one game. It is not safe for concurrent use; the
// core calls it from its queue.
type Board struct {
	g        game
	isDark   func(rules.Square) bool
	captured func() []Cell

	mine    [2]bool // the sides the user plays
	sel     rules.Square
	targets []rules.Square
	refused int
	bound   bool
	flipped bool

	// What Update last saw, to tell what changed.
	plies int
	over  bool
	taken []Cell
	cells [rules.Squares]Cell
	call  Call
}

// NewXiangqi returns the board of a xiangqi game g that started at start.
// red and black tell which sides the user plays: both for a game on one
// device, one for a game against the engine or online, none for replay.
func NewXiangqi(start string, g *rules.Game, red, black bool) *Board {
	b := &Board{g: g, isDark: func(rules.Square) bool { return false }, mine: [2]bool{red, black}}
	b.captured = func() []Cell { return replayCaptures(start, g.Moves()) }
	b.reset()
	return b
}

// NewJieqi returns the board of a jieqi game as the client holds it, masked.
func NewJieqi(g *jieqi.VisibleGame, red, black bool) *Board {
	b := &Board{g: g, isDark: g.IsDark, mine: [2]bool{red, black}}
	b.captured = func() []Cell {
		var cs []Cell
		for _, c := range g.Captured() {
			cs = append(cs, Cell{c.Piece, c.Dark})
		}
		return cs
	}
	b.reset()
	return b
}

// replayCaptures lists the pieces the moves took, playing them from start.
// rules.Game keeps no record of captures, and replaying stays right after
// Undo and for handicap starts.
func replayCaptures(start string, moves []rules.Move) []Cell {
	p, err := rules.ParseFEN(start)
	if err != nil {
		return nil
	}
	var cs []Cell
	for _, m := range moves {
		if pc := p.PieceAt(m.To); pc != (rules.Piece{}) {
			cs = append(cs, Cell{Piece: pc})
		}
		if p, err = p.After(m); err != nil {
			return cs
		}
	}
	return cs
}

func (b *Board) reset() {
	b.sel, b.targets = NoSquare, nil
	b.plies = len(b.g.Moves())
	b.over = b.g.Status().Over
	b.taken = b.captured()
	b.cells, b.call = b.board(), Call{}
}

func (b *Board) board() (cs [rules.Squares]Cell) {
	for i := range cs {
		cs[i] = b.cell(rules.Square(i))
	}
	return cs
}

func (b *Board) canMove() bool {
	return b.mine[b.g.SideToMove()] && !b.g.Status().Over
}

func (b *Board) cell(s rules.Square) Cell {
	return Cell{b.g.PieceAt(s), b.isDark(s)}
}

// Tap handles a tap on square s. With a piece selected and s one of its
// targets, it clears the selection and returns the move for the caller to
// play. A tap on one of the user's pieces selects it, and a second tap on
// it, or one off the board, clears the selection. Any other tap with a piece
// selected is refused: the piece stays selected and Snapshot.Refused goes up.
// When the user may not move, nothing is selected.
func (b *Board) Tap(s rules.Square) (m rules.Move, ok bool) {
	if !b.canMove() {
		b.Clear()
		return rules.Move{}, false
	}
	if b.sel != NoSquare && slices.Contains(b.targets, s) {
		m = rules.Move{From: b.sel, To: s}
		b.Clear()
		return m, true
	}
	c := b.cell(s)
	if b.sel != NoSquare && s != b.sel && s.Valid() && (c.Empty() || c.Piece.Color != b.g.SideToMove()) {
		// shortcut: the rule package does not say why a move is illegal, so
		// "for the king" is taken to be a check not answered or a piece with
		// no move at all; a pinned piece that can still slide gets no word.
		// Upgrade when xiaoju-core reports the reason.
		b.refused++
		b.bound = b.g.InCheck() || len(b.targets) == 0
		return rules.Move{}, false
	}
	if s == b.sel || !s.Valid() || c.Empty() || c.Piece.Color != b.g.SideToMove() {
		b.Clear()
		return rules.Move{}, false
	}
	b.sel, b.targets = s, nil
	for _, lm := range b.g.LegalMoves() {
		if lm.From == s {
			b.targets = append(b.targets, lm.To)
		}
	}
	return rules.Move{}, false
}

// Clear clears the selection.
func (b *Board) Clear() { b.sel, b.targets = NoSquare, nil }

// Flip turns the board round for the viewer.
func (b *Board) Flip() { b.flipped = !b.flipped }

// Update is called after the game changed: a move, an undo, a resignation, a
// position from the server. It clears the selection and returns what the
// change did: a move or a capture, then check, then the end of the game.
func (b *Board) Update() []Event {
	plies, over, taken := len(b.g.Moves()), b.g.Status().Over, b.captured()
	var ev []Event
	b.call = Call{}
	if ms := b.g.Moves(); plies == b.plies+1 {
		m := ms[len(ms)-1]
		b.call = callOf(m, b.cells[m.From], b.cells[m.To])
		if len(taken) > len(b.taken) {
			ev = append(ev, EventCapture)
		} else {
			ev = append(ev, EventMove)
		}
		if b.g.InCheck() {
			ev = append(ev, EventCheck)
		}
	}
	if over && !b.over {
		ev = append(ev, EventEnd)
	}
	b.Clear()
	b.plies, b.over, b.taken, b.cells = plies, over, taken, b.board()
	return ev
}

// Snapshot returns the board data for the UI.
func (b *Board) Snapshot() Snapshot {
	s := Snapshot{
		InCheck:  b.g.InCheck(),
		Selected: b.sel,
		Targets:  slices.Clone(b.targets),
		Refused:  b.refused, KingBound: b.bound,
		Captured: slices.Clone(b.taken),
		Turn:     b.g.SideToMove(),
		CanMove:  b.canMove(),
		Status:   b.g.Status(),
		Flipped:  b.flipped,
		Squares:  b.board(),
		Call:     b.call,
	}
	if st := s.Status; st.Over && !st.Drawn {
		s.Lost = b.mine[st.Winner.Opponent()] && !b.mine[st.Winner]
	}
	if ms := b.g.Moves(); len(ms) > 0 {
		s.LastMove, s.HasLast = ms[len(ms)-1], true
	}
	return s
}

// ToView returns where square s is drawn: col 0–8 from the left, row 0–9
// from the top. Unflipped, Red is at the bottom with file a on the left.
func ToView(s rules.Square, flipped bool) (col, row int) {
	col, row = s.File(), rules.Ranks-1-s.Rank()
	if flipped {
		col, row = rules.Files-1-col, rules.Ranks-1-row
	}
	return col, row
}

// FromView returns the square drawn at col and row, and NoSquare off the board.
func FromView(col, row int, flipped bool) rules.Square {
	if col < 0 || col >= rules.Files || row < 0 || row >= rules.Ranks {
		return NoSquare
	}
	if flipped {
		col, row = rules.Files-1-col, rules.Ranks-1-row
	}
	return rules.NewSquare(col, rules.Ranks-1-row)
}
