package view

import (
	"bytes"
	"errors"
	"runtime"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/assets"
	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/settings"
	"github.com/nova-digital-tech/xiaoju-clients/platform/mock"
	"github.com/nova-digital-tech/xiaoju-clients/view/page"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
)

// sceneGate holds the decoding of the scenes (not of their roughs or of the
// previews) until the test lets it go, and counts what was begun.
type sceneGate struct {
	mu        sync.Mutex
	held      chan struct{} // closed to let the decodings go; nil for not held
	begun     map[string]int
	now, most map[string]int // at once, for each scene
	fail      bool           // the scenes do not decode
}

func gateScenes(t *testing.T) *sceneGate {
	t.Helper()
	g := &sceneGate{begun: map[string]int{}, now: map[string]int{}, most: map[string]int{}}
	scenes := map[string][]byte{"pavilion": assets.ScenePavilion, "chunxiao": assets.SceneChunxiao, "chunxiao wide": assets.SceneChunxiaoWide}
	decode := skin.Decode
	skin.Decode = func(data []byte) (*ui.Bitmap, error) {
		for name, d := range scenes {
			if &d[0] != &data[0] {
				continue
			}
			g.mu.Lock()
			g.begun[name]++
			g.now[name]++
			g.most[name] = max(g.most[name], g.now[name])
			held, fail := g.held, g.fail
			g.mu.Unlock()
			if held != nil {
				<-held
			}
			g.mu.Lock()
			g.now[name]--
			g.mu.Unlock()
			if fail {
				return nil, errors.New("not a picture")
			}
		}
		return decode(data)
	}
	t.Cleanup(func() { g.release(); skin.Decode = decode })
	return g
}

func (g *sceneGate) hold() {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.held == nil {
		g.held = make(chan struct{})
	}
}

func (g *sceneGate) release() {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.held != nil {
		close(g.held)
		g.held = nil
	}
}

// begins waits until a decoding of the scene has begun since from. The page
// asks for it and it starts on a goroutine of its own, which on a machine with
// few processors has not run yet when the frame is drawn. How many began is
// still for the caller to check.
func (g *sceneGate) begins(t *testing.T, name string, from int) {
	t.Helper()
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(time.Millisecond) {
		if begun, _ := g.count(name); begun > from {
			return
		}
	}
	t.Fatalf("no decoding of %s began", name)
}

func (g *sceneGate) count(name string) (begun, most int) {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.begun[name], g.most[name]
}

// frame draws the window and fails the test if that takes long: with the
// scenes held, a draw that waited for one would never come back.
func frame(t *testing.T, tt *ui.Tester) []byte {
	t.Helper()
	stuck := time.AfterFunc(10*time.Second, func() { panic("a frame waited for a scene being decoded") })
	defer stuck.Stop()
	tt.Frame()
	return bytes.Clone(tt.Image().Pix)
}

// cold lets go of every scene, as before any game: what is being decoded is
// waited for and taken by the window first, so that nothing of it is left.
func cold(t *testing.T, tt *ui.Tester) {
	t.Helper()
	prepared(t, tt)
	for _, id := range []string{settings.SkinPavilion, settings.SkinChunxiao} {
		sc := skin.Of(id).Scene
		for _, p := range []*skin.Picture{sc.Picture, sc.Wide, sc.Rough, sc.WideRough} {
			if p != nil {
				p.Forget()
			}
		}
	}
	ReleaseMemory()
	runtime.GC()
	runtime.GC()
}

// arrive goes to a page as notify does, without the second after it: the home
// page has not rested yet.
func arrive(f *fakeCore, tt *ui.Tester, to core.Page) {
	f.l.Notify(core.Navigate{To: to})
	tt.Frame()
	tt.Advance(homeRest / 2)
}

// sceneApp is the app on the home page with the skin id.
func sceneApp(t *testing.T, id string) (*fakeCore, *App, *ui.Tester) {
	t.Helper()
	f, a, tt := start(t)
	publishSettings(f, tt, settings.Snapshot{Skin: id})
	notify(f, tt, core.Navigate{To: core.PageHome})
	return f, a, tt
}

// The pages with a board, opened cold with the decoder held: each draws at
// once, with the rough of its scene and everything else in its place, and
// draws again with the scene itself when that is there. From the home page
// straight into the simulation, into a game against the computer, into an
// online game, into a replay.
func TestBoardPagesNeverWaitForTheScene(t *testing.T) {
	for _, id := range []string{settings.SkinPavilion, settings.SkinChunxiao} {
		for name, open := range map[string]func(*fakeCore, *App, *ui.Tester){
			"simulation": func(f *fakeCore, a *App, tt *ui.Tester) {
				notify(f, tt, core.Navigate{To: core.PageGame, Arg: page.EditorArg})
			},
			"computer": func(f *fakeCore, a *App, tt *ui.Tester) {
				a.Local.Set(userGame())
				notify(f, tt, core.Navigate{To: core.PageGame, Arg: "computer"})
			},
			"online": func(f *fakeCore, a *App, tt *ui.Tester) {
				g := onlineGame()
				publishOnline(f, tt, g)
				notify(f, tt, core.Navigate{To: core.PageGame, Arg: g.GameID})
			},
		} {
			t.Run(id+" "+name, func(t *testing.T) {
				decoded := watchScenes(t)
				gate := gateScenes(t)
				f, a, tt := sceneApp(t, id)
				cold(t, tt)
				decoded()
				from, _ := gate.count(id)
				gate.hold()
				open(f, a, tt)
				tt.Advance(time.Second) // the page comes in, the scene still held
				rough := frame(t, tt)
				board, _ := tt.Find("棋盘")
				if got := decoded(); !slices.Equal(got, []string{id + " rough"}) {
					t.Fatalf("with the scene held: decoded %q, want its rough alone", got)
				}
				gate.begins(t, id, from)
				if begun, _ := gate.count(id); begun-from != 1 || !page.ScenesPreparing() {
					t.Fatalf("%d decodings of the scene begun, preparing %v", begun-from, page.ScenesPreparing())
				}
				// Many frames while it is held: nothing more is asked for.
				for range 30 {
					tt.Advance(50 * time.Millisecond)
					frame(t, tt)
				}
				if begun, _ := gate.count(id); begun-from != 1 {
					t.Errorf("%d decodings begun over thirty frames, want the one", begun-from)
				}
				gate.release()
				prepared(t, tt)
				whole := frame(t, tt)
				if bytes.Equal(whole, rough) {
					t.Error("the page was not drawn again when its scene was there")
				}
				if after, _ := tt.Find("棋盘"); after != board {
					t.Errorf("the board moved from %v to %v as the scene came", board, after)
				}
				// The same page opened with the scene there is drawn the same.
				notify(f, tt, core.Navigate{To: core.PageHome})
				open(f, a, tt)
				tt.Advance(time.Second)
				if warm := frame(t, tt); !bytes.Equal(warm, whole) {
					t.Error("the page drawn after its scene came differs from the page opened with the scene")
				}
				if got := decoded(); !slices.Equal(got, []string{id}) {
					t.Errorf("in all: decoded %q more, want the scene once", got)
				}
			})
		}
	}
}

// With the home page at rest the scene is there before any board page: that
// page draws no rough and asks for nothing.
func TestSceneReadyAfterTheHomePageRested(t *testing.T) {
	decoded := watchScenes(t)
	f, _, tt := sceneApp(t, settings.SkinChunxiao)
	notify(f, tt, core.Navigate{To: core.PageXiangqi})
	cold(t, tt)
	decoded()
	arrive(f, tt, core.PageHome)
	prepared(t, tt)
	if got := decoded(); len(got) != 0 {
		t.Fatalf("the home page as it comes in: decoded %q, want nothing", got)
	}
	tt.Advance(homeRest)
	prepared(t, tt)
	if got := decoded(); !slices.Equal(got, []string{"chunxiao"}) {
		t.Fatalf("the home page at rest: decoded %q, want the upright scene of the skin alone", got)
	}
	gate := gateScenes(t)
	gate.hold() // nothing may be decoded from here
	notify(f, tt, core.Navigate{To: core.PageGame, Arg: page.EditorArg})
	tt.Advance(time.Second)
	frame(t, tt)
	if got := decoded(); len(got) != 0 {
		t.Errorf("into the simulation: decoded %q, want nothing", got)
	}
}

// The window made wide for the first time, the decoder held, then dragged
// back and forth over the limit two hundred times: every frame comes at once,
// one decoding of the wide scene is begun and no more, and it ends with the
// wide scene drawn. Larger still, as full screen, nothing is decoded.
func TestSceneOfAWindowResized(t *testing.T) {
	decoded := watchScenes(t)
	gate := gateScenes(t)
	f, _, tt := sceneApp(t, settings.SkinChunxiao)
	g := onlineGame()
	publishOnline(f, tt, g)
	tt.Resize(640, 820)
	notify(f, tt, core.Navigate{To: core.PageGame, Arg: g.GameID})
	prepared(t, tt)
	tt.Advance(time.Second)
	frame(t, tt)
	decoded()

	gate.hold()
	tt.Resize(1280, 800)
	rough := frame(t, tt)
	if got := decoded(); !slices.Equal(got, []string{"chunxiao wide rough"}) {
		t.Fatalf("made wide with the scene held: decoded %q, want the rough of the wide scene", got)
	}
	for i := range 200 {
		if i%2 == 0 {
			tt.Resize(640, 820)
		} else {
			tt.Resize(1280+float32(i), 800)
		}
		frame(t, tt)
	}
	if begun, most := gate.count("chunxiao wide"); begun != 1 || most != 1 {
		t.Errorf("%d decodings of the wide scene begun, %d at once, want 1 and 1", begun, most)
	}
	tt.Resize(1280, 800)
	gate.release()
	prepared(t, tt)
	if bytes.Equal(frame(t, tt), rough) {
		t.Error("the wide scene was not drawn when it was there")
	}
	decoded()
	tt.Resize(1728, 1080)
	frame(t, tt)
	tt.Resize(1280, 800)
	frame(t, tt)
	prepared(t, tt)
	if got := decoded(); len(got) != 0 {
		t.Errorf("as full screen and back: decoded %q, want nothing", got)
	}
}

// The skin changed fast in a game, the decoder held: every frame comes at
// once and never shows a picture of the other skin; each scene is decoded by
// one goroutine at a time; and what ends on screen is the last skin's scene,
// whatever order the decodings end in.
func TestSceneOfASkinChangedFast(t *testing.T) {
	watchScenes(t)
	f, _, tt := sceneApp(t, settings.SkinPavilion)
	g := onlineGame()
	publishOnline(f, tt, g)
	notify(f, tt, core.Navigate{To: core.PageGame, Arg: g.GameID})
	use := func(id string) {
		publishSettings(f, tt, settings.Snapshot{Skin: id})
		tt.Advance(time.Second)
	}
	// What each skin looks like, with its scene and with its rough.
	shots := map[string][]byte{}
	for _, id := range []string{settings.SkinChunxiao, settings.SkinPavilion} {
		use(id)
		prepared(t, tt)
		shots[id] = frame(t, tt)
	}
	gate := gateScenes(t)
	for _, id := range []string{settings.SkinChunxiao, settings.SkinPavilion} {
		cold(t, tt)
		gate.hold()
		use(id)
		shots[id+" rough"] = frame(t, tt)
		gate.release()
		prepared(t, tt)
	}

	cold(t, tt)
	gate.hold()
	before := runtime.NumGoroutine()
	last := ""
	for i := range 41 {
		last = []string{settings.SkinChunxiao, settings.SkinPavilion}[i%2]
		use(last)
		if got := frame(t, tt); !bytes.Equal(got, shots[last+" rough"]) {
			t.Fatalf("change %d to %s with the scenes held: not drawn with that skin's rough", i, last)
		}
	}
	for _, id := range []string{settings.SkinChunxiao, settings.SkinPavilion} {
		if begun, most := gate.count(id); most != 1 {
			t.Errorf("%s: %d decodings at once (%d begun), want one at a time", id, most, begun)
		}
	}
	if n := runtime.NumGoroutine() - before; n > 2 {
		t.Errorf("%d goroutines more, want one for each scene at most", n)
	}
	gate.release()
	prepared(t, tt)
	prepared(t, tt)
	if !bytes.Equal(frame(t, tt), shots[last]) {
		t.Errorf("after the decodings ended: not the scene of %s", last)
	}
	// And the other way round, ending on the other skin.
	cold(t, tt)
	gate.hold()
	use(settings.SkinPavilion)
	use(settings.SkinChunxiao)
	gate.release()
	prepared(t, tt)
	prepared(t, tt)
	if !bytes.Equal(frame(t, tt), shots[settings.SkinChunxiao]) {
		t.Error("the scene of the skin left came over the one in use")
	}
}

// The page left while its scene is decoded, and the pictures let go of while
// it is: nothing is touched that is gone, a picture decoded for what was let
// go of is not kept, and a page still shown gets its scene all the same.
func TestSceneLeftAndLetGoWhileDecoded(t *testing.T) {
	decoded := watchScenes(t)
	gate := gateScenes(t)
	f, a, tt := sceneApp(t, settings.SkinPavilion)
	g := onlineGame()
	publishOnline(f, tt, g)
	cold(t, tt)
	decoded()
	from, _ := gate.count("pavilion")

	// Left for the home page, and the pictures let go of there.
	gate.hold()
	notify(f, tt, core.Navigate{To: core.PageGame, Arg: g.GameID})
	frame(t, tt)
	a.Router.Back()
	tt.Advance(100 * time.Millisecond) // not at rest
	ReleaseMemory()
	gate.release()
	prepared(t, tt)
	frame(t, tt)
	runtime.GC()
	runtime.GC()
	gate.hold()
	notify(f, tt, core.Navigate{To: core.PageGame, Arg: g.GameID})
	frame(t, tt)
	if begun, _ := gate.count("pavilion"); begun-from != 2 {
		t.Errorf("%d decodings begun, want a second one: the first was for pictures let go of", begun-from)
	}
	// Short of memory with the game on screen and its scene still held.
	ReleaseMemory()
	for range 10 {
		tt.Advance(50 * time.Millisecond)
		frame(t, tt)
	}
	gate.release()
	prepared(t, tt)
	prepared(t, tt)
	tt.Advance(time.Second)
	whole := frame(t, tt)
	// And with the scene on screen: it stays, and nothing is decoded for it.
	decoded()
	ReleaseMemory()
	tt.Advance(time.Second)
	if !bytes.Equal(frame(t, tt), whole) {
		t.Error("the scene on screen changed with a memory warning")
	}
	prepared(t, tt)
	if got := decoded(); len(got) != 0 {
		t.Errorf("a memory warning with the scene on screen: decoded %q", got)
	}
	if _, most := gate.count("pavilion"); most != 1 {
		t.Errorf("%d decodings of one scene at once", most)
	}
}

// A scene that does not decode: the page shows the rough and goes on, the
// decoding is not tried with every frame, and it is tried again, and works,
// when a board page is neared the next time.
func TestSceneThatFailsToDecode(t *testing.T) {
	watchScenes(t)
	gate := gateScenes(t)
	f, _, tt := sceneApp(t, settings.SkinPavilion)
	g := onlineGame()
	publishOnline(f, tt, g)
	cold(t, tt)
	from, _ := gate.count("pavilion")
	gate.mu.Lock()
	gate.fail = true
	gate.mu.Unlock()
	notify(f, tt, core.Navigate{To: core.PageGame, Arg: g.GameID})
	prepared(t, tt)
	rough := frame(t, tt)
	for range 50 {
		tt.Advance(50 * time.Millisecond)
		frame(t, tt)
	}
	prepared(t, tt)
	if begun, _ := gate.count("pavilion"); begun-from != 1 {
		t.Errorf("%d decodings of a scene that fails, want one", begun-from)
	}
	if !tt.HasText("小橘") {
		t.Error("the game is not shown")
	}
	gate.mu.Lock()
	gate.fail = false
	gate.mu.Unlock()
	notify(f, tt, core.Navigate{To: core.PageMode, Arg: g.Game + "/" + g.Mode})
	prepared(t, tt)
	notify(f, tt, core.Navigate{To: core.PageGame, Arg: g.GameID})
	tt.Advance(time.Second)
	if begun, _ := gate.count("pavilion"); begun-from != 2 || bytes.Equal(frame(t, tt), rough) {
		t.Errorf("%d decodings in all; the scene is not shown after it decoded", begun-from)
	}
}

// On a desktop the scene is prepared for the size the window will take for the
// board, the one the user kept, not the one it has on the page before.
func TestScenePreparedForTheDesktopWindow(t *testing.T) {
	for kept, want := range map[string]string{"": "chunxiao wide", `{"W":640,"H":820,"X":0,"Y":0}`: "chunxiao"} {
		decoded := watchScenes(t)
		f, a, tt := start(t)
		w := &mock.Window{WorkW: 1440, WorkH: 860, W: 430, H: 800}
		store := mock.NewStorage()
		if kept != "" {
			store.Save(windowKey, []byte(kept))
		}
		a.SetWindow(w, store)
		publishSettings(f, tt, settings.Snapshot{Skin: settings.SkinChunxiao})
		arrive(f, tt, core.PageHome)
		prepared(t, tt)
		if got := decoded(); len(got) != 0 {
			t.Fatalf("the home page as it comes in: decoded %q", got)
		}
		tt.Advance(homeRest)
		prepared(t, tt)
		if got := decoded(); !slices.Equal(got, []string{want}) {
			t.Errorf("window kept %q: at rest on the home page decoded %q, want %q", kept, got, want)
		}
	}
}

// homeAgain leaves the home page for one no board is opened from and comes
// back to it cold, half its rest gone.
func homeAgain(t *testing.T, f *fakeCore, tt *ui.Tester) {
	t.Helper()
	notify(f, tt, core.Navigate{To: core.PageProfile})
	cold(t, tt)
	arrive(f, tt, core.PageHome)
}

// What the home page planned for after its rest is not done once the system
// was short of memory, the page was left, or nobody sees the app: nothing
// asked for a scene. A page with a board still gets its own.
func TestHomeRestGivenUp(t *testing.T) {
	for name, during := range map[string]func(f *fakeCore, a *App, tt *ui.Tester){
		"a memory warning": func(*fakeCore, *App, *ui.Tester) { ReleaseMemory() },
		"many memory warnings": func(_ *fakeCore, _ *App, tt *ui.Tester) {
			for range 5 {
				ReleaseMemory()
				tt.Advance(20 * time.Millisecond)
			}
		},
		"the app away":      func(_ *fakeCore, a *App, tt *ui.Tester) { goAway(a, tt) },
		"the window hidden": func(_ *fakeCore, _ *App, tt *ui.Tester) { tt.SetWindowHidden(true) },
	} {
		t.Run(name, func(t *testing.T) {
			decoded := watchScenes(t)
			f, a, tt := sceneApp(t, settings.SkinChunxiao)
			homeAgain(t, f, tt)
			decoded()
			during(f, a, tt)
			tt.Advance(homeRest)
			prepared(t, tt)
			tt.Advance(5 * time.Second)
			prepared(t, tt)
			if got := decoded(); len(got) != 0 {
				t.Fatalf("staying on the home page: decoded %q, want nothing", got)
			}
			// Straight into the simulation: its scene, once.
			comeBack(a, tt)
			tt.SetWindowHidden(false)
			notify(f, tt, core.Navigate{To: core.PageGame, Arg: page.EditorArg})
			prepared(t, tt)
			got := decoded()
			slices.Sort(got)
			if !slices.Equal(got, []string{"chunxiao", "chunxiao rough"}) {
				t.Errorf("into the simulation: decoded %q, want the scene and its rough once each", got)
			}
		})
	}
}

// Left and come back to within its rest, the home page rests anew: the plan
// of the first stay does nothing, that of the last one decodes once, however
// often the page was come to. A skin chosen in between is the one prepared.
func TestHomeRestStartsAnew(t *testing.T) {
	decoded := watchScenes(t)
	f, _, tt := sceneApp(t, settings.SkinChunxiao)
	homeAgain(t, f, tt)
	decoded()
	for range 10 {
		f.l.Notify(core.Navigate{To: core.PageProfile})
		tt.Frame()
		tt.Advance(homeRest / 4)
		f.l.Notify(core.Navigate{To: core.PageHome})
		tt.Frame()
		tt.Advance(homeRest / 2) // the stay before would be over by now
		prepared(t, tt)
		if got := decoded(); len(got) != 0 {
			t.Fatalf("half a rest after coming back: decoded %q", got)
		}
	}
	publishSettings(f, tt, settings.Snapshot{Skin: settings.SkinPavilion})
	tt.Advance(homeRest)
	prepared(t, tt)
	if got := decoded(); !slices.Equal(got, []string{"pavilion"}) {
		t.Errorf("at rest at last: decoded %q, want the scene of the skin now chosen, once", got)
	}
	tt.Advance(5 * time.Second)
	prepared(t, tt)
	if got := decoded(); len(got) != 0 {
		t.Errorf("later: decoded %q", got)
	}
}
