package component

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core/settings"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
)

// BenchmarkModeCards is the mouse over three mode cards, a frame an
// operation: lying still, moving within a card, and going from card to card.
// Nothing is built again, and no picture is parsed or drawn to pixels again.
func BenchmarkModeCards(b *testing.B) {
	words := func(v string) func() string { return func() string { return v } }
	size := func(v float32) func() float32 { return func() float32 { return v } }
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Padding(20), s.Gap(15)).Children(func() {
			for _, kind := range []ModeKind{ModeRated, ModeFree, ModeComputer} {
				ModeCard(Mode{Kind: kind, Title: words("棋力测评"), Note: words("正式匹配 · 计入测评分"), Summary: words("童生·拔萃 · 456 分")}, size(20), size(13), func() {}).Style(s.Height(132))
			}
		})
	}, 390, 760)
	defer tt.Close()
	tt.Advance(time.Second)
	for name, step := range map[string]func(i int){
		"still":     func(int) {},
		"same-card": func(i int) { tt.MoveTo(ui.Point{X: 60 + float32(i%200), Y: 80}) },
		"next-card": func(i int) { tt.MoveTo(ui.Point{X: 200, Y: 80 + 147*float32(i%3)}) },
	} {
		b.Run(name, func(b *testing.B) {
			from := len(tt.Remakes())
			b.ReportAllocs()
			for i := range b.N {
				step(i)
				tt.Advance(16 * time.Millisecond)
			}
			if n := len(tt.Remakes()) - from; n > 0 {
				b.Errorf("%d parts were built again", n)
			}
		})
	}
}

// BenchmarkHandicapMouse is the mouse over the four-row board, a frame an
// operation: lying still, moving within a piece's cell, going from piece to
// piece, and giving a piece and taking it back.
func BenchmarkHandicapMouse(b *testing.B) {
	look, marks := skin.Of(settings.SkinPavilion), ui.NewSignal(Handicap{})
	tt := ui.NewTester(func() {
		HandicapBoard(func() rules.Color { return rules.Red }, marks.Get, func() *skin.Skin { return look }, func(sq rules.Square) {
			m := marks.Peek()
			m[sq] = !m[sq]
			marks.Set(m)
		})
	}, 400, 300)
	defer tt.Close()
	tt.Advance(time.Second)
	at := func(file int) ui.Point {
		x, y := HandicapPoint(HandicapWidth, rules.NewSquare(file, 0))
		return ui.Point{X: x, Y: y}
	}
	for name, step := range map[string]func(i int){
		"still":      func(int) {},
		"same-piece": func(i int) { p := at(0); tt.MoveTo(ui.Point{X: p.X + float32(i%5), Y: p.Y}) },
		"next-piece": func(i int) { tt.MoveTo(at(i % 4)) },
		"give":       func(int) { tt.ClickAt(at(1)) },
	} {
		b.Run(name, func(b *testing.B) {
			from := len(tt.Remakes())
			b.ReportAllocs()
			for i := range b.N {
				step(i)
				tt.Advance(16 * time.Millisecond)
			}
			if n := len(tt.Remakes()) - from; n > 0 {
				b.Errorf("%d parts were built again", n)
			}
		})
	}
}

// BenchmarkModeCardsBuild makes the three cards of the xiangqi page and lays
// them out, an operation a window: the rated card and the computer's have a
// short form, free play has none. nodes/op is how many elements say text.
func BenchmarkModeCardsBuild(b *testing.B) {
	words := func(v string) func() string { return func() string { return v } }
	size := func(v float32) func() float32 { return func() float32 { return v } }
	b.ReportAllocs()
	texts := 0
	for range b.N {
		tt := ui.NewTester(func() {
			ui.Column().Style(s.Padding(20), s.Gap(15)).Children(func() {
				ModeCard(Mode{Kind: ModeRated, Title: words("棋力测评"), Note: words("正式匹配 · 计入测评分"), Summary: words("童生·拔萃"), Short: words("童生·拔萃"), Tail: words("· 456 分")}, size(20), size(13), func() {}).Style(s.Height(132))
				ModeCard(Mode{Kind: ModeFree, Title: words("自由场"), Note: words("随机匹配 · 不计分"), Summary: words("32 局 · 18 胜")}, size(20), size(13), func() {}).Style(s.Height(132))
				ModeCard(Mode{Kind: ModeComputer, Title: words("人机对战"), Note: words("选择难度 · 可让子"), Summary: words("入门 · 初级 · 中级 · 高级"), Short: words("入门 至 高级")}, size(20), size(13), func() {}).Style(s.Height(132))
			})
		}, 390, 760)
		tt.Frame()
		texts = len(tt.Texts())
		tt.Close()
	}
	b.ReportMetric(float64(texts), "texts/op")
}
