package component

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/assets"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// The names the packaged fonts are registered under.
const (
	kai  = "XJKai"
	song = "XJSong"
)

func init() {
	for _, f := range []struct {
		data []byte
		name string
	}{
		{assets.KaiRegular, kai},
		{assets.KaiMedium, kai},
		{assets.Song, song},
	} {
		if err := ui.RegisterFont(f.data, f.name); err != nil {
			panic(err) // an embedded file
		}
	}
}

// Font is a font family of the visual spec as a style; the piece faces and the
// river, which are off the type scale, use it directly. The packaged fonts hold
// only some characters: the system's font draws any other.
func Font(f theme.Family) s.Attr {
	switch f {
	case theme.FamilyKai:
		return s.Font(kai)
	case theme.FamilySong:
		return s.Font(song)
	case theme.FamilyVs:
		return s.Font("Georgia, serif")
	}
	return s.Of() // 黑体 is the system's
}

// TextStyle is a step of the type scale as a style.
func TextStyle(t theme.TextStyle) s.Attr {
	return s.Of(Font(t.Family), s.FontSize(t.Size), s.FixedLineHeight(t.LineHeight), s.FontWeight(t.Weight), s.Italic(t.Italic))
}
