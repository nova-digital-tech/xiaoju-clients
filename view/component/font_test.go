package component

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// glyphs gives the pixels of text in a font.
func glyphs(t *testing.T, text string, font s.Attr) []byte {
	t.Helper()
	tt := ui.NewTester(func() {
		ui.Text(text).Style(font, s.FontSize(40), s.TextColor(theme.Ink))
	}, 80, 80)
	defer tt.Close()
	return tt.Image().Pix
}

// A character in the subset is drawn with the packaged font, in each of its
// weights; one outside it is not drawn as a box.
func TestPackagedFonts(t *testing.T) {
	in, out := "帥", [2]string{"龘", "譜"}
	for _, f := range []theme.Family{theme.FamilyKai, theme.FamilySong} {
		font := Font(f)
		if bytes.Equal(glyphs(t, in, font), glyphs(t, in, s.Of())) {
			t.Errorf("%s: %s is drawn with the system's font", f, in)
		}
		if bytes.Equal(glyphs(t, in, font), glyphs(t, in, s.Of(font, s.FontWeight(s.Medium)))) {
			t.Errorf("%s: %s looks the same in weight 500 as in 400", f, in)
		}
		// A box would be the same for every missing character.
		if bytes.Equal(glyphs(t, out[0], font), glyphs(t, out[1], font)) {
			t.Errorf("%s: %s and %s are drawn as boxes", f, out[0], out[1])
		}
	}
	if bytes.Equal(glyphs(t, in, Font(theme.FamilyKai)), glyphs(t, in, Font(theme.FamilySong))) {
		t.Error("楷体 and 宋体 look the same")
	}
}
