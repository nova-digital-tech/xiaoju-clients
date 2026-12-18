package view

import (
	"math"
	"sync"
	"time"

	"github.com/egoist/mygo/audio"
)

// playMove plays the move sound; tests replace it.
var playMove = func() func() {
	var (
		once sync.Once
		k    *knocker
	)
	return func() {
		once.Do(func() {
			s := moveSound()
			k = &knocker{
				play:  func() voice { return s.Play() },
				gap:   s.Duration(),
				after: func(d time.Duration, f func()) { time.AfterFunc(d, f) },
			}
		})
		k.move()
	}
}()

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

// maxTries bounds how many times a knock waits for the one before to be
// heard, should the output not play it (opening, or the app suspended).
const maxTries = 4

// knocker plays one knock per move without cutting or overlapping one: a
// move that comes while the knock before is still sounding waits until it
// has been heard in full, so each move has its own onset. At most one move
// waits; moves that come while one waits join it, so a burst never builds a
// backlog. Safe for concurrent use; move never blocks.
type knocker struct {
	play  func() voice                // starts a knock
	gap   time.Duration               // how long a knock sounds
	after func(time.Duration, func()) // runs f after d, on any goroutine

	mu      sync.Mutex
	last    voice // the knock played last, nil before the first
	waiting bool  // a move waits for last
}

func (k *knocker) move() {
	k.mu.Lock()
	defer k.mu.Unlock()
	if !k.waiting {
		k.try(0)
	}
}

// try plays a knock once the last one was heard, or after maxTries waits.
// k.mu is held.
func (k *knocker) try(n int) {
	if k.last != nil && n < maxTries {
		if left := k.gap - k.last.Position(); left > 0 {
			k.waiting = true
			k.after(max(left, k.gap/4), func() {
				k.mu.Lock()
				defer k.mu.Unlock()
				k.try(n + 1)
			})
			return
		}
	}
	k.waiting = false
	k.last = k.play()
}
