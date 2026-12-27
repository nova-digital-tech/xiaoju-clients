package component

import (
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/assets"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// The codes of the preset avatars (API doc §3.3).
const (
	AvatarMale     = "m"
	AvatarFemale   = "f"
	AvatarTraveler = "k"
)

// AvatarComputer is the computer's avatar, which no account has.
const AvatarComputer = "computer"

// portrait is an avatar's picture and how it is cropped (visual spec 3.10):
// its side in diameters of the circle, and the point of it, in fractions of
// the side, that lies in the circle's middle.
type portrait struct {
	// image decodes the picture the first time it shows and keeps it: the four
	// take 4 ms together, and the first page shows none of them.
	image      func() *ui.Bitmap
	side, x, y float32
}

var (
	male     = portrait{bitmap(assets.AvatarM), 1.25, 0.5, 0.44}
	female   = portrait{bitmap(assets.AvatarF), 1.25, 0.56, 0.44}
	computer = portrait{bitmap(assets.AvatarBot), 1.25, 0.5, 0.46}
	traveler = portrait{bitmap(assets.AvatarK), 1.05, 0.5, 0.45}
)

// decodeBitmap decodes a picture; a test counts with it.
var decodeBitmap = ui.DecodeBitmap

func bitmap(data []byte) func() *ui.Bitmap {
	return sync.OnceValue(func() *ui.Bitmap {
		b, err := decodeBitmap(data)
		if err != nil {
			panic(err) // an embedded file
		}
		return b
	})
}

// portraitOf is the picture of an avatar: a preset code; nil shows as the male preset.
// shortcut: the address of a WeChat or QQ avatar shows as the male preset; load it once those log-ins exist.
func portraitOf(avatar *string) portrait {
	switch {
	case avatar == nil:
		return male
	case *avatar == AvatarFemale:
		return female
	case *avatar == AvatarTraveler:
		return traveler
	case *avatar == AvatarComputer:
		return computer
	}
	return male
}

// Avatar is a player's round picture, diameter wide. avatar gives what the
// account holds (protocol.Me).
func Avatar(diameter float32, avatar func() *string) ui.Element {
	return AvatarSized(func() float32 { return diameter }, avatar)
}

// AvatarSized is Avatar with a diameter that may change, as with the skin.
func AvatarSized(diameter func() float32, avatar func() *string) ui.Element {
	return ui.Box().AccessHidden(true).Style(s.Dynamic(func() s.Attr { return s.Size(s.Px(diameter()), s.Px(diameter())) }), s.NoShrink(true),
		s.Radius(theme.RadiusFull), s.Overflow(s.Clip), s.Background(theme.SurfaceSoft)).Children(func() {
		ui.Image(func() ui.ImageSource { return portraitOf(avatar()).image() }).Style(s.Position(s.Absolute), s.Dynamic(func() s.Attr {
			p, diameter := portraitOf(avatar()), diameter()
			side := p.side * diameter
			return s.Of(s.Size(s.Px(side), s.Px(side)), s.Left(diameter/2-p.x*side), s.Top(diameter/2-p.y*side))
		}))
	})
}
