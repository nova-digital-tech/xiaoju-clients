package view

import (
	"encoding/json"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/platform"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// The desktop window (product doc §19): a fixed portrait window for the pages
// without a board; on a page with one the user may resize and maximize it, and
// full-screen it while it holds the wide layout, at whose size it opens.
const (
	WindowWidth     = 430
	WindowHeight    = 836 // at most, the 360:700 of the visual draft; less on a display without the room
	WindowMinWidth  = theme.MinWidth
	WindowMinHeight = 548 // with WindowMinWidth, the least a page with a board is laid out for
	windowMargin    = 60  // left of the work area's height, for the title bar
	// Less on a page with a board, so that a display 768 high has room for the
	// wide layout.
	boardMargin = 40
	windowKey   = "window"
)

// FixedWindow is the size of the fixed window on a display with a work area
// workHeight high.
func FixedWindow(workHeight int) (width, height int) {
	return WindowWidth, max(WindowMinHeight, min(WindowHeight, workHeight-windowMargin))
}

// desk sizes the desktop window for the page shown.
type desk struct {
	w     platform.Window
	store platform.Storage
	board bool
	full  bool // full screen is allowed
	shown bool // sized once
}

// SetWindow gives the app its desktop window, sizes it for the page shown, and
// says where the size the user gave it on a page with a board is kept. The
// view is made with the window, before this; a phone does not call it.
func (a *App) SetWindow(w platform.Window, store platform.Storage) {
	a.desk = &desk{w: w, store: store}
	a.desk.show(boardPath(ui.Untrack(a.Router.Path)))
}

// boardPath is whether a route shows a page with a board: a game, the editor,
// a replay or a saved game.
func boardPath(path string) bool {
	for _, p := range []core.Page{core.PageGame, core.PageRecords, core.PageSavedGames} {
		if strings.HasPrefix(path, pages[p].path+"/") {
			return true
		}
	}
	return false
}

// windowSize is the size and place the user left the window with on a page
// with a board.
type windowSize struct {
	W, H int
	X, Y *int // nil as an older version wrote it
}

// show follows the page: board is whether it has a board. The first call sizes
// the window whatever it is: mygo dev gives a new build the window the last one
// had, a game's perhaps, while the app starts on the home page.
func (d *desk) show(board bool) {
	if d == nil || d.shown && board == d.board {
		return
	}
	first := !d.shown
	d.shown, d.board = true, board
	_, workH := d.w.WorkArea()
	fw, fh := FixedWindow(workH)
	if board {
		d.w.SetResizable(true)
		size := d.boardSize()
		d.w.SetContentSize(size.W, size.H)
		if size.X != nil && size.Y != nil {
			d.w.MoveTo(*size.X, *size.Y)
		}
		return
	}
	// Out of full screen first: the window cannot take a size while it fills
	// the screen. The size kept is the one the user gave the window itself.
	if !first && !d.w.Zoomed() {
		w, h := d.w.ContentSize()
		x, y := d.w.Position()
		if data, err := json.Marshal(windowSize{w, h, &x, &y}); err == nil {
			d.store.Save(windowKey, data)
		}
	}
	d.w.Unzoom(func() {
		if d.board { // a game was opened again meanwhile
			return
		}
		d.full = false
		d.w.SetFullScreenable(false)
		d.w.SetContentSize(fw, fh)
		d.w.SetResizable(false)
	})
}

// fill says whether the page shown may fill the screen: one with a board in
// its wide layout. Leaving for a page without a board is show's.
func (d *desk) fill(on bool) {
	if d == nil || !d.board || on == d.full {
		return
	}
	d.full = on
	d.w.SetFullScreenable(on)
}

// leaveFull leaves full screen, for Escape; false when the window is not in
// it.
func (d *desk) leaveFull() bool {
	if d == nil || !d.w.FullScreen() {
		return false
	}
	d.w.LeaveFullScreen()
	return true
}

// boardSize is the size a page with a board opens at: the one the user left
// it at, else the wide layout's; never more than the display has.
func (d *desk) boardSize() windowSize {
	workW, workH := d.w.WorkArea()
	size := windowSize{W: theme.WideWidth, H: theme.WideHeight}
	if data, err := d.store.Load(windowKey); err == nil {
		var kept windowSize
		if json.Unmarshal(data, &kept) == nil && kept.W >= WindowMinWidth && kept.H >= WindowMinHeight {
			size = kept
		}
	}
	size.W, size.H = min(size.W, workW-windowMargin), min(size.H, workH-boardMargin)
	return size
}
