package mdns

import (
	"context"
	"errors"
	"log"
	"net"
	"slices"
	"sync"

	"golang.org/x/net/ipv4"
)

var group = &net.UDPAddr{IP: net.IPv4(224, 0, 0, 251), Port: 5353}

// udp is the local network over a socket of its own in the group of mDNS, on
// every interface that can take part. The port is shared with the system's own
// responder and with other applications.
//
// All is said twice, to the group and to the broadcast address of each
// network: some networks carry no multicast from a wired device to a wireless
// one (seen 2027-01-01: a room was found only while it still announced
// itself), and carry a broadcast. Bonjour takes both, but answers a question
// that was broadcast to its sender alone, and of the sockets that share the
// port only one gets that: the system's, a browser's or this one. So a
// question is broadcast from a port of its own, where the answer comes back.
type udp struct {
	p    *ipv4.PacketConn
	own  *net.UDPConn // a port no one shares, for broadcast questions and their answers
	in   chan []byte  // the packets heard on either
	done chan struct{}
	on   []iface
	net  map[int]*net.Interface
	all  map[int][]*net.UDPAddr // the broadcast addresses of an interface
	mu   sync.Mutex             // SetMulticastInterface and the write after it
	told map[int]bool
}

func listen() (*udp, error) {
	c, err := (&net.ListenConfig{Control: shared}).ListenPacket(context.Background(), "udp4", ":5353")
	if err != nil {
		return nil, err
	}
	own, err := net.ListenUDP("udp4", nil)
	if err != nil {
		_ = c.Close()
		return nil, err
	}
	l := &udp{p: ipv4.NewPacketConn(c), own: own, in: make(chan []byte, 16), done: make(chan struct{}), net: map[int]*net.Interface{}, all: map[int][]*net.UDPAddr{}, told: map[int]bool{}}
	all, _ := net.Interfaces()
	for i := range all {
		ifi := &all[i]
		if ifi.Flags&net.FlagUp == 0 || ifi.Flags&net.FlagMulticast == 0 || ifi.Flags&net.FlagLoopback != 0 {
			continue
		}
		var ips []net.IP
		var all []*net.UDPAddr
		addrs, _ := ifi.Addrs()
		for _, a := range addrs {
			if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil {
				ips = append(ips, n.IP.To4())
				if ifi.Flags&net.FlagBroadcast != 0 {
					all = append(all, &net.UDPAddr{IP: broadcast(n), Port: group.Port})
				}
			}
		}
		if len(ips) == 0 || l.p.JoinGroup(ifi, group) != nil {
			continue
		}
		l.all[ifi.Index] = all
		l.on = append(l.on, iface{index: ifi.Index, ips: ips})
		l.net[ifi.Index] = ifi
	}
	if len(l.on) == 0 {
		_ = c.Close()
		_ = own.Close()
		return nil, errors.New("mdns: no network interface to speak on")
	}
	_ = l.p.SetMulticastTTL(255)
	_ = l.p.SetMulticastLoopback(true) // others on this device hear it too
	go l.hear(c)
	go l.hear(own)
	return l, nil
}

func (l *udp) ifaces() []iface { return l.on }

func (l *udp) send(b []byte, ifi int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	err := l.p.SetMulticastInterface(l.net[ifi])
	if err == nil {
		_, err = l.p.WriteTo(b, nil, group)
	}
	question := len(b) > 2 && b[2]&0x80 == 0
	for _, to := range l.all[ifi] {
		if question {
			_, _ = l.own.WriteTo(b, to)
		} else {
			_, _ = l.p.WriteTo(b, nil, to)
		}
	}
	if err != nil && !l.told[ifi] && !errors.Is(err, net.ErrClosed) {
		// Once an interface: others then do not hear this device, which shows
		// as no rooms and says nothing else.
		l.told[ifi] = true
		log.Printf("mdns: nothing is said on %s: %v", l.net[ifi].Name, err)
	}
}

// broadcast is the address that reaches all of an IPv4 network.
func broadcast(n *net.IPNet) net.IP {
	ip, mask := n.IP.To4(), n.Mask[len(n.Mask)-4:]
	return net.IPv4(ip[0]|^mask[0], ip[1]|^mask[1], ip[2]|^mask[2], ip[3]|^mask[3]).To4()
}

// hear passes on what comes to a socket until it is closed.
func (l *udp) hear(c net.PacketConn) {
	buf := make([]byte, 9000)
	for {
		n, _, err := c.ReadFrom(buf)
		if err != nil {
			return
		}
		select {
		case l.in <- slices.Clone(buf[:n]):
		case <-l.done:
			return
		}
	}
}

func (l *udp) read(b []byte) (int, error) {
	select {
	case p := <-l.in:
		return copy(b, p), nil
	case <-l.done:
		return 0, net.ErrClosed
	}
}

func (l *udp) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	select {
	case <-l.done:
		return net.ErrClosed
	default:
		close(l.done)
	}
	_ = l.own.Close()
	return l.p.Close()
}
