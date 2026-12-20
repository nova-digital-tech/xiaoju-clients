package mock

// Window is a platform.Window that keeps what it is told.
type Window struct {
	WorkW, WorkH int
	W, H         int
	Resizable    bool
	Full         bool // in full screen or maximized
	Unzooms      int
}

func (w *Window) WorkArea() (int, int)    { return w.WorkW, w.WorkH }
func (w *Window) ContentSize() (int, int) { return w.W, w.H }
func (w *Window) SetContentSize(width, height int) {
	if !w.Full {
		w.W, w.H = width, height
	}
}
func (w *Window) SetResizable(on bool) { w.Resizable = on }
func (w *Window) Zoomed() bool         { return w.Full }

// Unzoom gives the window back the size it had before it filled the screen.
func (w *Window) Unzoom(then func()) {
	if w.Full {
		w.Full = false
		w.Unzooms++
	}
	then()
}
