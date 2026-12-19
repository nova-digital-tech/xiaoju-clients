package scripts

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The packaged fonts, as assets/assets.go embeds them.
var packaged = []string{"NotoSerifSC-subset.ttf", "XJKai-Regular-subset.ttf", "XJKai-Medium-subset.ttf"}

// uncovered lists, for each packaged font, the characters of the repository
// at root that it has no glyph for.
func uncovered(t *testing.T, root string) map[string]string {
	t.Helper()
	chars, err := Charset(root)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, name := range packaged {
		data, err := os.ReadFile(filepath.Join("..", "assets", "fonts", name))
		if err != nil {
			t.Fatal(err)
		}
		glyphs, err := Glyphs(data)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		for _, r := range chars {
			if _, ok := glyphs[r]; !ok {
				out[name] += string(r)
			}
		}
	}
	return out
}

func TestFontsHoldTheCatalogs(t *testing.T) {
	for name, missing := range uncovered(t, "..") {
		t.Errorf("%s has no glyph for %q: build the fonts again with go run scripts/font_subset.go", name, missing)
	}
}

// A character planted in a catalog is reported for every font.
func TestFontsReportAPlantedCharacter(t *testing.T) {
	root := t.TempDir()
	for _, dir := range []string{"locales", "view"} {
		if err := os.CopyFS(filepath.Join(root, dir), os.DirFS(filepath.Join("..", dir))); err != nil {
			t.Fatal(err)
		}
	}
	path := filepath.Join(root, "locales", "zh-Hant.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	planted := strings.Replace(string(data), "{", `{"planted": "龘",`, 1)
	if err := os.WriteFile(path, []byte(planted), 0o644); err != nil {
		t.Fatal(err)
	}
	got := uncovered(t, root)
	for _, name := range packaged {
		if got[name] != "龘" {
			t.Errorf("%s: uncovered %q, want the planted 龘", name, got[name])
		}
	}
}

// The board's characters come from the UI's string literals, and every
// catalog is read.
func TestCharset(t *testing.T) {
	chars, err := Charset("..")
	if err != nil {
		t.Fatal(err)
	}
	set := string(chars)
	for _, r := range "帥將砲卒楚河漢界九一0~遊" {
		if !strings.ContainsRune(set, r) {
			t.Errorf("Charset lacks %q", r)
		}
	}
}

func TestSubsetKeepsOnlyTheChars(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "assets", "fonts", "XJKai-Regular-subset.ttf"))
	if err != nil {
		t.Fatal(err)
	}
	out, missing, err := Subset(data, []rune("帥A龘"), "XJ Kai", "Test Kai")
	if err != nil {
		t.Fatal(err)
	}
	if string(missing) != "龘" {
		t.Errorf("missing %q, want 龘", string(missing))
	}
	glyphs, err := Glyphs(out)
	if err != nil {
		t.Fatal(err)
	}
	if len(glyphs) != 2 || glyphs['帥'] == 0 || glyphs['A'] == 0 {
		t.Errorf("glyphs %v, want 帥 and A", glyphs)
	}
	if !strings.Contains(string(out), "\x00T\x00e\x00s\x00t") {
		t.Error("the name table was not renamed")
	}
	if len(out) >= len(data)/10 {
		t.Errorf("subset of 2 chars is %d bytes", len(out))
	}
}

// A char beyond the BMP keeps its glyph: the fixture is a packaged font whose
// cmap maps U+1F100 to the glyph of 帥.
func TestSubsetKeepsSupplementaryChars(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "assets", "fonts", "XJKai-Regular-subset.ttf"))
	if err != nil {
		t.Fatal(err)
	}
	tabs, err := tables(data)
	if err != nil {
		t.Fatal(err)
	}
	cmap, err := readCmap(tabs["cmap"])
	if err != nil {
		t.Fatal(err)
	}
	const far = rune(0x1f100)
	g := cmap['帥']
	fixture := map[string][]byte{}
	for k, v := range tabs {
		fixture[k] = v
	}
	fixture["cmap"] = writeCmap([]rune{'帥', far}, map[rune]int{'帥': g, far: g}, map[int]int{g: g})
	out, missing, err := Subset(writeFont(fixture), []rune{'帥', far})
	if err != nil || len(missing) > 0 {
		t.Fatalf("missing %q, %v", string(missing), err)
	}
	glyphs, err := Glyphs(out)
	if err != nil {
		t.Fatal(err)
	}
	if glyphs[far] == 0 || glyphs[far] != glyphs['帥'] {
		t.Errorf("glyphs %v, want U+1F100 on the glyph of 帥", glyphs)
	}
}
