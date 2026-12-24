package local

import (
	"bytes"
	"encoding/json"
	"errors"
	"slices"

	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-core/rules"
)

// StudySnapshot is the data of a study (模拟棋局, product doc §8) for the UI.
type StudySnapshot struct {
	Active  bool           // a study is open; the zero StudySnapshot means none
	Playing bool           // the game is played; else the position is set up
	Editor  EditorSnapshot // the position set up; while playing, the game's start
	// Board is the position to draw in either state. While it is set up it
	// takes no move.
	Board board.Snapshot
	Ply   int // moves played up to the position shown, 0 at the start
	Total int // moves of the main line
	First rules.Color
	// Moves is the main line as written. The snapshots share it.
	Moves MoveNames
	// Replacing is how many moves of the main line the move just tapped would
	// replace; it waits for Branch. 0 for none.
	Replacing int
	Unsaved   bool // the main line has moves no saved game holds
	Restored  bool // the study came from the draft and was not changed since
	// Kept: the draft holds the study as it is now, which goes on from there
	// once left. The core sets it.
	Kept bool
	// DraftFailed: the study as it is now is not in the draft. The core sets it.
	DraftFailed bool
}

// Clone returns a copy that shares nothing with s but Moves and
// Editor.Error, which never change.
func (s StudySnapshot) Clone() StudySnapshot {
	s.Board = s.Board.Clone()
	return s
}

// StudyThen is what a study does once the server has kept it.
type StudyThen int

const (
	StudyStay StudyThen = iota
	StudyEnd
	StudyRestart
)

// Study is a position set up freely and, once it starts, a game on it in which
// the user moves both sides. The editor is not touched while the game is
// played: it holds the start the game goes back to.
type Study struct {
	edit     *Editor
	playing  bool
	restored bool

	// The game, while playing. g is at the position shown; line is the main
	// line, all of which stays while an earlier position is shown.
	start  string
	line   []rules.Move
	names  MoveNames
	g      *rules.Game
	b      *board.Board
	branch *rules.Move // a move other than the line's, waiting for Branch
	saved  bool        // a saved game holds the whole line
	rev    int         // goes up whenever the line changes
}

// NewStudy returns a study with only the two kings on the board.
func NewStudy() *Study { return &Study{edit: NewEditor()} }

// Study opens a study on the position shown, turned as the replay is.
func (r *Replay) Study() (*Study, error) {
	e, err := EditorFrom(r.g.FEN())
	if err != nil {
		return nil, err
	}
	e.flipped = r.b.Snapshot().Flipped
	return &Study{edit: e}, nil
}

// Edit changes the position set up; it does nothing while playing.
func (s *Study) Edit(f func(*Editor)) {
	if !s.playing {
		f(s.edit)
		s.restored = false
	}
}

// Flip turns the board round, in either state.
func (s *Study) Flip() {
	s.edit.Flip()
	if s.playing {
		s.b.Flip()
	}
}

// Start begins the game on the position set up. It reports false when none can
// start from it.
func (s *Study) Start() bool {
	if s.playing || s.edit.problem() != nil {
		return false
	}
	s.edit.refused = nil
	s.start, s.playing = rules.BoardFEN(s.edit.board, s.edit.side), true
	s.Restart()
	return true
}

// Restart begins the game again from the same start.
func (s *Study) Restart() {
	if !s.playing {
		return
	}
	s.g, _ = rules.NewGame(s.start, rules.Options{PerpetualCheck: true}) // Start validated it
	s.b = board.NewXiangqi(s.start, s.g, true, true)
	if s.edit.flipped {
		s.b.Flip()
	}
	s.setLine(nil, MoveNames{})
}

// End drops the game and goes back to setting up the position it started from.
func (s *Study) End() {
	if s.playing {
		s.playing, s.g, s.b = false, nil, nil
		s.setLine(nil, MoveNames{})
	}
}

func (s *Study) setLine(line []rules.Move, names MoveNames) {
	s.line, s.names, s.branch, s.saved, s.restored = line, names, nil, false, false
	s.rev++
}

// Tap handles a tap on a square for either side. The move it completes is
// played; at an earlier position the line's own move goes one on, and another
// one waits for Branch.
func (s *Study) Tap(sq rules.Square) {
	if !s.playing || s.branch != nil {
		return
	}
	m, ok := s.b.Tap(sq)
	switch n := s.g.Plies(); {
	case !ok:
	case n == len(s.line):
		s.play(m)
	case s.line[n] == m:
		s.Jump(n + 1)
	default:
		s.branch = &m
	}
}

// Branch answers whether the move that waits replaces the line from the
// position shown on.
func (s *Study) Branch(replace bool) {
	m := s.branch
	s.branch = nil
	if m != nil && replace {
		s.play(*m)
	}
}

// play plays m in place of whatever follows the position shown. It reports
// false, changing nothing, for an illegal move.
func (s *Study) play(m rules.Move) bool {
	n, at, names := s.g.Plies(), s.g.Position(), s.names
	if s.g.Play(m) != nil {
		return false
	}
	for i := range names {
		names[i] = names[i][:n:n] // the snapshots keep the moves cut off
	}
	names.add(at, m)
	s.setLine(append(s.line[:n:n], m), names)
	s.b.Update()
	return true
}

// Jump shows the position after the first n moves of the line.
func (s *Study) Jump(n int) {
	if !s.playing || s.branch != nil {
		return
	}
	n = min(max(n, 0), len(s.line))
	for s.g.Plies() > n {
		_ = s.g.Undo() // never fails: Plies() > 0
	}
	for s.g.Plies() < n {
		_ = s.g.Play(s.line[s.g.Plies()]) // every move was played before
	}
	s.b.Update()
}

// Step shows the position d moves on from that shown, back for a negative d.
func (s *Study) Step(d int) {
	if s.playing {
		s.Jump(s.g.Plies() + d)
	}
}

// Sandbox opens a sandbox on the position shown, turned as the board is. There
// is none while the position is set up, nor at the end of a game.
func (s *Study) Sandbox() (*Sandbox, bool) {
	if !s.playing || s.branch != nil || s.g.Status().Over {
		return nil, false
	}
	sb, err := NewSandbox(s.g.FEN())
	if err != nil { // a played position always parses
		return nil, false
	}
	if s.edit.flipped {
		sb.Flip()
	}
	return sb, true
}

// Record returns what a saved game of the study holds: the position set up, or
// the game up to the position shown, or all of it when whole. It reports false
// for a position no game can start from. Saved takes rev once it is kept.
func (s *Study) Record(whole bool) (p Played, rev int, ok bool) {
	if !s.playing && s.edit.problem() != nil {
		return p, 0, false
	}
	p.Start = rules.BoardFEN(s.edit.board, s.edit.side)
	if s.playing {
		n := s.g.Plies()
		if whole {
			n = len(s.line)
		}
		p.Moves = slices.Clone(s.line[:n])
	}
	g, err := rules.NewGame(p.Start, rules.Options{PerpetualCheck: true})
	if err != nil {
		return p, 0, false
	}
	for _, m := range p.Moves {
		_ = g.Play(m) // every move was played before
	}
	p.Status = g.Status()
	return p, s.rev, true
}

// Saved tells the study that its first plies moves were kept, as Record gave
// them with rev, and does then. When the line changed since, nothing happens.
func (s *Study) Saved(rev, plies int, then StudyThen) {
	if rev != s.rev || !s.playing {
		return
	}
	s.saved = s.saved || plies == len(s.line)
	switch then {
	case StudyEnd:
		s.End()
	case StudyRestart:
		s.Restart()
	}
}

// Snapshot returns the study's data for the UI.
func (s *Study) Snapshot() StudySnapshot {
	ed := s.edit.Snapshot()
	sn := StudySnapshot{Active: true, Playing: s.playing, Editor: ed, First: ed.Side, Restored: s.restored}
	if !s.playing {
		sn.Board = board.Snapshot{Selected: board.NoSquare, Turn: ed.Side, Flipped: ed.Flipped}
		for i, p := range ed.Squares {
			sn.Board.Squares[i].Piece = p
		}
		return sn
	}
	sn.Board, sn.Ply, sn.Total, sn.Moves = s.b.Snapshot(), s.g.Plies(), len(s.line), s.names
	sn.Unsaved = len(s.line) > 0 && !s.saved
	if s.branch != nil {
		sn.Replacing = sn.Total - sn.Ply
	}
	return sn
}

// draftVersion is the form of draft; a draft of another one is not read.
const draftVersion = 1

type draft struct {
	V int `json:"v"`
	// Board has the letter of each square's piece, "." for none, from a0 to
	// i9: no FEN, which cannot hold a position half set up.
	Board   string   `json:"board"`
	Black   bool     `json:"black,omitempty"` // Black moves first
	Flipped bool     `json:"flipped,omitempty"`
	Playing bool     `json:"playing,omitempty"`
	Moves   []string `json:"moves,omitempty"`
	Ply     int      `json:"ply,omitempty"`
	Saved   bool     `json:"saved,omitempty"`
}

// Draft is the study as it is kept on this device. The editor's undo, a move
// that waits and the moves of a sandbox are not in it.
func (s *Study) Draft() []byte {
	d := draft{V: draftVersion, Black: s.edit.side == rules.Black, Flipped: s.edit.flipped, Playing: s.playing}
	for _, p := range s.edit.board {
		if p.Kind == rules.NoKind {
			d.Board += "."
		} else {
			d.Board += p.String()
		}
	}
	if s.playing {
		d.Ply, d.Saved = s.g.Plies(), s.saved
		for _, m := range s.line {
			d.Moves = append(d.Moves, m.String())
		}
	}
	data, _ := json.Marshal(d) // text, numbers and flags
	return data
}

// DraftSnapshot is what the home page says of the draft the account now signed
// in has on this device. The zero DraftSnapshot is for none, or for one with
// only the two kings.
type DraftSnapshot struct {
	Kept    bool
	Playing bool        // the game is played; else the position is set up
	Total   int         // moves of the main line
	Turn    rules.Color // to move at the position left; first to move, while set up
}

func (s DraftSnapshot) Clone() DraftSnapshot { return s }

// Summary describes the study as its draft.
func (s *Study) Summary() DraftSnapshot {
	if s.playing {
		return DraftSnapshot{Kept: true, Playing: true, Total: len(s.line), Turn: s.g.SideToMove()}
	}
	if s.edit.Snapshot().Bare() {
		return DraftSnapshot{}
	}
	return DraftSnapshot{Kept: true, Turn: s.edit.side}
}

// ErrDraft is returned by StudyFrom for data that is no draft it can open.
var ErrDraft = errors.New("local: not a draft of a study")

// StudyFrom opens the study kept as data by Draft.
func StudyFrom(data []byte) (*Study, error) {
	var d draft
	if json.Unmarshal(data, &d) != nil || d.V != draftVersion || len(d.Board) != rules.Squares {
		return nil, ErrDraft
	}
	e := &Editor{flipped: d.Flipped}
	if d.Black {
		e.side = rules.Black
	}
	for i := range d.Board {
		if d.Board[i] == '.' {
			continue
		}
		p, err := rules.ParsePiece(d.Board[i])
		if err != nil || e.refuse(p, rules.Square(i)) {
			return nil, ErrDraft
		}
		e.board[i] = p
	}
	// What else stops a game may be a position half set up.
	if err := e.problem(); err != nil && (err.Code == SetupKingCount || err.Code == SetupPieceCount) {
		return nil, ErrDraft
	}
	s := &Study{edit: e}
	if d.Playing {
		if !s.Start() {
			return nil, ErrDraft
		}
		for _, text := range d.Moves {
			if m, err := rules.ParseMove(text); err != nil || !s.play(m) {
				return nil, ErrDraft
			}
		}
		s.Jump(d.Ply)
		s.saved = d.Saved
	}
	s.restored = !bytes.Equal(data, NewStudy().Draft())
	return s, nil
}
