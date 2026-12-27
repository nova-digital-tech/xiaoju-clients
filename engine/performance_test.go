package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/nova-digital-tech/xiaoju-core/rules"
)

// The positions the benchmarks and the fixed choices run on: the start, a
// middle game with its ten moves of history, an end game, a side in check with
// captures to choose from, and a rook's checks that have repeated.
var perfPositions = []struct {
	name  string
	fen   string
	moves []string
}{
	{"start", rules.StartFEN, nil},
	{"middle", rules.StartFEN, []string{"h2e2", "h9g7", "h0g2", "i9h9", "i0h0", "b9c7", "c3c4", "g6g5", "b0c2", "b7b3"}},
	{"end", "4k4/4a4/4P4/9/9/9/6r2/4C4/4A4/3RK4 w - - 0 1", nil},
	{"check", "2bakab2/9/2n3n2/p1p1R1p1p/4r4/2P3P2/P3P3P/2N1C1N2/9/2BAKAB2 b - - 0 1", nil},
	{"cycle", "4k4/9/9/9/9/9/9/9/R8/5K3 w - - 0 1", []string{"a1a9", "e9e8", "a9a8", "e8e9", "a8a9", "e9e8", "a9a8", "e8e9"}},
}

func perfRequest(tb testing.TB, i, depth int, seed uint64) Request {
	tb.Helper()
	c := perfPositions[i]
	req := Request{Start: c.fen, Depth: depth, Seed: seed}
	for _, text := range c.moves {
		m, err := rules.ParseMove(text)
		if err != nil {
			tb.Fatal(err)
		}
		req.Moves = append(req.Moves, m)
	}
	return req
}

// What a benchmark computes ends here, so that the compiler keeps it.
var sinkMove rules.Move

func benchSearch(b *testing.B, reqs ...Request) {
	b.ReportAllocs()
	b.ResetTimer()
	i := 0
	for b.Loop() {
		m, err := Search(context.Background(), reqs[i%len(reqs)])
		if err != nil {
			b.Fatal(err)
		}
		sinkMove = m
		i++
	}
}

// The same position searched again and again, at the four strengths of a game
// against the computer.
func BenchmarkSearch(b *testing.B) {
	for i, c := range perfPositions {
		for depth := 1; depth <= 4; depth++ {
			b.Run(fmt.Sprintf("%s/depth%d", c.name, depth), func(b *testing.B) {
				benchSearch(b, perfRequest(b, i, depth, 1))
			})
		}
	}
}

// One position after another, as the games of a device follow each other.
func BenchmarkSearchMixed(b *testing.B) {
	for depth := 2; depth <= 4; depth++ {
		b.Run(fmt.Sprintf("depth%d", depth), func(b *testing.B) {
			var reqs []Request
			for i := range perfPositions {
				reqs = append(reqs, perfRequest(b, i, depth, uint64(i)))
			}
			benchSearch(b, reqs...)
		})
	}
}

// Every search with nothing kept from the one before, as the first of a run.
func BenchmarkSearchCold(b *testing.B) {
	for depth := 1; depth <= 4; depth++ {
		b.Run(fmt.Sprintf("depth%d", depth), func(b *testing.B) {
			req := perfRequest(b, 0, depth, 1)
			b.ReportAllocs()
			for b.Loop() {
				dropWorkspace()
				m, err := Search(context.Background(), req)
				if err != nil {
					b.Fatal(err)
				}
				sinkMove = m
			}
		})
	}
}

// Several searches at once.
func BenchmarkSearchParallel(b *testing.B) {
	req := perfRequest(b, 0, 3, 1)
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			if _, err := Search(context.Background(), req); err != nil {
				b.Fatal(err)
			}
		}
	})
}

// testdata/choices.json holds the move of every position, strength and seed as
// the engine of 2026-12-27 chose it. A change that makes the search faster must
// leave them as they are. ENGINE_CHOICES=write writes the file anew, which is
// right only after a change of what the engine plays.
type choice struct {
	Name  string `json:"name"`
	Depth int    `json:"depth"`
	Seed  uint64 `json:"seed"`
	Move  string `json:"move"`
}

func loadChoices(t *testing.T) []choice {
	t.Helper()
	data, err := os.ReadFile("testdata/choices.json")
	if err != nil {
		t.Fatal(err)
	}
	var want []choice
	if err := json.Unmarshal(data, &want); err != nil || len(want) == 0 {
		t.Fatalf("choices.json: %d choices, %v", len(want), err)
	}
	return want
}

func position(t *testing.T, name string) int {
	t.Helper()
	for i, c := range perfPositions {
		if c.name == name {
			return i
		}
	}
	t.Fatalf("no position %q", name)
	return 0
}

func TestChoices(t *testing.T) {
	if os.Getenv("ENGINE_CHOICES") == "write" {
		var got []choice
		for i, c := range perfPositions {
			for depth := 1; depth <= 4; depth++ {
				for seed := range uint64(5) {
					got = append(got, choice{c.name, depth, seed, search(t, perfRequest(t, i, depth, seed)).String()})
				}
			}
		}
		data, _ := json.MarshalIndent(got, "", "  ")
		if err := os.WriteFile("testdata/choices.json", append(data, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want := loadChoices(t)
	// Twice over, and backwards the second time: what an earlier search left
	// behind changes no later one.
	for round := range 2 {
		for i := range want {
			c := want[i]
			if round == 1 {
				c = want[len(want)-1-i]
			}
			if got := search(t, perfRequest(t, position(t, c.Name), c.Depth, c.Seed)).String(); got != c.Move {
				t.Errorf("round %d: %s depth %d seed %d: %s, want %s", round, c.Name, c.Depth, c.Seed, got, c.Move)
			}
		}
	}
}

// Searches at the same time, of different games, choose what each chooses
// alone.
func TestChoicesTogether(t *testing.T) {
	var wg sync.WaitGroup
	for _, c := range loadChoices(t) {
		if c.Depth > 3 {
			continue
		}
		req := perfRequest(t, position(t, c.Name), c.Depth, c.Seed)
		wg.Go(func() {
			m, err := Search(context.Background(), req)
			if err != nil || m.String() != c.Move {
				t.Errorf("%s depth %d seed %d: %v, %v, want %s", c.Name, c.Depth, c.Seed, m, err, c.Move)
			}
		})
	}
	wg.Wait()
}

// A search stopped half way leaves nothing behind for the next: stopped and
// started again and again, the full search after them chooses as ever, and
// every stopped one returns in time with a move the game accepts.
func TestStopThenSearch(t *testing.T) {
	want := loadChoices(t)
	for round := range 8 {
		ctx, cancel := context.WithCancel(context.Background())
		req := perfRequest(t, round%2, MaxDepth, uint64(round))
		type result struct {
			m   rules.Move
			err error
			at  time.Time
		}
		done := make(chan result)
		go func() {
			m, err := Search(ctx, req)
			done <- result{m, err, time.Now()}
		}()
		time.Sleep(time.Duration(5+10*round) * time.Millisecond)
		stopped := time.Now()
		cancel()
		r := <-done
		if d := r.at.Sub(stopped); r.err != nil || d > StopLatency {
			t.Fatalf("round %d: stopped search returned %v after %v", round, r.err, d)
		}
		if err := newGame(t, req.Start, req.Moves).Play(r.m); err != nil {
			t.Fatalf("round %d: %v refused: %v", round, r.m, err)
		}
		c := want[(round*7)%len(want)]
		if got := search(t, perfRequest(t, position(t, c.Name), c.Depth, c.Seed)).String(); got != c.Move {
			t.Errorf("after a stop: %s depth %d seed %d: %s, want %s", c.Name, c.Depth, c.Seed, got, c.Move)
		}
	}
}

// What searches keep is one searcher at most, however many ran at once, and a
// table whose every number has been used starts over empty: the choice is the
// one of a first search.
func TestSpareSearcher(t *testing.T) {
	c := loadChoices(t)[45]
	req := perfRequest(t, position(t, c.Name), c.Depth, c.Seed)
	dropWorkspace()
	var wg sync.WaitGroup
	for range 6 {
		wg.Go(func() { search(t, req) })
	}
	wg.Wait()
	spare.Lock()
	kept := spare.s
	spare.Unlock()
	if kept == nil || len(kept.tt) != ttSize || kept.g != nil {
		t.Fatalf("after the searches the spare searcher is %v", kept)
	}
	// The table full of another search's entries under the last number.
	kept.gen = ^uint32(0)
	for i := range kept.tt {
		kept.tt[i] = ttEntry{key: uint64(i), move: rules.Move{From: 1, To: 2}, gen: 1}
	}
	if got := search(t, req).String(); got != c.Move {
		t.Errorf("after every number was used: %s, want %s", got, c.Move)
	}
	spare.Lock()
	defer spare.Unlock()
	if spare.s != kept || kept.gen != 1 {
		t.Errorf("the searcher was not used again from number 1: %p %p, number %d", spare.s, kept, kept.gen)
	}
}
