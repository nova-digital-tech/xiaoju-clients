package local

import (
	"errors"
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-core/rules"
)

func sqT(t *testing.T, text string) rules.Square {
	t.Helper()
	s, err := rules.ParseSquare(text)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func mvT(t *testing.T, text string) rules.Move {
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
	if s.Squares[sqT(t, "e0")] != rK || s.Squares[sqT(t, "e9")] != bK || s.Side != rules.Red {
		t.Fatalf("new editor: %v", s)
	}
	if s.Remaining[rules.Red][rules.Rook] != 2 || s.Remaining[rules.Red][rules.King] != 0 || s.Remaining[rules.Black][rules.Pawn] != 5 {
		t.Fatalf("remaining: %v", s.Remaining)
	}
	if !e.Place(rR, sqT(t, "a0")) || !e.Place(rR, sqT(t, "a1")) {
		t.Fatal("place two rooks")
	}
	if e.Place(rR, sqT(t, "a2")) {
		t.Fatal("placed a third rook")
	}
	if e.Place(rA, sqT(t, "a0")) || e.Place(rK, sqT(t, "d0")) || e.Place(rA, -1) {
		t.Fatal("placed on a taken square, a second king, or off the board")
	}
	if got := e.Snapshot().Remaining[rules.Red][rules.Rook]; got != 0 {
		t.Fatalf("rooks left %d", got)
	}
	if !e.Move(sqT(t, "a1"), sqT(t, "b5")) || e.Move(sqT(t, "a1"), sqT(t, "b6")) || e.Move(sqT(t, "a0"), sqT(t, "b5")) {
		t.Fatal("move")
	}
	if !e.Move(sqT(t, "e0"), sqT(t, "d0")) {
		t.Fatal("kings can move")
	}
	if e.Remove(sqT(t, "d0")) || e.Remove(sqT(t, "c3")) || !e.Remove(sqT(t, "b5")) {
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
		case sqT(t, "d0"):
			want = rK
		case sqT(t, "e9"):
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
				b[sqT(t, p.at)] = p.p
			}
			e := &Editor{board: b, side: c.side}
			_, err := e.Start()
			var se *SetupError
			if !errors.As(err, &se) || se.Code != c.code {
				t.Fatalf("got %v, want %s", err, c.code)
			}
			var want []rules.Square
			for _, m := range c.marked {
				want = append(want, sqT(t, m))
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
			se.Squares[0], se.Code = 0, "changed"
			if got := e.Snapshot().Error; got.Code != c.code || got.Squares[0] != want[0] {
				t.Fatal("the snapshot shares the error's code or squares")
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
		if err := src.Play(mvT(t, m)); err != nil {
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
		mm := mvT(t, m)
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
		moves = append(moves, mvT(t, m))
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
		got := s.Board
		got.Call = board.Call{} // a step forward calls its move; a board just made calls none
		if !reflect.DeepEqual(got, played(t, moves, want)) {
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

	if _, err := NewReplay(rules.StartFEN, []rules.Move{mvT(t, "a0a5")}); !errors.Is(err, rules.ErrIllegalMove) {
		t.Fatalf("illegal record: %v", err)
	}
}

// TestSandboxFreshCounters opens a sandbox where the source game has just
// been drawn by the no-capture limit: trials can be played all the same.
func TestSandboxFreshCounters(t *testing.T) {
	start := strings.Replace(rules.StartFEN, " 0 1", " 119 1", 1)
	r, err := NewReplay(start, []rules.Move{mvT(t, "b0c2")})
	if err != nil {
		t.Fatal(err)
	}
	r.Last()
	src := r.Snapshot()
	if src.Board.Status.Reason != rules.ReasonNoCaptureLimit {
		t.Fatalf("source status %+v", src.Board.Status)
	}
	sb, err := r.Sandbox()
	if err != nil {
		t.Fatal(err)
	}
	opened := sb.Snapshot()
	if opened.Board.Status.Over || !opened.Board.CanMove || opened.Board.Squares != src.Board.Squares || opened.Board.Turn != rules.Black {
		t.Fatalf("sandbox %+v", opened.Board)
	}
	m := mvT(t, "b9c7")
	sb.Tap(m.From)
	if ev := sb.Tap(m.To); len(ev) == 0 {
		t.Fatal("trial move not played")
	}
	if err := sb.Reset(); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(sb.Snapshot(), opened) {
		t.Fatal("reset is not the opening position")
	}
	if !reflect.DeepEqual(r.Snapshot(), src) {
		t.Fatal("the sandbox changed the replay")
	}
}

func TestEditorStartKeepsPosition(t *testing.T) {
	e := NewEditor()
	e.Move(sqT(t, "e0"), sqT(t, "d0"))
	fen, err := e.Start()
	if err != nil || e.Snapshot().Start != fen {
		t.Fatalf("start %q %v, snapshot %q", fen, err, e.Snapshot().Start)
	}
	e.Flip()
	if e.Snapshot().Start != fen {
		t.Fatal("flipping is not a change of the position")
	}
	e.SetSide(rules.Black)
	if e.Snapshot().Start != "" {
		t.Fatal("a change keeps the old start")
	}
}

// TestReplayNotation writes the moves of a record that Black opens, in both
// scripts, and shares them between the snapshots.
func TestReplayNotation(t *testing.T) {
	start := strings.Replace(rules.StartFEN, " w ", " b ", 1)
	r, err := NewReplay(start, []rules.Move{mvT(t, "h9g7"), mvT(t, "h2e2"), mvT(t, "i9h9"), mvT(t, "e2e6")})
	if err != nil {
		t.Fatal(err)
	}
	s := r.Snapshot()
	if s.First != rules.Black || s.Ply != 0 || s.Board.Turn != rules.Black {
		t.Fatalf("first %v, turn %v", s.First, s.Board.Turn)
	}
	want := MoveNames{{"马8进7", "炮二平五", "车9平8", "炮五进四"}, {"馬8進7", "炮二平五", "車9平8", "炮五進四"}}
	if !reflect.DeepEqual(s.Moves, want) {
		t.Fatalf("moves %q, want %q", s.Moves, want)
	}
	if later := r.Snapshot(); &later.Moves[0][0] != &s.Moves[0][0] {
		t.Fatal("each snapshot copies the moves")
	}
	if empty, err := NewReplay(start, nil); err != nil || empty.Snapshot().Total != 0 || empty.Next() != nil {
		t.Fatalf("a record without moves: %v", err)
	}
}

// TestReplayTrial tries moves from the middle of a replay seen from Black's
// side, takes one back and tries another: the record under it stays.
func TestReplayTrial(t *testing.T) {
	r, err := NewReplay(rules.StartFEN, []rules.Move{mvT(t, "h2e2"), mvT(t, "h9g7"), mvT(t, "e2e6")})
	if err != nil {
		t.Fatal(err)
	}
	r.Flip()
	r.Jump(1)
	before := r.Snapshot()
	sb, err := r.Sandbox()
	if err != nil {
		t.Fatal(err)
	}
	if s := sb.Snapshot(); !s.Board.Flipped || s.First != rules.Black || s.Board.Turn != rules.Black || len(s.Moves[0]) != 0 {
		t.Fatalf("trial opened as %+v", s)
	}
	tap := func(m string) {
		sb.Tap(mvT(t, m).From)
		sb.Tap(mvT(t, m).To)
	}
	tap("b9c7")
	tap("e2e6")
	two := sb.Snapshot()
	sb.Undo()
	tap("b0c2")
	if want := []string{"马2进3", "炮五进四"}; !slices.Equal(two.Moves[rules.Simplified], want) {
		t.Fatalf("a snapshot changed later, or wrong: %q, want %q", two.Moves[rules.Simplified], want)
	}
	if got, want := sb.Snapshot().Moves[rules.Traditional], []string{"馬2進3", "傌八進七"}; !slices.Equal(got, want) {
		t.Fatalf("after another try: %q, want %q", got, want)
	}
	if !reflect.DeepEqual(r.Snapshot(), before) {
		t.Fatal("the trial changed the replay")
	}
}

// A position pasted keeps the board's turn; one refused, or only read, changes
// nothing.
func TestReplacePosition(t *testing.T) {
	e := NewEditor()
	e.Flip()
	if _, err := e.Start(); err == nil {
		t.Fatal("the kings face each other")
	}
	was := e.Snapshot()
	for text, code := range map[string]SetupCode{
		"": SetupFEN, "hello": SetupFEN, "4k4/9/9/9/9/9/4R4/9/9/4K4 x": SetupFEN, "4k4/9/9/9/9/9/4R4/9/9/4K4": SetupFEN,
		"4k4/9/9/9/9/9/9/9/9/4K4 w - - 0 1":   SetupKingsFacing,
		"4k4/9/9/9/9/9/4R4/9/9/4K4 w - - 0 1": SetupOpponentInCheck,
		"4k4/9/9/9/9/9/9/9/9/9 w - - 0 1":     SetupKingCount,
		"3k5/9/9/9/9/9/9/9/A8/4K4 w - - 0 1":  SetupAdvisorPlace,
	} {
		_, err := ReadPosition(text)
		var se *SetupError
		if !errors.As(err, &se) || se.Code != code {
			t.Errorf("%q: %v, want %s", text, err, code)
		}
	}
	p, err := ReadPosition(" 4k4/9/9/9/9/9/4R4/9/9/4K4 b\n")
	if err != nil || p.FEN() != "4k4/9/9/9/9/9/4R4/9/9/4K4 b - - 0 1" {
		t.Fatalf("read %s, %v", p.FEN(), err)
	}
	if !reflect.DeepEqual(e.Snapshot(), was) || e.Replace("x") == nil || !reflect.DeepEqual(e.Snapshot(), was) {
		t.Error("changed without a position")
	}
	if err := e.Replace(p.FEN()); err != nil {
		t.Fatal(err)
	}
	if s := e.Snapshot(); s.FEN() != p.FEN() || !s.Flipped || s.Error != nil || s.Remaining[rules.Red][rules.Rook] != 1 {
		t.Errorf("replaced: %+v", s)
	}
}
