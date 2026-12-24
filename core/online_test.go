package core

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/nova-digital-tech/xiaoju-clients/core/conn"
	"github.com/nova-digital-tech/xiaoju-clients/core/online"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/platform/mock"
	"github.com/nova-digital-tech/xiaoju-core/rules"
)

// serverEpoch is the fake server's time when the fake clock reads zero.
const serverEpoch = 1797000000000

// gameServer is the fake server's script for online games: it answers hello
// and ping, pushes game after a hello when resume is "game", and hands every
// other request to on.
type gameServer struct {
	clock  *mock.Clock
	resume string
	game   protocol.Game
	on     func(sc *mock.ServerConn, typ, id string)
}

func (gs *gameServer) send(sc *mock.ServerConn, data []byte) {
	var m struct{ Type, ID string }
	json.Unmarshal(data, &m)
	now := serverEpoch + gs.clock.Now().UnixMilli()
	switch m.Type {
	case "hello":
		sc.Push(fmt.Appendf(nil, `{"type":"hello-ok","re":%q,"v":1,"now":%d,"account":{"id":"a_1","kind":"guest"},"resume":%q}`, m.ID, now, gs.resume))
		if gs.resume == "game" {
			push(sc, protocol.GameMsg{Head: protocol.Head{Type: protocol.TypeGame}, Game: gs.game})
		}
	case "ping":
		sc.Push(fmt.Appendf(nil, `{"type":"pong","re":%q,"now":%d}`, m.ID, now))
	default:
		if gs.on != nil {
			gs.on(sc, m.Type, m.ID)
		}
	}
}

func push(sc *mock.ServerConn, m any) {
	data, _ := json.Marshal(m)
	sc.Push(data)
}

func refuse(sc *mock.ServerConn, id, code string) {
	push(sc, protocol.Error{Head: protocol.Head{Type: protocol.TypeError, Re: id}, Code: code})
}

// serverGame is game g_1 as the server holds it after moves, sent to you.
func serverGame(t *testing.T, you string, moves ...string) protocol.Game {
	t.Helper()
	g, _ := rules.NewGame(rules.StartFEN, rules.Options{PerpetualCheck: true})
	clock := func() protocol.Clock {
		active := g.SideToMove().String()
		return protocol.Clock{RedMs: 600000 - int64(g.Plies())*1000, BlackMs: 600000, Active: &active,
			DeadlineAt: new(int64(serverEpoch) + 60000 + int64(g.Plies())*1000)}
	}
	pg := protocol.Game{GameID: "g_1", Game: "xiangqi", Mode: "free", You: you,
		Players:  protocol.BySide[protocol.Player]{Red: protocol.Player{ID: "a_1", Name: "红"}, Black: protocol.Player{ID: "a_2", Name: "黑"}},
		Online:   protocol.BySide[bool]{Red: true, Black: true},
		Control:  protocol.Control{BaseMs: 600000, MoveLimitMs: 60000},
		StartFen: rules.StartFEN, Steps: []protocol.Step{},
		Requests: protocol.Requests{Left: protocol.BySide[protocol.AsksLeft]{Red: protocol.AsksLeft{Draw: 3, Takeback: 3}, Black: protocol.AsksLeft{Draw: 3, Takeback: 3}}},
	}
	for _, text := range moves {
		m, _ := rules.ParseMove(text)
		side := g.SideToMove().String()
		if err := g.Play(m); err != nil {
			t.Fatalf("server move %s: %v", text, err)
		}
		pg.Steps = append(pg.Steps, protocol.Step{Ply: g.Plies(), Move: text, Side: side, Check: g.InCheck(), Clock: clock()})
	}
	pg.Seq, pg.Fen, pg.Clock = g.Plies(), g.FEN(), clock()
	pg.Digest = online.Digest(pg.GameID, pg.Seq, pg.Fen, pg.Status)
	return pg
}

// moveMsg is the move message for the last step of pg.
func moveMsg(pg protocol.Game, re string) protocol.Move {
	return protocol.Move{Head: protocol.Head{Type: protocol.TypeMove, Re: re}, Seq: pg.Seq,
		Step: pg.Steps[pg.Seq-1], Fen: pg.Fen, Clock: pg.Clock, Digest: pg.Digest}
}

// stepsMsg is the reply to sync for the steps of pg after from.
func stepsMsg(pg protocol.Game, re string, from int) protocol.Steps {
	return protocol.Steps{Head: protocol.Head{Type: protocol.TypeSteps, Re: re}, FromSeq: from, Seq: pg.Seq,
		Steps: pg.Steps[from:], Fen: pg.Fen, Clock: pg.Clock, Digest: pg.Digest}
}

// onlineCore is a connected core showing the game pg the server started.
func onlineCore(t *testing.T, pg protocol.Game) (*Core, *gameServer, *mock.Server, *recorder) {
	c, clock, server := newTestCore(t)
	gs := &gameServer{clock: clock, resume: "none"}
	server.OnSend = gs.send
	rec := &recorder{}
	c.Subscribe(rec)
	c.post(func() { c.connect("wss://test/ws", func() string { return "tok" }) })
	c.Sync()
	push(server.Last(), protocol.GameMsg{Head: protocol.Head{Type: protocol.TypeGameStart}, Game: pg})
	c.Sync()
	return c, gs, server, rec
}

func onlineSnap(c *Core) online.Snapshot {
	var s online.Snapshot
	c.post(func() {
		for _, sn := range c.snaps {
			if v, ok := sn.clone().(online.Snapshot); ok {
				s = v
			}
		}
	})
	c.Sync()
	return s
}

func tap(c *Core, squares ...string) {
	for _, text := range squares {
		s, _ := rules.ParseSquare(text)
		c.OnlineTap(s)
	}
	c.Sync()
}

// checkPosition compares the board the UI draws with a position of the server.
func checkPosition(t *testing.T, s online.Snapshot, fen string) {
	t.Helper()
	p, err := rules.ParseFEN(fen)
	if err != nil {
		t.Fatal(err)
	}
	for i := range s.Board.Squares {
		if got, want := s.Board.Squares[i].Piece, p.PieceAt(rules.Square(i)); got != want {
			t.Fatalf("square %v: %v, the server has %v", rules.Square(i), got, want)
		}
	}
	if s.Board.Turn != p.SideToMove() {
		t.Fatalf("turn %v, the server has %v", s.Board.Turn, p.SideToMove())
	}
}

func checkClock(t *testing.T, s online.Snapshot, pc protocol.Clock) {
	t.Helper()
	want := online.Clock{Ms: [2]int64{pc.RedMs, pc.BlackMs}, Running: true, Active: rules.Red, Deadline: *pc.DeadlineAt - serverEpoch}
	if *pc.Active == "black" {
		want.Active = rules.Black
	}
	if s.Clock != want {
		t.Fatalf("clock %+v, the server has %+v", s.Clock, want)
	}
}

func count(rec *recorder, n Notification) (k int) {
	for _, l := range rec.log {
		if l == fmt.Sprintf("note %#v", n) {
			k++
		}
	}
	return k
}

// sentTypes lists the types of the requests sent on sc, hello and pings aside.
func sentTypes(sc *mock.ServerConn) (out []string) {
	for _, data := range sc.Sent() {
		var h protocol.Head
		json.Unmarshal(data, &h)
		if h.Type != protocol.TypeHello && h.Type != protocol.TypePing {
			out = append(out, h.Type)
		}
	}
	return out
}

func TestOnlineMoveShownBeforeReply(t *testing.T) {
	c, _, server, rec := onlineCore(t, serverGame(t, "red"))
	if count(rec, Navigate{To: PageGame, Arg: "g_1"}) != 1 {
		t.Fatalf("no navigation to the game: %q", notes(rec))
	}
	tap(c, "h2", "e2") // the server stays silent

	after := serverGame(t, "red", "h2e2")
	s := onlineSnap(c)
	checkPosition(t, s, after.Fen)
	if !s.Sending || s.Board.CanMove || len(s.Moves) != 1 {
		t.Fatalf("sending=%v canMove=%v moves=%v notes=%q", s.Sending, s.Board.CanMove, s.Moves, notes(rec))
	}
	sent := server.Last().Sent()
	var req protocol.MoveRequest
	json.Unmarshal(sent[len(sent)-1], &req)
	if req.Type != protocol.TypeMove || req.Seq != 0 || req.Move != "h2e2" {
		t.Fatalf("sent %s", sent[len(sent)-1])
	}

	push(server.Last(), moveMsg(after, req.ID))
	c.Sync()
	s = onlineSnap(c)
	checkPosition(t, s, after.Fen)
	checkClock(t, s, after.Clock)
	if s.Sending || !slices.Equal(sentTypes(server.Last()), []string{"move"}) {
		t.Fatalf("after the reply: sending=%v notes=%q sent=%v", s.Sending, notes(rec), sentTypes(server.Last()))
	}

	// The opponent's move arrives as a push.
	after = serverGame(t, "red", "h2e2", "h9g7")
	push(server.Last(), moveMsg(after, ""))
	c.Sync()
	s = onlineSnap(c)
	checkPosition(t, s, after.Fen)
	if !s.Board.CanMove || len(sentTypes(server.Last())) != 1 {
		t.Fatalf("after the opponent's move: canMove=%v notes=%q sent=%v", s.Board.CanMove, notes(rec), sentTypes(server.Last()))
	}
}

func TestOnlineRefusedMoveTakesServerPosition(t *testing.T) {
	for _, tc := range []struct {
		name      string
		code      string
		server    []string // the moves the server holds
		badDigest bool     // the steps reply does not check out
		want      []string // the requests the client sends
	}{
		{"same position", "illegal-move", nil, false, []string{"move", "sync"}},
		{"server ahead", "stale-seq", []string{"b2e2", "h9g7"}, false, []string{"move", "sync"}},
		{"steps disagree", "stale-seq", []string{"b2e2", "h9g7"}, true, []string{"move", "sync", "get-game"}},
	} {
		c, gs, server, rec := onlineCore(t, serverGame(t, "red"))
		held := serverGame(t, "red", tc.server...)
		gs.on = func(sc *mock.ServerConn, typ, id string) {
			switch typ {
			case "move":
				refuse(sc, id, tc.code)
			case "sync":
				m := stepsMsg(held, id, 0)
				if tc.badDigest {
					m.Digest = strings.Repeat("0", 32)
				}
				push(sc, m)
			case "get-game":
				push(sc, protocol.GameMsg{Head: protocol.Head{Type: protocol.TypeGame, Re: id}, Game: held})
			}
		}
		tap(c, "h2", "e2")

		s := onlineSnap(c)
		checkPosition(t, s, held.Fen)
		checkClock(t, s, held.Clock)
		if s.Sending || !s.Board.CanMove || len(s.Moves) != len(tc.server) {
			t.Errorf("%s: sending=%v canMove=%v moves=%v", tc.name, s.Sending, s.Board.CanMove, s.Moves)
		}
		if got := sentTypes(server.Last()); !slices.Equal(got, tc.want) {
			t.Errorf("%s: sent %v, want %v", tc.name, got, tc.want)
		}
		if count(rec, Toast{tc.code}) != 1 || count(rec, Navigate{To: PageGame, Arg: "g_1"}) != 1 {
			t.Errorf("%s: notes %q", tc.name, notes(rec))
		}
	}
}

// TestOnlineRecoversFromDisagreement: a push that does not fit the position here, or whose
// digest does not check out, brings the server's position (ws.md 5.4), and a fetch that
// fails leaves the game able to go on.
func TestOnlineRecoversFromDisagreement(t *testing.T) {
	start := []string{"h2e2", "h9g7"}
	bad := strings.Repeat("0", 32)
	moved := serverGame(t, "red", append(slices.Clone(start), "b0c2")...)
	ahead := serverGame(t, "red", append(slices.Clone(start), "b0c2", "b9c7")...)
	back := serverGame(t, "red")

	unplayable := moveMsg(moved, "")
	unplayable.Step.Move = "a0a5"
	wrongDigest := moveMsg(moved, "")
	wrongDigest.Digest = bad
	takeback := func(removed int, digest string) protocol.Takeback {
		return protocol.Takeback{Head: protocol.Head{Type: protocol.TypeTakeback}, Seq: 0, Removed: removed,
			Fen: back.Fen, Clock: back.Clock, Digest: digest}
	}
	for _, tc := range []struct {
		name   string
		push   any
		held   protocol.Game // what the server holds
		refuse string        // the request the server cannot answer
		want   []string      // the requests the client sends
	}{
		{"a move was missed", moveMsg(ahead, ""), ahead, "", []string{"sync"}},
		{"a move that cannot be played", unplayable, moved, "", []string{"sync"}},
		{"a move with another digest", wrongDigest, moved, "", []string{"sync"}},
		{"more taken back than played", takeback(5, back.Digest), back, "", []string{"sync", "get-game"}},
		{"too little taken back", takeback(1, back.Digest), back, "", []string{"sync", "get-game"}},
		{"a takeback with another digest", takeback(2, bad), back, "", []string{"sync"}},
		{"the steps are refused", wrongDigest, moved, "sync", []string{"sync"}},
		{"the game cannot be had", takeback(1, back.Digest), back, "get-game", []string{"sync", "get-game"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, gs, server, _ := onlineCore(t, serverGame(t, "red", start...))
			sc := server.Last()
			gs.on = func(sc *mock.ServerConn, typ, id string) {
				if typ == tc.refuse {
					refuse(sc, id, "unavailable")
					return
				}
				switch typ {
				case "sync":
					var req protocol.Sync
					sent := sc.Sent()
					json.Unmarshal(sent[len(sent)-1], &req)
					if req.FromSeq > tc.held.Seq { // as the server does
						refuse(sc, id, "bad-message")
						return
					}
					push(sc, stepsMsg(tc.held, id, req.FromSeq))
				case "get-game":
					push(sc, protocol.GameMsg{Head: protocol.Head{Type: protocol.TypeGame, Re: id}, Game: tc.held})
				}
			}
			push(sc, tc.push)
			c.Sync()
			if got := sentTypes(sc); !slices.Equal(got, tc.want) {
				t.Fatalf("sent %v, want %v", got, tc.want)
			}
			s := onlineSnap(c)
			if tc.refuse == "" {
				checkPosition(t, s, tc.held.Fen)
				checkClock(t, s, tc.held.Clock)
				if len(s.Moves) != tc.held.Seq || s.Board.CanMove != (*tc.held.Clock.Active == "red") {
					t.Fatalf("moves=%v canMove=%v", s.Moves, s.Board.CanMove)
				}
				return
			}
			// Not stuck: once the server answers again, its next push is looked at and the
			// position fetched.
			tc.refuse = ""
			next := moveMsg(ahead, "")
			tc.held = ahead
			push(sc, next)
			c.Sync()
			checkPosition(t, onlineSnap(c), ahead.Fen)
		})
	}
}

func TestOnlineReconnectRestoresServerState(t *testing.T) {
	c, gs, server, rec := onlineCore(t, serverGame(t, "red"))
	tap(c, "h2", "e2") // in flight when the connection drops

	// Meanwhile the server took the move, the opponent answered and asked for a draw.
	held := serverGame(t, "red", "h2e2", "h9g7")
	held.Requests.Left.Black.Draw = 2
	held.Requests.Pending = &protocol.PendingAsk{Kind: "draw", From: "black", ExpiresAt: serverEpoch + 15000}
	held.Clock.RedMs, held.Clock.BlackMs, held.Clock.DeadlineAt = 590000, 580000, new(int64(serverEpoch+90000))
	gs.resume, gs.game = "game", held
	server.Last().Drop()
	c.Sync()
	step(c, gs.clock, conn.RetryFirst)

	if len(server.Conns()) != 2 || connState(c) != conn.Ready {
		t.Fatalf("not reconnected: conns=%d", len(server.Conns()))
	}
	s := onlineSnap(c)
	checkPosition(t, s, held.Fen)
	checkClock(t, s, held.Clock)
	wantAsk := online.Ask{Kind: online.AskDraw, From: rules.Black, ExpiresAt: 15000}
	wantLeft := [2]protocol.AsksLeft{{Draw: 3, Takeback: 3}, {Draw: 2, Takeback: 3}}
	if !s.Asking || s.Pending != wantAsk || s.AsksLeft != wantLeft {
		t.Fatalf("requests: asking=%v pending=%+v left=%+v", s.Asking, s.Pending, s.AsksLeft)
	}
	if s.Sending || !s.Board.CanMove || len(s.Moves) != 2 || s.Over {
		t.Fatalf("sending=%v canMove=%v moves=%v over=%v", s.Sending, s.Board.CanMove, s.Moves, s.Over)
	}
	if count(rec, Navigate{To: PageGame, Arg: "g_1"}) != 1 {
		t.Fatalf("navigated again for the game already shown: %q", notes(rec))
	}

	// A game the server no longer has is closed.
	gs.resume = "none"
	server.Last().Drop()
	c.Sync()
	step(c, gs.clock, conn.RetryFirst)
	if s := onlineSnap(c); s.Active || count(rec, Navigate{To: PageHome}) != 1 {
		t.Fatalf("game kept after the server dropped it: active=%v notes=%q", s.Active, notes(rec))
	}
}

func TestForegroundChecksConnectionOnce(t *testing.T) {
	c, gs, server, _ := onlineCore(t, serverGame(t, "red"))
	pings := func() (n int) {
		for _, sc := range server.Conns() {
			for _, data := range sc.Sent() {
				if strings.Contains(string(data), `"ping"`) {
					n++
				}
			}
		}
		return n
	}
	c.SetForeground(true) // already in the foreground
	c.Sync()
	if pings() != 0 {
		t.Fatalf("%d checks without a return to the foreground", pings())
	}
	c.SetForeground(false)
	c.SetForeground(true)
	c.SetForeground(true)
	c.Sync()
	if pings() != 1 {
		t.Fatalf("%d connection checks, want 1", pings())
	}
	// The regular heartbeat goes on from the check.
	step(c, gs.clock, conn.PingInterval)
	if pings() != 2 || connState(c) != conn.Ready {
		t.Fatalf("pings=%d state=%v", pings(), connState(c))
	}

	// A connection lost in the background is opened again at once.
	c.SetForeground(false)
	server.Last().Drop()
	c.Sync()
	c.SetForeground(true)
	c.Sync()
	if len(server.Conns()) != 2 || connState(c) != conn.Ready {
		t.Fatalf("conns=%d state=%v", len(server.Conns()), connState(c))
	}
}

func TestOnlineRequestsPresenceAndSettlement(t *testing.T) {
	pg := serverGame(t, "red", "h2e2", "h9g7")
	pg.Mode = "rated"
	c, gs, server, rec := onlineCore(t, pg)
	sc := server.Last()
	left := pg.Requests.Left
	left.Red.Takeback = 2
	gs.on = func(sc *mock.ServerConn, typ, id string) {
		switch typ {
		case "ask":
			push(sc, protocol.Asked{Head: protocol.Head{Type: protocol.TypeAsked, Re: id}, Kind: "takeback", From: "red", ExpiresAt: serverEpoch + 15000, Left: left})
		case "answer":
			refuse(sc, id, "no-pending-ask")
		case "resign":
			winner, level, before, after := "black", 7, 1180, 1166
			held := serverGame(t, "red")
			push(sc, protocol.GameEnd{Head: protocol.Head{Type: protocol.TypeGameEnd, Re: id}, GameID: "g_1", Winner: &winner, Reason: "resign", Seq: 0,
				Digest: online.Digest("g_1", 0, held.Fen, protocol.Status{Over: true, Winner: &winner, Reason: &[]string{"resign"}[0]}),
				Rating: &protocol.Rating{Placed: true, Placement: protocol.Placement{Done: 5, Total: 5}, ScoreBefore: &before, ScoreAfter: &after, LevelBefore: &level, LevelAfter: &level}})
		}
	}

	c.OnlineAsk(online.AskTakeback)
	c.Sync()
	s := onlineSnap(c)
	if want := (online.Ask{Kind: online.AskTakeback, From: rules.Red, ExpiresAt: 15000}); !s.Asking || s.Pending != want || s.AsksLeft[rules.Red].Takeback != 2 {
		t.Fatalf("after ask: asking=%v pending=%+v left=%+v", s.Asking, s.Pending, s.AsksLeft)
	}

	// Accepted: the request closes and both moves come off.
	push(sc, protocol.AskClosed{Head: protocol.Head{Type: protocol.TypeAskClosed}, Kind: "takeback", From: "red", Outcome: "accepted"})
	back := serverGame(t, "red")
	push(sc, protocol.Takeback{Head: protocol.Head{Type: protocol.TypeTakeback}, Seq: 0, Removed: 2, Fen: back.Fen, Clock: back.Clock, Digest: back.Digest})
	c.Sync()
	s = onlineSnap(c)
	checkPosition(t, s, back.Fen)
	if s.Asking || len(s.Moves) != 0 || !s.Board.CanMove || len(sentTypes(sc)) != 1 {
		t.Fatalf("after takeback: asking=%v moves=%v canMove=%v sent=%v", s.Asking, s.Moves, s.Board.CanMove, sentTypes(sc))
	}

	c.OnlineAnswer(true)
	c.Sync()
	if count(rec, Toast{"no-pending-ask"}) != 1 {
		t.Fatalf("refusal not shown: %q", notes(rec))
	}

	forfeit := int64(serverEpoch + 60000)
	push(sc, protocol.Presence{Head: protocol.Head{Type: protocol.TypePresence}, Side: "black", ForfeitAt: &forfeit})
	c.Sync()
	if s = onlineSnap(c); s.Online != [2]bool{true, false} || s.ForfeitAt != [2]int64{0, 60000} {
		t.Fatalf("presence: online=%v forfeitAt=%v", s.Online, s.ForfeitAt)
	}
	push(sc, protocol.Presence{Head: protocol.Head{Type: protocol.TypePresence}, Side: "black", Online: true})
	c.Sync()
	if s = onlineSnap(c); s.Online != [2]bool{true, true} || s.ForfeitAt != [2]int64{} {
		t.Fatalf("presence: online=%v forfeitAt=%v", s.Online, s.ForfeitAt)
	}

	c.OnlineResign()
	c.Sync()
	s = onlineSnap(c)
	wantResult := online.Result{Winner: rules.Black, Reason: "resign", Rated: true,
		Rating: online.Rating{Placed: true, PlacedBefore: true, Done: 5, Total: 5, ScoreBefore: 1180, ScoreAfter: 1166, LevelBefore: 7, LevelAfter: 7}}
	if !s.Over || s.Result != wantResult || s.Board.CanMove || s.Clock.Running {
		t.Fatalf("settlement: over=%v result=%+v canMove=%v notes=%q", s.Over, s.Result, s.Board.CanMove, notes(rec))
	}
	tap(c, "h2", "e2")
	if got := sentTypes(sc); !slices.Equal(got, []string{"ask", "answer", "resign"}) {
		t.Fatalf("sent %v", got)
	}

	c.OnlineLeave() // the game is over: closes it, no quit
	c.Sync()
	if s = onlineSnap(c); s.Active || len(sentTypes(sc)) != 3 {
		t.Fatalf("leave: active=%v sent=%v", s.Active, sentTypes(sc))
	}
}
