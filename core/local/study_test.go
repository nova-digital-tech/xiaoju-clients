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
	if s := e.Snapshot(); s.Error != nil || s.FEN() != rules.StartFEN {
		t.Fatalf("standard start: %q %v", s.FEN(), s.Error)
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
	if s := e.Snapshot(); s.Error != nil || s.FEN() != fen {
		t.Fatalf("%q %v", s.FEN(), s.Error)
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
	}{
		{"king count", rules.Red, []pc{{"e0", rK}, {"d0", rK}, {"e9", bK}}, SetupKingCount},
		{"king place", rules.Red, []pc{{"e3", rK}, {"e9", bK}}, SetupKingPlace},
		{"piece count", rules.Red, []pc{{"e0", rK}, {"e9", bK}, {"a0", rR}, {"a1", rR}, {"a2", rR}}, SetupPieceCount},
		{"advisor place", rules.Red, []pc{{"e0", rK}, {"e9", bK}, {"d0", rA}, {"e2", rA}}, SetupAdvisorPlace},
		{"bishop place", rules.Red, []pc{{"e0", rK}, {"e9", bK}, {"c0", rB}, {"b1", rB}}, SetupBishopPlace},
		{"pawn behind its start", rules.Red, []pc{{"e0", rK}, {"e9", bK}, {"a2", rP}}, SetupPawnPlace},
		{"pawns sharing a file", rules.Red, []pc{{"e0", rK}, {"e9", bK}, {"c3", rP}, {"c4", rP}, {"c6", rP}, {"a6", bP}}, SetupPawnPlace},
		{"kings facing", rules.Red, []pc{{"e0", rK}, {"e9", bK}}, SetupKingsFacing},
		{"opponent in check", rules.Red, []pc{{"d0", rK}, {"e9", bK}, {"e5", rR}}, SetupOpponentInCheck},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var b [rules.Squares]rules.Piece
			for _, p := range c.pieces {
				b[sqT(t, p.at)] = p.p
			}
			e := &Editor{setup: setup{b, c.side}}
			if err := e.Snapshot().Error; err == nil || err.Code != c.code {
				t.Fatalf("got %v, want %s", err, c.code)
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
	st, err := r.Study()
	if err != nil {
		t.Fatal(err)
	}
	if s := st.Snapshot(); s.Playing || s.Board.Squares != r.Snapshot().Board.Squares || s.First != rules.Red || s.Restored {
		t.Fatalf("the study is not the position shown: %+v", s)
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

// Changes of the pieces and of the side to move first are taken back one by
// one; a piece put where it never stands is refused with the reason, and so
// nothing of it is taken back.
func TestEditorUndo(t *testing.T) {
	e := NewEditor()
	first := e.Snapshot()
	if first.Error == nil || first.Error.Code != SetupKingsFacing || first.CanUndo || e.Undo() {
		t.Fatalf("new editor %+v", first)
	}
	for _, c := range []struct {
		p    rules.Piece
		at   string
		code SetupCode
	}{{rA, "e4", SetupAdvisorPlace}, {rB, "a0", SetupBishopPlace}, {rP, "a1", SetupPawnPlace}, {bP, "b6", SetupPawnPlace}} {
		if e.Place(c.p, sqT(t, c.at)) || e.Snapshot().Error.Code != c.code || e.Snapshot().CanUndo {
			t.Errorf("%v on %s: %+v", c.p, c.at, e.Snapshot().Error)
		}
	}
	if e.Move(sqT(t, "e0"), sqT(t, "e3")) || e.Snapshot().Error.Code != SetupKingPlace {
		t.Error("a king left its palace")
	}
	if !e.Move(sqT(t, "e0"), sqT(t, "d0")) || !e.Place(rA, sqT(t, "e1")) || e.Snapshot().Error != nil {
		t.Fatalf("edits: %+v", e.Snapshot().Error)
	}
	e.SetSide(rules.Black)
	e.SetSide(rules.Black) // no change
	e.Standard()
	e.Flip() // not taken back
	for _, side := range []rules.Color{rules.Black, rules.Red} {
		if !e.Undo() || e.Snapshot().Side != side || e.Snapshot().Squares[sqT(t, "e1")] != rA {
			t.Fatalf("undo: %+v", e.Snapshot())
		}
	}
	e.Undo()
	e.Undo()
	if s := e.Snapshot(); s.CanUndo || s.Squares != first.Squares || !s.Flipped {
		t.Fatalf("all taken back: %+v", s)
	}
	for i := range maxUndo + 5 {
		e.SetSide(rules.Color(1 - i%2))
	}
	n := 0
	for e.Undo() {
		n++
	}
	if n != maxUndo {
		t.Fatalf("%d changes taken back, want %d", n, maxUndo)
	}
}

func tapStudy(t *testing.T, s *Study, moves ...string) {
	t.Helper()
	for _, m := range moves {
		s.Tap(mvT(t, m).From)
		s.Tap(mvT(t, m).To)
	}
}

// The main line stays while earlier positions are shown; its own next move
// goes on, another one asks first.
func TestStudyMainLine(t *testing.T) {
	s := NewStudy()
	if s.Start() || s.Snapshot().Playing {
		t.Fatal("started with the kings facing")
	}
	s.Edit((*Editor).Standard)
	if !s.Start() {
		t.Fatal("not started")
	}
	s.Edit((*Editor).Clear) // the start is frozen
	tapStudy(t, s, "h2e2", "h9g7", "b0c2", "b9c7")
	full := s.Snapshot()
	if full.Ply != 4 || full.Total != 4 || !full.Unsaved || full.Moves[0][3] != "马2进3" {
		t.Fatalf("played %+v", full)
	}
	s.Jump(1)
	tapStudy(t, s, "h9g7")
	if sn := s.Snapshot(); sn.Ply != 2 || sn.Total != 4 || sn.Replacing != 0 {
		t.Fatalf("the line's own move: %+v", sn)
	}
	s.Jump(1)
	tapStudy(t, s, "b9c7")
	if sn := s.Snapshot(); sn.Replacing != 3 || sn.Ply != 1 || sn.Total != 4 {
		t.Fatalf("another move: %+v", sn)
	}
	s.Jump(0) // waits for the answer
	if _, ok := s.Sandbox(); ok || s.Snapshot().Ply != 1 {
		t.Fatal("something else done while a move waits")
	}
	s.Branch(false)
	if sn := s.Snapshot(); sn.Replacing != 0 || !slices.Equal(sn.Moves[0], full.Moves[0]) || sn.Board.Selected != board.NoSquare {
		t.Fatalf("kept: %+v", sn)
	}
	tapStudy(t, s, "b9c7")
	s.Branch(true)
	if sn := s.Snapshot(); sn.Ply != 2 || sn.Total != 2 || sn.Moves[0][1] != "马2进3" || full.Moves[0][1] != "马8进7" {
		t.Fatalf("replaced: %+v, before %q", sn.Moves, full.Moves[0])
	}

	// A sandbox's moves reach nothing of the study.
	before := s.Snapshot()
	sb, ok := s.Sandbox()
	if !ok {
		t.Fatal("no sandbox")
	}
	sb.Tap(sqT(t, "e2"))
	sb.Tap(sqT(t, "e6"))
	if !sb.Snapshot().CanUndo || !reflect.DeepEqual(s.Snapshot(), before) {
		t.Fatal("the sandbox changed the study")
	}

	s.Flip()
	s.Restart()
	if sn := s.Snapshot(); !sn.Playing || sn.Total != 0 || sn.Unsaved || !sn.Board.Flipped {
		t.Fatalf("restarted %+v", sn)
	}
	tapStudy(t, s, "h2e2")
	s.End()
	if sn := s.Snapshot(); sn.Playing || sn.Editor.FEN() != rules.StartFEN || !sn.Board.Flipped || !sn.Editor.CanUndo {
		t.Fatalf("ended %+v", sn)
	}
}

// A line is saved only when all of it is, as it was when it was sent.
func TestStudySaved(t *testing.T) {
	s := NewStudy()
	if _, _, ok := s.Record(false); ok {
		t.Fatal("a position with facing kings can be saved")
	}
	s.Edit((*Editor).Standard)
	if p, _, ok := s.Record(false); !ok || p.Start != rules.StartFEN || len(p.Moves) != 0 {
		t.Fatalf("position %+v", p)
	}
	s.Start()
	tapStudy(t, s, "h2e2", "h9g7")
	s.Jump(1)
	part, rev, _ := s.Record(false)
	s.Saved(rev, len(part.Moves), StudyStay)
	if len(part.Moves) != 1 || !s.Snapshot().Unsaved {
		t.Fatal("part of the line is taken for all of it")
	}
	all, rev, _ := s.Record(true)
	s.Jump(2)
	tapStudy(t, s, "b0c2") // while the request is under way
	s.Saved(rev, len(all.Moves), StudyEnd)
	if sn := s.Snapshot(); !sn.Playing || !sn.Unsaved || sn.Total != 3 {
		t.Fatalf("an answer for an earlier line: %+v", sn)
	}
	all, rev, _ = s.Record(true)
	s.Saved(rev, len(all.Moves), StudyStay)
	s.Jump(0)
	if s.Snapshot().Unsaved {
		t.Fatal("looking back makes the line unsaved")
	}
	if kept, err := StudyFrom(s.Draft()); err != nil || kept.Snapshot().Unsaved {
		t.Fatalf("the draft forgets that the line is saved: %v", err)
	}
}

// A game that ends stays open: no move more, and back from its end.
func TestStudyEndOfGame(t *testing.T) {
	s := NewStudy()
	s.Edit(func(e *Editor) { _ = e.Replace("3k5/9/9/9/9/9/9/9/4R4/R3K4 b - - 0 1") })
	s.Edit(func(e *Editor) { e.SetSide(rules.Red) })
	if !s.Start() {
		t.Fatalf("not started: %+v", s.Snapshot().Editor.Error)
	}
	tapStudy(t, s, "a0d0")
	if sn := s.Snapshot(); !sn.Board.Status.Over || sn.Board.CanMove || sn.Board.Status.Winner != rules.Red {
		t.Fatalf("end %+v", sn.Board.Status)
	}
	if _, ok := s.Sandbox(); ok {
		t.Fatal("a sandbox at the end")
	}
	if p, _, _ := s.Record(true); !p.Status.Over {
		t.Fatal("the end is not saved")
	}
	s.Jump(0)
	if p, _, _ := s.Record(true); !p.Status.Over || s.Snapshot().Board.Status.Over {
		t.Fatal("the end is lost while an earlier position is shown")
	}
	tapStudy(t, s, "a0a5")
	if s.Snapshot().Replacing != 1 {
		t.Fatal("no other move from before the end")
	}
}

// A draft brings back the study in either state; one half set up too. What no
// study wrote is refused.
func TestStudyDraft(t *testing.T) {
	s := NewStudy()
	fresh, err := StudyFrom(s.Draft())
	if err != nil || fresh.Snapshot().Restored {
		t.Fatalf("a draft of nothing done: %v", err)
	}
	s.Edit(func(e *Editor) { e.Place(rR, sqT(t, "a0")) }) // the kings still face
	s.Edit(func(e *Editor) { e.SetSide(rules.Black) })
	got, err := StudyFrom(s.Draft())
	if err != nil || !got.Snapshot().Restored || got.Snapshot().Editor.FEN() != s.Snapshot().Editor.FEN() {
		t.Fatalf("half set up: %v", err)
	}
	s.Edit((*Editor).Standard)
	s.Edit(func(e *Editor) { e.SetSide(rules.Black) })
	s.Flip()
	s.Start()
	tapStudy(t, s, "h9g7", "h2e2", "b9c7")
	s.Jump(1)
	got, err = StudyFrom(s.Draft())
	if err != nil {
		t.Fatal(err)
	}
	was, now := s.Snapshot(), got.Snapshot()
	was.Restored, was.Editor.CanUndo = true, false
	now.Board.Call, was.Board.Call = board.Call{}, board.Call{}
	if !reflect.DeepEqual(now, was) {
		t.Fatalf("restored\n%+v\nwant\n%+v", now, was)
	}
	d := string(s.Draft())
	for what, bad := range map[string]string{
		"no JSON":         d[:20],
		"another version": strings.Replace(d, `"v":1`, `"v":2`, 1),
		"an illegal move": strings.Replace(d, "h2e2", "h2h9", 1),
		"no move":         strings.Replace(d, "h2e2", "x", 1),
		"no king":         strings.Replace(d, "K", ".", 1),
		"a rook too many": strings.Replace(d, ".", "R", 1),
		"a short board":   strings.Replace(d, ".", "", 1),
		"no piece":        strings.Replace(d, ".", "?", 1),
	} {
		if _, err := StudyFrom([]byte(bad)); err == nil {
			t.Errorf("%s: opened", what)
		}
	}
}

// The trial goes back and forth through its moves; another move replaces those
// after the position shown, the same one too, and 撤回 there drops them.
func TestSandboxSteps(t *testing.T) {
	sb, err := NewSandbox(rules.StartFEN)
	if err != nil {
		t.Fatal(err)
	}
	play := func(from, to string) {
		t.Helper()
		for _, at := range []string{from, to} {
			sq, err := rules.ParseSquare(at)
			if err != nil {
				t.Fatal(err)
			}
			sb.Tap(sq)
		}
	}
	want := func(ply, total int, canUndo bool) SandboxSnapshot {
		t.Helper()
		s := sb.Snapshot()
		if s.Ply != ply || s.Total != total || s.CanUndo != canUndo || len(s.Moves[0]) != total || len(s.Moves[1]) != total {
			t.Fatalf("move %d of %d, undo %v, %q; want %d of %d, %v", s.Ply, s.Total, s.CanUndo, s.Moves[0], ply, total, canUndo)
		}
		return s
	}
	play("h2", "e2")
	play("h9", "g7")
	play("h0", "g2")
	end := want(3, 3, true)
	sb.Jump(-1)
	want(0, 3, false)
	sb.Jump(9)
	if got := want(3, 3, true); got.Board.Squares != end.Board.Squares {
		t.Fatal("not the position it was")
	}
	sb.Jump(1)
	play("b9", "c7")
	if now := want(2, 2, true); now.Moves[0][1] == end.Moves[0][1] || end.Moves[0][1] != "马8进7" {
		t.Fatalf("moves %q, before %q", now.Moves[0], end.Moves[0])
	}
	play("b0", "c2")
	sb.Jump(2)
	if !sb.Undo() {
		t.Fatal("nothing to take back")
	}
	want(1, 1, true)
	if err := sb.Reset(); err != nil {
		t.Fatal(err)
	}
	want(0, 0, false)
}
