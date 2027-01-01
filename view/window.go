package view

import (
	"encoding/json"
	"errors"
	"strings"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/platform"
	"github.com/nova-digital-tech/xiaoju-clients/view/page"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// The desktop window (product doc §19): a fixed portrait window for the pages
// without a board; on a page with one the user may resize and maximize it, and
// full-screen it while it holds the wide layout, at whose size it opens.
const (
	WindowWidth     = 430
	WindowHeight    = 836 // at most, the 360:700 of the visual draft; less on a display without the room, and on a monitor (FixedWindow)
	WindowMinWidth  = theme.MinWidth
	WindowMinHeight = 548 // with WindowMinWidth, the least a page with a board is laid out for
	windowMargin    = 60  // left of the work area's height, for the title bar
	// Less on a page with a board, so that a display 768 high has room for the
	// wide layout.
	boardMargin = 40
	windowKey   = "window"
)

// FixedWindow is the size of the fixed window on a display with a work area
// workHeight high. A DIP is larger on a monitor than on a notebook's own
// screen, so the window that looks right on the one is too large on the
// other, and the system does not tell how large a display is. On a monitor
// the window therefore has the size of the visual draft, 360 by 700; and
// smaller again on one that shows two pixels or more to a DIP in a work area
// no higher than monitorLow, a 4K display at 200%, where a DIP is largest.
// The user is not asked.
func FixedWindow(workHeight int, external bool, scale float64) (width, height int) {
	width, height = WindowWidth, WindowHeight
	switch {
	case external && scale >= 2 && workHeight <= monitorLow:
		width, height = WindowMinWidth, WindowMinWidth*700/360
	case external:
		width, height = 360, 700
	}
	return width, max(WindowMinHeight, min(height, workHeight-windowMargin))
}

// monitorLow is the highest work area of a monitor 1080 DIPs high.
const monitorLow = 1100

// desk sizes the desktop window for the page shown.
type desk struct {
	w     platform.Window
	store platform.Storage
	board bool
	full  bool // full screen is allowed
	shown bool // sized once
	// kept is what the store holds of the window's size and place, once known
	// says so: it was read, found to hold nothing or nothing of use, or
	// written. A read that failed leaves it unknown, to be read again.
	kept  *windowSize
	known bool
	// opened is what the window was given as the page with a board opened,
	// and blind whether that was without knowing what the store holds.
	opened windowSize
	blind  bool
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
	external, scale := d.w.External()
	fw, fh := FixedWindow(workH, external, scale)
	if board {
		d.w.SetResizable(true)
		size := d.boardSize()
		d.w.SetContentSize(size.W, size.H)
		if size.X != nil && size.Y != nil {
			d.w.MoveTo(*size.X, *size.Y)
		}
		d.opened, d.blind = d.now(), !d.known
		return
	}
	// Out of full screen first: the window cannot take a size while it fills
	// the screen. The size kept is the one the user gave the window itself.
	if !first && !d.w.Zoomed() {
		d.keep(d.now())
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

// now is the size and place the window has.
func (d *desk) now() windowSize {
	w, h := d.w.ContentSize()
	x, y := d.w.Position()
	return windowSize{w, h, &x, &y}
}

// keep stores the size and place the window was left with, unless the store has
// them already: most games are left with the window as it was opened, and a
// write is a file made, synced and renamed (some 4 ms). A write that failed is
// not taken as done, so the next game left tries again.
//
// A window opened without knowing what the store holds (the read failed) had
// the default size. Left as it was opened, it is not written: that would put
// the default over what the user kept. Resized or moved, it is the user's
// choice and is written.
func (d *desk) keep(size windowSize) {
	kept := d.stored()
	if kept.same(size) || d.blind && d.opened.same(size) {
		return
	}
	data, err := json.Marshal(size)
	if err != nil || d.store.Save(windowKey, data) != nil {
		return
	}
	d.kept, d.known = &size, true
}

// stored is what the store holds, nil for nothing of use. It is read until a
// read tells: the data, that there is none (platform.ErrNotFound), or data
// that is no size (then nothing of use is kept, and the next size replaces it).
// Any other error is taken as passing: nothing is remembered and the next
// call reads again. Calls are few, one as a board page opens or is neared and
// one as it is left, never while the window is drawn or resized.
func (d *desk) stored() *windowSize {
	if d.known {
		return d.kept
	}
	data, err := d.store.Load(windowKey)
	switch {
	case err == nil:
		var kept windowSize
		if json.Unmarshal(data, &kept) == nil {
			d.kept = &kept
		}
		d.known = true
	case errors.Is(err, platform.ErrNotFound):
		d.known = true
	}
	return d.kept
}

// same is whether a stored size is size, place included.
func (k *windowSize) same(size windowSize) bool {
	return k != nil && size.X != nil && size.Y != nil && k.W == size.W && k.H == size.H && k.X != nil && k.Y != nil && *k.X == *size.X && *k.Y == *size.Y
}

// boardSize is the size a page with a board opens at: the one the user left
// it at, else the wide layout's; never more than the display has.
func (d *desk) boardSize() windowSize {
	workW, workH := d.w.WorkArea()
	size := windowSize{W: theme.WideWidth, H: theme.WideHeight}
	if kept := d.stored(); kept != nil && kept.W >= WindowMinWidth && kept.H >= WindowMinHeight {
		size = *kept
	}
	size.W, size.H = min(size.W, workW-windowMargin), min(size.H, workH-boardMargin)
	return size
}

// beforeBoard is whether a route is a page with a board or one such a page is
// opened from: the ways to play, the rooms, the lists of records and of saved
// games. Not the home page, the account's pages or the settings.
func beforeBoard(path string) bool {
	for _, p := range []core.Page{core.PageGame, core.PageXiangqi, core.PageJieqi, core.PageFriend, core.PageMode, core.PageRoom,
		core.PageCreateRoom, core.PageJoinRoom, core.PageNearby, core.PageJoinWifi, core.PageRecords, core.PageSavedGames} {
		if at := pages[p].path; path == at || strings.HasPrefix(path, at+"/") {
			return true
		}
	}
	return false
}

// homeRest is how long the home page is left alone before the scene of a game
// is decoded for it: its own first frames and its way in come first.
const homeRest = 400 * time.Millisecond

// prepare gets ready, away from the main thread, what a page with a board
// shows and says, as the user comes to a page one is opened from: the scene of
// the skin in the layout the board will have, and the lines of the piece voice
// when it is on. Both are kept, so only the first of such pages does any work.
//
// The simulation, a game against the computer already going and the records
// open straight from the home page, so the scene alone (one picture, of the
// skin in use) is prepared there too, once the page has rested a moment.
func (a *App) prepare(c *ui.Context, path string) {
	// One rest waits at most; it ends with the page left, and a memory
	// warning, the background or a hidden window in between leave it undone:
	// nothing asked for the scene, and a page with a board asks for its own.
	if a.rest != nil {
		a.rest()
		a.rest = nil
	}
	if path == pages[core.PageHome].path {
		warned := memoryWarnings.Load()
		a.rest = c.After(homeRest, func() {
			a.rest = nil
			if memoryWarnings.Load() == warned && !a.env.Away.Peek() && !c.WindowHidden().Peek() {
				a.prepareScene(c)
			}
		})
		return
	}
	if !beforeBoard(path) {
		return
	}
	a.prepareScene(c)
	if s := a.Settings.Peek(); s.MoveSound && s.PieceVoice {
		theVoices.prepare()
	}
}

// prepareScene has the scene decoded that a page with a board will show, in
// the layout of the window that page will have.
func (a *App) prepareScene(c *ui.Context) {
	size := c.Size().Peek()
	w, h := size.Width, size.Height
	if a.desk != nil && !a.desk.board {
		// The desktop window takes another size for a board, and has not yet:
		// this runs before the window follows the page.
		open := a.desk.boardSize()
		w, h = float32(open.W), float32(open.H)
	}
	page.PrepareScene(c, a.Skin.Peek(), w, h)
}

// memoryWarnings counts the calls of ReleaseMemory, which may come from any
// thread: what was planned before one is not done after it.
var memoryWarnings atomic.Int64

// ReleaseMemory lets go of what can be made again, when the system is short of
// memory: the scenes no page shows and the decoded lines of the piece voice.
func ReleaseMemory() {
	memoryWarnings.Add(1)
	page.ForgetScenes()
	theVoices.forget()
}
