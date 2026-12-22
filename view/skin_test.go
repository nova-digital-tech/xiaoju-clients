package view

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core/settings"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
)

// What is drawn from the current skin is drawn again in the other's colours
// when the core's skin id changes.
func TestSkinChange(t *testing.T) {
	f := &fakeCore{}
	a := New(f)
	tt := ui.NewTester(func() {
		a.attach(ui.Current())
		// The upper half takes the colour in a style, the lower half paints it.
		ui.Box().Style(s.Size(s.Fill, s.Px(20)), s.Dynamic(func() s.Attr { return s.Background(a.Skin.Get().PieceRed) }))
		var board ui.Element
		ui.Box().Ref(&board).Style(s.Size(s.Fill, s.Px(20))).Draw(func(p *ui.Painter, r ui.Rect) {
			p.Fill(r, a.Skin.Peek().PieceRed, 0)
		})
		ui.Effect(func() {
			a.Skin.Get()
			board.Repaint()
		})
	}, 40, 40)
	defer tt.Close()
	check := func(id string) {
		t.Helper()
		tt.Frame()
		want := skin.Of(id).PieceRed
		for _, y := range []int{10, 30} {
			if got := tt.Image().RGBAAt(20, y); got.R != want.R || got.G != want.G || got.B != want.B {
				t.Errorf("skin %q at %d: drawn %v, want %v", id, y, got, want)
			}
		}
	}
	check(settings.DefaultSkin)
	for _, id := range []string{settings.SkinChunxiao, settings.SkinPavilion} {
		f.l.Snapshot(settings.Snapshot{Skin: id})
		check(id)
	}
}
