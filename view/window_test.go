package view

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/platform/mock"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// The desktop window is fixed on the pages without a board. A game opens it
// wide and lets the user resize it; leaving the game leaves full screen, keeps
// the size the user gave the window and goes back to the fixed one.
func TestDesktopWindow(t *testing.T) {
	f, a, tt := start(t)
	w := &mock.Window{WorkW: 1440, WorkH: 860, W: 430, H: 800}
	a.SetWindow(w, mock.NewStorage())
	notify(f, tt, core.Navigate{To: core.PageHome})
	if w.Resizable || w.W != 430 {
		t.Fatalf("on the home page: %+v", w)
	}

	open := func() {
		g := userGame() // over, so that leaving asks nothing
		g.Board.Status.Over = true
		a.Local.Set(g)
		notify(f, tt, core.Navigate{To: core.PageGame, Arg: "computer"})
	}
	leave := func() {
		a.Router.Back()
		tt.Advance(time.Second)
		wantPath(t, a, "/home")
	}
	open()
	if !w.Resizable || w.W != 1280 || w.H != 800 { // the wide layout at its size
		t.Fatalf("in a game: %+v", w)
	}
	w.W, w.H = 1200, 700 // the user resizes it, then fills the screen
	w.Full = true
	leave()
	if w.Resizable || w.Unzooms != 1 || w.W != 430 || w.H != 800 {
		t.Fatalf("back home: %+v", w)
	}
	open()
	if w.W != 1280 || !w.Resizable { // full screen left no size to keep
		t.Fatalf("a second game: %+v", w)
	}
	w.W, w.H = 1200, 700
	leave()
	open()
	if w.W != 1200 || w.H != 700 {
		t.Fatalf("the size the user left is not kept: %+v", w)
	}

	if !boardPath("/records/3") || boardPath("/records") || boardPath("/home") {
		t.Error("boardPath")
	}
	if _, h := FixedWindow(700); h != 640 {
		t.Errorf("a low display gives %d high", h)
	}
	// With room, the page has the proportions of the visual draft's phone.
	if w, h := FixedWindow(1027); w != 430 || h != 430*700/360 {
		t.Errorf("a high display gives %dx%d", w, h)
	}
}

// A new build under mygo dev gets the window of the last one, a game's perhaps:
// on the home page it goes back to the fixed one, and the size kept for games
// stays.
func TestDesktopWindowRestored(t *testing.T) {
	for _, full := range []bool{false, true} {
		store := mock.NewStorage()
		kept := []byte(`{"W":1200,"H":700}`)
		store.Save(windowKey, kept)
		w := &mock.Window{WorkW: 1440, WorkH: 860, W: 1242, H: 713, Resizable: true, Full: full}
		_, a, _ := start(t)
		a.SetWindow(w, store) // after the view, as main does
		if w.Full || w.Resizable || w.W != 430 || w.H != 800 {
			t.Errorf("full %v: started with %+v, want the fixed window", full, w)
		}
		if data, _ := store.Load(windowKey); string(data) != string(kept) {
			t.Errorf("full %v: the size kept for games became %s", full, data)
		}
	}
}

// On a page with a board the wide layout is zoomed with the desktop window and
// stays in its middle; the other layouts, the other pages and a phone are not
// zoomed. Right at a limit the layout holds still.
func TestWideLayoutZoom(t *testing.T) {
	f, a, tt := start(t)
	w := &mock.Window{WorkW: 1366, WorkH: 720, W: 430, H: 660}
	a.SetWindow(w, mock.NewStorage())
	g := userGame()
	a.Local.Set(g)
	notify(f, tt, core.Navigate{To: core.PageHome})
	notify(f, tt, core.Navigate{To: core.PageGame, Arg: "computer"})
	if w.W != 1280 || w.H != 680 { // a small laptop still opens the wide layout
		t.Errorf("the window opens at %d×%d", w.W, w.H)
	}
	for _, c := range []struct {
		w, h, zoom float32
		wide       bool
	}{
		{1280, 800, 1, true},
		{1600, 800, 1, true},
		{1600, 1000, 1.25, true},
		{1920, 1080, 1.35, true},
		{2560, 1440, 1.5, true},
		{1280, 1024, 1, true},
		{1366, 700, 0.875, true},
		{1088, 680, 0.85, true},
		{1280, 680, 0.85, true},
		{1087, 680, 1, false},
		{1088, 679, 1, false},
		{1100, 1200, 1, false},
		{1024, 768, 1, false},
		{430, 800, 1, false},
	} {
		tt.Resize(c.w, c.h)
		tt.Frame()
		zoom := ui.Untrack(a.window.Zoom)
		if d := zoom - c.zoom; d > 0.001 || d < -0.001 {
			t.Errorf("%v×%v: zoom %v, want %v", c.w, c.h, zoom, c.zoom)
		}
		_, menu := tt.Find("棋局菜单")
		if menu == c.wide {
			t.Errorf("%v×%v: wide is %v, want %v", c.w, c.h, !menu, c.wide)
		}
		if board, ok := tt.Find("棋盘"); c.wide && (!ok || board.X+board.W/2-c.w/2 > 1 || board.X+board.W/2-c.w/2 < -1) {
			t.Errorf("%v×%v: board %v is not in the middle of %v", c.w, c.h, board, c.w)
		}
	}
	// Dragged through sizes that are no whole numbers, it changes once.
	changes, before := 0, false
	for i := range 600 {
		w := 1083 + float32(i)/60
		tt.Resize(w, w*theme.WideHeight/theme.WideWidth)
		if _, menu := tt.Find("棋局菜单"); i > 0 && menu != before {
			changes, before = changes+1, menu
		} else {
			before = menu
		}
	}
	if changes != 1 {
		t.Errorf("dragged over the limit, the layout changed %d times", changes)
	}
	tt.Resize(1920, 1080)
	tt.Frame()
	g.Board.Status.Over = true // nothing to ask on leaving
	a.Local.Set(g)
	tt.Frame()
	a.Router.Back()
	tt.Advance(time.Second)
	wantPath(t, a, "/home")
	if z := ui.Untrack(a.window.Zoom); z != 1 {
		t.Errorf("the home page is zoomed %v", z)
	}

	// A phone or a tablet, which has no desktop window.
	a.desk = nil
	tt.Resize(1920, 1080)
	notify(f, tt, core.Navigate{To: core.PageGame, Arg: "computer"})
	if z := ui.Untrack(a.window.Zoom); z != 1 {
		t.Errorf("a tablet is zoomed %v", z)
	}
}
