package room

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/nova-digital-tech/xiaoju-clients/core/conn"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
)

type env struct {
	r      *Room
	snaps  []Snapshot
	events []string
	done   []conn.Done
}

func newEnv() *env {
	e := &env{}
	ev := func(s string) { e.events = append(e.events, s) }
	e.r = New(Config{
		Request: func(_ conn.Request, done conn.Done) { e.done = append(e.done, done) },
		Me:      func() string { return "u_1" },
		Publish: func(s Snapshot) { e.snaps = append(e.snaps, s.Clone()) },
		Events: Events{
			Entered: func(code string) { ev("entered " + code) },
			Left:    func() { ev("left") },
			Started: func(d []byte) { ev("started " + string(d)) },
			Toast:   func(code string) { ev("toast " + code) },
		},
	})
	return e
}

func (e *env) last() Snapshot { return e.snaps[len(e.snaps)-1] }

const hosted = `{"type":"room","re":"c1","room":{"code":"4827105","phase":"waiting",
	"settings":{"game":"xiangqi","hostSide":"red","baseMs":1,"moveLimitMs":0,"handicap":["b0"]},
	"host":{"player":{"id":"u_1","name":"h","avatar":"m","level":7},"online":true},"guest":null}}`

func TestRequestsOneAtATime(t *testing.T) {
	e := newEnv()
	e.r.Create(protocol.RoomSettings{Game: "xiangqi"})
	e.r.Join("1234567") // ignored: busy
	if len(e.done) != 1 || !e.last().Busy {
		t.Fatalf("requests %d, snapshot %+v", len(e.done), e.last())
	}
	e.done[0]([]byte(hosted), nil)
	if s := e.last(); s.Busy || !s.Host || s.Room.Code != "4827105" || e.r.Code() != "4827105" {
		t.Errorf("after create: %+v", s)
	}

	e.r.Start()
	e.done[1]([]byte(`{"type":"game-start","re":"c2","game":{"gameId":"g"}}`), nil)
	e.r.Playing("0000000") // another room's game: not ours
	e.r.Playing("4827105")
	if s := e.last(); s.Busy || s.Room.Phase != protocol.PhasePlaying {
		t.Errorf("after start: %+v", s)
	}

	e.r.Close()
	e.done[2](nil, &protocol.Error{Code: "room-playing"})
	if s := e.last(); s.Busy || s.Room == nil {
		t.Errorf("after a refused close: %+v", s)
	}
	want := []string{"entered 4827105", `started {"type":"game-start","re":"c2","game":{"gameId":"g"}}`, "toast room-playing"}
	if !reflect.DeepEqual(e.events, want) {
		t.Errorf("events %q", e.events)
	}
}

// The snapshot shares nothing with the module: a listener changing it
// changes nothing here.
func TestSnapshotIsACopy(t *testing.T) {
	e := newEnv()
	e.r.Create(protocol.RoomSettings{})
	e.done[0]([]byte(hosted), nil)
	s := e.last()
	s.Room.Settings.Handicap[0] = "x"
	*s.Room.Host.Player.Level = 1
	s.Room.Code = "x"
	if r := e.r.room; r.Settings.Handicap[0] != "b0" || *r.Host.Player.Level != 7 || r.Code != "4827105" {
		t.Errorf("module's room changed: %+v", r)
	}
}

// An answer that arrives after the session ended changes nothing.
func TestLateAnswerDropped(t *testing.T) {
	e := newEnv()
	e.r.Join("4827105")
	e.r.Reset()
	e.done[0]([]byte(hosted), nil)
	if s := e.last(); s.Room != nil || s.Busy || len(e.events) != 0 {
		t.Errorf("snapshot %+v events %q", s, e.events)
	}
	if e.r.Clear() {
		t.Error("Clear found a room")
	}
}

// Leaving without an answer takes the user out at once. The server is told once a room
// message shows the account still in it, and that message does not bring the room back.
func TestLeaveOffline(t *testing.T) {
	still := protocol.Room{Code: "4827105", Phase: protocol.PhaseWaiting}
	lost := errors.New("connection lost")
	left := func() *env {
		e := newEnv()
		e.r.Pushed(still)
		e.r.Leave()
		e.done[0](nil, lost)
		if s := e.last(); s.Room != nil || s.Busy || !reflect.DeepEqual(e.events, []string{"left"}) {
			t.Fatalf("after leaving: %+v, events %q", s, e.events)
		}
		return e
	}
	e := left()
	if e.r.Pushed(still) || e.r.Pushed(still) || len(e.done) != 2 || e.r.Code() != "" { // the second finds it sent
		t.Fatalf("requests %d, room %q", len(e.done), e.r.Code())
	}
	e.done[1](nil, lost)
	if e.r.Pushed(still); len(e.done) != 3 {
		t.Fatalf("not sent again: %d", len(e.done))
	}
	e.done[2]([]byte(`{"type":"room-left"}`), nil)
	if !e.r.Pushed(still) || len(e.done) != 3 {
		t.Error("the room joined again is left")
	}

	e = left()
	e.r.Stay() // its game has started
	if !e.r.Pushed(still) || len(e.done) != 1 {
		t.Error("left after its game")
	}
}

// Saving the settings as they are asks the server nothing, so the guest stays
// ready; the pieces given are the same set in any order.
func TestUpdateThatChangesNothing(t *testing.T) {
	e := newEnv()
	e.r.Create(protocol.RoomSettings{Game: "xiangqi"})
	e.done[0]([]byte(strings.Replace(hosted, `["b0"]`, `["b0","h0"]`, 1)), nil)
	same := protocol.RoomSettings{Game: "xiangqi", HostSide: "red", BaseMs: 1, Handicap: []string{"h0", "b0"}}
	e.r.Update(same)
	if len(e.done) != 1 || e.last().Busy {
		t.Fatalf("requests %d, snapshot %+v", len(e.done), e.last())
	}
	for _, change := range []func(*protocol.RoomSettings){
		func(s *protocol.RoomSettings) { s.Game = "jieqi" },
		func(s *protocol.RoomSettings) { s.HostSide = "black" },
		func(s *protocol.RoomSettings) { s.BaseMs = 2 },
		func(s *protocol.RoomSettings) { s.MoveLimitMs = 30000 },
		func(s *protocol.RoomSettings) { s.Handicap = []string{"b0"} },
	} {
		s := same
		change(&s)
		n := len(e.done)
		e.r.Update(s)
		if len(e.done) != n+1 {
			t.Fatalf("%+v was not sent", s)
		}
		e.done[n]([]byte(strings.Replace(hosted, `["b0"]`, `["b0","h0"]`, 1)), nil)
	}
}

// The guest is told when the host changed the settings, and only then: not
// when it sat down, got ready, or the same room came again.
func TestGuestToldOfNewSettings(t *testing.T) {
	room := func(base int64, ready bool) protocol.Room {
		return protocol.Room{Code: "4827105", Phase: protocol.PhaseWaiting,
			Settings: protocol.RoomSettings{Game: "xiangqi", HostSide: "red", BaseMs: base, Handicap: []string{}},
			Host:     protocol.RoomHost{Player: protocol.Player{ID: "u_2"}},
			Guest:    &protocol.RoomGuest{Player: protocol.Player{ID: "u_1"}, Ready: ready}}
	}
	e := newEnv()
	e.r.Pushed(room(1, false))
	e.r.Pushed(room(1, true))
	e.r.Pushed(room(1, true))
	if len(e.events) != 0 {
		t.Fatalf("events %q", e.events)
	}
	e.r.Pushed(room(2, false))
	if !reflect.DeepEqual(e.events, []string{"toast " + CodeUpdated}) || e.last().Room.Settings.BaseMs != 2 {
		t.Fatalf("events %q, room %+v", e.events, e.last().Room)
	}
	// The host is not told of its own change.
	h := newEnv()
	mine := room(1, true)
	mine.Host.Player.ID, mine.Guest.Player.ID = "u_1", "u_2"
	h.r.Pushed(mine)
	mine.Settings.BaseMs = 2
	h.r.Pushed(mine)
	if len(h.events) != 0 {
		t.Errorf("the host's events %q", h.events)
	}
}
