package view

import (
	"math"
	"sync"
	"time"

	"github.com/egoist/mygo/audio"
)

// moveSounds plays the move sound; tests replace it.
var moveSounds sounds = lazyKnocker{}

// sounds is what the listener asks of the move sound.
type sounds interface {
	move()  // a move was made
	clear() // the switch went off: forget the moves not sounded yet
}

// lazyKnocker makes the sound and its knocker when first used.
type lazyKnocker struct{}

var theKnocker = sync.OnceValue(func() *knocker {
	s := moveSound()
	return &knocker{
		play:  func() voice { return s.Play() },
		gap:   s.Duration(),
		after: func(d time.Duration, f func()) { time.AfterFunc(d, f) },
		now:   time.Now,
	}
})

func (lazyKnocker) move()  { theKnocker().move() }
func (lazyKnocker) clear() { theKnocker().clear() }

// moveSound is a short knock made in code.
// shortcut: synthesized, replace with the final move sound file (PLAN series F).
func moveSound() *audio.Sound {
	const rate, ms, hz = 44100, 60, 660
	samples := make([]float32, rate*ms/1000)
	for i := range samples {
		t := float64(i) / rate
		samples[i] = float32(0.5 * math.Exp(-t*60) * math.Sin(2*math.Pi*hz*t))
	}
	return audio.NewSound(rate, 1, samples)
}

// voice is what a knocker needs of a playing *audio.Player.
type voice interface {
	// Position is how much of it was heard.
	Position() time.Duration
}

const (
	// maxPending is the most moves waiting for their knock; more in one
	// burst are not sounded, which bounds how late a knock comes.
	maxPending = 4
	// maxDelay is the longest a move waits for the knock before it to be
	// heard. Past it the output is not playing (opening, or the app is
	// suspended) and the moves waiting are dropped, not sounded late.
	maxDelay = 500 * time.Millisecond
)

// knocker plays one knock per move, one after another: a knock starts only
// once the one before was heard in full, so knocks are never cut, never
// overlap and each move has its own onset. Safe for concurrent use; move
// and clear never block.
type knocker struct {
	play  func() voice                // starts a knock
	gap   time.Duration               // how long a knock sounds
	after func(time.Duration, func()) // runs f after d, on any goroutine
	now   func() time.Time

	mu      sync.Mutex
	last    voice     // the knock played last, nil before the first
	pending int       // moves not sounded yet
	since   time.Time // when the first of them began to wait
	ticking bool      // a timer will call step
}

func (k *knocker) move() {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.pending == maxPending {
		return
	}
	if k.pending == 0 {
		k.since = k.now()
	}
	k.pending++
	if !k.ticking {
		k.step()
	}
}

func (k *knocker) clear() {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.pending = 0
}

func (k *knocker) tick() {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.ticking = false
	k.step()
}

// step sounds the moves waiting, one knock at a time. k.mu is held.
func (k *knocker) step() {
	for k.pending > 0 {
		if k.now().Sub(k.since) > maxDelay {
			k.pending = 0
			return
		}
		if k.last != nil {
			if left := k.gap - k.last.Position(); left > 0 {
				k.ticking = true
				k.after(max(left, k.gap/4), k.tick)
				return
			}
		}
		k.last = k.play()
		k.pending--
		k.since = k.now()
	}
}
