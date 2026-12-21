package component

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// A skin's button that cannot be pressed shows faded: its face is lighter
// than the same button's that can.
func TestSkinButtonDisabled(t *testing.T) {
	off := ui.NewSignal(false)
	look := func() skin.Button {
		return skin.Button{Face: ui.LinearGradient{From: theme.Ink, To: theme.Ink}, Edge: theme.Ink, Ink: theme.Paper}
	}
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Background(theme.Paper), s.Size(s.Fill, s.Fill), s.Padding(theme.Space16)).Children(func() {
			SkinButton(look, Normal, "复盘", func() {}).Disabled(off.Get)
		})
	}, 200, 80)
	defer tt.Close()
	tt.Frame()
	r := find(t, tt, "复盘")
	at := func() uint8 { return tt.Image().RGBAAt(int(r.X+4), int(r.Y+r.H/2)).R }
	on := at()
	off.Set(true)
	tt.Frame()
	if faded := at(); faded <= on {
		t.Errorf("the disabled face is not lighter: %d, enabled %d", faded, on)
	}
}
