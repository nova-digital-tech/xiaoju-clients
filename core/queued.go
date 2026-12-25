package core

import (
	"bytes"
	"time"

	"github.com/nova-digital-tech/xiaoju-clients/platform"
)

// The wrappers below run platform callbacks on the core's queue, so modules
// handle timers, network messages and log-in results in order with UI calls.
// Their methods are called on the queue.

type queuedClock struct {
	c *Core
	platform.Clock
}

type queuedTimer struct {
	t            platform.Timer
	stopped, ran bool // owned by the queue
}

func (q queuedClock) AfterFunc(d time.Duration, f func()) platform.Timer {
	qt := &queuedTimer{}
	qt.t = q.Clock.AfterFunc(d, func() {
		q.c.post(func() {
			if !qt.stopped {
				qt.ran = true
				f()
			}
		})
	})
	return qt
}

// Stop also prevents a call that has fired but is still waiting in the queue.
func (qt *queuedTimer) Stop() bool {
	if qt.stopped || qt.ran {
		return false
	}
	qt.stopped = true
	qt.t.Stop()
	return true
}

type queuedSocket struct {
	c *Core
	s platform.Socket
}

func (q queuedSocket) Open(url string, ev platform.SocketEvents) platform.Conn {
	return q.s.Open(url, platform.SocketEvents{
		Opened: func() { q.c.post(ev.Opened) },
		Message: func(data []byte) {
			data = bytes.Clone(data) // the adapter may reuse its buffer once this returns
			q.c.post(func() { ev.Message(data) })
		},
		Closed: func(code int) { q.c.post(func() { ev.Closed(code) }) },
	})
}

type queuedListener struct {
	c *Core
	l platform.Listener
}

func (q queuedListener) Listen(port int, accept func(platform.Conn) platform.SocketEvents) (platform.Listening, error) {
	return q.l.Listen(port, func(conn platform.Conn) platform.SocketEvents {
		var ev platform.SocketEvents // owned by the queue, which sets it before any other callback runs
		if !q.c.post(func() { ev = accept(conn) }) {
			conn.Close()
		}
		return platform.SocketEvents{
			Message: func(data []byte) {
				data = bytes.Clone(data)
				q.c.post(func() { ev.Message(data) })
			},
			Closed: func(code int) { q.c.post(func() { ev.Closed(code) }) },
		}
	})
}

type queuedLogin struct {
	c *Core
	platform.Login
}

func (q queuedLogin) Authorize(m platform.LoginMethod, done func(string, error)) {
	q.Login.Authorize(m, func(cred string, err error) {
		q.c.post(func() { done(cred, err) })
	})
}
