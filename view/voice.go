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
	lift(board.Call) // a moved piece goes up: call the move
	check()          // a piece came down giving check: say 将军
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
func (lazyVoicer) check()            { theVoicer().check() }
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
// connection) only the knocks are heard. The knock's hit is checkAfter long,
// and 将军 follows it or the call before, whichever ends later.
const (
	quietPause = 700 * time.Millisecond
	checkAfter = 100 * time.Millisecond
)

// voicer plays the calls of moves, one at a time. Safe for concurrent use.
type voicer struct {
	play  func(file string) line // nil when there is no such line
	after func(time.Duration, func())
	now   func() time.Time

	mu       sync.Mutex
	last     time.Time // when the last move went up
	speaking line      // the line played last
	called   bool      // the last move was called
	gen      int       // counts moves and clears, so a late 将军 knows it is stale
}

func (v *voicer) lift(c board.Call) {
	v.mu.Lock()
	defer v.mu.Unlock()
	now := v.now()
	quiet := v.last.IsZero() || now.Sub(v.last) >= quietPause
	v.last, v.called = now, false
	v.gen++
	if !quiet || v.speaking != nil && v.speaking.Playing() {
		return
	}
	if f := voiceFile(c); f != "" {
		if l := v.play(f); l != nil {
			v.speaking, v.called = l, true
		}
	}
}

func (v *voicer) check() {
	v.mu.Lock()
	defer v.mu.Unlock()
	if !v.called {
		return // a move of a burst, or one the voice did not call
	}
	wait := checkAfter
	if s := v.speaking; s != nil && s.Playing() {
		wait = max(wait, s.Duration()-s.Position())
	}
	gen := v.gen
	v.after(wait, func() {
		v.mu.Lock()
		defer v.mu.Unlock()
		if v.gen == gen {
			if l := v.play("voice/check.wav"); l != nil {
				v.speaking = l
			}
		}
	})
}

func (v *voicer) clear() {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.gen++
	v.called = false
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
