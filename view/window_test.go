package view

import (
	"testing"
	"time"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/platform/mock"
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
	if !w.Resizable || w.W != 1380 || w.H != 800 { // three columns, as wide as the display has
		t.Fatalf("in a game: %+v", w)
	}
	w.W, w.H = 1200, 700 // the user resizes it, then fills the screen
	w.Full = true
	leave()
	if w.Resizable || w.Unzooms != 1 || w.W != 430 || w.H != 800 {
		t.Fatalf("back home: %+v", w)
	}
	open()
	if w.W != 1380 || !w.Resizable { // full screen left no size to keep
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
}
