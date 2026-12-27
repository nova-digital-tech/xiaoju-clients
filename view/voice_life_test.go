package view

import (
	"errors"
	"io/fs"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"

	"github.com/egoist/mygo/audio"
	"github.com/egoist/mygo/ui"
	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/assets"
	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/local"
	"github.com/nova-digital-tech/xiaoju-clients/core/settings"
	"github.com/nova-digital-tech/xiaoju-clients/view/page"
)

// A line waiting to be said is cancelled by clear, with its timer; one going
// is stopped; and the move after is called as the first of a game is, however
// soon it comes.
func TestVoiceClearEndsTheGame(t *testing.T) {
	vt := newVoiceTest(t)
	vt.move(rookOut, 600*time.Millisecond, false)
	vt.wait(afterLanding / 2)
	vt.v.clear()
	if len(vt.timers) != 0 {
		t.Errorf("%d timers left after clear", len(vt.timers))
	}
	vt.wait(time.Second)
	vt.want()

	// At once after: not a move of a burst, though the last lift was a moment ago.
	vt.v.lift(pawnBlk)
	vt.v.clear()
	vt.move(rookOut, 100*time.Millisecond, false)
	vt.wait(afterLanding)
	vt.want("voice/rook-out")
	vt.wait(100 * time.Millisecond)
	vt.v.clear()
	vt.v.clear() // twice is as once
	if !vt.said[0].stopped {
		t.Error("the line going was not stopped")
	}
	// The line stopped does not keep the next from being said.
	vt.move(pawnBlk, 100*time.Millisecond, false)
	vt.wait(afterLanding)
	vt.want("voice/rook-out", "voice/pawn-advance-black")
}

// voicedGame is a game against the computer with the piece voice on, said by
// a voicer on the test's clock.
func voicedGame(t *testing.T) (*fakeCore, *App, *ui.Tester, *voiceTest) {
	t.Helper()
	vt := newVoiceTest(t)
	old, oldS := moveVoices, moveSounds
	moveVoices, moveSounds = vt.v, &fakeSounds{}
	t.Cleanup(func() { moveVoices, moveSounds = old, oldS })
	g := userGame()
	g.Plies = 4
	f, a, tt := openGame(t, g)
	publishSettings(f, tt, settings.Snapshot{MoveSound: true, PieceVoice: true})
	return f, a, tt, vt
}

// said fails unless exactly these lines were said and, of them, those of
// stopped were stopped.
func (vt *voiceTest) saidAndStopped(stopped int, files ...string) {
	vt.t.Helper()
	vt.want(files...)
	n := 0
	for _, l := range vt.said {
		if l.stopped {
			n++
		}
	}
	if n != stopped {
		vt.t.Errorf("%d lines stopped, want %d", n, stopped)
	}
}

// The line of a move belongs to its game. Left before it is said (the 60 ms
// after the knock), it is never said; left while it is said, it stops.
func TestVoiceEndsWithTheGameLeft(t *testing.T) {
	_, a, tt, vt := voicedGame(t)
	a.env.Lifted(rookOut)
	a.env.Landed(false, rules.ReasonNone)
	vt.wait(afterLanding / 2)
	a.Router.Back()
	tt.Frame()
	wantPath(t, a, "/home")
	if len(vt.timers) != 0 {
		t.Errorf("%d lines still wait on the home page", len(vt.timers))
	}
	vt.wait(2 * time.Second)
	tt.Advance(2 * time.Second)
	vt.saidAndStopped(0)

	_, a, tt, vt = voicedGame(t)
	a.env.Lifted(rookOut)
	a.env.Landed(false, rules.ReasonNone)
	vt.wait(afterLanding + 100*time.Millisecond)
	vt.saidAndStopped(0, "voice/rook-out")
	a.Router.Back()
	tt.Frame()
	vt.saidAndStopped(1, "voice/rook-out")
}

// Another game on the same page (again, or the next one) hears nothing of the
// one before, and its first move is called though it comes right after.
func TestVoiceEndsWithTheGameReplaced(t *testing.T) {
	_, a, tt, vt := voicedGame(t)
	a.env.Lifted(rookOut)
	a.env.Landed(false, rules.ReasonNone)
	vt.wait(afterLanding / 2)
	a.Local.Set(userGame()) // again: no move played
	tt.Frame()
	vt.wait(time.Second)
	vt.saidAndStopped(0)
	a.env.Lifted(pawnBlk)
	a.Local.Set(userGame())
	a.Local.Set(local.Snapshot{}) // closed
	tt.Frame()
	next := userGame()
	a.Local.Set(next)
	tt.Frame()
	a.env.Lifted(rookOut) // at once in the next game
	vt.wait(100 * time.Millisecond)
	a.env.Landed(false, rules.ReasonNone)
	vt.wait(afterLanding)
	vt.saidAndStopped(0, "voice/rook-out")

	// Online: one game, then another.
	vt2 := newVoiceTest(t)
	moveVoices = vt2.v
	g := onlineGame()
	f, a, tt := openOnline(t, g)
	publishSettings(f, tt, settings.Snapshot{MoveSound: true, PieceVoice: true})
	a.env.Lifted(rookOut)
	a.env.Landed(true, rules.ReasonNone)
	vt2.wait(afterLanding / 2)
	other := g
	other.GameID = "another-game"
	publishOnline(f, tt, other)
	notify(f, tt, core.Navigate{To: core.PageGame, Arg: other.GameID})
	vt2.wait(time.Second)
	vt2.saidAndStopped(0)
	a.env.Lifted(pawnBlk)
	a.env.Landed(false, rules.ReasonNone)
	vt2.wait(afterLanding)
	vt2.saidAndStopped(0, "voice/pawn-advance-black")
}

// What does not end a game does not end its voice: the game's own end (the
// line of the checkmate is said whole), a snapshot of the same game, the menu
// and a dialog over the board.
func TestVoiceStaysWithTheGame(t *testing.T) {
	_, a, tt, vt := voicedGame(t)
	a.env.Lifted(rookOut)
	a.env.Landed(true, rules.ReasonCheckmate)
	over := a.Local.Peek()
	over.Plies++
	over.Board.Status = rules.Status{Over: true, Winner: rules.Red, Reason: rules.ReasonCheckmate}
	a.Local.Set(over)
	tt.Frame()
	vt.wait(afterLanding)
	tt.Advance(3 * time.Second) // the seal and the result
	vt.wait(lineLength)
	vt.saidAndStopped(0, "voice/checkmate")

	_, a, tt, vt = voicedGame(t)
	a.env.Lifted(rookOut)
	a.env.Landed(false, rules.ReasonNone)
	g := a.Local.Peek()
	g.Plies++
	a.Local.Set(g)
	click(t, tt, "棋局菜单")
	tt.Advance(20 * time.Millisecond)
	vt.wait(afterLanding + 100*time.Millisecond)
	vt.saidAndStopped(0, "voice/rook-out")
	tt.Key(0, ui.KeyEscape)
	tt.Advance(300 * time.Millisecond)
	vt.wait(lineLength)
	vt.saidAndStopped(0, "voice/rook-out")
}

// Off and on again: what waited is not said, the next move is.
func TestVoiceOffAndOnAgain(t *testing.T) {
	f, a, tt, vt := voicedGame(t)
	a.env.Lifted(rookOut)
	a.env.Landed(false, rules.ReasonNone)
	publishSettings(f, tt, settings.Snapshot{MoveSound: true, PieceVoice: false})
	a.env.Lifted(pawnBlk)
	a.env.Landed(false, rules.ReasonNone)
	publishSettings(f, tt, settings.Snapshot{MoveSound: true, PieceVoice: true})
	vt.wait(time.Second)
	vt.saidAndStopped(0)
	a.env.Lifted(pawnBlk)
	a.env.Landed(false, rules.ReasonNone)
	vt.wait(afterLanding)
	vt.saidAndStopped(0, "voice/pawn-advance-black")
}

// countedBank is a bank of the real lines whose decoder counts: how many
// decodings ran at once at most, and how often each line was decoded. hold,
// when not nil, is received from before each decoding.
type countedBank struct {
	*voiceBank
	mu          sync.Mutex
	now, most   int
	calls       int
	hold        chan struct{}
	fail        func(data []byte) bool
	entered     chan struct{} // receives as a decoding begins, when not nil
	goroutines0 int
}

func newCountedBank(t *testing.T, fsys fs.FS) *countedBank {
	c := &countedBank{goroutines0: runtime.NumGoroutine()}
	c.voiceBank = &voiceBank{fsys: fsys, decode: func(data []byte) (*audio.Sound, error) {
		c.mu.Lock()
		c.now++
		c.calls++
		c.most = max(c.most, c.now)
		hold, entered, fail := c.hold, c.entered, c.fail
		c.mu.Unlock()
		if entered != nil {
			entered <- struct{}{}
		}
		if hold != nil {
			<-hold
		}
		defer func() { c.mu.Lock(); c.now--; c.mu.Unlock() }()
		if fail != nil && fail(data) {
			return nil, errors.New("not a sound")
		}
		return audio.DecodeSound(data)
	}}
	return c
}

func (c *countedBank) counts() (calls, most int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.calls, c.most
}

// idle waits until no goroutine of the bank is at work.
func (c *countedBank) idle(t *testing.T) {
	t.Helper()
	waitFor(t, "the bank's goroutine to end", func() bool { c.voiceBank.mu.Lock(); defer c.voiceBank.mu.Unlock(); return !c.running })
}

// Let go of while a line is decoded and asked for again at once: the goroutine
// at work ends after its line, only then does the next begin, and that one
// decodes every line. Never two at once.
func TestVoiceBankOneDecoderThroughForget(t *testing.T) {
	c := newCountedBank(t, assets.Voices)
	c.hold, c.entered = make(chan struct{}), make(chan struct{}, 100)
	c.prepare()
	<-c.entered // inside the first line
	c.forget()
	c.prepare()
	c.prepare()
	time.Sleep(5 * time.Millisecond)
	if calls, most := c.counts(); calls != 1 || most != 1 {
		t.Fatalf("with the first decoder still in its line: %d decodings begun, %d at once", calls, most)
	}
	c.hold <- struct{}{} // the stale one ends its line
	<-c.entered          // and the next begins, from the first line
	if c.line("voice/check") != nil {
		t.Fatal("the line decoded for what was let go of was kept")
	}
	close(c.hold)
	waitFor(t, "every line", c.ready)
	c.idle(t)
	if calls, most := c.counts(); calls != 1+42 || most != 1 {
		t.Errorf("%d decodings, %d at once, want 43 and 1", calls, most)
	}
}

// Let go of with nobody asking again: the goroutine ends and nothing is
// decoded until the next prepare, which is not lost however it falls.
func TestVoiceBankForgetAndPrepare(t *testing.T) {
	c := newCountedBank(t, assets.Voices)
	c.hold, c.entered = make(chan struct{}), make(chan struct{}, 1000)
	c.prepare()
	<-c.entered
	for range 5 {
		c.forget()
	}
	c.hold <- struct{}{}
	c.idle(t)
	time.Sleep(5 * time.Millisecond)
	if calls, _ := c.counts(); calls != 1 {
		t.Fatalf("%d decodings after the lines were let go of, want the one that was going", calls)
	}
	if done, _ := c.settled(); done || c.line("voice/check") != nil {
		t.Fatal("lines kept after forget")
	}
	// Asked for while the stale one ends, let go of, asked for again.
	c.prepare()
	<-c.entered
	c.forget()
	c.prepare()
	c.forget()
	c.prepare()
	close(c.hold)
	waitFor(t, "every line", c.ready)
	c.idle(t)
	if _, most := c.counts(); most != 1 {
		t.Errorf("%d decodings at once", most)
	}
	if c.line("voice/rook-out") == nil {
		t.Error("the last prepare was lost")
	}
}

// prepare and forget from many goroutines at once: one decoder at a time, no
// deadlock, no goroutine left, and the lines there after a last prepare.
func TestVoiceBankPrepareAndForgetTogether(t *testing.T) {
	c := newCountedBank(t, assets.Voices)
	var wg sync.WaitGroup
	var forgets atomic.Int32
	for i := range 8 {
		wg.Go(func() {
			for j := range 200 {
				if (i+j)%3 == 0 {
					c.forget()
					forgets.Add(1)
				} else {
					c.prepare()
				}
				c.line("voice/check")
				runtime.Gosched()
			}
		})
	}
	wg.Wait()
	c.prepare()
	waitFor(t, "every line", c.ready)
	c.idle(t)
	if _, most := c.counts(); most != 1 {
		t.Errorf("%d decodings at once, want never more than 1", most)
	}
	waitFor(t, "the goroutines to end", func() bool { return runtime.NumGoroutine() <= c.goroutines0 })
}

// failFS is the voices with files that cannot be read.
type failFS struct {
	fs.FS
	bad map[string]bool
}

func (f failFS) Open(name string) (fs.File, error) {
	if f.bad[name] {
		return nil, errors.New("read error")
	}
	return f.FS.Open(name)
}

// Lines that cannot be read or decoded are left out and counted; the others
// are said; the bank is settled but not ready; nothing is tried again until
// the lines are let go of, after which a decoder that works gives them all.
func TestVoiceBankFailures(t *testing.T) {
	check, _ := fs.ReadFile(assets.Voices, "voice/check.ogg")
	rook, _ := fs.ReadFile(assets.Voices, "voice/rook-out.ogg")
	pawn, _ := fs.ReadFile(assets.Voices, "voice/pawn-advance.ogg")
	if check == nil || rook == nil || pawn == nil {
		t.Fatal("the lines of the test are not in assets")
	}
	three := fstest.MapFS{"voice/check.ogg": {Data: check}, "voice/rook-out.ogg": {Data: rook}, "voice/pawn-advance.ogg": {Data: pawn}}
	is := func(want []byte) func([]byte) bool {
		return func(d []byte) bool { return &d[0] == &want[0] || string(d) == string(want) }
	}
	for name, tc := range map[string]struct {
		fsys   fs.FS
		fail   func([]byte) bool
		failed int
		there  []string
		gone   []string
	}{
		"all decode":       {three, nil, 0, []string{"voice/check", "voice/rook-out", "voice/pawn-advance"}, nil},
		"one not decoded":  {three, is(rook), 1, []string{"voice/check", "voice/pawn-advance"}, []string{"voice/rook-out"}},
		"one not read":     {failFS{three, map[string]bool{"voice/check.ogg": true}}, nil, 1, []string{"voice/rook-out", "voice/pawn-advance"}, []string{"voice/check"}},
		"two fail":         {failFS{three, map[string]bool{"voice/check.ogg": true}}, is(rook), 2, []string{"voice/pawn-advance"}, []string{"voice/check", "voice/rook-out"}},
		"all fail":         {three, func([]byte) bool { return true }, 3, nil, []string{"voice/check", "voice/rook-out", "voice/pawn-advance"}},
		"the folder wrong": {fstest.MapFS{"voice/check.ogg": {Data: check}, "voice/check.wav": {Data: check}}, nil, 1, nil, []string{"voice/check"}},
	} {
		t.Run(name, func(t *testing.T) {
			c := newCountedBank(t, tc.fsys)
			c.fail = tc.fail
			c.prepare()
			waitFor(t, "the end of the decoding", func() bool { done, _ := c.settled(); return done })
			if _, failed := c.settled(); failed != tc.failed || c.ready() != (tc.failed == 0) {
				t.Errorf("%d failed, ready %v; want %d failed", failed, c.ready(), tc.failed)
			}
			for _, l := range tc.there {
				if s := c.line(l); s == nil || s.Play() == nil {
					t.Errorf("%s cannot be said", l)
				}
			}
			for _, l := range tc.gone {
				if c.line(l) != nil {
					t.Errorf("%s is there", l)
				}
			}
			// Asked for with every move: nothing is decoded again.
			calls, _ := c.counts()
			for range 100 {
				c.prepare()
			}
			c.idle(t)
			time.Sleep(2 * time.Millisecond)
			if again, _ := c.counts(); again != calls {
				t.Errorf("%d decodings after the failure, want none", again-calls)
			}
			// Let go of, and with a decoder and files that work.
			c.mu.Lock()
			c.fail = nil
			c.mu.Unlock()
			if _, ok := tc.fsys.(failFS); ok || name == "the folder wrong" {
				c.voiceBank.mu.Lock()
				c.fsys = three
				c.voiceBank.mu.Unlock()
			}
			c.forget()
			c.prepare()
			waitFor(t, "every line", c.ready)
			if c.line("voice/check") == nil || c.line("voice/rook-out") == nil {
				t.Error("lines missing after they were let go of and decoded again")
			}
		})
	}
}

// voicedStudy is the simulation page on a game of three moves, the piece
// voice on. show publishes the study as it is now.
func voicedStudy(t *testing.T) (st *local.Study, a *App, vt *voiceTest, show func()) {
	t.Helper()
	vt = newVoiceTest(t)
	old, oldS := moveVoices, moveSounds
	moveVoices, moveSounds = vt.v, &fakeSounds{}
	t.Cleanup(func() { moveVoices, moveSounds = old, oldS })
	f, a, tt := start(t)
	notify(f, tt, core.Navigate{To: core.PageHome})
	publishSettings(f, tt, settings.Snapshot{MoveSound: true, PieceVoice: true})
	st = local.NewStudy()
	st.Edit((*local.Editor).Standard)
	st.Start()
	play := func(moves ...string) {
		for _, s := range moves {
			m := parseMove(t, s)
			st.Tap(m.From)
			st.Tap(m.To)
		}
	}
	play("h2e2", "h9g7", "h0g2")
	show = func() {
		t.Helper()
		f.l.Snapshot(st.Snapshot())
		tt.Frame()
		wantPath(t, a, "/game/editor")
	}
	f.l.Snapshot(st.Snapshot())
	notify(f, tt, core.Navigate{To: core.PageGame, Arg: page.EditorArg})
	tt.Advance(time.Second)
	return st, a, vt, show
}

// The simulation ends, begins again and is set up anew on one page: each of
// these ends the voice of the game before, waiting or going, and the first
// move after is called as a first move is.
func TestVoiceEndsWithTheStudy(t *testing.T) {
	move := func(a *App) {
		a.env.Lifted(rookOut)
		a.env.Landed(false, rules.ReasonNone)
	}
	for name, end := range map[string]func(*local.Study){
		"end":     (*local.Study).End,
		"restart": (*local.Study).Restart,
	} {
		t.Run(name, func(t *testing.T) {
			// 30 ms after the move: its line is never said.
			st, a, vt, show := voicedStudy(t)
			move(a)
			vt.wait(afterLanding / 2)
			end(st)
			show()
			if len(vt.timers) != 0 {
				t.Errorf("%d lines still wait", len(vt.timers))
			}
			vt.wait(2 * time.Second)
			vt.saidAndStopped(0)

			// While the line is said: it stops.
			st, a, vt, show = voicedStudy(t)
			move(a)
			vt.wait(afterLanding + 100*time.Millisecond)
			end(st)
			show()
			vt.saidAndStopped(1, "voice/rook-out")
		})
	}

	// Ended, set up and begun at once, with a move right after: called.
	st, a, vt, show := voicedStudy(t)
	a.env.Lifted(pawnBlk)
	st.End()
	show()
	st.Edit((*local.Editor).Standard)
	show()
	st.Start()
	show()
	move(a)
	vt.wait(afterLanding)
	vt.saidAndStopped(0, "voice/rook-out")
}

// Going through the moves of the simulation, back to its start and onto
// another line is the same game: the line of the move just made is said, as
// is that of the checkmate that ends it.
func TestVoiceStaysWithTheStudy(t *testing.T) {
	for name, do := range map[string]func(*local.Study){
		"the same game": func(*local.Study) {},
		"to the start":  func(st *local.Study) { st.Jump(0) },
		"a step back":   func(st *local.Study) { st.Step(-1) },
		"another line": func(st *local.Study) {
			st.Jump(0)
			m, _ := rules.ParseMove("b2e2")
			st.Tap(m.From)
			st.Tap(m.To)
			st.Branch(true)
			if s := st.Snapshot(); s.Total != 1 || !s.Playing {
				panic("the branch did not replace the line")
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			st, a, vt, show := voicedStudy(t)
			a.env.Lifted(rookOut)
			a.env.Landed(true, rules.ReasonCheckmate)
			vt.wait(afterLanding / 2)
			do(st)
			show()
			vt.wait(afterLanding)
			vt.wait(lineLength)
			vt.saidAndStopped(0, "voice/checkmate")
		})
	}
}

// A sandbox opened over a game, reset and closed: the line waiting belongs
// to what was before and is not said after.
func TestVoiceEndsWithTheSandbox(t *testing.T) {
	open := local.SandboxSnapshot{Active: true, Board: startBoard(), Total: 2, Ply: 2, CanUndo: true}
	reset := local.SandboxSnapshot{Active: true, Board: startBoard()}
	for name, c := range map[string]struct{ from, to local.SandboxSnapshot }{
		"opened": {local.SandboxSnapshot{}, open},
		"reset":  {open, reset},
		"closed": {open, local.SandboxSnapshot{}},
	} {
		t.Run(name, func(t *testing.T) {
			_, a, tt, vt := voicedGame(t)
			a.Sandbox.Set(c.from)
			tt.Frame()
			a.env.Lifted(rookOut)
			a.env.Landed(false, rules.ReasonNone)
			vt.wait(afterLanding / 2)
			a.Sandbox.Set(c.to)
			tt.Frame()
			vt.wait(2 * time.Second)
			vt.saidAndStopped(0)
			// And the next move is called.
			a.env.Lifted(pawnBlk)
			a.env.Landed(false, rules.ReasonNone)
			vt.wait(afterLanding)
			vt.saidAndStopped(0, "voice/pawn-advance-black")
		})
	}
	// A trial move among others: the same sandbox.
	_, a, tt, vt := voicedGame(t)
	a.Sandbox.Set(open)
	tt.Frame()
	a.env.Lifted(rookOut)
	a.env.Landed(false, rules.ReasonNone)
	next := open
	next.Total, next.Ply = 3, 3
	a.Sandbox.Set(next)
	tt.Frame()
	next.Ply = 1 // looked at an earlier one
	a.Sandbox.Set(next)
	tt.Frame()
	vt.wait(afterLanding)
	vt.saidAndStopped(0, "voice/rook-out")
}
