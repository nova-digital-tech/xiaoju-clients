package core

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nova-digital-tech/xiaoju-clients/core/conn"
	"github.com/nova-digital-tech/xiaoju-clients/core/lan"
	"github.com/nova-digital-tech/xiaoju-clients/core/online"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/core/record"
	"github.com/nova-digital-tech/xiaoju-clients/core/room"
	"github.com/nova-digital-tech/xiaoju-clients/platform"
	"github.com/nova-digital-tech/xiaoju-clients/platform/mock"
	"github.com/nova-digital-tech/xiaoju-core/rules"
	"github.com/nova-digital-tech/xiaoju-core/rules/jieqi"
)

// Two whole cores play over a fake local network, without a server.

type wifiPair struct {
	t     *testing.T
	net   *mock.Network
	clock *mock.Clock
	a, b  *Core // the host and the guest
	ra    *recorder
	rb    *recorder
}

func wifiCore(t *testing.T, n *mock.Network, clock *mock.Clock, name, avatar string) (*Core, *recorder) {
	e := newAccountEnv()
	e.clock = clock
	c := newCore(Platform{Storage: e.storage, Secure: e.secure, Clock: clock, Socket: n, Listen: n, Nearby: n,
		Login: e.login, App: mock.App{}, URL: "wss://test/ws"}, e.http.do)
	t.Cleanup(c.Close)
	rec := &recorder{}
	c.Subscribe(rec)
	c.SetLocalProfile(name, avatar)
	c.Sync()
	return c, rec
}

func newWifiPair(t *testing.T) *wifiPair {
	p := &wifiPair{t: t, net: mock.NewNetwork(), clock: mock.NewClock(time.Unix(1000, 0))}
	p.a, p.ra = wifiCore(t, p.net, p.clock, "松风", "m")
	p.b, p.rb = wifiCore(t, p.net, p.clock, "竹影", "f")
	return p
}

// sync lets both cores answer each other until neither has anything left to say.
func (p *wifiPair) sync() {
	for range 12 {
		p.a.Sync()
		p.b.Sync()
	}
}

func (p *wifiPair) wait(d time.Duration) {
	for ; d > 0; d -= time.Second {
		p.clock.Advance(min(d, time.Second))
		p.sync()
	}
}

func xiangqiRoom() protocol.RoomSettings {
	return protocol.RoomSettings{Game: "xiangqi", HostSide: "red", BaseMs: 600_000, MoveLimitMs: 60_000}
}

// start opens the room, joins it and starts a game.
func (p *wifiPair) start(s protocol.RoomSettings) {
	p.t.Helper()
	p.a.HostWifi(s, "")
	p.sync()
	w := snapOf[Wifi](p.a)
	if !w.Active || w.Joining || len(w.Addrs) != 1 {
		p.t.Fatalf("host: %+v", w)
	}
	p.b.JoinWifi([]string{"192.168.0.99", w.Addrs[0]}, "", false) // the first address answers nobody
	p.sync()
	toRoom := note(Navigate{To: PageRoom, Arg: lan.RoomCode})
	if !slices.Contains(notes(p.ra), toRoom) || !slices.Contains(notes(p.rb), toRoom) {
		p.t.Fatalf("not in the room: %q, %q", notes(p.ra), notes(p.rb))
	}
	p.again()
}

// again starts a game in the room both sit in.
func (p *wifiPair) again() {
	p.t.Helper()
	p.b.SetReady(true)
	p.sync()
	p.a.StartRoom()
	p.sync()
	if a, b := onlineSnap(p.a), onlineSnap(p.b); !a.Active || a.Over || a.GameID != b.GameID || a.You == b.You {
		p.t.Fatalf("no game: %+v, %+v, %q", a.GameID, b.GameID, notes(p.ra))
	}
}

func (p *wifiPair) mover() *Core {
	if s := onlineSnap(p.a); s.Board.Turn == s.You {
		return p.a
	}
	return p.b
}

func (p *wifiPair) play(moves ...string) {
	p.t.Helper()
	for _, text := range moves {
		m, _ := rules.ParseMove(text)
		n := len(onlineSnap(p.a).Moves)
		c := p.mover()
		c.OnlineTap(m.From)
		c.OnlineTap(m.To)
		p.sync()
		if a, b := onlineSnap(p.a), onlineSnap(p.b); len(a.Moves) != n+1 || len(b.Moves) != n+1 || a.Sending || b.Sending {
			p.t.Fatalf("%s: %d and %d moves, %q %q", text, len(a.Moves), len(b.Moves), notes(p.ra), notes(p.rb))
		}
	}
}

func (p *wifiPair) result(winner, reason string) {
	p.t.Helper()
	for _, c := range []*Core{p.a, p.b} {
		s := onlineSnap(c)
		got := s.Result.Winner.String()
		if s.Result.Drawn {
			got = ""
		}
		if !s.Over || got != winner || s.Result.Reason != reason {
			p.t.Fatalf("over %v, result %+v, want %q %q", s.Over, s.Result, winner, reason)
		}
	}
}

func TestWifiXiangqi(t *testing.T) {
	p := newWifiPair(t)
	p.start(xiangqiRoom())
	b := onlineSnap(p.b)
	if b.Players[rules.Red].Name != "松风" || b.Players[rules.Black].Name != "竹影" || b.Players[rules.Black].Avatar != "f" || b.Mode != "friend" {
		t.Fatalf("players %+v", b.Players)
	}

	// Takeback, declined and agreed draws, then mate.
	p.play(mateLine[:3]...)
	p.a.OnlineAsk(online.AskTakeback)
	p.sync()
	if s := onlineSnap(p.b); !s.Asking || s.Pending.Kind != online.AskTakeback {
		t.Fatalf("not asked: %+v", s.Pending)
	}
	p.b.OnlineAnswer(true)
	p.sync()
	if a, b := onlineSnap(p.a), onlineSnap(p.b); len(a.Moves) != 2 || len(b.Moves) != 2 || a.AsksLeft[rules.Red].Takeback != 2 {
		t.Fatalf("takeback: %d, %d moves", len(a.Moves), len(b.Moves))
	}
	p.b.OnlineAsk(online.AskDraw)
	p.sync()
	p.wait(16 * time.Second)
	if s := onlineSnap(p.b); s.Asking || s.Over {
		t.Fatalf("the request did not expire: %+v", s)
	}
	p.play(mateLine[2:]...)
	p.result("red", "checkmate")

	// Both keep the game, and the room is there for another.
	for _, c := range []*Core{p.a, p.b} {
		r := snapOf[record.Snapshot](c)
		if r.Total != 1 || r.Games[0].Source != protocol.SourceFriend || len(r.Games[0].Moves) != len(mateLine) {
			t.Fatalf("records %+v", r)
		}
		if rm := snapOf[room.Snapshot](c).Room; rm == nil || rm.Phase != protocol.PhaseWaiting || rm.Guest.Ready {
			t.Fatalf("room %+v", rm)
		}
	}
	p.again()
	p.a.OnlineAsk(online.AskDraw)
	p.sync()
	p.b.OnlineAnswer(true)
	p.sync()
	p.result("", "draw-agreed")

	// Time runs out on red, who has a minute for the move.
	p.again()
	p.wait(61 * time.Second)
	p.result("black", "timeout")

	// The guest quits: a loss, and out of the room.
	p.again()
	p.b.OnlineLeave()
	p.sync()
	if s := onlineSnap(p.a); !s.Over || s.Result.Reason != "quit" || s.Result.Winner != rules.Red {
		t.Fatalf("host after quit: %+v", s.Result)
	}
	if w, rm := snapOf[Wifi](p.b), snapOf[room.Snapshot](p.a).Room; w.Active || w.Failed != "" || rm == nil || rm.Guest != nil {
		t.Fatalf("after quit: %+v, %+v", w, rm)
	}

	// Another joins, and the host dissolves the room.
	p.b.JoinWifi(snapOf[Wifi](p.a).Addrs, "", false)
	p.sync()
	p.a.CloseRoom()
	p.sync()
	if a, b := snapOf[Wifi](p.a), snapOf[Wifi](p.b); a.Active || b.Active || !slices.Contains(notes(p.rb), note(Toast{"room-closed"})) {
		t.Fatalf("after closing: %+v, %+v, %q", a, b, notes(p.rb))
	}
}

// TestWifiJieqi plays random moves to the end; the online module compares the
// position after each one and checks the deal at the end.
func TestWifiJieqi(t *testing.T) {
	p := newWifiPair(t)
	s := xiangqiRoom()
	s.Game, s.HostSide = "jieqi", "black"
	// What goes over the network never tells the guest the deal or a dark piece it lost.
	fen, hidden := "", 0
	p.net.Tap = func(data []byte) {
		var m struct {
			Type, Fen string
			Step      protocol.Step
			Game      protocol.Game
		}
		json.Unmarshal(data, &m)
		switch m.Type {
		case protocol.TypeGameStart:
			if d := m.Game.Deal; d == nil || d.Commitment == "" || d.Start != nil || d.Salt != nil {
				t.Errorf("deal %+v", d)
			}
			fen = m.Game.Fen
		case protocol.TypeMove:
			if m.Fen == "" {
				return // the guest's request
			}
			before, err := jieqi.ParseFEN(fen)
			mv, _ := rules.ParseMove(m.Step.Move)
			if err != nil {
				t.Error(err)
			} else if c := m.Step.Captured; m.Step.Side == "black" && c != nil && before.IsDark(mv.To) {
				if hidden++; *c != "X" {
					t.Errorf("the guest is told that it lost a dark %s", *c)
				}
			}
			fen = m.Fen
		}
	}
	p.start(s)
	random := rand.New(rand.NewPCG(1, 2))
	// The deals are random: play until the host has taken a dark piece.
	for games := 1; ; games++ {
		for ply := 0; ply < 60 && !onlineSnap(p.a).Over; ply++ {
			c, n := p.mover(), len(onlineSnap(p.a).Moves)
			for _, i := range random.Perm(rules.Squares) {
				c.OnlineTap(rules.Square(i))
				c.Sync()
				b := onlineSnap(c).Board
				if len(b.Targets) == 0 {
					continue
				}
				to := b.Targets[random.IntN(len(b.Targets))]
				for _, sq := range b.Targets { // rather take a piece
					if cell := b.Squares[sq]; cell.Dark || cell.Piece.Kind != rules.NoKind {
						to = sq
					}
				}
				c.OnlineTap(to)
				p.sync()
				if len(onlineSnap(p.a).Moves) > n {
					break
				}
			}
			if len(onlineSnap(p.a).Moves) != n+1 || len(onlineSnap(p.b).Moves) != n+1 {
				t.Fatalf("ply %d not played", ply)
			}
		}
		p.a.OnlineResign()
		p.sync()
		for _, c := range []*Core{p.a, p.b} {
			if s := onlineSnap(c); !s.Final || s.Check != online.CheckPassed {
				t.Fatalf("final %v, check %v", s.Final, s.Check)
			}
			if r := snapOf[record.Snapshot](c); r.Total != 0 {
				t.Fatalf("a jieqi game was recorded: %+v", r)
			}
		}
		if hidden > 0 {
			return
		}
		if games == 10 {
			t.Fatal("the host took no dark piece: the check above saw nothing")
		}
		p.again()
	}
}

func TestWifiConnectionLost(t *testing.T) {
	p := newWifiPair(t)
	p.start(xiangqiRoom())
	p.play(mateLine[:2]...)
	p.wait(10 * time.Second) // on red's clock

	// Back within the minute: neither clock ran, and the game goes on.
	p.net.SetDown(true)
	p.sync()
	a := onlineSnap(p.a)
	if a.Over || a.Clock.Running || a.Online[rules.Black] || a.ForfeitAt[rules.Black] == 0 || a.Board.CanMove {
		t.Fatalf("the host's clocks do not stand: %+v", a.Clock)
	}
	if b := onlineSnap(p.b); !b.Reconnecting {
		t.Fatal("the guest is not reconnecting")
	}
	p.wait(50 * time.Second)
	p.net.SetDown(false)
	p.wait(4 * time.Second)
	for _, c := range []*Core{p.a, p.b} {
		s := onlineSnap(c)
		if !s.Clock.Running || !s.Online[rules.Black] || s.Reconnecting || len(s.Moves) != 2 {
			t.Fatalf("not resumed: %+v", s)
		}
		// 10 s before the loss and at most 4 s after it.
		if left := s.Clock.Deadline - p.clock.Now().UnixMilli(); left < 45_000 || left > 50_000 {
			t.Fatalf("%d ms left for the move", left)
		}
	}
	p.play(mateLine[2])

	// Not back: void on both devices, and nothing recorded.
	p.net.SetDown(true)
	p.wait(62 * time.Second)
	p.result("", protocol.ReasonVoid)
	if w := snapOf[Wifi](p.b); w.Active || w.Failed != protocol.CodeUnavailable {
		t.Fatalf("guest %+v", w)
	}
	for _, c := range []*Core{p.a, p.b} {
		if r := snapOf[record.Snapshot](c); r.Total != 0 {
			t.Fatalf("a void game was recorded: %+v", r)
		}
	}
	// The host's room lets go of the seat a minute later and is open for others.
	p.wait(61 * time.Second)
	if rm := snapOf[room.Snapshot](p.a).Room; rm == nil || rm.Guest != nil {
		t.Fatalf("room %+v", rm)
	}
}

// A phone that leaves the network says nothing; whoever quits meanwhile does not lose.
func TestWifiSilence(t *testing.T) {
	p := newWifiPair(t)
	p.start(xiangqiRoom())
	p.net.SetMute(true)
	p.wait(16 * time.Second)
	if a, b := onlineSnap(p.a), onlineSnap(p.b); a.Online[rules.Black] || !b.Reconnecting {
		t.Fatalf("the loss was not seen: host %v, guest %v", a.Online, b.Reconnecting)
	}
	p.a.OnlineLeave()
	p.b.OnlineLeave()
	p.sync()
	// The host's game is closed, and the room is shown again.
	toRoom := note(Navigate{To: PageRoom, Arg: lan.RoomCode})
	if n := notes(p.ra); onlineSnap(p.a).Active || n[len(n)-1] != toRoom {
		t.Fatalf("host %+v, %q", onlineSnap(p.a), n)
	}
	if r := snapOf[record.Snapshot](p.a); r.Total != 0 {
		t.Fatalf("a void game was recorded: %+v", r)
	}
	if snapOf[Wifi](p.b).Active {
		t.Fatal("the guest is still there")
	}
}

// The end of a game the guest did not hear of is told on its return.
func TestWifiMissedEnd(t *testing.T) {
	p := newWifiPair(t)
	p.start(xiangqiRoom())
	p.net.SetMute(true)
	p.a.OnlineResign()
	p.sync()
	p.wait(16 * time.Second)
	p.net.SetMute(false)
	p.wait(14 * time.Second)
	p.result("black", "resign")
	if rm := snapOf[room.Snapshot](p.b).Room; rm == nil || rm.Phase != protocol.PhaseWaiting {
		t.Fatalf("guest's room %+v", rm)
	}
	p.again()
}

func TestWifiRefusals(t *testing.T) {
	p := newWifiPair(t)
	failed := func(c *Core, want string) {
		t.Helper()
		if w := snapOf[Wifi](c); w.Active || w.Failed != want {
			t.Fatalf("%+v, want %q", w, want)
		}
	}
	for _, a := range []string{"8.8.8.8", "example.com", "", "192.168.0.1:0", "192.168.0.1:17890/x"} {
		p.b.JoinWifi([]string{a}, "", false)
		failed(p.b, protocol.CodeBadMessage)
	}
	p.b.JoinWifi([]string{"192.168.0.77"}, "", false)
	p.sync()
	failed(p.b, protocol.CodeUnavailable)

	p.start(xiangqiRoom())
	addrs := snapOf[Wifi](p.a).Addrs
	third, _ := wifiCore(t, p.net, p.clock, "过客", "k")
	third.JoinWifi(addrs, "", false)
	for range 9 {
		third.Sync()
		p.sync()
	}
	failed(third, protocol.CodeRoomFull)

	// Raw connections: another version, a bad name, rubbish, and one that says nothing.
	raw := func(msgs ...string) (got []string, closed bool) {
		c := p.net.Open("ws://"+addrs[0]+"/ws", platform.SocketEvents{Opened: func() {},
			Message: func(d []byte) { got = append(got, string(d)) }, Closed: func(int) { closed = true }})
		for _, m := range msgs {
			c.Send([]byte(m))
		}
		p.sync()
		p.wait(13 * time.Second)
		return got, closed
	}
	hello := `{"type":"hello","id":"c1","v":1,"token":"t","wifi":%d,"player":{"name":%q}}`
	for _, x := range []struct{ msg, code string }{
		{fmt.Sprintf(hello, lan.Version+1, "甲"), "unsupported-version"},
		{fmt.Sprintf(hello, lan.Version, strings.Repeat("甲", 13)), "bad-message"},
		{fmt.Sprintf(hello, lan.Version, "甲\u202e乙"), "bad-message"},
		{`{"type":"resign","id":"c1"}`, "not-in-room"},
		{`rubbish`, "bad-message"},
	} {
		got, closed := raw(x.msg)
		var e protocol.Error
		if len(got) != 1 || json.Unmarshal([]byte(got[0]), &e) != nil || e.Code != x.code || !closed {
			t.Errorf("%s: %q, closed %v", x.msg, got, closed)
		}
	}
	if a := onlineSnap(p.a); a.Over && a.Result.Reason != "timeout" {
		t.Fatalf("the game was disturbed: %+v", a.Result)
	}
}

// A signed-in host leaves the server for the time of the play.
func TestWifiSuspendsServer(t *testing.T) {
	n, e := mock.NewNetwork(), newAccountEnv()
	n.Server = e.server
	e.http.set("POST /v1/auth/sms/login", testSession(false))
	c := newCore(Platform{Storage: e.storage, Secure: e.secure, Clock: e.clock, Socket: n, Listen: n,
		Login: e.login, App: mock.App{}, URL: "wss://test/ws"}, e.http.do)
	t.Cleanup(c.Close)
	c.LoginSms(testPhone, "123456", false)
	c.Sync()
	if openSockets(e.server) != 1 {
		t.Fatal("not connected to the server")
	}
	c.HostWifi(xiangqiRoom(), "")
	c.Sync()
	if s := snapOf[room.Snapshot](c); openSockets(e.server) != 0 || s.Room == nil || !s.Host {
		t.Fatalf("%d connections to the server, room %+v", openSockets(e.server), s.Room)
	}
	c.CloseRoom()
	c.Sync()
	if openSockets(e.server) != 1 || connState(c) != conn.Ready || snapOf[Wifi](c).Active || snapOf[Link](c).Down {
		t.Fatal("not back on the server")
	}
}

// A host's room is listed nearby as it is now, and gone when it closes.
func TestNearby(t *testing.T) {
	p := newWifiPair(t)
	rooms := func() []lan.Card { return snapOf[Nearby](p.b).Rooms }
	p.b.LookNearby()
	p.b.LookNearby() // does nothing
	p.sync()
	if n := snapOf[Nearby](p.b); !n.Can || len(n.Rooms) != 0 {
		t.Fatalf("%+v", n)
	}
	p.a.HostWifi(xiangqiRoom(), "")
	p.sync()
	if r := rooms(); len(r) != 1 || r[0].Host != (lan.Profile{Name: "松风", Avatar: "m"}) || r[0].Full || r[0].Settings.BaseMs != xiangqiRoom().BaseMs {
		t.Fatalf("%+v", r)
	}
	id := rooms()[0].ID
	changed := xiangqiRoom()
	changed.BaseMs = 300000
	p.a.UpdateRoom(changed)
	p.sync()
	if r := rooms(); len(r) != 1 || r[0].ID != id || r[0].Settings.BaseMs != 300000 {
		t.Fatalf("after a change %+v", r)
	}
	p.b.JoinWifi(rooms()[0].Addrs, "", false)
	p.sync()
	if r := rooms(); len(r) != 1 || !r[0].Full || r[0].Playing {
		t.Fatalf("with a guest %+v", r)
	}
	p.b.SetReady(true)
	p.sync()
	p.a.StartRoom()
	p.sync()
	if r := rooms(); len(r) != 1 || !r[0].Playing {
		t.Fatalf("in a game %+v", r)
	}
	// In the background the friend does not look; the host is shown as away.
	p.b.SetForeground(false)
	p.sync()
	if r := rooms(); len(r) != 0 {
		t.Fatalf("friend in the background: %+v", r)
	}
	p.b.SetForeground(true)
	for _, away := range []bool{true, false} {
		p.a.SetForeground(!away)
		p.sync()
		if r := rooms(); len(r) != 1 || r[0].ID != id || !r[0].Playing || r[0].Away != away {
			t.Fatalf("away %v: %+v", away, r)
		}
	}
	p.b.SetForeground(false)
	p.b.StopNearby()
	p.b.SetForeground(true) // the page is gone
	p.sync()
	if len(rooms()) != 0 {
		t.Fatalf("looks without a page: %+v", rooms())
	}
	p.b.LookNearby()
	p.sync()
	p.b.OnlineLeave()
	p.sync()
	if r := rooms(); len(r) != 1 || r[0].Playing {
		t.Fatalf("after the change: %+v", r)
	}
	p.a.OnlineLeave()
	p.sync()
	p.a.CloseRoom()
	p.sync()
	p.wait(cardOverlap) // of the last change
	if r := rooms(); len(r) != 0 {
		t.Fatalf("closed %+v", r)
	}
	p.b.StopNearby()
	p.net.Denied = true
	p.b.LookNearby()
	p.sync()
	if !snapOf[Nearby](p.b).Denied {
		t.Fatal("not denied")
	}
}

// A room with a password: refused without it and with a wrong one, five of which lock
// it for a while; the way back after a lost connection needs none.
func TestWifiPassword(t *testing.T) {
	p := newWifiPair(t)
	p.a.HostWifi(xiangqiRoom(), "1234")
	p.b.LookNearby()
	p.sync()
	w := snapOf[Wifi](p.a)
	if r := snapOf[Nearby](p.b).Rooms; w.Password != "1234" || len(r) != 1 || !r[0].Locked {
		t.Fatalf("host %+v, listed %+v", w, r)
	}
	try := func(password, want string) {
		t.Helper()
		p.b.JoinWifi(w.Addrs, password, false)
		p.sync()
		if got := snapOf[Wifi](p.b); got.Failed != want || got.Active != (want == "") {
			t.Fatalf("%q: %+v, want %q", password, got, want)
		}
	}
	for range 7 {
		try("", protocol.CodeWrongPassword) // no guess
	}
	for range 4 {
		try("0000", protocol.CodeWrongPassword)
	}
	try("0000", protocol.CodePasswordLock)
	try("1234", protocol.CodePasswordLock)
	p.wait(lan.LockTime)
	try("1234", "")
	if got := snapOf[Wifi](p.b).Password; got != "" {
		t.Errorf("the friend's own password is %q", got)
	}

	// A new password does not touch who sits there, nor the way back.
	p.a.SetWifiPassword("5678")
	p.net.SetDown(true)
	p.sync()
	p.net.SetDown(false)
	p.wait(5 * time.Second)
	if r := snapOf[room.Snapshot](p.a).Room; r == nil || r.Guest == nil || !r.Guest.Online {
		t.Fatalf("not back: %+v", r)
	}
	p.b.LeaveRoom()
	p.sync()
	try("1234", protocol.CodeWrongPassword)
	p.a.SetWifiPassword("")
	p.sync()
	try("", "")
}

// A friend who joins while the host is away waits until the host answers, or gives up.
func TestWifiWaitForHost(t *testing.T) {
	p := newWifiPair(t)
	p.a.HostWifi(xiangqiRoom(), "")
	p.sync()
	addrs := append([]string{"192.168.0.99"}, snapOf[Wifi](p.a).Addrs...)
	p.net.SetDown(true)
	for _, giveUp := range []bool{true, false} {
		p.b.JoinWifi(addrs, "", true)
		p.sync()
		p.wait(2 * time.Minute)
		if w := snapOf[Wifi](p.b); !w.Active || !w.Joining || !w.Waiting {
			t.Fatalf("%+v", w)
		}
		if giveUp {
			p.b.CancelJoinWifi()
			p.wait(10 * time.Second)
			if w := snapOf[Wifi](p.b); w.Active || w.Failed != "" {
				t.Fatalf("given up: %+v", w)
			}
		}
	}
	p.net.SetDown(false)
	p.wait(4 * time.Second)
	if w := snapOf[Wifi](p.b); w.Joining || w.Waiting || snapOf[room.Snapshot](p.b).Room == nil {
		t.Fatalf("not in: %+v", w)
	}
}

// A finished Wi-Fi game stays shown through a log-in, which ends the Wi-Fi
// play, and is then saved to the account as it was played.
func TestWifiGameSavedAfterLogIn(t *testing.T) {
	p := &wifiPair{t: t, net: mock.NewNetwork(), clock: mock.NewClock(time.Unix(1000, 0))}
	p.a, p.ra = wifiCore(t, p.net, p.clock, "松风", "m")
	e := newAccountEnv()
	e.clock = p.clock
	p.b = newCore(Platform{Storage: e.storage, Secure: e.secure, Clock: p.clock, Socket: p.net, Listen: p.net, Nearby: p.net,
		Login: e.login, App: mock.App{}, URL: "wss://test/ws"}, e.http.do)
	t.Cleanup(p.b.Close)
	p.rb = &recorder{}
	p.b.Subscribe(p.rb)
	p.b.SetLocalProfile("竹影", "f")
	p.start(xiangqiRoom())
	p.play("h2e2", "h9g7")
	p.a.OnlineResign()
	p.sync()
	p.result("black", "resign")

	e.http.set("POST /v1/auth/sms/login", testSession(false))
	e.http.set("POST /v1/records", `{"id":"r1","name":"n"}`)
	p.b.LoginSms(testPhone, "123456", false)
	p.sync()
	if w := snapOf[Wifi](p.b); w.Active {
		t.Fatalf("Wi-Fi play goes on: %+v", w)
	}
	if s := onlineSnap(p.b); !s.Active || !s.Final || s.RoomCode != lan.RoomCode || len(s.Moves) != 2 {
		t.Fatalf("the game after the log-in: active %v final %v room %q, %d moves", s.Active, s.Final, s.RoomCode, len(s.Moves))
	}
	p.b.SaveOnlineGame("n")
	p.sync()
	if r := snapOf[record.Snapshot](p.b); r.SavedID != "r1" {
		t.Errorf("saved %q, sent %q", r.SavedID, e.http.sent)
	}
}

// In a Wi-Fi room the host's settings reach the guest: saved as they were the
// guest stays ready and hears nothing; a change takes the ready mark back and
// tells the guest to get ready again.
func TestWifiSettingsChange(t *testing.T) {
	p := newWifiPair(t)
	s := xiangqiRoom()
	p.a.HostWifi(s, "")
	p.sync()
	p.b.JoinWifi(snapOf[Wifi](p.a).Addrs, "", false)
	p.sync()
	p.b.SetReady(true)
	p.sync()
	ready := func() bool {
		a, b := snapOf[room.Snapshot](p.a).Room, snapOf[room.Snapshot](p.b).Room
		if a == nil || b == nil || a.Guest == nil || b.Guest == nil || a.Guest.Ready != b.Guest.Ready || !a.Settings.Same(b.Settings) {
			t.Fatalf("the rooms differ: %+v, %+v", a, b)
		}
		return a.Guest.Ready
	}
	told := func() bool { return slices.Contains(notes(p.rb), note(Toast{room.CodeUpdated})) }
	p.a.UpdateRoom(s)
	p.sync()
	if !ready() || told() {
		t.Fatalf("after saving the settings as they were: ready %v, %q", ready(), notes(p.rb))
	}
	s.BaseMs = 300_000
	p.a.UpdateRoom(s)
	p.sync()
	if ready() || !told() || slices.Contains(notes(p.ra), note(Toast{room.CodeUpdated})) {
		t.Fatalf("after a change: ready %v, guest %q, host %q", ready(), notes(p.rb), notes(p.ra))
	}
	if got := snapOf[room.Snapshot](p.b).Room.Settings.BaseMs; got != 300_000 {
		t.Errorf("the guest's room has %d", got)
	}
}

// A room still announced after it is gone is not listed: its host does not
// answer. Of the rooms announced at one address one is listed. A room whose
// host stops answering after it was listed leaves the list when joining fails.
func TestNearbyRoomsThatAreGone(t *testing.T) {
	p := newWifiPair(t)
	rooms := func() []lan.Card { return snapOf[Nearby](p.b).Rooms }
	card := func(id, at string) map[string]string {
		c := lan.Card{ID: id, Serial: 1, Host: lan.Profile{Name: "松风", Avatar: "m"}, Settings: xiangqiRoom(), Addrs: []string{at}}
		return c.Text()
	}
	p.net.Announce(lan.Port, card("OLD", "192.168.0.99:17890")) // nobody is there
	p.b.LookNearby()
	p.sync()
	if r := rooms(); len(r) != 0 {
		t.Fatalf("a room nobody answers for is listed: %+v", r)
	}

	p.a.HostWifi(xiangqiRoom(), "")
	p.sync()
	at := snapOf[Wifi](p.a).Addrs[0]
	if r := rooms(); len(r) != 1 || r[0].ID == "OLD" {
		t.Fatalf("%+v", r)
	}
	p.net.Announce(lan.Port, card("EARLIER", at)) // what is left of this host's last room
	p.sync()
	if r := rooms(); len(r) != 1 {
		t.Fatalf("two rooms at one address: %+v", r)
	}

	p.net.SetDown(true) // the host is gone and could not say so
	p.b.JoinWifi(rooms()[0].Addrs, "", false)
	p.wait(10 * time.Second)
	if w := snapOf[Wifi](p.b); w.Failed != protocol.CodeUnavailable {
		t.Fatalf("%+v", w)
	}
	if r := rooms(); len(r) != 0 {
		t.Fatalf("still listed after nobody answered: %+v", r)
	}
	// The next search tries them again.
	p.net.SetDown(false)
	p.b.StopNearby()
	p.b.LookNearby()
	p.sync()
	if r := rooms(); len(r) != 1 {
		t.Fatalf("a new search: %+v", r)
	}
}
