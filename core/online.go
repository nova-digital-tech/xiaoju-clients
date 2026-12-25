package core

import (
	"github.com/nova-digital-tech/xiaoju-clients/core/conn"
	"github.com/nova-digital-tech/xiaoju-clients/core/online"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/core/record"
	"github.com/nova-digital-tech/xiaoju-core/rules"
)

// The UI's calls into the online game. Each change publishes a new
// online.Snapshot; refusals arrive as Toast notifications with the status code.

// OnlineTap handles a tap on a square of the online game's board.
func (c *Core) OnlineTap(s rules.Square) { c.post(func() { c.online.Tap(s) }) }

// OnlineAsk asks the opponent for a draw (online.AskDraw) or to take a move
// back (online.AskTakeback).
func (c *Core) OnlineAsk(kind string) { c.post(func() { c.online.Ask(kind) }) }

// OnlineWithdrawAsk withdraws the user's request.
func (c *Core) OnlineWithdrawAsk() { c.post(c.online.WithdrawAsk) }

// OnlineAnswer accepts or declines the opponent's request.
func (c *Core) OnlineAnswer(accept bool) { c.post(func() { c.online.Answer(accept) }) }

// OnlineResign resigns the online game.
func (c *Core) OnlineResign() { c.post(c.online.Resign) }

// OnlineLeave quits a game in progress, which counts as a loss: once the
// server ended it and it is recorded, the core closes it and says where to go
// (quitOnline). It closes a finished one.
//
// In Wi-Fi play nobody loses a game left while the connection is lost.
func (c *Core) OnlineLeave() {
	c.post(func() {
		if c.wifi != nil && c.conn.State() != conn.Ready {
			c.wifiGone("")
		}
		c.online.Leave()
	})
}

func (c *Core) newOnline() *online.Online {
	return online.New(online.Deps{
		Request: c.wsRequest,
		Local: func(serverMs int64) int64 {
			return c.localTime(serverMs).UnixMilli()
		},
		Publish: func(s online.Snapshot) {
			publish(c, s)
			// The game changed the rank, score and records the pages show: read them again.
			if s.Over && !c.onlineLast.Over {
				if c.wifi == nil {
					c.account.Refresh()
				}
				// The server took an invited player who quit out of the room (ws.md 5.5);
				// a host stays in it.
				if s.Mode == "friend" && s.Result.Reason == online.ReasonQuit && !s.Result.Drawn && s.Result.Winner != s.You && !c.room.Host() {
					c.room.Clear()
				}
			}
			c.onlineLast = s
			if !s.Active {
				c.chat.Close() // the chat lasts as long as its game is shown
			}
			if s.Final {
				c.recordOnline(s)
			}
		},
		Toast:  func(code string) { c.notify(Toast{code}) },
		Opened: func(id string) { c.notify(Navigate{To: PageGame, Arg: id}) },
		Gone:   func() { c.notify(Navigate{To: PageHome}) },
		Quit:   c.quitOnline,
	})
}

// quitOnline goes on after the user's own quit: to the page of the game's
// mode, after a friend game to the room, where a host still sits, or for the
// invited player, who left it too, to the friend page.
func (c *Core) quitOnline(s online.Snapshot) {
	switch code := c.room.Code(); {
	case s.Mode != "friend":
		c.notify(Navigate{To: PageMode, Arg: s.Game + "/" + s.Mode})
	case code != "":
		c.notify(Navigate{To: PageRoom, Arg: code})
	default:
		c.endWifi("")
		c.notify(Navigate{To: PageFriend})
	}
}

// recordOnline writes the finished online game to the local records, once:
// Add knows the game by its id, also when the game is shown again after a
// reconnect or a restart. It waits for a Final snapshot, whose moves are the
// whole game. A jieqi game is not kept: Add refuses its start. Nor is a void one.
func (c *Core) recordOnline(s online.Snapshot) {
	if s.Result.Reason == protocol.ReasonVoid {
		return
	}
	g := record.Game{Side: s.You.String(), GameID: s.GameID, RecordInput: c.onlineInput(s)}
	if r := s.Result.Rating; s.Result.Rated && r.Placed && r.PlacedBefore {
		d := r.ScoreAfter - r.ScoreBefore
		g.RatingChange = &d
	}
	_ = c.records.Add(g)
}

// onlineInput describes the finished online game s for the records.
func (c *Core) onlineInput(s online.Snapshot) protocol.RecordInput {
	st := rules.Status{Over: true, Drawn: s.Result.Drawn, Winner: s.Result.Winner, Reason: rules.Reason(s.Result.Reason)}
	players := protocol.BySide[string]{Red: s.Players[rules.Red].Name, Black: s.Players[rules.Black].Name}
	return record.Input(s.Mode, s.StartFEN, s.Moves, st, players, c.p.Clock.Now().UnixMilli())
}

// SaveOnlineGame keeps the finished online game on the server under name,
// from its result dialog (product doc 9.3). Only a xiangqi game that is
// Final can be kept: anything else does nothing.
func (c *Core) SaveOnlineGame(name string) {
	c.post(func() {
		if s := c.onlineLast; s.Final && s.Game == online.GameXiangqi {
			in := c.onlineInput(s)
			in.Name = name
			c.records.Save(in, nil)
		}
	})
}

// connReady follows each handshake (ws.md 2.1).
func (c *Core) connReady(ok protocol.HelloOK) {
	c.setDown(false)
	c.online.Resumed(ok.Resume)
	c.lobbyResumed(ok)
}

// connPush hands a pushed message to the modules; each ignores what is not
// its own. game-start ends the wait for a match and marks the room as
// playing before the game module opens the game and sends the UI there.
func (c *Core) connPush(typ string, data []byte) {
	c.lobbyPush(typ, data)
	c.online.Handle(data)
	c.chat.Handle(data)
}
