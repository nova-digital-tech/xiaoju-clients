// Package lan is the host's side of Wi-Fi play (product doc §4.5): one room for
// two players on the host's own device, which judges, times and deals its games
// in place of the server. It speaks the server's protocol (spec/ws.md §2, §4–§6,
// §8), so both players' connection, friend room and online game modules work as
// they do with the server. The host's connect to it in memory, through Open; the
// invited player's over Wi-Fi, through Accept.
//
// What differs from the server: hello also carries the player and the version of
// Wi-Fi play (Hello) and seats the player at once; there is no chat; and when the
// invited player's connection is lost, both clocks stand, and after a minute the
// game is void, whoever was to move.
//
// All methods and callbacks run on the core's queue.
package lan

import (
	"encoding/json"
	"math/rand/v2"
	"net/netip"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/nova-digital-tech/xiaoju-clients/core/conn"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/platform"
)

// Version is the version of Wi-Fi play. Two devices play only when theirs are the
// same: raise it whenever an older app could no longer follow or judge a game.
const Version = 1

// Port is where a host listens unless it is taken, and where an address typed
// without a port is looked for.
const Port = 17890

// RoomCode stands for the room number, which a Wi-Fi room does not have.
const RoomCode = "wifi"

// The ids of the two players.
const (
	HostID  = "host"
	GuestID = "guest"
)

// Timings. A phone that leaves the network says nothing, so both sides ask often.
const (
	Ping     = 5 * time.Second // conn.Config.Ping of both players
	RetryMax = 3 * time.Second // conn.Config.RetryMax of both players
	// AwayLimit is how long a lost connection may take to come back.
	AwayLimit = time.Minute
	silence   = 12 * time.Second // without any message the connection counts as lost
)

// maxPeers bounds the connections that others in the network can hold open.
const maxPeers = 8

const maxName = 12 // characters, as the server allows

// Profile is what the players see of each other.
type Profile struct {
	Name   string `json:"name"`
	Avatar string `json:"avatar"` // a preset code; empty for any other avatar
}

// Hello is the hello of Wi-Fi play. Its token is a secret the player made up on
// joining, by which it gets its own seat back after a lost connection.
type Hello struct {
	protocol.Hello
	Wifi   int     `json:"wifi"`
	Player Profile `json:"player"`
	// Password is the room's; only needed to take the seat. It is sent in the clear:
	// it keeps out strangers of the same network, not somebody who listens in.
	Password string `json:"password,omitempty"`
}

// Greeting is conn.Config.Hello for a player.
func Greeting(p Profile, password string) func(protocol.Hello) conn.Request {
	return func(h protocol.Hello) conn.Request {
		return &Hello{Hello: h, Wifi: Version, Player: preset(p), Password: password}
	}
}

// URL is the connection address for an address shown by a host, "ip" or "ip:port".
// ok is false for anything that is not in a local network.
func URL(addr string) (url string, ok bool) {
	ap, err := netip.ParseAddrPort(addr)
	if err != nil {
		ip, err := netip.ParseAddr(addr)
		if err != nil {
			return "", false
		}
		ap = netip.AddrPortFrom(ip, Port)
	}
	if ip := ap.Addr(); !ip.IsPrivate() && !ip.IsLinkLocalUnicast() && !ip.IsLoopback() || ap.Port() == 0 {
		return "", false
	}
	return "ws://" + ap.String() + "/ws", true
}

// Addrs are the host's addresses in what was scanned or typed: one, or several
// apart by commas as a room's QR code holds them. A Chinese keyboard's marks count
// as the plain ones. What is no address of a local network is left out.
func Addrs(text string) (found []string) {
	text = strings.NewReplacer("：", ":", "。", ".", "，", ",").Replace(text)
	for _, a := range strings.FieldsFunc(text, func(r rune) bool { return r == ',' || unicode.IsSpace(r) }) {
		if _, ok := URL(a); ok {
			found = append(found, a)
		}
	}
	return found
}

// Invite is what a room's QR code holds: its addresses and, after a #, its password.
// 复制地址 copies it without the password.
func Invite(addrs []string, password string) string {
	if text := strings.Join(addrs, ","); password == "" || text == "" {
		return text
	} else {
		return text + "#" + password
	}
}

// Invited reads what Invite wrote, or an address typed.
func Invited(text string) (addrs []string, password string) {
	text, password, _ = strings.Cut(text, "#")
	return Addrs(text), password
}

// PasswordLen is how many digits a room's password has.
const PasswordLen = 4

// After maxWrong wrong passwords in a row, from whomever, none is taken for LockTime.
const (
	maxWrong = 5
	LockTime = 30 * time.Second
)

// SetPassword asks those who come from now on for password; "" lets everybody in.
func (r *Room) SetPassword(password string) { r.password, r.wrong, r.lockedUntil = password, 0, 0 }

// refuses is the code by which password does not open the room, "" when it does.
func (r *Room) refuses(password string) string {
	switch {
	case r.password == "":
		return ""
	case r.now() < r.lockedUntil:
		return protocol.CodePasswordLock
	case password == r.password:
		r.wrong = 0
		return ""
	case password == "": // not a guess: the player did not know that there is one
		return protocol.CodeWrongPassword
	}
	if r.wrong++; r.wrong >= maxWrong {
		r.wrong, r.lockedUntil = 0, r.now()+LockTime.Milliseconds()
		return protocol.CodePasswordLock
	}
	return protocol.CodeWrongPassword
}

// preset drops an avatar that is not a preset code: the address of a picture is of
// no use without the internet, and one from a stranger is not to be opened.
func preset(p Profile) Profile {
	if len(p.Avatar) != 1 {
		p.Avatar = ""
	}
	return p
}

func (p Profile) valid() bool {
	n := utf8.RuneCountInString(p.Name)
	return n > 0 && n <= maxName && strings.TrimSpace(p.Name) == p.Name &&
		!strings.ContainsFunc(p.Name, func(r rune) bool {
			return unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || r == utf8.RuneError
		})
}

func (p Profile) player(id string) protocol.Player {
	out := protocol.Player{ID: id, Name: p.Name}
	if a := preset(p).Avatar; a != "" {
		out.Avatar = &a
	}
	return out
}

// Room is the host's room.
type Room struct {
	clock    platform.Clock
	start    time.Time // now counts from it, so a change of the device's time moves no deadline
	settings protocol.RoomSettings
	host     *seat
	guest    *seat // nil while nobody sits there
	game     *game // the game in progress or the last one; nil before the first
	peers    []*peer
	timer    platform.Timer
	at       int64 // the time of the event being handled; 0 between events
	closed   bool

	password    string // "" for none
	wrong       int    // passwords tried in a row that were not it
	lockedUntil int64
}

// seat is a player's place in the room.
type seat struct {
	player protocol.Player
	token  string
	p      *peer // nil while the connection is lost
	ready  bool
	// awayUntil is when a guest whose connection is lost outside a game loses the seat.
	awayUntil int64
	// missed: the last game ended and nothing has been heard from the player since.
	missed bool
}

func (s *seat) send(m any) {
	if s.p != nil {
		s.p.send(m)
	}
}

// peer is one connection.
type peer struct {
	c     platform.Conn
	local bool // the host's own
	seat  *seat
	quiet platform.Timer // the end of a connection that says nothing
}

func (p *peer) send(m any) {
	if data, err := json.Marshal(m); err == nil {
		_ = p.c.Send(data) // a connection that takes nothing is reported by Closed or by its silence
	}
}

func (p *peer) fail(id, code string) {
	p.send(&protocol.Error{Head: protocol.Head{Type: protocol.TypeError, Re: id}, Code: code, Params: map[string]any{}, Message: code})
}

// request is a message of a seated player; it gets exactly one reply.
type request struct {
	s  *seat
	id string
}

func (q *request) fail(code string) { q.s.p.fail(q.id, code) }

// New makes a room with the host in it. It reports false for settings no game can start with.
func New(clock platform.Clock, host Profile, s protocol.RoomSettings) (*Room, bool) {
	r := &Room{clock: clock, start: clock.Now(), host: &seat{player: host.player(HostID)}}
	return r, r.set(s)
}

func (r *Room) set(s protocol.RoomSettings) bool {
	if _, err := newGame(s, true, 0); err != nil {
		return false
	}
	s.Handicap = append([]string{}, s.Handicap...)
	r.settings = s
	return true
}

func (r *Room) now() int64 {
	if r.at != 0 {
		return r.at
	}
	return r.start.UnixMilli() + r.clock.Now().Sub(r.start).Milliseconds()
}

// event runs f at one time throughout, so that a move and the deadline it met
// agree, after what had come due before it.
func (r *Room) event(f func()) {
	if r.at != 0 { // inside another
		f()
		return
	}
	r.at = r.now()
	r.due()
	f()
	r.schedule()
	r.at = 0
}

// Open is platform.Socket for the host's own connection, in memory. The core puts
// the callbacks on its queue, so none runs inside a call.
func (r *Room) Open(_ string, ev platform.SocketEvents) platform.Conn {
	out := &memory{ev: ev}
	p := &peer{c: out, local: true}
	in := r.serve(p)
	ev.Opened()
	return &memory{ev: in, other: out}
}

// memory is one end of the connection in memory; other is set on the client's.
type memory struct {
	ev     platform.SocketEvents
	other  *memory
	closed bool
}

func (m *memory) Send(data []byte) error { m.ev.Message(data); return nil }
func (m *memory) Close() {
	if m.closed {
		return
	}
	m.closed = true
	m.ev.Closed(0)
	if m.other != nil {
		m.other.Close()
	}
}

// Accept takes a connection from the network (platform.Listener).
func (r *Room) Accept(c platform.Conn) platform.SocketEvents {
	if r.closed || len(r.peers) >= maxPeers {
		c.Close()
		return platform.SocketEvents{Message: func([]byte) {}, Closed: func(int) {}}
	}
	return r.serve(&peer{c: c})
}

func (r *Room) serve(p *peer) platform.SocketEvents {
	r.peers = append(r.peers, p)
	r.heard(p)
	return platform.SocketEvents{
		Message: func(data []byte) {
			if slices.Contains(r.peers, p) {
				r.event(func() { r.message(p, data) })
			}
		},
		Closed: func(int) { r.drop(p) },
	}
}

// heard restarts the wait for a word from p.
func (r *Room) heard(p *peer) {
	if p.local {
		return
	}
	if p.quiet != nil {
		p.quiet.Stop()
	}
	p.quiet = r.clock.AfterFunc(silence, func() { r.drop(p) })
}

// drop ends p. The seat of the player it belonged to is kept for AwayLimit, in a
// game with both clocks standing.
func (r *Room) drop(p *peer) { r.event(func() { r.dropped(p) }) }

func (r *Room) dropped(p *peer) {
	i := slices.Index(r.peers, p)
	if i < 0 {
		return
	}
	r.peers = slices.Delete(r.peers, i, i+1)
	if p.quiet != nil {
		p.quiet.Stop()
	}
	p.c.Close()
	s := p.seat
	if p.seat = nil; s == nil || s.p != p {
		return
	}
	s.p = nil
	if s != r.guest || r.closed {
		return
	}
	if r.playing() {
		r.pause()
	} else {
		s.awayUntil = r.now() + AwayLimit.Milliseconds()
		r.changed(nil)
	}
}

// Close ends the room and every connection. The players are not told: the host
// dissolves the room with close-room first.
func (r *Room) Close() {
	r.closed = true
	for _, p := range slices.Clone(r.peers) {
		r.drop(p)
	}
	if r.timer != nil {
		r.timer.Stop()
	}
}

func (r *Room) message(p *peer, data []byte) {
	r.heard(p)
	var h protocol.Head
	if json.Unmarshal(data, &h) != nil || h.Type == "" || h.ID == "" {
		p.fail(h.ID, protocol.CodeBadMessage)
		return
	}
	if h.Type == protocol.TypeHello && p.seat == nil {
		r.hello(p, data)
	} else if p.seat == nil {
		p.fail(h.ID, protocol.CodeNotInRoom)
	} else {
		p.seat.missed = false
		r.request(&request{p.seat, h.ID}, h.Type, data)
	}
}

// hello seats a player: the host, one who comes back, or a guest while the seat is free.
func (r *Room) hello(p *peer, data []byte) {
	var h Hello
	if json.Unmarshal(data, &h) != nil {
		p.fail(h.ID, protocol.CodeBadMessage)
		return
	}
	if h.V != protocol.Version || h.Wifi != Version {
		p.fail(h.ID, protocol.CodeUnsupportedVersion)
		return
	}
	s := r.host
	back := false // to a game whose clocks stand
	if !p.local {
		if h.Token == "" || !h.Player.valid() {
			p.fail(h.ID, protocol.CodeBadMessage)
			return
		}
		if r.guest == nil {
			if code := r.refuses(h.Password); code != "" {
				p.fail(h.ID, code)
				return
			}
			r.guest = &seat{player: h.Player.player(GuestID), token: h.Token}
		}
		if s = r.guest; s.token != h.Token {
			p.fail(h.ID, protocol.CodeRoomFull)
			return
		}
		back = s.p == nil && r.playing()
	}
	old := s.p
	s.p, p.seat, s.awayUntil = p, s, 0
	if old != nil { // one whose end was not seen
		old.seat = nil
		r.drop(old)
	}
	resume := protocol.ResumeRoom
	if r.playing() || s.missed {
		resume = protocol.ResumeGame
	}
	if back {
		r.game.resume(r.now())
	}
	s.send(&protocol.HelloOK{Head: protocol.Head{Type: protocol.TypeHelloOK, Re: h.ID}, V: protocol.Version,
		Now: r.now(), Account: protocol.Account{ID: s.player.ID}, Resume: resume})
	if resume == protocol.ResumeGame {
		r.sendGame(s, "")
	}
	if s.missed {
		s.missed = false
		s.send(r.game.endMsg(protocol.Head{Type: protocol.TypeGameEnd}))
	}
	if back {
		// The other player's clock goes on too.
		r.sendGame(r.host, "")
		r.host.send(&protocol.Presence{Head: protocol.Head{Type: protocol.TypePresence}, Side: r.side(s).String(), Online: true})
	}
	if !r.playing() {
		r.changed(nil)
	}
}

func (r *Room) playing() bool { return r.game != nil && !r.game.status().Over }

func (r *Room) seats() []*seat {
	if r.guest == nil {
		return []*seat{r.host}
	}
	return []*seat{r.host, r.guest}
}

// tell sends a message to both players; to the one whose request q is, as its reply.
func (r *Room) tell(q *request, typ string, msg func(s *seat, h protocol.Head) any) {
	for _, s := range r.seats() {
		h := protocol.Head{Type: typ}
		if q != nil && q.s == s {
			h.Re = q.id
		}
		s.send(msg(s, h))
	}
}

// changed tells both players how the room is now.
func (r *Room) changed(q *request) {
	r.tell(q, protocol.TypeRoom, func(_ *seat, h protocol.Head) any { return &protocol.RoomMsg{Head: h, Room: r.view()} })
}

func (r *Room) view() protocol.Room {
	v := protocol.Room{Code: RoomCode, Phase: protocol.PhaseWaiting, Settings: r.settings,
		Host: protocol.RoomHost{Player: r.host.player, Online: true}}
	if r.playing() {
		v.Phase = protocol.PhasePlaying
	}
	if g := r.guest; g != nil {
		v.Guest = &protocol.RoomGuest{Player: g.player, Online: g.p != nil, Ready: g.ready}
	}
	return v
}

func head(_ *seat, h protocol.Head) any { return &h }

// request carries out a request of a seated player (ws.md 4.2, 5, 6).
func (r *Room) request(q *request, typ string, data []byte) {
	host, waiting := q.s == r.host, !r.playing()
	switch typ {
	case protocol.TypePing:
		q.s.send(&protocol.Pong{Head: protocol.Head{Type: protocol.TypePong, Re: q.id}, Now: r.now()})
	case protocol.TypeReady, protocol.TypeLeaveRoom:
		var m protocol.Ready
		switch {
		case host:
			q.fail(protocol.CodeNotGuest)
		case !waiting:
			q.fail(protocol.CodeRoomPlaying)
		case json.Unmarshal(data, &m) != nil:
			q.fail(protocol.CodeBadMessage)
		case typ == protocol.TypeReady:
			r.guest.ready = m.Ready
			r.changed(q)
		default:
			q.s.send(&protocol.Head{Type: protocol.TypeRoomLeft, Re: q.id})
			r.removeGuest()
			r.changed(nil)
		}
	case protocol.TypeUpdateRoom, protocol.TypeStartRoom, protocol.TypeCloseRoom:
		var m protocol.UpdateRoom
		switch {
		case !host:
			q.fail(protocol.CodeNotHost)
		case !waiting:
			q.fail(protocol.CodeRoomPlaying)
		case typ == protocol.TypeCloseRoom:
			r.tell(q, protocol.TypeRoomClosed, head)
			r.removeGuest()
		case typ == protocol.TypeStartRoom:
			r.startGame(q)
		case json.Unmarshal(data, &m) != nil:
			q.fail(protocol.CodeBadSettings)
		default:
			// Only a change of the game takes the guest's ready mark back.
			same := r.settings.Same(m.Settings)
			if !r.set(m.Settings) {
				q.fail(protocol.CodeBadSettings)
				break
			}
			if r.guest != nil && !same {
				r.guest.ready = false
			}
			r.changed(q)
		}
	case protocol.TypeCreateRoom, protocol.TypeJoinRoom:
		q.fail(protocol.CodeAlreadyInRoom)
	case protocol.TypeChat, protocol.TypeMuteChat:
		q.fail(protocol.CodeChatNotAllowed)
	default:
		r.gameRequest(q, typ, data)
	}
}

func (r *Room) removeGuest() {
	if g := r.guest; g != nil {
		if g.p != nil {
			g.p.seat = nil
		}
		r.guest = nil
	}
}

func (r *Room) startGame(q *request) {
	if r.guest == nil || !r.guest.ready || r.guest.p == nil {
		q.fail(protocol.CodeNotReady)
		return
	}
	hostRed := r.settings.HostSide == "red" || r.settings.HostSide == "random" && rand.IntN(2) == 0
	g, err := newGame(r.settings, hostRed, r.now())
	if err != nil { // checked when the settings were set
		q.fail(protocol.CodeUnavailable)
		return
	}
	g.players = protocol.BySide[protocol.Player]{Red: r.host.player, Black: r.guest.player}
	if !hostRed {
		g.players = protocol.BySide[protocol.Player]{Red: r.guest.player, Black: r.host.player}
	}
	r.game, r.guest.ready = g, false
	r.host.missed, r.guest.missed = false, false
	r.tell(q, protocol.TypeGameStart, func(s *seat, h protocol.Head) any {
		return &protocol.GameMsg{Head: h, Game: g.view(r.side(s), r.now())}
	})
}

// schedule points the one timer at what comes due first.
func (r *Room) schedule() {
	if r.timer != nil {
		r.timer.Stop()
		r.timer = nil
	}
	if r.closed {
		return
	}
	at := int64(0)
	if r.playing() {
		at = r.game.next(r.now())
	} else if r.guest != nil {
		at = r.guest.awayUntil
	}
	if at != 0 {
		r.timer = r.clock.AfterFunc(time.Duration(max(at-r.now(), 0))*time.Millisecond, func() { r.event(func() {}) })
	}
}

// due applies what has come due.
func (r *Room) due() {
	now := r.now()
	if r.playing() {
		r.gameDue(now)
	} else if g := r.guest; g != nil && g.awayUntil != 0 && now >= g.awayUntil {
		r.removeGuest()
		r.changed(nil)
	}
}

var _ platform.Socket = (*Room)(nil)
