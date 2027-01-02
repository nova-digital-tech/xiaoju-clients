package core

import (
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nova-digital-tech/xiaoju-clients/core/local"
	"github.com/nova-digital-tech/xiaoju-clients/platform"
	"github.com/nova-digital-tech/xiaoju-clients/platform/mock"
	"github.com/nova-digital-tech/xiaoju-core/rules"
)

// pause lets the changes of the position made so far be written.
func pause(c *Core, clk *mock.Clock) {
	c.Sync()
	clk.Advance(draftQuiet)
	c.Sync()
}

// slowStorage counts the drafts saved, and holds each save while held.
type slowStorage struct {
	platform.Storage
	mu      sync.Mutex
	drafts  []string      // every draft saved, in order
	held    chan struct{} // a save waits for it; nil lets it through
	started chan struct{} // told of each save that waits
	err     error
	failKey string  // the only key err is for, "" for every one
	errs    []error // the errors of the next saves, before err
}

func (s *slowStorage) Save(key string, data []byte) error {
	if key != "study/u_1" && key != "study/u_2" {
		return s.Storage.Save(key, data)
	}
	s.mu.Lock()
	s.drafts = append(s.drafts, key+"="+string(data))
	held := s.held
	s.mu.Unlock()
	if held != nil {
		s.started <- struct{}{}
		<-held
	}
	s.mu.Lock() // what it answers is decided when it is let go
	err := s.err
	if s.failKey != "" && key != s.failKey {
		err = nil
	}
	if len(s.errs) > 0 {
		err, s.errs = s.errs[0], s.errs[1:]
	}
	s.mu.Unlock()
	if err != nil {
		return err
	}
	return s.Storage.Save(key, data)
}

func (s *slowStorage) hold() {
	s.mu.Lock()
	s.held, s.started = make(chan struct{}), make(chan struct{}, 100)
	s.mu.Unlock()
}

func (s *slowStorage) release() {
	s.mu.Lock()
	close(s.held)
	s.held = nil
	s.mu.Unlock()
}

func (s *slowStorage) fail(err error) {
	s.mu.Lock()
	s.err = err
	s.mu.Unlock()
}

func (s *slowStorage) saves() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.drafts)
}

// draftCore is a core signed in as u_1 with the study open, on slow storage.
func draftCore(t testing.TB) (*Core, *accountEnv, *slowStorage) {
	t.Helper()
	e := newAccountEnv()
	c, _ := e.start(t)
	st := &slowStorage{Storage: e.storage}
	c.post(func() { c.p.Storage = st })
	smsLogin(e, c, "u_1")
	c.OpenStudy()
	c.Sync()
	return c, e, st
}

// seen is the study as published, read without waiting for a write to end.
func seen(c *Core) local.StudySnapshot {
	ch := make(chan local.StudySnapshot, 1)
	c.post(func() {
		var s local.StudySnapshot
		for _, sn := range c.snaps {
			if v, ok := sn.clone().(local.StudySnapshot); ok {
				s = v
			}
		}
		ch <- s
	})
	return <-ch
}

var redPawn = rules.Piece{Kind: rules.Pawn, Color: rules.Red}

// pawnAt is where the i-th red pawn of these tests goes.
func pawnAt(i int) rules.Square { return rules.NewSquare(2*i, 5) }

// The board never waits for the storage: with a save held, pieces go on being
// placed and shown; the saves that follow are one, of the latest position.
func TestDraftSlowStorage(t *testing.T) {
	c, e, st := draftCore(t)
	st.hold()
	c.StudyPlace(redPawn, pawnAt(0))
	if s := seen(c); s.Editor.Squares[pawnAt(0)] != redPawn {
		t.Fatal("the piece waits for the draft")
	}
	c.Flush0()
	<-st.started // the first save is under way, and stays so
	for i := 1; i < 5; i++ {
		c.StudyPlace(redPawn, pawnAt(i))
		if s := seen(c); s.Editor.Squares[pawnAt(i)] != redPawn || s.Editor.Remaining[rules.Red][rules.Pawn] != 4-i {
			t.Fatalf("pawn %d behind a held save: %v left", i, s.Editor.Remaining[rules.Red][rules.Pawn])
		}
		c.Flush0() // each is handed over; none starts a second write
	}
	if n := st.saves(); n != 1 {
		t.Fatalf("%d saves under way or done, want the one held", n)
	}
	// Leaving and coming back finds the latest, still not on the disk.
	c.CloseStudy()
	c.OpenStudy()
	if s := seen(c); !s.Restored || s.Editor.Remaining[rules.Red][rules.Pawn] != 0 {
		t.Fatalf("reopened behind a held save: %+v", s.Editor.Remaining)
	}
	st.release()
	c.Sync()
	if n := st.saves(); n != 2 {
		t.Errorf("%d saves, want the held one and one of the rest", n)
	}
	data, err := e.storage.Load("study/u_1")
	kept, err2 := local.StudyFrom(data)
	if err != nil || err2 != nil || kept.Snapshot().Editor.Squares != seen(c).Editor.Squares {
		t.Errorf("the storage does not hold the latest position: %v %v", err, err2)
	}
	if d := snapOf[local.DraftSnapshot](c); !d.Kept {
		t.Errorf("the home page says %+v", d)
	}
}

// Flush0 hands the draft over without waiting for its write.
func (c *Core) Flush0() {
	ch := make(chan struct{})
	c.post(func() { c.keepDraft(); close(ch) })
	<-ch
}

// Changes in quick succession are one save, after a pause; without a pause
// they are still saved from time to time; and nothing unchanged is saved.
func TestDraftGathered(t *testing.T) {
	for _, n := range []int{10, 20} {
		c, e, st := draftCore(t)
		c.StudyStandard()
		c.StudyClear()
		pause(c, e.clock)
		was := st.saves()
		for i := range n { // a piece every 50 ms, moved along the river
			if i < 5 {
				c.StudyPlace(redPawn, pawnAt(i))
			} else {
				c.StudyMove(pawnAt(i%5), rules.NewSquare(2*(i%5), 6+(i/5)%2))
				c.StudyMove(rules.NewSquare(2*(i%5), 6+(i/5)%2), pawnAt(i%5))
				c.StudyPlace(rules.Piece{Kind: rules.Rook, Color: rules.Black}, rules.NewSquare(i%9, 8))
				c.StudyRemove(rules.NewSquare(i%9, 8))
				c.StudySetSide(rules.Color(i % 2))
			}
			c.Sync()
			e.clock.Advance(50 * time.Millisecond)
		}
		pause(c, e.clock)
		got := st.saves() - was
		t.Logf("%d changes 50 ms apart: %d saves", n, got)
		if most := 1 + n*50/int(draftMost/time.Millisecond); got < 1 || got > most {
			t.Errorf("%d changes: %d saves, want 1 to %d", n, got, most)
		}
		was = st.saves()
		c.StudyUndo()
		c.StudySetSide(seen(c).Editor.Side)
		pause(c, e.clock)
		c.StudyPlace(redPawn, pawnAt(0)) // taken: nothing changes
		pause(c, e.clock)
		c.Flush()
		c.SetForeground(false)
		c.Sync()
		if got := st.saves() - was; got != 1 {
			t.Errorf("%d saves after one change and several that change nothing", got)
		}
	}
}

// Changes that never pause are still written about once a second, each time
// the position as it then is.
func TestDraftLongEditing(t *testing.T) {
	c, e, st := draftCore(t)
	at := func(n int) rules.Square { return rules.NewSquare(n%9, 1+n/9) }
	c.StudyPlace(rules.Piece{Kind: rules.Rook, Color: rules.Red}, at(0))
	for i := range 40 { // four seconds, a change every 100 ms
		c.StudyMove(at(i), at(i+1))
		c.Sync()
		e.clock.Advance(100 * time.Millisecond)
		c.Sync()
		if n, least := st.saves(), (i+1)/10; n < least || n > least+1 {
			t.Fatalf("after %d ms of changes: %d saves", (i+1)*100, n)
		}
	}
}

// The last change is written when the study is left, the app put aside or
// closed, without waiting for the pause.
func TestDraftWrittenOnLeaving(t *testing.T) {
	kept := func(e *accountEnv) bool {
		data, _ := e.storage.Load("study/u_1")
		s, err := local.StudyFrom(data)
		return err == nil && s.Snapshot().Editor.Squares[pawnAt(2)] == redPawn
	}
	for name, leave := range map[string]func(*Core){
		"closing the study": func(c *Core) { c.CloseStudy(); c.Sync() },
		"starting the game": func(c *Core) { c.StudyStart(); c.Sync() },
		"the background":    func(c *Core) { c.SetForeground(false); c.Sync() },
		"Flush":             (*Core).Flush,
		"logging out":       func(c *Core) { c.Logout(); c.Sync() },
		"closing the core":  func(c *Core) { c.Close(); <-c.done },
	} {
		c, e, _ := draftCore(t)
		c.StudyPlace(redPawn, pawnAt(2)) // between the kings, so that a game can start
		c.Sync()
		if kept(e) {
			t.Fatalf("%s: written before any pause", name)
		}
		leave(c)
		if !kept(e) {
			t.Errorf("%s: the last change is not written", name)
		}
	}
	// A core closed with a save held waits for it, and writes what came after.
	c, e, st := draftCore(t)
	c.StudyStandard()
	st.hold()
	c.Flush0()
	<-st.started
	c.StudyClear()
	c.StudyPlace(redPawn, pawnAt(2))
	c.Close()
	select {
	case <-c.done:
		t.Fatal("closed before the save under way ended")
	case <-time.After(20 * time.Millisecond):
	}
	st.release()
	<-c.done
	if !kept(e) || st.saves() != 2 {
		t.Errorf("after closing: kept %v, %d saves", kept(e), st.saves())
	}
}

// An older draft never lands on a newer one, a position cleared does not come
// back, and the accounts' drafts stay apart.
func TestDraftOrder(t *testing.T) {
	c, e, st := draftCore(t)
	c.StudyStandard()
	st.hold()
	c.Flush0()
	<-st.started
	c.StudyClear() // while the standard position is being written
	c.Flush0()
	c.Logout()
	c.Sync0()
	smsLoginHeld(t, e, c, "u_2")
	c.OpenStudy()
	c.StudyPlace(redPawn, pawnAt(3))
	c.Flush0()
	st.release()
	c.Sync()
	bare := local.NewEditor().Snapshot().Squares
	one, _ := e.storage.Load("study/u_1")
	if s, err := local.StudyFrom(one); err != nil || s.Snapshot().Editor.Squares != bare {
		t.Errorf("u_1's cleared draft came back: %s", one)
	}
	two, _ := e.storage.Load("study/u_2")
	if s, err := local.StudyFrom(two); err != nil || s.Snapshot().Editor.Squares[pawnAt(3)] != redPawn {
		t.Errorf("u_2's draft: %s", two)
	}
	if d := snapOf[local.DraftSnapshot](c); !d.Kept {
		t.Errorf("u_2's home page says %+v", d)
	}
	c.Logout()
	smsLogin(e, c, "u_1")
	if d := snapOf[local.DraftSnapshot](c); d.Kept {
		t.Errorf("u_1's home page says %+v of a bare board", d)
	}
}

// Sync0 waits for the queue alone, not for a write.
func (c *Core) Sync0() {
	ch := make(chan struct{})
	c.post(func() { close(ch) })
	<-ch
}

// smsLoginHeld is smsLogin while a save is held, which Sync would wait for.
func smsLoginHeld(t *testing.T, e *accountEnv, c *Core, id string) {
	t.Helper()
	go smsLogin(e, c, id) // its Sync ends with the held save
	for range 10000 {
		ok := make(chan bool, 1)
		c.post(func() { ok <- c.me == id })
		if <-ok {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("not logged in after ten seconds")
}

// A save that fails says so, is not taken for kept, and is tried again with
// the next change; the study opens on what could not be written meanwhile.
func TestDraftFailure(t *testing.T) {
	c, e, st := draftCore(t)
	rec := &recorder{}
	c.Subscribe(rec)
	st.fail(errors.New("full"))
	c.StudyPlace(redPawn, pawnAt(0))
	// Not yet written is not kept: the old expectation here took "will be
	// kept" for "kept" (review P1-2).
	if s := snapOf[local.StudySnapshot](c); s.DraftFailed || s.Kept || !s.Drafted {
		t.Fatalf("before the save: failed %v kept %v drafted %v", s.DraftFailed, s.Kept, s.Drafted)
	}
	pause(c, e.clock)
	if s := snapOf[local.StudySnapshot](c); !s.DraftFailed || s.Kept || s.Editor.Squares[pawnAt(0)] != redPawn {
		t.Fatalf("a failed save: failed %v kept %v", s.DraftFailed, s.Kept)
	}
	if d := snapOf[local.DraftSnapshot](c); d.Kept {
		t.Errorf("the home page takes a failed save for kept: %+v", d)
	}
	was := st.saves()
	c.Sync()
	e.clock.Advance(time.Minute)
	c.Sync()
	if st.saves() != was {
		t.Error("a failed save is tried again by itself")
	}
	c.StudyPlace(redPawn, pawnAt(1)) // editing goes on
	pause(c, e.clock)
	if s := snapOf[local.StudySnapshot](c); !s.DraftFailed || s.Editor.Squares[pawnAt(1)] != redPawn {
		t.Fatal("editing after a failed save")
	}
	c.CloseStudy() // fails once more, with no page to say so
	c.Sync()
	if _, n := told(rec); n != 1 {
		t.Errorf("%d toasts for a save failed with the study closed", n)
	}
	c.OpenStudy()
	if s := snapOf[local.StudySnapshot](c); s.Editor.Squares[pawnAt(1)] != redPawn {
		t.Fatal("reopened without what could not be written")
	}
	st.fail(nil)
	c.StudyFlip()
	if s := snapOf[local.StudySnapshot](c); s.DraftFailed || !s.Kept {
		t.Fatalf("after a save that worked: %+v", s.DraftFailed)
	}
	data, _ := e.storage.Load("study/u_1")
	if s, err := local.StudyFrom(data); err != nil || s.Snapshot().Editor.Squares[pawnAt(1)] != redPawn {
		t.Errorf("the draft after the retry: %s", data)
	}
}

// Opening and leaving the study many times leaves no goroutine, timer or
// draft behind.
func TestDraftNothingLeft(t *testing.T) {
	c, _, _ := draftCore(t)
	for i := range 200 {
		c.OpenStudy()
		c.StudyPlace(redPawn, pawnAt(i%5))
		c.StudyRemove(pawnAt(i % 5))
		c.StudyPlace(redPawn, pawnAt((i+1)%5))
		c.CloseStudy()
	}
	c.Sync()
	c.post(func() {
		d := &c.drafts
		if len(d.want) != 0 || len(d.failed) != 0 || d.now != nil || d.timer != nil || len(d.idle) != 0 {
			t.Errorf("left behind: %d drafts, %d failed, writing %v, timer %v, %d waiting", len(d.want), len(d.failed), d.now != nil, d.timer != nil, len(d.idle))
		}
	})
	c.Sync()
}

// onDisk is the position of the draft the storage holds for key, and whether
// there is one.
func onDisk(e *accountEnv, key string) ([rules.Squares]rules.Piece, bool) {
	data, err := e.storage.Load(key)
	if err != nil {
		return [rules.Squares]rules.Piece{}, false
	}
	s, err := local.StudyFrom(data)
	if err != nil {
		return [rules.Squares]rules.Piece{}, false
	}
	return s.Snapshot().Editor.Squares, true
}

// flushing runs Flush on a goroutine and reports when it has returned.
func flushing(c *Core) chan struct{} {
	done := make(chan struct{})
	go func() { c.Flush(); close(done) }()
	return done
}

func returned(ch chan struct{}) bool {
	select {
	case <-ch:
		return true
	default:
		return false
	}
}

// P1-1: a write that fails does not take the newer draft with it. With A being
// written and B (and then C) waiting, A's failure is followed by the latest
// alone, and a Flush that waits returns only after that one.
func TestDraftFailureKeepsNewer(t *testing.T) {
	for _, more := range []int{1, 2} {
		c, e, st := draftCore(t)
		st.hold()
		c.StudyPlace(redPawn, pawnAt(0)) // A
		c.Flush0()
		<-st.started
		for i := 1; i <= more; i++ { // B, C
			c.StudyPlace(redPawn, pawnAt(i))
			c.Flush0()
		}
		flushed := flushing(c)
		c.Sync0()
		st.mu.Lock()
		st.errs = []error{errors.New("full")} // A fails; the storage is well again after
		st.mu.Unlock()
		if returned(flushed) {
			t.Fatal("Flush returned with a write under way")
		}
		st.release()
		<-flushed
		if n := st.saves(); n != 2 {
			t.Errorf("%d newer: %d saves, want the one that failed and the latest", more, n)
		}
		got, ok := onDisk(e, "study/u_1")
		if !ok || got[pawnAt(more)] != redPawn {
			t.Errorf("%d newer: the latest draft is not written (draft there: %v)", more, ok)
		}
		if s := snapOf[local.StudySnapshot](c); s.DraftFailed || !s.Kept {
			t.Errorf("%d newer: failed %v kept %v after the latest was written", more, s.DraftFailed, s.Kept)
		}
	}
}

// P1-1: an account whose draft cannot be written does not hold another's back,
// and a draft that fails again and again is tried once for each draft handed
// over, never by itself; Flush returns, and the failure stays told.
func TestDraftFailureIsBounded(t *testing.T) {
	c, e, st := draftCore(t)
	st.mu.Lock()
	st.err, st.failKey = errors.New("full"), "study/u_1"
	st.mu.Unlock()
	c.StudyPlace(redPawn, pawnAt(0))
	c.Flush()
	if s := snapOf[local.StudySnapshot](c); !s.DraftFailed || s.Kept {
		t.Fatalf("after a failed Flush: failed %v kept %v", s.DraftFailed, s.Kept)
	}
	for i := 1; i <= 5; i++ {
		if n := st.saves(); n != i {
			t.Fatalf("%d saves after %d drafts handed over", n, i)
		}
		c.Sync()
		e.clock.Advance(time.Minute) // nothing tries again by itself
		c.Sync()
		if n := st.saves(); n != i {
			t.Fatalf("%d saves with nothing handed over since the %dth", n, i)
		}
		c.Flush() // fails once more, and returns
	}
	c.Logout() // hands u_1's over once more
	c.Sync()
	was := st.saves()
	smsLogin(e, c, "u_2")
	c.OpenStudy()
	c.StudyPlace(redPawn, pawnAt(3))
	c.Flush()
	if got, ok := onDisk(e, "study/u_2"); !ok || got[pawnAt(3)] != redPawn {
		t.Fatal("u_2's draft is held back by u_1's failure")
	}
	if s := snapOf[local.StudySnapshot](c); s.DraftFailed || !s.Kept {
		t.Errorf("u_2's study: failed %v kept %v", s.DraftFailed, s.Kept)
	}
	if _, ok := onDisk(e, "study/u_1"); ok {
		t.Error("u_1's draft was written")
	}
	// u_1's was tried along with u_2's, once; u_2's own counts too.
	if n := st.saves() - was; n != 2 {
		t.Errorf("%d saves for u_2's one draft and u_1's one retry", n)
	}
	// Back as u_1, with the storage well: what could not be written is there
	// to go on with, and is written.
	st.fail(nil)
	c.Logout()
	smsLogin(e, c, "u_1")
	c.OpenStudy()
	c.Sync()
	if got, ok := onDisk(e, "study/u_1"); !ok || got[pawnAt(0)] != redPawn || got[pawnAt(3)] == redPawn {
		t.Error("u_1's draft after the storage recovered is not its own last position")
	}
	if s := snapOf[local.StudySnapshot](c); !s.Kept || s.Editor.Squares[pawnAt(0)] != redPawn {
		t.Errorf("u_1's study reopened: kept %v", s.Kept)
	}
}

// P1-1: the app closed after a failure, or while a write fails whose end no
// longer reaches the queue, still writes the last change.
func TestDraftFailureThenClose(t *testing.T) {
	// Failed before, well at the close.
	c, e, st := draftCore(t)
	st.fail(errors.New("full"))
	c.StudyPlace(redPawn, pawnAt(0))
	c.Flush()
	c.StudyPlace(redPawn, pawnAt(1))
	c.Sync()
	st.fail(nil)
	c.Close()
	<-c.done
	if got, ok := onDisk(e, "study/u_1"); !ok || got[pawnAt(1)] != redPawn {
		t.Error("closed after a failure: the last change is not written")
	}
	// The write under way at the close fails: it is tried again before the end.
	c, e, st = draftCore(t)
	c.StudyPlace(redPawn, pawnAt(0))
	st.hold()
	c.Flush0()
	<-st.started
	st.mu.Lock()
	st.errs = []error{errors.New("full")}
	st.mu.Unlock()
	c.Close()
	st.release()
	<-c.done
	if got, ok := onDisk(e, "study/u_1"); !ok || got[pawnAt(0)] != redPawn || st.saves() != 2 {
		t.Errorf("a write failing at the close: written %v, %d saves", ok, st.saves())
	}
}

// P1-1: the end of a write and Close at the same moment, whichever comes
// first: no deadlock, and the last change is on the disk.
func TestDraftCloseRace(t *testing.T) {
	for i := range 100 {
		c, e, st := draftCore(t)
		c.StudyPlace(redPawn, pawnAt(0))
		st.hold()
		c.Flush0()
		<-st.started
		c.StudyPlace(redPawn, pawnAt(1))
		if i%2 == 0 {
			c.Sync0()
		}
		go st.release()
		c.Close()
		<-c.done
		if got, ok := onDisk(e, "study/u_1"); !ok || got[pawnAt(1)] != redPawn {
			t.Fatalf("round %d: the last change is not written", i)
		}
	}
}

// kept is what the study's snapshot says of its draft.
func keptNow(c *Core) (kept, failed bool) {
	s := seen(c)
	return s.Kept, s.DraftFailed
}

// P1-2: Kept is said only of what the storage holds: not while a change waits
// for the pause, not while it is written, not of a newer change when an older
// one is written; and again after the latest is.
func TestDraftKeptIsTrue(t *testing.T) {
	c, e, st := draftCore(t)
	if s := seen(c); !s.Kept || !s.Drafted {
		t.Fatalf("a study just opened: kept %v drafted %v", s.Kept, s.Drafted)
	}
	c.StudyPlace(redPawn, pawnAt(0))
	if kept, _ := keptNow(c); kept || st.saves() != 0 {
		t.Fatalf("a change waiting for the pause: kept %v, %d saves", kept, st.saves())
	}
	st.hold()
	c.Flush0()
	<-st.started
	if kept, _ := keptNow(c); kept {
		t.Fatal("kept while the write is under way")
	}
	c.StudyPlace(redPawn, pawnAt(1)) // newer, behind the write
	c.Flush0()
	st.mu.Lock()
	next := make(chan struct{})
	held := st.held
	st.held = next // the newer one's write is held apart
	st.mu.Unlock()
	close(held)
	<-st.started // the older is written, the newer under way
	if kept, _ := keptNow(c); kept {
		t.Fatal("the older draft written, the newer is said to be kept")
	}
	if got, _ := onDisk(e, "study/u_1"); got[pawnAt(0)] != redPawn || got[pawnAt(1)] == redPawn {
		t.Fatal("the disk does not hold the older draft")
	}
	st.release()
	c.Sync()
	if kept, failed := keptNow(c); !kept || failed {
		t.Fatalf("the latest written: kept %v failed %v", kept, failed)
	}
	// Changed and changed back before any write: kept again, nothing written.
	n := st.saves()
	c.StudyPlace(redPawn, pawnAt(2))
	c.StudyUndo()
	pause(c, e.clock)
	if kept, _ := keptNow(c); !kept || st.saves() != n {
		t.Errorf("changed and changed back: kept %v, %d more saves", kept, st.saves()-n)
	}
	// A failure, then a change that is written.
	st.fail(errors.New("full"))
	c.StudyPlace(redPawn, pawnAt(2))
	pause(c, e.clock)
	if kept, failed := keptNow(c); kept || !failed {
		t.Fatalf("a failed write: kept %v failed %v", kept, failed)
	}
	st.fail(nil)
	c.StudyPlace(redPawn, pawnAt(3))
	pause(c, e.clock)
	if kept, failed := keptNow(c); !kept || failed {
		t.Fatalf("after the retry: kept %v failed %v", kept, failed)
	}
	// A study of a saved game keeps no draft, and is never said to.
	if err := c.OpenReplay(rules.StartFEN, nil); err != nil {
		t.Fatal(err)
	}
	c.ReplayToStudy()
	c.StudyClear()
	pause(c, e.clock)
	if s := seen(c); s.Kept || s.Drafted || s.DraftFailed || st.saves() != n+2 {
		t.Errorf("a study of a saved game: kept %v drafted %v, %d saves in all", s.Kept, s.Drafted, st.saves())
	}
}

// P1-2: leaving says that the progress is kept when the storage has it, not
// before; says that it could not be, when it fails; and says nothing of a
// bare board, a study of a saved game, or a log-out. Coming back meanwhile
// opens what is on its way, not yet kept.
func TestStudyKeptIsSaidOnce(t *testing.T) {
	said := told
	start := func() (*Core, *accountEnv, *slowStorage, *recorder) {
		c, e, st := draftCore(t)
		rec := &recorder{}
		c.Subscribe(rec)
		c.Sync()
		return c, e, st, rec
	}
	// Still being written when the page is left.
	c, _, st, rec := start()
	c.StudyPlace(redPawn, pawnAt(0))
	st.hold()
	c.CloseStudy()
	<-st.started
	c.Sync0()
	if kept, _ := said(rec); kept != 0 {
		t.Fatal("said to be kept while the write is under way")
	}
	c.OpenStudy() // back before it ended
	if s := seen(c); s.Kept || !s.Restored || s.Editor.Squares[pawnAt(0)] != redPawn {
		t.Fatalf("reopened on a draft on its way: kept %v restored %v", s.Kept, s.Restored)
	}
	st.release()
	c.Sync()
	if kept, failed := said(rec); kept != 1 || failed != 0 {
		t.Errorf("after the write: said kept %d times, failed %d", kept, failed)
	}
	if kept, _ := keptNow(c); !kept {
		t.Error("the study reopened is not kept after the write")
	}
	// Already written when left: said at once.
	c.CloseStudy()
	c.Sync()
	if kept, _ := said(rec); kept != 2 {
		t.Errorf("left with everything written: said kept %d times in all", kept)
	}
	// A failure is said instead.
	c, _, st, rec = start()
	st.fail(errors.New("full"))
	c.StudyPlace(redPawn, pawnAt(0))
	c.CloseStudy()
	c.Sync()
	if kept, failed := said(rec); kept != 0 || failed != 1 {
		t.Errorf("a failed write on leaving: said kept %d, failed %d", kept, failed)
	}
	// Nothing to go on with, no draft, or no leaving by the user: nothing said.
	c, _, _, rec = start()
	c.CloseStudy()
	if err := c.OpenReplay(rules.StartFEN, nil); err != nil {
		t.Fatal(err)
	}
	c.ReplayToStudy()
	c.CloseStudy()
	c.OpenStudy()
	c.StudyPlace(redPawn, pawnAt(0))
	c.Logout()
	c.Sync()
	if kept, failed := said(rec); kept != 0 || failed != 0 {
		t.Errorf("a bare board, a saved game's study and a log-out: said kept %d, failed %d", kept, failed)
	}
}

// told counts what the recorder was told of a study left: that it is kept,
// and that it could not be.
func told(rec *recorder) (kept, failed int) {
	for _, l := range rec.log {
		if !strings.HasPrefix(l, "note ") {
			continue
		}
		if strings.Contains(l, "core.StudyKept{") && !strings.Contains(l, "Failed:true") {
			kept++
		}
		if strings.Contains(l, "storage-failed") || strings.Contains(l, "Failed:true") {
			failed++
		}
	}
	return kept, failed
}

// undoCore is a study whose position A (one pawn) is on the disk, with a
// recorder of what the UI is told.
func undoCore(t *testing.T) (*Core, *accountEnv, *slowStorage, *recorder) {
	t.Helper()
	c, e, st := draftCore(t)
	c.StudyPlace(redPawn, pawnAt(0))
	c.Flush()
	if got, ok := onDisk(e, "study/u_1"); !ok || got[pawnAt(0)] != redPawn {
		t.Fatal("A is not on the disk")
	}
	rec := &recorder{}
	c.Subscribe(rec)
	c.Sync()
	return c, e, st, rec
}

// diskIs checks the draft on the disk: A alone, or A with B's pawn.
func diskIs(t *testing.T, e *accountEnv, what string, withB bool) {
	t.Helper()
	got, ok := onDisk(e, "study/u_1")
	if !ok || got[pawnAt(0)] != redPawn || (got[pawnAt(1)] == redPawn) != withB {
		t.Errorf("%s: the disk holds a draft %v, B's pawn on it %v, want %v", what, ok, got[pawnAt(1)] == redPawn, withB)
	}
}

// P1: A is stored, B is being written, and the user takes B back and leaves.
// A is what the storage held before, but B is on its way there: nothing is
// kept until A is written again. Whether that write works or fails, the user
// is told once, and the truth.
func TestDraftUndoWhileWriting(t *testing.T) {
	for _, fails := range []bool{false, true} {
		c, e, st, rec := undoCore(t)
		st.hold()
		c.StudyPlace(redPawn, pawnAt(1)) // B
		c.Flush0()
		<-st.started  // B is being written
		c.StudyUndo() // back to A
		if s := seen(c); s.Kept || s.Editor.Squares[pawnAt(1)] == redPawn {
			t.Fatalf("fails %v: back at A with B on its way: kept %v", fails, s.Kept)
		}
		c.CloseStudy()
		c.Sync0()
		if kept, failed := told(rec); kept != 0 || failed != 0 {
			t.Fatalf("fails %v: left with B on its way: told kept %d, failed %d", fails, kept, failed)
		}
		if fails {
			st.mu.Lock()
			st.errs = []error{nil, errors.New("full")} // B is written, A is not
			st.mu.Unlock()
		}
		st.release()
		c.Sync()
		kept, failed := told(rec)
		if want := map[bool][2]int{false: {1, 0}, true: {0, 1}}[fails]; [2]int{kept, failed} != want {
			t.Errorf("fails %v: told kept %d, failed %d, want %v", fails, kept, failed, want)
		}
		if n := st.saves(); n != 3 { // A at first, B, A again
			t.Errorf("fails %v: %d saves", fails, n)
		}
		diskIs(t, e, "after the writes", fails)
		// Back in the study: A, whatever the disk holds, and written when it can be.
		c.OpenStudy()
		c.Sync()
		s := seen(c)
		if s.Editor.Squares[pawnAt(0)] != redPawn || s.Editor.Squares[pawnAt(1)] == redPawn {
			t.Errorf("fails %v: reopened on something other than A", fails)
		}
		if !s.Kept || s.DraftFailed {
			t.Errorf("fails %v: reopened with the storage well: kept %v failed %v", fails, s.Kept, s.DraftFailed)
		}
		diskIs(t, e, "after reopening", false)
	}
}

// keptSeen is Kept and DraftFailed of every study the recorder was shown
// since from, in order, as "k" (kept), "f" (failed), "-" (neither) and "."
// for no study.
func keptSeen(rec *recorder, from int) (seen string) {
	for _, l := range rec.log[from:] {
		switch {
		case !strings.HasPrefix(l, "snap local.StudySnapshot{"):
		case strings.Contains(l, "Active:false"):
			seen += "."
		case strings.Contains(l, "Kept:true"):
			seen += "k"
		case strings.Contains(l, "DraftFailed:true"):
			seen += "f"
		default:
			seen += "-"
		}
	}
	return seen
}

// P1: the other ways out of the same state, and around it. Each part changes
// the study while B is written (or before it is), then ends one way; what the
// UI is shown and told, and what the disk holds, are checked all the way.
func TestDraftUndoPaths(t *testing.T) {
	// Undone before any write began: kept again at once, nothing written.
	c, e, st, rec := undoCore(t)
	n := st.saves()
	c.StudyPlace(redPawn, pawnAt(1))
	c.StudyUndo()
	if s := seen(c); !s.Kept {
		t.Error("undone before a write: not kept")
	}
	c.CloseStudy()
	c.Sync()
	if kept, failed := told(rec); kept != 1 || failed != 0 || st.saves() != n {
		t.Errorf("undone before a write, then left: told kept %d failed %d, %d more saves", kept, failed, st.saves()-n)
	}
	diskIs(t, e, "undone before a write", false)

	// B fails while being written, the study back at A: the disk still holds
	// A, so nothing more is written and nothing failed.
	c, e, st, _ = undoCore(t)
	n = st.saves()
	st.hold()
	c.StudyPlace(redPawn, pawnAt(1))
	c.Flush0()
	<-st.started
	c.StudyUndo()
	c.Flush0()
	st.mu.Lock()
	st.errs = []error{errors.New("full")}
	st.mu.Unlock()
	st.release()
	c.Sync()
	if s := seen(c); !s.Kept || s.DraftFailed || st.saves() != n+1 {
		t.Errorf("B failed, back at A: kept %v failed %v, %d more saves", s.Kept, s.DraftFailed, st.saves()-n)
	}
	diskIs(t, e, "B failed", false)
	// The same, left before the write ended: told once that it is kept.
	c, e, st, rec = undoCore(t)
	st.hold()
	c.StudyPlace(redPawn, pawnAt(1))
	c.Flush0()
	<-st.started
	c.StudyUndo()
	c.CloseStudy()
	st.mu.Lock()
	st.errs = []error{errors.New("full")}
	st.mu.Unlock()
	st.release()
	c.Sync()
	if kept, failed := told(rec); kept != 1 || failed != 0 {
		t.Errorf("B failed after leaving at A: told kept %d failed %d", kept, failed)
	}
	diskIs(t, e, "B failed after leaving", false)

	// Several changes and as many undos while B is written, then Flush, and
	// then the core closed with one more change and its undo.
	c, e, st, _ = undoCore(t)
	st.hold()
	c.StudyPlace(redPawn, pawnAt(1))
	c.Flush0()
	<-st.started
	c.StudyPlace(redPawn, pawnAt(2))
	c.StudyPlace(redPawn, pawnAt(3))
	c.Flush0()
	c.StudyUndo()
	c.StudyUndo()
	c.StudyUndo()
	flushed := flushing(c)
	c.Sync0()
	if returned(flushed) || seen(c).Kept {
		t.Fatal("Flush returned, or the study is kept, with B being written")
	}
	st.release()
	<-flushed
	if s := seen(c); !s.Kept {
		t.Error("after Flush: not kept")
	}
	diskIs(t, e, "several undone, Flush", false)
	st.hold()
	c.StudyPlace(redPawn, pawnAt(1))
	c.Flush0()
	<-st.started
	c.StudyUndo()
	c.Close()
	st.release()
	<-c.done
	diskIs(t, e, "undone, the core closed", false)

	// Changed, undone and changed again while B is written: C is the last.
	c, e, st, rec = undoCore(t)
	from := len(rec.log)
	st.hold()
	c.StudyPlace(redPawn, pawnAt(1))
	c.Flush0()
	<-st.started
	c.StudyUndo()
	c.Flush0()
	c.StudyPlace(redPawn, pawnAt(4)) // C
	c.Flush0()
	c.Sync0()
	if strings.Contains(keptSeen(rec, from), "k") {
		t.Errorf("kept was shown before anything newer was written: %q", keptSeen(rec, from))
	}
	st.release()
	c.Sync()
	got, _ := onDisk(e, "study/u_1")
	if got[pawnAt(4)] != redPawn || got[pawnAt(1)] == redPawn || !seen(c).Kept {
		t.Errorf("after C: the disk holds C %v, B %v; kept %v", got[pawnAt(4)] == redPawn, got[pawnAt(1)] == redPawn, seen(c).Kept)
	}
	if seq := keptSeen(rec, from); !strings.HasSuffix(seq, "k") || strings.Count(seq, "k") != 1 {
		t.Errorf("kept shown %q, want once, at the end", seq)
	}
	// Left and entered again with B being written and A to follow: A, not kept
	// until it is there.
	c, e, st, rec = undoCore(t)
	st.hold()
	c.StudyPlace(redPawn, pawnAt(1))
	c.Flush0()
	<-st.started
	c.StudyUndo()
	c.CloseStudy()
	from = len(rec.log)
	c.OpenStudy()
	c.Sync0()
	if s := seen(c); s.Kept || s.Editor.Squares[pawnAt(1)] == redPawn || strings.Contains(keptSeen(rec, from), "k") {
		t.Errorf("entered again with B being written: kept %v, shown %q", s.Kept, keptSeen(rec, from))
	}
	st.release()
	c.Sync()
	if !seen(c).Kept {
		t.Error("entered again: not kept after A was written")
	}
	diskIs(t, e, "entered again", false)
}

// P2-1: a study opened says the truth of its draft from its first snapshot:
// kept when the draft came from the disk, not kept while it waits, is written
// or failed, failed when the storage could not be read, and neither for a
// study of a saved game. Every snapshot published is looked at.
func TestStudyOpensWithTheTruth(t *testing.T) {
	open := func(c *Core, rec *recorder, do func()) string {
		c.Sync0()
		from := len(rec.log)
		do()
		c.Sync0()
		return keptSeen(rec, from)
	}
	c, e, st, rec := undoCore(t)
	c.CloseStudy()
	c.Sync()
	// From the disk.
	if seq := open(c, rec, c.OpenStudy); seq != "k" {
		t.Errorf("opened on a stored draft: %q", seq)
	}
	// Being written: left with a change, entered again at once.
	st.hold()
	c.StudyPlace(redPawn, pawnAt(1))
	c.CloseStudy()
	<-st.started
	if seq := open(c, rec, c.OpenStudy); seq != "-" {
		t.Errorf("opened on a draft being written: %q", seq)
	}
	// Waiting behind that write: changed, left, entered again.
	c.StudyPlace(redPawn, pawnAt(2))
	c.CloseStudy()
	c.Sync0()
	if seq := open(c, rec, c.OpenStudy); seq != "-" {
		t.Errorf("opened on a draft that waits: %q", seq)
	}
	// Edited on, and the old write ends: the new change is not kept by it.
	c.StudyPlace(redPawn, pawnAt(3))
	c.Sync0()
	from := len(rec.log)
	st.mu.Lock()
	next, held := make(chan struct{}), st.held
	st.held = next
	st.mu.Unlock()
	close(held)
	<-st.started // the older is written; the latest is under way
	c.Sync0()
	if seq := keptSeen(rec, from); strings.Contains(seq, "k") {
		t.Errorf("an older write ended: kept shown %q", seq)
	}
	st.release()
	c.Flush() // the last change still waited for a pause
	if !seen(c).Kept {
		t.Error("the latest written: not kept")
	}
	// Failed: left with a change the storage refuses, entered again. It is
	// tried once more on the way in, and says so when that fails too.
	st.fail(errors.New("full"))
	c.StudyPlace(redPawn, pawnAt(4))
	c.CloseStudy()
	c.Sync()
	seq := open(c, rec, func() { c.OpenStudy(); c.Sync() })
	if strings.Contains(seq, "k") || !strings.HasSuffix(seq, "f") {
		t.Errorf("opened on a draft that failed: %q", seq)
	}
	if s := seen(c); s.Editor.Squares[pawnAt(4)] != redPawn {
		t.Error("opened without what could not be written")
	}
	st.fail(nil)
	c.CloseStudy()
	c.Sync()
	// The storage cannot be read.
	fl := &failingLoad{savingStorage: e.storage, fail: true}
	c.post(func() { c.p.Storage = fl })
	if seq := open(c, rec, c.OpenStudy); seq != "f" {
		t.Errorf("opened with the storage unreadable: %q", seq)
	}
	c.CloseStudy()
	// A study of a saved game.
	if err := c.OpenReplay(rules.StartFEN, nil); err != nil {
		t.Fatal(err)
	}
	if seq := open(c, rec, c.ReplayToStudy); seq != "-" {
		t.Errorf("a study of a saved game: %q", seq)
	}
}

// P2-2: what is told of a study left is for the account and the session that
// left it. Logged out, or in as another, or in again as the same, nobody is
// told of the write that was under way, which is still done; and the two
// accounts' drafts stay their own.
func TestStudyLeftIsToldToItsSession(t *testing.T) {
	for _, fails := range []bool{false, true} {
		for _, next := range []string{"", "u_2", "u_1"} {
			c, e, st, rec := undoCore(t)
			st.hold()
			c.StudyPlace(redPawn, pawnAt(1))
			c.CloseStudy()
			<-st.started
			c.Logout()
			c.Sync0()
			if next != "" {
				smsLoginHeld(t, e, c, next)
				if next == "u_2" { // with a draft of its own waiting
					c.OpenStudy()
					c.StudyPlace(redPawn, pawnAt(3))
					c.CloseStudy()
					c.Sync0()
				}
			}
			if fails {
				st.mu.Lock()
				st.errs = []error{errors.New("full")}
				st.mu.Unlock()
			}
			st.release()
			c.Sync()
			kept, failed := told(rec)
			want := 0
			if next == "u_2" {
				want = 1 // u_2's own leaving, which is written
			}
			if kept != want || failed != 0 {
				t.Errorf("fails %v, then %q: told kept %d (want %d), failed %d", fails, next, kept, want, failed)
			}
			for _, l := range rec.log {
				if strings.HasPrefix(l, "note core.StudyKept") && !strings.Contains(l, `Account:"u_2"`) {
					t.Errorf("fails %v, then %q: %s", fails, next, l)
				}
			}
			// u_1's draft: written unless it failed, and then still A.
			diskIs(t, e, "u_1's draft", !fails)
			if next == "u_2" {
				got, ok := onDisk(e, "study/u_2")
				if !ok || got[pawnAt(3)] != redPawn || got[pawnAt(0)] == redPawn {
					t.Errorf("fails %v: u_2's draft is not its own", fails)
				}
			}
		}
	}
}

// P2-2: within one session a leaving is answered once, for the draft it left:
// not when the study was entered again and changed, and not twice when it was
// opened and left again and again.
func TestStudyLeftIsToldForItsDraft(t *testing.T) {
	c, e, st, rec := undoCore(t)
	st.hold()
	c.StudyPlace(redPawn, pawnAt(1))
	c.CloseStudy()
	<-st.started
	c.OpenStudy()
	c.StudyPlace(redPawn, pawnAt(2)) // newer than what was left
	c.Flush0()
	st.release()
	c.Sync()
	if kept, failed := told(rec); kept != 0 || failed != 0 {
		t.Errorf("entered again and changed: told kept %d failed %d of the older draft", kept, failed)
	}
	if !seen(c).Kept {
		t.Error("the newer draft is not kept")
	}
	// Left, entered, left, entered, left, with one write under way all along.
	st.hold()
	c.StudyPlace(redPawn, pawnAt(3))
	c.CloseStudy()
	<-st.started
	for range 3 {
		c.OpenStudy()
		c.CloseStudy()
	}
	c.Sync0()
	if kept, _ := told(rec); kept != 0 {
		t.Errorf("told kept %d times with the write under way", kept)
	}
	st.release()
	c.Sync()
	if kept, failed := told(rec); kept != 1 || failed != 0 {
		t.Errorf("left again and again: told kept %d failed %d", kept, failed)
	}
	// A board cleared and left: nothing to go on with, nothing said.
	c.OpenStudy()
	c.StudyClear()
	c.CloseStudy()
	c.Sync()
	if kept, failed := told(rec); kept != 1 || failed != 0 {
		t.Errorf("a cleared board left: told kept %d failed %d in all", kept, failed)
	}
	if got, ok := onDisk(e, "study/u_1"); !ok || got != local.NewEditor().Snapshot().Squares {
		t.Error("the cleared board is not what the disk holds")
	}
	// A failure on leaving is told once, and the old account's failure never.
	st.fail(errors.New("full"))
	c.OpenStudy()
	c.StudyPlace(redPawn, pawnAt(0))
	c.CloseStudy()
	c.Sync()
	if kept, failed := told(rec); kept != 1 || failed != 1 {
		t.Errorf("a failed leaving: told kept %d failed %d in all", kept, failed)
	}
	c.Logout()
	smsLogin(e, c, "u_2")
	c.Sync()
	if kept, failed := told(rec); kept != 1 || failed != 1 {
		t.Errorf("after the log-out retried it: told kept %d failed %d in all", kept, failed)
	}
}

// Two Syncs at once end: neither takes the other's mark in the queue for
// work to wait for.
func TestSyncsTogether(t *testing.T) {
	c, _, st := draftCore(t)
	st.hold()
	c.StudyPlace(redPawn, pawnAt(0))
	c.Flush0()
	<-st.started
	done := make(chan struct{}, 8)
	for range 8 {
		go func() { c.Sync(); done <- struct{}{} }()
	}
	c.Sync0()
	if len(done) != 0 {
		t.Fatal("Sync returned with a write under way")
	}
	st.release()
	for range 8 {
		select {
		case <-done:
		case <-time.After(20 * time.Second):
			t.Fatal("Syncs at once do not end")
		}
	}
}
