package core

import (
	"cmp"
	"maps"
	"slices"
	"time"

	"github.com/nova-digital-tech/xiaoju-clients/core/lan"
	"github.com/nova-digital-tech/xiaoju-clients/platform"
)

// cardOverlap is how long a changed card stays beside the new one, which takes a
// second or two to arrive: the room does not leave the lists in between.
const cardOverlap = 3 * time.Second

// Nearby is the list of the Wi-Fi rooms open in the local network.
type Nearby struct {
	Can    bool // this device can look for rooms and show its own
	Denied bool // the user does not let the app use the local network
	Rooms  []lan.Card
}

func (n Nearby) Clone() Nearby {
	n.Rooms = slices.Clone(n.Rooms)
	for i := range n.Rooms {
		n.Rooms[i].Addrs = slices.Clone(n.Rooms[i].Addrs)
		n.Rooms[i].Settings.Handicap = slices.Clone(n.Rooms[i].Settings.Handicap)
	}
	return n
}

// LookNearby keeps Nearby.Rooms up to date until StopNearby, but for the time the app
// is in the background.
func (c *Core) LookNearby() {
	c.post(func() {
		c.wantNearby = c.p.Nearby != nil
		c.look()
	})
}

// StopNearby ends LookNearby.
func (c *Core) StopNearby() {
	c.post(func() {
		c.wantNearby = false
		c.look()
	})
}

// look starts or stops looking, as the page and the foreground ask for.
func (c *Core) look() {
	on := c.wantNearby && c.foreground
	if on == (c.stopLooking != nil) {
		return
	}
	c.looking++
	if !on {
		c.stopLooking()
		c.stopLooking = nil
		publish(c, Nearby{Can: true}) // what was found may be gone by the next time
		return
	}
	n := c.looking
	c.heard, c.there = nil, map[string]bool{}
	c.stopLooking = c.p.Nearby.Browse(func(texts []map[string]string) {
		c.post(func() {
			if c.looking == n {
				c.heard = rooms(texts)
				c.showNearby()
			}
		})
	}, func() {
		c.post(func() {
			if c.looking == n {
				publish(c, Nearby{Can: true, Denied: true})
			}
		})
	})
}

// showNearby publishes the rooms heard of that are there. A room is announced
// for long after it is gone when its host could not say so, or was not heard:
// a device keeps what it heard for over an hour. So each room is tried once a
// search, and shown once its host has answered; one whose host says it is away
// is shown untried, as that host does not answer. Of the rooms at one address
// one is shown: a host has one room, and whoever joins gets that one.
func (c *Core) showNearby() {
	if c.stopLooking == nil {
		return
	}
	n, at := c.looking, map[string]bool{}
	list := []lan.Card{}
	for _, card := range c.heard {
		there, tried := c.there[card.ID]
		if !tried && !card.Away {
			c.there[card.ID] = false
			c.reach(card.Addrs, func(ok bool) {
				if c.looking == n && ok {
					c.there[card.ID] = true
					c.showNearby()
				}
			})
		}
		if tried && !there || !tried && !card.Away || len(card.Addrs) > 0 && at[card.Addrs[0]] {
			continue
		}
		if len(card.Addrs) > 0 {
			at[card.Addrs[0]] = true
		}
		list = append(list, card)
	}
	// A room more than fits is found by its address; the cap is against a device that floods.
	publish(c, Nearby{Can: true, Rooms: list[:min(len(list), 50)]})
}

// reach tells whether a device answers at one of addrs, by opening a connection
// and closing it.
func (c *Core) reach(addrs []string, done func(bool)) {
	for i, a := range addrs {
		url, ok := lan.URL(a)
		if !ok {
			continue
		}
		var k platform.Conn
		opened := false
		k = c.socket.Open(url, platform.SocketEvents{
			Opened:  func() { opened = true; k.Close() },
			Message: func([]byte) {},
			Closed: func(int) {
				if opened {
					done(true)
				} else {
					c.reach(addrs[i+1:], done)
				}
			},
		})
		return
	}
	done(false)
}

// notThere takes the rooms at addrs out of the list: nobody answered there.
func (c *Core) notThere(addrs []string) {
	for _, card := range c.heard {
		if slices.ContainsFunc(card.Addrs, func(a string) bool { return slices.Contains(addrs, a) }) {
			c.there[card.ID] = false
		}
	}
	c.showNearby()
}

// rooms reads what was announced: each room once, by its newest card, as a host
// shows a change before it takes the old card back.
func rooms(texts []map[string]string) []lan.Card {
	newest := map[string]lan.Card{}
	for _, t := range texts {
		if card, ok := lan.CardOf(t); ok && card.Serial >= newest[card.ID].Serial {
			newest[card.ID] = card
		}
	}
	return slices.SortedFunc(maps.Values(newest), func(a, b lan.Card) int {
		return cmp.Or(cmp.Compare(a.Host.Name, b.Host.Name), cmp.Compare(a.ID, b.ID))
	})
}

// announce shows the room hosted here to the devices nearby, anew when its card changed.
// In the background it says that the host is away: a system may stop the app there,
// but the host may just be telling the friend about the room.
func (c *Core) announce() {
	w := c.wifi
	if c.p.Nearby == nil || w == nil || w.room == nil {
		return
	}
	card := w.room.Card()
	card.ID, card.Serial, card.Addrs, card.Away = w.id, w.serial, w.listening.Addrs(), !c.foreground
	if w.unannounce != nil && maps.Equal(card.Text(), w.text) {
		return
	}
	w.serial++
	card.Serial = w.serial
	w.text = card.Text()
	if w.unannounceOld != nil {
		w.unannounceOld()
	}
	w.unannounceOld = w.unannounce
	w.unannounce = c.p.Nearby.Announce(lan.Port, w.text)
	if w.unannounceOld != nil {
		c.clock.AfterFunc(cardOverlap, w.unannounceOld)
	}
}

// takeBack ends what announce showed.
func (w *wifi) takeBack() {
	for _, f := range []func(){w.unannounceOld, w.unannounce} {
		if f != nil {
			f()
		}
	}
	w.unannounceOld, w.unannounce = nil, nil
}
