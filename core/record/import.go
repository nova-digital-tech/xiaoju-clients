package record

import (
	"bytes"
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"

	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-core/rules"
)

// MaxImport is the most bytes a file to import has.
const MaxImport = 1 << 20

// ReasonDraw is the reason of a draw whose cause is not known: a saved game
// without a reason has no known result. It is not one of api/codes.md.
const ReasonDraw = "draw"

// ImportCode says why a file is not imported. The UI turns it into text.
type ImportCode string

const (
	ImportFile      ImportCode = "file"       // not a .pgn file
	ImportEmpty     ImportCode = "empty"      // nothing in it
	ImportTooLarge  ImportCode = "too-large"  // more than MaxImport
	ImportEncoding  ImportCode = "encoding"   // neither UTF-8 nor GB18030
	ImportUnknown   ImportCode = "unknown"    // no game in it
	ImportSyntax    ImportCode = "syntax"     // a tag, comment or variation not closed
	ImportMany      ImportCode = "many"       // where one game ends and the next begins is not clear
	ImportGame      ImportCode = "game"       // not xiangqi
	ImportNotation  ImportCode = "notation"   // moves written neither in Chinese nor in ICCS
	ImportSetup     ImportCode = "setup"      // Err is what rules.ValidateSetup says of the start
	ImportResult    ImportCode = "result"     // the results given disagree, or are none
	ImportNumber    ImportCode = "number"     // the rounds are not numbered one after another at Ply
	ImportMove      ImportCode = "move"       // Ply is no legal move
	ImportAmbiguous ImportCode = "ambiguous"  // Ply can be more than one piece's move
	ImportOver      ImportCode = "after-over" // Ply comes after the rules ended the game
)

// ImportError is why a file or a game is not imported, and at which move, from 1.
type ImportError struct {
	Code ImportCode
	Ply  int
	Err  error
}

func (e *ImportError) Error() string { return fmt.Sprintf("record: import: %s at %d", e.Code, e.Ply) }
func (e *ImportError) Unwrap() error { return e.Err }

// Imported is a game read from a file, to be named and saved, or with Err why
// it cannot be.
type Imported struct {
	protocol.RecordInput
	File string // its name, without the folder
	// Annotated: the game also has comments, marks or variations, which are
	// not kept.
	Annotated bool
	Err       error // an *ImportError; of the game only Name is set then
}

// Import reads the games of a PGN file, as Export and other programs write
// them: moves in Chinese notation or ICCS, in UTF-8 or GB18030. Only the main
// line is read, and wholly: a game that cannot be is there with its Err, and
// does not stop the others. A file that is none is an *ImportError. A game's
// name is its Event, which may be longer than the UI allows; without one it is
// the file's name if the game is the only one, and else empty.
func Import(file string, data []byte) ([]*Imported, error) {
	file = filepath.Base(file)
	ext := filepath.Ext(file)
	if !strings.EqualFold(ext, ".pgn") {
		return nil, &ImportError{Code: ImportFile}
	}
	if len(data) > MaxImport {
		return nil, &ImportError{Code: ImportTooLarge}
	}
	text, err := decode(data)
	if err != nil {
		return nil, err
	}
	parts := split(text)
	games := make([]*Imported, len(parts))
	for i, part := range parts {
		games[i] = readGame(part)
		games[i].File = file
		if games[i].Name == "" && len(parts) == 1 {
			games[i].Name = plain(strings.TrimSuffix(file, ext))
		}
	}
	return games, nil
}

func readGame(text string) *Imported {
	p := &pgn{text: text, tags: map[string]string{}}
	if err := p.read(); err != nil {
		return &Imported{RecordInput: protocol.RecordInput{Name: p.tag("Event")}, Err: err}
	}
	in := Input(protocol.SourceSimulation, p.start, p.game.Moves(), rules.Status{},
		protocol.BySide[string]{Red: p.tag("Red"), Black: p.tag("Black")}, 0)
	in.Name = p.tag("Event")
	// Noon, so that the day stays the same some time zones away.
	if day, err := time.ParseInLocation("2006.01.02", p.tag("Date"), time.Local); err == nil {
		in.PlayedAt = day.Add(12 * time.Hour).UnixMilli()
	}
	in.Result = result(p.result, p.game.Status())
	return &Imported{RecordInput: in, Annotated: p.annotated}
}

func decode(data []byte) (string, error) {
	data = bytes.TrimPrefix(data, []byte("\ufeff"))
	if !utf8.Valid(data) {
		var err error
		data, err = simplifiedchinese.GB18030.NewDecoder().Bytes(data)
		if err != nil || bytes.ContainsRune(data, utf8.RuneError) {
			return "", &ImportError{Code: ImportEncoding}
		}
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return "", &ImportError{Code: ImportEmpty}
	}
	if bytes.IndexByte(data, 0) >= 0 {
		return "", &ImportError{Code: ImportUnknown}
	}
	return string(data), nil
}

// result is what pgnResult writes as text: with the reason of st, how the
// rules ended the game, only when that is the same result.
func result(text string, st rules.Status) (r protocol.RecordResult) {
	reason := string(st.Reason)
	switch text {
	case "1/2-1/2":
		if !st.Over || !st.Drawn {
			reason = ReasonDraw
		}
		r.Reason = &reason
	case "1-0", "0-1":
		c := rules.Red
		if text == "0-1" {
			c = rules.Black
		}
		winner := c.String()
		r.Winner = &winner
		if st.Over && !st.Drawn && st.Winner == c {
			r.Reason = &reason
		}
	}
	return r
}

// pgn reads the text of a file.
type pgn struct {
	text      string
	at        int
	tags      map[string]string
	annotated bool
	start     string
	game      *rules.Game // nil before the first move or the end
	result    string      // at the end of the moves, "" before it

	// The number of a round at a move, and whether the numbers after it agree
	// with it when the first round is a move of Red's, or any first move.
	number, numbered int
	odd, even        bool
}

func (p *pgn) fail(code ImportCode, ply int) error { return &ImportError{Code: code, Ply: ply} }

func (p *pgn) tag(name string) string {
	if v := plain(p.tags[name]); v != "?" {
		return v
	}
	return ""
}

var (
	tagLine    = regexp.MustCompile(`^\[\s*(\w+)\s+"((?:\\.|[^"\\\r\n])*)"\s*\]`)
	unescape   = regexp.MustCompile(`\\(["\\])`)
	roundStart = regexp.MustCompile(`^(\d{1,6})\s*(?:\.+|…+)`)
	iccs       = regexp.MustCompile(`^([a-i][0-9])-?([a-i][0-9])$`)
)

func (p *pgn) read() error {
	for {
		p.at += len(p.text[p.at:]) - len(strings.TrimLeftFunc(p.text[p.at:], unicode.IsSpace))
		if p.at == len(p.text) {
			return p.finish()
		}
		rest := p.text[p.at:]
		switch rest[0] {
		case '[':
			m := tagLine.FindStringSubmatch(rest)
			if m == nil {
				return p.fail(ImportSyntax, 0)
			}
			if _, twice := p.tags[m[1]]; twice || p.game != nil {
				return p.fail(ImportMany, 0)
			}
			p.tags[m[1]] = unescape.ReplaceAllString(m[2], "$1")
			p.at += len(m[0])
		case '{', '(', ';', '$':
			p.annotated = true
			if !p.skip() {
				return p.fail(ImportSyntax, p.ply())
			}
		case '}', ')', ']':
			return p.fail(ImportSyntax, p.ply())
		default:
			if err := p.word(rest); err != nil {
				return err
			}
		}
	}
}

// ply is the move being read, from 1; 0 before the moves.
func (p *pgn) ply() int {
	if p.game == nil {
		return 0
	}
	return p.game.Plies() + 1
}

// skip goes past a comment, a mark or a variation with all in it. It reports
// false for one not closed.
func (p *pgn) skip() bool {
	depth := 0
	for p.at < len(p.text) {
		c := p.text[p.at]
		p.at++
		switch c {
		case '{', ';':
			end := byte('}')
			if c == ';' {
				end = '\n'
			}
			n := strings.IndexByte(p.text[p.at:], end)
			if n < 0 {
				p.at = len(p.text)
				return c == ';' && depth == 0
			}
			p.at += n + 1
		case '(':
			depth++
		case ')':
			depth--
		}
		if depth == 0 {
			return true // the digits of a mark stay, a word of their own
		}
	}
	return false
}

// word reads what stands between spaces in the moves: the number of a round, a
// move, both, or the result.
func (p *pgn) word(rest string) error {
	if p.at > 0 && p.text[p.at-1] == '$' { // a mark's number
		p.at += len(rest) - len(strings.TrimLeft(rest, "0123456789"))
		return nil
	}
	if p.game == nil {
		if err := p.begin(); err != nil {
			return err
		}
	}
	if p.result != "" {
		return p.fail(ImportMany, 0)
	}
	n := strings.IndexFunc(rest, func(r rune) bool { return unicode.IsSpace(r) || strings.ContainsRune("[]{}();$", r) })
	if n < 0 {
		n = len(rest)
	}
	p.at += n
	w := strings.Map(narrow, rest[:n])
	switch w {
	case "1-0", "0-1", "1/2-1/2", "*":
		p.result = w
		return nil
	}
	// A space may stand before the dots of a number.
	if strings.Trim(w, "0123456789") == "" {
		if m := roundStart.FindString(rest); m != "" {
			p.at += len(m) - n
			w = strings.Map(narrow, m)
		}
	}
	if m := roundStart.FindStringSubmatch(w); m != nil {
		if !p.round(m[1]) {
			return p.fail(ImportNumber, p.ply())
		}
		w = w[len(m[0]):]
	}
	w = strings.TrimLeft(w, ".…")
	if bare := strings.TrimRight(w, "!?"); bare != w {
		p.annotated = true
		w = bare
	}
	if w = strings.TrimRight(w, "+#"); w == "" {
		return nil
	}
	return p.move(w)
}

// begin sets up the start, which the tags before it say.
func (p *pgn) begin() error {
	if g, ok := p.tags["Game"]; ok && !strings.EqualFold(plain(g), "Chinese Chess") {
		return p.fail(ImportGame, 0)
	}
	if f := p.tag("Format"); f != "" && !strings.EqualFold(f, "Chinese") && !strings.EqualFold(f, "ICCS") {
		return p.fail(ImportNotation, 0)
	}
	p.start = rules.StartFEN
	if fen, ok := p.tags["FEN"]; ok {
		p.start = board.CleanFEN(fen)
	}
	err := rules.ValidateSetup(p.start)
	if err == nil {
		p.game, err = rules.NewGame(p.start, rules.Options{})
	}
	if err != nil {
		return &ImportError{Code: ImportSetup, Err: err}
	}
	p.odd, p.even = true, true
	return nil
}

// round takes the number of a round before the next move. Moves missing from
// the file show as a gap in the numbers.
func (p *pgn) round(text string) bool {
	n, _ := strconv.Atoi(text) // six digits at the most
	at := p.game.Plies()
	first := p.numbered == 0
	if first {
		p.number, p.numbered = n, at+1
	}
	was := p.numbered - 1
	p.even = p.even && n-p.number == at/2-was/2
	p.odd = p.odd && n-p.number == (at+1)/2-(was+1)/2
	return n > 0 && (p.even || p.odd)
}

func (p *pgn) move(w string) error {
	at, ply := p.game, p.ply()
	if at.Status().Over {
		return p.fail(ImportOver, ply)
	}
	var found []rules.Move
	if m := iccs.FindStringSubmatch(strings.ToLower(w)); m != nil {
		mv, _ := rules.ParseMove(m[1] + m[2])
		found = append(found, mv)
	} else {
		if w[0] < utf8.RuneSelf {
			if len(p.tags) == 0 && ply == 1 {
				return p.fail(ImportUnknown, 0)
			}
			return p.fail(ImportNotation, ply)
		}
		var err error
		if found, err = chinese(at, w); err != nil {
			return err
		}
	}
	if len(found) > 1 {
		return p.fail(ImportAmbiguous, ply)
	}
	if len(found) == 0 || at.Play(found[0]) != nil {
		if len(p.tags) == 0 && ply == 1 {
			return p.fail(ImportUnknown, 0)
		}
		return p.fail(ImportMove, ply)
	}
	return nil
}

// chinese finds the legal moves the words w can be: the one rules writes so,
// or else those of the piece and file named, as books write 相三进五 with two
// bishops on the file, where one alone can go there.
func chinese(g *rules.Game, w string) ([]rules.Move, error) {
	at, err := rules.ParseFEN(g.FEN())
	if err != nil {
		return nil, err
	}
	w = strings.Map(simple, w)
	var exact, loose []rules.Move
	for _, m := range g.LegalMoves() {
		text, err := at.Notation(m, rules.Simplified)
		if err != nil {
			return nil, err
		}
		text = strings.Map(simple, text)
		if text == w {
			exact = append(exact, m)
		}
		file := m.From.File() + 1
		if at.SideToMove() == rules.Red {
			file = rules.Files + 1 - file
		}
		// The last two characters say where to, whatever comes before.
		r := []rune(text)
		kind := strings.Map(simple, string([]rune("帅仕相马车炮兵")[at.PieceAt(m.From).Kind-1]))
		if kind+strconv.Itoa(file)+string(r[len(r)-2:]) == w {
			loose = append(loose, m)
		}
	}
	if len(exact) > 0 {
		return exact, nil
	}
	return loose, nil
}

func (p *pgn) finish() error {
	if p.game == nil {
		if len(p.tags) == 0 {
			return p.fail(ImportUnknown, 0)
		}
		if err := p.begin(); err != nil {
			return err
		}
	}
	_, setup := p.tags["FEN"]
	_, named := p.tags["Game"]
	if p.game.Plies() == 0 && !setup && (!named || p.result == "") {
		return p.fail(ImportUnknown, 0)
	}
	switch tag := strings.Map(narrow, p.tag("Result")); {
	case tag == "" || tag == "*":
	case tag != "1-0" && tag != "0-1" && tag != "1/2-1/2", p.result != "" && p.result != "*" && p.result != tag:
		return p.fail(ImportResult, 0)
	default:
		p.result = tag
	}
	return nil
}

// plain is a value on one line, without what does not show.
func plain(text string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == '\u2028' || r == '\u2029' {
			return ' '
		}
		return r
	}, text))
}

// narrow makes a full-width digit, letter or sign the ASCII one.
func narrow(r rune) rune {
	if r >= '！' && r <= '～' {
		return r - '！' + '!'
	}
	return r
}

// simple writes the characters of a move one way for both sides and scripts,
// and every number as a digit.
func simple(r rune) rune {
	const from = "帥将將仕相馬傌車俥砲包卒進後一二三四五六七八九"
	const to__ = "帅帅帅士象马马车车炮炮兵进后123456789"
	if i := strings.IndexRune(from, r); i >= 0 {
		return []rune(to__)[utf8.RuneCountInString(from[:i])]
	}
	return r
}
