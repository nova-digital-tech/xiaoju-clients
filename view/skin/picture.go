package skin

import (
	"sync"
	"weak"

	"github.com/egoist/mygo/ui"
)

// Picture is an embedded picture of a scene, decoded when it is to show.
// Skins are built as the app starts, and a decoded scene takes megabytes.
type Picture struct {
	data []byte

	mu      sync.Mutex
	decoded weak.Pointer[ui.Bitmap]
	// decoding is closed when the goroutine that decodes the picture now has
	// it or failed; nil while none does.
	decoding chan struct{}
}

// Decode decodes a picture. Tests replace it.
var Decode = ui.DecodeBitmap

// Ready is the picture if it is decoded and still in use somewhere, nil
// otherwise. It never decodes and never waits: what draws a scene asks this,
// and has Load called on another goroutine when it gets nil.
func (p *Picture) Ready() *ui.Bitmap {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.decoded.Value()
}

// Load is the picture, decoded unless it is in use already. It stays in
// memory while the caller keeps it, which what shows it does as long as it
// shows, transitions included; the garbage collector takes it after.
//
// Not Bitmap.ReleasePixels: from then on MyGo decodes the picture for every
// texture it makes, and it makes them again each time a window drew nothing
// for two seconds, so a move after some thought would wait for a decoding.
//
// It may be called on any goroutine: decoding is work on the bytes alone, the
// texture is made when the bitmap is first drawn. A picture is decoded by one
// caller at a time; another that asks meanwhile waits for that one, which is
// shorter than decoding it over. So a scene, which takes 11 to 20 ms, is
// loaded away from the main thread. The lock is not held while decoding.
func (p *Picture) Load() (*ui.Bitmap, error) {
	for {
		p.mu.Lock()
		if b := p.decoded.Value(); b != nil {
			p.mu.Unlock()
			return b, nil
		}
		wait := p.decoding
		if wait == nil {
			break
		}
		p.mu.Unlock()
		<-wait // then look again: it is there while its decoder keeps it
	}
	done := make(chan struct{})
	p.decoding = done
	p.mu.Unlock()

	b, err := Decode(p.data)
	p.mu.Lock()
	if err == nil {
		p.decoded = weak.Make(b)
	}
	p.decoding = nil
	p.mu.Unlock()
	close(done)
	return b, err
}

// Bitmap is Load for a small picture, a preview or the rough of a scene,
// which the main thread decodes where it draws it (a millisecond or less).
func (p *Picture) Bitmap() *ui.Bitmap {
	b, err := p.Load()
	if err != nil {
		panic(err) // an embedded file
	}
	return b
}

// Forget makes the picture as if it had never been decoded, though something
// may still hold the bitmap: the next Load decodes it again. For the tests,
// which start cold whatever an earlier test's window still keeps.
func (p *Picture) Forget() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.decoded = weak.Pointer[ui.Bitmap]{}
}
