// Package online plays online xiangqi games (client doc §6, 联机对局; api/ws.md
// §5, §6, §8). The server decides: the module shows the user's move at once,
// judged by the rule package, while it is sent, and takes the server's
// position back whenever the two disagree (ws.md 5.4).
//
// An Online is not safe for concurrent use: every method and callback runs
// on the core's queue.
package online

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/core/conn"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-core/rules"
)

const gameXiangqi = "xiangqi"

// Kinds of game request (ws.md 6.1), for Ask.
const (
	AskDraw     = "draw"
	AskTakeback = "takeback"
)

// Deps is what the module needs from the core.
type Deps struct {
	// Request sends a request on the long connection (conn.Conn.Request).
	Request func(m conn.Request, done conn.Done)
	// Local turns a time of the server into the device's time, both in
	// milliseconds since the epoch.
	Local   func(serverMs int64) int64
	Publish func(Snapshot)
	Events  func([]board.Event) // board events, for sound and animation
	Toast   func(code string)   // a status code to show (api/codes.md)
	// Opened is called for a game the UI is not showing yet: a game that
	// started, or an unfinished one found after connecting.
	Opened func(gameID string)
	// Gone is called when the game being played no longer exists on the
	// server after a reconnect.
	Gone func()
}

// Player is a player's public information. Level is 0 for a guest or an
// unplaced player.
type Player struct {
	ID, Name, Avatar string
	Guest            bool
	Level            int
}

// Clock is the server's clock as of its last message. Times are the
// device's, in milliseconds since the epoch; the UI counts down to Deadline
// itself and never decides a loss on time (ws.md 5.7).
type Clock struct {
	Ms       [2]int64 // time left, by rules.Color
	Byoyomi  [2]bool
	Running  bool
	Active   rules.Color // the side being timed; valid when Running
	Deadline int64       // when Active loses on time
}

// Ask is a game request waiting for its answer.
type Ask struct {
	Kind      string // AskDraw or AskTakeback
	From      rules.Color
	ExpiresAt int64 // the device's time
}

// Rating is the user's rating change of a rated game (ws.md 8.1). The Before
// values count only with PlacedBefore, the After values only with Placed.
type Rating struct {
	Placed, PlacedBefore    bool
	Done, Total             int // placement progress
	ScoreBefore, ScoreAfter int
	LevelBefore, LevelAfter int
}

// Result is how the game ended, as the server said.
type Result struct {
	Drawn  bool
	Winner rules.Color // valid unless Drawn
	Reason string      // api/codes.md §2
	Rated  bool        // Rating is set: a rated game's game-end arrived
	Rating Rating
}

// Snapshot is the online game the UI draws. Arrays of two are indexed by
// rules.Color.
type Snapshot struct {
	Active   bool // a game is open; the zero Snapshot means none
	GameID   string
	Mode     string // rated, free or friend
	RoomCode string // of a friend game
	You      rules.Color
	Players  [2]Player
	Control  protocol.Control
	StartFEN string
	Moves    []rules.Move // from StartFEN, the move being sent included
	Board    board.Snapshot
	Clock    Clock
	// Sending is true while the user's move waits for the server's reply.
	Sending bool
	// Online tells who is connected; ForfeitAt is when a disconnected side
	// loses (the device's time), 0 while connected.
	Online    [2]bool
	ForfeitAt [2]int64
	AsksLeft  [2]protocol.AsksLeft
	Asking    bool // Pending is set
	Pending   Ask
	Over      bool // Result is set
	Result    Result
}

// Clone returns a copy that shares nothing with s.
func (s Snapshot) Clone() Snapshot {
	s.Moves = slices.Clone(s.Moves)
	s.Board = s.Board.Clone()
	return s
}

// game is the game being shown.
type game struct {
	info  protocol.Game // as first received, without its steps
	start string        // the position g started from
	g     *rules.Game
	b     *board.Board
	// base is the number of moves before start: 0 unless the rule package
	// could not follow the server's moves and g starts from its position.
	base  int
	moves []rules.Move // confirmed by the server, from start
	// sent: g holds one more move than moves, waiting for the server's reply.
	sent    bool
	syncing bool // a sync or get-game is under way; moves wait for its reply
	ended   bool // the end of the game was reported as a board event

	clock   protocol.Clock
	online  [2]bool
	forfeit [2]int64
	left    protocol.BySide[protocol.AsksLeft]
	pending *protocol.PendingAsk
	status  protocol.Status // the server's; the rule package's may be ahead
	rating  *protocol.Rating
}

// Online is the online game module.
type Online struct {
	d   Deps
	cur *game
}

func New(d Deps) *Online { return &Online{d: d} }

var options = rules.Options{PerpetualCheck: true}

func side(s string) rules.Color {
	if s == rules.Black.String() {
		return rules.Black
	}
	return rules.Red
}

func str(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

// Digest is the check value of ws.md 5.4 for a position and a status.
func Digest(gameID string, seq int, fen string, s protocol.Status) string {
	sum := sha256.Sum256(fmt.Appendf(nil, "%s|%d|%s|%t|%s|%s", gameID, seq, fen, s.Over, str(s.Winner), str(s.Reason)))
	return hex.EncodeToString(sum[:])[:32]
}

func decode[T any](data []byte) (m T, ok bool) {
	return m, json.Unmarshal(data, &m) == nil
}

// Handle takes a message of the server, pushed or the reply to a request.
// data is read during the call only. Messages of other modules are ignored.
func (x *Online) Handle(data []byte) {
	h, ok := decode[protocol.Head](data)
	if !ok {
		return
	}
	if h.Type == protocol.TypeGameStart || h.Type == protocol.TypeGame {
		if m, ok := decode[protocol.GameMsg](data); ok {
			x.adopt(m.Game)
		}
		return
	}
	st := x.cur
	if st == nil {
		return
	}
	switch h.Type {
	case protocol.TypeMove:
		if m, ok := decode[protocol.Move](data); ok {
			x.onMove(st, m)
		}
	case protocol.TypeTakeback:
		if m, ok := decode[protocol.Takeback](data); ok {
			x.onTakeback(st, m)
		}
	case protocol.TypeAsked:
		if m, ok := decode[protocol.Asked](data); ok {
			st.left = m.Left
			st.pending = &protocol.PendingAsk{Kind: m.Kind, From: m.From, ExpiresAt: m.ExpiresAt}
			x.publish()
		}
	case protocol.TypeAskClosed:
		st.pending = nil
		x.publish()
	case protocol.TypePresence:
		if m, ok := decode[protocol.Presence](data); ok {
			c := side(m.Side)
			st.online[c], st.forfeit[c] = m.Online, 0
			if !m.Online && m.ForfeitAt != nil {
				st.forfeit[c] = x.d.Local(*m.ForfeitAt)
			}
			x.publish()
		}
	case protocol.TypeGameEnd:
		if m, ok := decode[protocol.GameEnd](data); ok && m.GameID == st.info.GameID {
			x.onEnd(st, m)
		}
	}
}

// adopt shows the server's whole game: a new game, or the game after a
// reconnect or a failed sync.
func (x *Online) adopt(pg protocol.Game) {
	if pg.Game != gameXiangqi {
		return
	}
	st := &game{info: pg, start: pg.StartFen, clock: pg.Clock,
		online: [2]bool{pg.Online.Red, pg.Online.Black},
		left:   pg.Requests.Left, pending: pg.Requests.Pending, status: pg.Status}
	st.info.Steps = nil
	g, err := rules.NewGame(st.start, options)
	for _, s := range pg.Steps {
		var m rules.Move
		if err == nil {
			m, err = rules.ParseMove(s.Move)
		}
		if err == nil {
			err = g.Play(m)
		}
		st.moves = append(st.moves, m)
	}
	if err != nil || g.FEN() != pg.Fen {
		// The rule package does not follow the server, and the server
		// decides (ws.md 2.1): go on from its position, without the moves.
		st.start, st.base, st.moves = pg.Fen, pg.Seq, nil
		if g, err = rules.NewGame(st.start, options); err != nil {
			return
		}
	}
	you := side(pg.You)
	st.g = g
	st.b = board.NewXiangqi(st.start, g, you == rules.Red, you == rules.Black)
	old := x.cur
	same := old != nil && old.info.GameID == pg.GameID
	flip := you == rules.Black // the user's side at the bottom
	if same {
		flip = old.b.Snapshot().Flipped
		st.rating = old.rating
	}
	if flip {
		st.b.Flip()
	}
	st.ended = pg.Status.Over || g.Status().Over
	x.cur = st
	x.publish()
	if !same {
		x.d.Opened(pg.GameID)
	}
}

func (st *game) seq() int { return st.base + len(st.moves) }

// state is the status the check value is made of: the server's once it said
// the game is over, else the rule package's.
func (st *game) state() protocol.Status {
	rs := st.g.Status()
	if st.status.Over || !rs.Over {
		return st.status
	}
	s := protocol.Status{Over: true}
	if !rs.Drawn {
		w := rs.Winner.String()
		s.Winner = &w
	}
	r := string(rs.Reason)
	s.Reason = &r
	return s
}

// agrees reports whether the confirmed position is the server's.
func (st *game) agrees(seq int, fen, digest string) bool {
	return seq == st.seq() && fen == st.g.FEN() &&
		digest == Digest(st.info.GameID, seq, fen, st.state())
}

// replay brings g to moves, taking back and playing only what differs.
func (st *game) replay(moves []rules.Move) error {
	cur := st.g.Moves()
	n := 0
	for n < len(cur) && n < len(moves) && cur[n] == moves[n] {
		n++
	}
	for i := len(cur); i > n; i-- {
		if err := st.g.Undo(); err != nil {
			return err
		}
	}
	for _, m := range moves[n:] {
		if err := st.g.Play(m); err != nil {
			return err
		}
	}
	return nil
}

// update follows every change of g: it returns the board events and notes
// whether the end of the game is among them.
func (st *game) update() []board.Event {
	ev := st.b.Update()
	st.ended = st.ended || slices.Contains(ev, board.EventEnd)
	return ev
}

func (x *Online) show(ev []board.Event) {
	x.publish()
	if len(ev) > 0 {
		x.d.Events(ev)
	}
}

// Tap handles a tap on a square. A move it completes is played and shown at
// once and sent to the server; a refusal brings the server's position back.
func (x *Online) Tap(s rules.Square) {
	st := x.cur
	if st == nil {
		return
	}
	if st.status.Over || st.sent || st.syncing {
		st.b.Clear()
		x.publish()
		return
	}
	m, ok := st.b.Tap(s)
	if !ok || st.g.Play(m) != nil {
		x.publish()
		return
	}
	st.sent = true
	x.show(st.update())
	req := &protocol.MoveRequest{Head: protocol.Head{Type: protocol.TypeMove}, Seq: st.seq(), Move: m.String()}
	x.d.Request(req, func(data []byte, err error) {
		if x.cur != st {
			return
		}
		st.sent = false
		if err != nil {
			// Refused, or the reply is lost and the move may or may not count.
			x.toast(err)
			x.resync(st)
			return
		}
		x.Handle(data)
	})
}

// Flip turns the board round.
func (x *Online) Flip() {
	if x.cur != nil {
		x.cur.b.Flip()
		x.publish()
	}
}

// Ask asks the opponent for a draw or to take a move back.
func (x *Online) Ask(kind string) {
	x.send(&protocol.Ask{Head: protocol.Head{Type: protocol.TypeAsk}, Kind: kind})
}

// WithdrawAsk withdraws the user's request.
func (x *Online) WithdrawAsk() { x.send(&protocol.Head{Type: protocol.TypeWithdrawAsk}) }

// Answer accepts or declines the opponent's request.
func (x *Online) Answer(accept bool) {
	x.send(&protocol.Answer{Head: protocol.Head{Type: protocol.TypeAnswer}, Accept: accept})
}

// Resign resigns the game.
func (x *Online) Resign() { x.send(&protocol.Head{Type: protocol.TypeResign}) }

// Leave leaves the game: one in progress is quit, which counts as a loss
// (ws.md 5.5); a finished one is closed and the zero Snapshot published.
func (x *Online) Leave() {
	if x.cur != nil && x.cur.status.Over {
		x.Close()
		return
	}
	x.send(&protocol.Head{Type: protocol.TypeQuit})
}

// Close drops the game without telling the server, for a session that ended.
func (x *Online) Close() {
	if x.cur != nil {
		x.cur = nil
		x.publish()
	}
}

// Resumed follows each handshake with its resume state (ws.md 2.1). With
// "game" the server pushes the game next; anything else means a game still
// in progress here is gone from the server.
func (x *Online) Resumed(resume string) {
	if resume != "game" && x.cur != nil && !x.cur.status.Over {
		x.Close()
		x.d.Gone()
	}
}

// send makes a request of the game in progress; a refusal becomes a toast.
func (x *Online) send(m conn.Request) {
	st := x.cur
	if st == nil || st.status.Over {
		return
	}
	x.d.Request(m, func(data []byte, err error) {
		if x.cur != st {
			return
		}
		if err != nil {
			x.toast(err)
			return
		}
		x.Handle(data)
	})
}

// toast shows the status code of a refusal.
// shortcut: a request lost to the network shows nothing, since api/codes.md has no code for it; add a Toast once one exists.
func (x *Online) toast(err error) {
	var pe *protocol.Error
	if errors.As(err, &pe) {
		x.d.Toast(pe.Code)
	}
}

func (x *Online) onMove(st *game, m protocol.Move) {
	if st.syncing || m.Seq <= st.seq() {
		return // the sync's reply covers it, or it is already here
	}
	mv, err := rules.ParseMove(m.Step.Move)
	if err != nil || m.Seq != st.seq()+1 {
		x.resync(st)
		return
	}
	// The user's own move is on the board already; then nothing changes.
	moves := append(slices.Clone(st.moves), mv)
	if st.replay(moves) != nil {
		x.resync(st)
		return
	}
	st.moves, st.clock = moves, m.Clock
	ev := st.update()
	if !st.agrees(m.Seq, m.Fen, m.Digest) {
		x.resync(st)
	}
	x.show(ev)
}

func (x *Online) onTakeback(st *game, m protocol.Takeback) {
	if st.syncing {
		return
	}
	n := len(st.moves) - m.Removed
	if m.Removed < 0 || n < 0 || st.replay(st.moves[:n]) != nil {
		x.resync(st)
		return
	}
	st.moves, st.clock = st.moves[:n], m.Clock
	st.update()
	if !st.agrees(m.Seq, m.Fen, m.Digest) {
		x.resync(st)
	}
	x.publish()
}

func (x *Online) onEnd(st *game, m protocol.GameEnd) {
	st.status = protocol.Status{Over: true, Winner: m.Winner, Reason: &m.Reason}
	st.rating, st.pending, st.clock.Active = m.Rating, nil, nil
	st.b.Clear()
	var ev []board.Event
	if !st.ended {
		st.ended, ev = true, []board.Event{board.EventEnd}
	}
	if !st.syncing && !st.sent && !st.agrees(m.Seq, st.g.FEN(), m.Digest) {
		x.resync(st)
	}
	x.show(ev)
}

// resync fetches the server's position as ws.md 5.4 says: the steps after
// the confirmed ones first, and the whole game if that still disagrees.
func (x *Online) resync(st *game) {
	if st.syncing {
		return
	}
	st.syncing = true
	if st.replay(st.moves) != nil { // takes an unconfirmed move back
		x.getGame(st)
		return
	}
	st.update()
	x.publish()
	from := st.seq()
	req := &protocol.Sync{Head: protocol.Head{Type: protocol.TypeSync}, FromSeq: from}
	x.d.Request(req, func(data []byte, err error) {
		if x.cur != st {
			return
		}
		m, ok := decode[protocol.Steps](data)
		if err != nil || !ok {
			x.synced(st)
			return
		}
		moves := slices.Clone(st.moves)
		for _, s := range m.Steps {
			mv, err := rules.ParseMove(s.Move)
			if err != nil {
				x.getGame(st)
				return
			}
			moves = append(moves, mv)
		}
		if m.FromSeq != from || st.replay(moves) != nil {
			x.getGame(st)
			return
		}
		st.moves, st.clock = moves, m.Clock
		ev := st.update()
		if !st.agrees(m.Seq, m.Fen, m.Digest) {
			x.getGame(st)
			return
		}
		st.syncing = false
		x.show(ev)
	})
}

func (x *Online) getGame(st *game) {
	x.d.Request(&protocol.Head{Type: protocol.TypeGetGame}, func(data []byte, err error) {
		if x.cur != st {
			return
		}
		if err != nil {
			x.synced(st)
			return
		}
		x.Handle(data) // adopt replaces st
		if x.cur == st {
			x.synced(st)
		}
	})
}

// synced ends a sync that could not fetch the position: the game stays as
// it is until the next message or reconnect brings the server's.
func (x *Online) synced(st *game) {
	st.syncing = false
	if st.replay(st.moves) == nil {
		st.update()
	}
	x.publish()
}

func player(p protocol.Player) Player {
	out := Player{ID: p.ID, Name: p.Name, Avatar: str(p.Avatar), Guest: p.Guest}
	if p.Level != nil {
		out.Level = *p.Level
	}
	return out
}

func val(p *int) int {
	if p == nil {
		return 0
	}
	return *p
}

func (x *Online) publish() {
	st := x.cur
	if st == nil {
		x.d.Publish(Snapshot{})
		return
	}
	in := st.info
	s := Snapshot{
		Active:    true,
		GameID:    in.GameID,
		Mode:      in.Mode,
		RoomCode:  str(in.RoomCode),
		You:       side(in.You),
		Players:   [2]Player{player(in.Players.Red), player(in.Players.Black)},
		Control:   in.Control,
		StartFEN:  st.start,
		Moves:     st.g.Moves(),
		Board:     st.b.Snapshot(),
		Sending:   st.sent,
		Online:    st.online,
		ForfeitAt: st.forfeit,
		AsksLeft:  [2]protocol.AsksLeft{st.left.Red, st.left.Black},
		Clock: Clock{
			Ms:      [2]int64{st.clock.RedMs, st.clock.BlackMs},
			Byoyomi: [2]bool{st.clock.RedByoyomi, st.clock.BlackByoyomi},
		},
	}
	// The server decides who may move: not after it ended the game, and not
	// while a move or a sync waits for it.
	s.Board.CanMove = s.Board.CanMove && !st.status.Over && !st.sent && !st.syncing
	if a := st.clock.Active; a != nil {
		s.Clock.Running, s.Clock.Active, s.Clock.Deadline = true, side(*a), x.d.Local(st.clock.DeadlineAt)
	}
	if p := st.pending; p != nil {
		s.Asking, s.Pending = true, Ask{Kind: p.Kind, From: side(p.From), ExpiresAt: x.d.Local(p.ExpiresAt)}
	}
	if st.status.Over {
		s.Over = true
		s.Result = Result{Drawn: st.status.Winner == nil, Winner: side(str(st.status.Winner)), Reason: str(st.status.Reason)}
		if r := st.rating; r != nil {
			s.Result.Rated = true
			s.Result.Rating = Rating{
				Placed: r.Placed, PlacedBefore: r.LevelBefore != nil,
				Done: r.Placement.Done, Total: r.Placement.Total,
				ScoreBefore: val(r.ScoreBefore), ScoreAfter: val(r.ScoreAfter),
				LevelBefore: val(r.LevelBefore), LevelAfter: val(r.LevelAfter),
			}
		}
	}
	x.d.Publish(s)
}
