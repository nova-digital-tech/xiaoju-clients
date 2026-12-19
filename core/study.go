package core

import (
	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/core/local"
	"github.com/nova-digital-tech/xiaoju-core/rules"
)

// The UI's calls into the editor, the sandbox and replay. Each change
// publishes the tool's new snapshot (local.EditorSnapshot,
// local.SandboxSnapshot, local.ReplaySnapshot); closing a tool publishes its
// zero snapshot. Calls to a tool that is not open are ignored. Board events of
// the sandbox and replay arrive as BoardEvent notifications.

// OpenEditor opens the editor, replacing one already open: on fen, or with
// only the two kings when fen is empty. It returns the error of
// rules.ParseFEN, and then opens nothing.
func (c *Core) OpenEditor(fen string) error {
	e := local.NewEditor()
	if fen != "" {
		var err error
		if e, err = local.EditorFrom(fen); err != nil {
			return err
		}
	}
	c.post(func() { c.setEditor(e) })
	return nil
}

// EditorPlace puts p on the empty square s, if one of its kind is left.
func (c *Core) EditorPlace(p rules.Piece, s rules.Square) {
	c.onEditor(func(e *local.Editor) { e.Place(p, s) })
}

// EditorMove moves the piece on from to the empty square to.
func (c *Core) EditorMove(from, to rules.Square) {
	c.onEditor(func(e *local.Editor) { e.Move(from, to) })
}

// EditorRemove takes the piece off s; kings stay.
func (c *Core) EditorRemove(s rules.Square) { c.onEditor(func(e *local.Editor) { e.Remove(s) }) }

// EditorSetSide chooses the side that moves first.
func (c *Core) EditorSetSide(side rules.Color) {
	c.onEditor(func(e *local.Editor) { e.SetSide(side) })
}

// EditorStandard replaces the position with the standard start.
func (c *Core) EditorStandard() { c.onEditor((*local.Editor).Standard) }

// EditorClear removes every piece but the kings.
func (c *Core) EditorClear() { c.onEditor((*local.Editor).Clear) }

// EditorFlip turns the editor's board round.
func (c *Core) EditorFlip() { c.onEditor((*local.Editor).Flip) }

// EditorStart validates the position. The snapshot then carries either the
// reason and the squares to mark (Error), leaving the local game as it was,
// or the validated position (Start), from which a simulated game, both seats
// the user's, is opened in place of any local game (product doc §8.2).
func (c *Core) EditorStart() {
	c.onEditor(func(e *local.Editor) {
		fen, err := e.Start()
		if err != nil {
			return
		}
		if g, err := c.newLocal(local.Config{Start: fen}); err == nil { // a validated set-up always parses
			c.openLocal(g)
		}
	})
}

// CloseEditor closes the editor.
func (c *Core) CloseEditor() { c.post(func() { c.setEditor(nil) }) }

// OpenSandbox opens a sandbox on the position fen, replacing one already
// open. It returns the error of rules.ParseFEN, and then opens nothing.
func (c *Core) OpenSandbox(fen string) error {
	s, err := local.NewSandbox(fen)
	if err != nil {
		return err
	}
	c.post(func() { c.setSandbox(s) })
	return nil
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

// SandboxFlip turns the sandbox's board round.
func (c *Core) SandboxFlip() {
	c.onSandbox(func(sb *local.Sandbox) []board.Event { sb.Flip(); return nil })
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

// ReplayJump shows the position after the first n moves.
func (c *Core) ReplayJump(n int) {
	c.onReplay(func(r *local.Replay) []board.Event { return r.Jump(n) })
}

// ReplayFlip turns the replay's board round.
func (c *Core) ReplayFlip() {
	c.onReplay(func(r *local.Replay) []board.Event { r.Flip(); return nil })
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

// ReplayToEditor opens the editor on the position the replay shows.
func (c *Core) ReplayToEditor() {
	c.post(func() {
		if c.replay == nil {
			return
		}
		if e, err := c.replay.Editor(); err == nil { // a replayed position always parses
			c.setEditor(e)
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

func (c *Core) setEditor(e *local.Editor) {
	c.editor = e
	if e == nil {
		publish(c, local.EditorSnapshot{})
		return
	}
	publish(c, e.Snapshot())
}

func (c *Core) onEditor(f func(*local.Editor)) {
	c.post(func() {
		if c.editor != nil {
			f(c.editor)
			publish(c, c.editor.Snapshot())
		}
	})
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
			ev := f(c.sandbox)
			publish(c, c.sandbox.Snapshot())
			c.boardEvents(ev)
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
			ev := f(c.replay)
			publish(c, c.replay.Snapshot())
			c.boardEvents(ev)
		}
	})
}

func (c *Core) boardEvents(ev []board.Event) {
	for _, e := range ev {
		c.notify(BoardEvent{e})
	}
}
