package native

import (
	"crypto/rand"
	"errors"
	"log"

	"github.com/nova-digital-tech/xiaoju-clients/platform"
	"github.com/nova-digital-tech/xiaoju-clients/platform/native/nearby"
)

// roomKind is the kind of service of a Wi-Fi room. iOS and macOS only find the
// kinds in NSBonjourServices (mygo.json).
const roomKind = "_xiaoju._tcp"

type finder struct{ d nearby.Discovery }

// NewNearby is nil where rooms cannot be announced or found.
// shortcut: not on Windows and Linux; until a package is chosen for them a room there is joined by its address.
func NewNearby() platform.Nearby {
	d, err := nearby.NewDiscovery()
	if err != nil {
		if !errors.Is(err, errors.ErrUnsupported) {
			log.Printf("no nearby rooms: %v", err)
		}
		return nil
	}
	return finder{d}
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
