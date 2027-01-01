package view

import (
	"errors"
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
	if _, h := FixedWindow(700, false, 2); h != 640 {
		t.Errorf("a low display gives %d high", h)
	}
	// With room, the page has the proportions of the visual draft's phone.
	if w, h := FixedWindow(1027, false, 2); w != 430 || h != 430*700/360 {
		t.Errorf("a high display gives %dx%d", w, h)
	}
	// A monitor's points are larger than a notebook's: the window is smaller
	// there, and smallest on a 4K display at 200%.
	for _, c := range []struct {
		work     int
		scale    float64
		w, h     int
		whatItIs string
	}{
		{1400, 1, 360, 700, "1440 high at 100%"},
		{1400, 2, 360, 700, "5K at 200%"},
		{1040, 1, 360, 700, "1080 high at 100%"},
		{1040, 2, 320, 622, "4K at 200%"},
		{1400, 1.5, 360, 700, "4K at 150%"},
		{700, 1, 360, 640, "a low monitor"},
	} {
		if w, h := FixedWindow(c.work, true, c.scale); w != c.w || h != c.h {
			t.Errorf("a monitor, %s: %dx%d, want %dx%d", c.whatItIs, w, h, c.w, c.h)
		}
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

// tallyStore counts what is read and written, and fails to save while broken.
type tallyStore struct {
	*mock.Storage
	loads, saves int
	broken       bool
	unread       int // the next loads that fail
}

func (s *tallyStore) Load(k string) ([]byte, error) {
	s.loads++
	if s.unread > 0 {
		s.unread--
		return nil, errors.New("device busy")
	}
	return s.Storage.Load(k)
}
func (s *tallyStore) Save(k string, d []byte) error {
	s.saves++
	if s.broken {
		return errors.New("disk full")
	}
	return s.Storage.Save(k, d)
}

// The size and place of the window are written when they changed and not
// otherwise, read once, written again after a write that failed, and what is
// kept is always what the window was last left with.
func TestDesktopWindowSavedOnce(t *testing.T) {
	f, a, tt := start(t)
	w := &mock.Window{WorkW: 1440, WorkH: 860, W: 430, H: 800}
	store := &tallyStore{Storage: mock.NewStorage()}
	a.SetWindow(w, store)
	notify(f, tt, core.Navigate{To: core.PageHome})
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
	kept := func() string { data, _ := store.Storage.Load(windowKey); return string(data) }
	want := func(when string, saves int, data string) {
		t.Helper()
		if store.saves != saves || store.loads != 1 {
			t.Errorf("%s: %d writes and %d reads, want %d and 1", when, store.saves, store.loads, saves)
		}
		if data != "" && kept() != data {
			t.Errorf("%s: kept %s, want %s", when, kept(), data)
		}
	}

	open()
	leave()
	first := kept()
	want("the first game left", 1, first) // nothing was kept before
	for range 20 {
		open()
		leave()
	}
	want("twenty games left with the window as it was", 1, first)

	open()
	w.W, w.H = 1100, 720
	leave()
	want("resized", 2, `{"W":1100,"H":720,"X":0,"Y":0}`)
	open()
	if w.W != 1100 || w.H != 720 {
		t.Errorf("the next game opened at %d×%d", w.W, w.H)
	}
	w.X, w.Y = 40, 60
	leave()
	want("moved", 3, `{"W":1100,"H":720,"X":40,"Y":60}`)
	open()
	leave()
	want("left as it was after the move", 3, "")

	// Resized and back within one game: what is kept is right already.
	open()
	w.W = 900
	w.W = 1100
	leave()
	want("resized and back", 3, "")

	// A write that fails is tried again by the next game left, and what was
	// kept before stays until one succeeds.
	store.broken = true
	open()
	w.W, w.H = 1000, 700
	leave()
	want("a write failed", 4, `{"W":1100,"H":720,"X":40,"Y":60}`)
	open() // at the size last kept: the window's own was never stored
	w.W, w.H = 1000, 700
	leave()
	want("it failed again", 5, `{"W":1100,"H":720,"X":40,"Y":60}`)
	store.broken = false
	open()
	w.W, w.H = 1000, 700
	leave()
	want("the store works again", 6, `{"W":1000,"H":700,"X":40,"Y":60}`)

	// In and out fast, the window dragged each time: every size is written in
	// turn and the last one is the one kept.
	for i := range 10 {
		open()
		w.W = 1010 + 10*i
		a.Router.Back()
		tt.Frame()
	}
	tt.Advance(time.Second)
	want("ten games in a row", 16, `{"W":1100,"H":700,"X":40,"Y":60}`)
}

// deskGame is a desktop window on the home page with a store, and what opens
// and leaves a game.
func deskGame(t *testing.T, store *tallyStore) (w *mock.Window, open, leave func()) {
	t.Helper()
	f, a, tt := start(t)
	w = &mock.Window{WorkW: 1440, WorkH: 860, W: 430, H: 800}
	a.SetWindow(w, store)
	notify(f, tt, core.Navigate{To: core.PageHome})
	open = func() {
		g := userGame() // over, so that leaving asks nothing
		g.Board.Status.Over = true
		a.Local.Set(g)
		notify(f, tt, core.Navigate{To: core.PageGame, Arg: "computer"})
	}
	leave = func() {
		a.Router.Back()
		tt.Advance(time.Second)
		wantPath(t, a, "/home")
	}
	return w, open, leave
}

// What the store says of the window is remembered when it says something: the
// size, that there is none, or that what it holds is no size. A read that
// fails is read again, and the default the window then opened at is not
// written over what the user kept.
func TestDesktopWindowRead(t *testing.T) {
	const kept = `{"W":800,"H":650,"X":10,"Y":20}`
	with := func(data string) *tallyStore {
		store := &tallyStore{Storage: mock.NewStorage()}
		if data != "" {
			store.Storage.Save(windowKey, []byte(data))
		}
		return store
	}
	has := func(store *tallyStore) string { data, _ := store.Storage.Load(windowKey); return string(data) }

	t.Run("read at once", func(t *testing.T) {
		store := with(kept)
		w, open, leave := deskGame(t, store)
		open()
		if w.W != 800 || w.H != 650 || w.X != 10 || w.Y != 20 {
			t.Errorf("opened at %d×%d, %d,%d", w.W, w.H, w.X, w.Y)
		}
		leave()
		if store.loads != 1 || store.saves != 0 {
			t.Errorf("%d reads, %d writes, want 1 and 0", store.loads, store.saves)
		}
	})
	t.Run("nothing kept", func(t *testing.T) {
		store := with("")
		w, open, leave := deskGame(t, store)
		open()
		if w.W != 1280 || w.H != 800 {
			t.Errorf("opened at %d×%d, want the wide layout", w.W, w.H)
		}
		leave()
		open()
		leave()
		if store.loads != 1 || store.saves != 1 {
			t.Errorf("%d reads, %d writes, want 1 and 1", store.loads, store.saves)
		}
	})
	t.Run("the first read fails", func(t *testing.T) {
		// One failure is over by the time the window is sized: the size is
		// asked for on the home page at rest, as a board page is neared, and
		// again as the window opens.
		store := with(kept)
		store.unread = 1
		w, open, _ := deskGame(t, store)
		open()
		if w.W != 800 || w.H != 650 || store.loads != 2 {
			t.Errorf("opened at %d×%d after %d reads, want what was kept at the second read", w.W, w.H, store.loads)
		}
		// Three: the window opens without it.
		store = with(kept)
		store.unread = 3
		w, open, leave := deskGame(t, store)
		open()
		if w.W != 1280 || w.H != 800 {
			t.Fatalf("opened at %d×%d without the kept size, want the wide layout", w.W, w.H)
		}
		leave() // as it was opened: the default is not the user's choice
		if got := has(store); got != kept || store.saves != 0 {
			t.Fatalf("after a read that failed: kept %s, %d writes", got, store.saves)
		}
		open()
		if w.W != 800 || w.H != 650 || w.X != 10 {
			t.Errorf("the next game opened at %d×%d, %d, want what was kept", w.W, w.H, w.X)
		}
		leave()
		open()
		leave()
		if store.loads != 4 || store.saves != 0 {
			t.Errorf("%d reads, %d writes, want 4 and 0", store.loads, store.saves)
		}
	})
	t.Run("reads keep failing", func(t *testing.T) {
		store := with(kept)
		store.unread = 1 << 30
		w, open, leave := deskGame(t, store)
		for range 5 {
			open()
			leave()
		}
		if got := has(store); got != kept || store.saves != 0 {
			t.Fatalf("kept %s, %d writes, want it untouched", got, store.saves)
		}
		// The home page at rest, then for each game: nearing the page, opening
		// the window, leaving it, the home page at rest again.
		if store.loads != 21 {
			t.Errorf("%d reads over five games, want one and four for each", store.loads)
		}
		// The user gives the window a size: that one is kept, whatever was.
		open()
		w.W, w.H = 1000, 700
		leave()
		if got := has(store); got != `{"W":1000,"H":700,"X":0,"Y":0}` {
			t.Errorf("after a resize: kept %s", got)
		}
		reads := store.loads
		open()
		leave()
		if store.loads != reads || store.saves != 1 || w.W != 430 {
			t.Errorf("once written: %d more reads, %d writes", store.loads-reads, store.saves)
		}
	})
	t.Run("what is kept is no size", func(t *testing.T) {
		store := with(`{"W":`)
		w, open, leave := deskGame(t, store)
		open()
		if w.W != 1280 || w.H != 800 {
			t.Errorf("opened at %d×%d, want the wide layout", w.W, w.H)
		}
		leave()
		open()
		leave()
		if got := has(store); got != `{"W":1280,"H":800,"X":0,"Y":0}` || store.loads != 1 || store.saves != 1 {
			t.Errorf("kept %s, %d reads, %d writes", got, store.loads, store.saves)
		}
	})
	t.Run("a hundred games", func(t *testing.T) {
		store := with("")
		_, open, leave := deskGame(t, store)
		for range 100 {
			open()
			leave()
		}
		if store.loads != 1 || store.saves != 1 {
			t.Errorf("%d reads, %d writes, want 1 and 1", store.loads, store.saves)
		}
		store = with(kept)
		_, open, leave = deskGame(t, store)
		for range 100 {
			open()
			leave()
		}
		if store.loads != 1 || store.saves != 0 {
			t.Errorf("with the size kept already: %d reads, %d writes, want 1 and 0", store.loads, store.saves)
		}
	})
}
