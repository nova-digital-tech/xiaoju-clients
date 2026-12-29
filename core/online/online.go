// Package online plays online xiangqi and jieqi games (client doc §6,
// 联机对局; spec/ws.md §5, §6, §8). The server decides: the module shows the
// user's move at once, judged by the rule package, while it is sent, and
// takes the server's position back whenever the two disagree (ws.md 5.4).
//
// A jieqi game runs on the rule package's visible game, which holds the
// masked position only. A move there is judged at once but shown when the
// server's reply brings what it turned over and took; when the game ends,
// the deal the server publishes is checked against the game (api.md 2.2).
//
// An Online is not safe for concurrent use: every method and callback runs
// on the core's queue.
package online

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/core/conn"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-core/rules"
	"github.com/nova-digital-tech/xiaoju-core/rules/jieqi"
)

// Kinds of game (ws.md 5.1), in Snapshot.Game.
const (
	GameXiangqi = "xiangqi"
	GameJieqi   = "jieqi"
)

// Check is the result of a jieqi game's end-of-game check.
type Check int

const (
	CheckNone   Check = iota // not jieqi, or the game is not Final yet
	CheckPassed              // the published deal gives the commitment and every piece shown
	CheckFailed
)

// ReasonQuit is the end of a game one side quit (spec/codes.md §2).
const ReasonQuit = "quit"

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
	Toast   func(code string) // a status code to show (spec/codes.md)
	// Opened is called for a game the UI is not showing yet: a game that
	// started, or an unfinished one found after connecting.
	Opened func(gameID string)
	// Gone is called when the game being played no longer exists on the
	// server after a reconnect.
	Gone func()
	// Quit is called once the server ended the game by the user's own quit
	// and the whole game was published: the game is closed, its result is not
	// shown. last is that Final snapshot.
	Quit func(last Snapshot)
}

// Player is a player's public information. Level is 0 for an
// unplaced player.
type Player struct {
	ID, Name, Avatar string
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
	Reason string      // spec/codes.md §2
	Rated  bool        // Rating is set: a rated game's game-end arrived
	Rating Rating
}

// Snapshot is the online game the UI draws. Arrays of two are indexed by
// rules.Color.
type Snapshot struct {
	Active   bool // a game is open; the zero Snapshot means none
	GameID   string
	Game     string // GameXiangqi or GameJieqi; jieqi has no takeback and no sandbox
	Mode     string // rated, free or friend
	RoomCode string // of a friend game
	You      rules.Color
	Players  [2]Player
	Control  protocol.Control
	StartFEN string       // of a jieqi game: masked
	Moves    []rules.Move // from StartFEN, the move being sent included
	Board    board.Snapshot
	Clock    Clock
	// Sending is true while the user's move waits for the server's reply.
	Sending bool
	// Reconnecting: the connection is lost. The board and the clock stay
	// as they were and nothing can be played until the server's game has
	// come again after the reconnect.
	Reconnecting bool
	// Online tells who is connected; ForfeitAt is when a disconnected side
	// loses (the device's time), 0 while connected.
	Online    [2]bool
	ForfeitAt [2]int64
	AsksLeft  [2]protocol.AsksLeft
	Asking    bool // Pending is set
	Pending   Ask
	// Quitting: the user quit the game and it is being ended. It goes back
	// to false when the quit fails or the game ended some other way; a page
	// shows no result meanwhile.
	Quitting bool
	Over     bool // Result is set
	// Final: Moves are the whole game as the server ended it. Only then is
	// the game recorded and a jieqi game checked; until then, or if the
	// rest of the game cannot be fetched, Over is true without it.
	Final  bool
	Result Result
	Check  Check // of a finished jieqi game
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
	start string        // the position p started from
	// p is the game of the rule package: g for xiangqi, v for jieqi, the
	// other nil.
	p interface {
		FEN() string
		Status() rules.Status
		Moves() []rules.Move
	}
	g *rules.Game
	v *jieqi.VisibleGame
	b *board.Board
	// base is the number of moves before start: 0 unless the rule package
	// could not follow the server's moves and p starts from its position.
	base  int
	moves []rules.Move // of xiangqi: confirmed by the server, from start
	// sent: a move waits for the server's reply. In xiangqi g holds it
	// already, one more move than moves; v holds confirmed moves only.
	sent    bool
	syncing bool // a sync or get-game is under way; moves wait for its reply
	offline bool // the connection is lost; the game of the reconnect replaces this one
	quit    bool // the user quit and waits for the server (Snapshot.Quitting)
	// end is the server's end of the game: its seq, digest and deal. final
	// says the confirmed moves reached it (settle).
	end   *protocol.GameEnd
	final bool

	clock   protocol.Clock
	online  [2]bool
	forfeit [2]int64
	left    protocol.BySide[protocol.AsksLeft]
	pending *protocol.PendingAsk
	status  protocol.Status // the server's; the rule package's may be ahead
	rating  *protocol.Rating

	commit string // of jieqi: the deal's commitment as first received
	check  Check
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
	st := &game{info: pg, start: pg.StartFen, clock: pg.Clock,
		online: [2]bool{pg.Online.Red, pg.Online.Black},
		left:   pg.Requests.Left, pending: pg.Requests.Pending, status: pg.Status}
	if pg.Status.Over {
		st.end = &protocol.GameEnd{Seq: pg.Seq, Digest: pg.Digest, Deal: pg.Deal}
	}
	st.info.Steps = nil
	you := side(pg.You)
	switch pg.Game {
	case GameXiangqi:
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
		st.g, st.p = g, g
		st.b = board.NewXiangqi(st.start, g, you == rules.Red, you == rules.Black)
	case GameJieqi:
		v, err := jieqi.NewVisibleGame(st.start, jieqi.Viewer(you))
		if err == nil {
			st.v = v
			err = st.apply(pg.Steps)
		}
		if err != nil || v.FEN() != pg.Fen {
			// As above. The end-of-game check then fails: the game from
			// the deal on is not known here.
			st.start, st.base = pg.Fen, pg.Seq
			if v, err = jieqi.NewVisibleGame(st.start, jieqi.Viewer(you)); err != nil {
				return
			}
		}
		st.v, st.p = v, v
		st.b = board.NewJieqi(v, you == rules.Red, you == rules.Black)
		if pg.Deal != nil {
			st.commit = pg.Deal.Commitment
		}
	default:
		return
	}
	old := x.cur
	same := old != nil && old.info.GameID == pg.GameID
	flip := you == rules.Black // the user's side at the bottom
	if same {
		flip = old.b.Snapshot().Flipped
		st.rating = old.rating
		// The commitment counts as published at the start, and a check
		// already made is not made again.
		st.commit, st.check = old.commit, old.check
		st.quit = old.quit
		if st.end == nil {
			st.end = old.end
		}
	}
	if flip {
		st.b.Flip()
	}
	x.cur = st
	x.settle(st)
	x.publish()
	if !same {
		x.d.Opened(pg.GameID)
	}
}

// seq is the number of moves the server confirmed.
func (st *game) seq() int {
	if st.v != nil {
		return st.base + st.v.Plies()
	}
	return st.base + len(st.moves)
}

// apply plays the server's next steps on the visible game of jieqi, each
// with the piece it turned over and the piece it took as the server gave
// them to this side.
func (st *game) apply(steps []protocol.Step) error {
	for _, s := range steps {
		m, err := rules.ParseMove(s.Move)
		if err != nil {
			return err
		}
		var revealed rules.Kind
		if s.Revealed != nil {
			pc, err := piece(*s.Revealed)
			if err != nil {
				return err
			}
			revealed = pc.Kind
		}
		var taken jieqi.Capture
		if c := s.Captured; c != nil {
			switch *c {
			case "X": // a dark piece the other side took, never told what it was
				taken = jieqi.Capture{Piece: rules.Piece{Color: rules.Red}, Dark: true}
			case "x":
				taken = jieqi.Capture{Piece: rules.Piece{Color: rules.Black}, Dark: true}
			default:
				if taken.Piece, err = piece(*c); err != nil {
					return err
				}
				taken.Dark = st.v.IsDark(m.To)
			}
		}
		if err := st.v.Play(m, revealed, taken); err != nil {
			return err
		}
	}
	return nil
}

func piece(letter string) (rules.Piece, error) {
	if len(letter) != 1 {
		return rules.Piece{}, fmt.Errorf("online: piece %q", letter)
	}
	return rules.ParsePiece(letter[0])
}

// follow plays the server's next steps on the confirmed position.
func (st *game) follow(steps []protocol.Step) error {
	if st.v != nil {
		return st.apply(steps)
	}
	moves := slices.Clone(st.moves)
	for _, s := range steps {
		m, err := rules.ParseMove(s.Move)
		if err != nil {
			return err
		}
		moves = append(moves, m)
	}
	// The user's own move is on the board already; then nothing changes.
	if err := st.replay(moves); err != nil {
		return err
	}
	st.moves = moves
	return nil
}

// settle makes an ended game final once the confirmed moves are the whole
// game the server ended: before that a record would lack moves, and the
// jieqi check would pass on the part of the game that is here.
func (x *Online) settle(st *game) {
	e := st.end
	// With base set the opening moves were never had (adopt), so the moves are not the whole game.
	if e == nil || st.final || st.syncing || st.sent || st.base != 0 || !st.agrees(e.Seq, st.p.FEN(), e.Digest) {
		return
	}
	st.final = true
	x.verify(st, e.Deal)
}

// verify is the end-of-game check of a jieqi game (api.md 2.2): the deal
// and the salt the server publishes must give the commitment of the start
// and every piece turned over and taken during the game.
// shortcut: the commitment is kept in memory, so after a restart the one of the first game message counts; store it per game if that trust is ever too much.
func (x *Online) verify(st *game, d *protocol.Deal) {
	if st.v == nil || st.check != CheckNone {
		return
	}
	st.check = CheckPassed
	if d == nil || d.Start == nil || d.Salt == nil || d.Commitment != st.commit ||
		st.v.Verify(*d.Start, *d.Salt, st.commit) != nil {
		st.check = CheckFailed
	}
}

// state is the status the check value is made of: the server's once it said
// the game is over, else the rule package's.
func (st *game) state() protocol.Status {
	rs := st.p.Status()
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
	return seq == st.seq() && fen == st.p.FEN() &&
		digest == protocol.Digest(st.info.GameID, seq, fen, st.state())
}

// replay brings g to moves, taking back and playing only what differs. The
// visible game of jieqi holds confirmed moves only: nothing to do.
func (st *game) replay(moves []rules.Move) error {
	if st.g == nil {
		return nil
	}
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

// Tap handles a tap on a square. A move it completes is played and shown at
// once and sent to the server; a refusal brings the server's position back.
func (x *Online) Tap(s rules.Square) {
	st := x.cur
	if st == nil {
		return
	}
	if st.status.Over || st.sent || st.syncing || st.offline || st.paused() {
		st.b.Clear()
		x.publish()
		return
	}
	m, ok := st.b.Tap(s)
	// A jieqi move waits for what the server says it turns over and takes.
	if !ok || st.g != nil && st.g.Play(m) != nil {
		x.publish()
		return
	}
	st.sent = true
	st.b.Update()
	x.publish()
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

// Position returns the position of the xiangqi game shown and whether its
// board is turned round, for a sandbox; ok is false for jieqi, which has no
// sandbox, or when no game is shown.
func (x *Online) Position() (fen string, flipped, ok bool) {
	if x.cur == nil || x.cur.g == nil {
		return "", false, false
	}
	return x.cur.g.FEN(), x.cur.b.Snapshot().Flipped, true
}

// Ask asks the opponent for a draw or to take a move back. Jieqi has no
// takeback (ws.md 6.1): the request is refused here.
func (x *Online) Ask(kind string) {
	if st := x.cur; st != nil && st.v != nil && !st.status.Over && kind == AskTakeback {
		x.d.Toast("takeback-disabled")
		return
	}
	x.send(&protocol.Ask{Head: protocol.Head{Type: protocol.TypeAsk}, Kind: kind})
}

// WithdrawAsk withdraws the user's request.
func (x *Online) WithdrawAsk() { x.send(&protocol.Head{Type: protocol.TypeWithdrawAsk}) }

// Answer accepts or declines the opponent's request.
func (x *Online) Answer(accept bool) {
	x.send(&protocol.Answer{Head: protocol.Head{Type: protocol.TypeAnswer}, Accept: accept})
}

// Resign resigns the game.
func (x *Online) Resign() {
	if x.cur != nil && !x.cur.quit {
		x.send(&protocol.Head{Type: protocol.TypeResign})
	}
}

// Leave leaves the game: one in progress is quit, which counts as a loss
// (ws.md 5.5) and closed once the server ended it and all of it is here
// (Deps.Quit); a finished one is closed and the zero Snapshot published.
func (x *Online) Leave() {
	st := x.cur
	if st == nil || st.quit {
		return
	}
	if st.status.Over {
		x.Close()
		return
	}
	st.quit = true
	x.publish()
	x.request(&protocol.Head{Type: protocol.TypeQuit}, func(err error) {
		if st = x.cur; st == nil || !st.quit || st.status.Over {
			return
		}
		st.quit = false // still under way, as far as is known
		x.publish()
		// A lost connection has its own dialog.
		if !errors.Is(err, conn.ErrDisconnected) {
			x.d.Toast(protocol.CodeOf(err))
		}
	})
}

// Close drops the game without telling the server, for a session that ended.
func (x *Online) Close() {
	if x.cur != nil {
		x.cur = nil
		x.publish()
	}
}

// Offline follows the loss of the connection: the game stays shown and
// takes no move until the reconnect brings the server's game.
func (x *Online) Offline() {
	if st := x.cur; st != nil && !st.offline {
		st.offline, st.quit = true, false // how it ended, the reconnect tells
		st.b.Clear()
		x.publish()
	}
}

// Void ends a game in progress without a result: in Wi-Fi play the other device,
// which judges the game, did not come back.
func (x *Online) Void() {
	st := x.cur
	if st == nil || st.status.Over {
		return
	}
	reason := protocol.ReasonVoid
	st.status = protocol.Status{Over: true, Reason: &reason}
	st.pending, st.forfeit, st.clock.Active = nil, [2]int64{}, nil
	st.offline, st.quit = false, false
	x.publish()
}

// paused: in Wi-Fi play the clocks stand while the opponent is away, and nothing can
// be played. The server's clock always has a deadline.
func (st *game) paused() bool { return st.clock.Active != nil && st.clock.DeadlineAt == nil }

// Resumed follows each handshake with its resume state (ws.md 2.1). With
// "game" the server pushes the game next; anything else means a game still
// in progress here is gone from the server.
func (x *Online) Resumed(resume string) {
	st := x.cur
	if resume == "game" || st == nil {
		return
	}
	if !st.status.Over {
		x.Close()
		x.d.Gone()
		return
	}
	st.offline = false // a finished game stays shown
	x.publish()
}

// send makes a request of the game in progress; a refusal becomes a toast,
// but for one that came too late because the game had ended.
func (x *Online) send(m conn.Request) {
	x.request(m, func(err error) {
		if !x.cur.status.Over {
			x.toast(err)
		}
	})
}

// request makes a request of the game in progress; failed gets its error.
func (x *Online) request(m conn.Request, failed func(error)) {
	st := x.cur
	if st == nil || st.status.Over {
		return
	}
	id := st.info.GameID
	x.d.Request(m, func(data []byte, err error) {
		// The same game may have been fetched again meanwhile (adopt).
		if x.cur == nil || x.cur.info.GameID != id {
			return
		}
		if err != nil {
			failed(err)
			return
		}
		x.Handle(data)
	})
}

// toast shows the status code of a refusal.
// shortcut: a request lost to the network shows nothing, since spec/codes.md has no code for it; add a Toast once one exists.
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
	if m.Seq != st.seq()+1 || st.follow([]protocol.Step{m.Step}) != nil {
		x.resync(st)
		return
	}
	st.clock = m.Clock
	st.b.Update()
	if !st.agrees(m.Seq, m.Fen, m.Digest) {
		x.resync(st)
	}
	x.settle(st)
	x.publish()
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
	st.b.Update()
	if !st.agrees(m.Seq, m.Fen, m.Digest) {
		x.resync(st)
	}
	x.publish()
}

func (x *Online) onEnd(st *game, m protocol.GameEnd) {
	st.status, st.end = protocol.Status{Over: true, Winner: m.Winner, Reason: &m.Reason}, &m
	st.rating, st.pending, st.clock.Active = m.Rating, nil, nil
	st.b.Clear()
	// A move still being sent is settled by its reply or its refusal.
	if !st.syncing && !st.sent && !st.agrees(m.Seq, st.p.FEN(), m.Digest) {
		x.resync(st)
	}
	x.settle(st)
	x.publish()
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
	st.b.Update()
	x.publish()
	from := st.seq()
	req := &protocol.Sync{Head: protocol.Head{Type: protocol.TypeSync}, FromSeq: from}
	x.d.Request(req, func(data []byte, err error) {
		if x.cur != st {
			return
		}
		// The server has fewer steps than fromSeq, as after a takeback missed here.
		if err != nil && protocol.CodeOf(err) == "bad-message" {
			x.getGame(st)
			return
		}
		m, ok := decode[protocol.Steps](data)
		if err != nil || !ok {
			x.synced(st)
			return
		}
		if m.FromSeq != from || st.follow(m.Steps) != nil {
			x.getGame(st)
			return
		}
		st.clock = m.Clock
		st.b.Update()
		if !st.agrees(m.Seq, m.Fen, m.Digest) {
			x.getGame(st)
			return
		}
		st.syncing = false
		x.settle(st)
		x.publish()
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
		st.b.Update()
	}
	x.settle(st)
	x.publish()
}

func player(p protocol.Player) Player {
	out := Player{ID: p.ID, Name: p.Name, Avatar: str(p.Avatar)}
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

// quitDone settles a quit once the game is over: whether the user's own quit
// ended it, and all of it is here or may still come. Any other end, or a rest
// that cannot be fetched, shows as a normal result.
func (st *game) quitDone(you rules.Color) {
	own := st.status.Winner != nil && side(*st.status.Winner) != you && str(st.status.Reason) == ReasonQuit ||
		str(st.status.Reason) == protocol.ReasonVoid // Wi-Fi play: quit while the opponent was away
	if !own || !st.final && !st.syncing && !st.sent {
		st.quit = false
	}
}

func (x *Online) publish() {
	st := x.cur
	if st == nil {
		x.d.Publish(Snapshot{})
		return
	}
	if st.quit && st.status.Over {
		st.quitDone(side(st.info.You))
	}
	in := st.info
	s := Snapshot{
		Active:       true,
		GameID:       in.GameID,
		Game:         in.Game,
		Mode:         in.Mode,
		RoomCode:     str(in.RoomCode),
		You:          side(in.You),
		Players:      [2]Player{player(in.Players.Red), player(in.Players.Black)},
		Control:      in.Control,
		StartFEN:     st.start,
		Moves:        st.p.Moves(),
		Board:        st.b.Snapshot(),
		Sending:      st.sent,
		Reconnecting: st.offline,
		Quitting:     st.quit,
		Online:       st.online,
		ForfeitAt:    st.forfeit,
		AsksLeft:     [2]protocol.AsksLeft{st.left.Red, st.left.Black},
		Clock: Clock{
			Ms:      [2]int64{st.clock.RedMs, st.clock.BlackMs},
			Byoyomi: [2]bool{st.clock.RedByoyomi, st.clock.BlackByoyomi},
		},
	}
	// The server decides who may move: not after it ended the game, and not
	// while a move or a sync waits for it.
	s.Board.CanMove = s.Board.CanMove && !st.status.Over && !st.sent && !st.syncing && !st.offline && !st.paused()
	s.Board.Sending = st.sent && !st.status.Over && !st.offline
	if a, at := st.clock.Active, st.clock.DeadlineAt; a != nil && at != nil {
		s.Clock.Running, s.Clock.Active, s.Clock.Deadline = true, side(*a), x.d.Local(*at)
	}
	if p := st.pending; p != nil {
		s.Asking, s.Pending = true, Ask{Kind: p.Kind, From: side(p.From), ExpiresAt: x.d.Local(p.ExpiresAt)}
	}
	if st.status.Over {
		s.Over, s.Final, s.Check = true, st.final, st.check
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
	if s.Quitting && s.Final {
		x.Close()
		x.d.Quit(s)
	}
}
