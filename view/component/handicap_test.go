package component

import (
	"math"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core/settings"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

type handTest struct {
	*ui.Tester
	colour *ui.Signal[rules.Color]
	marks  *ui.Signal[Handicap]
	look   *ui.Signal[*skin.Skin]
	taps   []rules.Square
	box    ui.Rect
}

// startHand shows a handicap board width wide whose taps mark and unmark.
func startHand(t *testing.T, width float32) *handTest {
	t.Helper()
	h := &handTest{colour: ui.NewSignal(rules.Red), marks: ui.NewSignal(Handicap{}), look: ui.NewSignal(skin.Of(settings.SkinPavilion))}
	h.Tester = ui.NewTester(func() {
		ui.Column().Style(s.Width(width), s.Padding(20, 0)).Children(func() {
			HandicapBoard(h.colour.Get, h.marks.Get, h.look.Get, func(sq rules.Square) {
				h.taps = append(h.taps, sq)
				m := h.marks.Peek()
				m[sq] = !m[sq]
				h.marks.Set(m)
			})
		})
	}, 400, 300)
	t.Cleanup(h.Close)
	h.SetLocale("zh-Hans")
	h.Frame()
	box, ok := h.Find("让子棋盘")
	if !ok {
		t.Fatal("no board")
	}
	h.box = box
	return h
}

func (h *handTest) at(sq rules.Square, dx, dy float32) ui.Point {
	x, y := HandicapPoint(h.box.W, sq)
	pitch := h.box.W / theme.HandicapWide
	return ui.Point{X: h.box.X + x + dx*pitch, Y: h.box.Y + y + dy*pitch}
}

func near(a, b float32) bool { return math.Abs(float64(a-b)) < 0.01 }

// The board is 9.2 pitches wide and 4.3 high at every width, with the
// soldiers, the cannons, an empty rank and the back rank 0.6, 1.6, 2.6 and
// 3.6 pitches down and nine files from 0.6 pitches in; fifteen of its
// sixteen pieces can be given, each named once.
func TestHandicapGeometry(t *testing.T) {
	if !near(HandicapWidth, 312.8) {
		t.Errorf("the designed width is %v", HandicapWidth)
	}
	for _, width := range []float32{240, 276, 288, 308, 312.8} {
		h := startHand(t, width)
		pitch := width / 9.2
		if !near(h.box.W, width) || !near(h.box.H, 4.3*pitch) {
			t.Errorf("width %v: the board is %v by %v, want %v by %v", width, h.box.W, h.box.H, width, 4.3*pitch)
		}
		for rank, row := range map[int]float32{3: 0.6, 2: 1.6, 1: 2.6, 0: 3.6} {
			for file := range rules.Files {
				if x, y := HandicapPoint(width, rules.NewSquare(file, rank)); !near(x, (0.6+float32(file))*pitch) || !near(y, row*pitch) {
					t.Errorf("width %v: file %d rank %d is at %v, %v", width, file, rank, x, y)
				}
			}
		}
	}
	squares := HandicapSquares()
	if len(squares) != 15 || len(slices.Compact(slices.Sorted(slices.Values(squares)))) != 15 {
		t.Fatalf("the squares that can be given: %v", squares)
	}
	for _, sq := range squares {
		if kind := standard.PieceAt(sq).Kind; kind == rules.NoKind || kind == rules.King {
			t.Errorf("%v can be given", sq)
		}
	}
}

// A press anywhere in a piece's cell gives that piece, at the place it is
// drawn, at every width; the king and the empty points take nothing.
func TestHandicapTaps(t *testing.T) {
	for _, width := range []float32{240, 276, 288, 308, 312.8} {
		h := startHand(t, width)
		for rank := range handicapRanks {
			for file := range rules.Files {
				sq := rules.NewSquare(file, rank)
				for _, d := range [][2]float32{{0, 0}, {-0.45, -0.45}, {0.45, 0.45}, {-0.45, 0.45}, {0.45, -0.45}} {
					h.taps = nil
					h.ClickAt(h.at(sq, d[0], d[1]))
					h.Frame()
					if want := givable(sq); want && !slices.Equal(h.taps, []rules.Square{sq}) || !want && len(h.taps) > 0 {
						t.Fatalf("width %v: a press %v off %v gave %v", width, d, sq, h.taps)
					}
				}
			}
		}
	}
}

// Pieces are marked one by one, any number of them, the two of a kind each
// by itself, and a second press takes the mark off.
func TestHandicapMarks(t *testing.T) {
	h := startHand(t, HandicapWidth)
	press := func(name string) {
		h.ClickAt(h.at(square(t, name), 0, 0))
		h.Frame()
	}
	press("a0")
	press("h0")
	press("c3")
	if got := h.marks.Peek().Squares(); !slices.Equal(got, []rules.Square{square(t, "a0"), square(t, "h0"), square(t, "c3")}) {
		t.Fatalf("marked %v", got)
	}
	if !h.Checked("左车，已让") || h.Checked("右车，可让") || !h.Checked("右马，已让") || h.Checked("左马，可让") {
		t.Error("the two of a kind are not marked each by itself")
	}
	press("a0")
	if got := h.marks.Peek().Squares(); !slices.Equal(got, []rules.Square{square(t, "h0"), square(t, "c3")}) {
		t.Fatalf("after a second press: %v", got)
	}
	// The veil and 让 are on the piece marked, and only there.
	veiled := func(name string) bool {
		// some of the cell's upper right quarter is the badge's ground
		from, to, want, img, n := h.at(square(t, name), 0, -0.5), h.at(square(t, name), 0.5, 0), h.look.Peek().RoomHandBadge, h.Image(), 0
		for y := int(from.Y); y < int(to.Y); y++ {
			for x := int(from.X); x < int(to.X); x++ {
				if c := img.RGBAAt(x, y); c.R == want.R && c.G == want.G && c.B == want.B {
					n++
				}
			}
		}
		return n > 20
	}
	if !veiled("h0") || veiled("b0") || veiled("a0") {
		t.Errorf("the badge: on h0 %v, on b0 %v, on a0 %v", veiled("h0"), veiled("b0"), veiled("a0"))
	}
}

// A screen reader finds fifteen cells, each with a name of its own that says
// where the piece is, what it is in the colour shown and whether it is
// given; the king and the empty points are not among them.
func TestHandicapNames(t *testing.T) {
	h := startHand(t, HandicapWidth)
	names := func() []string {
		var out []string
		for _, a := range h.AccessAll() {
			if a.Role == ui.RoleCheckBox {
				out = append(out, a.Name)
			}
		}
		return out
	}
	red := []string{"左一兵，可让", "左二兵，可让", "中兵，可让", "右二兵，可让", "右一兵，可让", "左炮，可让", "右炮，可让",
		"左车，可让", "左马，可让", "左相，可让", "左仕，可让", "右仕，可让", "右相，可让", "右马，可让", "右车，可让"}
	if got := names(); !slices.Equal(got, red) {
		t.Errorf("Red's cells: %q", got)
	}
	h.colour.Set(rules.Black)
	h.Frame()
	black := []string{"左一卒，可让", "左二卒，可让", "中卒，可让", "右二卒，可让", "右一卒，可让", "左炮，可让", "右炮，可让",
		"左车，可让", "左马，可让", "左象，可让", "左士，可让", "右士，可让", "右象，可让", "右马，可让", "右车，可让"}
	if got := names(); !slices.Equal(got, black) {
		t.Errorf("Black's cells: %q", got)
	}
	// The name and the state follow a press, by the mouse or by the keyboard.
	h.ClickAt(h.at(square(t, "h0"), 0, 0))
	h.Frame()
	if got := names(); got[13] != "右马，已让" || !h.Checked("右马，已让") {
		t.Errorf("after a press: %q", got)
	}
	if err := h.Focus("左士，可让"); err != nil {
		t.Fatal(err)
	}
	h.taps = nil
	h.Key(0, ui.KeySpace)
	h.Frame()
	if !slices.Equal(h.taps, []rules.Square{square(t, "d0")}) || !h.Checked("左士，已让") {
		t.Errorf("the space bar on a cell gave %v", h.taps)
	}
	for _, lang := range []string{"en", "zh-Hant"} {
		h.SetLocale(lang)
		h.Frame()
		got := names()
		if len(got) != 15 || len(slices.Compact(slices.Sorted(slices.Values(got)))) != 15 {
			t.Errorf("%s: the names are not fifteen different ones: %q", lang, got)
		}
	}
}

// The mouse: the hand and a rise on a piece that can be given, nothing on the
// king or an empty point, and no rise for a user who wants less motion. In
// both skins the board is drawn in the skin's own colours.
func TestHandicapMouse(t *testing.T) {
	for _, look := range []string{settings.SkinPavilion, settings.SkinChunxiao} {
		h := startHand(t, HandicapWidth)
		h.look.Set(skin.Of(look))
		h.Advance(time.Second)
		rest := h.Image()
		// A point of the board between the lines shows its ground.
		p := h.at(square(t, "a1"), 0.5, -0.5)
		if c, want := rest.RGBAAt(int(p.X), int(p.Y)), h.look.Peek().RoomHandBoard; c.R != want.R || c.G != want.G || c.B != want.B {
			t.Errorf("%s: the board's ground is %v, want %v", look, c, want)
		}
		h.MoveTo(h.at(square(t, "b2"), 0, 0))
		h.Advance(time.Second)
		if h.Cursor() != s.CursorPointer || string(h.Image().Pix) == string(rest.Pix) {
			t.Errorf("%s: a piece that can be given does not answer the mouse", look)
		}
		for _, name := range []string{"e0", "e1", "a2"} {
			h.MoveTo(h.at(square(t, name), 0, 0))
			h.Advance(time.Second)
			if h.Cursor() != s.CursorDefault || string(h.Image().Pix) != string(rest.Pix) {
				t.Errorf("%s: %s answers the mouse", look, name)
			}
		}
		h.SetPreferences(ui.Preferences{ReduceMotion: true})
		h.MoveTo(h.at(square(t, "b2"), 0, 0))
		h.Advance(time.Second)
		if h.Cursor() != s.CursorPointer || string(h.Image().Pix) != string(rest.Pix) {
			t.Errorf("%s: with less motion the piece still rises, or the hand is gone", look)
		}
	}
}

// The editor's distances are its own, and the game board's is as it was.
func TestSlops(t *testing.T) {
	if dragSlop != 5 || theme.EditorMouseSlop != 5 || theme.EditorTouchSlop != 10 {
		t.Errorf("slops: board %v, editor's mouse %v and finger %v", dragSlop, theme.EditorMouseSlop, theme.EditorTouchSlop)
	}
}
