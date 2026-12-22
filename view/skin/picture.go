package skin

import (
	"weak"

	"github.com/egoist/mygo/ui"
)

// Picture is an embedded picture of a scene, decoded when it is to show.
// Skins are built as the app starts, and a decoded scene takes megabytes.
type Picture struct {
	data    []byte
	decoded weak.Pointer[ui.Bitmap]
}

// Decode decodes a picture. Tests replace it.
var Decode = ui.DecodeBitmap

// Bitmap is the picture, decoded unless it is in use already. It stays in
// memory while the caller keeps it, which what shows it does as long as it
// shows, transitions included; the garbage collector takes it after.
//
// Not Bitmap.ReleasePixels: from then on MyGo decodes the picture for every
// texture it makes, and it makes them again each time a window drew nothing
// for two seconds, so a move after some thought would wait for a decoding.
//
// Call it as something draws, on the main thread.
func (p *Picture) Bitmap() *ui.Bitmap {
	if b := p.decoded.Value(); b != nil {
		return b
	}
	b, err := Decode(p.data)
	if err != nil {
		panic(err) // an embedded file
	}
	p.decoded = weak.Make(b)
	return b
}
