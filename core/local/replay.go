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
}

// Clone returns a copy that shares nothing with s.
func (s ReplaySnapshot) Clone() ReplaySnapshot {
	s.Board = s.Board.Clone()
	return s
}

// Replay steps through a recorded xiangqi game, read-only (client doc §6,
// 对局的种类). Its current position can be carried into a sandbox or the
// editor.
type Replay struct {
	moves []rules.Move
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
	for _, m := range moves {
		if g.Play(m) != nil {
			return nil, rules.ErrIllegalMove
		}
	}
	r := &Replay{moves: slices.Clone(moves), g: g, b: board.NewXiangqi(start, g, false, false)}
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

// First, Prev, Next and Last move through the game.
func (r *Replay) First() []board.Event { return r.Jump(0) }
func (r *Replay) Prev() []board.Event  { return r.Jump(r.g.Plies() - 1) }
func (r *Replay) Next() []board.Event  { return r.Jump(r.g.Plies() + 1) }
func (r *Replay) Last() []board.Event  { return r.Jump(len(r.moves)) }

// Flip turns the board round for the viewer.
func (r *Replay) Flip() { r.b.Flip() }

// Sandbox opens a sandbox on the position shown.
func (r *Replay) Sandbox() (*Sandbox, error) { return NewSandbox(r.g.FEN()) }

// Editor opens the editor on the position shown.
func (r *Replay) Editor() (*Editor, error) { return EditorFrom(r.g.FEN()) }

// Snapshot returns replay's data for the UI.
func (r *Replay) Snapshot() ReplaySnapshot {
	return ReplaySnapshot{Active: true, Board: r.b.Snapshot(), Ply: r.g.Plies(), Total: len(r.moves)}
}
