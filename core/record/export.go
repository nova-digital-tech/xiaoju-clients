package record

import (
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-core/rules"
)

// Export writes the whole of a saved xiangqi game as PGN, in UTF-8, the way of
// https://www.xqbase.com/protocol/cchess_pgn.htm: its start, always as a FEN,
// and every move in simplified Chinese notation, Black's digits full-width.
// A seat without a name (the engine's) is "?". A game that cannot be played
// through, or is not xiangqi (a jieqi start does not parse), is an error:
// nothing is left out silently.
func Export(r protocol.Record) ([]byte, error) {
	moves, err := ParseMoves(r.Moves)
	if err != nil {
		return nil, err
	}
	at, err := rules.ParseFEN(r.StartFEN)
	if err != nil {
		return nil, err
	}
	date := "????.??.??"
	if r.PlayedAt > 0 {
		date = time.UnixMilli(r.PlayedAt).Format("2006.01.02")
	}
	result := pgnResult(r.Result)
	var b strings.Builder
	for _, tag := range [][2]string{
		{"Game", "Chinese Chess"}, // the format wants it first
		{"Event", r.Name}, {"Site", "小J对弈"}, {"Date", date},
		{"Red", r.Players.Red}, {"Black", r.Players.Black},
		{"Result", result}, {"Format", "Chinese"}, {"FEN", at.FEN()},
	} {
		fmt.Fprintf(&b, "[%s \"%s\"]\r\n", tag[0], pgnValue(tag[1]))
	}
	b.WriteString("\r\n")
	round := 1
	for i, m := range moves {
		text, err := at.Notation(m, rules.Simplified)
		if err != nil {
			return nil, err
		}
		if at.SideToMove() == rules.Red {
			fmt.Fprintf(&b, "%d. %s", round, text)
		} else {
			if i == 0 {
				b.WriteString("1...")
			}
			b.WriteString(" " + fullDigits.Replace(text) + "\r\n")
			round++
		}
		if at, err = at.After(m); err != nil {
			return nil, err
		}
	}
	if len(moves) > 0 && at.SideToMove() == rules.Black {
		b.WriteString("\r\n") // Red moved last
	}
	b.WriteString(result + "\r\n")
	return []byte(b.String()), nil
}

var fullDigits = strings.NewReplacer("1", "１", "2", "２", "3", "３", "4", "４", "5", "５", "6", "６", "7", "７", "8", "８", "9", "９")

// pgnResult is r by the colour that won. A game with a reason and no winner
// is a draw; one without either did not end.
func pgnResult(r protocol.RecordResult) string {
	switch {
	case r.Winner == nil && r.Reason != nil:
		return "1/2-1/2"
	case r.Winner != nil && *r.Winner == rules.Red.String():
		return "1-0"
	case r.Winner != nil && *r.Winner == rules.Black.String():
		return "0-1"
	}
	return "*"
}

// pgnValue is text as the value of a tag, on one line.
func pgnValue(text string) string {
	text = strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == '\u2028' || r == '\u2029' {
			return ' '
		}
		return r
	}, text))
	if text == "" {
		return "?"
	}
	return strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(text)
}
