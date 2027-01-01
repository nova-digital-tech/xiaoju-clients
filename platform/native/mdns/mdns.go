// Package mdns announces a service in the local network and finds those of
// other devices, by multicast DNS and DNS-SD (RFC 6762, RFC 6763), for the
// systems that offer the application nothing for it: Windows and Linux. It
// speaks to Bonjour on Apple's systems and NsdManager on Android, which the
// native module nearby uses there.
//
// It does what a room needs and no more: IPv4 only, a service known by its
// text record, one instance a call.
// shortcut: no probing for a name already taken, the caller's names are random; no answers to legacy queries from another port than 5353, which no browser of ours sends.
package mdns

import (
	"maps"
	"math/rand/v2"
	"net"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/miekg/dns"
)

const (
	domain   = "local."
	services = "_services._dns-sd._udp." + domain // where every kind of service is listed

	sharedTTL = 4500 // seconds: the records that say what there is (RFC 6762 §10)
	hostTTL   = 120  // those that name a host
	flush     = 1 << 15
)

// timing is when things are said; the tests make it short.
type timing struct {
	again     time.Duration   // after the first announcement before the second; twice that before the third
	answerMin time.Duration   // an answer waits a random time between these, as others may answer too
	answerMax time.Duration   //
	first     []time.Duration // the waits before the second and the next questions: close at first, as a question or its answer may be lost
	every     time.Duration   // then between questions
	lost      time.Duration   // an instance not heard of for so long is gone
}

var standard = timing{
	again: time.Second, answerMin: 20 * time.Millisecond, answerMax: 120 * time.Millisecond,
	first: []time.Duration{time.Second, time.Second, 2 * time.Second, 4 * time.Second}, every: 10 * time.Second, lost: 35 * time.Second,
}

// link is the local network as a party sees it.
type link interface {
	ifaces() []iface            // the interfaces it speaks on
	send(b []byte, ifi int)     // says b to all on one of them
	read(b []byte) (int, error) // the next packet heard; an error once closed
	Close() error
}

// iface is an interface and this device's addresses on it.
type iface struct {
	index int
	ips   []net.IP
}

// Announce shows an instance, name, of a kind of service such as
// "_xiaoju._tcp" on port, with text, until stop.
func Announce(kind, name string, port int, text map[string]string) (stop func(), err error) {
	l, err := listen()
	if err != nil {
		return nil, err
	}
	return announce(l, standard, kind, name, port, text), nil
}

// Browse calls found with the texts of all instances of kind now seen, each
// time they change and once soon after it starts, until stop.
func Browse(kind string, found func(texts []map[string]string)) (stop func(), err error) {
	l, err := listen()
	if err != nil {
		return nil, err
	}
	return browse(l, standard, kind, found), nil
}

func fqdn(labels ...string) string { return strings.Join(labels, ".") + "." + domain }

func same(a, b string) bool { return strings.EqualFold(a, b) }

// written is a string of a text record as the DNS package takes it, which
// reads a backslash as the start of an escape; read is one as it gives it,
// with every byte that is not printable ASCII as \DDD.
func written(s string) string { return strings.ReplaceAll(s, `\`, `\\`) }

func read(s string) string {
	if !strings.Contains(s, `\`) {
		return s
	}
	var b []byte
	for i := 0; i < len(s); i++ {
		if s[i] != '\\' || i+1 == len(s) {
			b = append(b, s[i])
			continue
		}
		if n, err := strconv.Atoi(s[i+1 : min(len(s), i+4)]); err == nil && i+3 < len(s) && n < 256 {
			b = append(b, byte(n))
			i += 3
			continue
		}
		i++
		b = append(b, s[i])
	}
	return string(b)
}

// A responder answers for one instance.
type responder struct {
	l                    link
	t                    timing
	kind, instance, host string // full names
	port                 int
	text                 []string

	mu      sync.Mutex
	pending bool
	done    chan struct{}
}

func announce(l link, t timing, kind, name string, port int, text map[string]string) (stop func()) {
	r := &responder{l: l, t: t, kind: fqdn(kind), instance: fqdn(name, kind), host: fqdn(name), port: port, done: make(chan struct{})}
	for _, k := range slices.Sorted(maps.Keys(text)) {
		r.text = append(r.text, written(k+"="+text[k]))
	}
	if len(r.text) == 0 {
		r.text = []string{""}
	}
	go func() {
		// Three times, a second and then two apart (RFC 6762 §8.3 asks for two
		// at least): a wireless network loses multicast packets often.
		r.say(false)
		for _, wait := range []time.Duration{t.again, 2 * t.again} {
			select {
			case <-r.done:
				return
			case <-time.After(wait):
				r.say(false)
			}
		}
	}()
	go func() {
		buf := make([]byte, 9000)
		for {
			n, err := l.read(buf)
			if err != nil {
				return
			}
			var m dns.Msg
			if m.Unpack(buf[:n]) == nil && !m.Response {
				r.asked(&m)
			}
		}
	}()
	var once sync.Once
	return func() {
		once.Do(func() {
			close(r.done)
			r.say(true) // goodbye
			_ = l.Close()
		})
	}
}

// records are all that is known of the instance, as one interface tells it.
func (r *responder) records(on iface, bye bool) []dns.RR {
	ttl := func(v uint32) uint32 {
		if bye {
			return 0
		}
		return v
	}
	hdr := func(name string, kind uint16, class uint16, v uint32) dns.RR_Header {
		return dns.RR_Header{Name: name, Rrtype: kind, Class: class, Ttl: ttl(v)}
	}
	out := []dns.RR{
		&dns.PTR{Hdr: hdr(r.kind, dns.TypePTR, dns.ClassINET, sharedTTL), Ptr: r.instance},
		&dns.SRV{Hdr: hdr(r.instance, dns.TypeSRV, dns.ClassINET|flush, hostTTL), Port: uint16(r.port), Target: r.host},
		&dns.TXT{Hdr: hdr(r.instance, dns.TypeTXT, dns.ClassINET|flush, sharedTTL), Txt: r.text},
		&dns.PTR{Hdr: hdr(services, dns.TypePTR, dns.ClassINET, sharedTTL), Ptr: r.kind},
	}
	for _, ip := range on.ips {
		out = append(out, &dns.A{Hdr: hdr(r.host, dns.TypeA, dns.ClassINET|flush, hostTTL), A: ip})
	}
	return out
}

// say tells every interface the records, or that they are no more.
func (r *responder) say(bye bool) {
	for _, on := range r.l.ifaces() {
		m := dns.Msg{MsgHdr: dns.MsgHdr{Response: true, Authoritative: true}, Compress: true, Answer: r.records(on, bye)}
		if b, err := m.Pack(); err == nil {
			r.l.send(b, on.index)
		}
	}
}

// asked answers a question about the instance, after a short random wait and
// once for the questions that come meanwhile. A browser that says it knows the
// instance already is not told again (RFC 6762 §7.1).
func (r *responder) asked(q *dns.Msg) {
	wanted := false
	for _, question := range q.Question {
		switch name := question.Name; {
		case same(name, r.kind):
			known := slices.ContainsFunc(q.Answer, func(a dns.RR) bool {
				p, ok := a.(*dns.PTR)
				return ok && same(p.Hdr.Name, r.kind) && same(p.Ptr, r.instance) && p.Hdr.Ttl >= sharedTTL/2
			})
			wanted = wanted || !known
		case same(name, r.instance), same(name, r.host), same(name, services):
			wanted = true
		}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if !wanted || r.pending {
		return
	}
	r.pending = true
	wait := r.t.answerMin + time.Duration(rand.Int64N(int64(r.t.answerMax-r.t.answerMin)+1))
	time.AfterFunc(wait, func() {
		r.mu.Lock()
		r.pending = false
		r.mu.Unlock()
		select {
		case <-r.done:
		default:
			r.say(false)
		}
	})
}

// An entry is an instance a browser heard of.
type entry struct {
	text      map[string]string // nil until its text record came
	heard     time.Time
	ptrUntil  time.Time
	textUntil time.Time
}

func browse(l link, t timing, kind string, found func([]map[string]string)) (stop func()) {
	kind = fqdn(kind)
	done := make(chan struct{})
	heard := make(chan *dns.Msg, 16)
	go func() {
		buf := make([]byte, 9000)
		for {
			n, err := l.read(buf)
			if err != nil {
				return
			}
			m := new(dns.Msg)
			if m.Unpack(buf[:n]) != nil || !m.Response {
				continue
			}
			select {
			case heard <- m:
			case <-done:
				return
			}
		}
	}()
	go func() {
		seen := map[string]*entry{} // by the instance's name, lower case
		var told []map[string]string
		report := func(first bool) {
			now := []map[string]string{}
			for _, name := range slices.Sorted(maps.Keys(seen)) {
				if e := seen[name]; e.text != nil {
					now = append(now, e.text)
				}
			}
			if first && told == nil || !slices.EqualFunc(now, told, func(a, b map[string]string) bool { return maps.Equal(a, b) }) {
				told = now
				found(slices.Clone(now))
			}
		}
		ask := func(questions ...dns.Question) {
			if len(questions) == 0 {
				return
			}
			m := dns.Msg{Question: questions}
			if b, err := m.Pack(); err == nil {
				for _, on := range l.ifaces() {
					l.send(b, on.index)
				}
			}
		}
		text := func(name string) dns.Question {
			return dns.Question{Name: name, Qtype: dns.TypeTXT, Qclass: dns.ClassINET}
		}
		round := 0
		timer := time.NewTimer(0)
		defer timer.Stop()
		for {
			select {
			case <-done:
				return
			case <-timer.C:
				// Ask who is there, and for the texts missing or soon too old; who
				// answers neither for a while has left without saying so.
				now := time.Now()
				questions := []dns.Question{{Name: kind, Qtype: dns.TypePTR, Qclass: dns.ClassINET}}
				for name, e := range seen {
					switch {
					case now.Sub(e.heard) > t.lost, now.After(e.ptrUntil), e.text != nil && now.After(e.textUntil):
						delete(seen, name)
					case e.text == nil, e.textUntil.Sub(now) < 2*t.every:
						questions = append(questions, text(name))
					}
				}
				ask(questions...)
				report(round > 0)
				wait := t.every
				if round < len(t.first) {
					wait = t.first[round]
				}
				round++
				timer.Reset(wait)
			case m := <-heard:
				now := time.Now()
				// Not less than lost: an answer to one asker alone says ten
				// seconds at most (RFC 6762 §6.7), which is a limit for those
				// who keep answers and not how long the instance is there.
				until := func(ttl uint32) time.Time { return now.Add(max(time.Duration(ttl)*time.Second, t.lost)) }
				var missing []dns.Question
				records := append(slices.Clone(m.Answer), m.Extra...)
				for _, rr := range records {
					p, ok := rr.(*dns.PTR)
					if !ok || !same(p.Hdr.Name, kind) {
						continue
					}
					name := strings.ToLower(p.Ptr)
					if p.Hdr.Ttl == 0 {
						delete(seen, name)
						continue
					}
					e := seen[name]
					if e == nil {
						e = &entry{}
						seen[name] = e
					}
					e.heard, e.ptrUntil = now, until(p.Hdr.Ttl)
				}
				for _, rr := range records {
					x, ok := rr.(*dns.TXT)
					if !ok {
						continue
					}
					name := strings.ToLower(x.Hdr.Name)
					e := seen[name]
					switch {
					case !strings.HasSuffix(name, "."+strings.ToLower(kind)):
					case x.Hdr.Ttl == 0:
						delete(seen, name)
					default:
						if e == nil { // its text before its name: the name's time is the text's
							e = &entry{ptrUntil: until(x.Hdr.Ttl)}
							seen[name] = e
						}
						e.heard, e.textUntil, e.text = now, until(x.Hdr.Ttl), map[string]string{}
						for _, pair := range x.Txt {
							if k, v, _ := strings.Cut(read(pair), "="); k != "" {
								e.text[k] = v
							}
						}
					}
				}
				for name, e := range seen {
					if e.text == nil && e.heard.Equal(now) {
						missing = append(missing, text(name))
					}
				}
				ask(missing...)
				report(false)
			}
		}
	}()
	var once sync.Once
	return func() {
		once.Do(func() {
			close(done)
			_ = l.Close()
		})
	}
}
