package core

import (
	"bytes"
	"errors"

	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/core/local"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/core/record"
	"github.com/nova-digital-tech/xiaoju-clients/platform"
	"github.com/nova-digital-tech/xiaoju-core/rules"
)

// The UI's calls into 模拟棋局 (local.Study), the sandbox and replay. Each
// change publishes the tool's new snapshot (local.StudySnapshot,
// local.SandboxSnapshot, local.ReplaySnapshot); closing a tool publishes its
// zero snapshot. A local.DraftSnapshot follows the draft, with the study closed
// too. Calls to a tool that is not open are ignored.

// guestStudyKey holds the draft of this device's guest, as the guest's records
// have their own file.
const guestStudyKey = "study-guest"

// draftKey is where the account signed in keeps its draft of the study.
func (c *Core) draftKey() string {
	if c.account.Me().Guest {
		return guestStudyKey
	}
	return "study/" + c.me
}

// OpenStudy opens the study on the draft this device keeps for the account, or
// with only the two kings when there is none that can be read. When the storage
// failed, the draft may still be there: the study is then not kept.
func (c *Core) OpenStudy() {
	c.post(func() {
		s, err := c.keptStudy()
		if err != nil {
			c.setStudy(s, "")
			c.draftFailed = true
			c.publishStudy()
			return
		}
		c.setStudy(s, c.draftKey())
	})
}

// keptStudy is the draft, or a new study when there is none that can be read; err
// says that the storage failed.
func (c *Core) keptStudy() (*local.Study, error) {
	data, err := c.p.Storage.Load(c.draftKey())
	if err == nil {
		if kept, err := local.StudyFrom(data); err == nil {
			return kept, nil
		}
	} else if !errors.Is(err, platform.ErrNotFound) {
		return local.NewStudy(), err
	}
	return local.NewStudy(), nil
}

// ReplayToStudy opens the study on the position the replay shows. It neither
// reads nor writes a draft.
func (c *Core) ReplayToStudy() {
	c.post(func() {
		if c.replay == nil {
			return
		}
		if s, err := c.replay.Study(); err == nil { // a replayed position always parses
			c.setStudy(s, "")
		}
	})
}

// CloseStudy closes the study, and the sandbox opened from it. Its draft stays.
func (c *Core) CloseStudy() { c.post(func() { c.setStudy(nil, "") }) }

// The changes of the position while it is set up. StudyPlace puts p on the
// empty square s, if one of its kind is left; StudyMove moves the piece on
// from to the empty square to; StudyRemove takes one off, never a king;
// StudyReplace sets up fen, one of local.ReadPosition.
func (c *Core) StudyPlace(p rules.Piece, s rules.Square) {
	c.onEditor(func(e *local.Editor) { e.Place(p, s) })
}
func (c *Core) StudyMove(from, to rules.Square) {
	c.onEditor(func(e *local.Editor) { e.Move(from, to) })
}
func (c *Core) StudyRemove(s rules.Square) { c.onEditor(func(e *local.Editor) { e.Remove(s) }) }
func (c *Core) StudySetSide(side rules.Color) {
	c.onEditor(func(e *local.Editor) { e.SetSide(side) })
}
func (c *Core) StudyStandard()          { c.onEditor((*local.Editor).Standard) }
func (c *Core) StudyClear()             { c.onEditor((*local.Editor).Clear) }
func (c *Core) StudyReplace(fen string) { c.onEditor(func(e *local.Editor) { _ = e.Replace(fen) }) }
func (c *Core) StudyUndo()              { c.onEditor(func(e *local.Editor) { e.Undo() }) }

// StudyFlip turns the study's board round.
func (c *Core) StudyFlip() { c.onStudy((*local.Study).Flip) }

// StudyStart begins the game on the position set up, unless the snapshot's
// Editor.Problem names a reason against it. StudyEnd goes back to that position,
// and StudyRestart begins the game on it again.
func (c *Core) StudyStart()   { c.onStudy(func(s *local.Study) { s.Start() }) }
func (c *Core) StudyEnd()     { c.onStudy((*local.Study).End) }
func (c *Core) StudyRestart() { c.onStudy((*local.Study).Restart) }

// StudyTap handles a tap on a square of the game's board, StudyJump shows the
// position after the first n moves, and StudyBranch answers whether the move
// that waits (StudySnapshot.Replacing) replaces those after it.
func (c *Core) StudyTap(sq rules.Square) { c.onStudy(func(s *local.Study) { s.Tap(sq) }) }
func (c *Core) StudyJump(n int)          { c.onStudy(func(s *local.Study) { s.Jump(n) }) }
func (c *Core) StudyStep(d int)          { c.onStudy(func(s *local.Study) { s.Step(d) }) }
func (c *Core) StudyBranch(replace bool) { c.onStudy(func(s *local.Study) { s.Branch(replace) }) }

// StudyToSandbox opens a sandbox on the position the game shows.
func (c *Core) StudyToSandbox() {
	c.post(func() {
		if c.study == nil {
			return
		}
		if s, ok := c.study.Sandbox(); ok {
			c.setSandbox(s)
		}
	})
}

// StudySave keeps the study on the server under name: the position set up, or
// the game up to the position shown, or all of it when whole. Once it is kept
// the study does then; a failure, or a study changed meanwhile, leaves it as
// it is. The answer is record.Snapshot's, as for every saved game.
func (c *Core) StudySave(name string, whole bool, then local.StudyThen) {
	c.post(func() {
		s := c.study
		if s == nil {
			return
		}
		p, rev, ok := s.Record(whole)
		if !ok {
			return
		}
		me := c.account.Me().Name
		in := record.Input(protocol.SourceSimulation, p.Start, p.Moves, p.Status, protocol.BySide[string]{Red: me, Black: me}, c.p.Clock.Now().UnixMilli())
		in.Name = name
		c.records.Save(in, func() {
			if s == c.study {
				s.Saved(rev, len(p.Moves), then)
				c.studyChanged()
			}
		})
	})
}

// LocalToSandbox opens a sandbox on the position the local game shows.
func (c *Core) LocalToSandbox() {
	c.post(func() {
		if c.local == nil {
			return
		}
		if s, err := c.local.Sandbox(); err == nil { // a played position always parses
			c.setSandbox(s)
		}
	})
}

// OnlineToSandbox opens a sandbox on the position of the online xiangqi game;
// a jieqi game opens none.
func (c *Core) OnlineToSandbox() {
	c.post(func() {
		fen, flipped, ok := c.online.Position()
		if !ok {
			return
		}
		if s, err := local.NewSandbox(fen); err == nil { // a played position always parses
			if flipped {
				s.Flip()
			}
			c.setSandbox(s)
		}
	})
}

// SandboxTap handles a tap on a square of the sandbox's board.
func (c *Core) SandboxTap(s rules.Square) {
	c.onSandbox(func(sb *local.Sandbox) []board.Event { return sb.Tap(s) })
}

// SandboxUndo takes back the last trial move.
func (c *Core) SandboxUndo() {
	c.onSandbox(func(sb *local.Sandbox) []board.Event { sb.Undo(); return nil })
}

// SandboxReset goes back to the position the sandbox was opened on.
func (c *Core) SandboxReset() {
	c.onSandbox(func(sb *local.Sandbox) []board.Event { _ = sb.Reset(); return nil })
}

// SandboxJump shows the position after the first n trial moves, SandboxStep the one
// d moves on from that shown.
func (c *Core) SandboxJump(n int) {
	c.onSandbox(func(sb *local.Sandbox) []board.Event { sb.Jump(n); return nil })
}
func (c *Core) SandboxStep(d int) {
	c.onSandbox(func(sb *local.Sandbox) []board.Event { sb.Step(d); return nil })
}

// CloseSandbox closes the sandbox and discards its trial moves.
func (c *Core) CloseSandbox() { c.post(func() { c.setSandbox(nil) }) }

// OpenReplay opens the game that started at start and played moves, at its
// start, replacing a replay already open. It returns the errors of
// local.NewReplay, and then opens nothing.
func (c *Core) OpenReplay(start string, moves []rules.Move) error {
	r, err := local.NewReplay(start, moves)
	if err != nil {
		return err
	}
	c.post(func() { c.setReplay(r) })
	return nil
}

// ReplayFirst, ReplayPrev, ReplayNext and ReplayLast move through the replay.
func (c *Core) ReplayFirst() { c.onReplay((*local.Replay).First) }
func (c *Core) ReplayPrev()  { c.onReplay((*local.Replay).Prev) }
func (c *Core) ReplayNext()  { c.onReplay((*local.Replay).Next) }
func (c *Core) ReplayLast()  { c.onReplay((*local.Replay).Last) }

// ReplayJump shows the position after the first n moves of the replay, n
// clamped to the game.
func (c *Core) ReplayJump(n int) {
	c.onReplay(func(r *local.Replay) []board.Event { return r.Jump(n) })
}

// ReplayStep goes d moves on from the position shown, back for a negative d. Counted
// here, steps asked for in quick succession all count; so do StudyStep's and SandboxStep's.
func (c *Core) ReplayStep(d int) {
	c.onReplay(func(r *local.Replay) []board.Event { return r.Step(d) })
}

// ReplayToSandbox opens a sandbox on the position the replay shows.
func (c *Core) ReplayToSandbox() {
	c.post(func() {
		if c.replay == nil {
			return
		}
		if s, err := c.replay.Sandbox(); err == nil { // a replayed position always parses
			c.setSandbox(s)
		}
	})
}

// CloseReplay closes the replay.
func (c *Core) CloseReplay() {
	c.post(func() {
		c.savedReplay = "" // a saved game still on its way opens no replay
		c.setReplay(nil)
	})
}

// The set and on helpers run on the queue and publish after every change.

func (c *Core) setStudy(s *local.Study, key string) {
	if c.study != nil && c.sandbox != nil {
		c.setSandbox(nil)
	}
	c.study, c.studyKey, c.draftFailed = s, key, false
	if s == nil {
		publish(c, local.StudySnapshot{})
		return
	}
	c.draft = s.Draft()
	c.publishStudy()
}

// studyChanged keeps the draft in step with the study and publishes it.
func (c *Core) studyChanged() {
	if data := c.study.Draft(); c.studyKey != "" && (c.draftFailed || !bytes.Equal(data, c.draft)) {
		c.draftFailed = c.p.Storage.Save(c.studyKey, data) != nil
		c.draft = data
		if !c.draftFailed {
			publish(c, c.study.Summary())
		}
	}
	c.publishStudy()
}

func (c *Core) publishStudy() {
	s := c.study.Snapshot()
	s.DraftFailed, s.Kept = c.draftFailed, c.studyKey != "" && !c.draftFailed
	publish(c, s)
}

func (c *Core) onStudy(f func(*local.Study)) {
	c.post(func() {
		if c.study != nil {
			f(c.study)
			c.studyChanged()
		}
	})
}

func (c *Core) onEditor(f func(*local.Editor)) {
	c.onStudy(func(s *local.Study) { s.Edit(f) })
}

// studyAccount follows the account now signed in. A guest who logged in, to
// save what is open, goes on with it in the account, whose draft it becomes;
// any other change closes the study.
func (c *Core) studyAccount(wasGuest bool) {
	switch {
	case c.study == nil:
	case !wasGuest || c.account.Me().Guest:
		c.setStudy(nil, "")
	case c.studyKey != "":
		c.studyKey, c.draft = c.draftKey(), nil
		c.studyChanged()
		if !c.draftFailed {
			_ = c.p.Storage.Delete(guestStudyKey)
		}
	}
}

func (c *Core) setSandbox(s *local.Sandbox) {
	c.sandbox = s
	if s == nil {
		publish(c, local.SandboxSnapshot{})
		return
	}
	publish(c, s.Snapshot())
}

func (c *Core) onSandbox(f func(*local.Sandbox) []board.Event) {
	c.post(func() {
		if c.sandbox != nil {
			f(c.sandbox)
			publish(c, c.sandbox.Snapshot())
		}
	})
}

func (c *Core) setReplay(r *local.Replay) {
	c.replay = r
	if r == nil {
		publish(c, local.ReplaySnapshot{})
		return
	}
	publish(c, r.Snapshot())
}

func (c *Core) onReplay(f func(*local.Replay) []board.Event) {
	c.post(func() {
		if c.replay != nil {
			f(c.replay)
			publish(c, c.replay.Snapshot())
		}
	})
}
