package core

import (
	"encoding/json"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/nova-digital-tech/xiaoju-clients/core/match"
	"github.com/nova-digital-tech/xiaoju-clients/core/mode"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/core/room"
	"github.com/nova-digital-tech/xiaoju-clients/platform/mock"
)

// lobbyServer is the fake server's script: it answers hello with resume and
// hands every other message to on, which answers with reply or pushes.
type lobbyServer struct {
	resume string
	on     func(sc *mock.ServerConn, typ, id string)
}

func (l *lobbyServer) install(server *mock.Server) {
	server.OnSend = func(sc *mock.ServerConn, data []byte) {
		var m struct{ Type, ID string }
		json.Unmarshal(data, &m)
		switch {
		case m.Type == "hello":
			sc.Push(fmt.Appendf(nil, `{"type":"hello-ok","re":%q,"v":1,"now":1797000000000,"account":{"id":"u_1"},"resume":%q}`, m.ID, l.resume))
		case l.on != nil:
			l.on(sc, m.Type, m.ID)
		}
	}
}

// reply sends a message answering request id: body is its JSON without braces.
func reply(sc *mock.ServerConn, id, body string) {
	sc.Push(fmt.Appendf(nil, `{"re":%q,%s}`, id, body))
}

func replyError(sc *mock.ServerConn, id, code string) {
	reply(sc, id, fmt.Sprintf(`"type":"error","code":%q,"params":{},"message":"m"`, code))
}

func pushBody(c *Core, sc *mock.ServerConn, body string) {
	sc.Push([]byte("{" + body + "}"))
	c.Sync()
}

// lobbyCore is a core signed in as u_1 and connected to a scripted server.
func lobbyCore(t *testing.T) (*Core, *recorder, *accountEnv, *lobbyServer) {
	e := newAccountEnv()
	l := &lobbyServer{resume: "none"}
	l.install(e.server)
	e.http.set("POST /v1/auth/sms/login", testSession(false))
	c, rec := e.start(t)
	c.LoginSms(testPhone, "123456", false)
	c.Sync()
	rec.log = nil
	return c, rec, e, l
}

// snapOf returns the current snapshot of type T; the zero value if none.
func snapOf[T any](c *Core) (s T) {
	c.Sync() // also for a draft being written, whose end publishes
	c.post(func() {
		for _, sn := range c.snaps {
			if v, ok := sn.clone().(T); ok {
				s = v
			}
		}
	})
	c.Sync()
	return s
}

func note(n Notification) string { return fmt.Sprintf("note %#v", n) }

const queuedBody = `"type":"queued","game":"xiangqi","mode":"rated","since":1797000030000`

// gameStartBody is the game-start of game g_1, of room code when not empty.
func gameStartBody(t *testing.T, code string) string {
	pg := serverGame(t, "red")
	if code != "" {
		pg.Mode, pg.RoomCode = "friend", &code
	}
	data, _ := json.Marshal(pg)
	return `"type":"game-start","game":` + string(data)
}

func queuedCore(t *testing.T) (*Core, *recorder, *accountEnv, *lobbyServer) {
	c, rec, e, l := lobbyCore(t)
	l.on = func(sc *mock.ServerConn, typ, id string) { reply(sc, id, queuedBody) }
	c.StartMatch("xiangqi", "rated")
	c.Sync()
	if s := snapOf[match.Snapshot](c); s.State != match.Queued || s.Game != "xiangqi" || s.Mode != "rated" {
		t.Fatalf("after match: %+v", s)
	}
	rec.log = nil
	return c, rec, e, l
}

// The acceptance criterion: a cancel racing a match ends in the game, in
// either order of game-start and the cancel's already-in-game (ws.md 3.2).
func TestCancelRacingMatchEndsInGame(t *testing.T) {
	toGame := note(Navigate{To: PageGame, Arg: "g_1"})
	gameStart := gameStartBody(t, "")

	t.Run("game-start before the cancel's answer", func(t *testing.T) {
		c, rec, _, l := queuedCore(t)
		l.on = func(sc *mock.ServerConn, typ, id string) {
			sc.Push([]byte("{" + gameStart + "}"))
			replyError(sc, id, "already-in-game")
		}
		c.CancelMatch()
		c.Sync()
		if got := notes(rec); !slices.Equal(got, []string{toGame}) {
			t.Errorf("notes %q, want only %s", got, toGame)
		}
		if s := snapOf[match.Snapshot](c); s.State != match.Idle {
			t.Errorf("match after the game started: %+v", s)
		}
	})

	t.Run("the cancel's answer before game-start", func(t *testing.T) {
		c, rec, e, l := queuedCore(t)
		l.on = func(sc *mock.ServerConn, typ, id string) { replyError(sc, id, "already-in-game") }
		c.CancelMatch()
		c.Sync()
		// Not cancelled: still waiting, and nothing shown.
		if s := snapOf[match.Snapshot](c); s.State != match.Queued {
			t.Errorf("match after already-in-game: %+v, want Queued", s)
		}
		if got := notes(rec); len(got) != 0 {
			t.Errorf("notes before game-start: %q", got)
		}
		pushBody(c, e.server.Last(), gameStart)
		if got := notes(rec); !slices.Equal(got, []string{toGame}) {
			t.Errorf("notes %q, want only %s", got, toGame)
		}
	})

	t.Run("the cancel first", func(t *testing.T) {
		c, rec, _, l := queuedCore(t)
		l.on = func(sc *mock.ServerConn, typ, id string) {
			if typ != "cancel-match" {
				t.Errorf("sent %s", typ)
			}
			reply(sc, id, `"type":"match-cancelled"`)
		}
		c.CancelMatch()
		c.Sync()
		// Out of the queue, and said so: the one end of a wait that counts.
		if s := snapOf[match.Snapshot](c); s != (match.Snapshot{Left: 1}) {
			t.Errorf("match after cancel: %+v", s)
		}
		if got := notes(rec); len(got) != 0 {
			t.Errorf("notes %q", got)
		}
	})
}

func TestMatchFailuresBecomeToasts(t *testing.T) {
	for _, code := range []string{"registered-only", "already-queued", "already-in-room", "already-in-game"} {
		c, rec, _, l := lobbyCore(t)
		l.on = func(sc *mock.ServerConn, typ, id string) { replyError(sc, id, code) }
		c.StartMatch("xiangqi", "rated")
		c.Sync()
		if got := notes(rec); !slices.Equal(got, []string{note(Toast{code})}) {
			t.Errorf("%s: notes %q", code, got)
		}
		if s := snapOf[match.Snapshot](c); s.State != match.Idle {
			t.Errorf("%s: match %+v", code, s)
		}
	}
	c, rec, _, l := queuedCore(t)
	l.on = func(sc *mock.ServerConn, typ, id string) { replyError(sc, id, "not-queued") }
	c.CancelMatch()
	c.Sync()
	if got := notes(rec); !slices.Equal(got, []string{note(Toast{"not-queued"})}) {
		t.Errorf("not-queued: notes %q", got)
	}
	if s := snapOf[match.Snapshot](c); s.State != match.Idle {
		t.Errorf("not-queued: match %+v", s)
	}
}

// After a restart of the app the handshake finds the account in a queue: the
// server pushes queued and the UI goes back to the mode page. A later
// handshake that finds no queue ends the wait.
func TestMatchResume(t *testing.T) {
	c, rec, e, l := lobbyCore(t)
	l.resume = "queue"
	e.server.Last().Drop()
	step(c, e.clock, 2*time.Second)
	pushBody(c, e.server.Last(), queuedBody)
	if got := notes(rec); !slices.Equal(got, []string{note(Navigate{To: PageMode, Arg: "xiangqi/rated"})}) {
		t.Errorf("notes %q", got)
	}
	s := snapOf[match.Snapshot](c)
	// The fake server's clock read 1797000000000 at the hello, within the
	// last 2 s, so on this device since is 30 s after that moment.
	if d := s.Since.Sub(e.clock.Now()); s.State != match.Queued || d <= 28*time.Second || d > 30*time.Second {
		t.Errorf("match %+v (now %v)", s, e.clock.Now())
	}

	// Reconnecting while still queued does not navigate again.
	rec.log = nil
	e.server.Last().Drop()
	step(c, e.clock, 2*time.Second)
	pushBody(c, e.server.Last(), queuedBody)
	if got := notes(rec); len(got) != 0 {
		t.Errorf("notes on reconnect %q", got)
	}

	l.resume = "none"
	e.server.Last().Drop()
	step(c, e.clock, 2*time.Second)
	if s := snapOf[match.Snapshot](c); s.State != match.Idle {
		t.Errorf("match after resume none: %+v", s)
	}
}

func roomBody(phase, guest string) string {
	return fmt.Sprintf(`"type":"room","room":{"code":"4827105","phase":%q,
		"settings":{"game":"xiangqi","hostSide":"red","baseMs":600000,"moveLimitMs":60000,"handicap":["b0"]},
		"host":{"player":{"id":"u_1","name":"h","avatar":"m","level":7},"online":true},"guest":%s}`, phase, guest)
}

func guestSeat(ready bool) string {
	return fmt.Sprintf(`{"player":{"id":"u_2","name":"g","avatar":null,"level":null},"online":true,"ready":%v}`, ready)
}

var testSettings = protocol.RoomSettings{Game: "xiangqi", HostSide: "red", BaseMs: 600000, MoveLimitMs: 60000, Handicap: []string{"b0"}}

// The acceptance criterion: each failure code of ws.md 4.2 becomes a toast
// carrying that code.
func TestRoomFailureCodesBecomeToasts(t *testing.T) {
	for _, tc := range []struct {
		code, sent string
		run        func(*Core)
	}{
		{"room-not-found", "join-room", func(c *Core) { c.JoinRoom("4827105") }},
		{"room-full", "join-room", func(c *Core) { c.JoinRoom("4827105") }},
		{"not-in-room", "ready", func(c *Core) { c.SetReady(true) }},
		{"not-host", "start-room", (*Core).StartRoom},
		{"not-guest", "leave-room", (*Core).LeaveRoom},
		{"not-ready", "start-room", (*Core).StartRoom},
		{"room-playing", "close-room", (*Core).CloseRoom},
		{"bad-settings", "update-room", func(c *Core) { c.UpdateRoom(testSettings) }},
		{"already-queued", "create-room", func(c *Core) { c.CreateRoom(testSettings) }},
		{"already-in-room", "create-room", func(c *Core) { c.CreateRoom(testSettings) }},
		{"already-in-game", "join-room", func(c *Core) { c.JoinRoom("4827105") }},
	} {
		c, rec, _, l := lobbyCore(t)
		l.on = func(sc *mock.ServerConn, typ, id string) {
			if typ != tc.sent {
				t.Errorf("%s: sent %s, want %s", tc.code, typ, tc.sent)
			}
			replyError(sc, id, tc.code)
		}
		tc.run(c)
		c.Sync()
		if got := notes(rec); !slices.Equal(got, []string{note(Toast{tc.code})}) {
			t.Errorf("%s: notes %q", tc.code, got)
		}
		if s := snapOf[room.Snapshot](c); s.Room != nil || s.Busy {
			t.Errorf("%s: room %+v", tc.code, s)
		}
	}
}

// The host's side: create, a guest sits and gets ready, change settings,
// start, back in the room after the game, play again, dissolve.
func TestRoomAsHost(t *testing.T) {
	c, rec, e, l := lobbyCore(t)
	var sent []string
	answers := map[string]string{
		"create-room": roomBody("waiting", "null"),
		"update-room": roomBody("waiting", guestSeat(false)),
		"start-room":  gameStartBody(t, "4827105"),
		"close-room":  `"type":"room-closed"`,
	}
	l.on = func(sc *mock.ServerConn, typ, id string) {
		sent = append(sent, string(sc.Sent()[len(sc.Sent())-1]))
		reply(sc, id, answers[typ])
	}
	wantNotes := func(what string, want ...string) {
		t.Helper()
		c.Sync()
		if got := notes(rec); !slices.Equal(got, want) {
			t.Errorf("%s: notes %q, want %q", what, got, want)
		}
		rec.log = nil
	}
	toRoom := note(Navigate{To: PageRoom, Arg: "4827105"})

	c.CreateRoom(protocol.RoomSettings{Game: "jieqi", HostSide: "random", BaseMs: 600000})
	wantNotes("create", toRoom)
	if want := `{"type":"create-room","id":"c2","settings":{"game":"jieqi","hostSide":"random","baseMs":600000,"moveLimitMs":0,"handicap":[]}}`; sent[0] != want {
		t.Errorf("create-room sent %s", sent[0])
	}
	if s := snapOf[room.Snapshot](c); s.Room == nil || !s.Host || s.Room.Guest != nil || s.Busy {
		t.Errorf("after create: %+v", s)
	}

	pushBody(c, e.server.Last(), roomBody("waiting", guestSeat(true)))
	if s := snapOf[room.Snapshot](c); s.Room.Guest == nil || !s.Room.Guest.Ready {
		t.Errorf("after the guest got ready: %+v", s.Room)
	}
	// The settings the room has already are not sent again (room.Update).
	c.UpdateRoom(testSettings)
	if s := snapOf[room.Snapshot](c); !s.Room.Guest.Ready || s.Busy {
		t.Errorf("after saving the settings as they were: %+v", s)
	}
	changed := testSettings
	changed.MoveLimitMs = 30000
	c.UpdateRoom(changed)
	wantNotes("seats and settings change in place")
	if s := snapOf[room.Snapshot](c); s.Room.Guest.Ready {
		t.Error("ready mark kept after a settings change")
	}

	c.StartRoom()
	wantNotes("start", note(Navigate{To: PageGame, Arg: "g_1"}))
	if g := onlineSnap(c); !g.Active || g.RoomCode != "4827105" {
		t.Errorf("game after start: active %v room %q", g.Active, g.RoomCode)
	}
	if s := snapOf[room.Snapshot](c); s.Room.Phase != protocol.PhasePlaying {
		t.Errorf("phase after start: %s", s.Room.Phase)
	}

	// The game ends: the server pushes the room, waiting again (ws.md 8.3).
	pushBody(c, e.server.Last(), roomBody("waiting", guestSeat(false)))
	c.PlayAgain()
	wantNotes("play again", toRoom)
	if s := snapOf[room.Snapshot](c); s.Room.Phase != protocol.PhaseWaiting || s.Room.Guest.Ready {
		t.Errorf("room after the game: %+v", s.Room)
	}

	c.CloseRoom()
	wantNotes("dissolve", note(Navigate{To: PageFriend}))
	if s := snapOf[room.Snapshot](c); s.Room != nil || s.Host {
		t.Errorf("after dissolve: %+v", s)
	}
	c.PlayAgain()
	wantNotes("play again without a room", note(Toast{"room-not-found"}))
}

// The guest's side: join, ready, leave; then join again and the host
// dissolves the room.
func TestRoomAsGuest(t *testing.T) {
	c, rec, e, l := lobbyCore(t)
	room2 := func(ready bool) string { // u_1 sits as the guest of u_9's room
		return fmt.Sprintf(`"type":"room","room":{"code":"1234567","phase":"waiting",
			"settings":{"game":"xiangqi","hostSide":"red","baseMs":600000,"moveLimitMs":0,"handicap":[]},
			"host":{"player":{"id":"u_9","name":"h","avatar":null,"level":3},"online":true},
			"guest":{"player":{"id":"u_1","name":"g","avatar":"m","level":null},"online":true,"ready":%v}}`, ready)
	}
	l.on = func(sc *mock.ServerConn, typ, id string) {
		last := string(sc.Sent()[len(sc.Sent())-1])
		switch typ {
		case "join-room":
			reply(sc, id, room2(false))
		case "ready":
			if want := fmt.Sprintf(`{"type":"ready","id":%q,"ready":true}`, id); last != want {
				t.Errorf("ready sent %s", last)
			}
			reply(sc, id, room2(true))
		case "leave-room":
			reply(sc, id, `"type":"room-left"`)
		}
	}
	toRoom, toFriend := note(Navigate{To: PageRoom, Arg: "1234567"}), note(Navigate{To: PageFriend})

	c.JoinRoom("1234567")
	c.SetReady(true) // ignored: the join is still under way
	c.Sync()
	if s := snapOf[room.Snapshot](c); s.Room == nil || s.Room.Guest.Ready {
		t.Errorf("after join: %+v", s)
	}
	c.SetReady(true)
	c.Sync()
	if s := snapOf[room.Snapshot](c); s.Room == nil || s.Host || !s.Room.Guest.Ready {
		t.Errorf("after join and ready: %+v", s)
	}
	c.LeaveRoom()
	c.Sync()
	if s := snapOf[room.Snapshot](c); s.Room != nil {
		t.Errorf("after leave: %+v", s)
	}

	c.JoinRoom("1234567")
	c.Sync()
	pushBody(c, e.server.Last(), `"type":"room-closed"`)
	if s := snapOf[room.Snapshot](c); s.Room != nil {
		t.Errorf("after the host dissolved: %+v", s)
	}
	if got, want := notes(rec), []string{toRoom, toFriend, toRoom, toFriend, note(Toast{"room-closed"})}; !slices.Equal(got, want) {
		t.Errorf("notes %q, want %q", got, want)
	}
}

// A handshake that finds the account in a room brings the room back; one
// that finds it in none (removed after 60 s offline, ws.md 4.3) drops it.
func TestRoomResume(t *testing.T) {
	c, rec, e, l := lobbyCore(t)
	reconnect := func(resume string) {
		l.resume = resume
		e.server.Last().Drop()
		step(c, e.clock, 2*time.Second)
	}
	reconnect("room")
	pushBody(c, e.server.Last(), roomBody("waiting", "null"))
	reconnect("room")
	pushBody(c, e.server.Last(), roomBody("waiting", "null"))
	reconnect("game") // a game of the room: the room stays
	if s := snapOf[room.Snapshot](c); s.Room == nil {
		t.Error("room dropped while its game goes on")
	}
	reconnect("none")
	if s := snapOf[room.Snapshot](c); s.Room != nil {
		t.Errorf("room after resume none: %+v", s)
	}
	want := []string{note(Navigate{To: PageRoom, Arg: "4827105"}), note(Navigate{To: PageFriend})}
	if got := notes(rec); !slices.Equal(got, want) {
		t.Errorf("notes %q, want %q", got, want)
	}
}

// Logging out with a request under way and a room open leaves neither a
// failure toast nor the room.
func TestLogoutResetsLobby(t *testing.T) {
	c, rec, _, l := lobbyCore(t)
	l.on = func(sc *mock.ServerConn, typ, id string) {
		if typ == "create-room" {
			reply(sc, id, roomBody("waiting", "null"))
		} // match gets no answer
	}
	c.CreateRoom(testSettings)
	c.Sync()
	rec.log = nil
	c.StartMatch("xiangqi", "free")
	c.Logout()
	c.Sync()
	if got := notes(rec); !slices.Equal(got, []string{toGuide}) {
		t.Errorf("notes %q", got)
	}
	if r, m := snapOf[room.Snapshot](c), snapOf[match.Snapshot](c); r.Room != nil || m.State != match.Idle {
		t.Errorf("room %+v match %+v", r, m)
	}
	if s := snapOf[mode.Snapshot](c); s.Ratings != nil {
		t.Errorf("ratings after log-out: %+v", s.Ratings)
	}
}

func TestModeInformation(t *testing.T) {
	e := newAccountEnv()
	me := `{"id":"u_1","name":"n","avatar":"m","bindings":["phone"],"ratings":{
		"xiangqi":{"placed":true,"placementGames":5,"placementTotal":5,"score":1196,"level":7,"bestLevel":8,"games":12,"wins":6,"draws":2,"losses":4},
		"jieqi":{"placed":false,"placementGames":3,"placementTotal":5,"score":null,"level":null,"bestLevel":null,"games":3,"wins":1,"draws":0,"losses":2}}}`
	e.http.set("POST /v1/auth/sms/login", fmt.Sprintf(`{"token":"t","expiresAt":1,"account":%s,"isNew":false}`, me))
	c, rec := e.start(t)
	c.LoginSms(testPhone, "123456", false)
	c.Sync()
	s := snapOf[mode.Snapshot](c)
	if s.Ratings == nil {
		t.Fatal("no ratings after log-in")
	}
	x, j := s.Ratings.Xiangqi, s.Ratings.Jieqi
	if !x.Placed || *x.Score != 1196 || *x.Level != 7 || *x.BestLevel != 8 || x.Games != 12 || x.Wins != 6 || x.Draws != 2 || x.Losses != 4 {
		t.Errorf("xiangqi %+v", x)
	}
	if j.Placed || j.PlacementGames != 3 || j.PlacementTotal != 5 || j.Score != nil || j.Level != nil {
		t.Errorf("jieqi %+v", j)
	}
	if !s.Loaded || len(s.Rules) != 2 || s.Rules[1].Mode != "free" || !s.Rules[1].Takeback ||
		!slices.Equal(s.Friend.BaseMs, []int64{300000, 600000}) || !slices.Equal(s.Friend.MoveLimitMs, []int64{0, 60000}) {
		t.Errorf("rules %+v", s)
	}

	// A failed reload is a toast and keeps what was loaded.
	rec.log = nil
	e.http.set("GET /v1/modes", &protocol.Error{Code: "rate-limited"})
	c.LoadModes()
	c.Sync()
	if got := notes(rec); !slices.Equal(got, []string{note(Toast{"rate-limited"})}) {
		t.Errorf("notes %q", got)
	}
	if s := snapOf[mode.Snapshot](c); !s.Loaded || len(s.Rules) != 2 {
		t.Errorf("after a failed reload: %+v", s)
	}
}

// The app restarted during a friend game holds no room: the room the server
// pushes when the game ends (ws.md 8.3) must not take the user off the game
// page and its result; play again still finds the room.
func TestRoomPushedAfterResumedGameDoesNotNavigate(t *testing.T) {
	c, rec, e, l := lobbyCore(t)
	l.resume = "game"
	e.server.Last().Drop()
	step(c, e.clock, 2*time.Second)
	pushBody(c, e.server.Last(), roomBody("waiting", guestSeat(false)))
	if got := notes(rec); len(got) != 0 {
		t.Errorf("notes %q, want none", got)
	}
	if s := snapOf[room.Snapshot](c); s.Room == nil || s.Room.Phase != protocol.PhaseWaiting {
		t.Errorf("room %+v", s)
	}
	c.PlayAgain()
	c.Sync()
	if got := notes(rec); !slices.Equal(got, []string{note(Navigate{To: PageRoom, Arg: "4827105"})}) {
		t.Errorf("play again: notes %q", got)
	}
}

// After a friend game the guest plays again and is on the room page; the
// host dissolving the room then sends the UI to the friend page. The game
// module still holds the finished game, which must not stand in the way.
func TestRoomClosedAfterGameNavigates(t *testing.T) {
	c, rec, e, _ := lobbyCore(t)
	sc := e.server.Last()
	pushBody(c, sc, gameStartBody(t, "4827105"))
	winner, reason := "black", "resign"
	end, _ := json.Marshal(protocol.GameEnd{Head: protocol.Head{Type: protocol.TypeGameEnd}, GameID: "g_1", Winner: &winner, Reason: reason,
		Digest: protocol.Digest("g_1", 0, serverGame(t, "red").Fen, protocol.Status{Over: true, Winner: &winner, Reason: &reason})})
	sc.Push(end)
	pushBody(c, sc, roomBody("waiting", guestSeat(false)))
	if g := onlineSnap(c); !g.Over {
		t.Fatalf("game not over: %+v", g.Result)
	}
	c.PlayAgain()
	c.Sync()
	rec.log = nil
	pushBody(c, sc, `"type":"room-closed"`)
	if got := notes(rec); !slices.Equal(got, []string{note(Navigate{To: PageFriend}), note(Toast{"room-closed"})}) {
		t.Errorf("notes %q, want the friend page and the message", got)
	}
	if s := snapOf[room.Snapshot](c); s.Room != nil {
		t.Errorf("room %+v", s)
	}
}

// When the modes fail at sign-in, a later LoadModes brings them, the times
// of friend rooms included.
func TestModesLoadAfterFailure(t *testing.T) {
	e := newAccountEnv()
	e.http.set("GET /v1/modes", &protocol.Error{Code: "rate-limited"})
	c, _ := e.start(t)
	c.LoginSms(testPhone, "123456", false)
	c.Sync()
	if s := snapOf[mode.Snapshot](c); s.Loaded {
		t.Fatalf("loaded after a failure: %+v", s)
	}
	e.http.set("GET /v1/modes", testModes)
	c.LoadModes()
	c.Sync()
	if s := snapOf[mode.Snapshot](c); !s.Loaded || len(s.Friend.BaseMs) == 0 {
		t.Errorf("after the reload: %+v", s)
	}
}

// A connection that ended for good (4002, 4005) leaves no wait and no room behind: neither
// could be left any more, and the UI would stay on their pages.
func TestStoppedConnectionLeavesLobby(t *testing.T) {
	for _, code := range []int{4002, 4005} {
		c, rec, e, _ := queuedCore(t)
		e.server.Last().CloseWith(code)
		c.Sync()
		if s := snapOf[match.Snapshot](c); s != (match.Snapshot{}) {
			t.Errorf("%d: still waiting: %+v", code, s)
		}
		if slices.Contains(rec.log, note(Navigate{To: PageFriend})) {
			t.Errorf("%d: a wait goes to the friend page", code)
		}

		c, rec, e, _ = lobbyCore(t)
		pushBody(c, e.server.Last(), roomBody("waiting", "null"))
		rec.log = nil
		e.server.Last().CloseWith(code)
		c.Sync()
		if s := snapOf[room.Snapshot](c); s.Room != nil || !slices.Contains(rec.log, note(Navigate{To: PageFriend})) {
			t.Errorf("%d: room %+v, notes %q", code, s, rec.log)
		}
	}
}

// Offline, a wait and a room can be left at once; the next handshake tells the server and
// does not bring the user back.
func TestLeaveLobbyOffline(t *testing.T) {
	back := func(c *Core, e *accountEnv, l *lobbyServer, resume, body string) (sent []string) {
		l.resume = resume
		l.on = func(_ *mock.ServerConn, typ, _ string) { sent = append(sent, typ) }
		step(c, e.clock, 2*time.Second)
		pushBody(c, e.server.Last(), body)
		return sent
	}
	c, rec, e, l := queuedCore(t)
	rec.log = nil
	e.server.Last().Drop()
	c.CancelMatch()
	c.Sync()
	if s := snapOf[match.Snapshot](c); s != (match.Snapshot{}) {
		t.Errorf("still waiting: %+v", s)
	}
	if sent := back(c, e, l, "queue", queuedBody); !slices.Equal(sent, []string{"cancel-match"}) || len(notes(rec)) != 0 {
		t.Errorf("sent %q, notes %q", sent, notes(rec))
	}

	c, rec, e, l = lobbyCore(t)
	pushBody(c, e.server.Last(), roomBody("waiting", "null"))
	rec.log = nil
	e.server.Last().Drop()
	c.CloseRoom()
	c.Sync()
	want := []string{note(Navigate{To: PageFriend})}
	if sent := back(c, e, l, "room", roomBody("waiting", "null")); !slices.Equal(sent, []string{"close-room"}) || !slices.Equal(notes(rec), want) {
		t.Errorf("sent %q, notes %q", sent, notes(rec))
	}
	if s := snapOf[room.Snapshot](c); s.Room != nil {
		t.Errorf("room %+v", s)
	}
}

// matchLog records each snapshot of matching as its state and its Left.
type matchLog struct{ got []string }

func (l *matchLog) Snapshot(s any) {
	if m, ok := s.(match.Snapshot); ok {
		l.got = append(l.got, fmt.Sprintf("%d/%d", m.State, m.Left))
	}
}
func (l *matchLog) Notify(Notification) {}

// What the UI may act on after 改为人机对战: match.Snapshot.Left goes up only
// when the server confirmed the cancel, with the snapshot that shows the wait
// over, through the whole core: the connection, a game found, the session.
// The sequences here, as "state/left", are the ones view's tests replay.
func TestMatchLeftThroughTheCore(t *testing.T) {
	const idle, queued, cancelling = match.Idle, match.Queued, match.Cancelling
	seq := func(pairs ...any) (out []string) {
		for i := 0; i < len(pairs); i += 2 {
			out = append(out, fmt.Sprintf("%d/%d", pairs[i], pairs[i+1]))
		}
		return out
	}
	open := func(t *testing.T) (*Core, *recorder, *accountEnv, *lobbyServer, *matchLog) {
		c, rec, e, l := queuedCore(t)
		log := &matchLog{}
		c.Subscribe(log)
		c.Sync()
		log.got = nil
		return c, rec, e, l, log
	}
	want := func(t *testing.T, log *matchLog, pairs ...any) {
		t.Helper()
		if w := seq(pairs...); !slices.Equal(log.got, w) {
			t.Errorf("matching went %v, want %v", log.got, w)
		}
	}
	gameStart := gameStartBody(t, "")
	toGame := note(Navigate{To: PageGame, Arg: "g_1"})

	t.Run("confirmed", func(t *testing.T) {
		c, _, _, l, log := open(t)
		l.on = func(sc *mock.ServerConn, typ, id string) { reply(sc, id, `"type":"match-cancelled"`) }
		c.CancelMatch()
		c.CancelMatch() // a second tap sends nothing
		c.Sync()
		want(t, log, cancelling, 0, idle, 1)
	})

	t.Run("game-start before the answer", func(t *testing.T) {
		c, rec, _, l, log := open(t)
		l.on = func(sc *mock.ServerConn, typ, id string) {
			sc.Push([]byte("{" + gameStart + "}"))
			replyError(sc, id, "already-in-game")
		}
		c.CancelMatch()
		c.Sync()
		want(t, log, cancelling, 0, idle, 0)
		if !slices.Contains(notes(rec), toGame) {
			t.Errorf("notes %q", notes(rec))
		}
	})

	t.Run("game-start before an answer that says cancelled", func(t *testing.T) {
		// Not what the server does (ws.md 3.2), but the game still wins here.
		c, _, _, l, log := open(t)
		l.on = func(sc *mock.ServerConn, typ, id string) {
			sc.Push([]byte("{" + gameStart + "}"))
			reply(sc, id, `"type":"match-cancelled"`)
		}
		c.CancelMatch()
		c.Sync()
		want(t, log, cancelling, 0, idle, 0)
	})

	t.Run("already-in-game before game-start", func(t *testing.T) {
		c, rec, e, l, log := open(t)
		l.on = func(sc *mock.ServerConn, typ, id string) { replyError(sc, id, "already-in-game") }
		c.CancelMatch()
		c.Sync()
		pushBody(c, e.server.Last(), gameStart)
		want(t, log, cancelling, 0, queued, 0, idle, 0)
		if !slices.Contains(notes(rec), toGame) {
			t.Errorf("notes %q", notes(rec))
		}
	})

	t.Run("the connection lost, the cancel owed", func(t *testing.T) {
		c, _, e, l, log := open(t)
		var sent []string
		l.on = func(sc *mock.ServerConn, typ, id string) { sent = append(sent, typ) } // no answer
		c.CancelMatch()
		c.Sync()
		e.server.Last().Drop()
		c.Sync()
		want(t, log, cancelling, 0, idle, 0)

		// The handshake finds the account still queued: the cancel is sent
		// again and answered, and still nothing says the user's cancel worked.
		l.resume = "queue"
		l.on = func(sc *mock.ServerConn, typ, id string) {
			sent = append(sent, typ)
			reply(sc, id, `"type":"match-cancelled"`)
		}
		step(c, e.clock, 2*time.Second)
		pushBody(c, e.server.Last(), queuedBody)
		if !slices.Equal(sent, []string{"cancel-match", "cancel-match"}) {
			t.Errorf("sent %v", sent)
		}
		want(t, log, cancelling, 0, idle, 0)

		// The next wait and its cancel are counted as usual.
		l.resume = "none"
		l.on = func(sc *mock.ServerConn, typ, id string) {
			if typ == "match" {
				reply(sc, id, queuedBody)
			} else {
				reply(sc, id, `"type":"match-cancelled"`)
			}
		}
		log.got = nil
		c.StartMatch("xiangqi", "rated")
		c.Sync()
		c.CancelMatch()
		c.Sync()
		want(t, log, match.Starting, 0, queued, 0, cancelling, 0, idle, 1)
	})

	t.Run("the connection lost, a game found meanwhile", func(t *testing.T) {
		c, rec, e, l, log := open(t)
		l.on = func(sc *mock.ServerConn, typ, id string) {}
		c.CancelMatch()
		c.Sync()
		e.server.Last().Drop()
		c.Sync()
		l.resume = "none"
		step(c, e.clock, 2*time.Second)
		pushBody(c, e.server.Last(), gameStart)
		want(t, log, cancelling, 0, idle, 0)
		if !slices.Contains(notes(rec), toGame) {
			t.Errorf("notes %q", notes(rec))
		}
	})

	t.Run("refused", func(t *testing.T) {
		for _, code := range []string{"internal", "not-queued"} {
			c, rec, _, l, log := open(t)
			l.on = func(sc *mock.ServerConn, typ, id string) { replyError(sc, id, code) }
			c.CancelMatch()
			c.Sync()
			after := any(queued)
			if code == "not-queued" {
				after = idle
			}
			want(t, log, cancelling, 0, after, 0)
			if !slices.Contains(notes(rec), note(Toast{code})) {
				t.Errorf("%s: notes %q", code, notes(rec))
			}
		}
	})

	t.Run("signed out while cancelling", func(t *testing.T) {
		c, _, e, l, log := open(t)
		var held func()
		l.on = func(sc *mock.ServerConn, typ, id string) {
			held = func() { reply(sc, id, `"type":"match-cancelled"`) }
		}
		c.CancelMatch()
		c.Sync()
		e.http.set("POST /v1/auth/logout", map[string]any{})
		c.Logout()
		c.Sync()
		held() // the answer comes to a session that is over
		c.Sync()
		want(t, log, cancelling, 0, idle, 0)
	})
}
