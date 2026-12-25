package board

import (
	"encoding/json"
	"os"
	"slices"
	"testing"

	"github.com/nova-digital-tech/xiaoju-core/rules"
	"github.com/nova-digital-tech/xiaoju-core/rules/jieqi"
)

func sq(t *testing.T, text string) rules.Square {
	t.Helper()
	s, err := rules.ParseSquare(text)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func mv(t *testing.T, text string) rules.Move {
	t.Helper()
	m, err := rules.ParseMove(text)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// xiangqi starts a game from fen with perpetual check forbidden, plays moves
// and returns it with a board for the given sides.
func xiangqi(t *testing.T, fen string, red, black bool, moves ...string) (*rules.Game, *Board) {
	t.Helper()
	g, err := rules.NewGame(fen, rules.Options{PerpetualCheck: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range moves {
		if err := g.Play(mv(t, m)); err != nil {
			t.Fatalf("play %s: %v", m, err)
		}
	}
	return g, NewXiangqi(fen, g, red, black)
}

type targetCase struct {
	Name      string   `json:"name"`
	Jieqi     bool     `json:"jieqi"`
	FEN       string   `json:"fen"`
	Moves     []string `json:"moves"`
	Forbidden []string `json:"forbidden"`
}

// After selecting each of the side to move's pieces, the squares shown are
// the rule package's legal moves from it.
func TestTargetsAreLegalMoves(t *testing.T) {
	data, err := os.ReadFile("testdata/targets.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []targetCase
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			var b *Board
			var legal []rules.Move
			var fen string
			if c.Jieqi {
				g, err := jieqi.NewVisibleGame(c.FEN, jieqi.RedViewer)
				if err != nil {
					t.Fatal(err)
				}
				b, legal = NewJieqi(g, true, false), g.LegalMoves()
			} else {
				g, xb := xiangqi(t, c.FEN, true, true, c.Moves...)
				b, legal, fen = xb, g.LegalMoves(), g.FEN()
			}
			// A forbidden move must be legal in the position itself, so that
			// only the game's perpetual-check rule leaves it out.
			for _, f := range c.Forbidden {
				p, err := rules.ParseFEN(fen)
				if err != nil {
					t.Fatal(err)
				}
				if !p.IsLegal(mv(t, f)) {
					t.Fatalf("forbidden %s is not legal in the position; the case proves nothing", f)
				}
			}
			selected := 0
			for i := range rules.Squares {
				s := rules.Square(i)
				cell := b.Snapshot().Squares[s]
				if cell.Empty() || cell.Piece.Color != b.Snapshot().Turn {
					continue
				}
				if _, ok := b.Tap(s); ok {
					t.Fatalf("tap %v returned a move", s)
				}
				var want []rules.Square
				for _, m := range legal {
					if m.From == s {
						want = append(want, m.To)
					}
				}
				snap := b.Snapshot()
				if snap.Selected != s || !sameSquares(snap.Targets, want) {
					t.Fatalf("select %v: selected %v targets %v, want %v", s, snap.Selected, snap.Targets, want)
				}
				for _, f := range c.Forbidden {
					if m := mv(t, f); m.From == s && slices.Contains(snap.Targets, m.To) {
						t.Fatalf("forbidden %s is shown", f)
					}
				}
				b.Clear()
				selected++
			}
			if selected == 0 {
				t.Fatal("no piece selected")
			}
		})
	}
}

func sameSquares(a, b []rules.Square) bool {
	a, b = slices.Clone(a), slices.Clone(b)
	slices.Sort(a)
	slices.Sort(b)
	return slices.Equal(a, b)
}

func TestTaps(t *testing.T) {
	_, b := xiangqi(t, rules.StartFEN, true, false)

	// An opponent's piece with nothing selected.
	if _, ok := b.Tap(sq(t, "b9")); ok || b.Snapshot().Selected != NoSquare {
		t.Fatal("opponent's piece selected")
	}
	// An empty square with nothing selected.
	if _, ok := b.Tap(sq(t, "e4")); ok || b.Snapshot().Selected != NoSquare {
		t.Fatal("empty square selected")
	}
	// Own piece, then the same piece again.
	b.Tap(sq(t, "h2"))
	if b.Snapshot().Selected != sq(t, "h2") {
		t.Fatal("own piece not selected")
	}
	b.Tap(sq(t, "h2"))
	if s := b.Snapshot(); s.Selected != NoSquare || s.Targets != nil {
		t.Fatal("second tap did not clear")
	}
	// Own piece, then another own piece: the selection moves.
	b.Tap(sq(t, "h2"))
	b.Tap(sq(t, "b2"))
	if b.Snapshot().Selected != sq(t, "b2") {
		t.Fatal("selection did not move")
	}
	// Selected, then an empty square it cannot reach: refused, still selected.
	b.Tap(sq(t, "h2"))
	if _, ok := b.Tap(sq(t, "a5")); ok || b.Snapshot().Selected != sq(t, "h2") || b.Snapshot().Refused != 1 || b.Snapshot().KingBound {
		t.Fatalf("unreachable empty square: %+v", b.Snapshot())
	}
	// Selected, then an opponent's piece it cannot take: refused too.
	if _, ok := b.Tap(sq(t, "a9")); ok || b.Snapshot().Selected != sq(t, "h2") || b.Snapshot().Refused != 2 {
		t.Fatal("untakeable opponent's piece was not refused")
	}
	// Selected, then an opponent's piece it can take: the capture.
	if m, ok := b.Tap(sq(t, "h9")); !ok || m != mv(t, "h2h9") || b.Snapshot().Selected != NoSquare {
		t.Fatalf("capture = %v %v", m, ok)
	}
	// Selected, then a target square: the move.
	b.Tap(sq(t, "h2"))
	if m, ok := b.Tap(sq(t, "e2")); !ok || m != mv(t, "h2e2") {
		t.Fatalf("move = %v %v", m, ok)
	}
	// Off the board: cleared, and nothing refused.
	b.Tap(sq(t, "b2"))
	if _, ok := b.Tap(NoSquare); ok || b.Snapshot().Selected != NoSquare || b.Snapshot().Refused != 2 {
		t.Fatal("off the board did not just clear")
	}
}

func TestTapRefusedForTheKing(t *testing.T) {
	// Black is in check from the rook, and the elephant cannot answer it.
	g, err := rules.NewGame("2b1k4/9/9/9/9/9/9/9/4R4/3K5 b - - 0 1", rules.Options{})
	if err != nil {
		t.Fatal(err)
	}
	b := NewXiangqi(g.FEN(), g, true, true)
	b.Tap(sq(t, "c9"))
	b.Tap(sq(t, "a7"))
	if s := b.Snapshot(); s.Selected != sq(t, "c9") || s.Refused != 1 || !s.KingBound {
		t.Fatalf("elephant in check: %v %d %v", s.Selected, s.Refused, s.KingBound)
	}
}

func TestNotOnesTurn(t *testing.T) {
	g, b := xiangqi(t, rules.StartFEN, true, false)
	b.Tap(sq(t, "h2"))
	if err := g.Play(mv(t, "h2e2")); err != nil {
		t.Fatal(err)
	}
	b.Update()
	for _, s := range []string{"b9", "e0", "e4"} {
		if _, ok := b.Tap(sq(t, s)); ok || b.Snapshot().Selected != NoSquare {
			t.Fatalf("tap %s on Black's turn selected or moved", s)
		}
	}
	if b.Snapshot().CanMove {
		t.Fatal("CanMove on Black's turn")
	}
	// A spectator or replay board never selects.
	_, none := xiangqi(t, rules.StartFEN, false, false)
	if none.Tap(sq(t, "h2")); none.Snapshot().Selected != NoSquare {
		t.Fatal("replay board selected")
	}
}

func TestGameOverSelectsNothing(t *testing.T) {
	_, b := xiangqi(t, rules.StartFEN, true, true)
	g := b.g.(*rules.Game)
	g.Resign(rules.Black)
	b.Update()
	if b.Tap(sq(t, "h2")); b.Snapshot().Selected != NoSquare || b.Snapshot().CanMove {
		t.Fatal("selected after the end")
	}
}

func TestUpdate(t *testing.T) {
	g, b := xiangqi(t, "3k5/9/9/9/p8/9/9/9/9/R4K3 w - - 0 1", true, true)
	play := func(m string) {
		t.Helper()
		b.Tap(mv(t, m).From)
		if err := g.Play(mv(t, m)); err != nil {
			t.Fatal(err)
		}
		b.Update()
		if s := b.Snapshot(); s.Selected != NoSquare || !s.HasLast || s.LastMove != mv(t, m) {
			t.Fatalf("%s: snapshot %+v", m, s)
		}
	}
	play("a0a5")
	play("d9d8")
	play("a5d5")
	if s := b.Snapshot(); !s.InCheck || !slices.Equal(s.Captured, []Cell{{Piece: rules.Piece{Kind: rules.Pawn, Color: rules.Black}}}) {
		t.Fatalf("snapshot %+v", s)
	}
	for range 3 {
		if err := g.Undo(); err != nil {
			t.Fatal(err)
		}
	}
	b.Update()
	if s := b.Snapshot(); s.HasLast || s.Captured != nil || s.InCheck {
		t.Fatalf("after undo %+v", s)
	}

	g, b = xiangqi(t, "3k5/1R7/9/9/9/9/9/9/9/R3K4 w - - 0 1", true, true)
	play("a0a9")
	if s := b.Snapshot(); !s.Status.Over || s.Status.Reason != rules.ReasonCheckmate || s.CanMove {
		t.Fatalf("mate snapshot %+v", s.Status)
	}
	if b.Snapshot().Lost {
		t.Error("a user who plays both sides lost")
	}
	_, b = xiangqi(t, "3k5/1R7/9/9/9/9/9/9/9/R3K4 w - - 0 1", false, true, "a0a9")
	if !b.Snapshot().Lost {
		t.Error("the user checkmated did not lose")
	}
}

func TestHandicapCapturesOnlyWhatWasTaken(t *testing.T) {
	start, err := rules.HandicapStart(sq(t, "b0"))
	if err != nil {
		t.Fatal(err)
	}
	_, b := xiangqi(t, start.FEN(), true, true, "h2h9")
	b.Update()
	if c := b.Snapshot().Captured; len(c) != 1 || c[0].Piece != (rules.Piece{Kind: rules.Knight, Color: rules.Black}) {
		t.Fatalf("captured %v", c)
	}
}

func TestJieqiMasked(t *testing.T) {
	g, err := jieqi.NewVisibleGame("xxxxkxxxx/9/1x5x1/x1x1x1x1x/9/9/X1X1X1X1X/1X5X1/9/XXXXKXXXX w - - 0 1", jieqi.BlackViewer)
	if err != nil {
		t.Fatal(err)
	}
	b := NewJieqi(g, false, true)
	s := b.Snapshot()
	if c := s.Squares[sq(t, "a0")]; !c.Dark || c.Piece.Color != rules.Red || c.Piece.Kind != rules.NoKind || c.Empty() {
		t.Fatalf("a0 = %+v", c)
	}
	if c := s.Squares[sq(t, "e0")]; c.Dark || c.Piece.Kind != rules.King {
		t.Fatalf("e0 = %+v", c)
	}
	if !s.Squares[sq(t, "e4")].Empty() || s.CanMove {
		t.Fatal("e4 not empty, or Black may move on Red's turn")
	}
	// Red's cannon-square piece turns out a rook and moves; Black's turn.
	if err := g.Play(mv(t, "b2b9"), rules.Rook, jieqi.Capture{Piece: rules.Piece{Color: rules.Black}, Dark: true}); err != nil {
		t.Fatal(err)
	}
	b.Update()
	s = b.Snapshot()
	if c := s.Squares[sq(t, "b9")]; c.Dark || c.Piece != (rules.Piece{Kind: rules.Rook, Color: rules.Red}) {
		t.Fatalf("b9 = %+v", c)
	}
	if !slices.Equal(s.Captured, []Cell{{Piece: rules.Piece{Color: rules.Black}, Dark: true}}) || !s.CanMove {
		t.Fatalf("snapshot %+v", s)
	}
	b.Tap(sq(t, "a9"))
	if b.Snapshot().Selected != sq(t, "a9") {
		t.Fatal("own dark piece not selected")
	}
}

// Perpetual check is forbidden in jieqi as in xiangqi: the move that would make
// it is not offered, though it is legal in the position itself.
func TestJieqiPerpetualCheck(t *testing.T) {
	g, err := jieqi.NewVisibleGame("4k4/9/9/8x/9/9/8X/9/R8/5K3 w - - 0 1", jieqi.RedViewer)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range []string{"a1a9", "e9e8", "a9a8", "e8e9", "a8a9", "e9e8", "a9a8", "e8e9"} {
		if err := g.Play(mv(t, m), rules.NoKind, jieqi.Capture{}); err != nil {
			t.Fatalf("%s: %v", m, err)
		}
	}
	p, err := jieqi.ParseFEN(g.FEN())
	if err != nil || !p.IsLegal(mv(t, "a8a9")) {
		t.Fatalf("a8a9 is not legal in the position (%v); the test proves nothing", err)
	}
	b := NewJieqi(g, true, false)
	b.Tap(sq(t, "a8"))
	if s := b.Snapshot(); slices.Contains(s.Targets, sq(t, "a9")) || !slices.Contains(s.Targets, sq(t, "a7")) {
		t.Fatalf("targets %v: want a7 and not a9", s.Targets)
	}
}

func TestClone(t *testing.T) {
	_, b := xiangqi(t, rules.StartFEN, true, true, "h2h9")
	b.Update()
	b.Tap(sq(t, "i9"))
	s := b.Snapshot()
	c := s.Clone()
	c.Targets[0], c.Captured[0], c.Squares[0] = 99, Cell{}, Cell{}
	if s.Targets[0] == 99 || s.Captured[0].Empty() || s.Squares[0].Empty() {
		t.Fatal("clone shares data")
	}
}

func TestViewCoordinates(t *testing.T) {
	for _, c := range []struct {
		sq       string
		flipped  bool
		col, row int
	}{
		{"a0", false, 0, 9}, {"i9", false, 8, 0}, {"e4", false, 4, 5},
		{"a0", true, 8, 0}, {"i9", true, 0, 9}, {"e4", true, 4, 4},
	} {
		s := sq(t, c.sq)
		if col, row := ToView(s, c.flipped); col != c.col || row != c.row {
			t.Errorf("ToView(%s, %v) = %d,%d", c.sq, c.flipped, col, row)
		}
		if got := FromView(c.col, c.row, c.flipped); got != s {
			t.Errorf("FromView(%d,%d,%v) = %v", c.col, c.row, c.flipped, got)
		}
	}
	for _, f := range []bool{false, true} {
		for i := range rules.Squares {
			col, row := ToView(rules.Square(i), f)
			if FromView(col, row, f) != rules.Square(i) {
				t.Fatalf("round trip of %d", i)
			}
		}
		for _, p := range [][2]int{{-1, 0}, {9, 0}, {0, -1}, {0, 10}} {
			if FromView(p[0], p[1], f) != NoSquare {
				t.Fatalf("FromView%v on the board", p)
			}
		}
	}
	_, b := xiangqi(t, rules.StartFEN, true, true)
	b.Flip()
	if !b.Snapshot().Flipped {
		t.Fatal("not flipped")
	}
}

// Each move is called by its piece, colour and motion; a dark jieqi piece by
// the piece it moves as; anything but one move forward calls nothing.
func TestCalls(t *testing.T) {
	R, B := rules.Red, rules.Black
	for _, c := range []struct {
		fen, move string
		want      Call
	}{
		{rules.StartFEN, "a0a1", Call{rules.Rook, R, Out}},
		{rules.StartFEN, "b0c2", Call{rules.Knight, R, Out}},
		{rules.StartFEN, "h2e2", Call{rules.Cannon, R, Center}},
		{rules.StartFEN, "h2g2", Call{rules.Cannon, R, Across}},
		{rules.StartFEN, "h2h6", Call{rules.Cannon, R, Advance}},
		{rules.StartFEN, "h2h1", Call{rules.Cannon, R, Retreat}},
		{rules.StartFEN, "h2h9", Call{rules.Knight, B, Capture}},
		{rules.StartFEN, "c3c4", Call{rules.Pawn, R, Advance}},
		{rules.StartFEN, "c0e2", Call{rules.Bishop, R, Advance}},
		{rules.StartFEN, "d0e1", Call{rules.Advisor, R, Advance}},
		{rules.StartFEN, "e0e1", Call{rules.King, R, Advance}},
		{"rnbakabnr/9/1c5c1/p1p1p1p1p/9/9/P1P1P1P1P/1C5C1/9/RNBAKABNR b - - 0 1", "c6c5", Call{rules.Pawn, B, Advance}},
		{"rnbakabnr/9/1c5c1/p1p1p1p1p/9/9/P1P1P1P1P/1C5C1/9/RNBAKABNR b - - 0 1", "a9a8", Call{rules.Rook, B, Out}},
		{"3k5/9/9/9/9/9/9/9/R8/4K4 w - - 0 1", "a1a5", Call{rules.Rook, R, Advance}},
		{"3k5/9/9/9/9/R8/9/9/9/4K4 w - - 0 1", "a4c4", Call{rules.Rook, R, Across}},
		{"3k5/9/9/9/9/R8/9/9/9/4K4 w - - 0 1", "a4a1", Call{rules.Rook, R, Retreat}},
		{"3k5/4a4/9/9/9/9/9/9/R8/4K4 b - - 0 1", "e8f9", Call{rules.Advisor, B, Retreat}},
		{"3k5/9/9/9/2P6/9/9/9/9/4K4 w - - 0 1", "c5d5", Call{rules.Pawn, R, Across}},
	} {
		g, b := xiangqi(t, c.fen, true, true)
		if b.Snapshot().Call != (Call{}) {
			t.Fatalf("%s: a new board calls %+v", c.move, b.Snapshot().Call)
		}
		if err := g.Play(mv(t, c.move)); err != nil {
			t.Fatalf("%s: %v", c.move, err)
		}
		b.Update()
		if got := b.Snapshot().Call; got != c.want {
			t.Errorf("%s: call %+v, want %+v", c.move, got, c.want)
		}
		if err := g.Undo(); err != nil {
			t.Fatal(err)
		}
		b.Update()
		if got := b.Snapshot().Call; got != (Call{}) {
			t.Errorf("%s undone: call %+v", c.move, got)
		}
	}

	g, err := jieqi.NewVisibleGame("xxxxkxxxx/9/1x5x1/x1x1x1x1x/9/9/X1X1X1X1X/1X5X1/9/XXXXKXXXX w - - 0 1", jieqi.RedViewer)
	if err != nil {
		t.Fatal(err)
	}
	b := NewJieqi(g, true, false)
	// The dark piece on Red's cannon square moves as a cannon, to the middle
	// file, and turns out a rook.
	if err := g.Play(mv(t, "b2e2"), rules.Rook, jieqi.Capture{}); err != nil {
		t.Fatal(err)
	}
	b.Update()
	if got := b.Snapshot().Call; got != (Call{rules.Cannon, R, Center}) {
		t.Errorf("dark piece: call %+v", got)
	}
}
