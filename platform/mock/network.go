package mock

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/nova-digital-tech/xiaoju-clients/platform"
)

// Network is a fake local network that several cores share: a platform.Listener
// for the hosts and a platform.Socket for those who join them. Any address that
// is none of a host goes to Server. Callbacks run as those of Server do.
type Network struct {
	Server *Server // for the addresses outside the network; nil: they cannot be reached
	// Tap, when set before the first connection, sees every message, either way.
	Tap   func(data []byte)
	mu    sync.Mutex
	down  bool
	mute  bool
	n     int
	hosts map[string]func(platform.Conn) platform.SocketEvents
	ends  []*networkConn
}

func NewNetwork() *Network {
	return &Network{hosts: map[string]func(platform.Conn) platform.SocketEvents{}}
}

// networkConn is one end of a connection.
type networkConn struct {
	n      *Network
	peer   *networkConn
	ev     platform.SocketEvents
	closed bool // of both ends
}

type networkHost struct {
	n    *Network
	addr string
}

func (n *Network) Listen(port int, accept func(platform.Conn) platform.SocketEvents) (platform.Listening, error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.down {
		return nil, errors.New("mock: no network")
	}
	n.n++
	h := &networkHost{n, fmt.Sprintf("192.168.0.%d:%d", n.n, port)}
	n.hosts[h.addr] = accept
	return h, nil
}

func (h *networkHost) Addrs() []string { return []string{h.addr} }
func (h *networkHost) Close() {
	h.n.mu.Lock()
	defer h.n.mu.Unlock()
	delete(h.n.hosts, h.addr)
}

func (n *Network) Open(url string, ev platform.SocketEvents) platform.Conn {
	addr := strings.TrimSuffix(strings.TrimPrefix(url, "ws://"), "/ws")
	if n.Server != nil && strings.HasPrefix(url, "wss://") {
		return n.Server.Open(url, ev)
	}
	n.mu.Lock()
	accept := n.hosts[addr]
	a, b := &networkConn{n: n, ev: ev}, &networkConn{n: n}
	a.peer, b.peer = b, a
	if accept == nil || n.down {
		a.closed, b.closed = true, true
		n.mu.Unlock()
		ev.Closed(0)
		return a
	}
	n.ends = append(n.ends, a)
	n.mu.Unlock()
	b.ev = accept(b)
	ev.Opened()
	return a
}

func (c *networkConn) Send(data []byte) error {
	c.n.mu.Lock()
	closed, mute := c.closed, c.n.mute
	c.n.mu.Unlock()
	if closed {
		return ErrClosed
	}
	if !mute {
		if c.n.Tap != nil {
			c.n.Tap(data)
		}
		c.peer.ev.Message(bytes.Clone(data))
	}
	return nil
}

func (c *networkConn) Close() {
	c.n.mu.Lock()
	was := c.closed
	c.closed, c.peer.closed = true, true
	c.n.mu.Unlock()
	if !was {
		c.ev.Closed(0)
		c.peer.ev.Closed(0)
	}
}

// SetDown cuts every connection and lets none be made, until SetDown(false).
func (n *Network) SetDown(down bool) {
	n.mu.Lock()
	n.down = down
	ends := slices.Clone(n.ends)
	n.mu.Unlock()
	if down {
		for _, c := range ends {
			c.Close()
		}
	}
}

// SetMute loses every message without a word, as when a phone leaves the network.
func (n *Network) SetMute(mute bool) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.mute = mute
}

var (
	_ platform.Listener = (*Network)(nil)
	_ platform.Socket   = (*Network)(nil)
)
