package native

import (
	"crypto/rand"
	"errors"
	"log"
	"strings"

	"github.com/nova-digital-tech/xiaoju-clients/platform"
	"github.com/nova-digital-tech/xiaoju-clients/platform/native/mdns"
	"github.com/nova-digital-tech/xiaoju-clients/platform/native/nearby"
)

// roomKind is the kind of service of a Wi-Fi room. iOS and macOS only find the
// kinds in NSBonjourServices (mygo.json).
const roomKind = "_xiaoju._tcp"

type finder struct{ d nearby.Discovery }

// NewNearby finds rooms with what the system offers for it (Apple's systems,
// Android) and, where it offers nothing (Windows, Linux), by mDNS spoken here.
// It is nil where neither can be had.
func NewNearby() platform.Nearby {
	d, err := nearby.NewDiscovery()
	switch {
	case err == nil:
		return finder{d}
	case errors.Is(err, errors.ErrUnsupported):
		return spoken{}
	}
	log.Printf("no nearby rooms: %v", err)
	return nil
}

// spoken is Nearby over the package mdns. A network it cannot speak on shows
// no rooms, and a room there is joined by its address.
type spoken struct{}

func (spoken) Announce(port int, text map[string]string) func() {
	stop, err := mdns.Announce(roomKind, strings.ToLower(rand.Text()), port, text)
	if err != nil {
		log.Printf("the room is not announced: %v", err)
		return func() {}
	}
	return stop
}

func (spoken) Browse(found func([]map[string]string), _ func()) func() {
	stop, err := mdns.Browse(roomKind, found)
	if err != nil {
		log.Printf("no rooms are looked for: %v", err)
		found(nil)
		return func() {}
	}
	return stop
}

func (f finder) Announce(port int, text map[string]string) func() {
	// A name of its own: the same one again might still belong to the last.
	c := f.d.Advertise(roomKind, rand.Text(), port, text)
	return func() { _ = c.Close() }
}

func (f finder) Browse(found func([]map[string]string), denied func()) func() {
	c := f.d.Browse(roomKind, found, denied)
	return func() { _ = c.Close() }
}
