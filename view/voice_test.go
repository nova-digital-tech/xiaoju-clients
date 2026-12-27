package view

import (
	"fmt"
	"github.com/egoist/mygo/audio"
	"github.com/nova-digital-tech/xiaoju-clients/core"
	"io/fs"
	"os"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/assets"
	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/core/settings"
)

// Every call a move can have has its line, every line is used and decodes,
// and none is long.
func TestVoiceLines(t *testing.T) {
	motions := map[rules.Kind][]board.Motion{
		rules.Rook:    {board.Out, board.Advance, board.Retreat, board.Across, board.Capture},
		rules.Knight:  {board.Out, board.Advance, board.Retreat, board.Capture},
		rules.Cannon:  {board.Center, board.Advance, board.Retreat, board.Across, board.Capture},
		rules.Pawn:    {board.Advance, board.Across, board.Capture},
		rules.Bishop:  {board.Advance, board.Retreat, board.Capture},
		rules.Advisor: {board.Advance, board.Retreat, board.Capture},
		rules.King:    {board.Advance, board.Retreat, board.Across},
	}
	used := []string{"voice/check", "voice/checkmate", "voice/stalemate", voiceFile(board.Call{Motion: board.Capture})}
	for k, ms := range motions {
		for _, m := range ms {
			for _, c := range []rules.Color{rules.Red, rules.Black} {
				used = append(used, voiceFile(board.Call{Kind: k, Color: c, Motion: m}))
			}
		}
	}
	lines, err := voiceLines(assets.Voices)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range used {
		if lines[f] == nil {
			t.Errorf("no line %s", f)
		}
	}
	for f, s := range lines {
		if !slices.Contains(used, f) {
			t.Errorf("line %s is never said", f)
		}
		if d := s.Duration(); d < 200*time.Millisecond || d > time.Second {
			t.Errorf("%s lasts %v", f, d)
		}
	}
	if voiceFile(board.Call{}) != "" {
		t.Error("the zero call has a line")
	}
}

// A line may be a WAV or an Ogg Vorbis file: rook-out encoded as a recording
// will be (testdata/rook-out.ogg, mono, 24 kHz, oggenc -b 48) decodes to the
// length of the line in assets, next to a WAV; one name with both files, or
// another extension, is refused.
func TestVoiceLineFormats(t *testing.T) {
	ogg, err := os.ReadFile("testdata/rook-out.ogg")
	if err != nil {
		t.Fatal(err)
	}
	line, err := fs.ReadFile(assets.Voices, "voice/rook-out.ogg")
	if err != nil {
		t.Fatal(err)
	}
	wav := assets.Knock
	lines, err := voiceLines(fstest.MapFS{"voice/rook-out.ogg": {Data: ogg}, "voice/check.ogg": {Data: line}, "voice/knock.wav": {Data: wav}})
	if err != nil {
		t.Fatal(err)
	}
	if lines["voice/rook-out"] == nil || lines["voice/check"] == nil || lines["voice/knock"] == nil || len(lines) != 3 {
		t.Fatalf("lines %v", lines)
	}
	if d, w := lines["voice/rook-out"].Duration(), lines["voice/check"].Duration(); d < w-20*time.Millisecond || d > w+20*time.Millisecond {
		t.Errorf("the 24 kHz line lasts %v, the one in assets %v", d, w)
	}
	for name, fsys := range map[string]fstest.MapFS{
		"both":  {"voice/rook-out.ogg": {Data: ogg}, "voice/rook-out.wav": {Data: wav}},
		"other": {"voice/rook-out.mp3": {Data: wav}},
	} {
		if _, err := voiceLines(fsys); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

// fakeLine is a line the test plays: it plays for its length on the test's
// clock until stopped.
type fakeLine struct {
	file      string
	start     time.Duration
	clock     *time.Duration
	stopped   bool
	durations time.Duration
}

func (f *fakeLine) Position() time.Duration { return min(*f.clock-f.start, f.durations) }
func (f *fakeLine) Duration() time.Duration { return f.durations }
func (f *fakeLine) Playing() bool           { return !f.stopped && *f.clock-f.start < f.durations }
func (f *fakeLine) Stop()                   { f.stopped = true }

type voiceTest struct {
	t      *testing.T
	v      *voicer
	clock  time.Duration
	said   []*fakeLine
	timers []voiceTimer
	ids    int
}

// voiceTimer is a line waiting to be said.
type voiceTimer struct {
	id int
	at time.Duration
	f  func()
}

const lineLength = 500 * time.Millisecond

func newVoiceTest(t *testing.T) *voiceTest {
	vt := &voiceTest{t: t}
	vt.v = &voicer{
		play: func(file string) line {
			l := &fakeLine{file: file, start: vt.clock, clock: &vt.clock, durations: lineLength}
			vt.said = append(vt.said, l)
			return l
		},
		after: func(d time.Duration, f func()) func() {
			vt.ids++
			id := vt.ids
			vt.timers = append(vt.timers, voiceTimer{id, vt.clock + d, f})
			return func() {
				vt.timers = slices.DeleteFunc(vt.timers, func(tm voiceTimer) bool { return tm.id == id })
			}
		},
		now: func() time.Time { return time.Unix(1000, 0).Add(vt.clock) },
	}
	return vt
}

// wait moves the clock on and fires the timers due.
func (vt *voiceTest) wait(d time.Duration) {
	vt.clock += d
	ts := vt.timers
	vt.timers = nil
	for _, tm := range ts {
		if tm.at <= vt.clock {
			tm.f()
		} else {
			vt.timers = append(vt.timers, tm)
		}
	}
}

func (vt *voiceTest) want(files ...string) {
	vt.t.Helper()
	var got []string
	for _, l := range vt.said {
		got = append(got, l.file)
	}
	if !slices.Equal(got, files) {
		vt.t.Fatalf("said %q, want %q", got, files)
	}
}

var (
	rookOut  = board.Call{Kind: rules.Rook, Color: rules.Red, Motion: board.Out}
	pawnBlk  = board.Call{Kind: rules.Pawn, Color: rules.Black, Motion: board.Advance}
	horseCap = board.Call{Kind: rules.Knight, Color: rules.Black, Motion: board.Capture}
)

// move lifts c and lands it after d, giving check or not.
func (vt *voiceTest) move(c board.Call, d time.Duration, check bool) {
	vt.v.lift(c)
	vt.wait(d)
	vt.v.land(check, rules.ReasonNone)
}

// Moves at a game's pace are each called, after their knock; in a burst only
// the first is.
func TestVoiceCallsAtGamePace(t *testing.T) {
	vt := newVoiceTest(t)
	vt.move(rookOut, 600*time.Millisecond, false)
	vt.want() // the knock is heard alone first
	vt.wait(afterLanding)
	vt.want("voice/rook-out")
	vt.wait(time.Second)
	vt.move(pawnBlk, 400*time.Millisecond, false)
	vt.wait(afterLanding)
	vt.want("voice/rook-out", "voice/pawn-advance-black")
	vt.wait(time.Second)
	for range 5 { // a burst
		vt.move(horseCap, 100*time.Millisecond, false)
		vt.wait(100 * time.Millisecond)
	}
	vt.want("voice/rook-out", "voice/pawn-advance-black", "voice/knight-capture")
	vt.wait(quietPause)
	vt.move(rookOut, 600*time.Millisecond, false) // the burst is over
	vt.wait(afterLanding)
	vt.want("voice/rook-out", "voice/pawn-advance-black", "voice/knight-capture", "voice/rook-out")
}

// A call does not cut the one before: a move landing while a line plays is
// not called.
func TestVoiceDoesNotCut(t *testing.T) {
	vt := newVoiceTest(t)
	vt.move(rookOut, 600*time.Millisecond, false)
	vt.wait(afterLanding)
	vt.said[0].durations = 3 * time.Second
	vt.wait(time.Second)
	vt.move(pawnBlk, 600*time.Millisecond, false)
	vt.wait(time.Second)
	vt.want("voice/rook-out")
}

// A move that gives check has one line, 将军, not its call as well; a move
// with nothing to call says nothing, and a line waiting is dropped once the
// next move goes up.
func TestVoiceCheck(t *testing.T) {
	vt := newVoiceTest(t)
	vt.move(horseCap, 600*time.Millisecond, true)
	vt.wait(time.Second)
	vt.want("voice/check")

	vt.wait(time.Second)
	vt.move(board.Call{}, 600*time.Millisecond, true) // a jump in a replay: nothing to call
	vt.wait(time.Second)
	vt.want("voice/check")

	vt.wait(time.Second)
	vt.move(rookOut, 600*time.Millisecond, false)
	vt.v.lift(pawnBlk) // the next move went up before the line
	vt.wait(time.Second)
	vt.want("voice/check")
}

// A checkmate, which is a check too, has 绝杀 alone; a stalemate has 困毙 alone.
func TestVoiceMate(t *testing.T) {
	for mate, line := range map[rules.Reason]string{rules.ReasonCheckmate: "voice/checkmate", rules.ReasonStalemate: "voice/stalemate"} {
		vt := newVoiceTest(t)
		vt.v.lift(rookOut)
		vt.wait(600 * time.Millisecond)
		vt.v.land(mate == rules.ReasonCheckmate, mate)
		vt.wait(time.Second)
		vt.want(line)
	}
}

// Turning the voice off stops the line and drops the one waiting.
func TestVoiceClear(t *testing.T) {
	vt := newVoiceTest(t)
	vt.move(rookOut, 600*time.Millisecond, false)
	vt.wait(afterLanding)
	vt.wait(time.Second)
	vt.move(pawnBlk, 600*time.Millisecond, false)
	vt.v.clear()
	vt.wait(time.Second)
	vt.want("voice/rook-out")
	vt.move(rookOut, 600*time.Millisecond, false)
	vt.wait(100 * time.Millisecond)
	vt.v.clear()
	if !vt.said[len(vt.said)-1].stopped {
		t.Error("the line was not stopped")
	}
}

// fakeVoices records what the listener asks of the piece voice.
type fakeVoices struct{ calls []string }

func (f *fakeVoices) lift(c board.Call) { f.calls = append(f.calls, "lift "+voiceFile(c)) }
func (f *fakeVoices) land(check bool, mate rules.Reason) {
	f.calls = append(f.calls, fmt.Sprintf("land %v %s", check, mate))
}
func (f *fakeVoices) clear() { f.calls = append(f.calls, "clear") }

// The voice is heard only with both the move sound and the piece voice on.
func TestPieceVoiceSwitch(t *testing.T) {
	fv := &fakeVoices{}
	old, oldS := moveVoices, moveSounds
	moveVoices, moveSounds = fv, &fakeSounds{}
	t.Cleanup(func() { moveVoices, moveSounds = old, oldS })
	f, a, tt := start(t)
	want := func(calls ...string) {
		t.Helper()
		if !slices.Equal(fv.calls, calls) {
			t.Fatalf("calls %q, want %q", fv.calls, calls)
		}
		fv.calls = nil
	}
	publishSettings(f, tt, settings.Snapshot{MoveSound: true, PieceVoice: true})
	a.env.Lifted(rookOut)
	a.env.Landed(true, rules.ReasonCheckmate)
	want("lift voice/rook-out", "land true checkmate")
	publishSettings(f, tt, settings.Snapshot{MoveSound: true, PieceVoice: false})
	a.env.Lifted(rookOut)
	a.env.Landed(true, rules.ReasonNone)
	want("clear")
	publishSettings(f, tt, settings.Snapshot{MoveSound: false, PieceVoice: true})
	a.env.Lifted(rookOut)
	a.env.Landed(true, rules.ReasonNone)
	want("clear")
}

// slowBank is a bank of the real lines whose decoder waits for the test: each
// value sent to step lets one line be decoded. order is what was decoded.
func slowBank(t *testing.T) (b *voiceBank, step chan struct{}, order func() []string) {
	t.Helper()
	step = make(chan struct{})
	var mu sync.Mutex
	var got []string
	names := map[string]string{}
	files, err := voiceFiles(assets.Voices)
	if err != nil {
		t.Fatal(err)
	}
	for name, f := range files {
		data, _ := fs.ReadFile(assets.Voices, f)
		names[string(data)] = name
	}
	decode := func(data []byte) (*audio.Sound, error) {
		<-step
		mu.Lock()
		got = append(got, names[string(data)])
		mu.Unlock()
		return audio.DecodeSound(data)
	}
	return &voiceBank{fsys: assets.Voices, decode: decode}, step, func() []string {
		mu.Lock()
		defer mu.Unlock()
		return slices.Clone(got)
	}
}

// waitFor fails unless ok comes true soon.
func waitFor(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for range 2000 {
		if ok() {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("%s: not in two seconds", what)
}

// The lines are decoded by one goroutine, however many ask, each once, the
// lines of a check, a mate and a capture first; asking for a line never waits
// for the decoder.
func TestVoiceBank(t *testing.T) {
	b, step, order := slowBank(t)
	// Twenty at once: one decoder, which the order and the count below show
	// (and TestVoiceBankOneDecoderThroughForget counts those at work).
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(b.prepare)
	}
	wg.Wait()
	// Nothing decoded yet: a line asked for is not there, at once.
	at := time.Now()
	if b.line("voice/check") != nil || time.Since(at) > 50*time.Millisecond {
		t.Fatalf("a line not decoded: %v after %v", b.line("voice/check"), time.Since(at))
	}
	for range 4 {
		step <- struct{}{}
	}
	waitFor(t, "the first lines", func() bool { return b.line("voice/capture") != nil })
	if got := order(); !slices.Equal(got, firstVoices) {
		t.Errorf("decoded first %q, want %q", got, firstVoices)
	}
	if b.line("voice/rook-out") != nil {
		t.Error("a later line is there before it was decoded")
	}
	b.prepare() // again while at work: no second goroutine
	close(step)
	waitFor(t, "every line", b.ready)
	got := order()
	slices.Sort(got)
	if len(got) != 42 || len(slices.Compact(got)) != 42 {
		t.Errorf("%d lines decoded, %d different, want 42 once each", len(got), len(slices.Compact(got)))
	}
	b.prepare() // done: nothing more
	time.Sleep(2 * time.Millisecond)
	if len(order()) != 42 {
		t.Errorf("after the end: %d decoded", len(order()))
	}
}

// Lines let go of while they are decoded stay gone: what the goroutine had in
// hand is dropped, and the next prepare decodes them anew.
func TestVoiceBankForget(t *testing.T) {
	b, step, order := slowBank(t)
	b.prepare()
	step <- struct{}{}
	waitFor(t, "the first line", func() bool { return b.line("voice/check") != nil })
	playing := b.line("voice/check")
	b.forget()
	step <- struct{}{} // the line the goroutine was at
	waitFor(t, "the goroutine to end", func() bool { return len(order()) == 2 })
	time.Sleep(5 * time.Millisecond)
	if b.line("voice/check") != nil || b.line("voice/checkmate") != nil {
		t.Fatal("lines came back after they were let go of")
	}
	if playing.Duration() == 0 {
		t.Error("the sound in use was emptied")
	}
	b.prepare()
	close(step)
	waitFor(t, "every line again", b.ready)
	if b.line("voice/check") == nil || b.line("voice/rook-out") == nil {
		t.Error("lines are missing after the second prepare")
	}
}

// A line that does not decode is left out, and the others are there.
func TestVoiceBankBadLine(t *testing.T) {
	line, _ := fs.ReadFile(assets.Voices, "voice/check.ogg")
	b := &voiceBank{decode: audio.DecodeSound, fsys: fstest.MapFS{"voice/check.ogg": {Data: line}, "voice/rook-out.ogg": {Data: []byte("not a sound")}}}
	b.prepare()
	waitFor(t, "the lines", func() bool { done, _ := b.settled(); return done })
	if b.line("voice/check") == nil || b.line("voice/rook-out") != nil {
		t.Errorf("check %v, the bad line %v", b.line("voice/check"), b.line("voice/rook-out"))
	}
}

// The first move called does not wait for the lines: with a decoder that never
// answers, lift and land return at once, the move goes uncalled, and no line of
// it is said later.
func TestFirstMoveDoesNotWait(t *testing.T) {
	b, step, _ := slowBank(t)
	old := theVoices
	theVoices = b
	t.Cleanup(func() { theVoices = old; close(step) })
	theVoicer().mu.Lock()
	before := theVoicer().speaking // of an earlier test
	theVoicer().last = time.Time{}
	theVoicer().mu.Unlock()
	at := time.Now()
	lazyVoicer{}.lift(board.Call{Kind: rules.Cannon, Motion: board.Across})
	lazyVoicer{}.land(false, rules.ReasonNone)
	if d := time.Since(at); d > 50*time.Millisecond {
		t.Fatalf("the first move took %v with the decoder stuck", d)
	}
	time.Sleep(afterLanding + 40*time.Millisecond) // when the line would be said
	theVoicer().mu.Lock()
	said := theVoicer().speaking
	theVoicer().mu.Unlock()
	if said != before {
		t.Error("a line was said that was not decoded")
	}
}

// The lines are decoded as the user comes near a game with the piece voice
// on, not on the home page and not with the voice off; turned on later, they
// are decoded then; let go of when memory is short, they come back for the
// next game.
func TestVoicesPreparedNearAGame(t *testing.T) {
	var n atomic.Int32
	old := theVoices
	theVoices = &voiceBank{fsys: assets.Voices, decode: func(d []byte) (*audio.Sound, error) { n.Add(1); return audio.DecodeSound(d) }}
	t.Cleanup(func() { theVoices = old })
	done := func(want int32) {
		t.Helper()
		waitFor(t, "the lines", func() bool { return n.Load() == want })
		time.Sleep(5 * time.Millisecond)
		if n.Load() != want {
			t.Fatalf("%d lines decoded, want %d", n.Load(), want)
		}
	}
	g := onlineGame()
	f, _, tt := start(t)
	publishSettings(f, tt, settings.Snapshot{MoveSound: true, PieceVoice: false})
	notify(f, tt, core.Navigate{To: core.PageHome})
	notify(f, tt, core.Navigate{To: core.PageMode, Arg: g.Game + "/" + g.Mode})
	tt.Advance(time.Second)
	done(0) // the voice is off

	publishSettings(f, tt, settings.Snapshot{MoveSound: true, PieceVoice: true})
	notify(f, tt, core.Navigate{To: core.PageHome})
	tt.Advance(time.Second)
	done(0) // on, but the home page is no step before a game
	notify(f, tt, core.Navigate{To: core.PageMode, Arg: g.Game + "/" + g.Mode})
	done(42)
	publishOnline(f, tt, g)
	notify(f, tt, core.Navigate{To: core.PageGame, Arg: g.GameID})
	notify(f, tt, core.Navigate{To: core.PageMode, Arg: g.Game + "/" + g.Mode})
	done(42) // kept from game to game

	ReleaseMemory()
	if theVoices.line("voice/check") != nil {
		t.Fatal("the lines are kept through a memory warning")
	}
	notify(f, tt, core.Navigate{To: core.PageGame, Arg: g.GameID})
	done(84)
	if theVoices.line("voice/check") == nil {
		t.Error("no lines for the game after a memory warning")
	}
}
