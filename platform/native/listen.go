package native

import (
	"errors"
	"net"
	"net/http"
	"slices"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"

	"github.com/nova-digital-tech/xiaoju-clients/platform"
)

// hostReadLimit is enough for every message a player sends a host; the devices
// connecting are not known.
const hostReadLimit = 4 << 10

// Listener is a platform.Listener over WebSocket.
type Listener struct{}

type listening struct {
	srv    *http.Server
	port   string
	closed atomic.Bool
}

func (Listener) Listen(port int, accept func(platform.Conn) platform.SocketEvents) (platform.Listening, error) {
	ln, err := net.Listen("tcp4", ":"+strconv.Itoa(port))
	if err != nil {
		if ln, err = net.Listen("tcp4", ":0"); err != nil {
			return nil, err
		}
	}
	_, p, _ := net.SplitHostPort(ln.Addr().String())
	l := &listening{port: p, srv: &http.Server{
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       5 * time.Second,
		MaxHeaderBytes:    hostReadLimit,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ws, err := websocket.Accept(w, r, nil) // refuses the pages of a browser
			if err != nil {
				return
			}
			ws.SetReadLimit(hostReadLimit)
			c := newConn()
			c.serve(ws, accept(c))
		}),
	}}
	go l.serve(ln)
	return l, nil
}

// serve accepts until Close. A phone may take the port away while the app is in the
// background; then it listens there again.
func (l *listening) serve(ln net.Listener) {
	for !errors.Is(l.srv.Serve(ln), http.ErrServerClosed) {
		for {
			time.Sleep(time.Second)
			if l.closed.Load() {
				return
			}
			var err error
			if ln, err = net.Listen("tcp4", ":"+l.port); err == nil {
				break
			}
		}
	}
}

func (l *listening) Close() {
	l.closed.Store(true)
	_ = l.srv.Close()
}

// Addrs lists the private addresses. net.InterfaceAddrs is refused on Android 11 and
// later, so the address the system would send from is asked for too: connecting a UDP
// socket sends nothing.
func (l *listening) Addrs() (found []string) {
	add := func(ip net.IP) {
		if a := net.JoinHostPort(ip.String(), l.port); ip.To4() != nil && ip.IsPrivate() && !slices.Contains(found, a) {
			found = append(found, a)
		}
	}
	// The internet, then the usual routers and phone hotspots.
	for _, to := range []string{"8.8.8.8", "192.168.1.1", "192.168.0.1", "172.20.10.1", "192.168.43.1", "10.0.0.1"} {
		if c, err := net.Dial("udp4", to+":9"); err == nil {
			add(c.LocalAddr().(*net.UDPAddr).IP)
			_ = c.Close()
		}
	}
	list, _ := net.InterfaceAddrs()
	for _, a := range list {
		if n, ok := a.(*net.IPNet); ok {
			add(n.IP)
		}
	}
	return found
}

var _ platform.Listener = Listener{}
