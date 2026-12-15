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
		Events: conn.Events{Ready: c.connReady, Push: c.connPush, Lost: c.online.Offline, Stopped: c.connStopped},
	})
	c.conn.Start()
}

// connStopped tells the UI why the connection gave up (ws.md 2.1, 2.3): log
// in again for 4003, otherwise a toast with the close code (codes.md §4) or
// the status code.
func (c *Core) connStopped(s conn.Stop) {
	c.online.Offline()
	switch s.CloseCode {
	case protocol.CloseUnauthorized:
		c.sessionInvalid()
	case 0:
		c.notify(Toast{s.Code})
	default:
		c.notify(Toast{strconv.Itoa(s.CloseCode)})
	}
}
