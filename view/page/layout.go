package page

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// How a page with a board is laid out for the window's size (product doc
// §15.1.1): the phone's portrait layout, the same with more room, or three
// columns.
const (
	bandNarrow = iota
	bandMedium
	bandWide
)

func bandOf(w, h float32) int {
	switch {
	case w > h && w >= theme.WideLeastWidth && h >= theme.WideLeastHeight:
		return bandWide
	case w >= theme.MediumWidth:
		return bandMedium
	}
	return bandNarrow
}

// Wide is whether a page with a board has its wide layout in a window w by h.
func Wide(w, h float32) bool { return bandOf(w, h) == bandWide }

// boardRef is a skin's board in the draft's units, with what the formulas of
// the draft (GameLayout of the Design System) take from it. A layout's k is
// how many times this size its board is.
type boardRef struct {
	w, h, pitch float32
	frame       float32 // the width with the table's, for the board's
	over        float32 // how far over the top the board's face begins
}

func refOf(stacked bool) boardRef {
	if stacked {
		return boardRef{w: 342, h: 396, pitch: 36, frame: 1, over: 1}
	}
	return boardRef{w: 322, h: 377, pitch: 35, frame: 350. / 322}
}

// boardAt is the place of the Board element of a board k times the draft's,
// its middle at cx and its top at top.
func boardAt(look *skin.Skin, cx, top, k float32) ui.Rect {
	ref := refOf(look.Stacked)
	w, h := component.BoardSize(look)
	z := k * ref.pitch / theme.BoardPitch
	return ui.Rect{X: cx - w*z/2, Y: top - ref.over*k, W: w * z, H: h * z}
}

func clamp(v, least, most float32) float32 { return max(least, min(most, v)) }

// columns are the three columns of a wide window, for every page with a board.
// Both side panels are laid out at theme.PanelWidth by theme.PanelHeight and
// shown unit times that.
type columns struct {
	k, top      float32 // the board
	left, right float32 // where the side panels begin
	unit        float32
	panelTop    float32
	tools       float32 // the middle of the row under the board
}

func columnsOf(w, h float32, stacked bool) columns {
	ref := refOf(stacked)
	margin, gap := clamp(w*0.019, 12, 48), clamp(w*0.018, 12, 32)
	side := clamp(min(w*0.229, h*0.365), 240, 360)
	rows, tight, up := float32(166), float32(26), float32(13)
	if stacked {
		rows, tight, up = 122, 22, 7
	}
	// The board is BoardGrow of what its room gave it before, where the side
	// panels keep 10 from the window and the table's edge and the tools their
	// rows.
	room, table := w-2*(side+margin+gap), ref.w*ref.frame
	k := min(room/table, (h-rows)/ref.h, 1120/ref.w)
	k = min(k*theme.BoardGrow, (room+2*(margin-10))/table, (h-rows+tight)/ref.h)
	c := columns{k: k, top: (h-ref.h*k)/2 - up, left: (w-k*ref.w*ref.frame)/2 - gap - side, unit: side / theme.PanelWidth}
	c.right = w - c.left - side
	c.panelTop = (h - theme.PanelHeight*c.unit) / 2
	c.tools = c.top + ref.h*k + 26*clamp(k, 0.93, 1.35)
	return c
}

// gameLayout is where the parts of a game's page are in the room w by h
// between the system's bars.
type gameLayout struct {
	w, h float32
	band int
	columns

	// The rest is of the portrait layouts.
	start   float32 // the top of the plates, or of the opponent's
	bottom  float32 // the top of the user's, over which the row of tools ends
	span    float32 // how wide the parts beside the board spread
	plate   float32 // a plate's height, pz times its size where they lie side by side
	pz      float32
	titleY  float32 // the middle of the mode's name
	keyX    float32 // the middles of the keys at the bottom, beside the page's
	keyY    float32
	stacked bool
}

func gameLayoutOf(w, h float32, stacked bool) gameLayout {
	l := gameLayout{w: w, h: h, band: bandOf(w, h), stacked: stacked}
	if l.band == bandWide {
		l.columns = columnsOf(w, h, stacked)
		return l
	}
	ref := refOf(stacked)
	f := clamp((h-548)/212, 0, 1)
	l.pz = min(1.24, (w-14)/344, 0.90+0.23*f)
	limit := min(w-16, 720)
	head, foot, above, below := 28+8*f, 52+6*f, 32+6*f, 55+12*f
	l.plate = 62 * l.pz
	plates, across, at := l.plate, min(w-6, 760)/ref.frame, float32(0.40)
	if stacked {
		head, foot, above, below = 22+14*f, 44+14*f, 26+6*f, 36+9*f
		l.plate = 42 + 8*f
		plates, across, at = 2*l.plate, limit, 0.47
	}
	fixed := head + foot + plates + above + below
	// BoardGrow of what the room gave it before, while 3 are left beside it;
	// what it then takes of the height, 6 at most, comes off the row above it.
	l.k = max(0, min(across/ref.w, (h-fixed)/ref.h))
	l.k = max(0, min(l.k*theme.BoardGrow, (w-6)/ref.w, (h-fixed+6)/ref.h))
	slack := max(0, h-fixed-ref.h*l.k)
	l.start = head + 0.43*slack
	l.top = l.start + l.plate + above - max(0, fixed+ref.h*l.k-h)
	l.span = min(limit, max(min(w-16, 360), ref.w*l.k+8))
	l.bottom = l.top + ref.h*l.k + below
	l.tools = l.top + ref.h*l.k + below*at
	l.titleY = head/2 + min(14, slack*0.13)
	l.keyX = min(l.span/2-24, 338)
	l.keyY = h - foot/2 - min(slack*0.14, 32)
	return l
}

// studyLayout is where the parts of the pages without an opponent are, the
// editor, the simulation and the replays: in a wide window the columns of a
// game's page, else a head over the board and a foot under it, both as wide as
// the page allows.
type studyLayout struct {
	w, h float32
	band int
	columns
	width         float32
	headTop, head float32
	footTop, foot float32
	stacked       bool
}

func studyLayoutOf(w, h float32, stacked bool) studyLayout {
	l := studyLayout{w: w, h: h, band: bandOf(w, h), stacked: stacked}
	if l.band == bandWide {
		l.columns = columnsOf(w, h, stacked)
		return l
	}
	ref := refOf(stacked)
	margin, gap := clamp((h-460)*0.045, 7, 20), clamp(h*0.015, 7, 18)
	l.head, l.foot = clamp(h*0.103, 58, 82), clamp(h*0.24, 144, 198)
	space := h - 2*margin - 2*gap - l.head - l.foot
	l.k = min((w-2*margin)/ref.w, space/ref.h, 610/ref.w)
	l.k = min(l.k*theme.BoardGrow, (w-10)/ref.w, (space+2*(margin-5))/ref.h) // 5 are left around it
	l.top = (h + l.head - l.foot - ref.h*l.k) / 2
	l.width = min(w-2*margin, 620)
	l.headTop, l.footTop = l.top-gap-l.head, l.top+ref.h*l.k+gap
	return l
}

// around is the scale of what lies around the board and does not grow with it
// without end: the pieces taken and the board's tools.
func (l gameLayout) around() float32 { return clamp(l.k, 0.93, 1.35) }

// aboveY is the middle of the row over the board.
func (l gameLayout) aboveY() float32 { return l.top - 15*l.around() }

// edge is where the board begins, from the left and from the right.
func (l gameLayout) edge() float32 { return (l.w - refOf(l.stacked).w*l.k) / 2 }

// resultLayout is the draft's page of a game's end: laid out at w by h and
// shown z times that, its corner at x, y.
type resultLayout struct {
	x, y, z float32
	resultPage
}

// resultPage is a page of the draft's resultPane, in its own units.
type resultPage struct {
	w, h           float32
	k, boardY      float32 // the board drawn in, and its middle
	peekK, peekY   float32 // enlarged
	titleX, titleY float32
	theirs, mine   ui.Point
	plate          float32 // the plates' scale
	mid, across    float32 // the middle and the width of the text and the keys
	text, detail   float32 // their tops
	keys           float32
}

var resultPages = [...]resultPage{
	bandNarrow: {w: 360, h: 700, k: 0.8, boardY: 287, peekK: 1, peekY: 337, titleX: 180, titleY: 37,
		theirs: ui.Point{X: 8, Y: 54}, mine: ui.Point{X: 186, Y: 54}, plate: 1, mid: 180, across: 316, text: 470, detail: 508, keys: 567},
	bandMedium: {w: 640, h: 820, k: 1.07, boardY: 355, peekK: 1.34, peekY: 406, titleX: 320, titleY: 29,
		theirs: ui.Point{X: 51, Y: 48}, mine: ui.Point{X: 368, Y: 48}, plate: 1.33, mid: 320, across: 424, text: 589, detail: 633, keys: 693},
	bandWide: {w: 1280, h: 800, k: 1.5, boardY: 395, peekK: 1.57, peekY: 399, titleX: 181, titleY: 57,
		theirs: ui.Point{X: 46, Y: 111}, mine: ui.Point{X: 46, Y: 642}, plate: 1.63, mid: 181, across: 264, text: 292, detail: 354, keys: 448},
}

func (l gameLayout) result() resultLayout {
	r := resultLayout{resultPage: resultPages[l.band]}
	r.z = min(l.w/r.w, l.h/r.h, 1.5)
	r.x, r.y = (l.w-r.w*r.z)/2, (l.h-r.h*r.z)/2
	return r
}

// board is the result's board, enlarged or not.
func (r resultLayout) board(look *skin.Skin, peek bool) ui.Rect {
	k, y := r.k, r.boardY
	if peek {
		k, y = r.peekK, r.peekY
	}
	// From the middle of the draft's board to its top.
	up := float32(188)
	if look.Stacked {
		up = 195
	}
	return boardAt(look, r.x+r.z*r.w/2, r.y+r.z*(y-up*k), r.z*k)
}

// keyboardLeast is more than any system's bar at the bottom of a screen and
// less than any keyboard.
// shortcut: MyGo gives one inset for both; use its own when it tells them apart.
const keyboardLeast = 120

// pageRoom is the window's size between the system's bars. A keyboard lies over
// the page and takes nothing from it, or the board would shrink under the chat.
func pageRoom() func() ui.Size {
	c := ui.Current()
	bar := float32(0)
	return ui.NewMemo(func() ui.Size {
		v, in := c.Size().Get(), c.SafeArea().Get()
		if in.Bottom < keyboardLeast {
			bar = in.Bottom
		}
		return ui.Size{Width: v.Width - in.Left - in.Right, Height: v.Height - in.Top - bar}
	}).Get
}

// pageRise is the height over homeLeast at which a page's sizes stop growing: the
// draft draws its pages from 548 up to 840.
const pageRise = 840 - homeLeast

// grownAt is how far a page h high has grown, from 0 at homeLeast to 1.
func grownAt(h float32) float32 { return clamp((h-homeLeast)/pageRise, 0, 1) }

// byHeight makes the styles that follow the window's height: of gets how far the
// page has grown (grownAt), and each page keeps its own sizes at the two ends.
func byHeight() func(of func(f float32) s.Attr) s.Attr {
	size := pageRoom()
	grown := ui.NewMemo(func() float32 { return grownAt(size().Height) }).Get
	return func(of func(f float32) s.Attr) s.Attr { return s.Dynamic(func() s.Attr { return of(grown()) }) }
}

// gameRoom follows the window with the layout of a game's page.
func gameRoom(e Env) func() gameLayout {
	size := pageRoom()
	return ui.NewMemo(func() gameLayout {
		v := size()
		return gameLayoutOf(v.Width, v.Height, e.Skin.Get().Stacked)
	}).Get
}

// at places an element in its page.
func at(r func() ui.Rect) s.Attr {
	return s.Of(s.Position(s.Absolute), s.Dynamic(func() s.Attr {
		v := r()
		return s.Of(s.Left(v.X), s.Top(v.Y), s.Width(v.W), s.Height(v.H))
	}))
}

// scaled places an element that is laid out at r's size and shown k times that
// from r's corner.
func scaled(r func() (r ui.Rect, k float32)) s.Attr {
	return s.Of(at(func() ui.Rect { v, _ := r(); return v }), s.Origin(0, 0), s.Dynamic(func() s.Attr { _, k := r(); return s.Scale(k) }))
}
