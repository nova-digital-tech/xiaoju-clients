package skin

import (
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	"os"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/assets"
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
	want := map[string]bool{"bg-game-pavilion.jpg": true, "bg-game-chunxiao.jpg": true, "bg-game-chunxiao-wide.jpg": true,
		"bg-preview-pavilion.jpg": true, "bg-preview-chunxiao.jpg": true,
		"bg-low-pavilion.jpg": true, "bg-low-chunxiao.jpg": true, "bg-low-chunxiao-wide.jpg": true}
	for _, f := range files {
		if n := f.Name(); !want[n] && (strings.HasPrefix(n, "bg-") || strings.Contains(n, "backup")) {
			t.Errorf("%s is no skin's", n)
		}
	}
}

// However many ask for a picture at once, on whatever goroutines, it is
// decoded once and they all get the one bitmap.
func TestPictureAskedTogether(t *testing.T) {
	var n atomic.Int32
	decode, gate := Decode, make(chan struct{})
	Decode = func(data []byte) (*ui.Bitmap, error) { n.Add(1); <-gate; return decode(data) }
	t.Cleanup(func() { Decode = decode })
	p := &Picture{data: assets.PreviewPavilion}
	got := make([]*ui.Bitmap, 8)
	var wg sync.WaitGroup
	for i := range got {
		wg.Go(func() { got[i] = p.Bitmap() })
	}
	for n.Load() == 0 {
		runtime.Gosched()
	}
	close(gate)
	wg.Wait()
	for _, b := range got {
		if b == nil || b != got[0] {
			t.Fatalf("the askers got different bitmaps: %v", got)
		}
	}
	if n.Load() != 1 {
		t.Errorf("decoded %d times, want once", n.Load())
	}
}

// The preview of a skin is the middle of its upright scene, at three times
// the width it shows at: the same picture, far fewer pixels.
func TestPreviews(t *testing.T) {
	for name, k := range map[string]*Skin{"pavilion": pavilion(), "chunxiao": chunxiao()} {
		if k.Scene.Preview == nil {
			t.Fatalf("%s has no preview", name)
		}
		small, err := jpeg.Decode(bytes.NewReader(k.Scene.Preview.data))
		if err != nil {
			t.Fatal(err)
		}
		full, err := jpeg.Decode(bytes.NewReader(k.Scene.Picture.data))
		if err != nil {
			t.Fatal(err)
		}
		sb, fb := small.Bounds(), full.Bounds()
		if sb.Dx() != 3*theme.SkinPreviewWidth || sb.Dy()*theme.SkinPreviewWidth < sb.Dx()*theme.SkinPreviewHeight {
			t.Errorf("%s: the preview is %v, want %d wide and high enough for the frame", name, sb.Size(), 3*theme.SkinPreviewWidth)
		}
		if len(k.Scene.Preview.data) > 80<<10 {
			t.Errorf("%s: the preview takes %d bytes", name, len(k.Scene.Preview.data))
		}
		// The same places in both: a point of the preview is the point of the
		// scene at the same distance, in widths, from the middle.
		scale := float64(fb.Dx()) / float64(sb.Dx())
		for _, at := range [][2]int{{60, 100}, {180, 160}, {300, 220}, {90, 250}, {270, 70}} {
			x := fb.Min.X + int(float64(at[0])*scale)
			y := fb.Min.Y + fb.Dy()/2 + int(float64(at[1]-sb.Dy()/2)*scale)
			a, b := mean(small, at[0], at[1], 6), mean(full, x, y, int(6*scale))
			for i := range a {
				if d := a[i] - b[i]; d > 12 || d < -12 {
					t.Errorf("%s at %v: the preview is %v, the scene %v", name, at, a, b)
					break
				}
			}
		}
	}
}

// mean is the mean colour of the square of side 2r around a point.
func mean(img image.Image, x, y, r int) (c [3]int) {
	n := 0
	for dy := -r; dy < r; dy++ {
		for dx := -r; dx < r; dx++ {
			R, G, B, _ := img.At(x+dx, y+dy).RGBA()
			c[0], c[1], c[2] = c[0]+int(R>>8), c[1]+int(G>>8), c[2]+int(B>>8)
			n++
		}
	}
	return [3]int{c[0] / n, c[1] / n, c[2] / n}
}

// Ready never decodes: nil until Load has, the bitmap while it is kept. A
// decoding that fails is an error of Load, which leaves nothing behind and
// works the next time.
func TestPictureReadyAndLoad(t *testing.T) {
	n, fail, decode := 0, true, Decode
	Decode = func(data []byte) (*ui.Bitmap, error) {
		n++
		if fail {
			return nil, errors.New("not a picture")
		}
		return decode(data)
	}
	t.Cleanup(func() { Decode = decode })
	p := &Picture{data: assets.RoughPavilion}
	if p.Ready() != nil || n != 0 {
		t.Fatalf("Ready gave a picture or decoded (%d) before any Load", n)
	}
	if b, err := p.Load(); err == nil || b != nil || p.Ready() != nil {
		t.Fatalf("a decoding that fails: %v, %v, ready %v", b, err, p.Ready())
	}
	fail = false
	b, err := p.Load()
	if err != nil || b == nil || n != 2 {
		t.Fatalf("the next Load: %v, %v after %d decodings", b, err, n)
	}
	if p.Ready() != b || n != 2 {
		t.Errorf("Ready is not the bitmap kept, or decoded (%d)", n)
	}
	p.Forget()
	if p.Ready() != nil {
		t.Error("Ready after Forget")
	}
	runtime.KeepAlive(b)
}

// A rough is its scene whole at a quarter of its width.
func TestRoughs(t *testing.T) {
	for name, pair := range map[string][2]*Picture{
		"pavilion":      {pavilion().Scene.Picture, pavilion().Scene.Rough},
		"chunxiao":      {chunxiao().Scene.Picture, chunxiao().Scene.Rough},
		"chunxiao wide": {chunxiao().Scene.Wide, chunxiao().Scene.WideRough},
	} {
		if pair[1] == nil {
			t.Fatalf("%s has no rough", name)
		}
		full, err := jpeg.DecodeConfig(bytes.NewReader(pair[0].data))
		if err != nil {
			t.Fatal(err)
		}
		small, err := jpeg.Decode(bytes.NewReader(pair[1].data))
		if err != nil {
			t.Fatal(err)
		}
		sb := small.Bounds()
		if sb.Dx() != full.Width/4 || abs(sb.Dy()*full.Width-sb.Dx()*full.Height) > full.Width*2 {
			t.Errorf("%s: the rough is %v for a scene of %d×%d", name, sb.Size(), full.Width, full.Height)
		}
		if len(pair[1].data) > 48<<10 {
			t.Errorf("%s: the rough takes %d bytes", name, len(pair[1].data))
		}
		whole, _ := jpeg.Decode(bytes.NewReader(pair[0].data))
		for _, at := range [][2]int{{40, 60}, {108, 124}, {170, 200}, {60, 220}, {150, 40}} {
			a, b := mean(small, at[0], at[1], 4), mean(whole, 4*at[0], 4*at[1], 16)
			for i := range a {
				if d := a[i] - b[i]; d > 12 || d < -12 {
					t.Errorf("%s at %v: the rough is %v, the scene %v", name, at, a, b)
					break
				}
			}
		}
	}
}

func abs(x int) int { return max(x, -x) }
