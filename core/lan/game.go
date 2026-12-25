package lan

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-core/clock"
	"github.com/nova-digital-tech/xiaoju-core/rules"
	"github.com/nova-digital-tech/xiaoju-core/rules/jieqi"
)

// The game of a Wi-Fi room. The rules and the clock are the shared ones; what the
// server's game module adds to them, requests among it, is written again here,
// for one game and without stores.

const (
	kindXiangqi = "xiangqi"
	kindJieqi   = "jieqi"

	askDraw     = "draw"
	askTakeback = "takeback"

	asksPerGame = 3 // of each kind and side (ws.md 6.1)
	askTimeout  = 15 * time.Second
)

// board is the rule package's game: *rules.Game or *jieqi.Game.
type board interface {
	Play(rules.Move) error
	Plies() int
	SideToMove() rules.Color
	InCheck() bool
	PieceAt(rules.Square) rules.Piece
	Status() rules.Status
	FlagFall(rules.Color) error
}

type game struct {
	id, kind string
	host     rules.Color // the host's side
	players  protocol.BySide[protocol.Player]
	control  protocol.Control
	startFEN string // of jieqi: masked
	rules    board
	deal     *protocol.Deal // of jieqi, in full: this device's secret until the end
	clock    clock.Clock
	steps    []protocol.Step
	left     protocol.BySide[protocol.AsksLeft]
	ask      *protocol.PendingAsk
	over     *rules.Status // an end the rule package does not judge
	// voidAt is when the game becomes void; 0 while both are connected. Both clocks
	// stand meanwhile and nothing can be played.
	voidAt int64
}

func newGame(s protocol.RoomSettings, hostRed bool, now int64) (*game, error) {
	g := &game{id: "w_" + rand.Text()[:16], kind: s.Game, host: rules.Black, steps: []protocol.Step{},
		control: protocol.Control{BaseMs: s.BaseMs, MoveLimitMs: s.MoveLimitMs}}
	if hostRed {
		g.host = rules.Red
	}
	switch {
	case !slices.Contains([]string{"red", "black", "random"}, s.HostSide):
		return nil, fmt.Errorf("lan: side %q", s.HostSide)
	case s.Game == kindXiangqi:
		var removed []rules.Square
		for _, text := range s.Handicap {
			sq, err := rules.ParseSquare(text)
			if err != nil {
				return nil, err
			}
			removed = append(removed, sq)
		}
		p, err := rules.HandicapStartFor(g.host, removed...)
		if err != nil {
			return nil, err
		}
		b, err := rules.NewGame(p.FEN(), rules.Options{PerpetualCheck: true})
		if err != nil {
			return nil, err
		}
		g.rules, g.startFEN = b, b.FEN()
	case s.Game == kindJieqi && len(s.Handicap) == 0:
		start, err := jieqi.RandomStart(rand.Reader)
		if err != nil {
			return nil, err
		}
		salt, err := jieqi.RandomSalt(rand.Reader)
		if err != nil {
			return nil, err
		}
		b, err := jieqi.NewGame(start)
		if err != nil {
			return nil, err
		}
		g.rules, g.startFEN = b, b.View(jieqi.Spectator).FEN()
		g.deal = &protocol.Deal{Commitment: jieqi.Commitment(start, salt), Start: &start, Salt: &salt}
	default:
		return nil, fmt.Errorf("lan: game %q", s.Game)
	}
	c, err := clock.New(clock.Control{Main: s.BaseMs, MoveLimit: s.MoveLimitMs})
	if err != nil {
		return nil, err
	}
	g.clock = c.Start(rules.Red, now)
	all := protocol.AsksLeft{Draw: asksPerGame, Takeback: asksPerGame}
	g.left = protocol.BySide[protocol.AsksLeft]{Red: all, Black: all}
	return g, nil
}

func (r *Room) side(s *seat) rules.Color {
	if s == r.host {
		return r.game.host
	}
	return r.game.host.Opponent()
}

func (g *game) status() rules.Status {
	if g.over != nil {
		return *g.over
	}
	return g.rules.Status()
}

func (g *game) statusMsg() protocol.Status {
	st := g.status()
	out := protocol.Status{Over: st.Over}
	if st.Over {
		out.Reason = ptr(string(st.Reason))
		if !st.Drawn {
			out.Winner = ptr(st.Winner.String())
		}
	}
	return out
}

// fen is the position both players see: of jieqi the masked one.
func (g *game) fen() string {
	if j, ok := g.rules.(*jieqi.Game); ok {
		return j.View(jieqi.Spectator).FEN()
	}
	return g.rules.(*rules.Game).FEN()
}

func (g *game) digest() string {
	return protocol.Digest(g.id, g.rules.Plies(), g.fen(), g.statusMsg())
}

func (g *game) clockMsg(now int64) protocol.Clock {
	v := g.clock.View(now)
	c := protocol.Clock{RedMs: v.Ms[rules.Red], BlackMs: v.Ms[rules.Black],
		RedByoyomi: v.InByoyomi[rules.Red], BlackByoyomi: v.InByoyomi[rules.Black]}
	if v.Running {
		c.Active = ptr(v.Turn.String())
	}
	if v.HasDeadline { // not while the clocks stand
		c.DeadlineAt = &v.Deadline
	}
	if v.Flagged {
		c.Flagged = ptr(v.Loser.String())
	}
	return c
}

// stepsFor returns the steps from index from as side sees them: a dark piece side
// lost is X or x, never what it was (ws.md 5.1).
func (g *game) stepsFor(side rules.Color, from int) []protocol.Step {
	steps := append([]protocol.Step{}, g.steps[from:]...)
	j, ok := g.rules.(*jieqi.Game)
	if !ok {
		return steps
	}
	caps := j.Captured(jieqi.Viewer(side))
	k := 0
	for i := range g.steps {
		if g.steps[i].Captured == nil {
			continue
		}
		c := caps[k]
		k++
		if i < from || c.Piece.Kind != rules.NoKind {
			continue
		}
		letter := "X"
		if c.Piece.Color == rules.Black {
			letter = "x"
		}
		steps[i-from].Captured = &letter
	}
	return steps
}

func (g *game) view(you rules.Color, now int64) protocol.Game {
	v := protocol.Game{GameID: g.id, Game: g.kind, Mode: "friend", RoomCode: ptr(RoomCode), You: you.String(),
		Players: g.players, Online: protocol.BySide[bool]{Red: true, Black: true}, Control: g.control,
		StartFen: g.startFEN, Seq: g.rules.Plies(), Fen: g.fen(), Steps: g.stepsFor(you, 0), Clock: g.clockMsg(now),
		Requests: protocol.Requests{Left: g.left, Pending: g.ask}, Status: g.statusMsg(), Digest: g.digest(), Deal: g.dealMsg()}
	if g.voidAt != 0 {
		*of(&v.Online, g.host.Opponent()) = false
	}
	return v
}

// dealMsg is the deal as the players may know it: only its commitment during the game.
func (g *game) dealMsg() *protocol.Deal {
	if g.deal == nil || g.status().Over {
		return g.deal
	}
	return &protocol.Deal{Commitment: g.deal.Commitment}
}

func (g *game) endMsg(h protocol.Head) *protocol.GameEnd {
	st := g.statusMsg()
	return &protocol.GameEnd{Head: h, GameID: g.id, Winner: st.Winner, Reason: *st.Reason,
		Seq: g.rules.Plies(), Digest: g.digest(), Deal: g.dealMsg()}
}

// next is when something comes due.
func (g *game) next(now int64) int64 {
	if g.voidAt != 0 {
		return g.voidAt
	}
	at := g.clock.View(now).Deadline
	if g.ask != nil {
		at = min(at, g.ask.ExpiresAt)
	}
	return at
}

func (g *game) resume(now int64) { g.clock, g.voidAt = g.clock.Resume(now), 0 }

// pause follows the loss of the guest's connection.
// shortcut: found by silence, the loss is up to 12 s old, and that time is on the clock of the side to move; give it back if players mind.
func (r *Room) pause() {
	g, now := r.game, r.now()
	g.clock, g.voidAt = g.clock.Pause(now), now+AwayLimit.Milliseconds() // a loss on time is applied already (event)
	if g.ask != nil {
		r.closeAsk(nil, "expired")
	}
	r.sendGame(r.host, "")
	r.host.send(&protocol.Presence{Head: protocol.Head{Type: protocol.TypePresence},
		Side: g.host.Opponent().String(), ForfeitAt: &g.voidAt})
}

func (r *Room) sendGame(s *seat, re string) {
	s.send(&protocol.GameMsg{Head: protocol.Head{Type: protocol.TypeGame, Re: re}, Game: r.game.view(r.side(s), r.now())})
}

// gameDue applies what has come due in the game in progress.
func (r *Room) gameDue(now int64) {
	g := r.game
	if g.voidAt != 0 {
		if now >= g.voidAt {
			r.void(nil)
		}
		return
	}
	if g.clock = g.clock.Expire(now); g.clock.Flagged {
		_ = g.rules.FlagFall(g.clock.Loser)
		r.end(nil)
		return
	}
	if g.ask != nil && now >= g.ask.ExpiresAt {
		r.closeAsk(nil, "expired")
	}
}

func (r *Room) void(q *request) {
	r.game.over = &rules.Status{Over: true, Drawn: true, Reason: protocol.ReasonVoid}
	r.end(q)
}

// end tells both players that the game is over, and then that the room waits again.
func (r *Room) end(q *request) {
	g := r.game
	g.clock = g.clock.Stop(r.now())
	if g.ask != nil {
		r.closeAsk(nil, "ended")
	}
	r.tell(q, protocol.TypeGameEnd, func(s *seat, h protocol.Head) any {
		s.missed = true
		return g.endMsg(h)
	})
	if s := r.guest; s.p == nil {
		s.awayUntil = r.now() + AwayLimit.Milliseconds()
	} else if st := g.status(); st.Reason == "quit" && st.Winner == g.host {
		r.removeGuest() // who quits leaves the room too (ws.md 5.5)
	}
	r.changed(nil)
}

// gameRequest carries out a request about the game.
func (r *Room) gameRequest(q *request, typ string, data []byte) {
	g := r.game
	if g == nil {
		q.fail(protocol.CodeNotInGame)
		return
	}
	// These two also answer for the game just ended, whose last moves a player may lack.
	switch typ {
	case protocol.TypeGetGame:
		r.sendGame(q.s, q.id)
		return
	case protocol.TypeSync:
		var m protocol.Sync
		if json.Unmarshal(data, &m) != nil || m.FromSeq < 0 || m.FromSeq > len(g.steps) {
			q.fail(protocol.CodeBadMessage)
			return
		}
		q.s.send(&protocol.Steps{Head: protocol.Head{Type: protocol.TypeSteps, Re: q.id}, FromSeq: m.FromSeq, Seq: g.rules.Plies(),
			Steps: g.stepsFor(r.side(q.s), m.FromSeq), Fen: g.fen(), Clock: g.clockMsg(r.now()), Digest: g.digest()})
		return
	}
	if !r.playing() {
		q.fail(protocol.CodeGameOver)
		return
	}
	side := r.side(q.s)
	if typ == protocol.TypeResign || typ == protocol.TypeQuit {
		if g.voidAt != 0 { // the other player is gone: nobody loses
			r.void(q)
			return
		}
		g.over = &rules.Status{Over: true, Winner: side.Opponent(), Reason: rules.Reason(typ)}
		r.end(q)
		return
	}
	if g.voidAt != 0 {
		q.fail(protocol.CodeUnavailable)
		return
	}
	switch typ {
	case protocol.TypeMove:
		var m protocol.MoveRequest
		if json.Unmarshal(data, &m) != nil {
			q.fail(protocol.CodeBadMessage)
			return
		}
		r.move(q, side, m)
	case protocol.TypeAsk:
		var m protocol.Ask
		if json.Unmarshal(data, &m) != nil || m.Kind != askDraw && m.Kind != askTakeback {
			q.fail(protocol.CodeBadMessage)
			return
		}
		r.askFor(q, side, m.Kind)
	case protocol.TypeWithdrawAsk:
		if g.ask == nil || g.ask.From != side.String() {
			q.fail(protocol.CodeNoPendingAsk)
			return
		}
		r.closeAsk(q, "withdrawn")
	case protocol.TypeAnswer:
		var m protocol.Answer
		if json.Unmarshal(data, &m) != nil {
			q.fail(protocol.CodeBadMessage)
			return
		}
		if g.ask == nil || g.ask.From == side.String() {
			q.fail(protocol.CodeNoPendingAsk)
			return
		}
		r.answer(q, side, m.Accept)
	default:
		q.fail(protocol.CodeBadMessage)
	}
}

func (r *Room) move(q *request, side rules.Color, req protocol.MoveRequest) {
	g, now := r.game, r.now()
	switch {
	case g.rules.SideToMove() != side:
		q.fail(protocol.CodeNotYourTurn)
		return
	case req.Seq != g.rules.Plies():
		q.fail(protocol.CodeStaleSeq)
		return
	}
	mv, err := rules.ParseMove(req.Move)
	if err != nil {
		q.fail(protocol.CodeIllegalMove)
		return
	}
	captured := g.rules.PieceAt(mv.To) // in full: who takes a dark piece is told what it was
	if err := g.rules.Play(mv); err != nil {
		var refusal rules.Refusal
		if errors.As(err, &refusal) {
			q.fail(string(refusal))
		} else {
			q.fail(protocol.CodeIllegalMove)
		}
		return
	}
	over := g.rules.Status().Over
	if over {
		g.clock = g.clock.Stop(now)
	} else {
		g.clock = g.clock.Press(now)
	}
	step := protocol.Step{Ply: g.rules.Plies(), Move: mv.String(), Side: side.String(), Check: g.rules.InCheck(), Clock: g.clockMsg(now)}
	if captured.Kind != rules.NoKind {
		step.Captured = ptr(captured.String())
	}
	if j, ok := g.rules.(*jieqi.Game); ok {
		if p, ok := j.LastReveal(); ok {
			step.Revealed = ptr(p.String())
		}
	}
	g.steps = append(g.steps, step)
	if g.ask != nil {
		r.closeAsk(nil, "moved")
	}
	r.tell(q, protocol.TypeMove, func(s *seat, h protocol.Head) any {
		return &protocol.Move{Head: h, Seq: step.Ply, Step: g.stepsFor(r.side(s), len(g.steps)-1)[0],
			Fen: g.fen(), Clock: step.Clock, Digest: g.digest()}
	})
	if over {
		r.end(nil)
	}
}

func (r *Room) askFor(q *request, side rules.Color, kind string) {
	g := r.game
	n := &of(&g.left, side).Draw
	if kind == askTakeback {
		n = &of(&g.left, side).Takeback
	}
	switch {
	case kind == askTakeback && g.kind == kindJieqi:
		q.fail(protocol.CodeTakebackDisabled)
	case g.ask != nil:
		q.fail(protocol.CodeAskPending)
	case *n == 0:
		q.fail(protocol.CodeNoAsksLeft)
	case kind == askTakeback && g.lastStepOf(side) < 0:
		q.fail(protocol.CodeNothingToTakeBack)
	default:
		*n--
		g.ask = &protocol.PendingAsk{Kind: kind, From: side.String(), ExpiresAt: r.now() + askTimeout.Milliseconds()}
		r.tell(q, protocol.TypeAsked, func(_ *seat, h protocol.Head) any {
			return &protocol.Asked{Head: h, Kind: kind, From: g.ask.From, ExpiresAt: g.ask.ExpiresAt, Left: g.left}
		})
	}
}

func (r *Room) answer(q *request, side rules.Color, accept bool) {
	g, now := r.game, r.now()
	if !accept {
		r.closeAsk(q, "declined")
		return
	}
	kind := g.ask.Kind
	r.closeAsk(q, "accepted")
	if kind == askDraw {
		g.over = &rules.Status{Over: true, Drawn: true, Reason: "draw-agreed"}
		r.end(nil)
		return
	}
	// The asker's last move goes, with the answer to it if any. Time used is not
	// given back (ws.md 6.3).
	asker := side.Opponent()
	removed := len(g.steps) - g.lastStepOf(asker)
	for range removed {
		_ = g.rules.(*rules.Game).Undo() // jieqi has no takeback (askFor)
	}
	g.steps = g.steps[:len(g.steps)-removed]
	g.clock = g.clock.Stop(now).Start(asker, now)
	r.tell(nil, protocol.TypeTakeback, func(_ *seat, h protocol.Head) any {
		return &protocol.Takeback{Head: h, Seq: g.rules.Plies(), Removed: removed, Fen: g.fen(), Clock: g.clockMsg(now), Digest: g.digest()}
	})
}

func (r *Room) closeAsk(q *request, outcome string) {
	a := r.game.ask
	r.game.ask = nil
	r.tell(q, protocol.TypeAskClosed, func(_ *seat, h protocol.Head) any {
		return &protocol.AskClosed{Head: h, Kind: a.Kind, From: a.From, Outcome: outcome}
	})
}

// lastStepOf is the index of side's last move, or -1.
func (g *game) lastStepOf(side rules.Color) int {
	for i := len(g.steps) - 1; i >= 0; i-- {
		if g.steps[i].Side == side.String() {
			return i
		}
	}
	return -1
}

func of[T any](b *protocol.BySide[T], c rules.Color) *T {
	if c == rules.Red {
		return &b.Red
	}
	return &b.Black
}

func ptr[T any](v T) *T { return &v }
