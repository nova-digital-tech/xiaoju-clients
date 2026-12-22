package board

import (
	"strings"
)

// CleanFEN rewrites a xiangqi FEN of another program in the one form rules
// parses: only the board and the side needed, r for Red's turn, the letters h
// and e for the knight and the bishop. What it cannot read it leaves for rules
// to refuse.
func CleanFEN(text string) string {
	f := strings.Fields(text)
	if len(f) != 2 && len(f) != 4 && len(f) != 6 {
		return text
	}
	f = append(f, []string{"-", "-", "0", "1"}[len(f)-2:]...)
	f[0] = strings.NewReplacer("h", "n", "H", "N", "e", "b", "E", "B").Replace(f[0])
	if f[1] = strings.ToLower(f[1]); f[1] == "r" {
		f[1] = "w"
	}
	if f[5] == "0" {
		f[5] = "1" // some count the rounds from 0
	}
	return strings.Join(f, " ")
}
