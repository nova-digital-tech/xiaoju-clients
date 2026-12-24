package local

import (
	"slices"

	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-core/rules"
)

// ReplaySnapshot is replay's data for the UI.
type ReplaySnapshot struct {
	Active bool // a replay is open; the zero ReplaySnapshot means none
	Board  board.Snapshot
	Ply    int // moves played up to the position shown, 0 at the start
	Total  int // moves in the game
	First  rules.Color
	// Moves is every move of the game as written. It is made once and never
	// changes, so the snapshots of a replay share it.
	Moves MoveNames
}

// MoveNames are moves in Chinese notation, by rules.Script.
type MoveNames [2][]string

// add writes the move m of the position fen.
func (n *MoveNames) add(fen string, m rules.Move) {
	p, err := rules.ParseFEN(fen)
	for script := range n {
		text := m.String() // never seen: the position is a game's, and m legal in it
		if err == nil {
			if name, err := p.Notation(m, rules.Script(script)); err == nil {
				text = name
			}
		}
		n[script] = append(n[script], text)
	}
}

// Clone returns a copy that shares nothing with s but Moves.
func (s ReplaySnapshot) Clone() ReplaySnapshot {
	s.Board = s.Board.Clone()
	return s
}

// Replay steps through a recorded xiangqi game, read-only (client doc §6,
// 对局的种类). Its current position can be carried into a sandbox or the
// editor.
type Replay struct {
	moves []rules.Move
	first rules.Color
	names MoveNames
	g     *rules.Game
	b     *board.Board
}

// NewReplay opens the game that started at start and played moves, shown at
// its start. It returns the error of rules.NewGame, or rules.ErrIllegalMove
// when a move cannot be played.
func NewReplay(start string, moves []rules.Move) (*Replay, error) {
	// A recorded move was legal when played; perpetual check is not
	// re-judged here, so no move of a record is refused.
	g, err := rules.NewGame(start, rules.Options{})
	if err != nil {
		return nil, err
	}
	r := &Replay{moves: slices.Clone(moves), first: g.SideToMove(), g: g}
	for _, m := range moves {
		fen := g.FEN()
		if g.Play(m) != nil {
			return nil, rules.ErrIllegalMove
		}
		r.names.add(fen, m)
	}
	r.b = board.NewXiangqi(start, g, false, false)
	r.Jump(0)
	return r, nil
}

// Jump shows the position after the first n moves; n is clamped to the
// game. It returns what the change did when it is one move forward.
func (r *Replay) Jump(n int) []board.Event {
	n = min(max(n, 0), len(r.moves))
	for r.g.Plies() > n {
		_ = r.g.Undo() // never fails: Plies() > 0
	}
	for r.g.Plies() < n {
		_ = r.g.Play(r.moves[r.g.Plies()]) // every move was played in NewReplay
	}
	return r.b.Update()
}

// Step shows the position d moves on from that shown, back for a negative d.
func (r *Replay) Step(d int) []board.Event { return r.Jump(r.g.Plies() + d) }

// First, Prev, Next and Last move through the game.
func (r *Replay) First() []board.Event { return r.Jump(0) }
func (r *Replay) Prev() []board.Event  { return r.Jump(r.g.Plies() - 1) }
func (r *Replay) Next() []board.Event  { return r.Jump(r.g.Plies() + 1) }
func (r *Replay) Last() []board.Event  { return r.Jump(len(r.moves)) }

// Flip turns the board round for the viewer.
func (r *Replay) Flip() { r.b.Flip() }

// Sandbox opens a sandbox on the position shown, turned as the replay is.
func (r *Replay) Sandbox() (*Sandbox, error) {
	s, err := NewSandbox(r.g.FEN())
	if err == nil && r.b.Snapshot().Flipped {
		s.Flip()
	}
	return s, err
}

// Snapshot returns replay's data for the UI.
func (r *Replay) Snapshot() ReplaySnapshot {
	return ReplaySnapshot{Active: true, Board: r.b.Snapshot(), Ply: r.g.Plies(), Total: len(r.moves), First: r.first, Moves: r.names}
}
