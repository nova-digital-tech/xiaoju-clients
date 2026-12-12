package engine

import "github.com/nova-digital-tech/xiaoju-core/rules"

// Static evaluation: material plus a positional bonus per piece and square.
// The tables follow simple rules rather than tuning, which is enough to beat
// beginners.

// pieceValue is the material value of each kind, in hundredths of a pawn.
var pieceValue = [...]int{rules.NoKind: 0, rules.King: 0, rules.Advisor: 200, rules.Bishop: 200,
	rules.Knight: 400, rules.Rook: 900, rules.Cannon: 450, rules.Pawn: 100}

var (
	knightRankBonus = [rules.Ranks]int{-20, -5, 5, 15, 20, 25, 30, 30, 20, 5}
	rookRankBonus   = [rules.Ranks]int{0, 5, 5, 5, 5, 10, 10, 15, 10, 10}
	cannonRankBonus = [rules.Ranks]int{0, 5, 10, 5, 5, 5, 5, 5, 10, 10}
	pawnAdvance     = [rules.Ranks]int{0, 0, 0, 0, 10, 110, 130, 150, 150, 60}
)

// positional is the bonus of a red piece on a file and rank; rank 0 is Red's
// back rank.
func positional(k rules.Kind, file, rank int) int {
	center := 4 - abs(file-4) // 0 on the edge files, 4 on the middle one
	switch k {
	case rules.King:
		bonus := -10 * rank
		if file == 4 {
			bonus += 5
		}
		return bonus
	case rules.Advisor:
		if file == 4 {
			return 10
		}
	case rules.Bishop:
		if rank == 2 {
			switch file {
			case 4:
				return 10
			case 0, 8:
				return -5
			}
		}
	case rules.Knight:
		return knightRankBonus[rank] + 8*center
	case rules.Rook:
		return rookRankBonus[rank] + 3*center
	case rules.Cannon:
		if file == 4 {
			return cannonRankBonus[rank] + 10
		}
		return cannonRankBonus[rank] + 2*center
	case rules.Pawn:
		// A pawn roughly doubles in value across the river, is strongest near
		// the enemy palace, and loses value on the last rank.
		bonus := pawnAdvance[rank]
		if rank >= 6 && rank <= 8 {
			bonus += 8 * center
		}
		if rank <= 4 && file == 4 {
			bonus += 5
		}
		return bonus
	}
	return 0
}

// scoreTable[color][kind][square] is a piece's value from Red's point of
// view; Black's entries are Red's mirrored and negated.
var scoreTable [2][8][rules.Squares]int

func init() {
	for k := rules.King; k <= rules.Pawn; k++ {
		for rank := range rules.Ranks {
			for file := range rules.Files {
				v := pieceValue[k] + positional(k, file, rank)
				scoreTable[rules.Red][k][rules.NewSquare(file, rank)] = v
				scoreTable[rules.Black][k][rules.NewSquare(file, rules.Ranks-1-rank)] = -v
			}
		}
	}
}

// board is what evaluation and hashing read: a rules.Game or rules.Position.
type board interface {
	PieceAt(rules.Square) rules.Piece
	SideToMove() rules.Color
}

// evaluate scores a position for the side to move.
func evaluate(p board) int {
	score := 0
	for s := range rules.Square(rules.Squares) {
		if pc := p.PieceAt(s); pc.Kind != rules.NoKind {
			score += scoreTable[pc.Color][pc.Kind][s]
		}
	}
	if p.SideToMove() == rules.Black {
		return -score
	}
	return score
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
