package record

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"golang.org/x/text/encoding/simplifiedchinese"

	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-core/rules"
)

// importOne reads the only game of a file.
func importOne(file string, data []byte) (*Imported, error) {
	games, err := Import(file, data)
	if err != nil {
		return nil, err
	}
	if len(games) != 1 {
		return nil, fmt.Errorf("%d games", len(games))
	}
	if err := games[0].Err; err != nil {
		return nil, err
	}
	return games[0], nil
}

// starts are positions with pieces of a kind on one file, a handicap and the
// other side first.
var starts = []string{
	rules.StartFEN,
	strings.Replace(rules.StartFEN, " w ", " b ", 1),
	"rnbakabnr/9/1c5c1/p1p1p1p1p/9/9/P1P1P1P1P/1C5C1/9/1NBAKABN1 w - - 0 1",
	"3k5/9/4P1P2/4P1P2/4P4/9/2p6/2p1n4/2p1n4/4K1R2 w - - 0 1", // two files of pawns, three on one
	"4k4/4a4/2PPP4/2P1P4/9/9/2p1p4/2p1p4/2C1p4/3K2C2 b - - 0 1",
	"3k5/9/4P4/4P4/4P4/4P4/4P4/r8/r8/5K3 w - - 0 1", // five pawns, two rooks
	"3k5/R8/R8/4p4/4p4/4p4/4p4/4p4/9/5K3 b - - 0 1",
}

// What Export writes Import reads, and Export writes it again the same.
func TestImportReadsExport(t *testing.T) {
	red, black, resign, agreed := "red", "black", "resign", "draw-agreed"
	day := time.Date(2026, 12, 22, 23, 30, 0, 0, time.Local).UnixMilli()
	results := []protocol.RecordResult{{}, {Winner: &red, Reason: &resign}, {Winner: &black, Reason: &resign}, {Reason: &agreed}}
	for i, start := range starts {
		if rules.ValidateSetup(start) != nil {
			continue // Export writes any start, Import takes those a game can have
		}
		rnd := rand.New(rand.NewPCG(uint64(i), 2))
		for n := range 24 {
			g, err := rules.NewGame(start, rules.Options{})
			if err != nil {
				t.Fatal(err)
			}
			for g.Plies() < n*5 && !g.Status().Over {
				ms := g.LegalMoves()
				_ = g.Play(ms[rnd.IntN(len(ms))])
			}
			r := protocol.Record{RecordSummary: protocol.RecordSummary{Name: `"妙手" \ 局`, Result: results[n%4],
				Players: protocol.BySide[string]{Red: `小"橘`, Black: "山月"}, PlayedAt: day}, StartFEN: start}
			for _, m := range g.Moves() {
				r.Moves = append(r.Moves, m.String())
			}
			first, err := Export(r)
			if err != nil {
				t.Fatal(err)
			}
			in, err := importOne("a.pgn", first)
			if err != nil {
				t.Fatalf("%v\n%s", err, first)
			}
			if in.StartFEN != start || !slices.Equal(in.Moves, r.Moves) || in.Name != r.Name || in.Players != r.Players || in.Source != protocol.SourceSimulation || in.Annotated || in.Moves == nil {
				t.Fatalf("read %+v from\n%s", in, first)
			}
			again, err := Export(protocol.Record{RecordSummary: protocol.RecordSummary{Name: in.Name, Result: in.Result, Players: in.Players, PlayedAt: in.PlayedAt}, StartFEN: in.StartFEN, Moves: in.Moves})
			if err != nil || string(again) != string(first) {
				t.Fatalf("written again (%v):\n%s\nwas\n%s", err, again, first)
			}
		}
	}
}

func TestImport(t *testing.T) {
	const head = "[Game \"Chinese Chess\"]\n"
	opening := []string{"h2e2", "h9g7", "h0g2"}
	gb, err := simplifiedchinese.GB18030.NewEncoder().String(head + "[Event \"五羊杯\"]\n[Red \"吕钦\"]\n1. 炮二平五 马８进７ 2. 马二进三 1-0")
	if err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct {
		text      string
		moves     []string
		game      string
		annotated bool
	}{
		"gb18030":           {gb, opening, "五羊杯", false},
		"bom, crlf":         {"\ufeff" + head + "\r\n1. 炮二平五 马8进7\r\n2. 马二进三 *", opening, "局", false},
		"traditional":       {head + "1. 炮二平五 馬8進7 2. 傌二進三 *", opening, "局", false},
		"digits for red":    {head + "1. 炮2平5 马８进７ 2. 马２进３ *", opening, "局", false},
		"numbers close":     {head + "1.炮二平五 马8进7 2 . 马二进三", opening, "局", false},
		"numbers go on":     {head + "7. 炮二平五 7... 马8进7 8. 马二进三 *", opening, "局", false},
		"iccs":              {head + "[Format \"ICCS\"]\n1. H2-E2 h9g7 2. H0-G2 *", opening, "局", false},
		"no tags":           {"炮二平五 马8进7 马二进三", opening, "局", false},
		"result in the tag": {head + "[Result \"1-0\"]\n1. 炮二平五 马8进7 2. 马二进三 *", opening, "局", false},
		"comments": {head + "[Event \"?\"]\n{开始 [Event \"x\"] (}1. 炮二平五! {好棋} (1. 马二进三 {)} (1. 兵七进一) 马8进7) $1 马8进7 ; 1. 帅五进一\n2. 马二进三 *",
			opening, "局", true},
		"no moves":  {head + "*", []string{}, "局", false},
		"an ending": {"[FEN \"4k4/9/9/9/9/9/4R4/9/9/4K4 b\"]", []string{}, "局", false},
		"another program's fen": {"[FEN \"rheakaehr/9/1c5c1/p1p1p1p1p/9/9/P1P1P1P1P/1C5C1/9/RHEAKAEHR r - - 0 0\"]\n1. 炮二平五 马8进7 2. 马二进三",
			opening, "局", false},
	} {
		in, err := importOne("/tmp/局.PGN", []byte(c.text))
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if !slices.Equal(in.Moves, c.moves) || in.Name != c.game || in.Annotated != c.annotated || in.File != "局.PGN" {
			t.Errorf("%s: read %+v", name, in)
		}
	}
	// Two bishops on a file: books name the file, as one alone can go there.
	in, err := importOne("a.pgn", []byte("[FEN \"3k5/9/9/9/9/2B6/9/9/9/2B1K3R w\"]\n1. 相七进五 *"))
	if err != nil || !slices.Equal(in.Moves, []string{"c0e2"}) {
		t.Errorf("bishops: %+v, %v", in, err)
	}
}

func TestImportRefuses(t *testing.T) {
	const head = "[Game \"Chinese Chess\"]\n"
	for name, c := range map[string]struct {
		file, text string
		code       ImportCode
		ply        int
	}{
		"another file":        {"a.txt", head, ImportFile, 0},
		"empty":               {"a.pgn", "\ufeff \n", ImportEmpty, 0},
		"too large":           {"a.pgn", strings.Repeat(" ", MaxImport+1), ImportTooLarge, 0},
		"utf-16":              {"a.pgn", "\xff\xfe[\x00G\x00", ImportEncoding, 0},
		"binary":              {"a.pgn", "\x00\x01\x02", ImportUnknown, 0},
		"prose":               {"a.pgn", "今天天气很好", ImportUnknown, 0},
		"tags alone":          {"a.pgn", "[Event \"x\"]", ImportUnknown, 0},
		"a broken tag":        {"a.pgn", "[Event \"x]\n1. 炮二平五", ImportSyntax, 0},
		"an open comment":     {"a.pgn", head + "1. 炮二平五 {好", ImportSyntax, 2},
		"an open variation":   {"a.pgn", head + "1. 炮二平五 (1. 马二进三 (", ImportSyntax, 2},
		"a stray bracket":     {"a.pgn", head + "1. 炮二平五 ) 马8进7", ImportSyntax, 2},
		"tags twice":          {"a.pgn", "[Event \"a\"]\n[Event \"b\"]\n1. 炮二平五 1-0", ImportMany, 0},
		"moves after the end": {"a.pgn", head + "1. 炮二平五 1-0 马8进7", ImportMany, 0},
		"chess":               {"a.pgn", "[Game \"Chess\"]\n1. e4", ImportGame, 0},
		"wxf":                 {"a.pgn", head + "[Format \"WXF\"]\n1. C2.5", ImportNotation, 0},
		"wxf unsaid":          {"a.pgn", head + "1. C2.5", ImportNotation, 1},
		"an illegal move":     {"a.pgn", head + "1. 炮二平五 马8进7 2. 帅五进二", ImportMove, 3},
		"an illegal iccs":     {"a.pgn", head + "1. H2-E2 H2-E2", ImportMove, 2},
		"no one piece":        {"a.pgn", "[FEN \"3k5/9/9/9/9/9/9/4R4/9/4RK3 w\"]\n1. 车五进一", ImportAmbiguous, 1},
		"a move missing":      {"a.pgn", head + "1. 炮二平五 马8进7 3. 马二进三", ImportNumber, 3},
		"number zero":         {"a.pgn", head + "0. 炮二平五", ImportNumber, 1},
		"results disagree":    {"a.pgn", head + "[Result \"1-0\"]\n1. 炮二平五 0-1", ImportResult, 0},
		"no such result":      {"a.pgn", head + "[Result \"2-0\"]\n1. 炮二平五", ImportResult, 0},
		"after mate":          {"a.pgn", "[FEN \"3k5/9/9/9/9/9/9/9/4R4/R3K4 w\"]\n1. 车五平六 将4平5", ImportOver, 2},
		"jieqi":               {"a.pgn", "[FEN \"xxxxkxxxx/9/1x5x1/x1x1x1x1x/9/9/X1X1X1X1X/1X5X1/9/XXXXKXXXX w - - 0 1\"]", ImportSetup, 0},
		"kings facing":        {"a.pgn", "[FEN \"4k4/9/9/9/9/9/9/9/9/4K4 w - - 0 1\"]", ImportSetup, 0},
	} {
		in, err := importOne(c.file, []byte(c.text))
		var e *ImportError
		if in != nil || !errors.As(err, &e) || e.Code != c.code || e.Ply != c.ply {
			t.Errorf("%s: %+v, %v; want %s at %d", name, in, err, c.code, c.ply)
		}
	}
	_, err := importOne("a.pgn", []byte("[FEN \"4k4/9/9/9/9/9/9/9/9/4K4 w - - 0 1\"]"))
	if !errors.Is(err, rules.ErrKingsFacing) {
		t.Errorf("the start's own reason is lost: %v", err)
	}
}

// A result keeps its reason only where the rules say it; a draw without one is
// still told from no result.
func TestImportResult(t *testing.T) {
	str := func(s string) *string { return &s }
	const mate = "[FEN \"3k5/9/9/9/9/9/9/9/4R4/R3K4 w\"]\n1. 车五平六 "
	for text, want := range map[string]protocol.RecordResult{
		"炮二平五 1-0":     {Winner: str("red")},
		"炮二平五 0-1":     {Winner: str("black")},
		"炮二平五 1/2-1/2": {Reason: str(ReasonDraw)},
		"炮二平五 *":       {},
		mate + "1-0":   {Winner: str("red"), Reason: str("checkmate")},
		mate + "0-1":   {Winner: str("black")},
		mate + "*":     {},
	} {
		in, err := importOne("a.pgn", []byte(text))
		if err != nil {
			t.Errorf("%s: %v", text, err)
		} else if !reflect.DeepEqual(in.Result, want) {
			t.Errorf("%s: %+v", text, in.Result)
		}
	}
}

func FuzzImport(f *testing.F) {
	f.Add("[Game \"Chinese Chess\"]\n1. 炮二平五! {a} (b) $1 马8进7 1-0")
	f.Fuzz(func(t *testing.T, text string) {
		in, err := importOne("a.pgn", []byte(text))
		if err != nil {
			return
		}
		if _, err := Export(protocol.Record{StartFEN: in.StartFEN, Moves: in.Moves}); err != nil {
			t.Errorf("%q is read and cannot be written: %v", text, err)
		}
	})
}
