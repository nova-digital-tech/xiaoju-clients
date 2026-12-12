package mock

import (
	"bytes"
	"errors"
	"sync"

	"github.com/nova-digital-tech/xiaoju-clients/platform"
)

// ErrClosed is returned by Send on a closed connection.
var ErrClosed = errors.New("mock: connection closed")

// Server is a fake server behind a platform.Socket. Callbacks run
// synchronously on the goroutine of the call that causes them. A test plays
// the server's script with OnSend (reply to what the client sends) and with
// Push, CloseWith and Drop on the connection.
type Server struct {
	mu sync.Mutex
	// FailOpens is the number of next opens that fail: Closed(0) without Opened.
	FailOpens int
	// OnSend, when set, is called with every message the client sends.
	OnSend func(c *ServerConn, data []byte)
	conns  []*ServerConn
}

func NewServer() *Server { return &Server{} }

// ServerConn is the server's end of one connection.
type ServerConn struct {
	s      *Server
	URL    string
	ev     platform.SocketEvents
	mu     sync.Mutex
	sent   [][]byte
	closed bool
}

func (s *Server) Open(url string, ev platform.SocketEvents) platform.Conn {
	s.mu.Lock()
	c := &ServerConn{s: s, URL: url, ev: ev}
	s.conns = append(s.conns, c)
	fail := s.FailOpens > 0
	if fail {
		s.FailOpens--
	}
	s.mu.Unlock()
	if fail {
		c.end(0)
	} else {
		ev.Opened()
	}
	return c
}

// Conns returns every connection opened so far, oldest first.
func (s *Server) Conns() []*ServerConn {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]*ServerConn(nil), s.conns...)
}

// Last returns the newest connection, or nil.
func (s *Server) Last() *ServerConn {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.conns) == 0 {
		return nil
	}
	return s.conns[len(s.conns)-1]
}

func (c *ServerConn) Send(data []byte) error {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return ErrClosed
	}
	c.sent = append(c.sent, bytes.Clone(data))
	c.mu.Unlock()
	c.s.mu.Lock()
	on := c.s.OnSend
	c.s.mu.Unlock()
	if on != nil {
		on(c, data)
	}
	return nil
}

// Close is the client closing the connection; Closed reports code 0.
func (c *ServerConn) Close() { c.end(0) }

// Sent returns the messages the client sent on this connection.
func (c *ServerConn) Sent() [][]byte {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([][]byte(nil), c.sent...)
}

// Closed reports whether the connection is closed.
func (c *ServerConn) Closed() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.closed
}

// Push sends a message from the server to the client; ignored once closed.
func (c *ServerConn) Push(data []byte) {
	c.mu.Lock()
	closed := c.closed
	c.mu.Unlock()
	if !closed {
		c.ev.Message(bytes.Clone(data))
	}
}

// CloseWith closes the connection from the server with a close code.
func (c *ServerConn) CloseWith(code int) { c.end(code) }

// Drop cuts the connection as a network failure would.
func (c *ServerConn) Drop() { c.end(0) }

func (c *ServerConn) end(code int) {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return
	}
	c.closed = true
	c.mu.Unlock()
	c.ev.Closed(code)
}

var _ platform.Socket = (*Server)(nil)
