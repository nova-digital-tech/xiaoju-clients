package core

import (
	"testing"

	"github.com/nova-digital-tech/xiaoju-clients/core/local"
	"github.com/nova-digital-tech/xiaoju-core/rules"
)

// studyLog keeps the last snapshot of each tool and every notification.
type studyLog struct {
	editor  local.EditorSnapshot
	sandbox local.SandboxSnapshot
	replay  local.ReplaySnapshot
	notes   []Notification
}

func (l *studyLog) Snapshot(s any) {
	switch s := s.(type) {
	case local.EditorSnapshot:
		l.editor = s
	case local.SandboxSnapshot:
		l.sandbox = s
	case local.ReplaySnapshot:
		l.replay = s
	}
}
func (l *studyLog) Notify(n Notification) { l.notes = append(l.notes, n) }

func move(t *testing.T, text string) rules.Move {
	t.Helper()
	m, err := rules.ParseMove(text)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestEditorThroughCore(t *testing.T) {
	c, _, _ := newTestCore(t)
	l := &studyLog{}
	c.Subscribe(l)
	if err := c.OpenEditor("bad"); err == nil {
		t.Fatal("bad FEN accepted")
	}
	if err := c.OpenEditor(""); err != nil {
		t.Fatal(err)
	}
	c.EditorStart() // the kings face each other
	c.Sync()
	e := l.editor
	if !e.Active || e.Error == nil || e.Error.Code != local.SetupKingsFacing || len(e.Error.Squares) != 2 || e.Start != "" {
		t.Fatalf("invalid start: %+v", e)
	}
	e0, d0 := rules.NewSquare(4, 0), rules.NewSquare(3, 0)
	c.EditorMove(e0, d0)
	c.EditorPlace(rules.Piece{Kind: rules.Rook, Color: rules.Red}, rules.NewSquare(0, 0))
	c.Sync()
	if l.editor.Error != nil || l.editor.Remaining[rules.Red][rules.Rook] != 1 {
		t.Fatalf("after edits: %+v", l.editor)
	}
	c.EditorStart()
	c.Sync()
	if l.editor.Error != nil || l.editor.Start != "4k4/9/9/9/9/9/9/9/9/R2K5 w - - 0 1" {
		t.Fatalf("valid start: %+v", l.editor)
	}
	c.CloseEditor()
	c.Sync()
	if l.editor.Active {
		t.Fatal("editor still open")
	}
}

func TestReplayAndSandboxThroughCore(t *testing.T) {
	c, _, _ := newTestCore(t)
	l := &studyLog{}
	c.Subscribe(l)
	moves := []rules.Move{move(t, "h2e2"), move(t, "h9g7"), move(t, "e2e6")}
	if err := c.OpenReplay(rules.StartFEN, []rules.Move{move(t, "a0a5")}); err == nil {
		t.Fatal("illegal record accepted")
	}
	if err := c.OpenReplay(rules.StartFEN, moves); err != nil {
		t.Fatal(err)
	}
	c.ReplayNext()
	c.ReplayNext()
	c.Sync()
	if !l.replay.Active || l.replay.Ply != 2 || l.replay.Total != 3 {
		t.Fatalf("replay %+v", l.replay)
	}
	l.notes = nil
	c.ReplayNext()
	c.Sync()
	if l.replay.Ply != 3 || len(l.notes) != 0 {
		t.Fatalf("next: ply %d, notes %v", l.replay.Ply, l.notes)
	}
	for _, j := range [][2]int{{1, 1}, {-3, 0}, {99, 3}} {
		c.ReplayJump(j[0])
		c.Sync()
		if l.replay.Ply != j[1] {
			t.Fatalf("jump to %d shows %d, want %d", j[0], l.replay.Ply, j[1])
		}
	}
	shown := l.replay.Board.Squares

	c.ReplayToEditor()
	c.Sync()
	for i, cell := range shown {
		if l.editor.Squares[i] != cell.Piece {
			t.Fatal("editor is not the replay's position")
		}
	}
	if l.editor.Side != rules.Black {
		t.Fatal("editor side")
	}

	c.ReplayToSandbox()
	c.Sync()
	opened := l.sandbox
	if !opened.Active || opened.Board.Squares != shown {
		t.Fatal("sandbox is not the replay's position")
	}
	trial := move(t, "g7e6")
	c.SandboxTap(trial.From)
	c.SandboxTap(trial.To)
	c.Sync()
	if !l.sandbox.CanUndo {
		t.Fatal("trial move not played")
	}
	c.CloseSandbox()
	c.Sync()
	if l.sandbox.Active {
		t.Fatal("sandbox still open")
	}
	c.ReplayToSandbox()
	c.Sync()
	if l.sandbox.CanUndo || l.sandbox.Board.Squares != shown {
		t.Fatal("reopening kept the trial moves")
	}
	if l.replay.Ply != 3 || l.replay.Board.Squares != shown {
		t.Fatal("the sandbox changed the replay")
	}
	c.CloseReplay()
	c.Sync()
	if l.replay.Active {
		t.Fatal("replay still open")
	}
}

func TestEditorStartOpensSimulatedGame(t *testing.T) {
	c, _, _ := newTestCore(t)
	l := &studyLog{}
	var games []local.Snapshot
	c.Subscribe(l)
	c.Subscribe(listenerFunc{
		snap: func(s any) {
			if g, ok := s.(local.Snapshot); ok {
				games = append(games, g)
			}
		},
		note: func(Notification) {},
	})

	// A failed Start marks its squares and leaves the open local game alone.
	if err := c.StartLocalGame(local.Config{}); err != nil {
		t.Fatal(err)
	}
	first := move(t, "h2e2")
	c.LocalTap(first.From)
	c.LocalTap(first.To)
	if err := c.OpenEditor(""); err != nil {
		t.Fatal(err)
	}
	c.Sync()
	before := len(games)
	c.EditorStart() // the kings face each other
	c.Sync()
	if e := l.editor.Error; e == nil || e.Code != local.SetupKingsFacing || len(e.Squares) != 2 {
		t.Fatalf("invalid start: %+v", l.editor)
	}
	if len(games) != before || games[len(games)-1].Board.LastMove != first {
		t.Fatal("a failed Start changed the local game")
	}

	// A valid Start opens a simulated game on the edited position.
	c.EditorStandard()
	c.EditorSetSide(rules.Black)
	c.Sync()
	edited := l.editor.Squares
	c.EditorStart()
	c.Sync()
	if l.editor.Error != nil || l.editor.Start == "" {
		t.Fatalf("valid start: %+v", l.editor)
	}
	g := games[len(games)-1]
	if !g.Active || g.Engine != [2]bool{} || g.Board.HasLast || g.Board.Turn != rules.Black || !g.Board.CanMove {
		t.Fatalf("simulated game: %+v", g)
	}
	for i, cell := range g.Board.Squares {
		if cell.Piece != edited[i] {
			t.Fatal("simulated game is not the edited position")
		}
	}
	reply := move(t, "h9g7")
	c.LocalTap(reply.From)
	c.LocalTap(reply.To)
	c.Sync()
	if g := games[len(games)-1]; !g.Board.HasLast || g.Board.LastMove != reply || g.Board.Turn != rules.Red {
		t.Fatalf("move not played: %+v", g.Board)
	}
}

// A sandbox opened on a simulated game starts on the position shown, an
// earlier one while moves are reviewed, turned as the game's board; its moves
// leave the game as it was.
func TestLocalGameToSandbox(t *testing.T) {
	c, _, _ := newTestCore(t)
	l := &studyLog{}
	c.Subscribe(l)
	c.LocalToSandbox() // no game: nothing opens
	if err := c.StartLocalGame(local.Config{}); err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"h2e2", "h9g7"} {
		m := move(t, text)
		c.LocalTap(m.From)
		c.LocalTap(m.To)
	}
	c.post(func() { c.local.Flip() }) // as a game where the user plays black
	c.LocalReview(1)
	c.Sync()
	if l.sandbox.Active {
		t.Fatal("a sandbox opened without a game")
	}
	g := snapOf[local.Snapshot](c)
	if g.Shown != 1 || g.Plies != 2 {
		t.Fatalf("review: shown %d of %d", g.Shown, g.Plies)
	}
	c.LocalToSandbox()
	c.Sync()
	if sb := l.sandbox; !sb.Active || sb.Board.Squares != g.Board.Squares || sb.Board.Turn != rules.Black || !sb.Board.Flipped {
		t.Fatalf("sandbox %+v, want the position shown, turned", sb.Board)
	}
	trial := move(t, "b9c7")
	c.SandboxTap(trial.From)
	c.SandboxTap(trial.To)
	c.SandboxReset()
	c.SandboxTap(trial.From)
	c.SandboxTap(trial.To)
	c.Sync()
	if !l.sandbox.CanUndo || !l.sandbox.Board.Flipped {
		t.Fatalf("trial after reset: %+v", l.sandbox)
	}
	if now := snapOf[local.Snapshot](c); now.Shown != 1 || now.Plies != 2 || now.Board.Squares != g.Board.Squares {
		t.Fatal("the sandbox changed the game")
	}
}
