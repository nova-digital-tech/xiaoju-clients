package core

import (
	"encoding/json"
	"time"

	"github.com/nova-digital-tech/xiaoju-clients/core/account"
	"github.com/nova-digital-tech/xiaoju-clients/core/conn"
	"github.com/nova-digital-tech/xiaoju-clients/core/match"
	"github.com/nova-digital-tech/xiaoju-clients/core/mode"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/core/room"
)

// The ways into an online game: mode information, matching and friend rooms.
// Each call publishes a new snapshot of its module (mode.Snapshot,
// match.Snapshot, room.Snapshot); a failure raises a Toast with its status code.

// LoadModes reads the rules of the modes again; signing in reads them once.
func (c *Core) LoadModes() { c.post(c.mode.Load) }

// StartMatch joins the queue of game (xiangqi, jieqi) and mode (rated, free).
func (c *Core) StartMatch(game, mode string) { c.post(func() { c.match.Start(game, mode) }) }

// CancelMatch leaves the queue. When an opponent was found first, the game
// starts all the same and the online game module opens it.
func (c *Core) CancelMatch() { c.post(c.match.Cancel) }

// CreateRoom and JoinRoom end with Navigate{PageRoom} carrying the room number.
func (c *Core) CreateRoom(s protocol.RoomSettings) {
	s.Handicap = append([]string{}, s.Handicap...) // the caller keeps its slice; never null on the wire
	c.post(func() { c.room.Create(s) })
}
func (c *Core) JoinRoom(code string) { c.post(func() { c.room.Join(code) }) }

// SetReady sets or clears the guest's ready mark.
func (c *Core) SetReady(ready bool) { c.post(func() { c.room.Ready(ready) }) }

// UpdateRoom changes the room's settings; the host's.
func (c *Core) UpdateRoom(s protocol.RoomSettings) {
	s.Handicap = append([]string{}, s.Handicap...)
	c.post(func() { c.room.Update(s) })
}

// StartRoom starts the room's game; the host's. The online game module opens it.
func (c *Core) StartRoom() { c.post(c.room.Start) }

// LeaveRoom (the guest's) and CloseRoom (the host's, dissolving the room)
// end with Navigate{PageFriend}; so does the host dissolving the room, which
// the guest is then told by Toast{"room-closed"}.
func (c *Core) LeaveRoom() { c.post(c.room.Leave) }
func (c *Core) CloseRoom() { c.post(c.room.Close) }

// PlayAgain goes back to the room after a friend game, to get ready again
// (ws.md 4.2: there is no message for it). A room dissolved meanwhile is
// reported as room-not-found.
func (c *Core) PlayAgain() {
	c.post(func() {
		if code := c.room.Code(); code != "" {
			c.notify(Navigate{To: PageRoom, Arg: code})
		} else {
			c.notify(Toast{protocol.CodeRoomNotFound})
		}
	})
}

func (c *Core) newLobby() {
	toast := func(code string) { c.notify(Toast{code}) }
	c.mode = mode.New(mode.Config{
		Do:      c.request,
		Publish: func(s mode.Snapshot) { publish(c, s) },
		Toast:   toast,
	})
	c.match = match.New(match.Config{
		Request: c.wsRequest,
		Local:   c.localTime,
		Publish: func(s match.Snapshot) { publish(c, s) },
		Toast:   toast,
	})
	c.room = room.New(room.Config{
		Request: c.wsRequest,
		Me: func() string {
			if c.wifi != nil {
				return c.wifi.me
			}
			return c.me
		},
		Publish: func(s room.Snapshot) {
			publish(c, s)
			c.announce()
		},
		Events: room.Events{
			Entered: func(code string) { c.notify(Navigate{To: PageRoom, Arg: code}) },
			Left: func() {
				c.endWifi("")
				c.notify(Navigate{To: PageFriend})
			},
			// The game-start answering start-room comes as a reply, not a push.
			Started: func(data []byte) {
				c.gameStarted(data)
				c.online.Handle(data)
				c.chat.Handle(data)
			},
			Toast: toast,
		},
	})
}

// accountChanged hands the account's ratings to the mode information module.
func (c *Core) accountChanged(s account.Snapshot) {
	c.me = ""
	if s.Me == nil {
		c.mode.SetRatings(nil)
		return
	}
	c.me = s.Me.ID
	c.mode.SetRatings(&s.Me.Ratings)
}

// wsRequest is the request every module makes on the long connection.
func (c *Core) wsRequest(m conn.Request, done conn.Done) {
	if c.conn == nil {
		done(nil, conn.ErrNotConnected)
		return
	}
	c.conn.Request(m, done)
}

// localTime turns a time of the server into this device's clock.
func (c *Core) localTime(serverMs int64) time.Time {
	t := time.UnixMilli(serverMs)
	if c.conn != nil {
		t = t.Add(c.clock.Now().Sub(c.conn.ServerNow()))
	}
	return t
}

// lobbyResumed follows each handshake. Where the server no longer has the
// account in a queue or a room, the modules forget theirs; where it has, it
// pushes the state next (ws.md 2.1). A game in a room keeps the room.
func (c *Core) lobbyResumed(ok protocol.HelloOK) {
	c.resumeRoom = ok.Resume == protocol.ResumeRoom
	if ok.Resume != protocol.ResumeQueue {
		c.match.Reset()
	}
	if ok.Resume == protocol.ResumeGame {
		c.room.Stay()
	}
	if ok.Resume != protocol.ResumeRoom && ok.Resume != protocol.ResumeGame && c.room.Clear() {
		c.notify(Navigate{To: PageFriend})
	}
}

// lobbyPush handles the pushed messages of matching and friend rooms.
func (c *Core) lobbyPush(typ string, data []byte) {
	switch typ {
	case protocol.TypeQueued:
		var q protocol.Queued
		if json.Unmarshal(data, &q) == nil && c.match.Resumed(q) {
			c.notify(Navigate{To: PageMode, Arg: q.Game + "/" + q.Mode})
		}
	case protocol.TypeRoom:
		var m protocol.RoomMsg
		if json.Unmarshal(data, &m) != nil {
			return
		}
		// Only the room a handshake found sends the UI there. A room pushed
		// at any other time, such as the one after a game the app was
		// restarted in, changes the snapshot and leaves the page alone.
		resumed := c.resumeRoom
		c.resumeRoom = false
		if c.room.Pushed(m.Room) && resumed {
			c.notify(Navigate{To: PageRoom, Arg: m.Room.Code})
		}
	case protocol.TypeRoomClosed:
		// Only the guest is told by a push: the host dissolved the room.
		if c.room.Clear() {
			c.endWifi("")
			c.notify(Navigate{To: PageFriend})
			c.notify(Toast{protocol.TypeRoomClosed})
		}
	case protocol.TypeGameStart:
		c.gameStarted(data)
	}
}

// gameStarted handles game-start, pushed or answering start-room: the wait
// for a match ends and the room is playing. The online game module opens the
// game and sends the UI there.
func (c *Core) gameStarted(data []byte) {
	var m protocol.GameMsg
	if json.Unmarshal(data, &m) != nil {
		return
	}
	c.match.Matched()
	if m.Game.RoomCode != nil {
		c.room.Playing(*m.Game.RoomCode)
	}
}
