package view

import (
	"testing"
	"time"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/settings"
)

// A move or a capture, of either side, plays the move sound while the switch
// is on, also right after it changes; check and the end of the game do not.
func TestMoveSound(t *testing.T) {
	played := 0
	old := playMove
	playMove = func() { played++ }
	t.Cleanup(func() { playMove = old })
	f, _, tt := start(t)
	wantPlayed := func(want int) {
		t.Helper()
		if played != want {
			t.Fatalf("played %d times, want %d", played, want)
		}
	}
	publishSettings(f, tt, settings.Snapshot{MoveSound: true})
	for _, k := range []core.BoardEventKind{core.BoardMove, core.BoardCapture, core.BoardCheck, core.BoardEnd} {
		notify(f, tt, core.BoardEvent{Kind: k})
	}
	wantPlayed(2)
	publishSettings(f, tt, settings.Snapshot{MoveSound: false})
	notify(f, tt, core.BoardEvent{Kind: core.BoardMove})
	wantPlayed(2)
	publishSettings(f, tt, settings.Snapshot{MoveSound: true})
	notify(f, tt, core.BoardEvent{Kind: core.BoardMove})
	wantPlayed(3)
}

// The real sound is short, and fast moves cost little and stop the one before.
func TestMoveSoundIsShort(t *testing.T) {
	if d := moveSound().Duration(); d <= 0 || d > 100*time.Millisecond {
		t.Fatalf("the move sound lasts %v", d)
	}
	start := time.Now()
	for range 20 {
		playMove()
	}
	if d := time.Since(start); d > 100*time.Millisecond {
		t.Fatalf("20 moves took %v", d)
	}
}
