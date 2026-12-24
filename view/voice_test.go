package view

import (
	"fmt"
	"io/fs"
	"os"
	"slices"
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
	timers []struct {
		at time.Duration
		f  func()
	}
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
		after: func(d time.Duration, f func()) {
			vt.timers = append(vt.timers, struct {
				at time.Duration
				f  func()
			}{vt.clock + d, f})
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
