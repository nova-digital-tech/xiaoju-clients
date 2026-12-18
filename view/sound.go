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
	move(arrived time.Time) // a moved piece landed; arrived is when the move reached the board
	clear()                 // the switch went off: forget the moves not sounded yet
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

func (lazyKnocker) move(at time.Time) { theKnocker().move(at) }
func (lazyKnocker) clear()            { theKnocker().clear() }

// moveSound is a piece set down on a wooden board, made in code: a sharp click
// of noise for the hit, then three short bright wooden tones.
// shortcut: synthesized, replace with the final move sound file (PLAN series F).
func moveSound() *audio.Sound {
	const rate, ms = 44100, 60
	body := [...]struct{ hz, decay, gain float64 }{{420, 70, 0.28}, {1150, 110, 0.26}, {2600, 220, 0.16}}
	samples := make([]float32, rate*ms/1000)
	seed := uint32(1)
	for i := range samples {
		t := float64(i) / rate
		seed = seed*1664525 + 1013904223 // fixed noise, so every knock is the same
		v := 0.5 * (float64(seed>>8)/(1<<24)*2 - 1) * math.Exp(-t*700)
		for _, m := range body {
			v += m.gain * math.Exp(-t*m.decay) * math.Sin(2*math.Pi*m.hz*t)
		}
		samples[i] = float32(v * min(1, t*4000)) // 0.25 ms fade-in, no pop
	}
	return audio.NewSound(rate, 1, samples)
}

// voice is what a knocker needs of a playing *audio.Player.
type voice interface {
	// Position is how much of it was heard.
	Position() time.Duration
}

// maxDelay is the longest a knock may start after its move reached the board
// (the Lead's rule, NOVA-72). The knock comes as the piece lands, 300 ms after
// the user's move and 450 ms after the other side's; a knock that cannot start
// by maxDelay is not sounded, so that in a fast burst, or while the output is
// not playing, the sound keeps up with the board instead of trailing it.
const maxDelay = 600 * time.Millisecond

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
	last    voice       // the knock played last, nil before the first
	pending []time.Time // when each move not sounded yet reached the board, oldest first
	ticking bool        // a timer will call step
}

func (k *knocker) move(arrived time.Time) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.pending = append(k.pending, arrived)
	if !k.ticking {
		k.step()
	}
}

func (k *knocker) clear() {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.pending = nil
}

func (k *knocker) tick() {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.ticking = false
	k.step()
}

// step sounds the moves waiting, one knock at a time. k.mu is held.
func (k *knocker) step() {
	for {
		for len(k.pending) > 0 && k.now().Sub(k.pending[0]) > maxDelay {
			k.pending = k.pending[1:]
		}
		if len(k.pending) == 0 {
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
		k.pending = k.pending[1:]
	}
}
