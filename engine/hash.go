package engine

import (
	"math/rand/v2"

	"github.com/nova-digital-tech/xiaoju-core/rules"
)

// Zobrist hashing: a position's hash is the XOR of a key per piece and
// square, and of sideKey when Black is to move.
var (
	pieceKeys [2][8][rules.Squares]uint64
	sideKey   uint64
)

func init() {
	rng := rand.New(rand.NewPCG(1, 2)) // fixed, so hashes are the same on every run
	for c := range pieceKeys {
		for k := range pieceKeys[c] {
			for s := range pieceKeys[c][k] {
				pieceKeys[c][k][s] = rng.Uint64()
			}
		}
	}
	sideKey = rng.Uint64()
}

func hashOf(p board) uint64 {
	var h uint64
	for s := range rules.Square(rules.Squares) {
		if pc := p.PieceAt(s); pc.Kind != rules.NoKind {
			h ^= pieceKeys[pc.Color][pc.Kind][s]
		}
	}
	if p.SideToMove() == rules.Black {
		h ^= sideKey
	}
	return h
}

// hashAfter returns the hash of the position after m, given p and its hash h.
func hashAfter(p board, h uint64, m rules.Move) uint64 {
	pc := p.PieceAt(m.From)
	h ^= pieceKeys[pc.Color][pc.Kind][m.From] ^ pieceKeys[pc.Color][pc.Kind][m.To] ^ sideKey
	if v := p.PieceAt(m.To); v.Kind != rules.NoKind {
		h ^= pieceKeys[v.Color][v.Kind][m.To]
	}
	return h
}

// The transposition table is direct-mapped and always replaces. It holds
// the best move of a position, to be searched first.
const ttSize = 1 << 16

type ttEntry struct {
	key  uint64
	move rules.Move
	gen  uint32 // the search that wrote the entry; it fits where the padding was
}
