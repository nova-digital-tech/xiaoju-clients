package engine

import "github.com/nova-digital-tech/xiaoju-core/rules"

// mateIn reports whether the side to move in g can force checkmate within n
// of its own moves, by brute force over the rule package.
func mateIn(g *rules.Game, n int) bool {
	for _, m := range g.LegalMoves() {
		if g.Play(m) != nil {
			continue
		}
		ok := false
		if st := g.Status(); st.Over {
			ok = !st.Drawn && st.Winner != g.SideToMove()
		} else if n > 1 {
			ok = true
			for _, r := range g.LegalMoves() {
				if g.Play(r) != nil {
					continue
				}
				st := g.Status()
				good := st.Over && !st.Drawn && st.Winner != g.SideToMove() || !st.Over && mateIn(g, n-1)
				_ = g.Undo()
				if !good {
					ok = false
					break
				}
			}
		}
		_ = g.Undo()
		if ok {
			return true
		}
	}
	return false
}
