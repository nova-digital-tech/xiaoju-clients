package core

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/core/local"
	"github.com/nova-digital-tech/xiaoju-clients/core/online"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/platform/mock"
	"github.com/nova-digital-tech/xiaoju-core/rules"
	"github.com/nova-digital-tech/xiaoju-core/rules/jieqi"
)

const (
	jieqiSeed = "0123456789abcdef0123456789abcdef"
	jieqiSalt = "5f2c8e0b9a4d7163c0e1f2a3b4c5d6e7"
)

// jieqiServer is the fake server's side of jieqi game g_j: it holds the full
// game and writes each message as red, the user, receives it.
type jieqiServer struct {
	t     *testing.T
	start string // the deal
	full  *jieqi.Game
	pg    protocol.Game // the game-start red gets
}

func newJieqiServer(t *testing.T) *jieqiServer {
	t.Helper()
	start, err := jieqi.SeededStart(jieqiSeed)
	if err != nil {
		t.Fatal(err)
	}
	full, err := jieqi.NewGame(start)
	if err != nil {
		t.Fatal(err)
	}
	js := &jieqiServer{t: t, start: start, full: full}
	masked := full.View(jieqi.RedViewer).FEN()
	js.pg = serverGame(t, "red")
	js.pg.GameID, js.pg.Game, js.pg.StartFen, js.pg.Fen = "g_j", "jieqi", masked, masked
	js.pg.Digest = protocol.Digest("g_j", 0, masked, js.pg.Status)
	js.pg.Deal = &protocol.Deal{Commitment: jieqi.Commitment(start, jieqiSalt)}
	return js
}

func (js *jieqiServer) status() protocol.Status {
	rs := js.full.Status()
	if !rs.Over {
		return protocol.Status{}
	}
	reason := string(rs.Reason)
	s := protocol.Status{Over: true, Reason: &reason}
	if !rs.Drawn {
		w := rs.Winner.String()
		s.Winner = &w
	}
	return s
}

func (js *jieqiServer) digest(s protocol.Status) string {
	return protocol.Digest("g_j", js.full.Plies(), js.full.View(jieqi.RedViewer).FEN(), s)
}

// play makes a move and returns the move message red gets for it.
func (js *jieqiServer) play(m rules.Move, re string) protocol.Move {
	js.t.Helper()
	side := js.full.SideToMove().String()
	if err := js.full.Play(m); err != nil {
		js.t.Fatalf("server move %v: %v", m, err)
	}
	active := js.full.SideToMove().String()
	clock := protocol.Clock{RedMs: 600000, BlackMs: 600000, Active: &active, DeadlineAt: new(int64(serverEpoch + 60000))}
	step := protocol.Step{Ply: js.full.Plies(), Move: m.String(), Side: side, Check: js.full.InCheck(), Clock: clock}
	if p, ok := js.full.LastReveal(); ok {
		l := p.String()
		step.Revealed = &l
	}
	if c, ok := js.full.LastCapture(jieqi.RedViewer); ok {
		l := c.Piece.String()
		if c.Piece.Kind == rules.NoKind { // a dark piece black took
			l = "X"
		}
		step.Captured = &l
	}
	return protocol.Move{Head: protocol.Head{Type: protocol.TypeMove, Re: re}, Seq: js.full.Plies(), Step: step,
		Fen: js.full.View(jieqi.RedViewer).FEN(), Clock: clock, Digest: js.digest(js.status())}
}

// end is the game-end publishing the deal start.
func (js *jieqiServer) end(re string, s protocol.Status, start string) protocol.GameEnd {
	return protocol.GameEnd{Head: protocol.Head{Type: protocol.TypeGameEnd, Re: re}, GameID: "g_j", Winner: s.Winner, Reason: *s.Reason,
		Seq: js.full.Plies(), Digest: js.digest(s),
		Deal: &protocol.Deal{Commitment: js.pg.Deal.Commitment, Start: &start, Salt: &[]string{jieqiSalt}[0]}}
}

// lastMove is the move of the move request the client sent last.
func lastMove(t *testing.T, sc *mock.ServerConn) rules.Move {
	t.Helper()
	sent := sc.Sent()
	var req protocol.MoveRequest
	json.Unmarshal(sent[len(sent)-1], &req)
	m, err := rules.ParseMove(req.Move)
	if err != nil {
		t.Fatalf("move request %s: %v", sent[len(sent)-1], err)
	}
	return m
}

// A whole jieqi game, to the end the rules give it: the client follows the
// server from the masked position, with what each move turned over and took
// as red is told, and the deal published at the end passes the check.
func TestOnlineJieqiFullGamePassesCheck(t *testing.T) {
	js := newJieqiServer(t)
	c, gs, server, rec := onlineCore(t, js.pg)
	sc := server.Last()
	finish := func(sc *mock.ServerConn) {
		if s := js.status(); s.Over {
			push(sc, js.end("", s, js.start))
		}
	}
	gs.on = func(sc *mock.ServerConn, typ, id string) {
		if typ != "move" {
			t.Errorf("request %s", typ)
			return
		}
		// Nothing is shown before the reply: the move may turn a piece over.
		if s := onlineSnap2(c); !s.Sending || len(s.Moves) != js.full.Plies() || s.Board.CanMove {
			t.Errorf("before the reply: sending=%v moves=%d canMove=%v", s.Sending, len(s.Moves), s.Board.CanMove)
		}
		push(sc, js.play(lastMove(t, sc), id))
		finish(sc)
	}

	if s := onlineSnap(c); s.Game != online.GameJieqi || !s.Board.Squares[0].Dark || s.Board.Squares[0].Piece.Kind != rules.NoKind || !s.Board.CanMove {
		t.Fatalf("start: game=%q a0=%+v canMove=%v", s.Game, s.Board.Squares[0], s.Board.CanMove)
	}
	// No takeback and no sandbox in jieqi.
	c.OnlineAsk(online.AskTakeback)
	c.Sync()
	if count(rec, Toast{"takeback-disabled"}) != 1 || len(sentTypes(sc)) != 0 {
		t.Fatalf("takeback: notes=%q sent=%v", notes(rec), sentTypes(sc))
	}
	c.OnlineToSandbox()
	if s := snapOf[local.SandboxSnapshot](c); s.Active {
		t.Fatal("sandbox opened on a jieqi position")
	}

	for !js.full.Status().Over {
		before := js.full.Plies()
		// A capture when there is one, so that dark pieces are taken by both sides.
		ms := js.full.LegalMoves()
		m := ms[js.full.Plies()*7%len(ms)]
		for _, lm := range ms {
			if js.full.PieceAt(lm.To) != (rules.Piece{}) {
				m = lm
				break
			}
		}
		if js.full.SideToMove() == rules.Red {
			c.OnlineTap(m.From)
			c.OnlineTap(m.To)
		} else {
			push(sc, js.play(m, ""))
			finish(sc)
		}
		c.Sync()
		if js.full.Plies() != before+1 {
			t.Fatalf("move %d not played: the client sent %v", before+1, sentTypes(sc))
		}
	}

	s := onlineSnap(c)
	if !s.Over || s.Check != online.CheckPassed {
		t.Fatalf("end: over=%v check=%v notes=%q", s.Over, s.Check, notes(rec))
	}
	if want := js.status(); s.Result.Reason != *want.Reason || len(s.Moves) != js.full.Plies() {
		t.Fatalf("end: result=%+v after %d moves, the server has %+v after %d", s.Result, len(s.Moves), *want.Reason, js.full.Plies())
	}
	// The client never had to fetch the position: every digest agreed.
	if got := sentTypes(sc); slices.ContainsFunc(got, func(typ string) bool { return typ != "move" }) {
		t.Fatalf("sent %v", got)
	}
	var want []board.Cell
	known, hidden := false, false
	for _, cp := range js.full.Captured(jieqi.RedViewer) {
		want = append(want, board.Cell{Piece: cp.Piece, Dark: cp.Dark})
		known = known || cp.Dark && cp.Piece.Kind != rules.NoKind
		hidden = hidden || cp.Dark && cp.Piece.Kind == rules.NoKind
	}
	if !slices.Equal(s.Board.Captured, want) {
		t.Fatalf("captured %+v, red sees %+v", s.Board.Captured, want)
	}
	if !known || !hidden {
		t.Fatalf("the game took no dark piece on one side: by red %v, by black %v", known, hidden)
	}
}

// onlineSnap2 is onlineSnap for a caller already on the core's queue.
func onlineSnap2(c *Core) (s online.Snapshot) {
	for _, sn := range c.snaps {
		if v, ok := sn.clone().(online.Snapshot); ok {
			s = v
		}
	}
	return s
}

// The server committed to one deal and played another: the piece red turned
// over is not the one the published deal has there.
func TestOnlineJieqiWrongDealRaisesCheckFailed(t *testing.T) {
	js := newJieqiServer(t)
	m := js.full.LegalMoves()[0]
	// Another deal with another piece on the square red moves from.
	other := ""
	for _, seed := range []string{"00000000000000000000000000000001", "00000000000000000000000000000002", "00000000000000000000000000000003", "00000000000000000000000000000004"} {
		start, _ := jieqi.SeededStart(seed)
		g, err := jieqi.NewGame(start)
		if err != nil {
			t.Fatal(err)
		}
		if g.PieceAt(m.From) != js.full.PieceAt(m.From) {
			other = start
			break
		}
	}
	if other == "" {
		t.Fatal("no other deal found")
	}
	js.pg.Deal.Commitment = jieqi.Commitment(other, jieqiSalt)

	c, gs, server, rec := onlineCore(t, js.pg)
	gs.on = func(sc *mock.ServerConn, typ, id string) {
		switch typ {
		case "move":
			push(sc, js.play(lastMove(t, sc), id))
		case "resign":
			winner, reason := "black", "resign"
			push(sc, js.end(id, protocol.Status{Over: true, Winner: &winner, Reason: &reason}, other))
		}
	}
	c.OnlineTap(m.From)
	c.OnlineTap(m.To)
	c.Sync()
	if s := onlineSnap(c); len(s.Moves) != 1 || s.Board.Squares[m.To].Dark || s.Check != online.CheckNone {
		t.Fatalf("after the move: moves=%v to=%+v check=%v", s.Moves, s.Board.Squares[m.To], s.Check)
	}
	c.OnlineResign()
	c.Sync()
	s := onlineSnap(c)
	if !s.Over || s.Check != online.CheckFailed {
		t.Fatalf("end: over=%v check=%v notes=%q", s.Over, s.Check, notes(rec))
	}
	// The same finished game shown again keeps the result of the check.
	pg := js.pg
	pg.Status, pg.Seq, pg.Fen = protocol.Status{Over: true, Winner: s2p("black"), Reason: s2p("resign")}, 1, js.full.View(jieqi.RedViewer).FEN()
	push(server.Last(), protocol.GameMsg{Head: protocol.Head{Type: protocol.TypeGame}, Game: pg})
	c.Sync()
	if s := onlineSnap(c); s.Check != online.CheckFailed {
		t.Fatalf("check after the game shown again: %v", s.Check)
	}
}

func s2p(s string) *string { return &s }
