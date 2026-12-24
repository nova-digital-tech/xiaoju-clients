package component

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

// LineIcon is a line drawing of the visual draft, in a box of box units a side, width its line's.
func LineIcon(box int, width float32, path string) *ui.SVG {
	return drawing(box, width, "none", path)
}

// FilledIcon is LineIcon with its inside filled.
func FilledIcon(box int, width float32, path string) *ui.SVG {
	return drawing(box, width, "currentColor", path)
}

func drawing(box int, width float32, fill, path string) *ui.SVG {
	return ui.MustParseSVG(fmt.Appendf(nil, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" fill="%s" stroke="currentColor" stroke-width="%g" stroke-linecap="round" stroke-linejoin="round"><path d="%s"/></svg>`,
		box, box, fill, width, path))
}
