package core

import (
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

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

// A jieqi move is not on the board until the server takes it. The board data
// tells that it is being sent, and no longer once the server ends the game or
// the connection is lost, though the pieces stay as they were.
func TestOnlineJieqiSendingEnds(t *testing.T) {
	for _, how := range []string{"the game ends", "the connection is lost"} {
		js := newJieqiServer(t)
		c, gs, server, _ := onlineCore(t, js.pg)
		gs.on = func(*mock.ServerConn, string, string) {} // no answer
		before := onlineSnap(c).Board
		if before.Sending {
			t.Fatal("sending before any move")
		}
		m := js.full.LegalMoves()[0]
		tap(c, m.From.String(), m.To.String())
		if s := onlineSnap(c); !s.Board.Sending || s.Board.CanMove || s.Board.Squares != before.Squares {
			t.Fatalf("%s: while sending: %+v", how, s.Board)
		}
		sc := server.Last()
		if how == "the game ends" {
			winner, reason := "black", "timeout"
			push(sc, js.end("", protocol.Status{Over: true, Winner: &winner, Reason: &reason}, js.start))
		} else {
			sc.Drop()
		}
		c.Sync()
		if s := onlineSnap(c); s.Board.Sending || s.Board.CanMove || s.Board.Squares != before.Squares {
			t.Errorf("after %s: %+v", how, s.Board)
		}
	}
}

// While the connection is lost the game stays shown and takes no move: a
// move being sent is taken back, and the handshake of the reconnect alone
// does not unlock the board, only the server's game that follows it.
func TestOnlineLockedWhileReconnecting(t *testing.T) {
	c, gs, server, _ := onlineCore(t, serverGame(t, "red"))
	held := serverGame(t, "red", "b2e2", "h9g7")
	gs.game = held
	server.OnSend = func(sc *mock.ServerConn, data []byte) { // hello-ok without the game yet
		var m struct{ Type, ID string }
		json.Unmarshal(data, &m)
		if m.Type == "hello" {
			sc.Push(fmt.Appendf(nil, `{"type":"hello-ok","re":%q,"v":1,"now":%d,"account":{"id":"a_1","kind":"guest"},"resume":"game"}`, m.ID, serverEpoch))
		}
	}
	tap(c, "h2", "e2") // never answered
	if s := onlineSnap(c); !s.Sending || s.Reconnecting {
		t.Fatalf("before the drop: sending=%v reconnecting=%v", s.Sending, s.Reconnecting)
	}
	server.Last().Drop()
	c.Sync()
	s := onlineSnap(c)
	if !s.Reconnecting || s.Board.CanMove || s.Sending || len(s.Moves) != 0 || !s.Active {
		t.Fatalf("after the drop: reconnecting=%v canMove=%v sending=%v moves=%v", s.Reconnecting, s.Board.CanMove, s.Sending, s.Moves)
	}
	checkPosition(t, s, rules.StartFEN)

	gs.clock.Advance(time.Minute)
	c.Sync()
	sc := server.Last()
	tap(c, "h2", "e2")
	if s := onlineSnap(c); len(server.Conns()) != 2 || !s.Reconnecting || s.Board.CanMove || len(sentTypes(sc)) != 0 {
		t.Fatalf("after the handshake: conns=%d reconnecting=%v canMove=%v sent=%v", len(server.Conns()), s.Reconnecting, s.Board.CanMove, sentTypes(sc))
	}

	push(sc, protocol.GameMsg{Head: protocol.Head{Type: protocol.TypeGame}, Game: held})
	c.Sync()
	s = onlineSnap(c)
	if s.Reconnecting || !s.Board.CanMove || len(s.Moves) != 2 {
		t.Fatalf("after the game: reconnecting=%v canMove=%v moves=%v", s.Reconnecting, s.Board.CanMove, s.Moves)
	}
	checkPosition(t, s, held.Fen)
	tap(c, "h2", "h4") // the first move after the recovery is sent
	if got := sentTypes(sc); len(got) != 1 || got[0] != "move" {
		t.Fatalf("after the recovery sent %v", got)
	}
}

// The result dialog of an online xiangqi game keeps the game on the server,
// in every mode; not for a guest, a game in progress or a jieqi game.
func TestSaveOnlineGame(t *testing.T) {
	saver := func(c *Core) *[]protocol.RecordInput {
		var saved []protocol.RecordInput
		c.post(func() {
			c.httpDo = func(method, path string, _ url.Values, in, out any, done func(error)) {
				if method+" "+path == "POST /v1/records" {
					saved = append(saved, in.(protocol.RecordInput))
					json.Unmarshal([]byte(`{"id":"r1","name":"n"}`), out)
				}
				done(nil)
			}
		})
		return &saved
	}
	for _, mode := range []string{"rated", "free", "friend"} {
		pg := serverGame(t, "red", "h2e2", "h9g7")
		pg.Mode = mode
		c, _, server, rec := onlineCore(t, pg)
		saved := saver(c)
		c.post(func() { c.records.Load("u_1", false) })
		c.SaveOnlineGame("n") // in progress
		c.Sync()
		_, end := ended(pg)
		push(server.Last(), end)
		c.SaveOnlineGame("我的一局")
		c.Sync()
		if len(*saved) != 1 || (*saved)[0].Name != "我的一局" || (*saved)[0].Source != mode ||
			strings.Join((*saved)[0].Moves, " ") != "h2e2 h9g7" || *(*saved)[0].Result.Reason != "draw-agreed" {
			t.Fatalf("%s: saved %+v", mode, *saved)
		}
		if s := snapOf[record.Snapshot](c); s.SavedID != "r1" || count(rec, Toast{protocol.CodeRegisteredOnly}) != 0 {
			t.Fatalf("%s: savedID=%q notes=%q", mode, s.SavedID, notes(rec))
		}
	}

	// A guest is asked to log in.
	pg := serverGame(t, "red", "h2e2")
	c, _, server, rec := onlineCore(t, pg)
	saved := saver(c)
	c.post(func() { c.records.Load("g_1", true) })
	_, end := ended(pg)
	push(server.Last(), end)
	c.SaveOnlineGame("n")
	c.Sync()
	if len(*saved) != 0 || count(rec, Toast{protocol.CodeRegisteredOnly}) != 1 {
		t.Fatalf("guest: saved %+v notes=%q", *saved, notes(rec))
	}

	// A jieqi game has no record to keep.
	js := newJieqiServer(t)
	c, _, server, _ = onlineCore(t, js.pg)
	saved = saver(c)
	c.post(func() { c.records.Load("u_1", false) })
	winner, reason := "black", "resign"
	push(server.Last(), js.end("", protocol.Status{Over: true, Winner: &winner, Reason: &reason}, js.start))
	c.SaveOnlineGame("n")
	c.Sync()
	if s := onlineSnap(c); !s.Final || len(*saved) != 0 {
		t.Fatalf("jieqi: final=%v saved %+v", s.Final, *saved)
	}
}

// A finished game keeps which players were guests in the local record, and
// reads it back after a restart; the server's record payload has no such field.
func TestOnlineRecordKeepsGuests(t *testing.T) {
	pg := serverGame(t, "red", "h2e2", "h9g7")
	pg.Players.Black = protocol.Player{ID: "g_2", Name: "游客0042", Guest: true}
	pg.Players.Red.Name = "游客0007" // a registered user's nickname
	held, end := ended(pg)
	c, _, server, _ := onlineCore(t, held)
	c.post(func() { c.records.Load("u_1", false) })
	push(server.Last(), end)
	c.Sync()
	r := snapOf[record.Snapshot](c)
	if r.Total != 1 || r.Games[0].Guests != (protocol.BySide[bool]{Black: true}) {
		t.Fatalf("records %+v", r.Games)
	}
	var again record.Snapshot
	m := record.New(record.Config{Storage: c.p.Storage, Publish: func(s record.Snapshot) { again = s }})
	m.Load("u_1", false)
	if again.Total != 1 || again.Games[0].Guests != (protocol.BySide[bool]{Black: true}) || again.Games[0].Players.Black != "游客0042" {
		t.Fatalf("read back %+v", again.Games)
	}
	if b, _ := json.Marshal(again.Games[0].RecordInput); strings.Contains(string(b), "guest") {
		t.Errorf("record payload carries the guest flag: %s", b)
	}
}

// The end of an online game reads the account again, once, so the pages show
// the new rank, score and records.
func TestOnlineEndRefreshesAccount(t *testing.T) {
	c, clock, server := newTestCore(t)
	gs := &gameServer{clock: clock, resume: "none"}
	server.OnSend = gs.send
	var mu sync.Mutex
	reads := 0
	f := &fakeHTTP{replies: map[string]any{"POST /v1/auth/guest": testSession(false), "GET /v1/me": testMe}}
	c.post(func() {
		c.httpDo = func(method, path string, q url.Values, in, out any, done func(error)) {
			if method+" "+path == "GET /v1/me" {
				mu.Lock()
				reads++
				mu.Unlock()
			}
			f.do(method, path, q, in, out, done)
		}
	})
	c.LoginGuest() // Refresh reads the account of a signed-in user only
	c.Sync()
	c.post(func() { c.connect("wss://test/ws", func() string { return "tok" }) })
	c.Sync()
	sc := server.Last()
	push(sc, protocol.GameMsg{Head: protocol.Head{Type: protocol.TypeGameStart}, Game: serverGame(t, "red")})
	c.Sync()
	mu.Lock()
	reads = 0
	mu.Unlock()
	_, end := ended(serverGame(t, "red"))
	push(sc, end)
	c.Sync()
	push(sc, end) // sent again
	c.Sync()
	mu.Lock()
	defer mu.Unlock()
	if !onlineSnap(c).Over || reads != 1 {
		t.Fatalf("over=%v, /v1/me read %d times, want 1", onlineSnap(c).Over, reads)
	}
}

// A game in progress when the server stops the connection (4002: logged in
// elsewhere) is dropped and the user sent home: no reconnect will bring it back.
func TestOnlineGameDroppedWhenStopped(t *testing.T) {
	c, _, server, rec := onlineCore(t, serverGame(t, "red"))
	rec.log = nil
	server.Last().CloseWith(protocol.CloseReplaced)
	c.Sync()
	home := fmt.Sprintf("note %#v", Navigate{To: PageHome})
	if onlineSnap(c).Active || !slices.Contains(rec.log, home) {
		t.Fatalf("active=%v notes=%q, want the game dropped and %s", onlineSnap(c).Active, rec.log, home)
	}
}
