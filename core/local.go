package core

import (
	"math/rand/v2"

	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/core/local"
	"github.com/nova-digital-tech/xiaoju-core/rules"
)

// The UI's calls into the local game: games against the computer and
// simulated games. Each change publishes a new local.Snapshot; board events
// arrive as BoardEvent notifications.

// StartLocalGame opens a local game with cfg, closing the one open before.
// It returns the errors of local.New for a bad cfg, and then opens nothing.
// A zero cfg.Seed is replaced by a random one.
func (c *Core) StartLocalGame(cfg local.Config) error {
	g, err := c.newLocal(cfg)
	if err != nil {
		return err
	}
	c.post(func() { c.openLocal(g) })
	return nil
}

func (c *Core) newLocal(cfg local.Config) (*local.Game, error) {
	if cfg.Seed == 0 {
		cfg.Seed = rand.Uint64()
	}
	var g *local.Game
	recorded := false
	var err error
	g, err = local.New(cfg, local.Deps{
		Clock:  c.clock,
		Post:   c.post,
		Engine: c.engine,
		Publish: func(s local.Snapshot) {
			publish(c, s)
			// A game is recorded when it first ends; taking the last move
			// back and ending it again does not record it twice. Back at
			// the start (restart) it counts as a new game.
			switch {
			case s.Board.Status.Over:
				if !recorded {
					recorded = true
					c.recordLocal(g)
				}
			case !s.Board.HasLast:
				recorded = false
			}
		},
		Events: func(ev []board.Event) {
			for _, e := range ev {
				c.notify(BoardEvent{e})
			}
		},
	})
	return g, err
}

// openLocal runs on the queue: it closes the open local game and starts g.
func (c *Core) openLocal(g *local.Game) {
	if c.local != nil {
		c.local.Close()
	}
	c.local = g
	g.Start()
}

// LocalTap handles a tap on a square of the local game's board.
func (c *Core) LocalTap(s rules.Square) { c.onLocal(func(g *local.Game) { g.Tap(s) }) }

// LocalFlip turns the local game's board round.
func (c *Core) LocalFlip() { c.onLocal((*local.Game).Flip) }

// LocalUndo takes back the user's last move (and the engine's reply).
func (c *Core) LocalUndo() { c.onLocal((*local.Game).Undo) }

// LocalRestart starts the local game again with the same settings.
func (c *Core) LocalRestart() { c.onLocal((*local.Game).Restart) }

// LocalReview shows the position after the first n moves of a simulated
// game, or the game as it stands for n at or past its last move.
func (c *Core) LocalReview(n int) { c.onLocal(func(g *local.Game) { g.Review(n) }) }

// LocalResign resigns the local game for the user.
func (c *Core) LocalResign() { c.onLocal((*local.Game).Resign) }

// CloseLocalGame closes the local game and publishes the zero local.Snapshot.
func (c *Core) CloseLocalGame() {
	c.post(func() {
		if c.local != nil {
			c.local.Close()
			c.local = nil
			publish(c, local.Snapshot{})
		}
	})
}

func (c *Core) onLocal(f func(*local.Game)) {
	c.post(func() {
		if c.local != nil {
			f(c.local)
		}
	})
}
