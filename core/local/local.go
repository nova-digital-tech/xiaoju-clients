// Package local plays local xiangqi games (client doc §6, 对局的种类): two
// seats, Red and Black, each taken by the user or by the engine. A game
// against the computer has one engine seat; a simulated game has none. It
// offers undo, restart and resignation, times the game with the rule
// package's clock, and runs the engine on its own goroutine, its result
// queued back and discarded if the game changed meanwhile.
//
// A Game is not safe for concurrent use: every method and callback runs on
// the core's queue. Deps.Clock's timers and Deps.Post must run there too.
package local

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"time"

	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/engine"
	"github.com/nova-digital-tech/xiaoju-clients/platform"
	"github.com/nova-digital-tech/xiaoju-core/clock"
	"github.com/nova-digital-tech/xiaoju-core/rules"
)

// Config is how a local game is set up.
type Config struct {
	// Start is the FEN to start from; empty means the standard start.
	Start string
	// Handicap lists the pieces taken off the standard start
	// (rules.HandicapStart). It needs an empty Start. Against the computer
	// the engine gives them (product doc §19: any but the king, any number):
	// they are named as squares of Red's half and taken from the engine's
	// half, turned round when the engine plays Black. In a simulated game
	// they are the squares themselves.
	Handicap []rules.Square
	// Engine says which seats, indexed by rules.Color, the engine plays:
	// one for a game against the computer, none for a simulated game.
	Engine [2]bool
	// RandomSide swaps the seats or not, by Seed. It needs exactly one engine
	// seat.
	RandomSide bool
	// Level is the engine's strength, one of Levels when it has a seat.
	Level Level
	// Time is the time control; the zero Control means no time limit.
	Time clock.Control
	// Seed makes the engine's choices and RandomSide repeatable.
	Seed uint64
}

// Errors of New.
var (
	ErrHandicapStart = errors.New("local: a handicap needs the standard start")
	ErrRandomSide    = errors.New("local: a random side needs one engine seat")
	ErrSeats         = errors.New("local: at least one seat must be the user's")
	ErrLevel         = errors.New("local: the engine has no such level")
)

// Engine finds a move; engine.Search is the real one.
type Engine func(ctx context.Context, req engine.Request) (rules.Move, error)

// Deps is what a game needs from the core.
type Deps struct {
	Clock   platform.Clock    // its timers run on the queue
	Post    func(func()) bool // runs f on the queue
	Engine  Engine            // nil means engine.Search
	Publish func(Snapshot)
	Events  func([]board.Event) // board events, for sound and animation
}

// Snapshot is the local game the UI draws.
type Snapshot struct {
	Active bool // a game is open; the zero Snapshot means none
	Board  board.Snapshot
	Engine [2]bool // the engine's seats
	Level  Level   // the engine's, when it has a seat
	Timed  bool
	// Clock is what the clock shows at the time of the snapshot; the UI
	// counts down to Clock.Deadline itself. In milliseconds since the epoch.
	Clock clock.View
	// At is when the snapshot was taken, in milliseconds since the epoch:
	// the side to move has Clock.Deadline - At left for its move.
	At int64
	// MoveLimit is the longest time for one move in main time, 0 for none.
	MoveLimit int64
	Thinking  bool // the engine is looking for a move
	CanUndo   bool
	Plies     int // the moves played so far
	// Status is the game's, which Board.Status is not while an earlier
	// position is shown.
	Status rules.Status
	// Shown is how many moves lead to the position Board shows: Plies,
	// unless a simulated game is reviewed at an earlier one (Review).
	Shown int
}

// Clone returns a copy that shares nothing with s.
func (s Snapshot) Clone() Snapshot {
	s.Board = s.Board.Clone()
	return s
}

// Game is one local game.
type Game struct {
	cfg   Config
	d     Deps
	start string

	g     *rules.Game
	b     *board.Board
	clk   clock.Clock
	timer platform.Timer

	review *Replay // the earlier position shown; nil while the game is shown as it stands

	cancel context.CancelFunc // the engine's search; nil when not thinking
	gen    int                // bumped to discard a search's result
	closed bool
}

// New checks cfg and returns a game that starts with Start.
func New(cfg Config, d Deps) (*Game, error) {
	if d.Engine == nil {
		d.Engine = engine.Search
	}
	start := cfg.Start
	if cfg.Engine[0] && cfg.Engine[1] {
		return nil, ErrSeats
	}
	if cfg.RandomSide {
		if cfg.Engine[0] == cfg.Engine[1] {
			return nil, ErrRandomSide
		}
		if rand.New(rand.NewPCG(cfg.Seed, 1)).IntN(2) == 1 {
			cfg.Engine[0], cfg.Engine[1] = cfg.Engine[1], cfg.Engine[0]
		}
	}
	switch {
	case len(cfg.Handicap) > 0 && start != "":
		return nil, ErrHandicapStart
	case len(cfg.Handicap) > 0:
		removed := slices.Clone(cfg.Handicap)
		for i, s := range removed {
			if !cfg.Engine[0] && !cfg.Engine[1] {
				break // a simulated game: the squares as given
			}
			if !s.Valid() || s.Rank() >= rules.Ranks/2 {
				return nil, fmt.Errorf("%w: %v is not on Red's half", rules.ErrHandicapSquare, s)
			}
			if cfg.Engine[rules.Black] {
				removed[i] = rules.Squares - 1 - s // turned round to Black's half
			}
		}
		p, err := rules.HandicapStart(removed...)
		if err != nil {
			return nil, err
		}
		start = p.FEN()
	case start == "":
		start = rules.StartFEN
	}
	if (cfg.Engine[0] || cfg.Engine[1]) && cfg.Level.depth() == 0 {
		return nil, ErrLevel
	}
	if cfg.Time != (clock.Control{}) {
		if _, err := clock.New(cfg.Time); err != nil {
			return nil, err
		}
	}
	if _, err := rules.NewGame(start, rules.Options{PerpetualCheck: true}); err != nil {
		return nil, err
	}
	return &Game{cfg: cfg, d: d, start: start}, nil
}

// Start begins the game, or begins it again from the start (restart).
func (x *Game) Start() {
	if x.closed {
		return
	}
	x.stopThinking()
	x.review = nil
	x.g, _ = rules.NewGame(x.start, rules.Options{PerpetualCheck: true}) // New checked it
	x.b = board.NewXiangqi(x.start, x.g, !x.cfg.Engine[rules.Red], !x.cfg.Engine[rules.Black])
	now := x.now()
	if x.timed() {
		x.clk, _ = clock.New(x.cfg.Time)
		if !x.g.Status().Over {
			x.clk = x.clk.Start(x.g.SideToMove(), now)
		}
	}
	x.settle(nil, now)
}

// Restart starts the game again with the same settings.
func (x *Game) Restart() { x.Start() }

// Tap handles a tap on a square; a move it completes is played.
func (x *Game) Tap(s rules.Square) {
	if x.closed {
		return
	}
	now := x.now()
	if x.review != nil {
		return // an earlier position takes no move
	}
	if m, ok := x.b.Tap(s); ok {
		x.play(m, now)
		return
	}
	x.publish(now)
}

// Flip turns the board round.
func (x *Game) Flip() {
	if x.closed {
		return
	}
	x.b.Flip()
	x.publish(x.now())
}

// Undo takes back moves until a user seat is to move again: one move in a
// simulated game, the user's last move and the engine's reply against the
// computer. A search under way is stopped and its result discarded. It does
// nothing when CanUndo is false.
func (x *Game) Undo() {
	if x.closed || !x.canUndo() {
		return
	}
	now := x.now()
	if x.flagged(now) {
		return
	}
	x.stopThinking()
	x.review = nil
	for x.g.Undo() == nil && x.cfg.Engine[x.g.SideToMove()] && x.g.Plies() > 0 {
	}
	if x.timed() {
		// Time the side now to move; the time used so far stays used.
		// flagged(now) was false, so Stop(now) does not flag.
		x.clk = x.clk.Stop(now).Start(x.g.SideToMove(), now)
	}
	x.settle(x.b.Update(), now)
}

// Resign ends the game as lost by the user: by the side to move in a
// simulated game, by the user's seat against the computer.
func (x *Game) Resign() {
	now := x.now()
	if x.closed || x.g.Status().Over || x.flagged(now) {
		return
	}
	loser := x.g.SideToMove()
	if x.cfg.Engine[loser] {
		loser = loser.Opponent()
	}
	x.stopThinking()
	x.review = nil
	_ = x.g.Resign(loser) // the game is not over
	x.settle(x.b.Update(), now)
}

// Review shows the position after the first n moves of a simulated game,
// keeping every move played (product doc §8.3: 上一步, 下一步, 回到起点); n
// at or past the last move shows the game as it stands again, where moves
// are played. A game against the computer is not reviewed.
func (x *Game) Review(n int) {
	if x.closed || x.cfg.Engine[rules.Red] || x.cfg.Engine[rules.Black] {
		return
	}
	n = max(n, 0)
	if x.review == nil {
		if n >= x.g.Plies() {
			return
		}
		r, err := NewReplay(x.start, x.g.Moves())
		if err != nil {
			return // the moves were played on this start
		}
		r.Last()
		x.review = r
	}
	ev := x.review.Jump(n)
	if n >= x.g.Plies() {
		x.review = nil
	}
	x.publish(x.now())
	if len(ev) > 0 {
		x.d.Events(ev)
	}
}

// Sandbox opens a sandbox on the position shown, turned as the game's board.
func (x *Game) Sandbox() (*Sandbox, error) {
	fen := x.g.FEN()
	if x.review != nil {
		fen = x.review.g.FEN()
	}
	s, err := NewSandbox(fen)
	if err == nil && x.b.Snapshot().Flipped {
		s.Flip()
	}
	return s, err
}

// Played is a game so far, for the records.
type Played struct {
	Start  string
	Moves  []rules.Move
	Status rules.Status
	Engine [2]bool // the engine's seats
}

// Played returns the game so far. Call it after Start.
func (x *Game) Played() Played {
	return Played{x.start, x.g.Moves(), x.g.Status(), x.cfg.Engine}
}

// Close stops the engine and the clock's timer; the game does nothing after.
func (x *Game) Close() {
	x.stopThinking()
	if x.timer != nil {
		x.timer.Stop()
	}
	x.closed = true
}

func (x *Game) timed() bool { return x.cfg.Time != (clock.Control{}) }

func (x *Game) now() int64 { return x.d.Clock.Now().UnixMilli() }

// flagged applies a loss on time that is due at now, and reports whether it
// did. Each action reads the time once and passes that now to every step,
// so the flag-fall decision and the clock update cannot disagree.
func (x *Game) flagged(now int64) bool {
	if !x.timed() || x.g.Status().Over {
		return false
	}
	if x.clk = x.clk.Expire(now); !x.clk.Flagged {
		return false
	}
	x.stopThinking()
	_ = x.g.FlagFall(x.clk.Loser) // the game is not over
	x.settle(x.b.Update(), now)
	return true
}

// play plays m for the side to move at now, unless that side has lost on
// time by then.
func (x *Game) play(m rules.Move, now int64) {
	if x.flagged(now) {
		return
	}
	if x.g.Play(m) != nil {
		x.publish(now) // refused; Tap only offers legal moves
		return
	}
	if x.timed() {
		x.clk = x.clk.Press(now) // flagged(now) was false, so Press does not flag
	}
	x.settle(x.b.Update(), now)
}

// settle follows every change of the game: it stops the clock at the end,
// sets the timer for a loss on time, publishes, reports the board events
// and lets the engine think if it is to move.
func (x *Game) settle(ev []board.Event, now int64) {
	if x.timer != nil {
		x.timer.Stop()
		x.timer = nil
	}
	if x.timed() {
		if x.g.Status().Over {
			x.clk = x.clk.Stop(now)
		} else if v := x.clk.View(now); v.HasDeadline {
			x.timer = x.d.Clock.AfterFunc(time.Duration(v.Deadline-now)*time.Millisecond, func() {
				x.timer = nil
				if now := x.now(); !x.closed && !x.flagged(now) {
					x.settle(nil, now) // early; set the timer again
				}
			})
		}
	}
	x.think()
	x.publish(now)
	if len(ev) > 0 {
		x.d.Events(ev)
	}
}

// replyTime is the least time the computer takes over a move: a fast search
// would answer before the move it answers has been seen landing.
const replyTime = 600 * time.Millisecond

// think starts the engine on its own goroutine when one of its seats is to
// move. Its move comes back through Post and is played only if nothing
// stopped the search meanwhile.
func (x *Game) think() {
	side := x.g.SideToMove()
	if x.cancel != nil || x.g.Status().Over || !x.cfg.Engine[side] {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	x.gen++
	gen := x.gen
	x.cancel = cancel
	req := engine.Request{Start: x.start, Moves: x.g.Moves(), Depth: x.cfg.Level.depth(), Seed: x.cfg.Seed + uint64(x.g.Plies())}
	search := x.d.Engine
	began := x.now()
	go func() {
		m, err := search(ctx, req)
		answer := func() {
			if gen != x.gen || x.closed {
				return // stopped: undo, restart, resignation, flag fall or close
			}
			x.cancel()
			x.cancel = nil
			now := x.now()
			if err != nil {
				// shortcut: the engine fails only on a request the game itself built, so this is not reported; add a Toast if it ever happens.
				x.publish(now)
				return
			}
			x.play(m, now)
		}
		x.d.Post(func() {
			if wait := replyTime - time.Duration(x.now()-began)*time.Millisecond; wait > 0 && gen == x.gen && !x.closed {
				x.d.Clock.AfterFunc(wait, answer)
				return
			}
			answer()
		})
	}()
}

// stopThinking stops a search under way and discards its result.
func (x *Game) stopThinking() {
	x.gen++
	if x.cancel != nil {
		x.cancel()
		x.cancel = nil
	}
}

// canUndo reports whether a user seat has a move to take back in a game
// not ended by resignation or time.
func (x *Game) canUndo() bool {
	if r := x.g.Status().Reason; r == rules.ReasonResign || r == rules.ReasonTimeout {
		return false
	}
	side := x.g.SideToMove()
	for i := x.g.Plies(); i > 0; i-- {
		side = side.Opponent() // the side that played ply i
		if !x.cfg.Engine[side] {
			return true
		}
	}
	return false
}

func (x *Game) publish(now int64) {
	s := Snapshot{
		Active:   true,
		Board:    x.b.Snapshot(),
		Engine:   x.cfg.Engine,
		Level:    x.cfg.Level,
		Timed:    x.timed(),
		Thinking: x.cancel != nil,
		CanUndo:  x.canUndo(),
		Plies:    x.g.Plies(),
		Shown:    x.g.Plies(),
		Status:   x.g.Status(),
	}
	if x.review != nil {
		s.Board, s.Shown = x.review.b.Snapshot(), x.review.g.Plies()
	}
	if s.Timed {
		s.Clock, s.At, s.MoveLimit = x.clk.View(now), now, x.cfg.Time.MoveLimit
	}
	x.d.Publish(s)
}
