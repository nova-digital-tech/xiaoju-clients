package local

import (
	"context"
	"errors"
	"math/rand/v2"
	"testing"
	"time"

	"github.com/nova-digital-tech/xiaoju-clients/engine"
	"github.com/nova-digital-tech/xiaoju-clients/platform/mock"
	"github.com/nova-digital-tech/xiaoju-core/clock"
	"github.com/nova-digital-tech/xiaoju-core/rules"
)

// harness plays the core's queue: the test goroutine runs what the engine
// posts, and the fake clock fires timers on it too.
type harness struct {
	t     *testing.T
	clk   *mock.Clock
	posts chan func()
	snaps []Snapshot
	g     *Game
}

func newHarness(t *testing.T, cfg Config, eng Engine) *harness {
	t.Helper()
	h := &harness{t: t, clk: mock.NewClock(time.Unix(1000, 0)), posts: make(chan func(), 16)}
	g, err := New(cfg, Deps{
		Clock:   h.clk,
		Post:    func(f func()) bool { h.posts <- f; return true },
		Engine:  eng,
		Publish: func(s Snapshot) { h.snaps = append(h.snaps, s.Clone()) },
	})
	if err != nil {
		t.Fatal(err)
	}
	h.g = g
	t.Cleanup(g.Close)
	g.Start()
	return h
}

// runPost runs the next thing posted to the queue.
func (h *harness) runPost() {
	h.t.Helper()
	select {
	case f := <-h.posts:
		f()
	case <-time.After(10 * time.Second):
		h.t.Fatal("nothing posted")
	}
}

func (h *harness) last() Snapshot { return h.snaps[len(h.snaps)-1] }

// move plays m by tapping its two squares.
func (h *harness) move(m rules.Move) {
	h.t.Helper()
	h.g.Tap(m.From)
	h.g.Tap(m.To)
	if s := h.last(); !s.Board.HasLast || s.Board.LastMove != m {
		h.t.Fatalf("move %v not played", m)
	}
}

func mv(s string) rules.Move {
	m, err := rules.ParseMove(s)
	if err != nil {
		panic(err)
	}
	return m
}

// heldEngine returns the first legal move once released, whether or not it
// was stopped, and reports each search's context on started.
func heldEngine(release <-chan struct{}, started chan<- context.Context) Engine {
	return func(ctx context.Context, req engine.Request) (rules.Move, error) {
		started <- ctx
		<-release
		g, err := rules.NewGame(req.Start, rules.Options{PerpetualCheck: true})
		if err != nil {
			return rules.Move{}, err
		}
		for _, m := range req.Moves {
			if err := g.Play(m); err != nil {
				return rules.Move{}, err
			}
		}
		return g.LegalMoves()[0], nil
	}
}

func TestGameAgainstEngineReachesResult(t *testing.T) {
	h := newHarness(t, Config{Engine: [2]bool{false, true}, Level: LevelNovice, Seed: 7}, nil)
	rng := rand.New(rand.NewPCG(1, 2))
	for i := 0; i < 2*rules.StepLimit && !h.g.g.Status().Over; i++ {
		if h.g.g.SideToMove() == rules.Red {
			ms := h.g.g.LegalMoves()
			h.move(ms[rng.IntN(len(ms))])
		} else {
			if !h.last().Thinking {
				t.Fatal("engine to move but not thinking")
			}
			h.runPost()
			h.clk.Advance(replyTime)
		}
	}
	s := h.last()
	if !s.Board.Status.Over || s.Thinking || s.Board.CanMove {
		t.Fatalf("game did not end: %+v", s.Board.Status)
	}
}

func TestUndoWhileThinkingDiscardsResult(t *testing.T) {
	for _, stop := range []struct {
		name string
		f    func(*Game)
	}{{"undo", (*Game).Undo}, {"restart", (*Game).Restart}} {
		t.Run(stop.name, func(t *testing.T) {
			release, started := make(chan struct{}), make(chan context.Context, 4)
			h := newHarness(t, Config{Engine: [2]bool{false, true}, Level: LevelMedium}, heldEngine(release, started))
			h.move(mv("h2e2"))
			ctx := <-started
			if !h.last().Thinking {
				t.Fatal("not thinking")
			}
			stop.f(h.g)
			if ctx.Err() == nil {
				t.Error("search not stopped")
			}
			close(release)
			h.runPost() // the stale result
			s := h.last()
			if h.g.g.Plies() != 0 || s.Board.HasLast || s.Thinking || !s.Board.CanMove {
				t.Fatalf("stale move landed: plies %d, %+v", h.g.g.Plies(), s.Board.LastMove)
			}
			if h.g.g.FEN() != rules.StartFEN {
				t.Errorf("FEN %s", h.g.g.FEN())
			}
		})
	}
}

func TestUndoAgainstEngineTakesBackBothMoves(t *testing.T) {
	release, started := make(chan struct{}), make(chan context.Context, 4)
	close(release)
	h := newHarness(t, Config{Engine: [2]bool{true, false}, Level: LevelBeginner}, heldEngine(release, started))
	if h.last().CanUndo {
		t.Error("CanUndo before any move")
	}
	h.runPost() // the engine has its first move, and waits before it plays it
	if h.g.g.Plies() != 0 || !h.last().Thinking {
		t.Fatalf("the engine played at once: plies %d, thinking %v", h.g.g.Plies(), h.last().Thinking)
	}
	h.clk.Advance(replyTime)
	if h.last().CanUndo {
		t.Error("CanUndo with only the engine's move")
	}
	h.move(h.g.g.LegalMoves()[0])
	h.runPost() // engine's reply
	h.clk.Advance(replyTime)
	if !h.last().CanUndo || h.g.g.Plies() != 3 {
		t.Fatalf("plies %d", h.g.g.Plies())
	}
	h.g.Undo()
	if h.g.g.Plies() != 1 || h.g.g.SideToMove() != rules.Black || h.last().Thinking {
		t.Fatalf("after undo: plies %d", h.g.g.Plies())
	}
	h.g.Resign()
	st := h.g.g.Status()
	if st.Reason != rules.ReasonResign || st.Winner != rules.Red || h.last().CanUndo {
		t.Fatalf("resign: %+v", st)
	}
}

func TestSimulatedGameUndoAndResign(t *testing.T) {
	h := newHarness(t, Config{}, nil)
	h.move(mv("h2e2"))
	h.move(mv("h9g7"))
	h.g.Undo()
	if h.g.g.Plies() != 1 || h.last().Plies != 1 {
		t.Fatalf("undo took back %d moves; the snapshot shows %d played", 2-h.g.g.Plies(), h.last().Plies)
	}
	h.g.Resign()
	if st := h.g.g.Status(); st.Winner != rules.Red || st.Reason != rules.ReasonResign {
		t.Fatalf("%+v: the side to move should lose", st)
	}
}

func TestHandicapStart(t *testing.T) {
	given := []rules.Square{rules.NewSquare(1, 0), rules.NewSquare(7, 0)}          // the giver's knights
	want, err := rules.HandicapStart(rules.NewSquare(1, 9), rules.NewSquare(7, 9)) // Black's knights
	if err != nil {
		t.Fatal(err)
	}
	release, started := make(chan struct{}), make(chan context.Context, 4)
	h := newHarness(t, Config{Engine: [2]bool{false, true}, Level: LevelNovice, Handicap: given}, heldEngine(release, started))
	if h.g.g.FEN() != want.FEN() {
		t.Fatalf("start %s, want %s", h.g.g.FEN(), want.FEN())
	}
	for i, c := range h.last().Board.Squares {
		if c.Piece != want.PieceAt(rules.Square(i)) {
			t.Errorf("square %v: %v", rules.Square(i), c.Piece)
		}
	}
	h.move(mv("h2e2"))
	h.g.Restart()
	if h.g.g.FEN() != want.FEN() {
		t.Error("restart lost the handicap")
	}
	close(release)
}

// A simulated game takes the squares as given, on either half.
func TestHandicapSimulated(t *testing.T) {
	removed := []rules.Square{rules.NewSquare(1, 0), rules.NewSquare(7, 0)} // Red's knights
	want, err := rules.HandicapStart(removed...)
	if err != nil {
		t.Fatal(err)
	}
	h := newHarness(t, Config{Handicap: removed}, nil)
	if h.g.g.FEN() != want.FEN() {
		t.Fatalf("start %s, want %s", h.g.g.FEN(), want.FEN())
	}
	h.move(mv("h2e2"))
	h.g.Restart()
	if h.g.g.FEN() != want.FEN() {
		t.Error("restart lost the handicap")
	}
	if _, err := New(Config{Handicap: []rules.Square{rules.NewSquare(1, 9)}}, Deps{}); err != nil {
		t.Errorf("black knight in a simulated game: %v", err)
	}
}

// The handicap comes off the engine's half whichever side it draws; the
// user's half stays whole.
func TestHandicapWithRandomSide(t *testing.T) {
	given := []rules.Square{rules.NewSquare(0, 0), rules.NewSquare(1, 0), rules.NewSquare(4, 3)} // rook, knight, pawn
	std, _ := rules.ParseFEN(rules.StartFEN)
	seen := map[rules.Color]bool{}
	for seed := uint64(1); seed <= 20; seed++ {
		g, err := New(Config{Engine: [2]bool{false, true}, Level: LevelNovice, RandomSide: true, Handicap: given, Seed: seed}, Deps{})
		if err != nil {
			t.Fatal(err)
		}
		side := rules.Red
		if g.cfg.Engine[rules.Black] {
			side = rules.Black
		}
		seen[side] = true
		p, _ := rules.ParseFEN(g.start)
		missing := map[rules.Square]bool{}
		for _, s := range given {
			if side == rules.Black {
				s = rules.Squares - 1 - s
			}
			missing[s] = true
		}
		for i := rules.Square(0); i < rules.Squares; i++ {
			want := std.PieceAt(i)
			if missing[i] {
				if want.Color != side {
					t.Fatalf("seed %d: %v is not the engine's", seed, i)
				}
				want = rules.Piece{}
			}
			if p.PieceAt(i) != want {
				t.Errorf("seed %d, engine %v: square %v holds %v, want %v", seed, side, i, p.PieceAt(i), want)
			}
		}
	}
	if !seen[rules.Red] || !seen[rules.Black] {
		t.Errorf("sides seen: %v", seen)
	}
}

func TestConfigErrors(t *testing.T) {
	king := rules.NewSquare(4, 0)
	knight := rules.NewSquare(1, 0)
	for name, c := range map[string]struct {
		cfg  Config
		want error
	}{
		"handicap king":         {Config{Engine: [2]bool{false, true}, Level: LevelNovice, Handicap: []rules.Square{king}}, rules.ErrHandicapKing},
		"handicap king, random": {Config{Engine: [2]bool{false, true}, Level: LevelNovice, RandomSide: true, Handicap: []rules.Square{king}}, rules.ErrHandicapKing},
		"handicap empty":        {Config{Engine: [2]bool{false, true}, Level: LevelNovice, Handicap: []rules.Square{rules.NewSquare(0, 1)}}, rules.ErrHandicapSquare},
		"handicap black half":   {Config{Engine: [2]bool{false, true}, Level: LevelNovice, Handicap: []rules.Square{rules.NewSquare(1, 9)}}, rules.ErrHandicapSquare},
		"handicap position":     {Config{Engine: [2]bool{false, true}, Level: LevelNovice, Start: rules.StartFEN, Handicap: []rules.Square{knight}}, ErrHandicapStart},
		"random no engine":      {Config{RandomSide: true}, ErrRandomSide},
		"no level":              {Config{Engine: [2]bool{false, true}}, ErrLevel},
		"unknown level":         {Config{Engine: [2]bool{false, true}, Level: "master"}, ErrLevel},
		"two engines":           {Config{Engine: [2]bool{true, true}, Level: LevelNovice}, ErrSeats},
		"time":                  {Config{Time: clock.Control{Main: -1}}, clock.ErrControl},
	} {
		if _, err := New(c.cfg, Deps{}); !errors.Is(err, c.want) {
			t.Errorf("%s: %v, want %v", name, err, c.want)
		}
	}
	if _, err := New(Config{Start: "bad"}, Deps{}); err == nil {
		t.Error("bad FEN accepted")
	}
}

func TestRandomSide(t *testing.T) {
	seen := map[[2]bool]bool{}
	for seed := uint64(1); seed <= 20; seed++ {
		cfg := Config{Engine: [2]bool{false, true}, Level: LevelNovice, RandomSide: true, Seed: seed}
		g1, _ := New(cfg, Deps{})
		g2, _ := New(cfg, Deps{})
		if g1.cfg.Engine != g2.cfg.Engine {
			t.Fatal("same seed, different sides")
		}
		seen[g1.cfg.Engine] = true
	}
	if len(seen) != 2 {
		t.Errorf("sides seen: %v", seen)
	}
}

func TestFlagFallLoses(t *testing.T) {
	h := newHarness(t, Config{Time: clock.Control{Main: 1000}}, nil)
	if s := h.last(); !s.Clock.HasDeadline || s.Clock.Deadline != h.clk.Now().UnixMilli()+1000 || s.At != h.clk.Now().UnixMilli() || s.MoveLimit != 0 {
		t.Fatalf("clock %+v at %d, move limit %d", s.Clock, s.At, s.MoveLimit)
	}
	h.clk.Advance(400 * time.Millisecond)
	h.move(mv("h2e2"))
	h.clk.Advance(999 * time.Millisecond)
	if h.g.g.Status().Over {
		t.Fatal("over before the deadline")
	}
	h.clk.Advance(time.Millisecond)
	st, s := h.g.g.Status(), h.last()
	if st.Reason != rules.ReasonTimeout || st.Winner != rules.Red || !s.Clock.Flagged || s.Clock.Loser != rules.Black {
		t.Fatalf("status %+v, clock %+v", st, s.Clock)
	}
	if s.Board.CanMove || s.CanUndo {
		t.Error("moves or undo allowed after a flag fall")
	}
	h.g.Tap(mv("h9g7").From)
	h.g.Undo()
	if h.g.g.Plies() != 1 {
		t.Error("game changed after the flag fall")
	}
}

func TestFlagFallStopsEngine(t *testing.T) {
	release, started := make(chan struct{}), make(chan context.Context, 4)
	h := newHarness(t, Config{Engine: [2]bool{false, true}, Level: LevelNovice, Time: clock.Control{Main: 1000}}, heldEngine(release, started))
	h.move(mv("h2e2"))
	ctx := <-started
	h.clk.Advance(time.Second)
	if st := h.g.g.Status(); st.Reason != rules.ReasonTimeout || st.Winner != rules.Red {
		t.Fatalf("%+v", st)
	}
	if ctx.Err() == nil {
		t.Error("engine not stopped")
	}
	close(release)
	h.runPost()
	if h.g.g.Plies() != 1 {
		t.Error("engine moved after its flag fell")
	}
}

func TestUndoTimesSideToMove(t *testing.T) {
	h := newHarness(t, Config{Time: clock.Control{Main: 10_000}}, nil)
	h.clk.Advance(2 * time.Second)
	h.move(mv("h2e2"))
	h.clk.Advance(3 * time.Second)
	h.g.Undo()
	v := h.last().Clock
	if !v.Running || v.Turn != rules.Red || v.Ms != [2]int64{8000, 7000} {
		t.Fatalf("clock %+v", v)
	}
}

// tickingClock moves 1 ms forward on every Now once armed, so an action
// that reads the time twice sees two different times.
type tickingClock struct {
	*mock.Clock
	armed bool
	extra time.Duration
}

func (c *tickingClock) Now() time.Time {
	if !c.armed {
		return c.Clock.Now()
	}
	t := c.Clock.Now().Add(c.extra)
	c.extra += time.Millisecond
	return t
}

// TestMoveNearDeadlineUsesOneTime: each action decides the flag fall and
// updates the clock with one reading of the time.
func TestMoveNearDeadlineUsesOneTime(t *testing.T) {
	for _, c := range []struct {
		name   string
		before time.Duration // time used before the move
		played bool
	}{{"just before", 1999 * time.Millisecond, true}, {"at", 2000 * time.Millisecond, false}} {
		t.Run(c.name, func(t *testing.T) {
			h := newHarness(t, Config{Time: clock.Control{Main: 2000}}, nil)
			tc := &tickingClock{Clock: h.clk}
			h.g.d.Clock = tc
			h.clk.Advance(c.before)
			h.g.Tap(mv("h2e2").From)
			tc.armed = true
			h.g.Tap(mv("h2e2").To)
			st, v := h.g.g.Status(), h.last().Clock
			if c.played {
				if h.g.g.Plies() != 1 || st.Over || v.Flagged || !v.Running || v.Turn != rules.Black || v.Ms[rules.Red] != 1 {
					t.Fatalf("plies %d, status %+v, clock %+v", h.g.g.Plies(), st, v)
				}
				if h.g.timer == nil {
					t.Error("no timer for Black's deadline")
				}
			} else if h.g.g.Plies() != 0 || st.Reason != rules.ReasonTimeout || st.Winner != rules.Black || !v.Flagged {
				t.Fatalf("plies %d, status %+v, clock %+v", h.g.g.Plies(), st, v)
			}
		})
	}
}

func TestUndoNearDeadlineUsesOneTime(t *testing.T) {
	h := newHarness(t, Config{Time: clock.Control{Main: 2000}}, nil)
	h.move(mv("h2e2"))
	tc := &tickingClock{Clock: h.clk}
	h.g.d.Clock = tc
	h.clk.Advance(1999 * time.Millisecond)
	tc.armed = true
	h.g.Undo()
	st, v := h.g.g.Status(), h.last().Clock
	if h.g.g.Plies() != 0 || st.Over || v.Flagged || !v.Running || v.Turn != rules.Red {
		t.Fatalf("plies %d, status %+v, clock %+v", h.g.g.Plies(), st, v)
	}
}

func TestSupportedSeats(t *testing.T) {
	for _, seats := range [][2]bool{{false, false}, {true, false}, {false, true}} {
		if _, err := New(Config{Engine: seats, Level: LevelNovice}, Deps{}); err != nil {
			t.Errorf("seats %v: %v", seats, err)
		}
	}
}

// Each level of the list searches its number of plies, and the snapshot names it.
func TestLevels(t *testing.T) {
	for level, depth := range map[Level]int{LevelNovice: 1, LevelBeginner: 2, LevelMedium: 3, LevelAdvanced: 4} {
		asked := make(chan int, 1)
		h := newHarness(t, Config{Engine: [2]bool{true, false}, Level: level}, func(_ context.Context, req engine.Request) (rules.Move, error) {
			asked <- req.Depth
			return mv("h2e2"), nil
		})
		if got := <-asked; got != depth {
			t.Errorf("%s searches %d plies, want %d", level, got, depth)
		}
		if got := h.last().Level; got != level {
			t.Errorf("snapshot level %q, want %q", got, level)
		}
	}
	if len(Levels) != 4 {
		t.Errorf("levels %v", Levels)
	}
}

// The device's clock set back while the computer thinks does not hold its move up.
func TestClockSetBackWhileThinking(t *testing.T) {
	release, started := make(chan struct{}), make(chan context.Context, 4)
	close(release)
	h := newHarness(t, Config{Engine: [2]bool{true, false}, Level: LevelBeginner}, heldEngine(release, started))
	h.clk.Advance(-time.Hour)
	h.runPost()
	h.clk.Advance(replyTime)
	if h.g.g.Plies() != 1 {
		t.Fatal("the computer still waits")
	}
}

// The user's side is at the bottom, after a restart too; a simulated game has Red there.
func TestUserAtTheBottom(t *testing.T) {
	still := func(ctx context.Context, _ engine.Request) (rules.Move, error) {
		<-ctx.Done()
		return rules.Move{}, ctx.Err()
	}
	check := func(cfg Config) (flipped bool) {
		t.Helper()
		h := newHarness(t, cfg, still)
		flipped = h.g.Played().Engine[rules.Red]
		if got := h.last().Board.Flipped; got != flipped {
			t.Errorf("%+v: flipped %v, want %v", cfg, got, flipped)
		}
		h.g.Restart()
		if got := h.last().Board.Flipped; got != flipped {
			t.Errorf("%+v: flipped %v after a restart, want %v", cfg, got, flipped)
		}
		return flipped
	}
	check(Config{})
	check(Config{Engine: [2]bool{rules.Black: true}, Level: LevelNovice})
	check(Config{Engine: [2]bool{rules.Red: true}, Level: LevelNovice})
	turned := 0
	for seed := range uint64(20) {
		if check(Config{Engine: [2]bool{rules.Black: true}, Level: LevelNovice, RandomSide: true, Seed: seed}) {
			turned++
		}
	}
	if turned == 0 || turned == 20 {
		t.Errorf("%d of 20 random games have the user on Black", turned)
	}
}

// A search counts as under way until its goroutine has handed in the result,
// the result of a search that was stopped too; the move then waits on the clock.
func TestSearching(t *testing.T) {
	release, started := make(chan struct{}), make(chan context.Context, 4)
	h := newHarness(t, Config{Engine: [2]bool{true, false}, Level: LevelBeginner}, heldEngine(release, started))
	<-started
	if !h.g.Searching() {
		t.Fatal("not searching while the engine is held")
	}
	h.g.Restart() // stops that search and starts another
	<-started
	close(release)
	h.runPost()
	if !h.g.Searching() {
		t.Fatal("one of the two searches has handed in; the other has not")
	}
	h.runPost()
	if h.g.Searching() {
		t.Fatal("still searching after both handed in")
	}
	if h.g.g.Plies() != 0 {
		t.Fatal("the move did not wait for the reply time")
	}
	h.clk.Advance(replyTime)
	if h.g.g.Plies() != 1 {
		t.Fatal("the computer did not move")
	}
}
