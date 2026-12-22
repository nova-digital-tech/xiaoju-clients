package record

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-core/rules"
)

func TestExport(t *testing.T) {
	red, black, resign, agreed := "red", "black", "resign", "draw-agreed"
	day := time.Date(2026, 12, 22, 23, 30, 0, 0, time.Local).UnixMilli()
	blackFirst := strings.Replace(rules.StartFEN, " w ", " b ", 1)
	const ending = "4k4/9/9/9/9/9/4R4/9/9/4K4 b - - 0 1"
	for _, c := range []struct {
		name, start  string
		players      protocol.BySide[string]
		result       protocol.RecordResult
		moves        []string
		tags, played string
	}{
		{"让先 \"妙手\" \\ 一\n二", rules.StartFEN, protocol.BySide[string]{Red: "小橘", Black: "山月"}, protocol.RecordResult{Winner: &black, Reason: &resign},
			[]string{"h2e2", "h9g7", "h0g2"},
			`[Event "让先 \"妙手\" \\ 一 二"]|[Site "小J对弈"]|[Date "2026.12.22"]|[Red "小橘"]|[Black "山月"]|[Result "0-1"]`,
			"1. 炮二平五 马８进７|2. 马二进三|0-1|"},
		{"黑先", blackFirst, protocol.BySide[string]{Red: "小橘"}, protocol.RecordResult{Reason: &agreed},
			[]string{"h9g7", "h2e2", "b9c7"},
			`[Event "黑先"]|[Site "小J对弈"]|[Date "2026.12.22"]|[Red "小橘"]|[Black "?"]|[Result "1/2-1/2"]`,
			"1... 马８进７|2. 炮二平五 马２进３|1/2-1/2|"},
		{"残局", ending, protocol.BySide[string]{}, protocol.RecordResult{}, nil,
			`[Event "残局"]|[Site "小J对弈"]|[Date "2026.12.22"]|[Red "?"]|[Black "?"]|[Result "*"]`, "*|"},
		{"红胜", rules.StartFEN, protocol.BySide[string]{}, protocol.RecordResult{Winner: &red, Reason: &resign}, []string{"h2e2"},
			`[Event "红胜"]|[Site "小J对弈"]|[Date "2026.12.22"]|[Red "?"]|[Black "?"]|[Result "1-0"]`, "1. 炮二平五|1-0|"},
	} {
		data, err := Export(protocol.Record{RecordSummary: protocol.RecordSummary{ID: "secret-id", Name: c.name, Players: c.players, Result: c.result, PlayedAt: day}, StartFEN: c.start, Moves: c.moves})
		if err != nil {
			t.Fatal(err)
		}
		want := strings.ReplaceAll(`[Game "Chinese Chess"]|`+c.tags+`|[Format "Chinese"]|[FEN "`+c.start+`"]||`+c.played, "|", "\r\n")
		if string(data) != want {
			t.Errorf("%s:\n%s\nwant\n%s", c.name, data, want)
		}
	}
	for name, r := range map[string]protocol.Record{
		"an illegal move": {StartFEN: rules.StartFEN, Moves: []string{"h2e2", "a0a9"}},
		"no move":         {StartFEN: rules.StartFEN, Moves: []string{"?"}},
		"jieqi":           {StartFEN: "xxxxkxxxx/9/1x5x1/x1x1x1x1x/9/9/X1X1X1X1X/1X5X1/9/XXXXKXXXX w - - 0 1"},
		"no start":        {},
	} {
		if _, err := Export(r); err == nil {
			t.Errorf("%s is exported", name)
		}
	}
}

// A file read back move by move, by the words alone, is the game: also from
// starts with pieces of a kind on one file and with a handicap.
func TestExportReadsBack(t *testing.T) {
	for i, start := range []string{
		rules.StartFEN,
		strings.Replace(rules.StartFEN, " w ", " b ", 1),
		"rnbakabnr/9/1c5c1/p1p1p1p1p/9/9/P1P1P1P1P/1C5C1/9/1NBAKABN1 w - - 0 1",
		"3k5/9/4P1P2/4P1P2/4P4/9/2p6/2p1n4/2p1n4/4K1R2 w - - 0 1", // two files of pawns, three on one
		"4k4/4a4/2PPP4/2P1P4/9/9/2p1p4/2p1p4/2C1p4/3K2C2 b - - 0 1",
		"3k5/9/4P4/4P4/4P4/4P4/4P4/r8/r8/5K3 w - - 0 1", // five pawns, two rooks
		"3k5/R8/R8/4p4/4p4/4p4/4p4/4p4/9/5K3 b - - 0 1",
	} {
		rnd := rand.New(rand.NewPCG(uint64(i), 1))
		for range 20 {
			g, err := rules.NewGame(start, rules.Options{})
			if err != nil {
				t.Fatal(start, err)
			}
			var moves []string
			for n := rnd.IntN(120); len(moves) < n && len(g.LegalMoves()) > 0; {
				ms := g.LegalMoves()
				m := ms[rnd.IntN(len(ms))]
				_ = g.Play(m)
				moves = append(moves, m.String())
			}
			data, err := Export(protocol.Record{StartFEN: start, Moves: moves})
			if err != nil {
				t.Fatal(err)
			}
			got, end, err := readPGN(string(data))
			if err != nil {
				t.Fatalf("%v\n%s", err, data)
			}
			if !slices.Equal(got, moves) || end != g.FEN() {
				t.Fatalf("read back %v to %s, want %v to %s", got, end, moves, g.FEN())
			}
		}
	}
}

// readPGN plays the moves of a file and returns them with the last position.
// It finds a move by what its characters say, not by rules' notation.
func readPGN(text string) (moves []string, end string, err error) {
	head, body, _ := strings.Cut(text, "\r\n\r\n")
	_, fen, _ := strings.Cut(head, `[FEN "`)
	fen, _, _ = strings.Cut(fen, `"]`)
	p, err := rules.ParseFEN(fen)
	if err != nil {
		return nil, "", err
	}
	words := strings.Fields(body)
	round := 1
	for i, w := range words[:len(words)-1] {
		if strings.HasSuffix(w, ".") {
			if want := fmt.Sprintf("%d.", round); w != want && (i > 0 || w != "1..." || p.SideToMove() != rules.Black) {
				return nil, "", fmt.Errorf("round %s, want %s", w, want)
			}
			continue
		}
		var found []rules.Move
		for _, m := range p.LegalMoves() {
			if says(p, m, []rune(w)) {
				found = append(found, m)
			}
		}
		if len(found) != 1 {
			return nil, "", fmt.Errorf("%s is %d moves of %s", w, len(found), p.FEN())
		}
		if p.SideToMove() == rules.Black {
			round++
		}
		moves = append(moves, found[0].String())
		if p, err = p.After(found[0]); err != nil {
			return nil, "", err
		}
	}
	return moves, p.FEN(), nil
}

// says reports whether the four characters w can mean m in p.
func says(p *rules.Position, m rules.Move, w []rune) bool {
	red := p.SideToMove() == rules.Red
	names, digits, sign := "帅仕相马车炮兵", "一二三四五六七八九", 1
	if !red {
		names, digits, sign = "将士象马车炮卒", "１２３４５６７８９", -1
	}
	number := func(r rune) int { return slices.Index([]rune(digits), r) + 1 }
	file := func(s rules.Square) int {
		if red {
			return rules.Files - s.File()
		}
		return s.File() + 1
	}
	piece := p.PieceAt(m.From)
	kind := []rune(names)[piece.Kind-1]
	// The pieces like it on its file, from the front, and the files with more.
	place, on, files := 0, 0, 0
	for f := range rules.Files {
		n := 0
		for r := range rules.Ranks {
			if p.PieceAt(rules.NewSquare(f, r)) != piece {
				continue
			}
			n++
			if f == m.From.File() && (r-m.From.Rank())*sign > 0 {
				place++
			}
		}
		if f == m.From.File() {
			on = n
		}
		if n > 1 {
			files++
		}
	}
	if len(w) != 4 {
		return false
	}
	if on == 1 {
		if w[0] != kind || number(w[1]) != file(m.From) {
			return false
		}
	} else {
		order := map[int]string{2: "前后", 3: "前中后"}[on]
		if order == "" {
			order = "前二三四五" // the order is in Chinese for both sides
		}
		if []rune(order)[place] != w[0] {
			return false
		}
		if files > 1 && number(w[1]) != file(m.From) || files == 1 && w[1] != kind {
			return false
		}
	}
	forward := (m.To.Rank() - m.From.Rank()) * sign
	switch {
	case forward == 0:
		return w[2] == '平' && number(w[3]) == file(m.To)
	case forward > 0 != (w[2] == '进') || forward < 0 != (w[2] == '退'):
		return false
	case m.To.File() != m.From.File():
		return number(w[3]) == file(m.To)
	}
	return number(w[3]) == max(forward, -forward)
}
