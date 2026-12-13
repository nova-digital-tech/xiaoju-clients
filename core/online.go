package core

import (
	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/core/conn"
	"github.com/nova-digital-tech/xiaoju-clients/core/online"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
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
		Request: func(m conn.Request, done conn.Done) {
			if c.conn == nil {
				done(nil, conn.ErrNotConnected)
				return
			}
			c.conn.Request(m, done)
		},
		Local: func(serverMs int64) int64 {
			return serverMs - c.conn.ServerNow().Sub(c.clock.Now()).Milliseconds()
		},
		Publish: func(s online.Snapshot) { publish(c, s) },
		Events: func(ev []board.Event) {
			for _, e := range ev {
				c.notify(BoardEvent{e})
			}
		},
		Toast:  func(code string) { c.notify(Toast{code}) },
		Opened: func(id string) { c.notify(Navigate{To: PageGame, Arg: id}) },
		Gone:   func() { c.notify(Navigate{To: PageHome}) },
	})
}

// connReady follows each handshake (ws.md 2.1).
func (c *Core) connReady(ok protocol.HelloOK) { c.online.Resumed(ok.Resume) }

// connPush hands a pushed message to the modules; each ignores what is not its own.
func (c *Core) connPush(_ string, data []byte) { c.online.Handle(data) }
