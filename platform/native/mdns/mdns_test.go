package mdns

import (
	"errors"
	"maps"
	"net"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/miekg/dns"
)

// air is a local network in memory: what one party says all hear, itself too.
type air struct {
	mu    sync.Mutex
	links []*party
}

type party struct {
	a    *air
	ip   net.IP
	in   chan []byte
	once sync.Once
	gone chan struct{}
}

func (a *air) join(last byte) *party {
	p := &party{a: a, ip: net.IPv4(192, 168, 1, last).To4(), in: make(chan []byte, 256), gone: make(chan struct{})}
	a.mu.Lock()
	a.links = append(a.links, p)
	a.mu.Unlock()
	return p
}

func (p *party) ifaces() []iface { return []iface{{index: 1, ips: []net.IP{p.ip}}} }

func (p *party) send(b []byte, _ int) {
	select {
	case <-p.gone:
		return
	default:
	}
	p.a.mu.Lock()
	defer p.a.mu.Unlock()
	for _, to := range p.a.links {
		select {
		case <-to.gone:
		case to.in <- slices.Clone(b):
		default: // a full queue loses the packet, as a network may
		}
	}
}

func (p *party) read(b []byte) (int, error) {
	select {
	case m := <-p.in:
		return copy(b, m), nil
	case <-p.gone:
		return 0, errors.New("closed")
	}
}

func (p *party) Close() error { p.once.Do(func() { close(p.gone) }); return nil }

// quick is the standard timing a hundred times faster.
var quick = timing{
	again: 10 * time.Millisecond, answerMin: time.Millisecond, answerMax: 3 * time.Millisecond,
	first: []time.Duration{10 * time.Millisecond, 10 * time.Millisecond, 20 * time.Millisecond}, every: 50 * time.Millisecond, lost: 175 * time.Millisecond,
}

const kind = "_xiaoju._tcp"

// watch browses and gives what found was last called with.
func watch(t *testing.T, a *air) (now func() []map[string]string, calls func() int) {
	t.Helper()
	var mu sync.Mutex
	var last []map[string]string
	n := 0
	stop := browse(a.join(9), quick, kind, func(texts []map[string]string) {
		mu.Lock()
		last, n = texts, n+1
		mu.Unlock()
	})
	t.Cleanup(stop)
	return func() []map[string]string { mu.Lock(); defer mu.Unlock(); return last },
		func() int { mu.Lock(); defer mu.Unlock(); return n }
}

// soon waits until ok, at most a second.
func soon(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for range 200 {
		if ok() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("not within a second: %s", what)
}

func texts(want ...map[string]string) func([]map[string]string) bool {
	return func(got []map[string]string) bool {
		return got != nil && slices.EqualFunc(got, want, func(a, b map[string]string) bool { return maps.Equal(a, b) })
	}
}

// A browser sees a room announced before it looked and one announced after, a
// changed card beside the old one until that is taken back, and nothing once
// the rooms are closed.
func TestBrowseFollowsAnnouncements(t *testing.T) {
	a := &air{}
	one := map[string]string{"id": "r1", "name": "小橘", "addr": "192.168.1.2:17890"}
	stopOne := announce(a.join(2), quick, kind, "one", 17890, one)
	time.Sleep(40 * time.Millisecond) // its own announcements are over
	now, _ := watch(t, a)
	soon(t, "the room announced before", func() bool { return texts(one)(now()) })

	two := map[string]string{"id": "r1", "name": "小橘", "addr": "192.168.1.2:17890", "serial": "2"}
	stopTwo := announce(a.join(2), quick, kind, "two", 17890, two)
	soon(t, "both cards", func() bool { return texts(one, two)(now()) })
	stopOne()
	stopOne() // again does nothing
	soon(t, "the new card alone", func() bool { return texts(two)(now()) })
	stopTwo()
	soon(t, "no room", func() bool { return texts()(now()) })
}

// With no room the browser says so soon, once, and not again while nothing
// changes.
func TestBrowseTellsOfNone(t *testing.T) {
	now, calls := watch(t, &air{})
	soon(t, "an empty list", func() bool { return texts()(now()) })
	time.Sleep(150 * time.Millisecond)
	if n := calls(); n != 1 {
		t.Errorf("found was called %d times for the same nothing", n)
	}
}

// A host that leaves without a goodbye is gone after the time for it.
func TestBrowseForgetsTheLost(t *testing.T) {
	a := &air{}
	host := a.join(2)
	announce(host, quick, kind, "one", 17890, map[string]string{"id": "r1"})
	now, _ := watch(t, a)
	soon(t, "the room", func() bool { return len(now()) == 1 })
	time.Sleep(2 * quick.lost) // it answers still: it stays
	if len(now()) != 1 {
		t.Fatalf("a room that answers is dropped: %v", now())
	}
	_ = host.Close() // off the network, nothing said
	soon(t, "the room forgotten", func() bool { return texts()(now()) })
}

// A text goes over the network as it is, whatever bytes it has.
func TestTextAsWritten(t *testing.T) {
	a := &air{}
	want := map[string]string{"name": `小橘 \ "a=b" \065 é`, "empty": "", "n": "1"}
	t.Cleanup(announce(a.join(2), quick, kind, "one", 17890, want))
	now, _ := watch(t, a)
	soon(t, "the text as written", func() bool { return texts(want)(now()) })
}

// ask sends a question as a system's browser would and gives the records of
// the first answer.
func ask(t *testing.T, a *air, q dns.Msg) []dns.RR {
	t.Helper()
	p := a.join(7)
	defer p.Close()
	b, err := q.Pack()
	if err != nil {
		t.Fatal(err)
	}
	p.send(b, 1)
	buf := make([]byte, 9000)
	deadline := time.After(300 * time.Millisecond)
	for {
		select {
		case m := <-p.in:
			var msg dns.Msg
			if msg.Unpack(m[:copy(buf, m)]) == nil && msg.Response {
				return msg.Answer
			}
		case <-deadline:
			return nil
		}
	}
}

// A responder gives a system's browser what it resolves a service by: where
// it is, its text and its address; it says nothing to one that knows it, nor
// about another kind, and takes all back with a goodbye.
func TestResponderAnswers(t *testing.T) {
	a := &air{}
	host := a.join(2)
	stop := announce(host, quick, kind, "one", 17890, map[string]string{"id": "r1", "name": "小橘"})
	time.Sleep(40 * time.Millisecond)

	question := func(name string, kind uint16) dns.Msg {
		return dns.Msg{Question: []dns.Question{{Name: name, Qtype: kind, Qclass: dns.ClassINET}}}
	}
	for _, q := range []dns.Msg{
		question("_xiaoju._tcp.local.", dns.TypePTR),
		question("_XIAOJU._tcp.local.", dns.TypePTR), // names compare without case
		question("one._xiaoju._tcp.local.", dns.TypeSRV),
		question("one._xiaoju._tcp.local.", dns.TypeTXT),
		question("one.local.", dns.TypeA),
		question("_services._dns-sd._udp.local.", dns.TypePTR),
	} {
		var ptr, srv, txt, addr bool
		for _, rr := range ask(t, a, q) {
			switch r := rr.(type) {
			case *dns.PTR:
				ptr = ptr || r.Hdr.Name == "_xiaoju._tcp.local." && r.Ptr == "one._xiaoju._tcp.local." && r.Hdr.Ttl == sharedTTL
			case *dns.SRV:
				srv = r.Port == 17890 && r.Target == "one.local." && r.Hdr.Class == dns.ClassINET|flush
			case *dns.TXT:
				txt = len(r.Txt) == 2 && r.Txt[0] == "id=r1" && read(r.Txt[1]) == "name=小橘"
			case *dns.A:
				addr = r.A.Equal(host.ip) && r.Hdr.Name == "one.local."
			}
		}
		if !ptr || !srv || !txt || !addr {
			t.Errorf("%s: name %v, place %v, text %v, address %v", q.Question[0].Name, ptr, srv, txt, addr)
		}
	}

	known := question("_xiaoju._tcp.local.", dns.TypePTR)
	known.Answer = []dns.RR{&dns.PTR{Hdr: dns.RR_Header{Name: "_xiaoju._tcp.local.", Rrtype: dns.TypePTR, Class: dns.ClassINET, Ttl: sharedTTL}, Ptr: "one._xiaoju._tcp.local."}}
	if got := ask(t, a, known); got != nil {
		t.Errorf("it answers a browser that knows it: %v", got)
	}
	if got := ask(t, a, question("_other._tcp.local.", dns.TypePTR)); got != nil {
		t.Errorf("it answers for another kind: %v", got)
	}

	listener := a.join(8)
	stop()
	bye := false
	for range len(listener.in) {
		var m dns.Msg
		if m.Unpack(<-listener.in) == nil && m.Response && len(m.Answer) > 0 && m.Answer[0].Header().Ttl == 0 {
			bye = true
		}
	}
	if !bye {
		t.Error("no goodbye as it stops")
	}
	if got := ask(t, a, question("_xiaoju._tcp.local.", dns.TypePTR)); got != nil {
		t.Errorf("it answers after it stopped: %v", got)
	}
}

// Over the real network, where there is one: an announcement is found.
func TestOverTheNetwork(t *testing.T) {
	want := map[string]string{"id": "test", "name": "小橘"}
	stop, err := Announce("_xiaojutest._tcp", "test-"+time.Now().Format("150405"), 17890, want)
	if err != nil {
		t.Skipf("no multicast here: %v", err)
	}
	defer stop()
	found := make(chan []map[string]string, 8)
	stopBrowse, err := Browse("_xiaojutest._tcp", func(texts []map[string]string) { found <- texts })
	if err != nil {
		t.Skipf("no multicast here: %v", err)
	}
	defer stopBrowse()
	deadline := time.After(5 * time.Second)
	for {
		select {
		case got := <-found:
			if texts(want)(got) {
				return
			}
		case <-deadline:
			t.Skip("nothing heard in five seconds: the network here carries no multicast")
		}
	}
}

func TestBroadcast(t *testing.T) {
	for cidr, want := range map[string]string{"192.168.88.250/24": "192.168.88.255", "10.1.2.3/8": "10.255.255.255", "172.16.5.9/22": "172.16.7.255"} {
		ip, n, _ := net.ParseCIDR(cidr)
		n.IP = ip
		if got := broadcast(n).String(); got != want {
			t.Errorf("%s: %s, want %s", cidr, got, want)
		}
	}
}
