package lan

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/platform"
	"github.com/nova-digital-tech/xiaoju-clients/platform/mock"
	"github.com/nova-digital-tech/xiaoju-core/rules"
)

// Whole games between two cores are in core/wifi_test.go. Here: what the referee
// refuses, message by message.

// player is a connection that asks and reads the reply.
type player struct {
	t   *testing.T
	c   platform.Conn
	n   int
	got []string
}

type end func([]byte)

func (e end) Send(d []byte) error { e(d); return nil }
func (e end) Close()              {}

func (p *player) events() platform.SocketEvents {
	return platform.SocketEvents{Opened: func() {}, Message: func(d []byte) { p.got = append(p.got, string(d)) }, Closed: func(int) {}}
}

// ask sends a request and returns its reply's type, or the code of an error. There
// must be exactly one.
func (p *player) ask(body string) string {
	p.t.Helper()
	p.n++
	id := fmt.Sprintf("c%d", p.n)
	p.got = nil
	p.c.Send([]byte(fmt.Sprintf(`{"id":%q,%s}`, id, body)))
	out, n := "", 0
	for _, g := range p.got {
		var m struct{ Type, Re, Code string }
		json.Unmarshal([]byte(g), &m)
		if m.Re == id {
			n++
			if out = m.Type; m.Code != "" {
				out = m.Code
			}
		}
	}
	if n != 1 {
		p.t.Fatalf("%s: %d replies in %q", body, n, p.got)
	}
	return out
}

func TestRefusals(t *testing.T) {
	clock := mock.NewClock(time.Unix(1000, 0))
	s := protocol.RoomSettings{Game: "xiangqi", HostSide: "red", BaseMs: 600_000, Handicap: []string{"b0"}}
	for _, bad := range []func(*protocol.RoomSettings){
		func(s *protocol.RoomSettings) { s.Game = "go" },
		func(s *protocol.RoomSettings) { s.Game = "jieqi" }, // with a handicap
		func(s *protocol.RoomSettings) { s.HostSide = "" },
		func(s *protocol.RoomSettings) { s.BaseMs = 0 },
		func(s *protocol.RoomSettings) { s.Handicap = []string{"e0"} },
		func(s *protocol.RoomSettings) { s.Handicap = []string{"z9"} },
	} {
		b := s
		bad(&b)
		if _, ok := New(clock, Profile{Name: "甲"}, b); ok {
			t.Errorf("settings taken: %+v", b)
		}
	}
	r, ok := New(clock, Profile{"甲", "https://example.invalid/a.png"}, s)
	if !ok || r.host.player.Avatar != nil {
		t.Fatalf("room %v, avatar %v", ok, r.host.player.Avatar)
	}
	host, guest := &player{t: t}, &player{t: t}
	host.c = r.Open("", host.events())
	in := r.Accept(end(guest.events().Message))
	guest.c = end(in.Message)

	const hello = `"type":"hello","v":1,"wifi":1,"token":%q,"player":{"name":"乙","avatar":"f"}`
	step := func(p *player, body, want string) {
		t.Helper()
		if got := p.ask(body); got != want {
			t.Errorf("%s: %s, want %s", body, got, want)
		}
	}
	typ := func(s string) string { return fmt.Sprintf(`"type":%q`, s) }
	move := func(seq int, m string) string { return fmt.Sprintf(`"type":"move","seq":%d,"move":%q`, seq, m) }

	step(guest, typ("ready"), "not-in-room")
	step(host, fmt.Sprintf(hello, ""), "hello-ok")
	step(guest, fmt.Sprintf(hello, ""), "bad-message")
	step(host, typ("start-room"), "not-ready")
	step(guest, fmt.Sprintf(hello, "secret"), "hello-ok")
	step(guest, typ("resign"), "not-in-game")
	step(guest, typ("start-room"), "not-host")
	step(guest, typ("close-room"), "not-host")
	step(host, `"type":"ready","ready":true`, "not-guest")
	step(host, typ("join-room"), "already-in-room")
	step(host, `"type":"update-room","settings":{"game":"xiangqi"}`, "bad-settings")
	step(guest, `"type":"ready","ready":true`, "room")
	step(host, typ("start-room"), "game-start")

	step(guest, `"type":"ready","ready":true`, "room-playing")
	step(host, typ("close-room"), "room-playing")
	step(host, `"type":"chat","kind":"text","text":"hi"`, "chat-not-allowed")
	step(guest, move(0, "b7b5"), "not-your-turn")
	step(host, move(1, "h0g2"), "stale-seq")
	step(host, move(0, "b0c2"), "illegal-move") // the horse given as a handicap
	step(host, move(0, "??"), "illegal-move")
	step(host, `"type":"move","seq":"x"`, "bad-message")
	step(host, `"type":"ask","kind":"takeback"`, "nothing-to-take-back")
	step(host, `"type":"ask","kind":"tea"`, "bad-message")
	step(host, typ("dance"), "bad-message")
	step(host, move(0, "h0g2"), "move")
	step(host, `"type":"answer","accept":true`, "no-pending-ask")
	for range 3 {
		step(host, `"type":"ask","kind":"draw"`, "asked")
		step(guest, `"type":"ask","kind":"draw"`, "ask-pending")
		step(host, `"type":"answer","accept":true`, "no-pending-ask")
		step(guest, typ("withdraw-ask"), "no-pending-ask")
		step(guest, `"type":"answer","accept":false`, "ask-closed")
	}
	step(host, `"type":"ask","kind":"draw"`, "no-asks-left")
	step(guest, `"type":"sync","fromSeq":0`, "steps")
	step(guest, `"type":"sync","fromSeq":2`, "bad-message")

	// While the guest is away nothing can be played, and leaving costs nobody the game.
	in.Closed(0)
	step(host, `"type":"ask","kind":"takeback"`, "unavailable")
	step(host, typ("resign"), "game-end")
	if st := r.game.status(); !st.Drawn || st.Reason != protocol.ReasonVoid {
		t.Fatalf("status %+v", st)
	}
	step(host, move(1, "g2h0"), "game-over")
	step(host, typ("get-game"), "game")
	step(host, typ("close-room"), "room-closed")
}

// A move that meets its deadline loses on time, though the timer has not run yet.
func TestMoveAtDeadline(t *testing.T) {
	clock := &lateClock{Clock: mock.NewClock(time.Unix(1000, 0))}
	r, _ := New(clock, Profile{Name: "甲"}, protocol.RoomSettings{Game: "xiangqi", HostSide: "red", BaseMs: 300_000, MoveLimitMs: 30_000})
	host, guest := &player{t: t}, &player{t: t}
	host.c = r.Open("", host.events())
	guest.c = end(r.Accept(end(guest.events().Message)).Message)
	host.ask(`"type":"hello","v":1,"wifi":1`)
	guest.ask(`"type":"hello","v":1,"wifi":1,"token":"s","player":{"name":"乙"}`)
	guest.ask(`"type":"ready","ready":true`)
	host.ask(`"type":"start-room"`)
	clock.late = 30 * time.Second
	if got := host.ask(`"type":"move","seq":0,"move":"h2e2"`); got != "game-over" {
		t.Fatalf("reply %s", got)
	}
	if st := r.game.status(); st.Winner != rules.Black || st.Reason != rules.ReasonTimeout {
		t.Fatalf("status %+v", st)
	}
}

// lateClock is ahead of its timers.
type lateClock struct {
	*mock.Clock
	late time.Duration
}

func (c *lateClock) Now() time.Time { return c.Clock.Now().Add(c.late) }

// What a room's code holds, or a user types on any keyboard, gives the addresses.
func TestAddrs(t *testing.T) {
	two := []string{"192.168.1.8:17890", "10.0.0.5:17890"}
	for text, want := range map[string][]string{
		Invite(two, ""):                     two,
		" 192。168。1。8：17890 ":               two[:1],
		"192.168.1.8:17890\n10.0.0.5:17890": two,
		"192.168.1.8":                       {"192.168.1.8"},
		"https://example.com":               nil,
		"8.8.8.8:17890, 10.0.0.5:17890":     two[1:],
		"":                                  nil,
	} {
		if got := Addrs(text); !slices.Equal(got, want) {
			t.Errorf("%q: %q, want %q", text, got, want)
		}
	}
}

// A card survives the text record, and one that names no room is refused.
func TestCard(t *testing.T) {
	c := Card{ID: "R1", Serial: 3, Host: Profile{"松风", "m"}, Full: true, Playing: true, Locked: true, Away: true, Addrs: []string{"192.168.1.8:17890"},
		Settings: protocol.RoomSettings{Game: "xiangqi", HostSide: "red", BaseMs: 600000, MoveLimitMs: 60000, Handicap: []string{"b0", "h0"}}}
	got, ok := CardOf(c.Text())
	if !ok || !reflect.DeepEqual(got, c) {
		t.Fatalf("%v %+v", ok, got)
	}
	for range 20 {
		c.Addrs = append(c.Addrs, "192.168.100.100:17890")
	}
	for k, v := range c.Text() {
		if len(k)+1+len(v) > 255 {
			t.Errorf("%s takes %d bytes", k, len(v))
		}
	}
	for key, bad := range map[string]string{"id": "", "name": " ", "game": "go", "base": "-1", "side": "x", "give": "z9", "at": "8.8.8.8:1"} {
		text := c.Text()
		text[key] = bad
		if _, ok := CardOf(text); ok {
			t.Errorf("%s %q passes", key, bad)
		}
	}
}

func TestInvited(t *testing.T) {
	two := []string{"192.168.1.8:17890", "10.0.0.5:17890"}
	for _, password := range []string{"", "0123"} {
		if a, got := Invited(Invite(two, password)); !slices.Equal(a, two) || got != password {
			t.Errorf("%q %q", a, got)
		}
	}
	if Invite(nil, "0123") != "" {
		t.Error("an invitation without an address")
	}
}

// The host's settings take the guest's ready mark back only when they change
// the game: saved as they were, the guest stays ready.
func TestUpdateKeepsReady(t *testing.T) {
	clock := mock.NewClock(time.Unix(1000, 0))
	r, ok := New(clock, Profile{Name: "甲"}, protocol.RoomSettings{Game: "xiangqi", HostSide: "red", BaseMs: 600_000, Handicap: []string{"b0", "h0"}})
	if !ok {
		t.Fatal("no room")
	}
	host, guest := &player{t: t}, &player{t: t}
	host.c = r.Open("", host.events())
	guest.c = end(r.Accept(end(guest.events().Message)).Message)
	const hello = `"type":"hello","v":1,"wifi":1,"token":%q,"player":{"name":"乙","avatar":"f"}`
	update := func(base int, given string) string {
		return fmt.Sprintf(`"type":"update-room","settings":{"game":"xiangqi","hostSide":"red","baseMs":%d,"moveLimitMs":0,"handicap":[%s]}`, base, given)
	}
	for _, c := range []struct {
		p          *player
		body, want string
		ready      bool
	}{
		{host, fmt.Sprintf(hello, ""), "hello-ok", false},
		{guest, fmt.Sprintf(hello, "secret"), "hello-ok", false},
		{guest, `"type":"ready","ready":true`, "room", true},
		{host, update(600_000, `"h0","b0"`), "room", true}, // the same game, the pieces in another order
		{host, update(0, `"b0","h0"`), "bad-settings", true},
		{host, update(300_000, `"b0","h0"`), "room", false},
		{guest, `"type":"ready","ready":true`, "room", true},
		{host, update(300_000, `"b0"`), "room", false},
	} {
		got := c.p.ask(c.body)
		if ready := r.guest != nil && r.guest.ready; got != c.want || ready != c.ready {
			t.Fatalf("%s: %s, ready %v; want %s, ready %v", c.body, got, ready, c.want, c.ready)
		}
	}
}
