package component

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/assets"
)

// An avatar's picture is decoded the first time it shows, once however many
// places show it, and the others not at all.
func TestAvatarsDecodedWhenShown(t *testing.T) {
	n, decode := 0, decodeBitmap
	decodeBitmap = func(data []byte) (*ui.Bitmap, error) { n++; return decode(data) }
	t.Cleanup(func() { decodeBitmap = decode })
	// Portraits of this test's own: those of the package may be decoded by now.
	old := [...]portrait{male, female, computer, traveler}
	t.Cleanup(func() { male, female, computer, traveler = old[0], old[1], old[2], old[3] })
	male.image, female.image = bitmap(assets.AvatarM), bitmap(assets.AvatarF)
	computer.image, traveler.image = bitmap(assets.AvatarBot), bitmap(assets.AvatarK)
	if n != 0 {
		t.Fatalf("%d pictures decoded before any shows", n)
	}
	who := ui.NewSignal(AvatarFemale)
	tt := ui.NewTester(func() {
		for range 3 {
			Avatar(40, func() *string { v := who.Get(); return &v })
		}
	}, 300, 200)
	t.Cleanup(tt.Close)
	tt.Image()
	if n != 1 {
		t.Fatalf("three avatars of one picture decoded %d, want 1", n)
	}
	who.Set(AvatarTraveler)
	tt.Frame()
	tt.Image()
	who.Set(AvatarFemale)
	tt.Frame()
	tt.Image()
	if n != 2 {
		t.Errorf("two pictures shown, back and forth: decoded %d, want 2", n)
	}
}
