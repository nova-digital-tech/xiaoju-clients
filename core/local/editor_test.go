package local

import (
	"testing"

	"github.com/nova-digital-tech/xiaoju-core/rules"
)

// Stands keeps its answers: for every piece and every square they are the
// rule package's, the first time and after, and what Place refuses by on an
// empty board, each time with a SetupError of its own.
func TestStandsIsTheRule(t *testing.T) {
	can := 0
	for round := range 2 { // not yet asked, then kept
		for c := rules.Red; c <= rules.Black; c++ {
			for k := rules.King; k <= rules.Pawn; k++ {
				for s := rules.Square(0); s < rules.Squares; s++ {
					p := rules.Piece{Kind: k, Color: c}
					want, got := stands(p, s), Stands(p, s)
					if (want == nil) != (got == nil) || want != nil && want.Code != got.Code {
						t.Fatalf("round %d, %v on %v: kept %v, the rule says %v", round, p, s, got, want)
					}
					e := &Editor{}
					if placed := e.Place(p, s); placed != (want == nil) {
						t.Fatalf("%v on %v: placed %v, the rule says %v", p, s, placed, want)
					}
					if want != nil && (e.refused == nil || e.refused.Code != want.Code || e.refused == got) {
						t.Fatalf("%v on %v: refused with %v, want a new %v", p, s, e.refused, want)
					}
					if want == nil {
						can++
					}
				}
			}
		}
	}
	// A rook, a knight and a cannon stand anywhere; the others do not.
	if all := 2 * 2 * 3 * int(rules.Squares); can <= all || can >= 2*2*7*int(rules.Squares) {
		t.Errorf("%d answers of yes: the rule refuses nothing, or everything", can)
	}
}

// Stands refuses what is no piece or no square, without asking the rule
// package (which would index its board with it) and without allocating.
func TestStandsRefusesNonsense(t *testing.T) {
	rook := rules.Piece{Kind: rules.Rook, Color: rules.Red}
	for _, c := range []struct {
		p rules.Piece
		s rules.Square
	}{
		{rook, rules.Squares}, {rook, rules.Squares + 30}, {rook, 127}, {rook, -5},
		{rules.Piece{Kind: rules.Rook, Color: rules.Black + 1}, 0},
		{rules.Piece{Kind: rules.Rook, Color: 200}, 0},
		{rules.Piece{Color: rules.Red}, 0}, // no kind
		{rules.Piece{Kind: rules.Pawn + 1, Color: rules.Red}, 0},
		{rules.Piece{Kind: 200, Color: rules.Red}, 0},
		{rules.Piece{Kind: 200, Color: 200}, -1},
	} {
		if err := Stands(c.p, c.s); err == nil || err.Code != SetupFEN {
			t.Errorf("%#v on %d: %v, want refused", c.p, c.s, err)
		}
		if (&Editor{}).Place(c.p, c.s) {
			t.Errorf("%#v on %d: placed", c.p, c.s)
		}
	}
	if n := testing.AllocsPerRun(100, func() {
		Stands(rook, 40)
		Stands(rook, -1)
	}); n != 0 {
		t.Errorf("%v allocations for an answer kept and a refusal", n)
	}
}
