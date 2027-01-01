package component

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/core/settings"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
)

// BenchmarkBoardMouse is the mouse over a board, a frame an operation: lying
// still, moving within a square, going from piece to piece, dragging a piece
// about, and a whole move by two clicks (its frames until it has landed).
func BenchmarkBoardMouse(b *testing.B) {
	look := skin.Of(settings.SkinPavilion)
	var core *board.Board
	var g *rules.Game
	snap := ui.NewSignalFunc(board.Snapshot{}, nil)
	reset := func() {
		g, _ = rules.NewGame(rules.StartFEN, rules.Options{})
		core = board.NewXiangqi(rules.StartFEN, g, true, true)
		snap.Set(core.Snapshot())
	}
	reset()
	tt := ui.NewTester(func() {
		Board(snap.Get, func() *skin.Skin { return look }, func() bool { return true }, func(sq rules.Square) {
			if m, ok := core.Tap(sq); ok {
				g.Play(m)
				core.Update()
			}
			snap.Set(core.Snapshot())
		}, nil, nil, nil, nil)
	}, 460, 560)
	defer tt.Close()
	tt.Frame()
	at := func(col, row float32) ui.Point {
		x, y := fit(look, ui.Rect{W: 460, H: 560}).point(col, row)
		return ui.Point{X: x, Y: y}
	}
	steps := []struct {
		name string
		step func(i int)
	}{
		{"still", func(int) { tt.Advance(16 * time.Millisecond) }},
		{"same-square", func(i int) {
			p := at(4, 9)
			tt.MoveTo(ui.Point{X: p.X + float32(i%5), Y: p.Y})
			tt.Advance(16 * time.Millisecond)
		}},
		{"next-square", func(i int) { tt.MoveTo(at(float32(i%9), 9)); tt.Advance(16 * time.Millisecond) }},
		{"drag", func(i int) { tt.MoveTo(at(float32(i%9), 5+float32(i%3))); tt.Advance(16 * time.Millisecond) }},
		{"move", func(int) {
			reset()
			tt.ClickAt(at(1, 9))
			tt.ClickAt(at(2, 7))
			for range 40 {
				tt.Advance(16 * time.Millisecond)
			}
		}},
	}
	for _, s := range steps {
		b.Run(s.name, func(b *testing.B) {
			reset()
			tt.MoveTo(at(4, 9))
			tt.Advance(time.Second)
			if s.name == "drag" {
				tt.Press(at(1, 9), 0)
			}
			before := tt.Stats()
			b.ReportAllocs()
			b.ResetTimer()
			for i := range b.N {
				s.step(i)
			}
			b.StopTimer()
			b.ReportMetric(float64(tt.Stats().Painted-before.Painted)/float64(b.N), "paints/op")
			if s.name == "drag" {
				tt.Release(at(1, 9))
				tt.Advance(time.Second)
			}
		})
	}
}
