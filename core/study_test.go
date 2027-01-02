package core

import (
	"errors"
	"strings"
	"testing"

	"github.com/nova-digital-tech/xiaoju-clients/core/local"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/core/record"
	"github.com/nova-digital-tech/xiaoju-core/rules"
)

// studyLog keeps the last snapshot of each tool and every notification.
type studyLog struct {
	study   local.StudySnapshot
	sandbox local.SandboxSnapshot
	replay  local.ReplaySnapshot
	notes   []Notification
}

func (l *studyLog) Snapshot(s any) {
	switch s := s.(type) {
	case local.StudySnapshot:
		l.study = s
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
	c.ReplayStep(1)
	c.ReplayStep(1)
	c.Sync()
	if !l.replay.Active || l.replay.Ply != 2 || l.replay.Total != 3 {
		t.Fatalf("replay %+v", l.replay)
	}
	l.notes = nil
	c.ReplayStep(1)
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

	c.ReplayToStudy()
	c.Sync()
	for i, cell := range shown {
		if l.study.Editor.Squares[i] != cell.Piece {
			t.Fatal("the study is not the replay's position")
		}
	}
	if l.study.Editor.Side != rules.Black || l.study.Playing {
		t.Fatalf("study %+v", l.study)
	}
	c.CloseStudy()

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

// A sandbox opened on a local game starts on its position, turned as the game's
// board; its moves leave the game as it was.
func TestLocalGameToSandbox(t *testing.T) {
	c, _, _ := newTestCore(t)
	l := &studyLog{}
	c.Subscribe(l)
	c.LocalToSandbox() // no game: nothing opens, and the request is answered so
	// The user plays Black, so the board is turned; Black begins, for no wait on the computer.
	cfg := local.Config{Engine: [2]bool{rules.Red: true}, Level: local.LevelNovice, Start: strings.Replace(rules.StartFEN, " w ", " b ", 1)}
	if err := c.StartLocalGame(cfg); err != nil {
		t.Fatal(err)
	}
	m := move(t, "h9g7")
	c.LocalTap(m.From)
	c.LocalTap(m.To)
	c.Sync()
	if l.sandbox.Active || l.sandbox.Ask != 1 {
		t.Fatalf("without a game the request was answered with %+v, want no sandbox and Ask 1", l.sandbox)
	}
	g := snapOf[local.Snapshot](c)
	if id := c.LocalToSandbox(); id != 2 {
		t.Fatalf("the second request is numbered %d", id)
	}
	c.Sync()
	if l.sandbox.Ask != 2 {
		t.Fatalf("the sandbox answers request %d, want 2", l.sandbox.Ask)
	}
	// A closing is numbered in the same series, and its number says it is
	// done: also the closing of a sandbox asked for just before, and one
	// with nothing to close.
	c.LocalToSandbox() // 3
	if id := c.CloseSandbox(); id != 4 {
		t.Fatalf("the closing is numbered %d, want 4", id)
	}
	c.Sync()
	if l.sandbox.Active || l.sandbox.Ask != 4 {
		t.Fatalf("after the closing: %+v, want no sandbox and Ask 4", l.sandbox)
	}
	if id := c.CloseSandbox(); id != 5 {
		t.Fatalf("the second closing is numbered %d", id)
	}
	c.Sync()
	if l.sandbox.Active || l.sandbox.Ask != 5 {
		t.Fatalf("after closing nothing: %+v, want Ask 5", l.sandbox)
	}
	c.LocalToSandbox() // 6: the rest of the test is in it
	c.Sync()
	if sb := l.sandbox; !sb.Active || sb.Board.Squares != g.Board.Squares || sb.Board.Turn != rules.Red || !sb.Board.Flipped {
		t.Fatalf("sandbox %+v, want the position shown, turned", sb.Board)
	}
	trial := move(t, "b0c2")
	c.SandboxTap(trial.From)
	c.SandboxTap(trial.To)
	c.SandboxReset()
	c.SandboxTap(trial.From)
	c.SandboxTap(trial.To)
	c.Sync()
	if !l.sandbox.CanUndo || !l.sandbox.Board.Flipped {
		t.Fatalf("trial after reset: %+v", l.sandbox)
	}
	if now := snapOf[local.Snapshot](c); now.Plies != 1 || now.Board.Squares != g.Board.Squares {
		t.Fatal("the sandbox changed the game")
	}
}

func playStudy(t *testing.T, c *Core, moves ...string) {
	t.Helper()
	for _, text := range moves {
		m := move(t, text)
		c.StudyTap(m.From)
		c.StudyTap(m.To)
	}
}

func smsLogin(e *accountEnv, c *Core, id string) {
	e.http.set("POST /v1/auth/sms/login", strings.Replace(testSession(false), `"u_1"`, `"`+id+`"`, 1))
	c.LoginSms(testPhone, "123456", false)
	c.Sync()
}

// The study of the home page goes on where it was left, one per account, and
// the one carried from a saved game leaves it alone.
func TestStudyDraft(t *testing.T) {
	e := newAccountEnv()
	c, _ := e.start(t)
	study := func() local.StudySnapshot { return snapOf[local.StudySnapshot](c) }
	smsLogin(e, c, "u_1")
	c.OpenStudy()
	if s := study(); !s.Active || s.Playing || s.Restored || s.Editor.CanUndo {
		t.Fatalf("first study %+v", s)
	}
	c.StudyStandard()
	c.StudySetSide(rules.Black)
	c.StudyFlip()
	c.StudyStart()
	playStudy(t, c, "h9g7", "h2e2", "b9c7")
	c.StudyJump(1)
	left := study()
	if left.Ply != 1 || left.Total != 3 || !left.Unsaved {
		t.Fatalf("played %+v", left)
	}
	c.CloseStudy()
	if study().Active {
		t.Fatal("still open")
	}

	// From a saved game: no draft is read or written.
	if err := c.OpenReplay(rules.StartFEN, []rules.Move{move(t, "h2e2")}); err != nil {
		t.Fatal(err)
	}
	c.ReplayToStudy()
	c.StudyClear()
	if s := study(); s.Playing || s.Restored || s.Kept {
		t.Fatalf("study of a saved game %+v", s)
	}
	c.CloseStudy()

	c.OpenStudy()
	s := study()
	if !s.Restored || !s.Kept || !s.Playing || s.Ply != 1 || s.Total != 3 || s.First != rules.Black || !s.Board.Flipped || s.Board.Squares != left.Board.Squares {
		t.Fatalf("restored %+v", s)
	}
	c.StudyJump(3)
	if study().Ply != 3 {
		t.Fatal("no way forward after restoring")
	}
	c.StudyToSandbox()
	c.Logout()
	if study().Active || snapOf[local.SandboxSnapshot](c).Active {
		t.Fatal("open after log-out")
	}
	smsLogin(e, c, "u_2")
	c.OpenStudy()
	if s := study(); s.Playing || s.Restored {
		t.Fatalf("another account sees %+v", s)
	}
	c.StudyStandard() // writes u_2's draft, not u_1's
	c.Sync()
	if d, err := e.storage.Load("study/u_1"); err != nil || !strings.Contains(string(d), "h9g7") {
		t.Fatalf("u_1's draft %s %v", d, err)
	}

	for _, bad := range []string{"{", `{"v":2}`, strings.Replace(string(local.NewStudy().Draft()), "K", ".", 1)} {
		if err := e.storage.Save("study/u_2", []byte(bad)); err != nil {
			t.Fatal(err)
		}
		c.OpenStudy()
		if s := study(); !s.Active || s.Playing || s.Restored {
			t.Fatalf("draft %q opened %+v", bad, s)
		}
	}
	c.Sync()
	e.storage.err = errors.New("full")
	c.StudyStandard()
	pause(c, e.clock)
	if s := study(); !s.DraftFailed || s.Editor.Squares == local.NewEditor().Snapshot().Squares {
		t.Fatalf("a failed write: %+v", s)
	}
	c.Sync()
	e.storage.err = nil
	c.StudyFlip()
	if study().DraftFailed {
		t.Fatal("still failed after a write that worked")
	}
}

// What the home page says of the draft follows the study, its closing and the
// account; the moves of a sandbox and a study without a draft do not count.
func TestDraftSummary(t *testing.T) {
	e := newAccountEnv()
	c, _ := e.start(t)
	want := func(what string, want local.DraftSnapshot) {
		t.Helper()
		if got := snapOf[local.DraftSnapshot](c); got != want {
			t.Fatalf("%s: %+v, want %+v", what, got, want)
		}
	}
	smsLogin(e, c, "u_1")
	want("no draft", local.DraftSnapshot{})
	c.OpenStudy()
	c.StudySetSide(rules.Black)
	want("only the kings", local.DraftSnapshot{})
	c.StudyStandard()
	c.StudySetSide(rules.Black)
	pause(c, e.clock)
	want("set up", local.DraftSnapshot{Kept: true, Turn: rules.Black})
	c.StudyStart()
	playStudy(t, c, "h9g7", "h2e2", "b9c7")
	c.StudyJump(1)
	played := local.DraftSnapshot{Kept: true, Playing: true, Total: 3, Turn: rules.Red}
	want("played", played)
	c.StudyToSandbox()
	trial := move(t, "h2e2")
	c.SandboxTap(trial.From)
	c.SandboxTap(trial.To)
	want("tried in a sandbox", played)
	c.CloseStudy()
	want("closed", played)

	if err := c.OpenReplay(rules.StartFEN, nil); err != nil {
		t.Fatal(err)
	}
	c.ReplayToStudy()
	c.StudyClear()
	c.CloseStudy()
	want("after a study of a replay", played)

	c.Logout()
	want("signed out", local.DraftSnapshot{})
	smsLogin(e, c, "u_2")
	want("another account", local.DraftSnapshot{})
	c.Logout()
	smsLogin(e, c, "u_1")
	want("back", played)

	c.OpenStudy()
	c.Sync()
	e.storage.err = errors.New("full")
	c.StudyJump(0)
	want("not written", played) // what the next opening finds
}

// Saving and then ending or restarting: only once the server has the whole
// line, and only when the study is still the one saved.
func TestStudySave(t *testing.T) {
	e := newAccountEnv()
	c, _ := e.start(t)
	study := func() local.StudySnapshot { return snapOf[local.StudySnapshot](c) }
	kept := func() record.Snapshot { return snapOf[record.Snapshot](c) }
	smsLogin(e, c, "u_1")
	c.OpenStudy()
	c.StudyStandard()
	e.http.set("POST /v1/records", `{"id":"r0"}`)
	c.StudySave("position", false, local.StudyStay) // a position without moves
	if kept().SavedID != "r0" || study().Playing {
		t.Fatalf("position not kept: %+v", kept())
	}
	c.StudyStart()
	playStudy(t, c, "h2e2", "h9g7", "b0c2")
	c.StudyJump(1)

	e.http.set("POST /v1/records", `{"id":"r1"}`)
	c.StudySave("part", false, local.StudyStay)
	if s := study(); kept().SavedID != "r1" || !s.Unsaved || s.Ply != 1 {
		t.Fatalf("part of the line counts as all of it: %+v", s)
	}
	e.http.set("POST /v1/records", &protocol.Error{Code: "record-quota-full"})
	c.StudySave("all", true, local.StudyEnd)
	if s := study(); kept().SavedID != "" || !s.Playing || s.Total != 3 || s.Ply != 1 || !s.Unsaved {
		t.Fatalf("after a failed save %+v", s)
	}
	e.http.set("POST /v1/records", `{"id":"r2"}`)
	c.StudySave("all", true, local.StudyRestart)
	if s := study(); kept().SavedID != "r2" || !s.Playing || s.Total != 0 {
		t.Fatalf("saved and restarted: %+v", s)
	}
	if moves := e.http.last("POST /v1/records").(protocol.RecordInput).Moves; len(moves) != 3 {
		t.Fatalf("saved %v, want the whole line", moves)
	}
	playStudy(t, c, "h2e2")
	c.StudySave("all", true, local.StudyStay)
	if study().Unsaved {
		t.Fatal("the whole line is saved")
	}
	playStudy(t, c, "h9g7")
	if !study().Unsaved {
		t.Fatal("a move after the save is not saved")
	}
	c.StudySave("all", true, local.StudyEnd)
	if s := study(); s.Playing || s.Editor.Squares != standard() || s.Editor.Side != rules.Red {
		t.Fatalf("saved and ended: %+v", s)
	}
}

func standard() [rules.Squares]rules.Piece {
	e, _ := local.EditorFrom(rules.StartFEN)
	return e.Snapshot().Squares
}

// failingLoad is storage that cannot be read while fail is on.
type failingLoad struct {
	*savingStorage
	fail bool
}

func (s *failingLoad) Load(key string) ([]byte, error) {
	if s.fail {
		return nil, errors.New("io")
	}
	return s.savingStorage.Load(key)
}

// A draft that could not be read is not written over.
func TestDraftKeptAfterFailedRead(t *testing.T) {
	e := newAccountEnv()
	c, _ := e.start(t)
	smsLogin(e, c, "u_1")
	c.OpenStudy()
	c.StudyStandard()
	c.CloseStudy()
	c.Sync()
	before, _ := e.storage.Load("study/u_1")
	st := &failingLoad{savingStorage: e.storage, fail: true}
	c.post(func() { c.p.Storage = st })
	c.OpenStudy()
	c.Sync()
	st.fail = false
	c.StudyFlip()
	if s := snapOf[local.StudySnapshot](c); !s.Active || !s.DraftFailed || s.Kept {
		t.Errorf("study %+v", s)
	}
	if after, _ := e.storage.Load("study/u_1"); len(before) == 0 || string(after) != string(before) {
		t.Errorf("draft %s, was %s", after, before)
	}
}

// Steps asked for before the first is answered all count.
func TestStepsInARow(t *testing.T) {
	c, _ := newAccountEnv().start(t)
	if err := c.OpenReplay(rules.StartFEN, []rules.Move{move(t, "h2e2"), move(t, "h9g7"), move(t, "h0g2")}); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		c.ReplayStep(1)
	}
	c.ReplayStep(-1)
	if s := snapOf[local.ReplaySnapshot](c); s.Ply != 2 {
		t.Errorf("replay at %d, want 2", s.Ply)
	}
	c.OpenStudy()
	c.StudyStep(1) // while the position is set up: nothing
	c.StudyStandard()
	c.StudyStart()
	playStudy(t, c, "h2e2", "h9g7")
	c.StudyStep(-1)
	c.StudyStep(-1)
	c.StudyStep(-1)
	c.StudyStep(1)
	if s := snapOf[local.StudySnapshot](c); s.Ply != 1 {
		t.Errorf("study at %d, want 1", s.Ply)
	}
}
