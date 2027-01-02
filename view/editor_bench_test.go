package view

import (
	"runtime"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
)

// benchEditor is the editor of a benchmark, at a phone's size.
func benchEditor(b *testing.B) *touchEditor {
	t := &testing.T{}
	g := startEditor(t)
	b.Cleanup(g.Close)
	b.Cleanup(g.core.Close)
	g.Resize(390, 760)
	g.sync()
	return &touchEditor{g, skin.Of("pavilion"), 0}
}

// BenchmarkEditorPress is a finger down on a tray's piece and up again, each
// with the frame that shows it.
func BenchmarkEditorPress(b *testing.B) {
	e := benchEditor(b)
	from := e.slot("红方兵")
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		e.FingerDown(from)
		e.FingerUp(from)
	}
}

// BenchmarkEditorDrag is one move of a finger that drags a tray's piece over
// the board, with its frame: to the next point, and within the same point.
func BenchmarkEditorDrag(b *testing.B) {
	for name, step := range map[string]float32{"next-point": 1, "same-point": 0.05} {
		b.Run(name, func(b *testing.B) {
			e := benchEditor(b)
			from, a := e.slot("红方兵"), e.on(sq(3, 5))
			e.FingerDown(from)
			e.FingerMove(a)
			other := off(a, e.pitch()*step, 0)
			b.ReportAllocs()
			b.ResetTimer()
			for i := range b.N {
				if i%2 == 0 {
					e.FingerMove(other)
				} else {
					e.FingerMove(a)
				}
			}
			b.StopTimer()
			e.FingerCancel()
		})
	}
}

// A drag makes nothing of the page anew, and a press that aims with the mouse
// asks for a frame only when the point changes.
func TestEditorDragRebuildsNothing(t *testing.T) {
	e := editorIn(t, "pavilion", 390, 760)
	from, a := e.slot("红方兵"), e.on(sq(3, 5))
	n := len(e.Remakes())
	e.FingerDown(from)
	for i := range 40 {
		e.FingerMove(off(a, float32(i*5), float32(i%7)))
	}
	e.FingerUp(e.on(sq(8, 5)))
	for _, r := range e.Remakes()[n:] {
		if r.Remade() {
			t.Errorf("%s made %d nodes anew (%s)", r.At, r.Made, r.Cause)
		}
	}
	e.sync()
	// Still picked: the mouse aims.
	e.MoveTo(a)
	e.settle() // the scene's picture is there
	e.Press(a, 0)
	still := string(e.Image().Pix)
	e.MoveTo(off(a, 3, 2))
	if same, asks := string(e.Image().Pix) == still, e.FrameRequested(); !same || asks {
		t.Errorf("a move within the point: the page is the same %v, more frames asked %v", same, asks)
	}
	e.MoveTo(e.on(sq(4, 5)))
	if string(e.Image().Pix) == still {
		t.Error("the ring did not follow to the next point")
	}
	e.Release(e.on(sq(4, 5)))
	e.sync()
	if e.FrameRequested() {
		t.Error("frames go on after the press ended")
	}
}

// Entering and leaving the page many times leaves no goroutine behind.
func TestEditorLeavesNothing(t *testing.T) {
	g := startEditor(t)
	round := func() {
		from := g.center("红方兵，还可放 5 枚")
		g.FingerDown(from)
		g.FingerMove(ui.Point{X: from.X, Y: from.Y - 40})
		g.FingerMove(g.at(sq(0, 6)))
		g.FingerUp(g.at(sq(0, 6)))
		g.sync()
		g.core.StudyClear()
		g.sync()
		g.a.Router.Back()
		g.sync()
		click(t, g.Tester, "模拟棋局")
		g.sync()
		if _, ok := g.Find("继续"); ok {
			click(t, g.Tester, "继续")
			g.sync()
		}
	}
	for range 3 {
		round()
	}
	time.Sleep(20 * time.Millisecond)
	before := runtime.NumGoroutine()
	for range 30 {
		round()
	}
	time.Sleep(20 * time.Millisecond)
	if after := runtime.NumGoroutine(); after > before+2 {
		t.Errorf("%d goroutines after 30 more rounds, %d before", after, before)
	}
}
