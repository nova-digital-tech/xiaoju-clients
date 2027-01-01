// Package room is the friend room module: create, join, seats, ready, change
// settings, start, leave and dissolve (spec/ws.md §4). The server answers
// every change with the whole room, which the snapshot carries as it is.
//
// All methods and callbacks run on the core's queue.
package room

import (
	"encoding/json"

	"github.com/nova-digital-tech/xiaoju-clients/core/conn"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
)

// Snapshot is what the friend room module publishes.
type Snapshot struct {
	// Room is the room the account sits in; nil when in none.
	Room *protocol.Room
	// Host says this account is the room's host.
	Host bool
	// Busy is true while a request is under way; other calls are ignored
	// meanwhile.
	Busy bool
}

func (s Snapshot) Clone() Snapshot {
	if s.Room != nil {
		r := s.Room.Clone()
		s.Room = &r
	}
	return s
}

// CodeUpdated is the Toast a guest gets when the host changed the settings;
// it is the client's own, no status code of the server's.
const CodeUpdated = "room-updated"

// Events are the module's callbacks to the core.
type Events struct {
	// Entered follows a room created or joined.
	Entered func(code string)
	// Left follows leaving the room, or the room being dissolved by either side.
	Left func()
	// Started receives the game-start that answers start-room.
	Started func(gameStart []byte)
	// Toast reports a failure by its status code.
	Toast func(code string)
}

type Config struct {
	// Request sends a message on the long connection (conn.Conn.Request).
	Request func(conn.Request, conn.Done)
	// Me is the id of the account signed in.
	Me      func() string
	Publish func(Snapshot)
	Events  Events
}

// Room is the friend room module.
type Room struct {
	cfg  Config
	room *protocol.Room
	busy bool
	// gen changes when the session ends, so the reply of a request made
	// before is dropped.
	gen int
	// owed is a leave or close that got no answer: the user is out of the
	// room, and the server is told when it next shows the account in it.
	owed *owed
}

type owed struct {
	typ, code string
	sent      bool // and not answered yet
}

func New(cfg Config) *Room { return &Room{cfg: cfg} }

// Code is the number of the room the account sits in; empty when in none.
func (r *Room) Code() string {
	if r.room == nil {
		return ""
	}
	return r.room.Code
}

// Host is whether the account hosts the room.
func (r *Room) Host() bool { return r.room != nil && r.room.Host.Player.ID == r.cfg.Me() }

// Create opens a room with the settings and seats the account as its host.
func (r *Room) Create(s protocol.RoomSettings) {
	r.send(&protocol.CreateRoom{Head: protocol.Head{Type: protocol.TypeCreateRoom}, Settings: s})
}

// Join takes the guest's seat of the room with that 7-digit number.
func (r *Room) Join(code string) {
	r.send(&protocol.JoinRoom{Head: protocol.Head{Type: protocol.TypeJoinRoom}, Code: code})
}

// Ready sets or clears the guest's ready mark.
func (r *Room) Ready(ready bool) {
	r.send(&protocol.Ready{Head: protocol.Head{Type: protocol.TypeReady}, Ready: ready})
}

// Update changes the settings; the host's. The guest must get ready again,
// so settings that change nothing are not sent: saving them as they were
// leaves the guest ready.
func (r *Room) Update(s protocol.RoomSettings) {
	if r.room != nil && r.room.Settings.Same(s) {
		return
	}
	r.send(&protocol.UpdateRoom{Head: protocol.Head{Type: protocol.TypeUpdateRoom}, Settings: s})
}

// Start starts the game; the host's, once the guest is ready.
func (r *Room) Start() { r.send(&protocol.Head{Type: protocol.TypeStartRoom}) }

// Leave gives up the guest's seat. Without a connection Leave and Close take
// the user out at once, and the server is told after the next handshake.
func (r *Room) Leave() { r.send(&protocol.Head{Type: protocol.TypeLeaveRoom}) }

// Close dissolves the room; the host's.
func (r *Room) Close() { r.send(&protocol.Head{Type: protocol.TypeCloseRoom}) }

// Pushed takes a room message the server pushes: a change by the other
// side, the room back to waiting after a game, or the room found by a
// handshake. It reports whether the room is new to this module, as after a
// restart of the app. A room the user has left is left again instead.
func (r *Room) Pushed(room protocol.Room) (entered bool) {
	if r.owed != nil && r.owed.code == room.Code {
		r.settle()
		return false
	}
	entered = r.room == nil
	// The guest is told when the host changed the game: it must get ready again.
	changed := !entered && r.room.Code == room.Code && !r.Host() && !r.room.Settings.Same(room.Settings)
	r.room = &room
	r.publish()
	if changed {
		r.cfg.Events.Toast(CodeUpdated)
	}
	return entered
}

// Playing marks the room as playing once its game has started; the server
// sends the room again only when the game is over (ws.md 8.3).
func (r *Room) Playing(code string) {
	if r.room != nil && r.room.Code == code && r.room.Phase != protocol.PhasePlaying {
		r.room.Phase = protocol.PhasePlaying
		r.publish()
	}
}

// settle tells the server of the leave or close it did not answer.
func (r *Room) settle() {
	o := r.owed
	if o.sent {
		return
	}
	o.sent = true
	r.cfg.Request(&protocol.Head{Type: o.typ}, func(_ []byte, err error) {
		if o.sent = false; r.owed == o && (err == nil || protocol.Answered(err)) {
			r.owed = nil
		}
	})
}

// Stay drops a leave the server was not told of: the room's game has started,
// and the account is in it.
func (r *Room) Stay() { r.owed = nil }

// Clear forgets the room: the host dissolved it, or a handshake found the
// account in none. It reports whether there was one.
func (r *Room) Clear() bool {
	r.owed = nil
	if r.room == nil {
		return false
	}
	r.room = nil
	r.publish()
	return true
}

// Reset forgets everything when the session ends.
func (r *Room) Reset() {
	r.gen++
	r.owed = nil
	if r.room != nil || r.busy {
		r.room, r.busy = nil, false
		r.publish()
	}
}

// send makes one request at a time. Nothing is judged here: who may do what
// is the server's to say, and its status code is shown as a toast.
func (r *Room) send(m conn.Request) {
	if r.busy {
		return
	}
	r.busy = true
	r.publish()
	gen := r.gen
	r.cfg.Request(m, func(data []byte, err error) {
		if gen != r.gen {
			return
		}
		r.busy = false
		var h protocol.Head
		if err == nil {
			err = json.Unmarshal(data, &h)
		}
		var msg protocol.RoomMsg
		if err == nil && h.Type == protocol.TypeRoom {
			err = json.Unmarshal(data, &msg)
		}
		if out, ok := m.(*protocol.Head); ok && err != nil && !protocol.Answered(err) && r.room != nil &&
			(out.Type == protocol.TypeLeaveRoom || out.Type == protocol.TypeCloseRoom) {
			r.owed = &owed{typ: out.Type, code: r.room.Code}
			r.room = nil
			r.publish()
			r.cfg.Events.Left()
			return
		}
		if err != nil {
			r.publish()
			r.cfg.Events.Toast(protocol.CodeOf(err))
			return
		}
		switch h.Type {
		case protocol.TypeRoom:
			entered := r.room == nil
			r.room = &msg.Room
			r.publish()
			if entered {
				r.cfg.Events.Entered(msg.Room.Code)
			}
		case protocol.TypeRoomLeft, protocol.TypeRoomClosed:
			r.room = nil
			r.publish()
			r.cfg.Events.Left()
		case protocol.TypeGameStart:
			r.publish()
			r.cfg.Events.Started(data)
		default:
			r.publish()
		}
	})
}

func (r *Room) publish() {
	s := Snapshot{Room: r.room, Busy: r.busy, Host: r.Host()}
	r.cfg.Publish(s)
}
