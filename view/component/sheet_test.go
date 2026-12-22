package component

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
)

// A sheet floats 10 off the sides and the bottom of what the system's bars or
// the keyboard leave. One too tall for the window scrolls, its main action in
// view.
func TestSheetFloats(t *testing.T) {
	looks := map[string]func() skin.Overlay{"app": AppOverlay}
	for _, id := range []string{"pavilion", "chunxiao"} {
		looks[id] = func() skin.Overlay { return skin.Of(id).Overlay }
	}
	for name, look := range looks {
		for _, size := range [][2]float32{{320, 568}, {360, 700}, {390, 844}, {430, 932}, {640, 360}} {
			for _, bottom := range []float32{0, 34, 200} {
				for _, tall := range []bool{false, true} {
					at := fmt.Sprintf("%s %v bottom %v tall %v", name, size, bottom, tall)
					tt := start(t, func() {
						SkinSheet(ui.NewSignal(true), look, func() string { return "title" }, func() {
							height := float32(40)
							if tall {
								height = 1200
							}
							ui.Box().Label("body").Style(s.NoShrink(true), s.Height(height))
						}, func() { ui.Box().Label("action").Style(s.NoShrink(true), s.Height(48)) })
					})
					tt.Resize(size[0], size[1])
					tt.SetInsets(20, 0, bottom, 0)
					tt.Frame()
					tt.Advance(time.Second)
					panel, _ := tt.Find("title")
					w := min(size[0]-20, 480)
					if panel.X != (size[0]-w)/2 || panel.W != w || panel.Y+panel.H != size[1]-bottom-10 || panel.Y < 30 {
						t.Errorf("%s: the sheet at %v", at, panel)
					}
					action, _ := tt.Find("action")
					if action.H != 48 || action.Y < panel.Y+49 || action.Y+action.H != panel.Y+panel.H-16 {
						t.Errorf("%s: the action at %v in %v", at, action, panel)
					}
				}
			}
		}
	}
}
