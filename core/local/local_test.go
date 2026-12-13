package local

import (
	"errors"
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"

	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-core/rules"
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

var (
	rK = rules.Piece{Kind: rules.King, Color: rules.Red}
	bK = rules.Piece{Kind: rules.King, Color: rules.Black}
	rA = rules.Piece{Kind: rules.Advisor, Color: rules.Red}
	rB = rules.Piece{Kind: rules.Bishop, Color: rules.Red}
	rR = rules.Piece{Kind: rules.Rook, Color: rules.Red}
	rP = rules.Piece{Kind: rules.Pawn, Color: rules.Red}
	bP = rules.Piece{Kind: rules.Pawn, Color: rules.Black}
)

func TestEditorEdits(t *testing.T) {
	e := NewEditor()
	s := e.Snapshot()
	if s.Squares[sq(t, "e0")] != rK || s.Squares[sq(t, "e9")] != bK || s.Side != rules.Red {
		t.Fatalf("new editor: %v", s)
	}
	if s.Remaining[rules.Red][rules.Rook] != 2 || s.Remaining[rules.Red][rules.King] != 0 || s.Remaining[rules.Black][rules.Pawn] != 5 {
		t.Fatalf("remaining: %v", s.Remaining)
	}
	if !e.Place(rR, sq(t, "a0")) || !e.Place(rR, sq(t, "a1")) {
		t.Fatal("place two rooks")
	}
	if e.Place(rR, sq(t, "a2")) {
		t.Fatal("placed a third rook")
	}
	if e.Place(rA, sq(t, "a0")) || e.Place(rK, sq(t, "d0")) || e.Place(rA, -1) {
		t.Fatal("placed on a taken square, a second king, or off the board")
	}
	if got := e.Snapshot().Remaining[rules.Red][rules.Rook]; got != 0 {
		t.Fatalf("rooks left %d", got)
	}
	if !e.Move(sq(t, "a1"), sq(t, "b5")) || e.Move(sq(t, "a1"), sq(t, "b6")) || e.Move(sq(t, "a0"), sq(t, "b5")) {
		t.Fatal("move")
	}
	if !e.Move(sq(t, "e0"), sq(t, "d0")) {
		t.Fatal("kings can move")
	}
	if e.Remove(sq(t, "d0")) || e.Remove(sq(t, "c3")) || !e.Remove(sq(t, "b5")) {
		t.Fatal("remove")
	}
	e.SetSide(rules.Black)
	if e.Snapshot().Side != rules.Black {
		t.Fatal("side")
	}
	e.Clear()
	s = e.Snapshot()
	for i, p := range s.Squares {
		want := rules.Piece{}
		switch rules.Square(i) {
		case sq(t, "d0"):
			want = rK
		case sq(t, "e9"):
			want = bK
		}
		if p != want {
			t.Fatalf("after clear %v holds %v", rules.Square(i), p)
		}
	}
	e.Standard()
	fen, err := e.Start()
	if err != nil || fen != rules.StartFEN {
		t.Fatalf("standard start: %q %v", fen, err)
	}
	e.Flip()
	if !e.Snapshot().Flipped {
		t.Fatal("flip")
	}
}

func TestEditorFrom(t *testing.T) {
	fen := "3k5/9/9/9/9/9/9/9/4A4/4K4 b - - 0 1"
	e, err := EditorFrom(fen)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := e.Start(); err != nil || got != fen {
		t.Fatalf("%q %v", got, err)
	}
	if _, err := EditorFrom("x"); err == nil {
		t.Fatal("bad FEN accepted")
	}
}

// TestSetupErrors covers every reason of rules.ValidateSetup but a malformed
// FEN, which a board cannot produce.
func TestSetupErrors(t *testing.T) {
	type pc struct {
		at string
		p  rules.Piece
	}
	cases := []struct {
		name   string
		side   rules.Color
		pieces []pc
		code   SetupCode
		marked []string
	}{
		{"king count", rules.Red, []pc{{"e0", rK}, {"d0", rK}, {"e9", bK}}, SetupKingCount, []string{"d0", "e0"}},
		{"king place", rules.Red, []pc{{"e3", rK}, {"e9", bK}}, SetupKingPlace, []string{"e3"}},
		{"piece count", rules.Red, []pc{{"e0", rK}, {"e9", bK}, {"a0", rR}, {"a1", rR}, {"a2", rR}}, SetupPieceCount, []string{"a0", "a1", "a2"}},
		{"advisor place", rules.Red, []pc{{"e0", rK}, {"e9", bK}, {"d0", rA}, {"e2", rA}}, SetupAdvisorPlace, []string{"e2"}},
		{"bishop place", rules.Red, []pc{{"e0", rK}, {"e9", bK}, {"c0", rB}, {"b1", rB}}, SetupBishopPlace, []string{"b1"}},
		{"pawn behind its start", rules.Red, []pc{{"e0", rK}, {"e9", bK}, {"a2", rP}}, SetupPawnPlace, []string{"a2"}},
		{"pawns sharing a file", rules.Red, []pc{{"e0", rK}, {"e9", bK}, {"c3", rP}, {"c4", rP}, {"c6", rP}, {"a6", bP}}, SetupPawnPlace, []string{"c3", "c4"}},
		{"kings facing", rules.Red, []pc{{"e0", rK}, {"e9", bK}}, SetupKingsFacing, []string{"e0", "e9"}},
		{"opponent in check", rules.Red, []pc{{"d0", rK}, {"e9", bK}, {"e5", rR}}, SetupOpponentInCheck, []string{"e9"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var b [rules.Squares]rules.Piece
			for _, p := range c.pieces {
				b[sq(t, p.at)] = p.p
			}
			e := &Editor{board: b, side: c.side}
			_, err := e.Start()
			var se *SetupError
			if !errors.As(err, &se) || se.Code != c.code {
				t.Fatalf("got %v, want %s", err, c.code)
			}
			var want []rules.Square
			for _, m := range c.marked {
				want = append(want, sq(t, m))
			}
			slices.Sort(want)
			if !slices.Equal(se.Squares, want) {
				t.Fatalf("marked %v, want %v", se.Squares, want)
			}
			s := e.Snapshot()
			if s.Error == nil || s.Error.Code != c.code {
				t.Fatalf("snapshot error %v", s.Error)
			}
			s.Error.Squares[0] = 0
			if e.Snapshot().Error.Squares[0] != want[0] {
				t.Fatal("snapshot shares the error's squares")
			}
			e.SetSide(rules.Black)
			if e.Snapshot().Error != nil {
				t.Fatal("a change keeps the old error")
			}
		})
	}
}

func TestSandboxLeavesSourceAlone(t *testing.T) {
	src, err := rules.NewGame(rules.StartFEN, rules.Options{PerpetualCheck: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range []string{"h2e2", "h9g7"} {
		if err := src.Play(mv(t, m)); err != nil {
			t.Fatal(err)
		}
	}
	fen, moves := src.FEN(), slices.Clone(src.Moves())

	sb, err := NewSandbox(src.FEN())
	if err != nil {
		t.Fatal(err)
	}
	start := sb.Snapshot()
	if start.CanUndo || start.Board.Turn != rules.Red || !start.Board.CanMove {
		t.Fatalf("start %+v", start)
	}
	tap := func(m string) []board.Event {
		mm := mv(t, m)
		sb.Tap(mm.From)
		return sb.Tap(mm.To)
	}
	if ev := tap("e2e6"); !slices.Contains(ev, board.EventCapture) {
		t.Fatalf("capture events %v", ev)
	}
	tap("g7e6") // Black plays in the sandbox too
	if sb.Snapshot().Board.Turn != rules.Red {
		t.Fatal("black's move not played")
	}
	if !sb.Undo() || !sb.Snapshot().CanUndo {
		t.Fatal("undo")
	}
	sb.Flip()
	if err := sb.Reset(); err != nil {
		t.Fatal(err)
	}
	got := sb.Snapshot()
	if !got.Board.Flipped {
		t.Fatal("reset lost the orientation")
	}
	got.Board.Flipped = false
	if !reflect.DeepEqual(got, start) {
		t.Fatalf("reset: %+v, want %+v", got, start)
	}
	tap("e2e6")
	sb.Undo()
	sb.Undo()

	if src.FEN() != fen || !slices.Equal(src.Moves(), moves) || src.Plies() != 2 {
		t.Fatal("the sandbox changed its source game")
	}
	if _, err := NewSandbox("bad"); err == nil {
		t.Fatal("bad FEN accepted")
	}
}

// game plays the first n moves from the start and returns its board.
func played(t *testing.T, moves []rules.Move, n int) board.Snapshot {
	t.Helper()
	g, err := rules.NewGame(rules.StartFEN, rules.Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range moves[:n] {
		if err := g.Play(m); err != nil {
			t.Fatal(err)
		}
	}
	return board.NewXiangqi(rules.StartFEN, g, false, false).Snapshot()
}

func TestReplayJumps(t *testing.T) {
	var moves []rules.Move
	for _, m := range []string{"h2e2", "h9g7", "e2e6", "g7e6", "b0c2", "b9c7", "a0a1", "i9i8", "a1d1", "i8d8"} {
		moves = append(moves, mv(t, m))
	}
	r, err := NewReplay(rules.StartFEN, moves)
	if err != nil {
		t.Fatal(err)
	}
	check := func(want int) {
		t.Helper()
		s := r.Snapshot()
		if s.Ply != want || s.Total != len(moves) {
			t.Fatalf("ply %d of %d, want %d", s.Ply, s.Total, want)
		}
		if s.Board.CanMove {
			t.Fatal("replay lets the user move")
		}
		if !reflect.DeepEqual(s.Board, played(t, moves, want)) {
			t.Fatalf("position after %d differs from playing to it", want)
		}
	}
	check(0)
	if ev := r.Next(); !slices.Equal(ev, []board.Event{board.EventMove}) {
		t.Fatalf("next events %v", ev)
	}
	check(1)
	r.Last()
	check(len(moves))
	r.Next()
	check(len(moves))
	r.Prev()
	check(len(moves) - 1)
	r.First()
	check(0)
	r.Prev()
	check(0)
	rng := rand.New(rand.NewPCG(1, 2))
	for range 50 {
		n := rng.IntN(len(moves) + 1)
		r.Jump(n)
		check(n)
	}

	moves[0] = rules.Move{} // the replay keeps its own copy
	r.Jump(2)
	sb, err := r.Sandbox()
	if err != nil {
		t.Fatal(err)
	}
	if sb.Snapshot().Board.Squares != r.Snapshot().Board.Squares {
		t.Fatal("sandbox is not the position shown")
	}
	ed, err := r.Editor()
	if err != nil {
		t.Fatal(err)
	}
	es := ed.Snapshot()
	for i, c := range r.Snapshot().Board.Squares {
		if es.Squares[i] != c.Piece {
			t.Fatal("editor is not the position shown")
		}
	}
	if es.Side != rules.Red {
		t.Fatal("editor side")
	}

	if _, err := NewReplay(rules.StartFEN, []rules.Move{mv(t, "a0a5")}); !errors.Is(err, rules.ErrIllegalMove) {
		t.Fatalf("illegal record: %v", err)
	}
}
