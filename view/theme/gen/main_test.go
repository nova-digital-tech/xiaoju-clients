package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

// The committed tokens_gen.go must be what tokens.json generates.
func TestGeneratedFileIsUpToDate(t *testing.T) {
	src, err := os.ReadFile("../tokens.json")
	if err != nil {
		t.Fatal(err)
	}
	want, err := generate(src)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile("../tokens_gen.go")
	if !bytes.Equal(got, want) {
		t.Fatal("tokens_gen.go is out of date: run `go generate ./view/theme`")
	}
}

func TestGenerate(t *testing.T) {
	const themes = `"themes":[{"id":"a","name":"A"},{"id":"b","name":"B"}]`
	// Values that would compile but be wrong at run time must be refused.
	for name, in := range map[string]string{
		"colour not hex":      `{"color":{` + themes + `,"tokens":[{"name":"ink","value":"rgb(0,0,0)"}]}}`,
		"missing skin value":  `{"color":{` + themes + `,"tokens":[{"name":"ink","value":{"b":"#000000"}}]}}`,
		"weight not a number": `{"type":{"groups":[{"name":"g","family":"vs","styles":[{"name":"vs-22","fontSize":"22px","lineHeight":"30px","fontWeight":"bold"}]}]}}`,
		"unitless length":     `{"spacing":{"tokens":[{"name":"space-4","value":"4"}]}}`,
	} {
		if _, err := generate([]byte(in)); err == nil {
			t.Errorf("%s: no error", name)
		}
	}

	out, err := generate([]byte(`{"color":{` + themes + `,"tokens":[
		{"name":"ink-muted","value":"#55686180","usage":"u1\nline two"},
		{"name":"azure","value":{"a":"#4f7f86","b":"#3f7f86"}}]},
		"type":{"families":{"vs":"Georgia"},"groups":[{"name":"g","family":"vs","styles":[{"name":"vs-22","fontSize":"22px","lineHeight":"30px","fontWeight":400,"fontStyle":"italic"}]}]},
		"spacing":{"tokens":[{"name":"space-4","value":"4px"}]},
		"radius":{"tokens":[{"name":"radius-sm","value":"4px"}]},
		"shadow":{"tokens":[{"name":"shadow-piece","value":"0 2.4px 2.4px #3b2a1647"}]}}`))
	if err != nil {
		t.Fatal(err)
	}
	// The Design System page spells the same content in its own way when it
	// saves: a value that is the same in every skin names only the first skin,
	// and a font weight is a string. Both spellings must give the same file.
	page, err := generate([]byte(`{"color":{` + themes + `,"tokens":[
		{"name":"ink-muted","value":{"a":"#55686180"},"usage":"u1\nline two"},
		{"name":"azure","value":{"a":"#4f7f86","b":"#3f7f86"}}]},
		"type":{"families":{"vs":"Georgia"},"groups":[{"name":"g","family":"vs","styles":[{"name":"vs-22","fontSize":"22px","lineHeight":"30px","fontWeight":"400","fontStyle":"italic","letterSpacing":"0"}]}]},
		"spacing":{"tokens":[{"name":"space-4","value":{"a":"4px"}}]},
		"radius":{"tokens":[{"name":"radius-sm","value":{"a":"4px"}}]},
		"shadow":{"tokens":[{"name":"shadow-piece","value":{"a":"0 2.4px 2.4px #3b2a1647"}}]}}`))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(page, out) {
		t.Error("the page's spelling gives a different file")
	}
	// gofmt aligns a block, so compare with runs of spaces collapsed.
	got := strings.Join(strings.Fields(string(out)), " ")
	for _, want := range []string{
		`// u1 line two InkMuted = style.Hex("#55686180")`,
		`"b": { Azure: style.Hex("#3f7f86"), },`,
		`FamilyVs Family = "vs"`,
		`Vs22 = TextStyle{Family: "vs", Size: 22, LineHeight: 30, Weight: 400, Italic: true}`,
		`Space4 = 4`,
		`RadiusSm = 4`,
		`ShadowPiece = style.BoxShadow{X: 0, Y: 2.4, Blur: 2.4, Color: style.Hex("#3b2a1647")}`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("output lacks %q", want)
		}
	}
}
