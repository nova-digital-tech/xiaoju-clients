package view

import (
	"bytes"
	"runtime"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/assets"
	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/settings"
	"github.com/nova-digital-tech/xiaoju-clients/view/page"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
)

// What is drawn from the current skin is drawn again in the other's colours
// when the core's skin id changes.
func TestSkinChange(t *testing.T) {
	f := &fakeCore{}
	a := New(f)
	tt := ui.NewTester(func() {
		a.attach(ui.Current())
		// The upper half takes the colour in a style, the lower half paints it.
		ui.Box().Style(s.Size(s.Fill, s.Px(20)), s.Dynamic(func() s.Attr { return s.Background(a.Skin.Get().PieceRed) }))
		var board ui.Element
		ui.Box().Ref(&board).Style(s.Size(s.Fill, s.Px(20))).Draw(func(p *ui.Painter, r ui.Rect) {
			p.Fill(r, a.Skin.Peek().PieceRed, 0)
		})
		ui.Effect(func() {
			a.Skin.Get()
			board.Repaint()
		})
	}, 40, 40)
	defer tt.Close()
	check := func(id string) {
		t.Helper()
		tt.Frame()
		want := skin.Of(id).PieceRed
		for _, y := range []int{10, 30} {
			if got := tt.Image().RGBAAt(20, y); got.R != want.R || got.G != want.G || got.B != want.B {
				t.Errorf("skin %q at %d: drawn %v, want %v", id, y, got, want)
			}
		}
	}
	check(settings.DefaultSkin)
	for _, id := range []string{settings.SkinChunxiao, settings.SkinPavilion} {
		f.l.Snapshot(settings.Snapshot{Skin: id})
		check(id)
	}
}

// watchScenes lets go of every scene and gives those decoded since it was last
// asked.
func watchScenes(t *testing.T) func() []string {
	t.Helper()
	var got []string
	decode := skin.Decode
	skin.Decode = func(data []byte) (*ui.Bitmap, error) {
		for name, d := range map[string][]byte{"pavilion": assets.ScenePavilion, "chunxiao": assets.SceneChunxiao, "chunxiao wide": assets.SceneChunxiaoWide} {
			if &d[0] == &data[0] {
				got = append(got, name)
			}
		}
		return decode(data)
	}
	t.Cleanup(func() { skin.Decode = decode })
	page.ForgetScenes()
	runtime.GC()
	return func() []string {
		out := got
		got = nil
		slices.Sort(out)
		return out
	}
}

// A scene is decoded when a game first shows it, and not again while the game
// draws, its window is resized or the user comes back for another; what is let
// go of comes back as it was.
func TestScenesOnDemand(t *testing.T) {
	decoded := watchScenes(t)
	want := func(when string, names ...string) {
		t.Helper()
		if got := decoded(); !slices.Equal(got, names) {
			t.Errorf("%s: decoded %q, want %q", when, got, names)
		}
	}
	g := onlineGame()
	f, a, tt := start(t)
	publishSettings(f, tt, settings.Snapshot{Skin: settings.SkinPavilion})
	notify(f, tt, core.Navigate{To: core.PageHome})
	notify(f, tt, core.Navigate{To: core.PageMode, Arg: g.Game + "/" + g.Mode})
	want("before a game")

	open := func() {
		t.Helper()
		publishOnline(f, tt, g)
		notify(f, tt, core.Navigate{To: core.PageGame, Arg: g.GameID})
		tt.Advance(time.Second)
		wantPath(t, a, "/game/"+g.GameID)
	}
	resize := func(w, h float32) {
		tt.Resize(w, h)
		tt.Frame()
		tt.Frame()
		runtime.GC()
	}
	use := func(id string) {
		publishSettings(f, tt, settings.Snapshot{Skin: id})
		tt.Frame()
		runtime.GC()
	}
	open()
	want("a game", "pavilion")
	for range 60 {
		tt.Advance(100 * time.Millisecond)
		tt.Image()
	}
	const w, h = 360, 700 // the window of start
	resize(1280, 800)
	resize(640, 820)
	resize(w, h)
	want("the same skin in every layout")
	tt.Advance(time.Second)
	before := bytes.Clone(tt.Image().Pix)

	use(settings.SkinChunxiao)
	want("the other skin", "chunxiao")
	resize(1280, 800)
	want("a wide window", "chunxiao wide")
	for range 5 {
		resize(640, 820)
		resize(1280, 800)
	}
	want("back and forth over the breakpoint")

	resize(w, h)
	use(settings.SkinPavilion)
	want("the skin let go of", "pavilion")
	tt.Advance(time.Second)
	if !bytes.Equal(tt.Image().Pix, before) {
		t.Error("the scene that came back is drawn otherwise")
	}

	leave := func() {
		notify(f, tt, core.Navigate{To: core.PageMode, Arg: g.Game + "/" + g.Mode})
		for range 5 {
			tt.Advance(time.Second)
			tt.Image()
			runtime.GC()
		}
	}
	leave()
	open()
	want("the next game")
	leave()
	page.ForgetScenes()
	runtime.GC()
	open()
	want("the next game after a memory warning", "pavilion")
}

// The settings show the upright scene of each skin, and nothing else is decoded.
func TestScenesOfPreviews(t *testing.T) {
	decoded := watchScenes(t)
	f, a, tt := openPage(t, core.PageSettings, signedIn(ratedMe("小橘", "f")))
	publishSettings(f, tt, settings.Snapshot{Skin: settings.SkinPavilion})
	both := []string{"chunxiao", "pavilion"}
	for i := range 10 {
		tt.Advance(100 * time.Millisecond)
		tt.Resize(500+float32(i), 900)
		tt.Frame()
		tt.Image()
		runtime.GC()
	}
	publishSettings(f, tt, settings.Snapshot{Skin: settings.SkinChunxiao, Coordinates: true})
	runtime.GC()
	tt.Advance(time.Second)
	if got := decoded(); !slices.Equal(got, both) {
		t.Errorf("decoded %q, want each skin's upright scene once", got)
	}

	// The router keeps the page left, but not its pictures.
	a.Router.Back()
	for range 5 {
		tt.Advance(time.Second)
		tt.Image()
		runtime.GC()
	}
	a.Router.Forward()
	tt.Advance(time.Second)
	if got := decoded(); !slices.Equal(got, both) {
		t.Errorf("back on the settings: decoded %q, want both again", got)
	}
}
