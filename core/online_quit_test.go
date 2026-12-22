package core

import (
	"slices"
	"testing"
	"time"

	"github.com/nova-digital-tech/xiaoju-clients/core/online"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/core/record"
	"github.com/nova-digital-tech/xiaoju-clients/core/room"
	"github.com/nova-digital-tech/xiaoju-clients/platform/mock"
	"github.com/nova-digital-tech/xiaoju-core/rules"
)

// quitCore is a core in a game of mode, the user (a_1) red; in a friend game
// also in its room, as its host or its guest.
func quitCore(t *testing.T, mode string, host bool) (*Core, *gameServer, *mock.Server, *recorder) {
	pg := serverGame(t, "red", "h2e2")
	pg.Mode = mode
	c, gs, server, rec := onlineCore(t, pg)
	c.post(func() {
		c.me = "a_1"
		c.records.Load("u_1", false)
		if mode != "friend" {
			return
		}
		me, other := protocol.Player{ID: "a_1"}, protocol.Player{ID: "a_2"}
		r := protocol.Room{Code: "1234567", Phase: protocol.PhasePlaying, Host: protocol.RoomHost{Player: other}, Guest: &protocol.RoomGuest{Player: me}}
		if host {
			r.Host.Player, r.Guest.Player = me, other
		}
		c.room.Pushed(r)
	})
	c.Sync()
	return c, gs, server, rec
}

// endOf is the end of quitCore's game, answering re.
func endOf(t *testing.T, re, winner, reason string) protocol.GameEnd {
	pg := serverGame(t, "red", "h2e2")
	st := protocol.Status{Over: true, Winner: &winner, Reason: &reason}
	return protocol.GameEnd{Head: protocol.Head{Type: protocol.TypeGameEnd, Re: re}, GameID: "g_1", Seq: 1, Winner: &winner, Reason: reason,
		Digest: online.Digest("g_1", 1, pg.Fen, st)}
}

// The user's own quit loses the game once, records it once, and goes where the
// mode says without a result; a host keeps the room, a guest has left it.
func TestOnlineQuitGoesBack(t *testing.T) {
	for _, tc := range []struct {
		mode string
		host bool
		to   Navigate
		room string
	}{
		{"rated", false, Navigate{To: PageMode, Arg: "xiangqi/rated"}, ""},
		{"free", false, Navigate{To: PageMode, Arg: "xiangqi/free"}, ""},
		{"friend", true, Navigate{To: PageRoom, Arg: "1234567"}, "1234567"},
		{"friend", false, Navigate{To: PageFriend}, ""},
	} {
		c, gs, server, rec := quitCore(t, tc.mode, tc.host)
		var id string
		gs.on = func(_ *mock.ServerConn, _, re string) { id = re }
		c.OnlineLeave()
		c.OnlineLeave() // pressed again
		c.OnlineResign()
		c.Sync()
		if s := onlineSnap(c); !s.Active || !s.Quitting || s.Over {
			t.Fatalf("%+v: before the answer: %+v", tc, s)
		}
		sc := server.Last()
		push(sc, endOf(t, id, "black", "quit"))
		push(sc, endOf(t, "", "black", "quit"))
		c.Sync()
		if got := sentTypes(sc); !slices.Equal(got, []string{"quit"}) {
			t.Errorf("%+v: sent %v", tc, got)
		}
		if s := onlineSnap(c); s.Active {
			t.Errorf("%+v: the game is still open", tc)
		}
		if n := snapOf[record.Snapshot](c).Total; n != 1 {
			t.Errorf("%+v: %d records", tc, n)
		}
		if n := count(rec, tc.to); n != 1 {
			t.Errorf("%+v: notes %q", tc, notes(rec))
		}
		code := ""
		if r := snapOf[room.Snapshot](c).Room; r != nil {
			code = r.Code
		}
		if code != tc.room {
			t.Errorf("%+v: room %q", tc, code)
		}
	}
}

// Whatever else happens to a quit, the game shows as it really stands.
func TestOnlineQuitOtherwise(t *testing.T) {
	quit := func(t *testing.T) (*Core, *gameServer, *mock.Server, *recorder, *string) {
		c, gs, server, rec := quitCore(t, "rated", false)
		id := new(string)
		gs.on = func(_ *mock.ServerConn, typ, re string) {
			if typ == "quit" {
				*id = re
			}
		}
		c.OnlineLeave()
		c.Sync()
		return c, gs, server, rec, id
	}
	result := func(t *testing.T, c *Core, winner rules.Color, reason string) {
		t.Helper()
		s := onlineSnap(c)
		if !s.Active || !s.Over || s.Quitting || s.Result.Winner != winner || s.Result.Reason != reason || snapOf[record.Snapshot](c).Total != 1 {
			t.Fatalf("active=%v over=%v quitting=%v result=%+v", s.Active, s.Over, s.Quitting, s.Result)
		}
	}
	t.Run("the opponent ended it first", func(t *testing.T) {
		c, _, server, rec, id := quit(t)
		push(server.Last(), endOf(t, "", "red", "resign"))
		refuse(server.Last(), *id, "not-in-game")
		c.Sync()
		result(t, c, rules.Red, "resign")
		if n := count(rec, Toast{"not-in-game"}); n != 0 {
			t.Error("a refusal that came too late is shown")
		}
	})
	t.Run("both quit", func(t *testing.T) {
		c, _, server, _, _ := quit(t)
		push(server.Last(), endOf(t, "", "red", "quit"))
		c.Sync()
		result(t, c, rules.Red, "quit")
	})
	t.Run("refused", func(t *testing.T) {
		c, _, server, rec, id := quit(t)
		refuse(server.Last(), *id, protocol.CodeUnavailable)
		c.Sync()
		if s := onlineSnap(c); !s.Active || s.Over || s.Quitting || count(rec, Toast{protocol.CodeUnavailable}) != 1 {
			t.Fatalf("over=%v quitting=%v notes=%q", s.Over, s.Quitting, notes(rec))
		}
		c.OnlineLeave() // may be asked again
		c.Sync()
		push(server.Last(), endOf(t, *id, "black", "quit"))
		c.Sync()
		if onlineSnap(c).Active {
			t.Fatal("the second quit did not close the game")
		}
	})
	t.Run("no answer, then a late one", func(t *testing.T) {
		c, gs, server, _, id := quit(t)
		gs.clock.Advance(11 * time.Second)
		c.Sync()
		if s := onlineSnap(c); s.Quitting || s.Over {
			t.Fatalf("over=%v quitting=%v", s.Over, s.Quitting)
		}
		push(server.Last(), endOf(t, *id, "black", "quit"))
		c.Sync()
		result(t, c, rules.Black, "quit")
	})
	t.Run("the connection is lost", func(t *testing.T) {
		c, gs, server, _, _ := quit(t)
		server.Last().Drop()
		c.Sync()
		if s := onlineSnap(c); s.Quitting || !s.Reconnecting {
			t.Fatalf("quitting=%v reconnecting=%v", s.Quitting, s.Reconnecting)
		}
		// The quit had arrived: the reconnect brings the finished game.
		end := endOf(t, "", "black", "quit")
		held := serverGame(t, "red", "h2e2")
		held.Mode, held.Status, held.Digest = "rated", protocol.Status{Over: true, Winner: end.Winner, Reason: &end.Reason}, end.Digest
		gs.resume, gs.game = "game", held
		gs.clock.Advance(2 * time.Second)
		c.Sync()
		push(server.Last(), end)
		c.Sync()
		result(t, c, rules.Black, "quit")
	})
}

// A guest whose quit is known only after a reconnect sees the result, but is
// no longer in the room: leaving must not ask the server for it again.
func TestOnlineQuitGuestRoomAfterReconnect(t *testing.T) {
	c, _, server, _ := quitCore(t, "friend", false)
	push(server.Last(), endOf(t, "", "black", "quit"))
	c.Sync()
	if s := onlineSnap(c); !s.Over || snapOf[room.Snapshot](c).Room != nil {
		t.Fatalf("over=%v room=%+v", s.Over, snapOf[room.Snapshot](c).Room)
	}
}
