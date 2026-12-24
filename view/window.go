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
// without a board; on a page with one the user may resize, maximize and
// full-screen it, and it opens at the size of the wide layout, which is zoomed
// with the window.
const (
	WindowWidth     = 430
	WindowHeight    = 836 // at most, the 360:700 of the visual draft; less on a display without the room
	WindowMinWidth  = theme.MinWidth
	WindowMinHeight = 560
	windowMargin    = 60 // left of the work area's height, for the title bar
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
	shown bool // sized once
}

// SetWindow gives the app its desktop window, sizes it for the page shown, and
// says where the size the user gave it on a page with a board is kept. The
// view is made with the window, before this; a phone does not call it.
func (a *App) SetWindow(w platform.Window, store platform.Storage) {
	a.desk = &desk{w: w, store: store}
	a.desk.show(boardPath(ui.Untrack(a.Router.Path)))
}

// boardPath is whether a route shows a page with a board: a game, the editor
// or a replay.
func boardPath(path string) bool {
	return strings.HasPrefix(path, "/game/") || strings.HasPrefix(path, pages[core.PageRecords].path+"/")
}

type windowSize struct{ W, H int }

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
		d.w.SetContentSize(d.boardSize())
		return
	}
	// Out of full screen first: the window cannot take a size while it fills
	// the screen. The size kept is the one the user gave the window itself.
	if !first && !d.w.Zoomed() {
		w, h := d.w.ContentSize()
		if data, err := json.Marshal(windowSize{w, h}); err == nil {
			d.store.Save(windowKey, data)
		}
	}
	d.w.Unzoom(func() {
		if d.board { // a game was opened again meanwhile
			return
		}
		d.w.SetContentSize(fw, fh)
		d.w.SetResizable(false)
	})
}

// boardSize is the size a page with a board opens at: the one the user left
// it at, else the wide layout's; never more than the display has.
func (d *desk) boardSize() (int, int) {
	workW, workH := d.w.WorkArea()
	size := windowSize{theme.WideWidth, theme.WideHeight}
	if data, err := d.store.Load(windowKey); err == nil {
		var kept windowSize
		if json.Unmarshal(data, &kept) == nil && kept.W >= WindowMinWidth && kept.H >= WindowMinHeight {
			size = kept
		}
	}
	return min(size.W, workW-windowMargin), min(size.H, workH-boardMargin)
}
