package core

import "reflect"

// Listener receives what the core publishes, on the core's goroutine. It must
// not block; the UI hands the values over to its own thread.
type Listener interface {
	// Snapshot receives a module's new snapshot. It is the listener's own
	// copy: changing it changes nothing in the core.
	Snapshot(s any)
	Notify(n Notification)
}

// Subscribe adds l. l first receives the current snapshot of every module
// that has published one, then every later snapshot and notification.
// The returned function removes l.
func (c *Core) Subscribe(l Listener) (unsubscribe func()) {
	var id int
	c.post(func() {
		c.nextID++
		id = c.nextID
		c.listeners[id] = l
		for _, s := range c.snaps {
			l.Snapshot(s.clone())
		}
	})
	return func() { c.post(func() { delete(c.listeners, id) }) }
}

// Cloner is a snapshot: Clone returns a deep copy that shares nothing mutable.
type Cloner[T any] interface{ Clone() T }

type snap struct {
	typ   reflect.Type
	clone func() any
}

// publish records s as the current snapshot of its type and sends each
// listener its own copy. Call it on the queue.
func publish[T Cloner[T]](c *Core, s T) {
	kept := s.Clone()
	sn := snap{reflect.TypeFor[T](), func() any { return kept.Clone() }}
	found := false
	for i := range c.snaps {
		if c.snaps[i].typ == sn.typ {
			c.snaps[i], found = sn, true
		}
	}
	if !found {
		c.snaps = append(c.snaps, sn)
	}
	for _, id := range c.listenerIDs() {
		c.listeners[id].Snapshot(sn.clone())
	}
}

// notify sends n to every listener. Call it on the queue.
func (c *Core) notify(n Notification) {
	if t, ok := n.(Toast); ok && isTooOld(t.Code) {
		c.tooOld() // the update dialog says it, not a toast
		return
	}
	for _, id := range c.listenerIDs() {
		c.listeners[id].Notify(n)
	}
}

// listenerIDs returns the listener ids in subscription order.
func (c *Core) listenerIDs() []int {
	ids := make([]int, 0, len(c.listeners))
	for id := 1; id <= c.nextID; id++ {
		if _, ok := c.listeners[id]; ok {
			ids = append(ids, id)
		}
	}
	return ids
}
