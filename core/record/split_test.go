package record

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"golang.org/x/text/encoding/simplifiedchinese"
)

// Each game of a file is read by itself: what is wrong with one says so there,
// and takes none of the others with it.
func TestImportMany(t *testing.T) {
	const (
		ending = "[FEN \"4k4/9/9/9/9/9/4R4/9/9/4K4 b - - 0 1\"]\n"
		a      = "[Event \"甲\"]\n\n1. 炮二平五 马8进7 1-0\n"
		b      = "[Event \"乙\"]\n\n1. 马二进三 *\n"
	)
	for name, c := range map[string]struct {
		text string
		want string // each game's name and number of moves, or its error
	}{
		"two":                      {a + "\n" + b, "甲2 乙1"},
		"no blank line, crlf":      {strings.ReplaceAll(a+b, "\n", "\r\n"), "甲2 乙1"},
		"no result":                {"[Event \"甲\"]\n1. 炮二平五\n" + b, "甲1 乙1"},
		"no tags":                  {"1. 炮二平五 马8进7 1-0\n1. 马二进三 *\n\n1. 兵七进一", "2 1 1"},
		"no moves, a result":       {"[Event \"甲\"]\n" + ending + "*\n" + "[Event \"乙\"]\n" + ending + "*", "甲0 乙0"},
		"no moves, no result":      {"[Event \"甲\"]\n" + ending + "\n[Event \"乙\"]\n" + ending, "甲0 乙0"},
		"a tag the first lacks":    {"[Event \"甲\"]\n" + ending + "\n[Site \"x\"]\n[Event \"乙\"]\n" + ending + "\n" + a, "甲0 乙0 甲2"},
		"blank lines among tags":   {"[Event \"甲\"]\n\n[Red \"x\"]\n\n1. 炮二平五\n" + b, "甲1 乙1"},
		"a bare tag twice":         {"[Event \"甲\"]\n[Event \"丙\"]\n1. 炮二平五 *\n" + b, "甲!many 乙1"},
		"moves after the result":   {"[Event \"甲\"]\n1. 炮二平五 1-0 马8进7\n" + b, "甲!many 乙1"},
		"an illegal move":          {"[Event \"甲\"]\n1. 帅五进二 *\n" + b, "甲!move 乙1"},
		"another game":             {"[Game \"Chess\"]\n[Event \"甲\"]\n1. e4 e5 1-0\n" + b, "甲!game 乙1"},
		"a tag in a comment":       {"[Event \"甲\"]\n{见 [Event \"丙\"]\n1. 帅} 1. 炮二平五 {\n[Event \"丁\"]\n} 马8进7\n" + b, "甲2 乙1"},
		"a result in a comment":    {"[Event \"甲\"]\n1. 炮二平五 {1-0 1. 马二进三} (1. 兵七进一 1-0 1. 兵三进一) 马8进7 *\n" + b, "甲2 乙1"},
		"a comment left open":      {"[Event \"甲\"]\n1. 炮二平五 {好\n" + b + a, "甲!syntax 乙1 甲2"},
		"open, others closed":      {"[Event \"甲\"]\n1. 炮二平五 {好\n[Event \"丙\"]\n1. 炮二平五 {好} *\n" + b, "甲!syntax 丙1 乙1"},
		"a variation left open":    {"[Event \"甲\"]\n1. 炮二平五 (1. 马二进三 {好}\n" + b, "甲!syntax 乙1"},
		"a broken tag":             {a + "[Event \"丙]\n[Red \"x\"]\n1. 炮二平五 *\n" + b, "甲2 !syntax 乙1"},
		"a stray bracket":          {"[Event \"甲\"]\n1. 炮二平五 ) *\n" + b, "甲!syntax 乙1"},
		"the last one left open":   {b + "[Event \"甲\"]\n1. 炮二平五 {好", "乙1 甲!syntax"},
		"a line comment and marks": {"[Event \"甲\"]\n1. 炮二平五 $1 ; 1-0 1. 帅\n马8进7 1-0 $4 {完}\n" + b, "甲2 乙1"},
	} {
		games, err := Import("局.pgn", []byte(c.text))
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		var got []string
		for _, g := range games {
			var e *ImportError
			if errors.As(g.Err, &e) {
				got = append(got, g.Name+"!"+string(e.Code))
			} else {
				got = append(got, fmt.Sprint(g.Name, len(g.Moves)))
			}
		}
		if s := strings.Join(got, " "); s != c.want {
			t.Errorf("%s: %s, want %s", name, s, c.want)
		}
	}
	gb, err := simplifiedchinese.GB18030.NewEncoder().String(a + b)
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{gb, "\ufeff" + a + b} {
		if games, err := Import("局.pgn", []byte(text)); err != nil || len(games) != 2 || games[1].Name != "乙" || games[1].Err != nil {
			t.Errorf("an encoding: %+v, %v", games, err)
		}
	}
}

// However the file is broken, every character is in one of the games, in order.
func FuzzSplit(f *testing.F) {
	f.Add("[A \"x\"]\n1. 炮 {a (b\n[A \"y\"]\n( ; } * 1. x")
	f.Fuzz(func(t *testing.T, text string) {
		keep := func(s string) string { return strings.Join(strings.Fields(s), "") }
		if got := keep(strings.Join(split(text), " ")); got != keep(text) {
			t.Errorf("%q became %q", text, got)
		}
	})
}

// The largest file, of games or of what is none, is read in seconds.
func TestImportLarge(t *testing.T) {
	one := "[Event \"甲\"]\n1. 炮二平五 马8进7 2. 马二进三 车9平8 3. 车一平二 炮8进4 4. 兵三进一 炮2平5 5. 兵七进一 马2进3 6. 马八进七 车1平2 7. 车九平八 车2进4 1-0\n\n"
	for name, text := range map[string]string{
		"games":    strings.Repeat(one, MaxImport/len(one)),
		"comments": strings.Repeat("{a}(b)", MaxImport/6),
		"open":     strings.Repeat("(", MaxImport),
		"brackets": strings.Repeat("[", MaxImport),
	} {
		from := time.Now()
		games, err := Import("a.pgn", []byte(text))
		if err != nil {
			t.Fatal(err)
		}
		took := time.Since(from)
		t.Logf("%s: %d games in %v", name, len(games), took)
		if took > 20*time.Second || name == "games" && slices.ContainsFunc(games, func(g *Imported) bool { return g.Err != nil }) {
			t.Errorf("%s: %d games in %v", name, len(games), took)
		}
	}
}
