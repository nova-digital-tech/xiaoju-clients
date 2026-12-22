package skin

import (
	"os"
	"strings"
	"testing"

	"github.com/nova-digital-tech/xiaoju-clients/core/settings"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// Every skin of the core's catalogue has its own look, with the colours
// view/theme has for it.
func TestOf(t *testing.T) {
	seen := map[*Skin]string{}
	for _, c := range settings.Catalogue {
		k, ok := skins[c.ID]
		if !ok {
			t.Errorf("skin %q has no look", c.ID)
			continue
		}
		if other, ok := seen[k]; ok {
			t.Errorf("skins %q and %q share a look", c.ID, other)
		}
		seen[k] = c.ID
		if k.SkinColors == (theme.SkinColors{}) {
			t.Errorf("skin %q has no colours from view/theme", c.ID)
		}
		if Of(c.ID) != k {
			t.Errorf("Of(%q) is another skin", c.ID)
		}
	}
	for _, id := range []string{settings.SkinPavilion, settings.SkinChunxiao} {
		if Of(id).Scene.Picture == nil {
			t.Errorf("%s has no picture of the scene", id)
		}
	}
	if k := Of(settings.SkinChunxiao).Scene; k.Wide == nil || k.Wide == k.Picture {
		t.Error("海棠春晓 has no picture of its own for a wide window")
	}
	for _, id := range []string{"", "gone", "qingxi"} {
		if Of(id) != skins[settings.DefaultSkin] {
			t.Errorf("Of(%q) is not the default skin", id)
		}
	}
}

// Only the pictures of the two skins are packed.
func TestScenesPacked(t *testing.T) {
	files, err := os.ReadDir("../../assets")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"bg-game-pavilion.jpg": true, "bg-game-chunxiao.jpg": true, "bg-game-chunxiao-wide.jpg": true}
	for _, f := range files {
		if n := f.Name(); !want[n] && (strings.HasPrefix(n, "bg-") || strings.Contains(n, "backup")) {
			t.Errorf("%s is no skin's", n)
		}
	}
}
