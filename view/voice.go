package view

import (
	"cmp"
	"fmt"
	"io/fs"
	"log"
	"maps"
	"path"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo/audio"
	_ "github.com/egoist/mygo/audio/vorbis" // a line may be Ogg Vorbis
	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/assets"
	"github.com/nova-digital-tech/xiaoju-clients/core/board"
)

// moveVoices calls the moves aloud; tests replace it.
var moveVoices voices = lazyVoicer{}

// voices is what the listener asks of the piece voice.
type voices interface {
	lift(board.Call)                    // a moved piece goes up: note what its move is called
	land(check bool, mate rules.Reason) // it came down, giving check or not, and checkmate, stalemate or neither: say one line
	// clear ends what the voice was at: the switch went off, the game was left
	// or another began. The line going stops, the one waiting is not said, and
	// the next move is called as the first of a game is.
	clear()
}

// lazyVoicer makes the voicer when the first move is called, not for a mere
// clear. It decodes nothing itself: the lines are the bank's.
type lazyVoicer struct{}

var voicerMade atomic.Bool

var theVoicer = sync.OnceValue(func() *voicer {
	voicerMade.Store(true)
	return &voicer{
		play: func(file string) line {
			s := theVoices.line(file)
			if s == nil {
				return nil // not decoded yet, or no such line: the move goes uncalled
			}
			return s.Play()
		},
		after: func(d time.Duration, f func()) func() {
			t := time.AfterFunc(d, f)
			return func() { t.Stop() }
		},
		now: time.Now,
	}
})

func (lazyVoicer) lift(c board.Call) {
	theVoices.prepare() // if nothing did before: this move may go uncalled, the next will not
	theVoicer().lift(c)
}
func (lazyVoicer) land(check bool, mate rules.Reason) { theVoicer().land(check, mate) }
func (lazyVoicer) clear() {
	if voicerMade.Load() {
		theVoicer().clear()
	}
}

// theVoices are the lines of the piece voice.
var theVoices = &voiceBank{fsys: assets.Voices, decode: audio.DecodeSound}

// voiceBank decodes the lines of the piece voice away from the main thread:
// all of them take some 14 ms, which the first move called once waited for.
// prepare has one goroutine decode them one after another, the lines of a
// check, a checkmate, a stalemate and a capture first; line gives a line that
// is decoded and never waits for one that is not. Safe for concurrent use; the
// lock is not held while a line is decoded.
//
// The lines are the app's, not a game's: leaving a game keeps them (what a game
// leaves behind is the voicer's, see voices.clear). Only forget lets go of them.
//
// Never more than one goroutine decodes. forget cannot stop the one at work in
// the middle of a line: that one ends after the line it is at, and a prepare
// that comes meanwhile is remembered (wanted) and started by it as it ends.
type voiceBank struct {
	fsys   fs.FS
	decode func([]byte) (*audio.Sound, error) // audio.DecodeSound; a test's waits

	mu      sync.Mutex
	lines   map[string]*audio.Sound
	running bool // a goroutine is at work, for the lines of now or for some let go of
	wanted  bool // prepare was called since the last forget
	done    bool // the goroutine of the lines of now ended: lines has every line that decodes
	failed  int  // the lines it could not read or decode
	gen     int  // counts forget, so that what a goroutine decoded before one is dropped
}

// prepare has the lines decoded, unless they are or are being. It returns at
// once. Lines that failed are not tried again until forget: a file that does
// not decode will not the next time either.
func (b *voiceBank) prepare() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.wanted = true
	if b.running || b.done {
		return // at work, perhaps on lines let go of: then it starts these as it ends
	}
	b.running = true
	go b.load(b.gen)
}

// firstVoices are the lines decoded before the others: a game is seldom far from
// one of them.
var firstVoices = []string{"voice/check", "voice/checkmate", "voice/stalemate", "voice/capture"}

func (b *voiceBank) load(gen int) {
	files, err := voiceFiles(b.fsys)
	names := slices.Sorted(maps.Keys(files))
	// The first lines first, the rest by name.
	later := func(name string) int {
		if i := slices.Index(firstVoices, name); i >= 0 {
			return i
		}
		return len(firstVoices)
	}
	slices.SortStableFunc(names, func(x, y string) int { return cmp.Compare(later(x), later(y)) })
	failed, current := 0, true
	if err != nil {
		names, failed = nil, 1 // the folder itself is wrong: no line at all
	}
	for _, name := range names {
		var s *audio.Sound
		// A line that cannot be read or decoded is left out: its moves go
		// uncalled, the others are said. The files are embedded and the tests
		// decode each.
		if data, e := fs.ReadFile(b.fsys, files[name]); e == nil {
			s, _ = b.decode(data)
		}
		b.mu.Lock()
		if current = b.gen == gen; current {
			if s != nil {
				if b.lines == nil {
					b.lines = map[string]*audio.Sound{}
				}
				b.lines[name] = s
			} else {
				failed++
			}
		}
		b.mu.Unlock()
		if !current {
			break // let go of meanwhile: no more of these lines
		}
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	switch {
	case b.gen == gen:
		b.running, b.done, b.failed = false, true, failed
		if failed > 0 {
			log.Printf("view: %d lines of the piece voice could not be decoded", failed) // once for each loading
		}
	case b.wanted:
		go b.load(b.gen) // asked for again while this one was ending: running stays
	default:
		b.running = false
	}
}

// ready is whether every line is decoded.
func (b *voiceBank) ready() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.done && b.failed == 0
}

// settled is whether the decoding ended, with every line or without some, and
// how many it is without. A test or a benchmark waits for this, not for ready,
// which never comes when a line fails.
func (b *voiceBank) settled() (done bool, failed int) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.done, b.failed
}

// line is a decoded line, nil while it is not decoded and for no such line.
func (b *voiceBank) line(file string) *audio.Sound {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.lines[file]
}

// forget lets go of the decoded lines, when the system is short of memory. A
// line that plays keeps its own sound. Nothing is decoded again until the next
// prepare; a goroutine at work ends after its line and keeps nothing.
func (b *voiceBank) forget() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.gen++
	b.lines, b.wanted, b.done, b.failed = nil, false, false, 0
}

// voiceFiles are the files of the lines in voice/ of fsys, keyed by their name
// without the extension: each is a WAV or an Ogg Vorbis file, so a recording
// replaces a line by its name alone.
func voiceFiles(fsys fs.FS) (map[string]string, error) {
	files, err := fs.Glob(fsys, "voice/*")
	if err != nil {
		return nil, err
	}
	named := map[string]string{}
	for _, f := range files {
		name := strings.TrimSuffix(f, path.Ext(f))
		if ext := path.Ext(f); ext != ".wav" && ext != ".ogg" {
			return nil, fmt.Errorf("%s: not a .wav or .ogg file", f)
		}
		if named[name] != "" {
			return nil, fmt.Errorf("%s: two files for one line", name)
		}
		named[name] = f
	}
	return named, nil
}

// voiceLines decodes every line in voice/ of fsys at once, keyed as voiceFiles
// keys them; the tests check the lines with it.
func voiceLines(fsys fs.FS) (map[string]*audio.Sound, error) {
	files, err := voiceFiles(fsys)
	if err != nil {
		return nil, err
	}
	lines := map[string]*audio.Sound{}
	for name, f := range files {
		b, err := fs.ReadFile(fsys, f)
		if err != nil {
			return nil, err
		}
		s, err := audio.DecodeSound(b)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
		lines[name] = s
	}
	return lines, nil
}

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
// afterLanding after its knock so the knock is heard clear: 绝杀 when it
// gives checkmate, 困毙 when it gives stalemate, 将军 when it gives check, its
// own call otherwise.
const (
	quietPause   = 700 * time.Millisecond
	afterLanding = 60 * time.Millisecond
)

// voicer plays the calls of moves, one at a time. Safe for concurrent use.
type voicer struct {
	play  func(file string) line                      // nil when there is no such line
	after func(time.Duration, func()) (cancel func()) // runs f later, unless cancelled
	now   func() time.Time

	mu       sync.Mutex
	last     time.Time // when the last move went up
	call     string    // the line of the move in the air, "" when it is not called
	speaking line      // the line played last
	gen      int       // counts moves and clears, so a late line knows it is stale
	cancel   func()    // of the line waiting to be said; nil for none
}

func (v *voicer) lift(c board.Call) {
	v.mu.Lock()
	defer v.mu.Unlock()
	now := v.now()
	quiet := v.last.IsZero() || now.Sub(v.last) >= quietPause
	v.last, v.call = now, ""
	v.gen++
	v.drop() // the line of the move before, if it still waits, is stale
	if quiet {
		v.call = voiceFile(c)
	}
}

func (v *voicer) land(check bool, mate rules.Reason) {
	v.mu.Lock()
	defer v.mu.Unlock()
	file := v.call
	v.call = ""
	if file == "" || v.speaking != nil && v.speaking.Playing() {
		return // a move of a burst, one with nothing to call, or a line still going
	}
	switch {
	case mate == rules.ReasonCheckmate:
		file = "voice/checkmate"
	case mate == rules.ReasonStalemate:
		file = "voice/stalemate"
	case check:
		file = "voice/check"
	}
	gen := v.gen
	v.drop()
	v.cancel = v.after(afterLanding, func() {
		v.mu.Lock()
		defer v.mu.Unlock()
		if v.gen == gen { // else a later move's, or of a game that was left
			v.cancel = nil
			if l := v.play(file); l != nil {
				v.speaking = l
			}
		}
	})
}

// drop cancels the line waiting to be said. The lock is held.
func (v *voicer) drop() {
	if v.cancel != nil {
		v.cancel()
		v.cancel = nil
	}
}

func (v *voicer) clear() {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.gen++
	v.drop()
	// Nothing of the game before counts for the next: its move in the air, and
	// when its last move was, which would make the first move of the next one
	// of a burst.
	v.call, v.last = "", time.Time{}
	if v.speaking != nil {
		v.speaking.Stop()
		v.speaking = nil
	}
}

var kindNames = [...]string{rules.King: "king", rules.Advisor: "advisor", rules.Bishop: "bishop", rules.Knight: "knight", rules.Rook: "rook", rules.Cannon: "cannon", rules.Pawn: "pawn"}

var motionNames = [...]string{board.Advance: "advance", board.Retreat: "retreat", board.Across: "across", board.Out: "out", board.Center: "center", board.Capture: "capture"}

// voiceFile is the line of call c in assets.Voices, its file name without the
// extension (.wav or .ogg), "" for none. Black's
// pawn, bishop, advisor and king have names of their own (卒, 象, 士, 将);
// taking a dark piece is 吃子.
func voiceFile(c board.Call) string {
	if c.Motion == board.Capture && c.Kind == rules.NoKind {
		return "voice/capture"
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
	return "voice/" + name
}
