package engine

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/nova-digital-tech/xiaoju-core/rules"
)

type searchCase struct {
	Name    string   `json:"name"`
	FEN     string   `json:"fen"`
	Moves   []string `json:"moves"`
	Depth   int      `json:"depth"`
	Expect  string   `json:"expect"`
	Refused string   `json:"refused"`
	Best    string   `json:"best"`
	Avoid   string   `json:"avoid"`
}

func parseMoves(t *testing.T, texts []string) []rules.Move {
	t.Helper()
	var ms []rules.Move
	for _, s := range texts {
		m, err := rules.ParseMove(s)
		if err != nil {
			t.Fatal(err)
		}
		ms = append(ms, m)
	}
	return ms
}

func newGame(t *testing.T, fen string, moves []rules.Move) *rules.Game {
	t.Helper()
	g, err := rules.NewGame(fen, rules.Options{PerpetualCheck: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range moves {
		if err := g.Play(m); err != nil {
			t.Fatalf("%v: %v", m, err)
		}
	}
	return g
}

func search(t *testing.T, req Request) rules.Move {
	t.Helper()
	m, err := Search(context.Background(), req)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	return m
}

// playMate plays m in g and reports whether it wins the game: checkmate, or
// stalemate, which loses in xiangqi too.
func playMate(t *testing.T, g *rules.Game, m rules.Move) bool {
	t.Helper()
	mover := g.SideToMove()
	if err := g.Play(m); err != nil {
		t.Fatalf("%v refused: %v", m, err)
	}
	st := g.Status()
	return st.Over && !st.Drawn && st.Winner == mover
}

func TestSearchCases(t *testing.T) {
	data, err := os.ReadFile("testdata/search.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []searchCase
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			moves := parseMoves(t, c.Moves)
			req := Request{Start: c.FEN, Moves: moves, Depth: c.Depth}
			g := newGame(t, c.FEN, moves)
			switch c.Expect {
			case "no-move":
				if _, err := Search(context.Background(), req); !errors.Is(err, ErrNoMove) {
					t.Fatalf("got %v, want ErrNoMove", err)
				}
				return
			case "mate-in-1":
				if !mateIn(g, 1) {
					t.Fatal("case is not a mate in one")
				}
				if m := search(t, req); !playMate(t, g, m) {
					t.Fatalf("%v does not win", m)
				}
			case "mate-in-2":
				if mateIn(g, 1) || !mateIn(g, 2) {
					t.Fatal("case is not a mate in two")
				}
				first := search(t, req)
				if playMate(t, g, first) {
					t.Fatal("mated in one")
				}
				// Whatever the defender replies, the engine mates next.
				for _, r := range g.LegalMoves() {
					if err := g.Play(r); err != nil {
						t.Fatal(err)
					}
					all := append(append(append([]rules.Move{}, moves...), first), g.Moves()[len(moves)+1:]...)
					m := search(t, Request{Start: c.FEN, Moves: all, Depth: c.Depth})
					if !playMate(t, g, m) {
						t.Fatalf("after %v %v, %v does not win", first, r, m)
					}
					_ = g.Undo()
					_ = g.Undo()
				}
			}
			switch m := search(t, req).String(); {
			case c.Best != "" && m != c.Best:
				t.Errorf("played %s, want %s", m, c.Best)
			case c.Avoid != "" && m == c.Avoid:
				t.Errorf("played %s", m)
			}
			if c.Refused != "" {
				refused := parseMoves(t, []string{c.Refused})[0]
				if g.Play(refused) == nil {
					t.Fatal("case: the refused move is accepted")
				}
				m := search(t, req)
				if m == refused {
					t.Fatalf("played the refused %v", m)
				}
				if err := g.Play(m); err != nil {
					t.Fatalf("%v refused: %v", m, err)
				}
			}
		})
	}
}

// Two engines play each other; the game accepts every move they return.
func TestSelfPlayMovesAreLegal(t *testing.T) {
	for seed := range uint64(3) {
		g := newGame(t, rules.StartFEN, nil)
		for g.Plies() < 150 && !g.Status().Over {
			m := search(t, Request{Start: rules.StartFEN, Moves: g.Moves(), Depth: 2, Seed: seed*1000 + uint64(g.Plies())})
			if err := g.Play(m); err != nil {
				t.Fatalf("seed %d ply %d: %v refused: %v", seed, g.Plies(), m, err)
			}
		}
	}
}

func TestSameRequestSameMove(t *testing.T) {
	moves := parseMoves(t, []string{"h2e2", "h9g7"})
	seen := map[rules.Move]bool{}
	for seed := range uint64(20) {
		req := Request{Start: rules.StartFEN, Moves: moves, Depth: 3, Seed: seed}
		m := search(t, req)
		for range 2 {
			if again := search(t, req); again != m {
				t.Fatalf("seed %d: %v then %v", seed, m, again)
			}
		}
		seen[m] = true
	}
	if len(seen) < 2 {
		t.Errorf("20 seeds chose only %v", seen)
	}
}

func TestStop(t *testing.T) {
	g := newGame(t, rules.StartFEN, nil)
	ctx, cancel := context.WithCancel(context.Background())
	type result struct {
		m   rules.Move
		err error
		at  time.Time
	}
	done := make(chan result)
	go func() {
		m, err := Search(ctx, Request{Start: rules.StartFEN, Depth: MaxDepth})
		done <- result{m, err, time.Now()}
	}()
	time.Sleep(200 * time.Millisecond)
	stopped := time.Now()
	cancel()
	r := <-done
	if r.err != nil {
		t.Fatal(r.err)
	}
	if d := r.at.Sub(stopped); d > StopLatency {
		t.Errorf("returned %v after the stop, want at most %v", d, StopLatency)
	}
	if err := g.Play(r.m); err != nil {
		t.Errorf("%v refused: %v", r.m, err)
	}

	// Stopped before it starts: still a move the game accepts.
	m, err := Search(ctx, Request{Start: rules.StartFEN, Depth: 4})
	if err != nil || newGame(t, rules.StartFEN, nil).Play(m) != nil {
		t.Errorf("pre-stopped search: %v, %v", m, err)
	}
}

func TestBadRequests(t *testing.T) {
	h2e2 := parseMoves(t, []string{"h2e2"})
	for _, tc := range []struct {
		req  Request
		want error
	}{
		{Request{Start: rules.StartFEN, Depth: 0}, ErrDepth},
		{Request{Start: rules.StartFEN, Depth: MaxDepth + 1}, ErrDepth},
		{Request{Start: "not a fen", Depth: 1}, rules.ErrFEN},
		{Request{Start: rules.StartFEN, Moves: append(h2e2, h2e2...), Depth: 1}, rules.ErrIllegalMove},
	} {
		if _, err := Search(context.Background(), tc.req); !errors.Is(err, tc.want) {
			t.Errorf("%+v: got %v, want %v", tc.req, err, tc.want)
		}
	}
}

// mirror returns the same position seen from the other side.
func mirror(fen string) string {
	f := strings.Fields(fen)
	rows := strings.Split(f[0], "/")
	for i, j := 0, len(rows)-1; i < j; i, j = i+1, j-1 {
		rows[i], rows[j] = rows[j], rows[i]
	}
	board := strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z':
			return r - 'a' + 'A'
		case r >= 'A' && r <= 'Z':
			return r - 'A' + 'a'
		}
		return r
	}, strings.Join(rows, "/"))
	side := map[string]string{"w": "b", "b": "w"}[f[1]]
	return board + " " + side + " - - 0 1"
}

func TestEvaluate(t *testing.T) {
	eval := func(fen string) int {
		p, err := rules.ParseFEN(fen)
		if err != nil {
			t.Fatal(err)
		}
		return evaluate(p)
	}
	if v := eval(rules.StartFEN); v != 0 {
		t.Errorf("start: %d, want 0", v)
	}
	for _, fen := range []string{
		"rnbakab1r/9/1c4nc1/p1p1C1p1p/9/9/P1P1P1P1P/1C7/9/RNBAKABNR b - - 0 1",
		"2bak4/4a4/4b1n2/p3p3p/2p6/6P2/P1P1P3P/2N1C4/4A4/2BAK1B2 w - - 0 1",
	} {
		if a, b := eval(fen), eval(mirror(fen)); a != b {
			t.Errorf("%s: %d, mirrored %d", fen, a, b)
		}
	}
	if v := eval("3k5/9/9/9/9/9/9/9/9/R3K4 w - - 0 1"); v < 800 {
		t.Errorf("a rook up: %d", v)
	}
}
