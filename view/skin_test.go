package view

import (
	"bytes"
	"runtime"
	"slices"
	"sync"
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
	var mu sync.Mutex // a scene may be decoded away from the main thread
	var got []string
	decode := skin.Decode
	skin.Decode = func(data []byte) (*ui.Bitmap, error) {
		for name, d := range map[string][]byte{"pavilion": assets.ScenePavilion, "chunxiao": assets.SceneChunxiao, "chunxiao wide": assets.SceneChunxiaoWide,
			"pavilion preview": assets.PreviewPavilion, "chunxiao preview": assets.PreviewChunxiao,
			"pavilion rough": assets.RoughPavilion, "chunxiao rough": assets.RoughChunxiao, "chunxiao wide rough": assets.RoughChunxiaoWide} {
			if &d[0] == &data[0] {
				mu.Lock()
				got = append(got, name)
				mu.Unlock()
			}
		}
		return decode(data)
	}
	t.Cleanup(func() { skin.Decode = decode })
	// A scene still being decoded for a window of an earlier test, which is
	// gone, would be this test's too: wait for it, then let go of everything.
	for range 5000 {
		if page.ForgetScenes(); !page.ScenesPreparing() {
			break
		}
		time.Sleep(time.Millisecond)
	}
	runtime.GC()
	runtime.GC()
	// What a window of an earlier test still keeps is forgotten too.
	for _, id := range []string{settings.SkinPavilion, settings.SkinChunxiao} {
		sc := skin.Of(id).Scene
		for _, p := range []*skin.Picture{sc.Picture, sc.Wide, sc.Preview, sc.Rough, sc.WideRough} {
			if p != nil {
				p.Forget()
			}
		}
	}
	mu.Lock()
	got = nil
	mu.Unlock()
	return func() []string {
		mu.Lock()
		defer mu.Unlock()
		out := got
		got = nil
		slices.Sort(out)
		return out
	}
}

// sceneAlone takes the rough of a scene out of what was decoded. A game opened
// from another page has its scene asked for as the page changes, before it
// first draws: it draws the rough if the scene is not there by then, and the
// scene from its first frame if a slow machine gave the decoder that long.
// Both are right; TestBoardPagesNeverWaitForTheScene holds the decoder and
// looks at the rough.
func sceneAlone(decoded []string, scene string) []string {
	return slices.DeleteFunc(decoded, func(name string) bool { return name == scene+" rough" })
}

// prepared waits until no scene is being decoded for a game to come, and what
// was decoded is kept.
func prepared(t *testing.T, tt *ui.Tester) {
	t.Helper()
	for range 5000 {
		tt.Frame() // runs what the decoder posted
		if !page.ScenesPreparing() {
			tt.Frame() // posted between the frame and the look
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("a scene is still being prepared after five seconds")
}

// A scene is decoded once for the home page at rest, away from the main
// thread, and not again while a game draws, its window is resized or the user
// comes back for another. A picture not there when a page first draws shows as
// its rough for those frames and is decoded meanwhile; what is let go of comes
// back as it was.
func TestScenesOnDemand(t *testing.T) {
	decoded := watchScenes(t)
	want := func(when string, names ...string) {
		t.Helper()
		prepared(t, tt0)
		slices.Sort(names)
		if got := decoded(); !slices.Equal(got, names) {
			t.Errorf("%s: decoded %q, want %q", when, got, names)
		}
	}
	g := onlineGame()
	f, a, tt := start(t)
	tt0 = tt
	publishSettings(f, tt, settings.Snapshot{Skin: settings.SkinPavilion})
	arrive(f, tt, core.PageHome)
	want("the home page as it comes in")
	tt.Advance(homeRest)
	want("the home page at rest", "pavilion")
	notify(f, tt, core.Navigate{To: core.PageMode, Arg: g.Game + "/" + g.Mode})
	want("on the page a game is opened from")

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
	want("a game, its scene prepared")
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
	want("the other skin", "chunxiao", "chunxiao rough")
	resize(1280, 800)
	want("a wide window", "chunxiao wide", "chunxiao wide rough")
	for range 5 {
		resize(640, 820)
		resize(1280, 800)
	}
	resize(1728, 1080) // as full screen
	want("back and forth over the breakpoint, and larger")

	resize(w, h)
	use(settings.SkinPavilion)
	want("the skin let go of", "pavilion", "pavilion rough")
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
	ReleaseMemory()
	runtime.GC()
	runtime.GC()
	open()
	prepared(t, tt)
	if got := sceneAlone(decoded(), "pavilion"); !slices.Equal(got, []string{"pavilion"}) {
		t.Errorf("the next game after a memory warning: decoded %q, want the scene once", got)
	}
	tt.Advance(time.Second)
	if !bytes.Equal(tt.Image().Pix, before) {
		t.Error("the scene after a memory warning is drawn otherwise")
	}
}

// tt0 is the window whose frames take the pictures decoded, for want above.
var tt0 *ui.Tester

// The settings show the small preview of each skin, decoded once each, and no
// scene of a game.
func TestScenesOfPreviews(t *testing.T) {
	decoded := watchScenes(t)
	f, a, tt := openPage(t, core.PageSettings, signedIn(ratedMe("小橘", "f")))
	publishSettings(f, tt, settings.Snapshot{Skin: settings.SkinPavilion})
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
	// The scene of the skin in use was decoded on the home page, on the way
	// here; the settings themselves decode the two previews and no scene.
	prepared(t, tt)
	if got := decoded(); !slices.Equal(got, []string{"chunxiao preview", "pavilion", "pavilion preview"}) {
		t.Errorf("decoded %q, want each skin's preview once and no scene but the home page's", got)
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
	prepared(t, tt)
	// The home page, back there, prepared the scene of the skin now chosen.
	if got := decoded(); !slices.Equal(got, []string{"chunxiao", "chunxiao preview", "pavilion preview"}) {
		t.Errorf("back on the settings: decoded %q, want both previews again", got)
	}

	// Short of memory with the previews on screen: they stay as they are drawn,
	// and nothing is decoded for them.
	shown := bytes.Clone(tt.Image().Pix)
	ReleaseMemory()
	runtime.GC()
	tt.Advance(time.Second)
	if !bytes.Equal(tt.Image().Pix, shown) || len(decoded()) != 0 {
		t.Error("the previews changed with a memory warning")
	}
	// A game after the settings shows its own scene, of the skin chosen there.
	g := onlineGame()
	publishOnline(f, tt, g)
	notify(f, tt, core.Navigate{To: core.PageGame, Arg: g.GameID})
	prepared(t, tt)
	tt.Advance(time.Second)
	tt.Image()
	if got := sceneAlone(decoded(), "chunxiao"); !slices.Equal(got, []string{"chunxiao"}) {
		t.Errorf("a game after the settings: decoded %q, want the scene of 海棠春晓", got)
	}
}
