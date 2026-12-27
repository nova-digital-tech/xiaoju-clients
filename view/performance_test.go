package view

import (
	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-core/rules"
	"runtime"
	"testing"
	"time"

	"github.com/egoist/mygo/audio"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/assets"
)

// What a benchmark computes ends here, so that the compiler keeps it.
var sinkAny any

// The cost of decoding what the pages show and play, each once. Where a
// picture or a sound is decoded, and on which goroutine, is the tests' matter;
// these say what a decoding costs when it comes.
func BenchmarkDecode(b *testing.B) {
	pictures := []struct {
		name string
		data []byte
	}{
		{"scene-pavilion", assets.ScenePavilion},
		{"scene-chunxiao", assets.SceneChunxiao},
		{"scene-chunxiao-wide", assets.SceneChunxiaoWide},
		{"preview-pavilion", assets.PreviewPavilion},
		{"preview-chunxiao", assets.PreviewChunxiao},
		{"rough-pavilion", assets.RoughPavilion},
		{"rough-chunxiao", assets.RoughChunxiao},
		{"rough-chunxiao-wide", assets.RoughChunxiaoWide},
		{"avatar", assets.AvatarM},
		{"logo", assets.Logo},
	}
	for _, c := range pictures {
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				bm, err := ui.DecodeBitmap(c.data)
				if err != nil {
					b.Fatal(err)
				}
				sinkAny = bm
			}
		})
	}
	sounds := []struct {
		name string
		data []byte
	}{{"knock", assets.Knock}, {"countdown", assets.Countdown}, {"refused", assets.Refused}}
	for _, c := range sounds {
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				s, err := audio.DecodeSound(c.data)
				if err != nil {
					b.Fatal(err)
				}
				sinkAny = s
			}
		})
	}
	// Every line of the piece voice, as the first move called once decoded them.
	b.Run("voices-all", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			lines, err := voiceLines(assets.Voices)
			if err != nil {
				b.Fatal(err)
			}
			sinkAny = lines
		}
	})
}

// settleBank waits, outside what is timed, for the bank's decoder to end: no
// goroutine of one benchmark runs into the next.
func settleBank(b *testing.B, bank *voiceBank) {
	b.Helper()
	for end := time.Now().Add(10 * time.Second); ; {
		if done, _ := bank.settled(); done {
			return
		}
		if time.Now().After(end) {
			b.Fatal("the lines are still being decoded after ten seconds")
		}
		time.Sleep(50 * time.Microsecond)
	}
}

// What a move costs the main thread for its voice. The decoding itself is
// another goroutine's and is measured by BenchmarkDecode/voices-all; here it
// is held or made instant, and has always ended before the next round.
//
//   - first-of-a-game: a bank that never prepared and a voicer that never
//     called a move (so no burst hushes it): prepare, lift and land. Its
//     main-ns/op is the figure to read.
//   - lines-not-ready: a move while the one decoder is at work.
//   - lines-ready: a move with every line decoded.
func BenchmarkFirstMove(b *testing.B) {
	call := board.Call{Kind: rules.Rook, Motion: board.Out}
	old := theVoices
	b.Cleanup(func() { theVoices = old })
	files, err := voiceFiles(assets.Voices)
	if err != nil {
		b.Fatal(err)
	}
	var one *audio.Sound // what the instant decoder gives for every line
	for _, f := range files {
		data, _ := assets.Voices.ReadFile(f)
		if one, err = audio.DecodeSound(data); err != nil {
			b.Fatal(err)
		}
		break
	}
	before := runtime.NumGoroutine()
	b.Cleanup(func() {
		for end := time.Now().Add(5 * time.Second); runtime.NumGoroutine() > before; time.Sleep(time.Millisecond) {
			if time.Now().After(end) {
				b.Fatalf("%d goroutines more after the benchmark than before", runtime.NumGoroutine()-before)
			}
		}
	})
	b.Run("first-of-a-game", func(b *testing.B) {
		// A round is the move and then the wait for its decoder to end, so
		// ns/op and the allocations are the whole round's; main-ns/op is the
		// main thread's part alone, timed by hand.
		var main time.Duration
		rounds, base := 0, runtime.NumGoroutine()
		b.ReportAllocs()
		for b.Loop() {
			held := make(chan struct{})
			bank := &voiceBank{fsys: assets.Voices, decode: func([]byte) (*audio.Sound, error) { <-held; return one, nil }}
			due := func() { b.Fatal("the move was not called") }
			v := &voicer{
				play:  func(file string) line { bank.line(file); return nil },
				after: func(_ time.Duration, f func()) func() { due = f; return func() {} },
				now:   time.Now,
			}
			at := time.Now()
			bank.prepare()
			v.lift(call)
			v.land(false, rules.ReasonNone)
			due() // the 60 ms after the knock are over: the line is asked for
			main += time.Since(at)
			rounds++

			close(held)
			settleBank(b, bank)
			if !bank.ready() {
				b.Fatal("the lines did not decode")
			}
			// settled says so a moment before the decoder's goroutine is gone.
			for end := time.Now().Add(5 * time.Second); runtime.NumGoroutine() > base; runtime.Gosched() {
				if time.Now().After(end) {
					b.Fatalf("%d goroutines of a round are left", runtime.NumGoroutine()-base)
				}
			}
		}
		b.ReportMetric(float64(main.Nanoseconds())/float64(rounds), "main-ns/op")
	})
	b.Run("lines-not-ready", func(b *testing.B) {
		stuck := make(chan struct{})
		bank := &voiceBank{fsys: assets.Voices, decode: func([]byte) (*audio.Sound, error) { <-stuck; return one, nil }}
		theVoices = bank
		b.Cleanup(func() {
			close(stuck)
			settleBank(b, bank)
		})
		bank.prepare()
		b.ReportAllocs()
		for b.Loop() {
			lazyVoicer{}.lift(call) // prepares again each time: still the one decoder
		}
	})
	b.Run("lines-ready", func(b *testing.B) {
		theVoices = &voiceBank{fsys: assets.Voices, decode: audio.DecodeSound}
		theVoices.prepare()
		settleBank(b, theVoices)
		if !theVoices.ready() {
			b.Fatal("some lines did not decode")
		}
		b.ReportAllocs()
		for b.Loop() {
			lazyVoicer{}.lift(call)
		}
	})
}
