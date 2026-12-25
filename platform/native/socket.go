package native

import (
	"bytes"
	"context"
	"errors"
	"time"

	"github.com/coder/websocket"

	"github.com/nova-digital-tech/xiaoju-clients/platform"
)

const (
	dialTimeout  = 10 * time.Second // the core sets no deadline of its own on opening
	writeTimeout = 10 * time.Second
	sendBuffer   = 64
	readLimit    = 1 << 20 // the library's 32 KB is too small for the snapshot of a long game
)

var (
	errClosed = errors.New("native: connection closed")
	errFull   = errors.New("native: send buffer full")
)

// Socket is a platform.Socket over WebSocket.
type Socket struct{}

func (Socket) Open(url string, ev platform.SocketEvents) platform.Conn {
	c := newConn()
	go c.run(url, ev)
	return c
}

func newConn() *conn {
	c := &conn{send: make(chan []byte, sendBuffer)}
	c.ctx, c.end = context.WithCancel(context.Background())
	return c
}

type conn struct {
	send chan []byte
	// ctx ends when the client closes the connection or the connection is lost.
	ctx context.Context
	end context.CancelFunc
}

// Send queues data and never waits for the network: the core calls it on its queue.
func (c *conn) Send(data []byte) error {
	if c.ctx.Err() != nil {
		return errClosed
	}
	select {
	case c.send <- bytes.Clone(data):
		return nil
	default:
		return errFull
	}
}

func (c *conn) Close() { c.end() }

func (c *conn) run(url string, ev platform.SocketEvents) {
	defer c.end()
	dial, cancel := context.WithTimeout(c.ctx, dialTimeout)
	defer cancel()
	ws, _, err := websocket.Dial(dial, url, nil)
	if err != nil {
		ev.Closed(0)
		return
	}
	ws.SetReadLimit(readLimit)
	ev.Opened()
	c.serve(ws, ev)
}

// serve runs an open connection until it ends.
func (c *conn) serve(ws *websocket.Conn, ev platform.SocketEvents) {
	defer c.end()
	go c.write(ws)
	for {
		// Not c.ctx: ending a read cuts the connection, and what is queued at Close is still to be sent.
		_, data, err := ws.Read(context.Background())
		if err != nil {
			ev.Closed(c.closeCode(err))
			_ = ws.CloseNow()
			return
		}
		ev.Message(data)
	}
}

// closeCode is the server's close code, or 0 when the connection dropped, the
// server gave none, or the client closed it and the code is only the echo.
func (c *conn) closeCode(err error) int {
	code := websocket.CloseStatus(err)
	if c.ctx.Err() != nil || code == -1 || code == websocket.StatusNoStatusRcvd {
		return 0
	}
	return int(code)
}

// write sends the queue until the connection ends, then what is left and the close frame.
func (c *conn) write(ws *websocket.Conn) {
	write := func(data []byte) bool {
		ctx, cancel := context.WithTimeout(context.Background(), writeTimeout)
		defer cancel()
		if ws.Write(ctx, websocket.MessageText, data) != nil {
			_ = ws.CloseNow() // the read loop reports it
			return false
		}
		return true
	}
	for {
		select {
		case data := <-c.send:
			if !write(data) {
				return
			}
		case <-c.ctx.Done():
			for {
				select {
				case data := <-c.send:
					if !write(data) {
						return
					}
				default:
					_ = ws.Close(websocket.StatusNormalClosure, "")
					return
				}
			}
		}
	}
}

var _ platform.Socket = Socket{}
