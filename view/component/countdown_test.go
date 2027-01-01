package component

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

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
		GameBoard(func() board.Snapshot { return board.Snapshot{} }, func() *skin.Skin { return look }, func() bool { return true }, nil, nil, nil, nil, left.Get, nil)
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

// Pieces on both sides of the river do not cover the number, and a tap on the
// number is a tap on the piece under it. The words of a refused move cover it.
func TestCountdownOverPieces(t *testing.T) {
	for _, id := range []string{settings.SkinPavilion, settings.SkinChunxiao} {
		look := skin.Of(id)
		var snap board.Snapshot
		snap.Selected = board.NoSquare
		below := board.FromView(4, 5, false)
		// Black pieces: all the red there is belongs to the number.
		for _, sq := range []rules.Square{below, board.FromView(4, 4, false)} {
			snap.Squares[sq] = board.Cell{Piece: rules.Piece{Kind: rules.Rook, Color: rules.Black}}
		}
		data := ui.NewSignalFunc(snap, nil)
		var taps []rules.Square
		tt := ui.NewTester(func() {
			GameBoard(data.Get, func() *skin.Skin { return look }, func() bool { return true }, func(sq rules.Square) { taps = append(taps, sq) }, nil, nil, nil, func() int { return 8 }, nil)
		}, 360, 400)
		t.Cleanup(tt.Close)
		tt.Frame()
		g := fit(look, ui.Rect{W: 360, H: 400})
		x, y := g.point(4, 4.5)
		red := func() int {
			img, n := tt.Image(), 0
			for dy := -int(12 * g.k); dy <= int(12*g.k); dy++ {
				for dx := -int(9 * g.k); dx <= int(9*g.k); dx++ {
					if c := img.RGBAAt(int(x)+dx, int(y)+dy); int(c.R) > int(c.G)+80 && int(c.R) > int(c.B)+80 {
						n++
					}
				}
			}
			return n
		}
		full := red()
		if full < 100 {
			t.Errorf("%s: %d red pixels between two pieces, want the whole number", id, full)
		}
		tt.ClickAt(ui.Point{X: x, Y: y + 6*g.k})
		if len(taps) != 1 || taps[0] != below {
			t.Errorf("%s: a tap on the number reached %v, want the piece under it, %v", id, taps, below)
		}

		snap.Selected = below
		data.Set(snap)
		tt.Frame()
		snap.Refused, snap.KingBound = 1, true
		data.Set(snap)
		tt.Frame()
		tt.Advance(100 * time.Millisecond)
		if n := red(); n > full/2 {
			t.Errorf("%s: %d of %d red pixels under the words of a refusal", id, n, full)
		}
	}
}
