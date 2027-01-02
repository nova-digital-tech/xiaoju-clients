package page

import (
	"fmt"

	"github.com/egoist/mygo/i18n"

	"github.com/nova-digital-tech/xiaoju-clients/locales"
)

// rankName is the name of a rank of game (xiangqi, jieqi) in the current
// language; level is the server's, 1 (lowest) to 18 (product doc §10.2).
func rankName(game string, level int) string {
	key := fmt.Sprintf("rank_%s_%d", game, level)
	return i18n.Say(func(lang string) string { return locales.Catalog.Format(lang, key, nil) })
}

// rankShort is a rank's name where there is little room, as on a mode card:
// a shorter one where the language has it (English, for xiangqi), else its name.
func rankShort(game string, level int) string {
	key := fmt.Sprintf("rankShort_%s_%d", game, level)
	return i18n.Say(func(lang string) string {
		if _, _, ok := locales.Catalog.Message(lang, key); !ok {
			key = fmt.Sprintf("rank_%s_%d", game, level)
		}
		return locales.Catalog.Format(lang, key, nil)
	})
}

// rankFloors are the scores at which the ranks begin, from the lowest, the
// same for both games (product doc §10.2; spec/codes.md §8, which a test
// compares; the server decides the rank). They only place a score in its rank's bar.
var rankFloors = [...]int{0, 34, 67, 100, 167, 234, 300, 400, 500, 600, 734, 867, 1000, 1334, 1667, 2000, 2600, 3200}

// rankProgress is how far score is through the rank level, 0 to 1; 1 in the
// highest.
func rankProgress(level, score int) float32 {
	if level < 1 || level > len(rankFloors) {
		return 0
	}
	if level == len(rankFloors) {
		return 1
	}
	from, to := rankFloors[level-1], rankFloors[level]
	return min(1, max(0, float32(score-from)/float32(to-from)))
}
