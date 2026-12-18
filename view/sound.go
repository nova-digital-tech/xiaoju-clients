package view

import (
	"math"
	"sync"

	"github.com/egoist/mygo/audio"
)

// playMove plays the move sound; tests replace it. Call it on the main thread.
var playMove = func() func() {
	var (
		once  sync.Once
		sound *audio.Sound
		last  *audio.Player
	)
	return func() {
		once.Do(func() { sound = moveSound() })
		// Fast moves cut the sound before them short rather than pile up.
		if last != nil {
			last.Stop()
		}
		last = sound.Play()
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
