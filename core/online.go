package core

import (
	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/core/online"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/core/record"
	"github.com/nova-digital-tech/xiaoju-core/rules"
)

// The UI's calls into the online game. Each change publishes a new
// online.Snapshot; board events arrive as BoardEvent notifications and
// refusals as Toast notifications with the status code.

// OnlineTap handles a tap on a square of the online game's board.
func (c *Core) OnlineTap(s rules.Square) { c.post(func() { c.online.Tap(s) }) }

// OnlineFlip turns the online game's board round.
func (c *Core) OnlineFlip() { c.post(c.online.Flip) }

// OnlineAsk asks the opponent for a draw (online.AskDraw) or to take a move
// back (online.AskTakeback).
func (c *Core) OnlineAsk(kind string) { c.post(func() { c.online.Ask(kind) }) }

// OnlineWithdrawAsk withdraws the user's request.
func (c *Core) OnlineWithdrawAsk() { c.post(c.online.WithdrawAsk) }

// OnlineAnswer accepts or declines the opponent's request.
func (c *Core) OnlineAnswer(accept bool) { c.post(func() { c.online.Answer(accept) }) }

// OnlineResign resigns the online game.
func (c *Core) OnlineResign() { c.post(c.online.Resign) }

// OnlineLeave quits a game in progress, which counts as a loss, or closes a
// finished one.
func (c *Core) OnlineLeave() { c.post(c.online.Leave) }

func (c *Core) newOnline() *online.Online {
	return online.New(online.Deps{
		Request: c.wsRequest,
		Local: func(serverMs int64) int64 {
			return serverMs - c.conn.ServerNow().Sub(c.clock.Now()).Milliseconds()
		},
		Publish: func(s online.Snapshot) {
			publish(c, s)
			// The game changed the rank, score and records the pages show: read them again.
			if s.Over && !c.onlineLast.Over {
				c.account.Refresh()
			}
			c.onlineLast = s
			if !s.Active {
				c.chat.Close() // the chat lasts as long as its game is shown
			}
			if s.Final {
				c.recordOnline(s)
			}
		},
		Events: func(ev []board.Event) {
			for _, e := range ev {
				c.notify(BoardEvent{e})
			}
		},
		Toast:       func(code string) { c.notify(Toast{code}) },
		Opened:      func(id string) { c.notify(Navigate{To: PageGame, Arg: id}) },
		Gone:        func() { c.notify(Navigate{To: PageHome}) },
		CheckFailed: func(id string) { c.notify(DealCheckFailed{id}) },
	})
}

// recordOnline writes the finished online game to the local records, once:
// Add knows the game by its id, also when the game is shown again after a
// reconnect or a restart. It waits for a Final snapshot, whose moves are the
// whole game. A jieqi game is not kept: Add refuses its start.
func (c *Core) recordOnline(s online.Snapshot) {
	g := record.Game{Side: s.You.String(), GameID: s.GameID, RecordInput: c.onlineInput(s),
		Guests: protocol.BySide[bool]{Red: s.Players[rules.Red].Guest, Black: s.Players[rules.Black].Guest}}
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
			c.records.Save(in)
		}
	})
}

// connReady follows each handshake (ws.md 2.1).
func (c *Core) connReady(ok protocol.HelloOK) {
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
