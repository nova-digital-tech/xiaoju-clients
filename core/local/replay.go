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

// add writes the move m of the position p.
func (n *MoveNames) add(p *rules.Position, m rules.Move) {
	for script := range n {
		text, err := p.Notation(m, rules.Script(script))
		if err != nil {
			text = m.String() // never seen: m is legal in p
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
		at := g.Position()
		if g.Play(m) != nil {
			return nil, rules.ErrIllegalMove
		}
		r.names.add(at, m)
	}
	r.b = board.NewXiangqi(start, g, false, false)
	r.Jump(0)
	return r, nil
}

// Jump shows the position after the first n moves; n is clamped to the
// game.
func (r *Replay) Jump(n int) {
	goTo(r.g, r.moves, n)
	r.b.Update()
}

// goTo brings g to the position after the first n of moves, n clamped to them.
// Every one of the moves has been played on g before.
func goTo(g *rules.Game, moves []rules.Move, n int) {
	n = min(max(n, 0), len(moves))
	for g.Plies() > n {
		_ = g.Undo() // never fails: Plies() > 0
	}
	for g.Plies() < n {
		_ = g.Play(moves[g.Plies()])
	}
}

// Step shows the position d moves on from that shown, back for a negative d.
func (r *Replay) Step(d int) { r.Jump(r.g.Plies() + d) }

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
