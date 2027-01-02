// The entry point of the client: it builds the platform implementations, the
// core and the UI (docs/architecture.md §8).
package main

import (
	"log"
	"os"
	"runtime"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/platform/native"
	"github.com/nova-digital-tech/xiaoju-clients/view"
)

// serverURL is the server's long connection, ws(s)://<host>/ws. A build writes
// it in (make release, or make build-* SERVER=…, through MYGO_LDFLAGS). There is
// no default here: the production address is in the Makefile alone.
var serverURL string

// EnvServerURL gives the address when the build wrote none: mygo dev on a
// desktop builds without MYGO_LDFLAGS.
const EnvServerURL = "XIAOJU_SERVER_URL"

func server() string {
	if serverURL != "" {
		return serverURL
	}
	return os.Getenv(EnvServerURL)
}

func main() {
	mygo.App.WhenReady(func() {
		storage, err := native.NewStorage()
		if err != nil {
			log.Fatal(err)
		}
		url := server()
		if url == "" {
			log.Printf("no server address: build with SERVER or set %s", EnvServerURL)
		}
		c := core.New(core.Platform{
			Storage: storage,
			Secure:  native.NewSecureStorage(),
			Clock:   native.Clock{},
			Socket:  native.Socket{},
			Listen:  native.Listener{},
			Nearby:  native.NewNearby(),
			Login:   native.Login{},
			App:     native.App{},
			URL:     url,
		})
		app := view.New(c)
		// The study's draft is written behind the core's queue: the last
		// change must be on the disk before the process ends.
		mygo.App.OnQuit(c.Flush)
		// The fixed portrait window of the pages without a board (product doc
		// §19); view sizes it for the page shown.
		first := mygo.Screen.PrimaryDisplay()
		width, height := view.FixedWindow(first.WorkArea.Height, !first.Internal, first.ScaleFactor)
		window := mygo.NewWindow(mygo.WindowOptions{
			Title: "小J对弈", Width: width, Height: height, UseContentSize: true,
			MinWidth: view.WindowMinWidth, MinHeight: view.WindowMinHeight,
			DisableResize: true, DisableMaximize: true,
			Content: ui.View(app.View),
		})
		if desktop() {
			app.SetWindow(newDeskWindow(window), storage)
		}
		window.OnClose(func(e *mygo.CloseEvent) {
			if !app.MayClose() {
				e.PreventDefault()
			}
		})
	})
	mygo.App.OnMemoryWarning(view.ReleaseMemory)
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func desktop() bool { return runtime.GOOS != "android" && runtime.GOOS != "ios" }

// deskWindow is the window as view sizes it (platform.Window).
type deskWindow struct {
	w    *mygo.Window
	free bool // the user may resize and maximize it
	full bool // the user may full-screen it
}

// The fixed window's green button is off. MyGo cannot take full screen from
// a window once it is open, so the menu or the keyboard can still ask for
// it: a window that may not then leaves it again.
func newDeskWindow(w *mygo.Window) *deskWindow {
	d := &deskWindow{w: w}
	// On macOS DisableMaximize does not hold at creation: the window is made
	// able to go full screen after it, which enables the green button again.
	w.SetMaximizable(false)
	w.OnReadyToShow(func() { w.SetMaximizable(false) })
	w.OnEnterFullScreen(func() {
		if !d.full {
			// Not from inside the event: macOS drops a change asked for
			// while the window is still on its way in.
			time.AfterFunc(time.Second, func() { w.SetFullScreen(false) })
		}
	})
	return d
}

func (d *deskWindow) display() mygo.Display {
	b := d.w.Bounds()
	return mygo.Screen.DisplayNearestPoint(mygo.Point{X: b.X + b.Width/2, Y: b.Y + b.Height/2})
}

func (d *deskWindow) WorkArea() (int, int) {
	a := d.display().WorkArea
	return a.Width, a.Height
}

func (d *deskWindow) External() (bool, float64) {
	s := d.display()
	return !s.Internal, s.ScaleFactor
}
func (d *deskWindow) ContentSize() (int, int) { return d.w.ContentSize() }

// SetContentSize keeps the window in the middle of its display: grown from
// its corner, a wide window would leave the screen.
func (d *deskWindow) SetContentSize(width, height int) {
	d.w.SetContentSize(width, height)
	d.w.Center()
}

// Position is that of the window with its frame.
func (d *deskWindow) Position() (int, int) { b := d.w.Bounds(); return b.X, b.Y }
func (d *deskWindow) MoveTo(x, y int) {
	b := d.w.Bounds()
	a := mygo.Screen.DisplayNearestPoint(mygo.Point{X: x + b.Width/2, Y: y + b.Height/2}).WorkArea
	d.w.SetPosition(max(a.X, min(x, a.X+a.Width-b.Width)), max(a.Y, min(y, a.Y+a.Height-b.Height)))
}

func (d *deskWindow) SetResizable(on bool) {
	d.free = on
	d.w.SetResizable(on)
	d.setMaximizable()
}

func (d *deskWindow) SetFullScreenable(on bool) {
	if on && !d.full && d.w.IsFullScreen() {
		return // on its way out again; its size there gives no leave
	}
	d.full = on
	d.setMaximizable()
	if !on {
		d.w.SetFullScreen(false)
	}
}

// setMaximizable: the green button of macOS is that of full screen.
// shortcut: with it off a window there is maximized only by its title bar or
// the menu; give the button back when MyGo can tell the two apart.
func (d *deskWindow) setMaximizable() {
	d.w.SetMaximizable(d.free && (d.full || runtime.GOOS != "darwin"))
}

func (d *deskWindow) FullScreen() bool { return d.w.IsFullScreen() }
func (d *deskWindow) LeaveFullScreen() { d.w.SetFullScreen(false) }
func (d *deskWindow) Zoomed() bool     { return d.w.IsFullScreen() || d.w.IsMaximized() }

// Unzoom waits for full screen to be left, which macOS animates, before then.
func (d *deskWindow) Unzoom(then func()) {
	if d.w.IsMaximized() {
		d.w.Unmaximize()
	}
	if !d.w.IsFullScreen() {
		then()
		return
	}
	var off func()
	off = d.w.OnLeaveFullScreen(func() {
		off()
		then()
	})
	d.w.SetFullScreen(false)
	// A window only due to go full screen, as at start, stays out of it at once
	// and tells nothing. then may run again on the next leaving: it does no harm.
	if !d.w.IsFullScreen() {
		then()
	}
}
