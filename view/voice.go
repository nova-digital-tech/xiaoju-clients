package view

import (
	"io/fs"
	"sync"
	"time"

	"github.com/egoist/mygo/audio"
	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/assets"
	"github.com/nova-digital-tech/xiaoju-clients/core/board"
)

// moveVoices calls the moves aloud; tests replace it.
var moveVoices voices = lazyVoicer{}

// voices is what the listener asks of the piece voice.
type voices interface {
	lift(board.Call) // a moved piece goes up: note what its move is called
	land(check bool) // it came down, giving check or not: say one line
	clear()          // the switch went off: stop, and say nothing waiting
}

type lazyVoicer struct{}

var theVoicer = sync.OnceValue(func() *voicer {
	lines := map[string]*audio.Sound{}
	files, _ := fs.Glob(assets.Voices, "voice/*.wav")
	for _, f := range files {
		b, _ := fs.ReadFile(assets.Voices, f)
		s, err := audio.DecodeSound(b)
		if err != nil {
			panic(err) // embedded, so a broken build; the tests catch it
		}
		lines[f] = s
	}
	return &voicer{
		play: func(file string) line {
			s := lines[file]
			if s == nil {
				return nil
			}
			return s.Play()
		},
		after: func(d time.Duration, f func()) { time.AfterFunc(d, f) },
		now:   time.Now,
	}
})

func (lazyVoicer) lift(c board.Call) { theVoicer().lift(c) }
func (lazyVoicer) land(check bool)   { theVoicer().land(check) }
func (lazyVoicer) clear()            { theVoicer().clear() }

// line is what a voicer needs of a playing *audio.Player.
type line interface {
	Playing() bool
	Position() time.Duration
	Duration() time.Duration
	Stop()
}

// Only a move that comes quietPause or more after the one before is called:
// in a burst of moves (replay played fast, moves caught up after a lost
// connection) only the knocks are heard. A move has one line, said
// afterLanding after its knock so the knock is heard clear: 将军 when it gives
// check, its own call otherwise.
const (
	quietPause   = 700 * time.Millisecond
	afterLanding = 60 * time.Millisecond
)

// voicer plays the calls of moves, one at a time. Safe for concurrent use.
type voicer struct {
	play  func(file string) line // nil when there is no such line
	after func(time.Duration, func())
	now   func() time.Time

	mu       sync.Mutex
	last     time.Time // when the last move went up
	call     string    // the line of the move in the air, "" when it is not called
	speaking line      // the line played last
	gen      int       // counts moves and clears, so a late line knows it is stale
}

func (v *voicer) lift(c board.Call) {
	v.mu.Lock()
	defer v.mu.Unlock()
	now := v.now()
	quiet := v.last.IsZero() || now.Sub(v.last) >= quietPause
	v.last, v.call = now, ""
	v.gen++
	if quiet {
		v.call = voiceFile(c)
	}
}

func (v *voicer) land(check bool) {
	v.mu.Lock()
	defer v.mu.Unlock()
	file := v.call
	v.call = ""
	if file == "" || v.speaking != nil && v.speaking.Playing() {
		return // a move of a burst, one with nothing to call, or a line still going
	}
	if check {
		file = "voice/check.wav"
	}
	gen := v.gen
	v.after(afterLanding, func() {
		v.mu.Lock()
		defer v.mu.Unlock()
		if v.gen == gen {
			if l := v.play(file); l != nil {
				v.speaking = l
			}
		}
	})
}

func (v *voicer) clear() {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.gen++
	v.call = ""
	if v.speaking != nil {
		v.speaking.Stop()
	}
}

var kindNames = [...]string{rules.King: "king", rules.Advisor: "advisor", rules.Bishop: "bishop", rules.Knight: "knight", rules.Rook: "rook", rules.Cannon: "cannon", rules.Pawn: "pawn"}

var motionNames = [...]string{board.Advance: "advance", board.Retreat: "retreat", board.Across: "across", board.Out: "out", board.Center: "center", board.Capture: "capture"}

// voiceFile is the line of call c in assets.Voices, "" for none. Black's
// pawn, bishop, advisor and king have names of their own (卒, 象, 士, 将);
// taking a dark piece is 吃子.
func voiceFile(c board.Call) string {
	if c.Motion == board.Capture && c.Kind == rules.NoKind {
		return "voice/capture.wav"
	}
	if c.Motion == board.NoMotion || c.Kind == rules.NoKind {
		return ""
	}
	name := kindNames[c.Kind] + "-" + motionNames[c.Motion]
	switch c.Kind {
	case rules.Pawn, rules.Bishop, rules.Advisor, rules.King:
		if c.Color == rules.Black {
			name += "-black"
		}
	}
	return "voice/" + name + ".wav"
}
