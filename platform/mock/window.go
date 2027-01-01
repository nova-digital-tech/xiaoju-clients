package mock

// Window is a platform.Window that keeps what it is told.
type Window struct {
	WorkW, WorkH int
	Monitor      bool    // an external display
	Scale        float64 // its pixels to a DIP
	W, H         int
	X, Y         int
	Resizable    bool
	Fullable     bool
	Full         bool // in full screen
	Maximized    bool
	Unzooms      int
}

func (w *Window) WorkArea() (int, int)      { return w.WorkW, w.WorkH }
func (w *Window) External() (bool, float64) { return w.Monitor, w.Scale }
func (w *Window) ContentSize() (int, int)   { return w.W, w.H }
func (w *Window) SetContentSize(width, height int) {
	if !w.Zoomed() {
		w.W, w.H = width, height
	}
}
func (w *Window) SetResizable(on bool) { w.Resizable = on }
func (w *Window) Position() (int, int) { return w.X, w.Y }
func (w *Window) MoveTo(x, y int)      { w.X, w.Y = x, y }
func (w *Window) SetFullScreenable(on bool) {
	w.Fullable = on && (w.Fullable || !w.Full)
	w.Full = w.Full && w.Fullable
}
func (w *Window) FullScreen() bool { return w.Full }
func (w *Window) LeaveFullScreen() { w.Full = false }
func (w *Window) Zoomed() bool     { return w.Full || w.Maximized }

// Unzoom gives the window back the size it had before it filled the screen.
func (w *Window) Unzoom(then func()) {
	if w.Zoomed() {
		w.Full, w.Maximized = false, false
		w.Unzooms++
	}
	then()
}
