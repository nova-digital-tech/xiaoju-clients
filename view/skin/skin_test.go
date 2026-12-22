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
	for _, id := range []string{settings.SkinPavilion, settings.SkinQingxi} {
		if Of(id).Scene.Picture == nil {
			t.Errorf("%s has no picture of the scene", id)
		}
	}
	for _, id := range []string{"", "gone"} {
		if Of(id) != skins[settings.DefaultSkin] {
			t.Errorf("Of(%q) is not the default skin", id)
		}
	}
}

// The faded picture is as large as the picture, and shows all of it in the
// middle and none at the edges.
func TestFadedPicture(t *testing.T) {
	w, h := sceneQingxi.Size()
	if fw, fh := fadedQingxi().Size(); fw != w || fh != h {
		t.Errorf("the faded picture is %dx%d, the picture %dx%d", fw, fh, w, h)
	}
	for _, c := range []struct{ x, y, want float32 }{{0.5, 0.5, 1}, {0, 0.5, 0}, {0.5, 0, 0}, {1, 1, 0}, {0.04, 0.5, 0.5}, {0.5, 0.1, 0.18}} {
		if got := fadeAlpha(c.x, c.y); got < c.want-0.01 || got > c.want+0.01 {
			t.Errorf("at %v, %v the picture shows %.2f of itself, want %.2f", c.x, c.y, got, c.want)
		}
	}
}
