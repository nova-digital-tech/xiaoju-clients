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
