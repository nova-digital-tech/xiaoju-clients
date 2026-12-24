package local

import (
	"slices"

	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-core/rules"
)

// SandboxSnapshot is the sandbox's data for the UI.
type SandboxSnapshot struct {
	Active  bool // a sandbox is open; the zero SandboxSnapshot means none
	Board   board.Snapshot
	CanUndo bool // a trial move can be taken back
	First   rules.Color
	Ply     int       // how many trial moves the position shown has
	Total   int       // how many there are
	Moves   MoveNames // the trial moves, as written
}

// Clone returns a copy that shares nothing with s.
func (s SandboxSnapshot) Clone() SandboxSnapshot {
	s.Board = s.Board.Clone()
	s.Moves = s.Moves.clone()
	return s
}

func (n MoveNames) clone() MoveNames {
	for i := range n {
		n[i] = slices.Clone(n[i])
	}
	return n
}

// Sandbox tries moves on a copy of a xiangqi position (client doc §6,
// 对局的种类). It holds only its own game, made from the position's pieces
// and side to move, so nothing done in it reaches the game it was opened
// from. The game's counters start afresh: a trial does not inherit the
// source's draw by move count. Closing it is dropping it.
type Sandbox struct {
	fen   string
	first rules.Color
	line  []rules.Move // all of it stays while an earlier position is shown
	names MoveNames
	g     *rules.Game
	b     *board.Board
}

// NewSandbox opens a sandbox on the position fen. It returns the error of
// rules.ParseFEN.
func NewSandbox(fen string) (*Sandbox, error) {
	p, err := rules.ParseFEN(fen)
	if err != nil {
		return nil, err
	}
	var b [rules.Squares]rules.Piece
	for i := range b {
		b[i] = p.PieceAt(rules.Square(i))
	}
	s := &Sandbox{fen: rules.BoardFEN(b, p.SideToMove()), first: p.SideToMove()}
	if err := s.Reset(); err != nil {
		return nil, err
	}
	return s, nil
}

// Tap handles a tap on square s for either side and plays the move it
// completes, in place of whatever trial moves follow the position shown. It
// returns what the move did, for sound and animation.
func (s *Sandbox) Tap(sq rules.Square) []board.Event {
	m, ok := s.b.Tap(sq)
	n, at := s.g.Plies(), s.g.Position()
	if !ok || s.g.Play(m) != nil {
		return nil
	}
	s.cut(n)
	s.line = append(s.line, m)
	s.names.add(at, m)
	return s.b.Update()
}

// cut keeps the first n trial moves. The snapshots keep those cut off.
func (s *Sandbox) cut(n int) {
	s.line = s.line[:n:n]
	for i := range s.names {
		s.names[i] = s.names[i][:n:n]
	}
}

// Undo takes back the trial move that led to the position shown, and those
// after it. It reports false when there is none.
func (s *Sandbox) Undo() bool {
	if s.g.Undo() != nil {
		return false
	}
	s.cut(s.g.Plies())
	s.b.Update()
	return true
}

// Jump shows the position after the first n trial moves.
func (s *Sandbox) Jump(n int) {
	n = min(max(n, 0), len(s.line))
	for s.g.Plies() > n {
		_ = s.g.Undo() // never fails: Plies() > 0
	}
	for s.g.Plies() < n {
		_ = s.g.Play(s.line[s.g.Plies()]) // every move was played before
	}
	s.b.Update()
}

// Step shows the position d moves on from that shown, back for a negative d.
func (s *Sandbox) Step(d int) { s.Jump(s.g.Plies() + d) }

// Reset goes back to the position the sandbox was opened on. The board
// keeps its orientation.
func (s *Sandbox) Reset() error {
	g, err := rules.NewGame(s.fen, rules.Options{PerpetualCheck: true})
	if err != nil {
		return err
	}
	b := board.NewXiangqi(s.fen, g, true, true)
	if s.b != nil && s.b.Snapshot().Flipped {
		b.Flip()
	}
	s.g, s.b, s.line, s.names = g, b, nil, MoveNames{}
	return nil
}

// Flip turns the board round for the viewer.
func (s *Sandbox) Flip() { s.b.Flip() }

// Snapshot returns the sandbox's data for the UI.
func (s *Sandbox) Snapshot() SandboxSnapshot {
	return SandboxSnapshot{Active: true, Board: s.b.Snapshot(), CanUndo: s.g.Plies() > 0, First: s.first, Ply: s.g.Plies(), Total: len(s.line), Moves: s.names.clone()}
}
