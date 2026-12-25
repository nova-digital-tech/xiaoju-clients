package core

import (
	"strconv"

	"github.com/nova-digital-tech/xiaoju-clients/core/conn"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
)

// connect starts the connection module with the session token. Call it on
// the queue; signing in does.
func (c *Core) connect(url string, token func() string) {
	if c.conn != nil {
		c.conn.Shutdown()
	}
	c.conn = conn.New(conn.Config{
		URL:    url,
		Clock:  c.clock,
		Socket: c.socket,
		App:    c.p.App,
		Token:  token,
		Post:   c.post,
		Events: conn.Events{Ready: c.connReady, Push: c.connPush, Lost: c.connLost, Stopped: c.connStopped},
	})
	c.setDown(false)
	c.conn.Start()
}

// Link is how the connection to the server stands for the pages.
type Link struct {
	// Down: signed in, and the server cannot be reached; the core keeps trying.
	// What needs the server waits, the rest goes on (product doc §4.5).
	Down bool
}

func (l Link) Clone() Link { return l }

func (c *Core) setDown(down bool) {
	if c.down != down {
		c.down = down
		publish(c, Link{down})
	}
}

func (c *Core) connLost() {
	c.setDown(true)
	c.online.Offline()
}

// connStopped tells the UI why the connection gave up (ws.md 2.1, 2.3): log
// in again for 4003, otherwise a toast with the close code (codes.md §4) or
// the status code.
func (c *Core) connStopped(s conn.Stop) {
	c.setDown(false) // not a matter of waiting: a request says why
	// A stopped connection never comes back, so a game in progress cannot go on
	// here: drop it and go home, as when the server no longer has it. Nor can a wait
	// for an opponent or a room: neither could be left any more.
	playing := c.onlineLast.Active && !c.onlineLast.Over
	seated := c.room.Code() != ""
	c.online.Close()
	c.match.Reset()
	c.room.Reset()
	if playing && s.CloseCode != protocol.CloseUnauthorized {
		c.notify(Navigate{To: PageHome})
	} else if seated && s.CloseCode != protocol.CloseUnauthorized {
		c.notify(Navigate{To: PageFriend})
	}
	switch s.CloseCode {
	case protocol.CloseUnauthorized:
		c.sessionInvalid()
	case 0:
		c.notify(Toast{s.Code})
	default:
		c.notify(Toast{strconv.Itoa(s.CloseCode)})
	}
}
