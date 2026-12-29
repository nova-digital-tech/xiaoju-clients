package page

import (
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/nova-digital-tech/xiaoju-core/rules"
)

// codesSection returns section n of spec/codes.md, the server's lists of codes.
func codesSection(t *testing.T, n int) string {
	t.Helper()
	doc, err := os.ReadFile("../../spec/codes.md")
	if err != nil {
		t.Fatal(err)
	}
	_, part, _ := strings.Cut(string(doc), "\n## "+strconv.Itoa(n)+". ")
	part, _, _ = strings.Cut(part, "\n## ")
	return part
}

// Every reason a game can end for has its text, and no text is for a reason that is gone.
func TestReasonsMatchCodes(t *testing.T) {
	listed := map[rules.Reason]bool{}
	for _, m := range regexp.MustCompile("(?m)^\\| `([a-z-]+)`").FindAllStringSubmatch(codesSection(t, 2), -1) {
		listed[rules.Reason(m[1])] = true
		if reasons[rules.Reason(m[1])] == nil {
			t.Errorf("no text for the end reason %s", m[1])
		}
	}
	for r := range reasons {
		if !listed[r] {
			t.Errorf("the end reason %s is not in codes.md", r)
		}
	}
}

// The ranks begin where the server's do, in both games.
func TestRankFloorsMatchCodes(t *testing.T) {
	rows := regexp.MustCompile(`(?m)^\| (\d+) \| (\d+) \| (\d+) \|$`).FindAllStringSubmatch(codesSection(t, 8), -1)
	if len(rows) != len(rankFloors) {
		t.Fatalf("codes.md has %d ranks, the client %d", len(rows), len(rankFloors))
	}
	for i, floor := range rankFloors {
		want := strconv.Itoa(floor)
		if r := rows[i]; r[1] != strconv.Itoa(i+1) || r[2] != want || r[3] != want {
			t.Errorf("rank %d begins at %s in the client, codes.md has %q", i+1, want, r[0])
		}
	}
}
