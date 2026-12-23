package record

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// tagStart is what the line of a tag starts with, even one written wrongly.
var tagStart = regexp.MustCompile(`(?m)^[ \t]*\[\s*\w+\s+"`)

// split cuts the text of a file into its games. A game starts at a tag after
// moves or a result, at a block of tags that has one of those before it again,
// or at round 1 after a result. Whatever else is not clear stays in one piece,
// for the reader to refuse: no game is lost without a word. A comment or a
// variation left open ends at the next tag line, so that it spoils its own
// game alone.
func split(text string) (games []string) {
	var (
		start  int             // of the game
		played bool            // past its tags
		ended  bool            // past its result
		tags   map[string]bool // since start
		block  int             // where the last tags without a blank line between them start
		inside map[string]bool // the tags since block
	)
	cut := func(at int) {
		if strings.TrimSpace(text[start:at]) != "" {
			games = append(games, text[start:at])
		}
		start, played, ended = at, false, false
		tags, block, inside = map[string]bool{}, at, map[string]bool{}
	}
	cut(0)
	var lines []int // where the tag lines start
	for _, m := range tagStart.FindAllStringIndex(text, -1) {
		lines = append(lines, m[0]+strings.IndexByte(text[m[0]:], '['))
	}
	at := 0
	for {
		rest := strings.TrimLeftFunc(text[at:], unicode.IsSpace)
		blank := strings.Count(text[at:len(text)-len(rest)], "\n") > 1
		at = len(text) - len(rest)
		if rest == "" {
			break
		}
		switch rest[0] {
		case '[':
			m := tagLine.FindStringSubmatch(rest)
			if _, line := slices.BinarySearch(lines, at); m == nil && !line {
				at++
				continue
			}
			if played {
				cut(at)
			}
			if m == nil { // a broken tag: the rest of its line is no move
				at += lineEnd(rest)
				continue
			}
			if blank {
				block, inside = at, map[string]bool{}
			}
			if tags[m[1]] && !inside[m[1]] && block > start {
				again := inside
				cut(block)
				for name := range again {
					tags[name], inside[name] = true, true
				}
			}
			tags[m[1]], inside[m[1]] = true, true
			at += len(m[0])
		case '{', '(':
			end, open := closing(text, at, lines)
			if open {
				cut(end)
			}
			at = end
		case ';':
			at += lineEnd(rest)
		case '}', ')', ']':
			at++
		case '$':
			at++
			at += len(text[at:]) - len(strings.TrimLeft(text[at:], "0123456789"))
		default:
			if m := roundStart.FindStringSubmatch(rest); ended && m != nil && strings.TrimLeft(m[1], "0") == "1" {
				cut(at)
			}
			n := strings.IndexFunc(rest, func(r rune) bool { return unicode.IsSpace(r) || strings.ContainsRune("[]{}();$", r) })
			if n < 0 {
				n = len(rest)
			}
			played = true
			switch strings.Map(narrow, rest[:n]) {
			case "1-0", "0-1", "1/2-1/2", "*":
				ended = true
			}
			at += n
		}
	}
	cut(len(text))
	if len(games) == 0 {
		return []string{text}
	}
	return games
}

func lineEnd(text string) int {
	if n := strings.IndexByte(text, '\n'); n >= 0 {
		return n
	}
	return len(text)
}

// closing is where the comment or variation that starts at at ends. For one
// left open it is the next tag line, or the end of the text, and open is true.
// A comment that has another one's start and a tag line before its end was
// left open as well: that end is the other one's.
func closing(text string, at int, lines []int) (end int, open bool) {
	after := func(at int) int {
		if i, _ := slices.BinarySearch(lines, at); i < len(lines) {
			return lines[i]
		}
		return len(text)
	}
	depth := 0
	next := after(at)
	for i := at; i < next; {
		switch text[i] {
		case '{':
			n := strings.IndexByte(text[i:], '}')
			if n < 0 {
				return next, true
			}
			if next < i+n {
				if strings.IndexByte(text[next:i+n], '{') >= 0 {
					return next, true
				}
				next = after(i + n)
			}
			i += n + 1
		case ';':
			i += lineEnd(text[i:])
		case '(':
			depth++
			i++
		case ')':
			depth--
			i++
		default:
			i++
		}
		if depth == 0 {
			return i, false
		}
	}
	return next, true
}
