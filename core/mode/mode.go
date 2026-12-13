// Package mode is the mode information module: for xiangqi and for jieqi the
// rating, the rank, the record and the placement progress of the account
// signed in, and the rules of each mode with what a friend room may choose
// (API doc §3.4).
//
// All methods and callbacks run on the core's queue.
package mode

import (
	"net/url"
	"slices"

	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
)

// Snapshot is what the mode information module publishes.
type Snapshot struct {
	// Ratings holds, for each game, the score, the rank (Level, BestLevel),
	// the record (Games, Wins, Draws, Losses) and the placement progress
	// (PlacementGames of protocol.PlacementTotal); nil when signed out.
	Ratings *protocol.Ratings
	// Loaded says Rules and Friend came from the server.
	Loaded bool
	// Rules holds the rules of each matched mode.
	Rules []protocol.ModeRule
	// Friend holds the times a friend room may choose from.
	Friend protocol.FriendOptions
}

func (s Snapshot) Clone() Snapshot {
	if s.Ratings != nil {
		s.Ratings = &protocol.Ratings{Xiangqi: s.Ratings.Xiangqi.Clone(), Jieqi: s.Ratings.Jieqi.Clone()}
	}
	s.Rules = slices.Clone(s.Rules)
	s.Friend.BaseMs = slices.Clone(s.Friend.BaseMs)
	s.Friend.MoveLimitMs = slices.Clone(s.Friend.MoveLimitMs)
	return s
}

type Config struct {
	// Do makes an HTTP request and calls done on the queue.
	Do      func(method, path string, query url.Values, in, out any, done func(error))
	Publish func(Snapshot)
	// Toast reports a failure by its status code.
	Toast func(code string)
}

// Mode is the mode information module.
type Mode struct {
	cfg     Config
	s       Snapshot
	loading bool
}

func New(cfg Config) *Mode { return &Mode{cfg: cfg} }

// SetRatings takes the ratings of the account signed in, which the account
// module reads; nil when signed out.
func (m *Mode) SetRatings(r *protocol.Ratings) {
	if r == nil && m.s.Ratings == nil {
		return // still signed out: nothing to tell
	}
	m.s.Ratings = r
	m.cfg.Publish(m.s)
}

// Load reads the rules of the modes; the values are the server's and may
// change without a new client version.
func (m *Mode) Load() {
	if m.loading {
		return
	}
	m.loading = true
	var out protocol.Modes
	m.cfg.Do("GET", "/v1/modes", nil, nil, &out, func(err error) {
		m.loading = false
		if err != nil {
			// unauthorized ends the session in the core, which shows log-in.
			if code := protocol.CodeOf(err); code != protocol.CodeUnauthorized {
				m.cfg.Toast(code)
			}
			return
		}
		m.s.Loaded, m.s.Rules, m.s.Friend = true, out.Modes, out.Friend
		m.cfg.Publish(m.s)
	})
}
