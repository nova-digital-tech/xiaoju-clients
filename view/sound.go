package view

import (
	"math/rand/v2"
	"sync"
	"time"

	"github.com/egoist/mygo/audio"

	"github.com/nova-digital-tech/xiaoju-clients/assets"
)

// moveSounds plays the move sound; tests replace it.
var moveSounds sounds = lazyKnocker{}

// sounds is what the listener asks of the move sound.
type sounds interface {
	move()   // a moved piece landed
	count()  // a second of the user's last ten went
	refuse() // the piece picked was told to go where it cannot
	clear()  // the switch went off: forget the moves not sounded yet
}

// lazyKnocker makes the sound and its knocker when first used.
type lazyKnocker struct{}

var theKnocker = sync.OnceValue(func() *knocker {
	s, err := audio.DecodeSound(assets.Knock)
	if err != nil {
		panic(err) // embedded, so a broken build; the tests catch it
	}
	last := 0
	return &knocker{
		play: func() voice { // called with the knocker's lock held
			last = nextKnock(last, len(knockSpeeds))
			p := s.NewPlayer().SetSpeed(knockSpeeds[last]).SetVolume(0.84 + 0.16*rand.Float64())
			p.Play()
			return p
		},
		gap:   knockGap,
		after: func(d time.Duration, f func()) { time.AfterFunc(d, f) },
		now:   time.Now,
	}
})

func (lazyKnocker) move()   { theKnocker().move() }
func (lazyKnocker) count()  { theCount().NewPlayer().Play() }
func (lazyKnocker) refuse() { theRefusal().NewPlayer().Play() }
func (lazyKnocker) clear()  { theKnocker().clear() }

var theCount = sync.OnceValue(func() *audio.Sound {
	s, err := audio.DecodeSound(assets.Countdown)
	if err != nil {
		panic(err) // embedded, so a broken build; the tests catch it
	}
	return s
})

var theRefusal = sync.OnceValue(func() *audio.Sound {
	s, err := audio.DecodeSound(assets.Refused)
	if err != nil {
		panic(err) // embedded, so a broken build; the tests catch it
	}
	return s
})

// knockSpeeds vary the one recorded knock a little in pitch, and the volume
// varies by up to 1.5 dB, so that moves do not all sound the same.
var knockSpeeds = [...]float64{0.97, 1, 1.03}

// nextKnock picks at random one of n knocks other than the last.
func nextKnock(last, n int) int {
	if i := rand.IntN(n - 1); i < last {
		return i
	} else {
		return i + 1
	}
}

// voice is what a knocker needs of a playing *audio.Player.
type voice interface {
	// Position is how much of it was heard.
	Position() time.Duration
}

// maxDelay is the longest a knock may start after its piece landed; a knock
// that cannot start by then is not sounded, so that in a fast burst, or while
// the output is not playing, the sound keeps up with the board instead of
// trailing it.
const maxDelay = 300 * time.Millisecond

// knockGap is how long a knock plays before the next may start: the hit is
// over by then, and only the board's ring overlaps the next knock.
const knockGap = 50 * time.Millisecond

// knocker plays one knock per move, one after another: a knock starts only
// once the hit of the one before was heard, so each move has its own onset;
// the ring of a knock may go on under the next. Safe for concurrent use; move
// and clear never block.
type knocker struct {
	play  func() voice                // starts a knock
	gap   time.Duration               // how much of a knock is heard before the next may start
	after func(time.Duration, func()) // runs f after d, on any goroutine
	now   func() time.Time

	mu      sync.Mutex
	last    voice       // the knock played last, nil before the first
	pending []time.Time // when each move not sounded yet landed, oldest first
	ticking bool        // a timer will call step
}

func (k *knocker) move() {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.pending = append(k.pending, k.now())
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
