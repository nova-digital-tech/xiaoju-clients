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
	w.X, w.Y = 40, 60
	leave()
	w.X, w.Y = 500, 20
	open()
	if w.W != 1200 || w.H != 700 || w.X != 40 || w.Y != 60 {
		t.Fatalf("the size the user left is not kept: %+v", w)
	}

	if !boardPath("/records/3") || !boardPath("/saved-games/g1") || boardPath("/saved-games") || boardPath("/records") || boardPath("/home") {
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

// A game's page is laid out for the window's size and never zoomed, with the
// board in the middle. Dragged over a limit, the layout changes once, and the
// core hears of nothing.
func TestLayoutFollowsWindow(t *testing.T) {
	f, a, tt := start(t)
	w := &mock.Window{WorkW: 1366, WorkH: 720, W: 430, H: 660}
	a.SetWindow(w, mock.NewStorage())
	a.Local.Set(userGame())
	notify(f, tt, core.Navigate{To: core.PageHome})
	notify(f, tt, core.Navigate{To: core.PageGame, Arg: "computer"})
	if w.W != 1280 || w.H != 680 { // a small laptop still opens the wide layout
		t.Errorf("the window opens at %d×%d", w.W, w.H)
	}
	for _, c := range []struct {
		w, h float32
		wide bool
	}{
		{1280, 800, true}, {1600, 1000, true}, {1920, 1080, true}, {2560, 1080, true}, {3440, 1440, true}, {1088, 680, true},
		{1087, 680, false}, {1088, 679, false}, {1100, 1200, false}, {1024, 768, false}, {600, 900, false}, {599, 900, false}, {430, 800, false}, {320, 548, false},
	} {
		tt.Resize(c.w, c.h)
		tt.Frame()
		if zoom := ui.Untrack(a.window.Zoom); zoom != 1 {
			t.Errorf("%v×%v: zoom %v", c.w, c.h, zoom)
		}
		if w.Fullable != c.wide || !w.Resizable {
			t.Errorf("%v×%v: full screen allowed is %v, resizing %v", c.w, c.h, w.Fullable, w.Resizable)
		}
		if _, menu := tt.Find("棋局菜单"); menu == c.wide {
			t.Errorf("%v×%v: wide is %v, want %v", c.w, c.h, !menu, c.wide)
		}
		board, _ := tt.Find("棋盘")
		if d := board.X + board.W/2 - c.w/2; d > 1 || d < -1 || board.Y < 0 || board.Y+board.H > c.h {
			t.Errorf("%v×%v: board %v", c.w, c.h, board)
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
	if len(f.calls) > 0 {
		t.Errorf("resizing calls %q", f.calls)
	}
}

// Full screen is for the wide layout of a page with a board. Escape leaves it
// and not the game; it stays from a result to the replay, and the list, which
// has no board, ends it.
func TestFullScreen(t *testing.T) {
	f, a, tt := start(t)
	w := &mock.Window{WorkW: 1440, WorkH: 860, W: 430, H: 800}
	a.SetWindow(w, mock.NewStorage())
	g := userGame()
	a.Local.Set(g)
	notify(f, tt, core.Navigate{To: core.PageHome})
	if w.Fullable {
		t.Error("the home page may fill the screen")
	}
	notify(f, tt, core.Navigate{To: core.PageGame, Arg: "computer"})
	tt.Resize(1440, 900)
	tt.Frame()
	w.Full = true
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if w.Full || len(f.calls) > 0 {
		t.Errorf("Escape: full screen %v, calls %q", w.Full, f.calls)
	}
	wantPath(t, a, "/game/computer")

	// A dialog closes first.
	w.Full = true
	click(t, tt, "认输")
	tt.Advance(time.Second)
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if !w.Full || hasLabel(tt, "确定") {
		t.Errorf("Escape over a dialog: full screen %v, %q", w.Full, tt.Texts())
	}

	g.Board.Status.Over = true
	a.Local.Set(g)
	tt.Frame()
	notify(f, tt, core.Navigate{To: core.PageRecords, Arg: "3"})
	if !w.Full {
		t.Error("the replay of a finished game leaves full screen")
	}
	notify(f, tt, core.Navigate{To: core.PageRecords})
	if w.Full || w.Resizable || w.Fullable {
		t.Errorf("the list of records: %+v", w)
	}

	// Got in from a layout that may not, the window has no leave by its size.
	notify(f, tt, core.Navigate{To: core.PageGame, Arg: "computer"})
	tt.Resize(640, 900)
	tt.Frame()
	w.Full = true
	tt.Resize(1440, 900)
	tt.Frame()
	if w.Full {
		t.Error("a window of the upright layout stays in full screen")
	}
}
