package core

import (
	"context"
	"encoding/json"
	"fmt"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nova-digital-tech/xiaoju-clients/core/account"
	"github.com/nova-digital-tech/xiaoju-clients/core/conn"
	"github.com/nova-digital-tech/xiaoju-clients/core/local"
	"github.com/nova-digital-tech/xiaoju-clients/core/match"
	"github.com/nova-digital-tech/xiaoju-clients/core/online"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/core/record"
	"github.com/nova-digital-tech/xiaoju-clients/engine"
	"github.com/nova-digital-tech/xiaoju-clients/platform"
	"github.com/nova-digital-tech/xiaoju-clients/platform/mock"
	"github.com/nova-digital-tech/xiaoju-core/rules"
)

// The scenario tests (client doc §8): whole flows across modules, driven only
// through the core's public calls. The fake server follows a script, HTTP is
// answered by fakeHTTP, and the fake clock moves only when a test moves it:
// no network and no waiting.

// mateLine is a whole xiangqi game: red mates on the fifth move.
var mateLine = []string{"b2b4", "a6a5", "b4c4", "f9e8", "c4c9"}

// script is the fake server of a scenario: it answers hello (pushing the
// game after it when resume is "game") and ping, and hands every other
// message to on.
type script struct {
	clock  *mock.Clock
	resume string
	game   protocol.Game
	on     func(sc *mock.ServerConn, typ, id string, data []byte)
}

func (s *script) install(server *mock.Server) {
	server.OnSend = func(sc *mock.ServerConn, data []byte) {
		var m struct{ Type, ID string }
		json.Unmarshal(data, &m)
		now := serverEpoch + s.clock.Now().UnixMilli()
		switch m.Type {
		case "hello":
			sc.Push(fmt.Appendf(nil, `{"type":"hello-ok","re":%q,"v":1,"now":%d,"account":{"id":"u_1","kind":"guest"},"resume":%q}`, m.ID, now, s.resume))
			if s.resume == "game" {
				push(sc, protocol.GameMsg{Head: protocol.Head{Type: protocol.TypeGame}, Game: s.game})
			}
		case "ping":
			sc.Push(fmt.Appendf(nil, `{"type":"pong","re":%q,"now":%d}`, m.ID, now))
		default:
			if s.on != nil {
				s.on(sc, m.Type, m.ID, data)
			}
		}
	}
}

// scenarioCore is a core started on a new environment whose server follows a
// script; session is the reply to every log-in.
func scenarioCore(t *testing.T, session string) (*Core, *recorder, *accountEnv, *script) {
	e := newAccountEnv()
	s := &script{clock: e.clock, resume: "none"}
	s.install(e.server)
	for _, route := range []string{"POST /v1/auth/guest", "POST /v1/auth/sms/login"} {
		e.http.set(route, session)
	}
	// The account read again after a game is the one logged in.
	var sess struct {
		Me json.RawMessage `json:"account"`
	}
	if err := json.Unmarshal([]byte(session), &sess); err != nil || len(sess.Me) == 0 {
		t.Fatalf("session %s: %v", session, err)
	}
	e.http.set("GET /v1/me", string(sess.Me))
	c, rec := e.start(t)
	return c, rec, e, s
}

func guestSession() string {
	return strings.NewReplacer(testToken, "tok-guest", `"guest":false`, `"guest":true`).Replace(testSession(false))
}

// xiangqiGame is the server's game g_1 after moves, as red receives it, with
// its status and a digest that includes the status (ws.md 5.4).
func xiangqiGame(t *testing.T, mode string, moves []string) (protocol.Game, protocol.Status) {
	t.Helper()
	pg := serverGame(t, "red", moves...)
	pg.Mode = mode
	g, _ := rules.NewGame(rules.StartFEN, rules.Options{PerpetualCheck: true})
	for _, text := range moves {
		m, _ := rules.ParseMove(text)
		g.Play(m)
	}
	var st protocol.Status
	if rs := g.Status(); rs.Over {
		reason := string(rs.Reason)
		st = protocol.Status{Over: true, Reason: &reason}
		if !rs.Drawn {
			w := rs.Winner.String()
			st.Winner = &w
		}
	}
	pg.Digest = online.Digest(pg.GameID, pg.Seq, pg.Fen, st)
	return pg, st
}

// opponent scripts a matched xiangqi game in mode: match is answered with
// queued and then game-start, each move of the user with its move message
// and the opponent's next reply, and the last move of the line with
// game-end. played is what the server holds.
func opponent(t *testing.T, mode string, played *[]string) func(sc *mock.ServerConn, typ, id string, data []byte) {
	answer := func(sc *mock.ServerConn, re string) {
		pg, st := xiangqiGame(t, mode, *played)
		m := moveMsg(pg, re)
		m.Digest = pg.Digest
		push(sc, m)
		if st.Over {
			push(sc, protocol.GameEnd{Head: protocol.Head{Type: protocol.TypeGameEnd}, GameID: "g_1",
				Winner: st.Winner, Reason: *st.Reason, Seq: pg.Seq, Digest: pg.Digest})
		}
	}
	return func(sc *mock.ServerConn, typ, id string, data []byte) {
		switch typ {
		case "match":
			reply(sc, id, fmt.Sprintf(`"type":"queued","game":"xiangqi","mode":%q,"since":%d`, mode, serverEpoch))
			pg, _ := xiangqiGame(t, mode, nil)
			push(sc, protocol.GameMsg{Head: protocol.Head{Type: protocol.TypeGameStart}, Game: pg})
		case "move":
			var req protocol.MoveRequest
			json.Unmarshal(data, &req)
			if req.Seq != len(*played) || mateLine[len(*played)] != req.Move {
				refuse(sc, id, "illegal-move")
				return
			}
			*played = append(*played, req.Move)
			answer(sc, id)
			if n := len(*played); n < len(mateLine) {
				*played = append(*played, mateLine[n])
				answer(sc, "")
			}
		default:
			t.Errorf("unexpected request %s", typ)
		}
	}
}

// playRed taps red's moves of mateLine in plies [from, to), each answered at once.
func playRed(t *testing.T, c *Core, from, to int) {
	t.Helper()
	for i := from; i < to; i += 2 {
		m, _ := rules.ParseMove(mateLine[i])
		c.OnlineTap(m.From)
		c.OnlineTap(m.To)
		c.Sync()
		if s := onlineSnap(c); len(s.Moves) < i+1 {
			t.Fatalf("move %s not played: %d moves", mateLine[i], len(s.Moves))
		}
	}
}

func TestScenarioGuestMatchGameRecord(t *testing.T) {
	c, rec, e, s := scenarioCore(t, guestSession())
	var played []string
	s.on = opponent(t, "free", &played)

	// Log in as a guest.
	c.LoginGuest()
	c.Sync()
	if a := accountSnap(c); a.State != account.SignedIn || !a.Me.Guest || connState(c) != conn.Ready {
		t.Fatalf("after guest log-in: %+v, connection %v", a, connState(c))
	}

	// Match: the server finds an opponent at once and the game opens.
	c.StartMatch("xiangqi", "free")
	c.Sync()
	if m := snapOf[match.Snapshot](c); m.State != match.Idle {
		t.Fatalf("match after game-start: %+v", m)
	}
	if want := []string{toHome, note(Navigate{To: PageGame, Arg: "g_1"})}; !slices.Equal(notes(rec), want) {
		t.Fatalf("notes %q, want %q", notes(rec), want)
	}

	// A full game, to mate.
	playRed(t, c, 0, len(mateLine))
	g := onlineSnap(c)
	want := online.Result{Winner: rules.Red, Reason: "checkmate"}
	if !g.Over || g.Result != want || len(g.Moves) != len(mateLine) || count(rec, BoardEvent{BoardEnd}) != 1 {
		t.Fatalf("settlement: over=%v result=%+v moves=%d", g.Over, g.Result, len(g.Moves))
	}
	if !slices.Equal(played, mateLine) {
		t.Fatalf("the server holds %v", played)
	}

	// Settlement is written to the local records, in the account's file,
	// and a rebuilt core finds it there.
	r := snapOf[record.Snapshot](c)
	if r.Total != 1 || r.Games[0].GameID != "g_1" || r.Games[0].Source != protocol.SourceFree ||
		strings.Join(r.Games[0].Moves, " ") != strings.Join(mateLine, " ") || *r.Games[0].Result.Reason != "checkmate" {
		t.Fatalf("records %+v", r.Games)
	}
	c.Close()
	c2, _ := e.start(t)
	if r := snapOf[record.Snapshot](c2); r.Total != 1 || r.Games[0].GameID != "g_1" {
		t.Fatalf("records after a restart: %+v", r.Games)
	}
}

func TestScenarioDisconnectReconnectSync(t *testing.T) {
	c, rec, e, s := scenarioCore(t, testSession(false))
	var played []string
	s.on = opponent(t, "free", &played)
	c.LoginSms("13800000000", "123456")
	c.Sync() // connected before matching
	c.StartMatch("xiangqi", "free")
	c.Sync()
	playRed(t, c, 0, 2) // b2b4, a6a5 back

	// The next move is in flight when the network fails. The server takes
	// it, the opponent answers and asks for a draw, and time runs.
	s.on = nil
	tapMove(c, mateLine[2])
	if g := onlineSnap(c); !g.Sending || len(g.Moves) != 3 {
		t.Fatalf("before the drop: sending=%v moves=%d", g.Sending, len(g.Moves))
	}
	held, _ := xiangqiGame(t, "free", mateLine[:4])
	held.Requests.Pending = &protocol.PendingAsk{Kind: "draw", From: "black", ExpiresAt: serverEpoch + 15000}
	held.Requests.Left.Black.Draw = 2
	held.Clock.RedMs, held.Clock.DeadlineAt = 585000, serverEpoch+75000
	s.resume, s.game = "game", held
	played = slices.Clone(mateLine[:4])
	e.server.Last().Drop()
	c.Sync()
	if g := onlineSnap(c); !g.Active || g.Over {
		t.Fatalf("game lost with the connection: %+v", g)
	}

	// The retry timer on the fake clock reconnects; the handshake resumes
	// the game and the client takes the server's state.
	step(c, e.clock, conn.RetryFirst)
	if len(e.server.Conns()) != 2 || connState(c) != conn.Ready || helloToken(t, e.server) != testToken {
		t.Fatalf("not reconnected: %d connections, %v", len(e.server.Conns()), connState(c))
	}
	g := onlineSnap(c)
	checkPosition(t, g, held.Fen)
	checkClock(t, g, held.Clock)
	if g.Sending || !g.Board.CanMove || len(g.Moves) != 4 || !g.Asking || g.Pending.Kind != online.AskDraw || g.AsksLeft[rules.Black].Draw != 2 {
		t.Fatalf("after resume: sending=%v canMove=%v moves=%d asking=%v pending=%+v", g.Sending, g.Board.CanMove, len(g.Moves), g.Asking, g.Pending)
	}
	if count(rec, Navigate{To: PageGame, Arg: "g_1"}) != 1 {
		t.Fatalf("navigated again for the game shown: %q", notes(rec))
	}

	// The game goes on from the server's position to its end.
	s.on = opponent(t, "free", &played)
	playRed(t, c, 4, len(mateLine))
	if g := onlineSnap(c); !g.Over || g.Result.Reason != "checkmate" || len(g.Moves) != len(mateLine) {
		t.Fatalf("end after the reconnect: over=%v result=%+v", g.Over, g.Result)
	}
	if r := snapOf[record.Snapshot](c); r.Total != 1 {
		t.Fatalf("%d records", r.Total)
	}
}

func tapMove(c *Core, text string) {
	m, _ := rules.ParseMove(text)
	c.OnlineTap(m.From)
	c.OnlineTap(m.To)
	c.Sync()
}

// scriptedEngine plays black's moves of mateLine, one per request.
func scriptedEngine(_ context.Context, req engine.Request) (rules.Move, error) {
	return rules.ParseMove(mateLine[len(req.Moves)])
}

// settle runs the queue until done holds: the engine answers on its own
// goroutine, so its move reaches the queue after an unknown number of syncs.
func settle(t *testing.T, c *Core, done func() bool) {
	t.Helper()
	for range 100000 {
		c.Sync()
		if done() {
			return
		}
		runtime.Gosched()
	}
	t.Fatal("the engine's move never arrived")
}

func TestScenarioComputerGameReplayIntoSandbox(t *testing.T) {
	c, rec, e, _ := scenarioCore(t, testSession(false))
	c.engine = scriptedEngine // read by StartLocalGame on this goroutine
	c.LoginSms("13800000000", "123456")
	c.Sync()

	if err := c.StartLocalGame(local.Config{Engine: [2]bool{rules.Black: true}, Level: local.LevelNovice}); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < len(mateLine); i += 2 {
		m, _ := rules.ParseMove(mateLine[i])
		c.LocalTap(m.From)
		c.LocalTap(m.To)
		last, _ := rules.ParseMove(mateLine[min(i+1, len(mateLine)-1)])
		settle(t, c, func() bool {
			e.clock.Advance(time.Second) // the computer does not answer at once
			b := snapOf[local.Snapshot](c).Board
			return b.HasLast && b.LastMove == last
		})
	}
	if g := snapOf[local.Snapshot](c); !g.Board.Status.Over || g.Board.Status.Winner != rules.Red || g.Board.Status.Reason != rules.ReasonCheckmate {
		t.Fatalf("local game: %+v", g.Board.Status)
	}
	if count(rec, BoardEvent{BoardEnd}) != 1 {
		t.Fatalf("notes %q", notes(rec))
	}

	// The game is in the records; its replay opens a sandbox at the
	// position shown.
	r := snapOf[record.Snapshot](c)
	if r.Total != 1 || r.Games[0].Source != protocol.SourceComputer || strings.Join(r.Games[0].Moves, " ") != strings.Join(mateLine, " ") {
		t.Fatalf("records %+v", r.Games)
	}
	c.CloseLocalGame()
	c.ReplayRecord(r.Games[0].ID)
	c.ReplayJump(2)
	c.Sync()
	rp := snapOf[local.ReplaySnapshot](c)
	if !rp.Active || rp.Ply != 2 || rp.Total != len(mateLine) {
		t.Fatalf("replay %+v", rp)
	}
	c.ReplayToSandbox()
	c.Sync()
	sb := snapOf[local.SandboxSnapshot](c)
	if !sb.Active || sb.Board.Squares != rp.Board.Squares || sb.CanUndo {
		t.Fatal("the sandbox is not the replay's position")
	}
	// A trial move other than the game's, then back: the replay is untouched.
	trial, _ := rules.ParseMove("h2e2")
	c.SandboxTap(trial.From)
	c.SandboxTap(trial.To)
	c.Sync()
	if sb := snapOf[local.SandboxSnapshot](c); !sb.CanUndo || sb.Board.Squares == rp.Board.Squares {
		t.Fatal("trial move not played in the sandbox")
	}
	c.CloseSandbox()
	c.Sync()
	if now := snapOf[local.ReplaySnapshot](c); now.Ply != 2 || now.Board.Squares != rp.Board.Squares {
		t.Fatal("the sandbox changed the replay")
	}
}

func TestScenarioJieqiGameWithCheck(t *testing.T) {
	c, rec, e, s := scenarioCore(t, testSession(false))
	js := newJieqiServer(t)
	js.pg.Mode = "free"
	s.on = func(sc *mock.ServerConn, typ, id string, _ []byte) {
		switch typ {
		case "match":
			reply(sc, id, fmt.Sprintf(`"type":"queued","game":"jieqi","mode":"free","since":%d`, serverEpoch))
			push(sc, protocol.GameMsg{Head: protocol.Head{Type: protocol.TypeGameStart}, Game: js.pg})
		case "move":
			push(sc, js.play(lastMove(t, sc), id))
			if st := js.status(); st.Over {
				push(sc, js.end("", st, js.start))
			}
		default:
			t.Errorf("unexpected request %s", typ)
		}
	}
	c.LoginSms("13800000000", "123456")
	c.Sync() // connected before matching
	c.StartMatch("jieqi", "free")
	c.Sync()
	if g := onlineSnap(c); g.Game != online.GameJieqi || g.GameID != "g_j" || count(rec, Navigate{To: PageGame, Arg: "g_j"}) != 1 {
		t.Fatalf("game %q %q, notes %q", g.Game, g.GameID, notes(rec))
	}

	// Jieqi has no sandbox.
	c.OnlineToSandbox()
	c.Sync()
	if snapOf[local.SandboxSnapshot](c).Active {
		t.Fatal("a sandbox opened on jieqi")
	}

	// Red and black play the rules' moves to the end, captures first.
	for !js.full.Status().Over {
		before := js.full.Plies()
		ms := js.full.LegalMoves()
		m := ms[before*7%len(ms)]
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
			sc := e.server.Last()
			push(sc, js.play(m, ""))
			if st := js.status(); st.Over {
				push(sc, js.end("", st, js.start))
			}
		}
		c.Sync()
		if js.full.Plies() != before+1 {
			t.Fatalf("move %d not played", before+1)
		}
	}

	g := onlineSnap(c)
	if !g.Over || g.Check != online.CheckPassed || count(rec, DealCheckFailed{"g_j"}) != 0 || len(g.Moves) != js.full.Plies() {
		t.Fatalf("end: over=%v check=%v moves=%d notes=%q", g.Over, g.Check, len(g.Moves), notes(rec))
	}
	// Jieqi is not kept in the local records.
	if r := snapOf[record.Snapshot](c); r.Total != 0 {
		t.Fatalf("jieqi recorded: %+v", r.Games)
	}
}

func TestScenarioInvalidTokenBackToLogin(t *testing.T) {
	c, rec, e, s := scenarioCore(t, testSession(false))
	var played []string
	s.on = opponent(t, "free", &played)
	c.LoginSms("13800000000", "123456")
	c.Sync() // connected before matching
	c.StartMatch("xiangqi", "free")
	c.Sync()
	playRed(t, c, 0, 2) // in a game
	rec.log = nil

	// The session ends on the server: the connection is closed with 4003.
	e.server.Last().CloseWith(protocol.CloseUnauthorized)
	c.Sync()
	step(c, e.clock, 2*conn.RetryFirst)

	if got := notes(rec); len(got) != 1 || got[0] != toLogin {
		t.Fatalf("notes %q, want one %s", got, toLogin)
	}
	if _, err := e.secure.Load(account.KeySession); err != platform.ErrNotFound {
		t.Fatalf("token still in secure storage: %v", err)
	}
	if a := accountSnap(c); a.State != account.SignedOut || a.Me != nil {
		t.Fatalf("account %+v", a)
	}
	if len(e.server.Conns()) != 1 {
		t.Fatalf("reconnected after 4003: %d connections", len(e.server.Conns()))
	}

	// Logging in again leads home on a new connection.
	rec.log = nil
	c.LoginSms("13800000000", "123456")
	c.Sync()
	if got := notes(rec); len(got) != 1 || got[0] != toHome || connState(c) != conn.Ready {
		t.Fatalf("after logging in again: notes %q, connection %v", got, connState(c))
	}
}

// A sandbox opened on an online xiangqi game tries moves on its own copy:
// the game goes on under it, and neither touches the other.
func TestScenarioOnlineGameSandbox(t *testing.T) {
	c, _, _, s := scenarioCore(t, guestSession())
	var played []string
	s.on = opponent(t, "free", &played)
	c.LoginGuest()
	c.Sync()
	c.StartMatch("xiangqi", "free")
	c.Sync()
	playRed(t, c, 0, 2)

	before := onlineSnap(c)
	c.OnlineToSandbox()
	c.Sync()
	sb := snapOf[local.SandboxSnapshot](c)
	if !sb.Active || sb.Board.Squares != before.Board.Squares || sb.Board.Turn != rules.Red || sb.CanUndo {
		t.Fatalf("the sandbox is not the game's position: %+v", sb)
	}
	// Red's trial move in the sandbox, then black's: both sides move there.
	for _, text := range []string{"h2e2", "h9g7"} {
		m, _ := rules.ParseMove(text)
		c.SandboxTap(m.From)
		c.SandboxTap(m.To)
	}
	c.Sync()
	if sb := snapOf[local.SandboxSnapshot](c); sb.Board.Turn != rules.Red || !sb.CanUndo {
		t.Fatalf("trial moves not played: %+v", sb.Board)
	}
	if g := onlineSnap(c); len(g.Moves) != len(before.Moves) || g.Board.Squares != before.Board.Squares {
		t.Fatal("the sandbox changed the game")
	}
	// The game goes on and ends meanwhile; the sandbox keeps its copy.
	tried := snapOf[local.SandboxSnapshot](c).Board.Squares
	playRed(t, c, 2, len(mateLine))
	if g := onlineSnap(c); !g.Over || len(g.Moves) != len(mateLine) {
		t.Fatalf("game after the sandbox: over=%v moves=%d", g.Over, len(g.Moves))
	}
	if sb := snapOf[local.SandboxSnapshot](c); sb.Board.Squares != tried {
		t.Fatal("the game changed the sandbox")
	}
	c.CloseSandbox()
	c.Sync()
	if snapOf[local.SandboxSnapshot](c).Active {
		t.Fatal("sandbox still open")
	}
}
