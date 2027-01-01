package core

import (
	"bytes"
	"errors"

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

// draftKey is where the account signed in keeps its draft of the study.
func (c *Core) draftKey() string { return "study/" + c.me }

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
		me := c.account.Name()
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

// LocalToSandbox opens a sandbox on the position the local game shows. It
// returns the request's number, as OnlineToSandbox does.
func (c *Core) LocalToSandbox() int {
	return c.askSandbox(func() *local.Sandbox {
		if c.local == nil {
			return nil
		}
		s, err := c.local.Sandbox() // a played position always parses
		if err != nil {
			return nil
		}
		return s
	})
}

// OnlineToSandbox opens a sandbox on the position of the online xiangqi game;
// a jieqi game opens none. It returns the request's number: the next
// local.SandboxSnapshot with that Ask is the answer, Active when the sandbox
// opened and not when it did not, so that the UI never waits for one that
// will not come, nor takes an older sandbox's snapshot for this one's.
func (c *Core) OnlineToSandbox() int {
	return c.askSandbox(func() *local.Sandbox {
		fen, flipped, ok := c.online.Position()
		if !ok {
			return nil
		}
		s, err := local.NewSandbox(fen) // a played position always parses
		if err != nil {
			return nil
		}
		if flipped {
			s.Flip()
		}
		return s
	})
}

// askSandbox numbers a request for a game's sandbox and answers it on the
// queue: with the sandbox open makes, or, when it makes none, with the
// sandbox as it is.
func (c *Core) askSandbox(open func() *local.Sandbox) int {
	id := int(c.sandboxAsks.Add(1))
	c.post(func() {
		c.sandboxAsk = id
		if s := open(); s != nil {
			c.setSandbox(s)
			return
		}
		c.setSandbox(c.sandbox)
	})
	return id
}

// SandboxTap handles a tap on a square of the sandbox's board.
func (c *Core) SandboxTap(s rules.Square) {
	c.onSandbox(func(sb *local.Sandbox) { sb.Tap(s) })
}

// SandboxUndo takes back the last trial move.
func (c *Core) SandboxUndo() {
	c.onSandbox(func(sb *local.Sandbox) { sb.Undo() })
}

// SandboxReset goes back to the position the sandbox was opened on.
func (c *Core) SandboxReset() {
	c.onSandbox(func(sb *local.Sandbox) { _ = sb.Reset() })
}

// SandboxJump shows the position after the first n trial moves, SandboxStep the one
// d moves on from that shown.
func (c *Core) SandboxJump(n int) {
	c.onSandbox(func(sb *local.Sandbox) { sb.Jump(n) })
}
func (c *Core) SandboxStep(d int) {
	c.onSandbox(func(sb *local.Sandbox) { sb.Step(d) })
}

// CloseSandbox closes the sandbox and discards its trial moves. It is numbered
// in the same series as the requests for a game's sandbox, and returns its
// number: the core works in order, so a local.SandboxSnapshot whose Ask is
// that number or more says that this closing is done, also when there was no
// sandbox yet to close, and that every request before it was answered.
func (c *Core) CloseSandbox() int {
	id := int(c.sandboxAsks.Add(1))
	c.post(func() {
		c.sandboxAsk = id
		c.setSandbox(nil)
	})
	return id
}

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

// ReplayFirst goes back to the start of the replay.
func (c *Core) ReplayFirst() { c.ReplayJump(0) }

// ReplayJump shows the position after the first n moves of the replay, n
// clamped to the game.
func (c *Core) ReplayJump(n int) {
	c.onReplay(func(r *local.Replay) { r.Jump(n) })
}

// ReplayStep goes d moves on from the position shown, back for a negative d. Counted
// here, steps asked for in quick succession all count; so do StudyStep's and SandboxStep's.
func (c *Core) ReplayStep(d int) {
	c.onReplay(func(r *local.Replay) { r.Step(d) })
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

func (c *Core) setSandbox(s *local.Sandbox) {
	c.sandbox = s
	c.publishSandbox()
}

func (c *Core) publishSandbox() {
	var v local.SandboxSnapshot
	if c.sandbox != nil {
		v = c.sandbox.Snapshot()
	}
	v.Ask = c.sandboxAsk
	publish(c, v)
}

func (c *Core) onSandbox(f func(*local.Sandbox)) {
	c.post(func() {
		if c.sandbox != nil {
			f(c.sandbox)
			c.publishSandbox()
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

func (c *Core) onReplay(f func(*local.Replay)) {
	c.post(func() {
		if c.replay != nil {
			f(c.replay)
			publish(c, c.replay.Snapshot())
		}
	})
}
