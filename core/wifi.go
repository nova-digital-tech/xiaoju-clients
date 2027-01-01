package core

import (
	"crypto/rand"
	"slices"

	"github.com/nova-digital-tech/xiaoju-clients/core/conn"
	"github.com/nova-digital-tech/xiaoju-clients/core/lan"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/platform"
)

// Wi-Fi play (product doc §4.5): the connection goes to the host's device
// instead of the server, and the friend room, the online game and the pages work
// as in a friend game. A signed-in user's connection to the server is closed
// meanwhile and opened again afterwards.

// Wifi is how Wi-Fi play stands for the pages. The room itself is room.Snapshot.
type Wifi struct {
	Active  bool
	Joining bool // looking for the host
	// Waiting: with Joining, the host was away and did not answer; it is tried again
	// until it does or the user gives up.
	Waiting bool
	// Password is that of the room hosted here, "" for none.
	Password string
	// Addrs are the host's own addresses, for the QR code and for typing.
	Addrs []string
	// Failed is why joining, hosting or the last play ended, a status code:
	// unavailable when the other device was not reached or did not come back,
	// unsupported-version, room-full, wrong-password (also when none was sent),
	// password-lock, bad-message for an address that is none.
	// Empty when it ended by a player's choice.
	Failed string
}

func (w Wifi) Clone() Wifi {
	w.Addrs = slices.Clone(w.Addrs)
	return w
}

type wifi struct {
	me        string // this player's id in the room
	token     string
	joined    bool     // the first handshake is done
	urls      []string // still to be tried while joining
	all       []string // all of them, to begin again when wait is set
	addrs     []string // the host's, as they were given
	wait      bool     // for a host who is away
	waiting   bool     // Wifi.Waiting
	password  string   // of the room, hosted or joined
	room      *lan.Room
	listening platform.Listening // with room, on the host's device
	gone      platform.Timer     // runs while the connection is lost
	// What the host shows the devices nearby: the room's id, the number of the last
	// card, its text, and what takes back that card and the one before; each may be
	// called again.
	id            string
	serial        int64
	text          map[string]string
	unannounce    func()
	unannounceOld func()
}

// HostWifi opens a Wi-Fi room on this device, with a password or "" for none; it ends with Navigate{PageRoom}.
func (c *Core) HostWifi(s protocol.RoomSettings, password string) {
	s.Handicap = slices.Clone(s.Handicap)
	c.post(func() {
		if c.busyForWifi() {
			return
		}
		room, ok := lan.New(c.clock, c.profile(), s)
		if !ok {
			c.notify(Toast{protocol.CodeBadSettings})
			return
		}
		room.SetPassword(password)
		l, err := queuedListener{c, c.p.Listen}.Listen(lan.Port, room.Accept)
		if err != nil {
			publish(c, Wifi{Failed: protocol.CodeUnavailable})
			return
		}
		c.startWifi(&wifi{me: lan.HostID, room: room, listening: l, id: rand.Text(), password: password})
		c.wifiConnect(queuedSocket{c, room}, "")
	})
}

// SetWifiPassword changes the password of the room hosted here; who sits there stays.
func (c *Core) SetWifiPassword(password string) {
	c.post(func() {
		if c.wifi == nil || c.wifi.room == nil {
			return
		}
		c.wifi.password = password
		c.wifi.room.SetPassword(password)
		c.publishWifi()
		c.announce()
	})
}

// JoinWifi joins the room of a host by its addresses, trying one after the other,
// and with wait, for a host who is away, again and again until CancelJoinWifi;
// it ends with Navigate{PageRoom} or with Wifi.Failed.
func (c *Core) JoinWifi(addrs []string, password string, wait bool) {
	var urls []string
	for _, a := range addrs {
		if url, ok := lan.URL(a); ok {
			urls = append(urls, url)
		}
	}
	c.post(func() {
		if c.busyForWifi() {
			return
		}
		if len(urls) == 0 {
			publish(c, Wifi{Failed: protocol.CodeBadMessage})
			return
		}
		c.startWifi(&wifi{me: lan.GuestID, token: rand.Text(), urls: urls[1:], all: urls, addrs: addrs, wait: wait, password: password})
		c.wifiConnect(c.socket, urls[0])
	})
}

// CancelJoinWifi stops looking for the host.
func (c *Core) CancelJoinWifi() {
	c.post(func() {
		if c.wifi != nil && !c.wifi.joined {
			c.endWifi("")
		}
	})
}

// busyForWifi reports whether the user is in something else already, and says so.
func (c *Core) busyForWifi() bool {
	code := ""
	switch {
	case c.wifi != nil || c.room.Code() != "":
		code = protocol.CodeAlreadyInRoom
	case c.onlineLast.Active && !c.onlineLast.Over:
		code = protocol.CodeAlreadyInGame
	case c.match.Waiting():
		code = protocol.CodeAlreadyQueued
	default:
		return false
	}
	c.notify(Toast{code})
	return true
}

func (c *Core) profile() lan.Profile {
	return lan.Profile{Name: c.account.Name(), Avatar: c.account.Avatar()}
}

func (c *Core) startWifi(w *wifi) {
	c.online.Close()
	c.match.Reset()
	c.room.Reset()
	c.wifi = w
	c.setDown(false)
	c.publishWifi()
}

func (c *Core) publishWifi() {
	s := Wifi{Active: true, Joining: !c.wifi.joined, Waiting: !c.wifi.joined && c.wifi.waiting}
	if c.wifi.listening != nil {
		s.Password = c.wifi.password
		s.Addrs = c.wifi.listening.Addrs()
	}
	publish(c, s)
}

func (c *Core) wifiConnect(socket platform.Socket, url string) {
	if c.conn != nil {
		c.conn.Shutdown()
	}
	token := c.wifi.token
	c.conn = conn.New(conn.Config{
		URL: url, Clock: c.clock, Socket: socket, App: c.p.App, Post: c.post,
		Token: func() string { return token },
		Hello: lan.Greeting(c.profile(), c.wifi.password), Ping: lan.Ping, RetryMax: lan.RetryMax,
		Events: conn.Events{Ready: c.wifiReady, Push: c.connPush, Lost: c.wifiLost, Stopped: func(s conn.Stop) { c.wifiGone(s.Code) }},
	})
	c.conn.Start()
}

func (c *Core) wifiReady(ok protocol.HelloOK) {
	if c.wifi.gone != nil {
		c.wifi.gone.Stop()
		c.wifi.gone = nil
	}
	if !c.wifi.joined {
		c.wifi.joined = true
		c.publishWifi()
	}
	c.online.Resumed(ok.Resume)
	c.lobbyResumed(ok)
}

// wifiLost follows a connection lost or, while joining, not made. The module
// tries again by itself; the wait for it ends here, as it does on the host's
// device (lan.AwayLimit).
func (c *Core) wifiLost() {
	w := c.wifi
	switch {
	case w.joined:
		c.online.Offline()
		if w.gone == nil {
			w.gone = c.clock.AfterFunc(lan.AwayLimit, func() { c.wifiGone(protocol.CodeUnavailable) })
		}
	case len(w.urls) > 0:
		url := w.urls[0]
		w.urls = w.urls[1:]
		c.wifiConnect(c.socket, url)
	case w.wait:
		c.conn.Shutdown()
		w.waiting = true
		c.publishWifi()
		w.gone = c.clock.AfterFunc(lan.RetryMax, func() {
			w.urls = w.all[1:]
			c.wifiConnect(c.socket, w.all[0])
		})
	default:
		c.endWifi(protocol.CodeUnavailable)
	}
}

// wifiGone gives the host up. A game in progress ends without a result and stays
// shown; anything else goes back to the friend page.
func (c *Core) wifiGone(code string) {
	playing := c.onlineLast.Active && !c.onlineLast.Over
	joined := c.wifi.joined
	c.online.Void()
	c.endWifi(code)
	if joined && !playing {
		c.notify(Navigate{To: PageFriend})
	}
}

// endWifi ends Wi-Fi play, if any, and goes back to the server.
func (c *Core) endWifi(failed string) {
	w := c.wifi
	if w == nil {
		return
	}
	c.wifi = nil
	if w.gone != nil {
		w.gone.Stop()
	}
	c.room.Reset()
	c.conn.Shutdown()
	c.conn = nil
	if w.room != nil {
		w.listening.Close()
		w.room.Close()
		w.takeBack()
	}
	publish(c, Wifi{Failed: failed})
	if failed == protocol.CodeUnavailable && !w.joined && w.room == nil {
		c.notThere(w.addrs)
	}
	if c.account.Token() != "" {
		c.connect(c.p.URL, c.account.Token)
	}
}
