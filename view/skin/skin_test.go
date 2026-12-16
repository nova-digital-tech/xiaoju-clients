package skin

import (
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
	if Of(settings.SkinPavilion).Scene.Picture == nil {
		t.Error("山亭夜弈 has no picture of the scene")
	}
	for _, id := range []string{"", "gone"} {
		if Of(id) != skins[settings.DefaultSkin] {
			t.Errorf("Of(%q) is not the default skin", id)
		}
	}
}
