package component

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/core/settings"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// The user's last seconds stand on the river, in seal red, and go with them.
func TestCountdownOnRiver(t *testing.T) {
	left := ui.NewSignal(7)
	look := skin.Of(settings.SkinPavilion)
	tt := ui.NewTester(func() {
		GameBoard(func() board.Snapshot { return board.Snapshot{} }, func() *skin.Skin { return look }, func() bool { return true }, nil, nil, nil, nil, left.Get)
	}, 360, 400)
	t.Cleanup(tt.Close)
	tt.Frame()
	g := fit(look, ui.Rect{W: 360, H: 400})
	x, y := g.point(4, 4.5)
	red := func() int {
		img, n := tt.Image(), 0
		half := int(theme.BoardPitch * g.k / 2)
		for dy := -half; dy <= half; dy++ {
			for dx := -half; dx <= half; dx++ {
				c := img.RGBAAt(int(x)+dx, int(y)+dy)
				if int(c.R) > int(c.G)+80 && int(c.R) > int(c.B)+80 {
					n++
				}
			}
		}
		return n
	}
	if n := red(); n < 20 {
		t.Errorf("with 7 seconds left, %d red pixels in the middle of the river, want the number", n)
	}
	left.Set(0)
	tt.Frame()
	if n := red(); n != 0 {
		t.Errorf("with no seconds left, %d red pixels in the middle of the river, want none", n)
	}
}
