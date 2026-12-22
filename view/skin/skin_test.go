package skin

import (
	"os"
	"runtime"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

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

// Building the skins decodes nothing. A picture is decoded as it first shows,
// once for as long as something keeps it, and again after nothing did.
func TestPicture(t *testing.T) {
	n, decode := 0, Decode
	Decode = func(data []byte) (*ui.Bitmap, error) { n++; return decode(data) }
	t.Cleanup(func() { Decode = decode })
	scenes := []Scene{pavilion().Scene, chunxiao().Scene}
	if n != 0 {
		t.Fatalf("building the skins decoded %d pictures", n)
	}
	for _, p := range []*Picture{scenes[0].Picture, scenes[1].Picture, scenes[1].Wide} {
		n = 0
		b := p.Bitmap()
		w, h := b.Size()
		runtime.GC()
		if p.Bitmap() != b || n != 1 {
			t.Fatalf("%d×%d: decoded %d times while it was kept", w, h, n)
		}
		runtime.KeepAlive(b)
		b = nil
		runtime.GC()
		if p.decoded.Value() != nil {
			t.Fatalf("%d×%d: still in memory with nothing keeping it", w, h)
		}
		if w2, h2 := p.Bitmap().Size(); n != 2 || w2 != w || h2 != h {
			t.Errorf("decoded %d times to %d×%d, want twice to %d×%d", n, w2, h2, w, h)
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
