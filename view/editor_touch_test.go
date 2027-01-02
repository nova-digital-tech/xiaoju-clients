package view

import (
	"bytes"
	"fmt"
	"image"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// The sizes of the content area the editor's gestures are checked at: the
// phones, the desktop's portrait and landscape windows, full screens, and
// small landscape windows, which no layout was designed for.
var editorSizes = [][2]float32{
	{320, 548}, {360, 640}, {360, 700}, {390, 760}, {412, 800}, {430, 840},
	{430, 836}, {640, 820}, {768, 1024}, {1024, 768},
	{1087, 680}, {1088, 680}, {1280, 800}, {1440, 900}, {1920, 1080},
	{548, 320}, {640, 360}, {760, 390}, {800, 412}, {840, 430},
}

var (
	redPawn   = rules.Piece{Kind: rules.Pawn, Color: rules.Red}
	blackPawn = rules.Piece{Kind: rules.Pawn, Color: rules.Black}
	redGuard  = rules.Piece{Kind: rules.Advisor, Color: rules.Red}
	none      = rules.Piece{}
)

// touchEditor is the editor in a skin and a size, driven by a finger.
type touchEditor struct {
	*computerGame
	look  *skin.Skin
	width float32 // of the window it was made at
}

func editorIn(t *testing.T, id string, w, h float32) *touchEditor {
	t.Helper()
	g := startEditor(t)
	g.Resize(w, h)
	g.a.Skin.Set(skin.Of(id))
	g.sync()
	return &touchEditor{g, skin.Of(id), w}
}

// each runs f in both skins at every size.
func eachEditor(t *testing.T, sizes [][2]float32, f func(t *testing.T, e *touchEditor)) {
	for _, id := range []string{"pavilion", "chunxiao"} {
		for _, size := range sizes {
			t.Run(fmt.Sprintf("%s-%vx%v", id, size[0], size[1]), func(t *testing.T) {
				f(t, editorIn(t, id, size[0], size[1]))
			})
		}
	}
}

var oneSize = [][2]float32{{390, 760}}

// settle waits until the page no longer changes by itself: the scene's picture
// is decoded on a goroutine of its own, in the machine's time.
func (e *touchEditor) settle() {
	e.t.Helper()
	e.Advance(3 * time.Second)
	last, same := "", 0
	for range 500 {
		time.Sleep(4 * time.Millisecond)
		e.Frame()
		if now := string(e.Image().Pix); now == last {
			if same++; same == 10 {
				return
			}
		} else {
			last, same = now, 0
		}
	}
	e.t.Fatal("the page keeps changing")
}

// pitch is the distance between two lines of the board.
func (e *touchEditor) pitch() float32 {
	return component.BoardGrid(e.look, e.mustFind(e.t, "棋盘")).W / (rules.Files - 1)
}

// on is the point sq is drawn at.
func (e *touchEditor) on(s rules.Square) ui.Point {
	r := component.BoardGrid(e.look, e.mustFind(e.t, "棋盘"))
	col, row := board.ToView(s, e.editor().Flipped)
	return ui.Point{X: r.X + float32(col)*e.pitch(), Y: r.Y + float32(row)*e.pitch()}
}

// slot is the middle of the tray's piece whose name begins with name, as 红方兵.
func (e *touchEditor) slot(name string) ui.Point {
	e.t.Helper()
	for _, n := range e.AccessAll() {
		if strings.HasPrefix(n.Name, name) {
			return ui.Point{X: n.Bounds.X + n.Bounds.W/2, Y: n.Bounds.Y + n.Bounds.H/2}
		}
	}
	e.t.Fatalf("no %q in the trays", name)
	return ui.Point{}
}

func off(p ui.Point, dx, dy float32) ui.Point { return ui.Point{X: p.X + dx, Y: p.Y + dy} }

// tap is a finger down and up; path moves it through the points between.
func (e *touchEditor) tap(p ui.Point, path ...ui.Point) {
	e.FingerDown(p)
	for _, q := range path {
		e.FingerMove(q)
		p = q
	}
	e.Frame()
	e.FingerUp(p)
	e.sync()
}

func (e *touchEditor) piece(s rules.Square) rules.Piece { return e.editor().Squares[s] }

func (e *touchEditor) left(p rules.Piece) int { return e.editor().Remaining[p.Color][p.Kind] }

// picked reports whether p is picked in its tray: a tap on the empty point
// probe then places one.
func (e *touchEditor) picked(p rules.Piece, probe rules.Square) bool {
	e.t.Helper()
	if e.piece(probe) != none {
		e.t.Fatalf("the probe %v is taken", probe)
	}
	e.tap(e.on(probe))
	return e.piece(probe) == p
}

// placed counts the pieces p on the board.
func (e *touchEditor) placed(p rules.Piece) (n int) {
	for _, q := range e.editor().Squares {
		if q == p {
			n++
		}
	}
	return n
}

// 1, 2: a finger that trembles still taps. It picks the piece when it moved 0
// to 10 points and lifts there, or comes back first; and when it moved farther
// but never left the piece. Carried off the piece and brought back it changes
// nothing.
func TestEditorTouchSlop(t *testing.T) {
	eachEditor(t, editorSizes, func(t *testing.T, e *touchEditor) {
		from := e.slot("红方兵")
		probe := 0
		for _, d := range []float32{0, 4, 5, 6, 8, 10, 12} {
			for _, back := range []bool{false, true} {
				path := []ui.Point{off(from, d, 0)}
				if back {
					path = append(path, from)
				}
				e.tap(from, path...)
				if e.placed(redPawn) != probe {
					t.Fatalf("moved %v: a pawn was placed by the tap", d)
				}
				if !e.picked(redPawn, sq(probe, 6)) {
					t.Fatalf("moved %v, back %v: the pawn is not picked", d, back)
				}
				probe++
				e.tap(from) // let it go again
				if probe == 4 {
					e.core.StudyClear()
					e.sync()
					probe = 0
				}
			}
		}
		// Off the piece and back: neither picked nor, when it was, let go.
		far := off(e.on(sq(4, 4)), 0, 0)
		e.tap(from, far, from)
		if e.picked(redPawn, sq(8, 6)) || e.placed(redPawn) != probe {
			t.Fatal("a pawn carried away and brought back is picked or placed")
		}
		e.tap(from)
		e.tap(from, far, from)
		if !e.picked(redPawn, sq(8, 6)) {
			t.Fatal("bringing a pawn back let go of the one picked")
		}
		// A piece of the board: the same.
		at := e.on(sq(8, 6))
		e.tap(e.slot("红方兵")) // let go of the tray's
		e.tap(at, off(at, 6, 0), off(at, 0, 8), at)
		if _, ok := e.Find("移走"); !ok {
			t.Fatal("a piece of the board that trembled is not picked")
		}
	})
}

// 3, 6, 7: a drag from the tray lands on the empty point under the finger,
// and nowhere off the board or on a piece.
func TestEditorTouchDrag(t *testing.T) {
	eachEditor(t, editorSizes, func(t *testing.T, e *touchEditor) {
		from := e.slot("红方兵")
		e.tap(from, off(from, 0, -30), e.on(sq(2, 6)))
		if e.piece(sq(2, 6)) != redPawn || e.left(redPawn) != 4 {
			t.Fatalf("dragged pawn: %v, %d left", e.piece(sq(2, 6)), e.left(redPawn))
		}
		// 5 (as a drag): the four corners and the sides take a piece, each
		// under the finger, also from a little outside the lines.
		rook := e.slot("黑方車")
		corner := sq(0, 9)
		out := off(e.on(corner), -e.pitch()*0.3, -e.pitch()*0.3)
		if e.editor().Flipped {
			t.Fatal("flipped at the start")
		}
		e.tap(rook, off(rook, 0, -30), out)
		if e.piece(corner).Kind != rules.Rook {
			t.Fatal("a rook let go just outside the corner is not on it")
		}
		e.tap(e.slot("黑方車"), off(rook, 0, -30), e.on(sq(8, 0)))
		if e.piece(sq(8, 0)).Kind != rules.Rook {
			t.Fatal("no rook on the far corner")
		}
		// Onto a piece, and far off the board: nothing, and the pawn stays
		// picked.
		e.tap(from)
		e.tap(from, off(from, 0, -30), e.on(sq(2, 6)))
		e.tap(from, off(from, 0, -30), off(e.on(sq(0, 9)), -e.pitch()*2, -e.pitch()*2))
		if e.placed(redPawn) != 1 || e.left(redPawn) != 4 {
			t.Fatalf("%d pawns after drags onto a piece and off the board", e.placed(redPawn))
		}
		if !e.picked(redPawn, sq(6, 6)) {
			t.Fatal("drags that placed nothing let go of the pawn")
		}
	})
}

// 4, 5: with a piece picked a press aims. It lands where the finger lifts,
// not where it went down; trembling about the middle between two points does
// not change the point; off the board nothing is placed and the pick stays.
func TestEditorTouchAim(t *testing.T) {
	eachEditor(t, editorSizes, func(t *testing.T, e *touchEditor) {
		e.tap(e.slot("红方兵"))
		a, b := e.on(sq(2, 6)), e.on(sq(3, 6))
		e.tap(a, b)
		if e.piece(sq(2, 6)) != none || e.piece(sq(3, 6)) != redPawn {
			t.Fatalf("aimed from a to b: a %v, b %v", e.piece(sq(2, 6)), e.piece(sq(3, 6)))
		}
		// From a to just past the middle towards its other neighbour and
		// back and forth: still a.
		mid := e.pitch() / 2
		e.tap(a, off(a, -mid-1, 0), off(a, -mid+1, 0), off(a, -mid-1.5, 0))
		if e.piece(sq(2, 6)) != redPawn || e.piece(sq(1, 6)) != none {
			t.Fatal("a tremble at the middle moved the point")
		}
		// Well past it: the neighbour; and back as far again: the first.
		c := e.on(sq(6, 6))
		e.tap(c, off(c, e.pitch()*0.8, 0))
		if e.piece(sq(7, 6)) != redPawn {
			t.Fatal("past the middle the neighbour is not aimed at")
		}
		// Onto a piece, and off the board: nothing placed, still picked.
		n := e.placed(redPawn)
		e.tap(c, e.on(sq(7, 6)))
		e.tap(c, off(e.on(sq(8, 9)), e.pitch()*2, -e.pitch()*2))
		if e.placed(redPawn) != n {
			t.Fatal("aiming onto a piece or off the board placed a pawn")
		}
		if !e.picked(redPawn, sq(6, 6)) {
			t.Fatal("aiming off the board let go of the pawn")
		}
	})
}

// 10, 11, 12: one pick places the five pawns, by taps and drags mixed, each
// once; the pick goes with the last, and a sixth has nowhere to come from.
func TestEditorTouchInARow(t *testing.T) {
	eachEditor(t, editorSizes, func(t *testing.T, e *touchEditor) {
		from := e.slot("红方兵")
		e.tap(from, off(from, 0, -30), e.on(sq(0, 6))) // a drag picks too
		for i := 1; i < 5; i++ {
			if i == 3 {
				e.tap(e.slot("红方兵"), off(from, 0, -30), e.on(sq(2*i, 6)))
			} else {
				e.tap(e.on(sq(2*i, 6)))
			}
			if e.placed(redPawn) != i+1 || e.left(redPawn) != 4-i {
				t.Fatalf("pawn %d: %d on the board, %d left", i+1, e.placed(redPawn), e.left(redPawn))
			}
		}
		e.tap(e.on(sq(1, 6)))
		e.tap(e.slot("红方兵"), off(from, 0, -30), e.on(sq(3, 6)))
		e.tap(e.on(sq(5, 6)))
		if e.placed(redPawn) != 5 {
			t.Fatalf("%d pawns", e.placed(redPawn))
		}
		// Moving one of them picks nothing of the trays.
		e.tap(e.on(sq(0, 6)), e.on(sq(0, 7)), e.on(sq(1, 7)))
		if e.piece(sq(1, 7)) != redPawn || e.piece(sq(0, 6)) != none {
			t.Fatal("a pawn of the board was not moved")
		}
		e.tap(e.on(sq(7, 6)))
		if e.placed(redPawn) != 5 || e.placed(blackPawn) != 0 {
			t.Fatal("moving a piece of the board left something picked")
		}
	})
}

// 8, 9: a finger the system takes away places nothing and keeps the pick; taps
// on one piece after another leave the last picked.
func TestEditorTouchCancelAndSwitch(t *testing.T) {
	eachEditor(t, oneSize, func(t *testing.T, e *touchEditor) {
		e.tap(e.slot("红方兵"))
		for _, path := range [][]ui.Point{
			{e.on(sq(2, 6)), e.on(sq(3, 6))},                            // aiming
			{e.slot("黑方卒"), off(e.slot("黑方卒"), 0, -30), e.on(sq(4, 5))}, // dragging another
			{e.slot("黑方卒")},                                             // tapping another
		} {
			e.FingerDown(path[0])
			for _, q := range path[1:] {
				e.FingerMove(q)
			}
			e.Frame()
			e.FingerCancel()
			e.sync()
		}
		// A window that stops being the active one ends the press too.
		e.FingerDown(e.on(sq(2, 6)))
		e.SetWindowActive(false)
		e.SetWindowActive(true)
		e.FingerUp(e.on(sq(2, 6)))
		e.sync()
		if e.placed(redPawn) != 0 || e.placed(blackPawn) != 0 {
			t.Fatal("a cancelled press placed a piece")
		}
		if !e.picked(redPawn, sq(0, 6)) {
			t.Fatal("a cancelled press let go of the pawn")
		}
		for _, name := range []string{"黑方卒", "红方車", "黑方砲", "红方兵", "黑方卒"} {
			e.FingerDown(e.slot(name))
			e.FingerUp(e.slot(name))
		}
		e.sync()
		if !e.picked(blackPawn, sq(2, 6)) || e.placed(redPawn) != 1 {
			t.Fatal("quick taps did not end on the last piece")
		}
	})
}

// 13, 14, 15: a piece of the board moves by a drag, leaves when dragged back
// to the trays, and a king does not; a piece picked is not removed by a drag
// of another that ends nowhere.
func TestEditorTouchBoardPieces(t *testing.T) {
	eachEditor(t, [][2]float32{{390, 760}, {320, 548}, {1280, 800}, {840, 430}}, func(t *testing.T, e *touchEditor) {
		from := e.slot("红方兵")
		e.tap(from, off(from, 0, -30), e.on(sq(4, 6)))
		e.tap(from) // let go
		e.tap(e.on(sq(4, 6)), e.on(sq(4, 7)), e.on(sq(5, 7)))
		if e.piece(sq(5, 7)) != redPawn {
			t.Fatal("not moved by a drag")
		}
		king := sq(4, 0)
		e.tap(e.on(king), e.on(sq(4, 1)), e.slot("红方車"))
		if e.piece(king) != redKing {
			t.Fatal("the king left the board")
		}
		// A trembling tap on the pawn beside the trays' edge is no removal.
		e.tap(e.on(sq(5, 7)), off(e.on(sq(5, 7)), 7, 7))
		if e.piece(sq(5, 7)) != redPawn {
			t.Fatal("a tap removed the pawn")
		}
		e.tap(e.on(sq(5, 7))) // let go
		e.tap(e.on(sq(5, 7)), e.on(sq(5, 6)), e.slot("黑方卒"))
		if e.placed(redPawn) != 0 || e.left(redPawn) != 5 {
			t.Fatal("dragged back to the trays and still on the board")
		}
	})
}

// 16: an advisor, a bishop and a pawn do not go where their kind never
// stands, by a tap or a drag; the pick stays for the next try.
func TestEditorTouchRefused(t *testing.T) {
	eachEditor(t, oneSize, func(t *testing.T, e *touchEditor) {
		for name, bad := range map[string]rules.Square{"红方仕": sq(0, 0), "红方相": sq(1, 0), "红方兵": sq(0, 0), "黑方卒": sq(1, 6)} {
			from := e.slot(name)
			e.tap(from, off(from, 0, -30), e.on(bad))
			if e.piece(bad) != none {
				t.Fatalf("%s dragged to %v stands there", name, bad)
			}
			e.tap(e.slot(name))
			e.tap(e.on(bad))
			e.tap(e.on(sq(8, 4)), e.on(bad)) // aimed there
			if e.piece(bad) != none {
				t.Fatalf("%s tapped to %v stands there", name, bad)
			}
			e.tap(e.slot(name)) // let go
		}
		e.tap(e.slot("红方仕"))
		e.tap(e.on(sq(0, 0)))
		if !e.picked(redGuard, sq(3, 0)) {
			t.Fatal("a refused point let go of the advisor")
		}
	})
}

// 17, 18: the finger, the ring and the piece agree after the board is turned
// and after the window changes its size and its layout.
func TestEditorTouchFlipAndResize(t *testing.T) {
	eachEditor(t, [][2]float32{{390, 760}, {1280, 800}}, func(t *testing.T, e *touchEditor) {
		place := func(what string, s rules.Square) {
			t.Helper()
			from := e.slot("红方兵")
			before := e.on(s)
			e.tap(from, off(from, 0, -30), before)
			if e.piece(s) != redPawn {
				t.Fatalf("%s: dragged to %v, it is not there", what, s)
			}
			e.tap(e.on(sq(8, 5)), e.on(sq(7, 5)), e.on(sq(8, 5)))
			if e.piece(sq(8, 5)) != redPawn {
				t.Fatalf("%s: aimed at the side, it is not there", what)
			}
			e.core.StudyClear()
			e.sync()
		}
		place("at first", sq(0, 6))
		e.core.StudyFlip()
		e.sync()
		if !e.editor().Flipped {
			t.Fatal("not turned")
		}
		place("turned", sq(0, 6))
		for _, size := range [][2]float32{{1088, 680}, {360, 640}, {1920, 1080}, {640, 820}} {
			e.Resize(size[0], size[1])
			e.sync()
			place(fmt.Sprintf("turned, %vx%v", size[0], size[1]), sq(2, 7))
		}
	})
}

// 19: the mouse keeps its ways: it drags after 5 points, not 10, follows
// without an offset, and a click picks.
func TestEditorMouse(t *testing.T) {
	eachEditor(t, [][2]float32{{390, 760}, {1280, 800}}, func(t *testing.T, e *touchEditor) {
		from := e.slot("红方兵")
		e.Press(from, 0)
		e.MoveTo(off(from, 0, -(theme.EditorMouseSlop + 1)))
		e.MoveTo(e.on(sq(2, 6)))
		e.Release(e.on(sq(2, 6)))
		e.sync()
		if e.piece(sq(2, 6)) != redPawn {
			t.Fatal("the mouse did not drag the pawn")
		}
		e.ClickAt(e.on(sq(4, 6))) // still picked after the drag
		e.sync()
		if e.piece(sq(4, 6)) != redPawn {
			t.Fatal("the mouse's drag did not pick")
		}
		e.Press(e.on(sq(6, 6)), 0) // aims as a finger does
		e.MoveTo(e.on(sq(7, 6)))
		e.Release(e.on(sq(7, 6)))
		e.sync()
		if e.piece(sq(7, 6)) != redPawn || e.piece(sq(6, 6)) != none {
			t.Fatal("the mouse did not aim")
		}
		e.ClickAt(e.slot("红方兵"))
		e.sync()
		e.ClickAt(e.on(sq(8, 6)))
		e.sync()
		if e.piece(sq(8, 6)) != none {
			t.Fatal("a click on the piece picked did not let it go")
		}
	})
}

// 20: the board of a game moves as before, by a finger's taps and its drag;
// its own distance is checked in component (TestSlops).
func TestGameBoardTouchUnchanged(t *testing.T) {
	g := startMate(t)
	from, to := g.at(sq(1, 8)), g.at(sq(1, 7))
	g.FingerDown(from)
	g.FingerMove(ui.Point{X: from.X + 4, Y: from.Y})
	g.FingerUp(ui.Point{X: from.X + 4, Y: from.Y})
	g.sync()
	if got := g.study().Board.Selected; got != sq(1, 8) {
		t.Fatalf("a press that moved 4 points selected %v", got)
	}
	g.FingerDown(to)
	g.FingerUp(to)
	g.sync()
	if g.study().Ply != 1 {
		t.Fatal("two taps made no move")
	}
	from, to = g.at(sq(3, 9)), g.at(sq(3, 8)) // the black king
	g.FingerDown(from)
	g.FingerMove(ui.Point{X: from.X, Y: from.Y + 6})
	g.FingerMove(to)
	g.Frame()
	g.FingerUp(to)
	g.sync()
	if g.study().Ply != 2 {
		t.Fatal("a finger's drag made no move")
	}
}

// 4: a piece pressed answers in the next frame, before it is picked, and
// differently: the tray's face without its edge, a thin ring on the board.
// One that is used up answers nothing. With the core's answer held back the
// page still shows the press, the pick and the ring.
func TestEditorPressFeedback(t *testing.T) {
	eachEditor(t, oneSize, func(t *testing.T, e *touchEditor) {
		shot := func() string { return string(e.Image().Pix) }
		from := e.slot("红方兵")
		e.settle()
		rest := shot()
		e.FingerDown(from)
		down := shot()
		e.FingerUp(from)
		e.Frame()
		picked := shot()
		if down == rest || picked == rest || down == picked {
			t.Fatalf("pressed differs from rest %v, picked from rest %v, pressed from picked %v", down != rest, picked != rest, down != picked)
		}
		e.tap(from)
		if shot() != rest {
			t.Fatal("let go, the page is not as before")
		}
		// A piece of the board.
		king := e.on(sq(4, 0))
		e.FingerDown(king)
		down = shot()
		e.FingerCancel()
		if down == rest || shot() != rest {
			t.Fatalf("the king pressed: shows %v, restored %v", down != rest, shot() == rest)
		}
		// Used up: nothing.
		e.core.StudyStandard()
		e.sync()
		e.settle()
		rest = shot()
		e.FingerDown(e.slot("红方兵"))
		if shot() != rest {
			t.Fatal("a piece used up answers a press")
		}
		e.FingerUp(e.slot("红方兵"))
		e.Advance(time.Second)
	})
}

var blackRook = rules.Piece{Kind: rules.Rook, Color: rules.Black}

// nothingPicked fails when a tap on the empty point probe puts a piece there.
func (e *touchEditor) nothingPicked(what string, probe rules.Square) {
	e.t.Helper()
	if e.piece(probe) != none {
		e.t.Fatalf("%s: the probe %v is taken", what, probe)
	}
	e.tap(e.on(probe))
	if got := e.piece(probe); got != none {
		e.t.Fatalf("%s: a tap on an empty point placed %v: an old pick was left", what, got)
	}
}

// P2-1, A and B: the last piece of another kind dragged from the tray, and a
// piece of the board moved or dragged off, leave nothing picked: a tap on an
// empty point after them places nothing. For both colours, by taps and drags
// mixed.
func TestEditorNoStalePick(t *testing.T) {
	eachEditor(t, editorSizes, func(t *testing.T, e *touchEditor) {
		drag := func(name string, to rules.Square) {
			from := e.slot(name)
			e.tap(from, off(from, 0, -30), e.on(to))
		}
		// A: one black rook is out already; the red pawn is picked; the last
		// black rook is dragged out.
		drag("黑方車", sq(0, 9))
		e.tap(e.slot("黑方車")) // let go of the rook the drag picked
		e.tap(e.slot("红方兵"))
		drag("黑方車", sq(8, 9))
		if e.placed(blackRook) != 2 {
			t.Fatalf("%d black rooks", e.placed(blackRook))
		}
		e.nothingPicked("the last black rook dragged with the red pawn picked", sq(2, 6))
		// The same with the colours the other way.
		drag("红方車", sq(0, 0))
		e.tap(e.slot("红方車"))
		e.tap(e.slot("黑方卒"))
		drag("红方車", sq(8, 0))
		e.nothingPicked("the last red rook dragged with the black pawn picked", sq(2, 3))
		// Another kind with some left: the pick goes over to it.
		e.tap(e.slot("红方兵"))
		drag("黑方卒", sq(0, 3))
		if !e.picked(blackPawn, sq(2, 3)) || e.placed(redPawn) != 0 {
			t.Fatal("a black pawn dragged with the red pawn picked is not the one picked")
		}
		e.tap(e.slot("黑方卒")) // let go
		// B: a pawn placed by a tap stays picked; moving it on the board ends that.
		e.tap(e.slot("红方兵"))
		e.tap(e.on(sq(4, 6)))
		e.tap(e.on(sq(4, 6)), e.on(sq(4, 7)), e.on(sq(5, 7)))
		if e.piece(sq(5, 7)) != redPawn {
			t.Fatal("the pawn was not moved")
		}
		e.nothingPicked("a piece of the board moved", sq(6, 6))
		// Dragged off the board: the same.
		e.tap(e.slot("红方兵"))
		e.tap(e.on(sq(6, 6)))
		e.tap(e.on(sq(6, 6)), e.on(sq(6, 5)), e.slot("黑方砲"))
		if e.piece(sq(6, 6)) != none {
			t.Fatal("the pawn was not dragged off")
		}
		e.nothingPicked("a piece of the board dragged off", sq(7, 6))
		// A drag that does nothing keeps the pick, a quick run of them too.
		e.tap(e.slot("红方兵"))
		for range 3 {
			e.tap(e.on(sq(5, 7)), e.on(sq(5, 8)), e.on(sq(0, 9))) // onto a rook
			drag("黑方砲", sq(0, 9))                                 // onto a rook
		}
		if !e.picked(redPawn, sq(7, 6)) {
			t.Fatal("drags that did nothing let go of the pawn")
		}
	})
}

// P2-1, C: the whole position set anew leaves nothing picked: the board
// cleared through the menu and its question, the standard position, and a
// cleared board put back by 撤销; a game started and ended again.
func TestEditorPickEndsWithThePosition(t *testing.T) {
	eachEditor(t, [][2]float32{{390, 760}, {320, 548}, {1280, 800}, {1920, 1080}}, func(t *testing.T, e *touchEditor) {
		pick := func() {
			t.Helper()
			e.tap(e.slot("红方兵"))
			e.tap(e.on(sq(4, 6)))
			if e.piece(sq(4, 6)) != redPawn {
				t.Fatal("no pawn placed")
			}
		}
		press := func(label string) {
			t.Helper()
			click(t, e.Tester, label)
			e.sync()
		}
		pick()
		press("菜单")
		press("清空棋盘")
		press("清空")
		if e.placed(redPawn) != 0 {
			t.Fatal("the board is not cleared")
		}
		e.nothingPicked("the board cleared from the menu", sq(2, 6))
		// 撤销 puts the pawn back; the pick does not come back with it.
		press("撤销")
		if e.piece(sq(4, 6)) != redPawn {
			t.Fatal("撤销 did not bring the position back")
		}
		e.nothingPicked("the cleared board taken back", sq(2, 6))
		// The standard position, which asks first here.
		e.tap(e.slot("黑方卒"))
		press("标准开局")
		press("恢复") // the board is not bare: it asks first
		if e.left(blackPawn) != 0 {
			t.Fatalf("the standard position is not set up; the window shows %q", e.Texts())
		}
		e.core.StudyRemove(sq(0, 6)) // room for a black pawn, and one to place
		e.sync()
		e.nothingPicked("the standard position", sq(0, 5))
		// A game started and ended: nothing is picked in the editor it comes back to.
		e.tap(e.slot("黑方卒"))
		press("开始模拟")
		press("结束模拟")
		e.nothingPicked("the game ended", sq(0, 5))
	})
}

// P2-2: a press past the edge of the board lands nowhere, though it was on the
// outermost point before: on every side and corner, turned or not, with the
// ring gone meanwhile and back when the press comes back. The first case is
// the one reported: 45 points out at 1920×1080.
func TestEditorEdge(t *testing.T) {
	eachEditor(t, [][2]float32{{1920, 1080}, {1280, 800}, {390, 760}, {320, 548}, {768, 1024}}, func(t *testing.T, e *touchEditor) {
		rook := rules.Piece{Kind: rules.Rook, Color: rules.Red}
		edge := min(max(theme.EditorEdge*e.pitch(), theme.EditorEdgeMin), theme.EditorEdgeMost)
		sides := []struct {
			sq     rules.Square
			dx, dy float32
		}{
			{sq(8, 4), 1, 0}, {sq(0, 4), -1, 0}, {sq(3, 9), 0, -1}, {sq(3, 0), 0, 1},
			{sq(8, 9), 1, -1}, {sq(0, 9), -1, -1}, {sq(8, 0), 1, 1}, {sq(0, 0), -1, 1},
		}
		for _, turned := range []bool{false, true} {
			if turned {
				e.core.StudyFlip()
				e.sync()
			}
			for _, side := range sides {
				at := e.on(side.sq)
				if turned {
					side.dx, side.dy = -side.dx, -side.dy
				}
				if side.dy != 0 {
					// Below the board in portrait are the trays, which are not
					// the board either; what is checked is past the edge.
					if _, _, ok := e.trayUnder(off(at, side.dx*(edge+2), side.dy*(edge+2))); ok {
						continue
					}
				}
				e.tap(e.slot("红方車"))
				e.settle()
				rest := e.Image()
				// The reported case: down on the point, 45 out, up.
				out := off(at, side.dx*45, side.dy*45)
				if 45 <= edge {
					out = off(at, side.dx*(edge+2), side.dy*(edge+2))
				}
				// The ring is looked for where it is drawn, around the point,
				// leaving out what the piece under the finger covers.
				near := off(at, side.dx*2, side.dy*2)
				far := off(at, side.dx*(45+2*e.pitch()), side.dy*(45+2*e.pitch()))
				e.FingerDown(at)
				if !e.ring(rest, at, at) {
					t.Fatalf("turned %v, %v: no ring on the point pressed", turned, side.sq)
				}
				e.FingerMove(out)
				e.Frame()
				if e.ring(rest, at, out) {
					t.Fatalf("turned %v, %v: the ring is still there with the press at %v, past the edge", turned, side.sq, out)
				}
				// Farther out the piece covers nothing of where the ring was.
				if _, _, tray := e.trayUnder(far); !tray {
					e.FingerMove(far)
					e.Frame()
					if n := e.ringSeen(at, far); n < 40 {
						t.Fatalf("turned %v, %v: only %d pixels of the ring's place can be seen", turned, side.sq, n)
					}
					if e.ring(rest, at, far) {
						t.Fatalf("turned %v, %v: the ring is still there with the press far out", turned, side.sq)
					}
				}
				e.FingerMove(near)
				e.Frame()
				if !e.ring(rest, at, near) {
					t.Fatalf("turned %v, %v: no ring after coming back", turned, side.sq)
				}
				e.FingerMove(out)
				e.Frame()
				e.FingerUp(out)
				e.sync()
				if e.piece(side.sq) != none {
					t.Fatalf("turned %v, %v: a press let go %v past the edge placed a rook", turned, side.sq, out)
				}
				e.settle()
				if e.ring(rest, at, ui.Point{X: -1000, Y: -1000}) {
					t.Fatalf("turned %v, %v: a ring is left after the press ended", turned, side.sq)
				}
				// Just inside the edge still lands on the point; just outside not.
				e.tap(at, off(at, side.dx*(edge+1), side.dy*(edge+1)))
				if e.piece(side.sq) != none {
					t.Fatalf("turned %v, %v: %v past the edge of %v placed a rook", turned, side.sq, 1, edge)
				}
				e.tap(at, off(at, side.dx*(edge-1), side.dy*(edge-1)))
				if e.piece(side.sq) != rook {
					t.Fatalf("turned %v, %v: %v inside the edge of %v placed nothing", turned, side.sq, 1, edge)
				}
				// The pick stayed through the presses that placed nothing.
				e.core.StudyRemove(side.sq)
				e.sync()
				if !e.picked(rook, side.sq) {
					t.Fatalf("turned %v, %v: presses past the edge let go of the rook", turned, side.sq)
				}
				e.core.StudyClear()
				e.sync()
			}
		}
	})
}

// ringAt calls f with every pixel of img where the landing ring of a finger is
// drawn around the point at, except those the piece carried by a finger at
// finger may cover (the piece, its depth and its shadow).
func (e *touchEditor) ringAt(img *image.RGBA, at, finger ui.Point, f func(i int)) {
	k := e.pitch() / theme.BoardPitch
	scale := float32(img.Bounds().Dx()) / e.width
	r := theme.MarkSelectRadius * k * theme.EditorTouchRing
	man := ui.Point{X: finger.X, Y: finger.Y - min(max(theme.DragAbove*e.pitch(), theme.DragAboveMin), theme.DragAboveMost)}
	// Measured at 1920×1080: the piece with its depth and shadow reaches
	// 0.63 of a pitch to the sides, 0.46 up and 0.94 down from its centre.
	side, up, down := 0.75*e.pitch(), 0.6*e.pitch(), 1.1*e.pitch()
	for y := int((at.Y - r - 2) * scale); y <= int((at.Y+r+2)*scale); y++ {
		for x := int((at.X - r - 2) * scale); x <= int((at.X+r+2)*scale); x++ {
			px, py := (float32(x)+0.5)/scale, (float32(y)+0.5)/scale
			d := float32(math.Hypot(float64(px-at.X), float64(py-at.Y)))
			if d < r-1 || d > r+1 || px > man.X-side && px < man.X+side && py > man.Y-up && py < man.Y+down || !image.Pt(x, y).In(img.Bounds()) {
				continue
			}
			f(img.PixOffset(x, y))
		}
	}
}

// ringSeen is how many pixels of the ring's place around at can be seen with
// the finger at finger.
func (e *touchEditor) ringSeen(at, finger ui.Point) (n int) {
	e.ringAt(e.Image(), at, finger, func(int) { n++ })
	return n
}

// ring reports whether the window now shows a landing ring around the point
// at, which rest, the same window with no press, does not: whether it differs
// from rest where the ring is drawn and the carried piece is not.
func (e *touchEditor) ring(rest *image.RGBA, at, finger ui.Point) bool {
	now, differ := e.Image(), 0
	e.ringAt(now, at, finger, func(i int) {
		if !bytes.Equal(now.Pix[i:i+4], rest.Pix[i:i+4]) {
			differ++
		}
	})
	return differ >= 12
}

// The ring says where a piece may go: none on a point the piece never stands
// on, and none left when the system takes the press away.
func TestEditorRingIsTheRule(t *testing.T) {
	eachEditor(t, [][2]float32{{1920, 1080}, {390, 760}, {768, 1024}}, func(t *testing.T, e *touchEditor) {
		for _, turned := range []bool{false, true} {
			if turned {
				e.core.StudyFlip()
				e.sync()
			}
			e.tap(e.slot("红方仕"))
			e.settle()
			rest := e.Image()
			can, cannot := e.on(sq(4, 1)), e.on(sq(4, 4))
			e.FingerDown(cannot)
			if e.ring(rest, cannot, cannot) {
				t.Fatalf("turned %v: a ring for an advisor outside the palace", turned)
			}
			e.FingerMove(can)
			e.Frame()
			if !e.ring(rest, can, can) {
				t.Fatalf("turned %v: no ring for an advisor in the palace", turned)
			}
			e.FingerCancel()
			e.settle()
			if e.ring(rest, can, ui.Point{X: -1000, Y: -1000}) || e.piece(sq(4, 1)) != none {
				t.Fatalf("turned %v: a press taken away left a ring, or an advisor", turned)
			}
			e.tap(e.slot("红方仕")) // let go of it
		}
	})
}

// trayUnder reports whether p is in the trays.
func (e *touchEditor) trayUnder(p ui.Point) (string, ui.Rect, bool) {
	for _, n := range e.AccessAll() {
		if (strings.HasPrefix(n.Name, "红方") || strings.HasPrefix(n.Name, "黑方")) && n.Bounds.Contains(p) {
			return n.Name, n.Bounds, true
		}
	}
	return "", ui.Rect{}, false
}

// P3-1: the mouse's mark of a point to go to follows the rule the ring of a
// drag does: on an empty point the piece picked may stand on, not on one it
// may not, nor on a piece; for the kinds with a place of their own and for a
// rook, which has none. It changes with the pick and with the board turned,
// the mouse where it was.
func TestEditorHoverFollowsTheRule(t *testing.T) {
	eachEditor(t, [][2]float32{{1280, 800}, {390, 760}}, func(t *testing.T, e *touchEditor) {
		// marked reports whether the mouse on the empty point sq is a hand:
		// the editor's sign that a click there does something, drawn with
		// the mark of the point.
		marked := func(s rules.Square) bool {
			t.Helper()
			if e.piece(s) != none {
				t.Fatalf("%v is taken", s)
			}
			e.MoveTo(off(e.on(s), 1, 1))
			return e.Cursor() == style.CursorPointer
		}
		for _, c := range []struct {
			name      string
			yes, no   rules.Square
			elsewhere rules.Square
		}{
			{"红方仕", sq(3, 0), sq(0, 0), sq(5, 5)},
			{"红方相", sq(2, 0), sq(1, 0), sq(2, 5)},
			{"红方兵", sq(0, 3), sq(1, 3), sq(0, 2)},
			{"黑方士", sq(3, 9), sq(0, 9), sq(4, 5)},
			{"黑方象", sq(2, 9), sq(1, 9), sq(2, 4)},
			{"黑方卒", sq(0, 6), sq(1, 6), sq(0, 7)},
			{"红方車", sq(0, 0), sq(4, 0), sq(4, 9)}, // a rook stands anywhere empty: the kings' points are taken
		} {
			e.ClickAt(e.slot(c.name))
			e.sync()
			if !marked(c.yes) {
				t.Errorf("%s picked: no mark on %v, where it may stand", c.name, c.yes)
			}
			for _, s := range []rules.Square{c.no, c.elsewhere} {
				if c.name != "红方車" && marked(s) {
					t.Errorf("%s picked: a mark on %v, where it may not stand", c.name, s)
				}
			}
			// On a piece the hand is the piece's own; no mark of a point is drawn.
			e.MoveTo(e.on(sq(4, 9)))
			e.settle()
			king := string(e.Image().Pix)
			e.ClickAt(e.slot(c.name)) // let go
			e.sync()
			e.MoveTo(e.on(sq(4, 9)))
			e.settle()
			if string(e.Image().Pix) == king {
				t.Errorf("%s: the page over a piece is the same picked and not: the tray shows no pick", c.name)
			}
			e.ClickAt(e.slot(c.name))
			e.sync()
			e.ClickAt(e.slot(c.name)) // let go
			e.sync()
			if marked(c.yes) {
				t.Errorf("%s let go: a mark on %v still", c.name, c.yes)
			}
		}
		// The kings: picked on the board, marked in the palace only.
		e.ClickAt(e.on(sq(4, 0)))
		e.sync()
		if !marked(sq(3, 0)) || marked(sq(2, 0)) || marked(sq(3, 3)) {
			t.Error("the red king picked: marks are not those of the palace")
		}
		e.ClickAt(e.on(sq(4, 0)))
		e.sync()
		// The mouse stays where it is while the board turns under it: the
		// point it is over is another, and the mark follows at once.
		e.ClickAt(e.slot("红方仕"))
		e.sync()
		if !marked(sq(3, 0)) {
			t.Fatal("no mark in the palace")
		}
		e.core.StudyFlip() // now over d10, which is not the red advisor's
		e.sync()
		if e.Cursor() == style.CursorPointer {
			t.Error("the board turned: the mark stays where the advisor may no longer stand")
		}
		e.core.StudyFlip()
		e.sync()
		if e.Cursor() != style.CursorPointer {
			t.Error("the board turned back: the mark did not come back")
		}
		// And while what is picked goes: the last advisors placed by the core.
		e.core.StudyPlace(redGuard, sq(5, 0))
		e.core.StudyPlace(redGuard, sq(4, 1))
		e.sync()
		if e.Cursor() == style.CursorPointer {
			t.Error("nothing left to place: the mark stays")
		}
	})
}
