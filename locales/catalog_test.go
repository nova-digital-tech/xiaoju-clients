package locales

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"
)

// The three catalogs have the same messages: mygo i18n check only warns of a
// missing one, which then shows in the source language.
func TestCatalogsHaveTheSameKeys(t *testing.T) {
	langs := []string{"zh-Hans", "en", "zh-Hant"}
	msgs := map[string]map[string]string{}
	for _, lang := range langs {
		b, err := os.ReadFile(lang + ".json")
		if err != nil {
			t.Fatal(err)
		}
		var all map[string]any
		if err := json.Unmarshal(b, &all); err != nil {
			t.Fatalf("%s: %v", lang, err)
		}
		msgs[lang] = map[string]string{}
		for k, v := range all {
			if !strings.HasPrefix(k, "@") {
				s, _ := v.(string)
				msgs[lang][k] = s
			}
		}
	}
	for _, a := range langs {
		for _, b := range langs {
			for k := range msgs[a] {
				if _, ok := msgs[b][k]; !ok {
					t.Errorf("%s.json lacks %q, which %s.json has", b, k, a)
				}
			}
		}
		for k, v := range msgs[a] {
			if strings.TrimSpace(v) == "" {
				t.Errorf("%s.json: %q is empty", a, k)
			}
		}
	}
	// The English copy names Chinese terms in English; only the rules of
	// jieqi and the board keep Chinese, and they are drawn, not in the catalog.
	han := regexp.MustCompile(`\p{Han}`)
	for k, v := range msgs["en"] {
		if han.MatchString(v) {
			t.Errorf("en.json: %q has Chinese: %q", k, v)
		}
	}
}
