// Package engine is the computer opponent of local xiangqi games: given a
// game and a strength it returns a move. It is a small iterative-deepening
// alpha-beta search with quiescence search. It plays every line on a
// rules.Game, so the rule package decides which moves exist and how every
// line ends: perpetual check, repetition, the no-capture and step limits.
//
// The search runs in the caller's goroutine. The core runs it on its own
// goroutine and cancels the context to stop it, for example on undo or
// restart.
package engine

import (
	"context"
	"errors"
	"math/rand/v2"
	"sync"
	"time"

	"github.com/nova-digital-tech/xiaoju-core/rules"
)

// MaxDepth is the largest strength Search accepts.
const MaxDepth = 16

// StopLatency is the longest Search takes to return once its context is
// done. Every node checks the context, and a node costs microseconds.
const StopLatency = 20 * time.Millisecond

// variety is how far below the best score, in hundredths of a pawn, a root
// move may score and still be chosen. It makes games differ by seed.
const variety = 20

const (
	mateScore = 30000
	infinite  = 32000
	maxPly    = 64
	mateBound = mateScore - maxPly // scores beyond this mean a forced result
)

// Request is a game to move in.
type Request struct {
	// Start is the FEN the game started from.
	Start string
	// Moves are the moves played since. They let the engine apply the
	// perpetual-check rule and see repetitions.
	Moves []rules.Move
	// Depth is the strength: how many plies the search looks ahead, 1 to
	// MaxDepth.
	Depth int
	// Seed picks among moves of nearly equal score. The same request gives
	// the same move.
	Seed uint64
}

// Errors of Search.
var (
	// ErrDepth: Depth is outside 1 to MaxDepth.
	ErrDepth = errors.New("engine: depth out of range")
	// ErrNoMove: the game is over, so there is no move to make.
	ErrNoMove = errors.New("engine: no move to make")
)

// Search returns the move for the side to move. The move is one the game
// accepts, the perpetual-check rule included. It returns the errors of
// rules.NewGame and Game.Play for a bad start or move, ErrDepth and ErrNoMove.
//
// When ctx is done before the search ends, Search returns within StopLatency
// with the best move found so far, which is still a move the game accepts.
func Search(ctx context.Context, req Request) (rules.Move, error) {
	if req.Depth < 1 || req.Depth > MaxDepth {
		return rules.Move{}, ErrDepth
	}
	game, err := rules.NewGame(req.Start, rules.Options{PerpetualCheck: true})
	if err != nil {
		return rules.Move{}, err
	}
	for _, m := range req.Moves {
		if err := game.Play(m); err != nil {
			return rules.Move{}, err
		}
	}
	// The game's legal moves leave out those the perpetual-check rule forbids.
	root := game.LegalMoves()
	if len(root) == 0 {
		return rules.Move{}, ErrNoMove
	}
	s := takeSearcher(game, ctx.Done())
	// Search runs in this goroutine alone, so when it returns, stopped or not,
	// nothing reads the searcher any more.
	defer s.release()
	h := hashOf(game)
	best, score, depth := root[0], 0, 0
	for d := 1; d <= req.Depth; d++ {
		m, sc, ok := s.searchRoot(h, root, d)
		if !ok {
			break
		}
		best, score, depth = m, sc, d
		// Search the best move first in the next iteration.
		for i := range root {
			if root[i] == m {
				copy(root[1:i+1], root[:i])
				root[0] = m
				break
			}
		}
		if score >= mateBound || score <= -mateBound {
			break // the outcome is decided; looking deeper changes nothing
		}
	}
	if depth == 0 || s.stopped() || score >= mateBound || score <= -mateBound {
		return best, nil
	}
	return s.pickWithinMargin(h, root, depth, score, rand.New(rand.NewPCG(req.Seed, 0))), nil
}

type searcher struct {
	// g is the game searched; every line is played on it and taken back.
	g       *rules.Game
	done    <-chan struct{}
	aborted bool
	// tt is kept from one search to the next, and gen says which entries are
	// this search's own: what an earlier search wrote is never read.
	tt      []ttEntry
	gen     uint32
	killers [maxPly][2]rules.Move
	// moves[ply] is the room for the moves of the node at ply, kept from node
	// to node. A node's moves are in use until it returns, and the nodes below
	// it are at other plies.
	moves [maxPly][]rules.Move
}

// spare is the searcher of the last search that ended, for the next to use:
// one at most, so searches that run at the same time each make their own and
// all but one are let go. A searcher is about one mebibyte, nearly all of it
// the table.
var spare struct {
	sync.Mutex
	s *searcher
}

// takeSearcher returns a searcher for one search of game: the spare one, as
// good as new, or a new one.
func takeSearcher(game *rules.Game, done <-chan struct{}) *searcher {
	spare.Lock()
	s := spare.s
	spare.s = nil
	spare.Unlock()
	if s == nil {
		s = &searcher{tt: make([]ttEntry, ttSize)}
	}
	s.g, s.done, s.aborted = game, done, false
	s.killers = [maxPly][2]rules.Move{}
	s.gen++
	if s.gen == 0 { // every number has been used: start over with an empty table
		clear(s.tt)
		s.gen = 1
	}
	return s
}

// release hands the searcher over to the next search. Nothing may use it
// afterwards.
func (s *searcher) release() {
	s.g, s.done = nil, nil
	spare.Lock()
	spare.s = s
	spare.Unlock()
}

// legalMoves returns the moves of the game's current position, the node at
// ply, in the searcher's room for that ply.
func (s *searcher) legalMoves(ply int) []rules.Move {
	moves := s.g.AppendLegalMoves(s.moves[ply][:0])
	s.moves[ply] = moves // keeps the room when the list grew
	return moves
}

func (s *searcher) stopped() bool {
	if !s.aborted {
		select {
		case <-s.done:
			s.aborted = true
		default:
		}
	}
	return s.aborted
}

// searchRoot searches every root move to depth and returns the best one and
// its score; ok is false when the search was stopped before it finished.
func (s *searcher) searchRoot(h uint64, root []rules.Move, depth int) (best rules.Move, score int, ok bool) {
	alpha := -infinite
	for _, m := range root {
		sc, ok := s.child(h, m, depth-1, alpha, infinite, 1)
		if s.stopped() {
			return best, 0, false
		}
		if ok && sc > alpha {
			alpha, best = sc, m
		}
	}
	return best, alpha, true
}

// pickWithinMargin picks, with rng, one of the root moves that score within
// variety of the best. A stop ends the choice among the moves found so far.
func (s *searcher) pickWithinMargin(h uint64, root []rules.Move, depth, best int, rng *rand.Rand) rules.Move {
	threshold := best - variety
	candidates := root[:1:1]
	for _, m := range root[1:] {
		// Null-window test: is this move worth at least threshold?
		sc, ok := s.child(h, m, depth-1, threshold-1, threshold, 1)
		if s.stopped() {
			break
		}
		if ok && sc >= threshold {
			candidates = append(candidates, m)
		}
	}
	return candidates[rng.IntN(len(candidates))]
}

// play plays m, searches the position it gives with the window alpha, beta
// of the side that played it, and takes it back. It returns the score for
// that side; ok is false when the game refuses the move. quiet selects the
// quiescence search.
func (s *searcher) play(h uint64, m rules.Move, quiet bool, depth, alpha, beta, ply int) (int, bool) {
	next := hashAfter(s.g, h, m)
	if s.g.Play(m) != nil {
		return 0, false
	}
	var sc int
	if quiet {
		sc = -s.quiesce(next, -beta, -alpha, ply)
	} else {
		sc = -s.negamax(next, depth, -beta, -alpha, ply)
	}
	_ = s.g.Undo() // Play accepted the move, so there is one to take back
	return sc, true
}

func (s *searcher) child(h uint64, m rules.Move, depth, alpha, beta, ply int) (int, bool) {
	return s.play(h, m, false, depth, alpha, beta, ply)
}

// over returns the score of a finished game for the side to move, from the
// rule package's verdict: a draw is 0, and every other end is a loss for the
// side to move, sooner being worse.
func (s *searcher) over(ply int) (int, bool) {
	st := s.g.Status()
	switch {
	case !st.Over:
		return 0, false
	case st.Drawn:
		return 0, true
	}
	return -mateScore + ply, true
}

func (s *searcher) negamax(h uint64, depth, alpha, beta, ply int) int {
	if s.stopped() {
		return 0
	}
	if sc, ok := s.over(ply); ok {
		return sc
	}
	if ply >= maxPly-1 {
		return evaluate(s.g)
	}
	if s.g.InCheck() {
		depth++ // look one move further when in check
	}
	if depth <= 0 {
		return s.quiesce(h, alpha, beta, ply)
	}

	// The table only suggests which move to search first. Scores depend on
	// the game's history (repetitions, the counters), so none is reused.
	e := &s.tt[h&(ttSize-1)]
	var ttMove rules.Move
	if e.key == h && e.gen == s.gen {
		ttMove = e.move
	}
	moves := s.legalMoves(ply)
	s.order(moves, ttMove, ply)
	best, bestMove := -infinite, rules.Move{}
	for _, m := range moves {
		capture := s.g.PieceAt(m.To).Kind != rules.NoKind
		sc, ok := s.child(h, m, depth-1, alpha, beta, ply+1)
		if s.aborted {
			return 0
		}
		if !ok {
			continue
		}
		if sc > best {
			best, bestMove = sc, m
			alpha = max(alpha, sc)
		}
		if alpha >= beta {
			if !capture && s.killers[ply][0] != m {
				s.killers[ply] = [2]rules.Move{m, s.killers[ply][0]}
			}
			break
		}
	}
	*e = ttEntry{key: h, move: bestMove, gen: s.gen}
	return best
}

// quiesce searches captures only, until the position is quiet, so that the
// search does not stop in the middle of an exchange.
func (s *searcher) quiesce(h uint64, alpha, beta, ply int) int {
	if s.stopped() {
		return 0
	}
	if sc, ok := s.over(ply); ok {
		return sc
	}
	standPat := evaluate(s.g)
	if ply >= maxPly-1 || standPat >= beta {
		return standPat
	}
	alpha = max(alpha, standPat)
	// The captures among the legal moves, in their order, in the same room.
	captures := s.legalMoves(ply)
	n := 0
	for _, m := range captures {
		if s.g.PieceAt(m.To).Kind != rules.NoKind {
			captures[n] = m
			n++
		}
	}
	captures = captures[:n]
	s.order(captures, rules.Move{}, ply)
	best := standPat
	for _, m := range captures {
		sc, ok := s.play(h, m, true, 0, alpha, beta, ply+1)
		if s.aborted {
			return 0
		}
		if !ok {
			continue
		}
		if sc > best {
			best = sc
			alpha = max(alpha, sc)
		}
		if alpha >= beta {
			break
		}
	}
	return best
}

// order sorts moves best first: the table's move, captures by most valuable
// victim then least valuable attacker, killers, then the rest in place.
func (s *searcher) order(moves []rules.Move, ttMove rules.Move, ply int) {
	key := func(m rules.Move) int {
		switch victim := s.g.PieceAt(m.To).Kind; {
		case m == ttMove:
			return 1 << 30
		case victim != rules.NoKind:
			attacker := pieceValue[s.g.PieceAt(m.From).Kind]
			if attacker == 0 {
				attacker = 1000 // the king counts as the most valuable attacker
			}
			return 1<<28 + pieceValue[victim]*16 - attacker
		case m == s.killers[ply][0]:
			return 1<<26 + 1
		case m == s.killers[ply][1]:
			return 1 << 26
		}
		return 0
	}
	// Insertion sort: lists are short and the order must be stable for the
	// result to depend on nothing but the request.
	for i := 1; i < len(moves); i++ {
		for j := i; j > 0 && key(moves[j]) > key(moves[j-1]); j-- {
			moves[j], moves[j-1] = moves[j-1], moves[j]
		}
	}
}

// dropWorkspace forgets what searches keep for the next one; the tests use it
// to measure a first search.
func dropWorkspace() {
	spare.Lock()
	spare.s = nil
	spare.Unlock()
}
