package core

import (
	"bytes"
	"errors"
	"time"

	"github.com/nova-digital-tech/xiaoju-clients/core/local"
	"github.com/nova-digital-tech/xiaoju-clients/platform"
)

// The study's draft is written behind the queue, so that a slow disk never
// holds a piece back: a change publishes the study at once, and its draft
// follows. Changes of the position set up are gathered, the other changes, and
// leaving, go at once. One write runs at a time, on a goroutine of its own, and
// of each key only the latest draft waits: no write is lost, none comes after a
// newer one, and nothing queues up.
//
// A draft is in one of these states, which the study's snapshot tells apart:
//
//   - changed: the study differs from what the storage holds (Core.draft is
//     not Core.stored). It waits for the pause, or is handed over at once.
//   - waiting (drafts.want) and being written (drafts.writing, drafts.now).
//   - kept: the write returned without an error, and the study has not changed
//     since (StudySnapshot.Kept). Only then is anything said to be kept.
//   - failed (drafts.failed): the write returned an error and nothing newer
//     waits. It stays in memory, where the study opens on it, and is tried
//     once more whenever a draft is next handed over (a change, leaving, the
//     app put aside, Flush, Close), never by itself.
const (
	draftQuiet = 250 * time.Millisecond // a pause this long in the changes writes them
	draftMost  = time.Second            // changes without a pause wait no longer
)

// keptDraft is a draft to write, and what the home page says of it once written.
type keptDraft struct {
	data []byte
	sum  local.DraftSnapshot
}

// draftWrite is the write under way. err is set before done is closed, for
// Close, which the write's end may no longer reach through the queue.
type draftWrite struct {
	key  string
	k    keptDraft
	done chan struct{}
	err  error
}

// drafts is owned by the queue.
type drafts struct {
	want   map[string]keptDraft // by key: the latest draft waiting to be written
	failed map[string]keptDraft // by key: the latest that could not be written
	now    *draftWrite          // the write under way, nil for none
	idle   []func()             // run once nothing is written or waits
	timer  platform.Timer       // gathers the changes
	since  time.Time            // when the first change gathered was made
	// tell is the study left by CloseStudy with something to go on with: once
	// the storage has it the UI is told so (StudyKept), or that it has not.
	tell *leaving
}

// leaving is what one leaving of the study is to be answered for: this draft
// of this key, left in this session of the account. A write of anything else,
// or one that ends after the account logged out or the study was changed
// again, answers nothing.
type leaving struct {
	key     string
	data    []byte
	stored  []byte // what the storage held when it was left
	account string
	session int
}

// draftSafe is the one test of whether the storage holds the study as it is
// now, for Kept and for what leaving says: the study keeps a draft; the draft
// the storage is known to hold is the study's; no write of this key is under
// way or waits, which could put something else there; and none failed.
func (c *Core) draftSafe() bool {
	d, key := &c.drafts, c.studyKey
	if c.study == nil || key == "" || c.draftFailed || !bytes.Equal(c.draft, c.stored) {
		return false
	}
	_, waits := d.want[key]
	_, failed := d.failed[key]
	return !waits && !failed && !(d.now != nil && d.now.key == key)
}

// answer tells the UI how the leaving of the study ended, if the write just
// ended (key, data, err) is the one it waits for and it is still wanted.
func (c *Core) answer(key string, data []byte, err error) {
	l := c.drafts.tell
	if l == nil || l.key != key {
		return
	}
	c.drafts.tell = nil
	if l.session == c.session && bytes.Equal(l.data, data) {
		c.notify(StudyKept{Account: l.account, Failed: err != nil})
	}
}

// draftKey is where the account signed in keeps its draft of the study.
func (c *Core) draftKey() string { return "study/" + c.me }

// keptStudy is the draft, or a new study when there is none that can be read; err
// says that the storage failed. A draft still on its way to the storage, or
// one it refused, counts: stored is false for those, which the storage does
// not hold.
func (c *Core) keptStudy() (s *local.Study, stored bool, err error) {
	key, d := c.draftKey(), &c.drafts
	var data []byte
	if k, ok := d.want[key]; ok {
		data = k.data
	} else if d.now != nil && d.now.key == key {
		data = d.now.k.data
	} else if k, ok := d.failed[key]; ok {
		data = k.data
	} else {
		stored = true
		data, err = c.p.Storage.Load(key)
	}
	if err == nil {
		if kept, err := local.StudyFrom(data); err == nil {
			return kept, stored, nil
		}
	} else if !errors.Is(err, platform.ErrNotFound) {
		return local.NewStudy(), true, err
	}
	return local.NewStudy(), true, nil
}

// studyChanged publishes the study and sees to its draft: at once, or, for a
// change of the position set up, once the changes pause.
func (c *Core) studyChanged(now bool) {
	if c.studyKey != "" {
		c.draft = c.study.Draft()
		// Changed since it was left and entered again: that leaving is
		// answered by nothing any more.
		if l := c.drafts.tell; l != nil && l.key == c.studyKey && !bytes.Equal(l.data, c.draft) {
			c.drafts.tell = nil
		}
	}
	c.publishStudy()
	d := &c.drafts
	switch {
	case c.studyKey == "":
	case now:
		c.keepDraft()
	case !c.draftSafe():
		t := c.clock.Now()
		if d.since.IsZero() {
			d.since = t
		}
		if d.timer != nil {
			d.timer.Stop()
		}
		d.timer = c.clock.AfterFunc(max(0, min(draftQuiet, draftMost-t.Sub(d.since))), c.keepDraft)
	}
}

// keepDraft hands the study's draft to the writer, unless the storage has it
// or is being given it, and has every draft that failed tried once more.
func (c *Core) keepDraft() {
	d := &c.drafts
	if d.timer != nil {
		d.timer.Stop()
		d.timer = nil
	}
	d.since = time.Time{}
	for key, k := range d.failed {
		if _, newer := d.want[key]; !newer && !(c.study != nil && key == c.studyKey) {
			d.want[key] = k // the open study's own draft is handed over below, as it is now
		}
		delete(d.failed, key)
	}
	if key := c.studyKey; c.study != nil && key != "" {
		writing := d.now != nil && d.now.key == key
		switch {
		case writing && bytes.Equal(d.now.k.data, c.draft):
			delete(d.want, key) // what is being written is the latest again
		case writing || !bytes.Equal(c.draft, c.stored):
			// Also when the study is back at what the storage held: the
			// write under way puts something else there, and this follows it.
			d.want[key] = keptDraft{c.draft, c.study.Summary()}
		default:
			// Changed back to what the storage holds, and nothing on its way.
			delete(d.want, key)
			if c.draftFailed {
				c.draftFailed = false
				c.publishStudy()
			}
		}
	}
	c.writeDrafts()
}

// writeDrafts starts the next write, if none is under way.
func (c *Core) writeDrafts() {
	d := &c.drafts
	if d.now != nil {
		return
	}
	for key, k := range d.want {
		delete(d.want, key)
		w := &draftWrite{key: key, k: k, done: make(chan struct{})}
		d.now = w
		go func() {
			w.err = c.p.Storage.Save(key, k.data)
			close(w.done)
			c.post(func() { c.draftWritten(w) })
		}()
		return
	}
	idle := d.idle
	d.idle = nil
	for _, f := range idle {
		f()
	}
}

// draftWritten takes the end of a write, and goes on with what waits: a
// failure holds back neither a newer draft of its key nor another key's.
func (c *Core) draftWritten(w *draftWrite) {
	d := &c.drafts
	d.now = nil
	key, k := w.key, w.k
	open := c.study != nil && key == c.studyKey
	if w.err == nil {
		if key == c.draftKey() {
			publish(c, k.sum)
		}
		if open {
			c.stored, c.draftFailed = k.data, false
			// The study went back meanwhile to what was stored before, and
			// no pause is awaited: what is stored now is not it.
			if _, newer := d.want[key]; !newer && d.timer == nil && !bytes.Equal(c.draft, c.stored) {
				d.want[key] = keptDraft{c.draft, c.study.Summary()}
			}
		}
	} else {
		// The storage still holds what it held. A draft that waits and is
		// just that needs no write: the study is back where it was kept.
		held := c.stored
		if l := d.tell; !open && l != nil && l.key == key {
			held = l.stored
		}
		if n, newer := d.want[key]; newer && held != nil && (open || d.tell != nil) && bytes.Equal(n.data, held) {
			delete(d.want, key)
			k, w.err = n, nil // nothing of the study as it is now failed
		}
	}
	_, newer := d.want[key]
	if w.err != nil && !newer {
		d.failed[key] = k
		if open {
			c.draftFailed = true
		}
	}
	if !newer { // the last word on this key for now
		data := k.data
		if open {
			data = c.draft
		}
		if open && w.err != nil {
			d.tell = nil // the page is open again and says so itself
		} else {
			c.answer(key, data, w.err)
		}
	}
	if open {
		c.publishStudy()
	}
	c.writeDrafts()
}

// closeDrafts writes what is left before the queue ends: the write under way
// is waited for, whose end no longer comes back to the queue, and what it or
// an earlier one could not write is tried a last time.
func (c *Core) closeDrafts() {
	c.keepDraft()
	d := &c.drafts
	if w := d.now; w != nil {
		<-w.done
		if _, newer := d.want[w.key]; w.err != nil && !newer {
			d.want[w.key] = w.k
		}
		d.now = nil
	}
	for key, k := range d.want {
		_ = c.p.Storage.Save(key, k.data)
	}
}

// Flush hands the study's draft over now and waits until the storage has been
// given it, and every draft that waited, once: for the app about to close.
// Whether it took them is the snapshot's to say.
func (c *Core) Flush() {
	c.post(c.keepDraft)
	c.Sync()
}
