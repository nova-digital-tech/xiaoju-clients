package mdns

import (
	"context"
	"errors"
	"log"
	"net"
	"sync"

	"golang.org/x/net/ipv4"
)

var group = &net.UDPAddr{IP: net.IPv4(224, 0, 0, 251), Port: 5353}

// udp is the local network over a socket of its own in the group of mDNS, on
// every interface that can take part. The port is shared with the system's own
// responder and with other applications.
type udp struct {
	p    *ipv4.PacketConn
	on   []iface
	net  map[int]*net.Interface
	mu   sync.Mutex // SetMulticastInterface and the write after it
	told map[int]bool
}

func listen() (*udp, error) {
	c, err := (&net.ListenConfig{Control: shared}).ListenPacket(context.Background(), "udp4", ":5353")
	if err != nil {
		return nil, err
	}
	l := &udp{p: ipv4.NewPacketConn(c), net: map[int]*net.Interface{}, told: map[int]bool{}}
	all, _ := net.Interfaces()
	for i := range all {
		ifi := &all[i]
		if ifi.Flags&net.FlagUp == 0 || ifi.Flags&net.FlagMulticast == 0 || ifi.Flags&net.FlagLoopback != 0 {
			continue
		}
		var ips []net.IP
		addrs, _ := ifi.Addrs()
		for _, a := range addrs {
			if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil {
				ips = append(ips, n.IP.To4())
			}
		}
		if len(ips) == 0 || l.p.JoinGroup(ifi, group) != nil {
			continue
		}
		l.on = append(l.on, iface{index: ifi.Index, ips: ips})
		l.net[ifi.Index] = ifi
	}
	if len(l.on) == 0 {
		_ = c.Close()
		return nil, errors.New("mdns: no network interface to speak on")
	}
	_ = l.p.SetMulticastTTL(255)
	_ = l.p.SetMulticastLoopback(true) // others on this device hear it too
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
	if err != nil && !l.told[ifi] && !errors.Is(err, net.ErrClosed) {
		// Once an interface: others then do not hear this device, which shows
		// as no rooms and says nothing else.
		l.told[ifi] = true
		log.Printf("mdns: nothing is said on %s: %v", l.net[ifi].Name, err)
	}
}

func (l *udp) read(b []byte) (int, error) {
	n, _, _, err := l.p.ReadFrom(b)
	return n, err
}

func (l *udp) Close() error { return l.p.Close() }
