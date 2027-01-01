package core

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/nova-digital-tech/xiaoju-clients/core/local"
	"github.com/nova-digital-tech/xiaoju-clients/core/online"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/core/record"
	"github.com/nova-digital-tech/xiaoju-clients/engine"
	"github.com/nova-digital-tech/xiaoju-core/clock"
	"github.com/nova-digital-tech/xiaoju-core/rules"
)

// blockedEngine never finds a move; it returns when the search is stopped.
func blockedEngine(ctx context.Context, _ engine.Request) (rules.Move, error) {
	<-ctx.Done()
	return rules.Move{}, ctx.Err()
}

// playAndResign opens a local game, plays h2e2 for Red and resigns.
func playAndResign(t *testing.T, c *Core, cfg local.Config) {
	t.Helper()
	if err := c.StartLocalGame(cfg); err != nil {
		t.Fatal(err)
	}
	m, _ := rules.ParseMove("h2e2")
	c.LocalTap(m.From)
	c.LocalTap(m.To)
	c.LocalResign()
	c.Sync()
}

func TestComputerGameIsRecordedAndReplayed(t *testing.T) {
	e := newAccountEnv()
	e.http.set("POST /v1/auth/sms/login", testSession(false))
	c, _ := e.start(t)
	// The engine never answers, so the game ends by the user's resignation.
	c.engine = blockedEngine // read by StartLocalGame on this goroutine
	c.LoginSms(testPhone, "123456", false)
	c.Sync()

	playAndResign(t, c, local.Config{}) // a simulated game: not kept
	if s := snapOf[record.Snapshot](c); s.Total != 0 {
		t.Fatalf("simulated game recorded: %+v", s.Games)
	}

	playAndResign(t, c, local.Config{Engine: [2]bool{rules.Black: true}, Level: local.LevelNovice})
	s := snapOf[record.Snapshot](c)
	if s.Total != 1 {
		t.Fatalf("%d records", s.Total)
	}
	g := s.Games[0]
	if g.Source != protocol.SourceComputer || g.Side != "red" || g.Players.Red != "棋友1001" || g.Players.Black != "" ||
		g.StartFEN != rules.StartFEN || len(g.Moves) != 1 || g.Moves[0] != "h2e2" ||
		*g.Result.Winner != "black" || *g.Result.Reason != "resign" {
		t.Fatalf("record %+v", g)
	}
	c.LocalRestart()
	c.LocalResign() // the restarted game is another game
	if s := snapOf[record.Snapshot](c); s.Total != 2 {
		t.Fatalf("%d records after restart and resignation, want 2", s.Total)
	}
	if !strings.Contains(strings.Join(e.storage.saved, "\n"), "records/u_1=") {
		t.Errorf("no file for the account: %v", e.storage.saved)
	}

	c.ReplayRecord(g.ID)
	c.ReplayJump(1)
	if r := snapOf[local.ReplaySnapshot](c); !r.Active || r.Total != 1 || r.Ply != 1 || r.Board.Flipped != (g.Side == "black") {
		t.Fatalf("replay %+v", r)
	}

	// Saved from the record and from the result dialog; the detail replays.
	e.http.set("POST /v1/records", `{"id":"r1","name":"n"}`)
	c.SaveRecord(g.ID, "n")
	c.SaveLocalGame("n")
	e.http.set("GET /v1/records/r1", `{"id":"r1","startFen":"`+rules.StartFEN+`","moves":["h2e2","h9g7"]}`)
	c.CloseReplay()
	c.OpenSavedGame("r1")
	if s := snapOf[record.Snapshot](c); s.SavedID != "r1" || len(s.Saved) != 2 {
		t.Fatalf("saved %+v", s)
	}
	if r := snapOf[local.ReplaySnapshot](c); !r.Active || r.Total != 2 {
		t.Fatalf("replay of the saved game %+v", r)
	}
	if snapOf[local.ReplaySnapshot](c).Board.Flipped {
		t.Error("a saved game is turned round")
	}
	// Left before the saved game arrived, it opens no replay.
	c.CloseReplay()
	c.OpenSavedGame("r1")
	c.CloseReplay()
	if r := snapOf[local.ReplaySnapshot](c); r.Active {
		t.Fatalf("replay after leaving %+v", r)
	}

	// Logged out, the records leave the snapshot; another account has none.
	c.Logout()
	if s := snapOf[record.Snapshot](c); s.Total != 0 || len(s.Saved) != 0 {
		t.Fatalf("after log-out %+v", s)
	}
	e.http.set("POST /v1/auth/sms/login", strings.Replace(testSession(false), `"u_1"`, `"u_2"`, 1))
	c.LoginSms(testPhone, "123456", false)
	if s := snapOf[record.Snapshot](c); s.Total != 0 {
		t.Fatalf("u_2 sees %+v", s.Games)
	}
}

// Leaving a game resigns and closes it at once: it is recorded, once, also when
// the resignation came twice.
func TestComputerGameLeftIsRecordedOnce(t *testing.T) {
	e := newAccountEnv()
	e.http.set("POST /v1/auth/sms/login", testSession(false))
	c, _ := e.start(t)
	c.engine = blockedEngine
	c.LoginSms(testPhone, "123456", false)
	c.Sync()
	playAndResign(t, c, local.Config{Engine: [2]bool{rules.Black: true}, Level: local.LevelNovice})
	c.LocalResign()
	c.CloseLocalGame()
	if s := snapOf[record.Snapshot](c); s.Total != 1 || *s.Games[0].Result.Reason != "resign" {
		t.Fatalf("records %+v, want one", s.Games)
	}
	if snapOf[local.Snapshot](c).Active {
		t.Error("the game is still there")
	}
}

// A saved game opened while the next page of the list loads opens its replay
// once that page arrived; left before, it opens none.
func TestSavedGameOpenedDuringPagination(t *testing.T) {
	for _, leave := range []bool{false, true} {
		t.Run(fmt.Sprint("leave ", leave), func(t *testing.T) {
			e := newAccountEnv()
			e.http.set("POST /v1/auth/sms/login", testSession(false))
			c, _ := e.start(t)
			c.LoginSms(testPhone, "123456", false)
			e.http.set("GET /v1/records", `{"items":[{"id":"r1","name":"one"}],"nextCursor":"c2"}`)
			c.ListSavedGames()
			c.Sync()
			e.http.set("GET /v1/records", heldReply{`{"items":[{"id":"r2","name":"two"}],"nextCursor":null}`})
			e.http.set("GET /v1/records/r1", `{"id":"r1","name":"one","startFen":"`+rules.StartFEN+`","moves":["h2e2","h9g7"]}`)
			c.MoreSavedGames()
			c.OpenSavedGame("r1")
			if leave {
				c.CloseReplay()
			}
			c.Sync()
			c.post(func() { e.http.held() })
			s := snapOf[record.Snapshot](c)
			if len(s.Saved) != 2 || s.Detail == nil || s.Detail.ID != "r1" || len(s.Detail.Moves) != 2 {
				t.Fatalf("saved %+v, detail %+v", s.Saved, s.Detail)
			}
			r := snapOf[local.ReplaySnapshot](c)
			if leave {
				if r.Active {
					t.Fatalf("replay after leaving %+v", r)
				}
				return
			}
			c.ReplayJump(2)
			want, _ := rules.NewGame(rules.StartFEN, rules.Options{})
			for _, mv := range []string{"h2e2", "h9g7"} {
				m, _ := rules.ParseMove(mv)
				if err := want.Play(m); err != nil {
					t.Fatal(err)
				}
			}
			if r = snapOf[local.ReplaySnapshot](c); !r.Active || r.Total != 2 || r.Ply != 2 {
				t.Fatalf("replay %+v", r)
			}
			checkPosition(t, online.Snapshot{Board: r.Board}, want.FEN())
		})
	}
}

// A game played without an account is recorded under the device's nickname, no
// server hears of it, and a log-in takes it along.
func TestLocalUserPlaysAndLogsIn(t *testing.T) {
	e := newAccountEnv()
	c, rec := e.start(t)
	c.engine = blockedEngine // read by StartLocalGame on this goroutine
	c.SetLocalProfile("老棋", "k")
	playAndResign(t, c, local.Config{Engine: [2]bool{rules.Black: true}, Level: local.LevelNovice})
	c.SaveLocalGame("n")
	c.ListSavedGames()
	c.Sync()
	s := snapOf[record.Snapshot](c)
	if s.Total != 1 || s.Games[0].Players.Red != "老棋" {
		t.Fatalf("records %+v", s)
	}
	if a := accountSnap(c); a.Local.Games != 1 {
		t.Fatalf("games counted: %+v", a.Local)
	}
	if len(e.http.sent) != 0 || e.server.Last() != nil {
		t.Fatalf("the server heard of it: %q", e.http.sent)
	}
	e.http.set("POST /v1/auth/sms/login", testSession(false))
	c.LoginSms(testPhone, "123456", false)
	c.Sync()
	if s := snapOf[record.Snapshot](c); s.Total != 1 {
		t.Fatalf("after log-in %d records", s.Total)
	}

	// The game the user was looking at is found again by what it is, and the
	// UI is sent to its replay; a game the account has not goes to the list.
	g := s.Games[0]
	g.ID = 99 // the id it had means nothing to the account
	rec.log = nil
	c.ReplayRecordLike(g)
	c.Sync()
	id := snapOf[record.Snapshot](c).Games[0].ID
	if want := fmt.Sprintf("note core.Navigate{To:%d, Arg:%q}", PageRecords, strconv.Itoa(id)); !slices.Contains(rec.log, want) {
		t.Errorf("log %q, want %s", rec.log, want)
	}
	if r := snapOf[local.ReplaySnapshot](c); !r.Active || r.Total != len(g.Moves) {
		t.Errorf("replay %+v", r)
	}
	g.PlayedAt++
	rec.log = nil
	c.ReplayRecordLike(g)
	c.Sync()
	if want := fmt.Sprintf("note core.Navigate{To:%d, Arg:\"\"}", PageRecords); !slices.Contains(rec.log, want) {
		t.Errorf("log %q, want %s", rec.log, want)
	}
}

func TestOnlineGameIsRecordedOnce(t *testing.T) {
	pg := serverGame(t, "red", "h2e2", "h9g7")
	c, gs, server, _ := onlineCore(t, pg)
	c.post(func() { c.records.Load("u_1") })
	end := protocol.GameEnd{Head: protocol.Head{Type: protocol.TypeGameEnd}, GameID: pg.GameID, Reason: "draw-agreed", Seq: pg.Seq}
	end.Digest = protocol.Digest(pg.GameID, pg.Seq, pg.Fen, protocol.Status{Over: true, Reason: &end.Reason})
	push(server.Last(), end)
	c.Sync()
	push(server.Last(), end) // a later snapshot of the finished game
	s := snapOf[record.Snapshot](c)
	if s.Total != 1 {
		t.Fatalf("%d records", s.Total)
	}
	g := s.Games[0]
	if g.GameID != "g_1" || g.Source != protocol.SourceFree || g.Side != "red" || g.Players.Red != "红" || g.Players.Black != "黑" ||
		g.StartFEN != rules.StartFEN || strings.Join(g.Moves, " ") != "h2e2 h9g7" ||
		g.Result.Winner != nil || *g.Result.Reason != "draw-agreed" {
		t.Fatalf("record %+v", g)
	}

	// The finished game shown again after a reconnect is not kept twice.
	pg.Status = protocol.Status{Over: true, Reason: &end.Reason}
	pg.Clock.Active = nil
	pg.Digest = protocol.Digest(pg.GameID, pg.Seq, pg.Fen, pg.Status)
	gs.resume, gs.game = "game", pg
	server.Last().Drop()
	c.Sync()
	gs.clock.Advance(time.Minute)
	if s := snapOf[record.Snapshot](c); s.Total != 1 || !onlineSnap(c).Over || len(server.Conns()) != 2 {
		t.Fatalf("after reconnect: %d records, over=%v, %d connections", s.Total, onlineSnap(c).Over, len(server.Conns()))
	}
}

// A rated game keeps the user's score change, also after the records are read
// again from storage, as after a restart; a free game has none.
func TestRatedGameKeepsItsRatingChange(t *testing.T) {
	pg := serverGame(t, "red", "h2e2", "h9g7")
	pg.Mode = "rated"
	c, _, server, _ := onlineCore(t, pg)
	c.post(func() { c.records.Load("u_1") })
	before, after, level := 1180, 1192, 7
	end := protocol.GameEnd{Head: protocol.Head{Type: protocol.TypeGameEnd}, GameID: pg.GameID, Reason: "draw-agreed", Seq: pg.Seq,
		Rating: &protocol.Rating{Placed: true, Placement: protocol.Placement{Done: 5, Total: 5}, ScoreBefore: &before, ScoreAfter: &after, LevelBefore: &level, LevelAfter: &level}}
	end.Digest = protocol.Digest(pg.GameID, pg.Seq, pg.Fen, protocol.Status{Over: true, Reason: &end.Reason})
	push(server.Last(), end)
	c.Sync()
	c.post(func() { c.records.Load("u_1") }) // read again from storage
	s := snapOf[record.Snapshot](c)
	if s.Total != 1 || s.Games[0].Source != protocol.SourceRated || s.Games[0].RatingChange == nil || *s.Games[0].RatingChange != 12 {
		t.Fatalf("records %+v", s.Games)
	}
}

// After a reconnect the server sends the finished game, then its game-end with the
// rating change (ws.md 8.3): the record is written from the game and gets the change.
func TestRatingChangeAfterReconnect(t *testing.T) {
	pg := serverGame(t, "red", "h2e2", "h9g7")
	pg.Mode = "rated"
	c, gs, server, _ := onlineCore(t, pg)
	c.post(func() { c.records.Load("u_1") })
	reason := "abandoned"
	winner := "black"
	over := pg
	over.Status = protocol.Status{Over: true, Winner: &winner, Reason: &reason}
	over.Clock.Active = nil
	over.Digest = protocol.Digest(over.GameID, over.Seq, over.Fen, over.Status)
	gs.resume, gs.game = "game", over
	server.Last().Drop()
	c.Sync()
	gs.clock.Advance(time.Minute)
	for i := 0; !onlineSnap(c).Final; i++ { // the game comes after hello-ok, on the connection's goroutine
		if i == 100 {
			t.Fatal("the finished game was not shown again")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if s := snapOf[record.Snapshot](c); s.Total != 1 || s.Games[0].RatingChange != nil {
		t.Fatalf("records after the game: %+v", s.Games)
	}
	before, after, level := 1180, 1171, 7
	end := protocol.GameEnd{Head: protocol.Head{Type: protocol.TypeGameEnd}, GameID: pg.GameID, Reason: reason, Winner: &winner, Seq: pg.Seq,
		Digest: over.Digest,
		Rating: &protocol.Rating{Placed: true, Placement: protocol.Placement{Done: 5, Total: 5}, ScoreBefore: &before, ScoreAfter: &after, LevelBefore: &level, LevelAfter: &level}}
	push(server.Last(), end)
	c.Sync()
	if s := snapOf[record.Snapshot](c); s.Total != 1 || s.Games[0].RatingChange == nil || *s.Games[0].RatingChange != -9 {
		t.Fatalf("records after game-end: %+v", s.Games)
	}
}

// A game whose moves this client could not replay goes on from the server's position
// without its opening (ws.md 2.1). At the end it is not recorded: the moves are not the
// whole game.
func TestGameWithoutOpeningIsNotRecorded(t *testing.T) {
	pg := serverGame(t, "red", "h2e2", "h9g7")
	pg.Steps[0].Move = "b2e2" // not what the server played: the replay ends elsewhere
	c, _, server, _ := onlineCore(t, pg)
	c.post(func() { c.records.Load("u_1") })
	end := protocol.GameEnd{Head: protocol.Head{Type: protocol.TypeGameEnd}, GameID: pg.GameID, Reason: "draw-agreed", Seq: pg.Seq}
	end.Digest = protocol.Digest(pg.GameID, pg.Seq, pg.Fen, protocol.Status{Over: true, Reason: &end.Reason})
	push(server.Last(), end)
	c.Sync()
	if !onlineSnap(c).Over || onlineSnap(c).Final {
		t.Fatalf("over=%v final=%v, want over and not final", onlineSnap(c).Over, onlineSnap(c).Final)
	}
	if s := snapOf[record.Snapshot](c); s.Total != 0 {
		t.Fatalf("%d records", s.Total)
	}
}

// The replay of a game the user played as Black is seen from Black's side, and
// so is a trial opened from it.
func TestReplayFromTheUsersSide(t *testing.T) {
	e := newAccountEnv()
	e.http.set("POST /v1/auth/sms/login", testSession(false))
	c, _ := e.start(t)
	c.engine = blockedEngine // read by StartLocalGame on this goroutine
	c.LoginSms(testPhone, "123456", false)
	c.Sync()
	if err := c.StartLocalGame(local.Config{Engine: [2]bool{rules.Red: true}, Level: local.LevelNovice}); err != nil {
		t.Fatal(err)
	}
	c.LocalResign()
	c.Sync()
	s := snapOf[record.Snapshot](c)
	if s.Total != 1 || s.Games[0].Side != "black" {
		t.Fatalf("records %+v", s.Games)
	}
	c.ReplayRecord(s.Games[0].ID)
	c.ReplayToSandbox()
	c.Sync()
	if r := snapOf[local.ReplaySnapshot](c); !r.Active || !r.Board.Flipped {
		t.Errorf("replay %+v", r)
	}
	if b := snapOf[local.SandboxSnapshot](c); !b.Active || !b.Board.Flipped {
		t.Errorf("trial %+v", b)
	}
}

// A game against the computer ends with the session: its clock does not run on into the
// records of the account that logs in next.
func TestLogoutClosesLocalGame(t *testing.T) {
	e := newAccountEnv()
	c, _ := e.start(t)
	c.engine = blockedEngine
	smsLogin(e, c, "u_1")
	cfg := local.Config{Level: local.LevelBeginner, Time: clock.Control{Main: 60_000}}
	cfg.Engine[rules.Black] = true
	if err := c.StartLocalGame(cfg); err != nil {
		t.Fatal(err)
	}
	c.Logout()
	if s := snapOf[local.Snapshot](c); s.Active {
		t.Fatal("the game goes on signed out")
	}
	smsLogin(e, c, "u_2")
	e.clock.Advance(2 * time.Minute)
	if s := snapOf[record.Snapshot](c); s.Total != 0 {
		t.Fatalf("%d records in the next account", s.Total)
	}
}
