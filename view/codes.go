package view

import (
	"log"
	"strings"

	"github.com/egoist/mygo/i18n"

	"github.com/nova-digital-tech/xiaoju-clients/locales"
)

// codeKey is the message of a status code or close code (api/codes.md §1,
// §4): "room-full" is code_room_full in the catalogs.
func codeKey(code string) string { return "code_" + strings.ReplaceAll(code, "-", "_") }

// codeText is the text of a code in the current language. A code this version
// does not know reads as an internal error.
func codeText(code string) string {
	key := codeKey(code)
	if _, _, ok := locales.Catalog.Message(locales.Catalog.Source(), key); !ok {
		log.Printf("view: no text for code %q", code)
		return locales.CodeInternal()
	}
	return i18n.Say(func(lang string) string { return locales.Catalog.Format(lang, key, nil) })
}

// codeTextIn is the text of a code in the language lang, as the log-in pages
// show it.
func codeTextIn(lang, code string) string {
	key := codeKey(code)
	if _, _, ok := locales.Catalog.Message(locales.Catalog.Source(), key); !ok {
		log.Printf("view: no text for code %q", code)
		return locales.In(lang).CodeInternal()
	}
	return locales.Catalog.Format(lang, key, nil)
}
