package core

import (
	"strings"
	"testing"

	"github.com/nova-digital-tech/xiaoju-clients/core/online"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/core/record"
	"github.com/nova-digital-tech/xiaoju-clients/platform/mock"
	"github.com/nova-digital-tech/xiaoju-core/rules"
	"github.com/nova-digital-tech/xiaoju-core/rules/jieqi"
)

// ended is pg as the server holds it once it ended by agreement, and its game-end.
func ended(pg protocol.Game) (protocol.Game, protocol.GameEnd) {
	reason := "draw-agreed"
	pg.Status = protocol.Status{Over: true, Reason: &reason}
	pg.Clock.Active = nil
	pg.Digest = online.Digest(pg.GameID, pg.Seq, pg.Fen, pg.Status)
	return pg, protocol.GameEnd{Head: protocol.Head{Type: protocol.TypeGameEnd}, GameID: pg.GameID, Reason: reason, Seq: pg.Seq, Digest: pg.Digest}
}

// The end of the game arrives before moves the client missed. The result is
// shown at once, but the game is recorded only when the rest has come, by
// sync or, when that fails, by get-game; a repeated game-end adds nothing.
func TestOnlineEndWaitsForTheWholeGame(t *testing.T) {
	for _, viaGame := range []bool{false, true} {
		c, gs, server, _ := onlineCore(t, serverGame(t, "red"))
		c.post(func() { c.records.Load("u_1", false) })
		held, end := ended(serverGame(t, "red", "h2e2", "h9g7"))
		var syncID string
		gs.on = func(sc *mock.ServerConn, typ, id string) {
			switch typ {
			case "sync":
				syncID = id
			case "get-game":
				push(sc, protocol.GameMsg{Head: protocol.Head{Type: protocol.TypeGame, Re: id}, Game: held})
			}
		}
		sc := server.Last()
		push(sc, end)
		c.Sync()
		if s := onlineSnap(c); !s.Over || s.Final || s.Board.CanMove || len(s.Moves) != 0 || syncID == "" || snapOf[record.Snapshot](c).Total != 0 {
			t.Fatalf("before the sync: over=%v final=%v canMove=%v moves=%v sync=%q records=%d",
				s.Over, s.Final, s.Board.CanMove, s.Moves, syncID, snapOf[record.Snapshot](c).Total)
		}
		if viaGame {
			refuse(sc, syncID, "unavailable")
			c.Sync()
			if s := onlineSnap(c); s.Final || snapOf[record.Snapshot](c).Total != 0 {
				t.Fatalf("after the failed sync: final=%v", s.Final)
			}
			push(sc, protocol.GameMsg{Head: protocol.Head{Type: protocol.TypeGame}, Game: held}) // as after a reconnect
		} else {
			push(sc, stepsMsg(held, syncID, 0))
		}
		push(sc, end) // sent again
		c.Sync()
		s, r := onlineSnap(c), snapOf[record.Snapshot](c)
		if !s.Final || len(s.Moves) != 2 || r.Total != 1 || strings.Join(r.Games[0].Moves, " ") != "h2e2 h9g7" {
			t.Fatalf("viaGame=%v: final=%v moves=%v records=%+v", viaGame, s.Final, s.Moves, r.Games)
		}
	}
}

// The game ends while the user's last move is still being sent: the move is
// not part of the record unless the server confirms it.
func TestOnlineEndWithMoveBeingSent(t *testing.T) {
	c, gs, server, _ := onlineCore(t, serverGame(t, "red"))
	c.post(func() { c.records.Load("u_1", false) })
	held, end := ended(serverGame(t, "red"))
	var moveID string
	gs.on = func(sc *mock.ServerConn, typ, id string) {
		switch typ {
		case "move":
			moveID = id
		case "sync":
			push(sc, stepsMsg(held, id, 0))
		}
	}
	tap(c, "h2", "e2")
	sc := server.Last()
	push(sc, end)
	c.Sync()
	if s := onlineSnap(c); !s.Over || s.Final || snapOf[record.Snapshot](c).Total != 0 {
		t.Fatalf("move still sent: over=%v final=%v records=%d", s.Over, s.Final, snapOf[record.Snapshot](c).Total)
	}
	refuse(sc, moveID, "game-over")
	c.Sync()
	s, r := onlineSnap(c), snapOf[record.Snapshot](c)
	if !s.Final || len(s.Moves) != 0 || r.Total != 1 || len(r.Games[0].Moves) != 0 {
		t.Fatalf("after the refusal: final=%v moves=%v records=%+v", s.Final, s.Moves, r.Games)
	}
	checkPosition(t, s, rules.StartFEN)
}

// A jieqi game is not checked on the part of it that is here: with moves
// missing the check waits, and it is made once they have come.
func TestOnlineJieqiCheckWaitsForTheWholeGame(t *testing.T) {
	js := newJieqiServer(t)
	c, gs, server, rec := onlineCore(t, js.pg)
	var steps []protocol.Step
	var last protocol.Move
	for range 2 { // two moves the client never got
		last = js.play(js.full.LegalMoves()[0], "")
		steps = append(steps, last.Step)
	}
	winner, reason := "black", "resign"
	st := protocol.Status{Over: true, Winner: &winner, Reason: &reason}
	var syncID string
	gs.on = func(_ *mock.ServerConn, typ, id string) {
		if typ == "sync" {
			syncID = id
		}
	}
	sc := server.Last()
	push(sc, js.end("", st, js.start))
	c.Sync()
	if s := onlineSnap(c); !s.Over || s.Final || s.Check != online.CheckNone || syncID == "" {
		t.Fatalf("before the sync: over=%v final=%v check=%v sync=%q", s.Over, s.Final, s.Check, syncID)
	}
	push(sc, protocol.Steps{Head: protocol.Head{Type: protocol.TypeSteps, Re: syncID}, FromSeq: 0, Seq: 2, Steps: steps,
		Fen: js.full.View(jieqi.RedViewer).FEN(), Clock: last.Clock, Digest: js.digest(st)})
	c.Sync()
	if s := onlineSnap(c); !s.Final || s.Check != online.CheckPassed || len(s.Moves) != 2 || count(rec, DealCheckFailed{"g_j"}) != 0 {
		t.Fatalf("after the sync: final=%v check=%v moves=%v notes=%q", s.Final, s.Check, s.Moves, notes(rec))
	}
}
