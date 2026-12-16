package component

import (
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"
	"github.com/nova-digital-tech/xiaoju-core/rules/jieqi"

	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/core/settings"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
)

// boardTest is a Board in a window of its own on a core board, whose taps the
// core board gets, as the core does it.
type boardTest struct {
	*ui.Tester
	t    *testing.T
	w, h float32
	core *board.Board
	play func(rules.Move)
	snap *ui.Signal[board.Snapshot]
	skin *ui.Signal[*skin.Skin]
	taps []rules.Square
}

func startBoard(t *testing.T, w, h float32, core *board.Board, play func(rules.Move)) *boardTest {
	t.Helper()
	b := &boardTest{t: t, w: w, h: h, core: core, play: play,
		snap: ui.NewSignalFunc(core.Snapshot(), nil), skin: ui.NewSignal(skin.Of(settings.SkinPavilion))}
	b.Tester = ui.NewTester(func() {
		Board(b.snap.Get, b.skin.Get, func() bool { return true }, func(sq rules.Square) {
			b.taps = append(b.taps, sq)
			if m, ok := core.Tap(sq); ok {
				b.move(m)
			}
			b.snap.Set(core.Snapshot())
		})
	}, w, h)
	t.Cleanup(b.Close)
	b.SetLocale("zh-Hans")
	b.Frame()
	return b
}

func (b *boardTest) move(m rules.Move) {
	b.t.Helper()
	b.play(m)
	b.core.Update()
	b.snap.Set(b.core.Snapshot())
}

func startXiangqi(t *testing.T, w, h float32, fen string) *boardTest {
	t.Helper()
	g, err := rules.NewGame(fen, rules.Options{})
	if err != nil {
		t.Fatal(err)
	}
	return startBoard(t, w, h, board.NewXiangqi(fen, g, true, true), func(m rules.Move) {
		if err := g.Play(m); err != nil {
			t.Fatal(err)
		}
	})
}

func square(t *testing.T, name string) rules.Square {
	t.Helper()
	sq, err := rules.ParseSquare(name)
	if err != nil {
		t.Fatal(err)
	}
	return sq
}

// at is where a square is in the window.
func (b *boardTest) at(name string) ui.Point {
	b.t.Helper()
	col, row := board.ToView(square(b.t, name), b.snap.Peek().Flipped)
	x, y := fit(ui.Rect{W: b.w, H: b.h}).point(float32(col), float32(row))
	return ui.Point{X: x, Y: y}
}

func (b *boardTest) wantTaps(what string, names ...string) {
	b.t.Helper()
	var want []rules.Square
	for _, n := range names {
		want = append(want, square(b.t, n))
	}
	if !slices.Equal(b.taps, want) {
		b.t.Errorf("%s: taps %v, want %v", what, b.taps, want)
	}
	b.taps = nil
}

// piece reports whether a piece is drawn at p: the rim left of the
// middle has the colour it has on the rook in the corner.
func (b *boardTest) piece(p ui.Point) bool {
	k := fit(ui.Rect{W: b.w, H: b.h}).k
	c := b.Image().RGBAAt(int(p.X-pieceRadius*0.93*k), int(p.Y-3*k))
	rook := b.at("a0") // never moved here
	want := b.Image().RGBAAt(int(rook.X-pieceRadius*0.93*k), int(rook.Y-3*k))
	near := func(a, b uint8) bool { return max(a, b)-min(a, b) <= 3 }
	return near(c.R, want.R) && near(c.G, want.G) && near(c.B, want.B)
}

func TestBoardTapAndDrag(t *testing.T) {
	for _, flipped := range []bool{false, true} {
		b := startXiangqi(t, 322, 381, rules.StartFEN)
		if flipped {
			b.core.Flip()
			b.snap.Set(b.core.Snapshot())
			b.Frame()
		}
		b.ClickAt(b.at("h2"))
		b.ClickAt(b.at("e2"))
		b.wantTaps("two taps", "h2", "e2")

		b = startXiangqi(t, 322, 381, rules.StartFEN)
		if flipped {
			b.core.Flip()
			b.snap.Set(b.core.Snapshot())
			b.Frame()
		}
		b.Drag(b.at("h2"), b.at("e2"))
		b.wantTaps("a drag", "h2", "e2")
		if m := b.snap.Peek().LastMove; m.String() != "h2e2" {
			t.Errorf("the drag played %v", m)
		}
	}
}

func TestBoardDragEnds(t *testing.T) {
	b := startXiangqi(t, 322, 381, rules.StartFEN)
	off := ui.Point{X: 2, Y: b.at("h2").Y}
	b.Drag(b.at("h2"), off)
	b.wantTaps("a drag off the board")
	b.Drag(b.at("h2"), ui.Point{X: -50, Y: 900})
	b.wantTaps("a drag off the window")
	b.ClickAt(off)
	b.wantTaps("a tap beside the lines")

	b.Press(b.at("h2"), 0)
	b.MoveTo(b.at("e2"))
	b.CancelPress()
	b.Frame()
	b.wantTaps("a drag the system took")

	b.Drag(b.at("h2"), b.at("h2"))
	b.wantTaps("a piece put back", "h2")
	b.Drag(b.at("h2"), b.at("e2"))
	b.wantTaps("a drag of the selected piece", "e2")

	// Red's pieces cannot be dragged in Black's turn, nor empty squares.
	b.Drag(b.at("b2"), b.at("c2"))
	b.Drag(b.at("e5"), b.at("e6"))
	b.wantTaps("drags of what does not move")

	b.Press(b.at("h7"), 0)
	b.MoveTo(b.at("e7"))
	b.core.Flip() // any other board than the one the drag began on
	b.snap.Set(b.core.Snapshot())
	b.Frame()
	b.Release(b.at("e7"))
	b.wantTaps("a drag the board changed under")
}

func TestBoardFinger(t *testing.T) {
	b := startXiangqi(t, 322, 381, rules.StartFEN)
	b.FingerDown(b.at("h2"))
	b.FingerMove(b.at("f2"))
	b.FingerMove(b.at("e2"))
	b.FingerUp(b.at("e2"))
	b.wantTaps("a finger's drag", "h2", "e2")
}

// The board takes the smaller of the width and the height, in the middle.
func TestBoardFits(t *testing.T) {
	for _, c := range []struct{ w, h, k float32 }{
		{boardWidth, 900, 1},
		{900, boardHeight, 1},
		{2 * boardWidth, 2 * boardHeight, 2},
		{boardWidth / 2, boardHeight, 0.5},
	} {
		g := fit(ui.Rect{W: c.w, H: c.h})
		if d := g.k - c.k; d < -1e-4 || d > 1e-4 {
			t.Errorf("%v × %v: scale %v, want %v", c.w, c.h, g.k, c.k)
		}
		b := startXiangqi(t, c.w, c.h, rules.StartFEN)
		for _, corner := range []string{"a0", "i9"} {
			b.ClickAt(b.at(corner))
			b.wantTaps("a corner", corner)
		}
		left, right := g.x-boardSides*g.k, g.x+(8*draftPitch+boardSides)*g.k
		if l, r := left, c.w-right; l < -0.01 || l-r > 0.01 || r-l > 0.01 {
			t.Errorf("%v × %v: %v left of the board, %v right", c.w, c.h, l, r)
		}
	}
}

func TestBoardMoveAnimation(t *testing.T) {
	b := startXiangqi(t, 322, 381, rules.StartFEN)
	b.move(rules.Move{From: square(t, "h2"), To: square(t, "e2")})
	b.Frame()
	if !b.FrameRequested() {
		t.Fatal("a move is not animated")
	}
	b.Advance(moveTime / 3)
	if b.piece(b.at("e2")) || b.piece(b.at("h2")) {
		t.Error("the piece is at an end of its way while it moves")
	}
	b.Advance(moveTime + 50*time.Millisecond)
	if b.FrameRequested() {
		t.Error("the animation does not end")
	}
	if !b.piece(b.at("e2")) || b.piece(b.at("h2")) {
		t.Error("the piece did not arrive")
	}

	// A piece let go starts from there, not from its square.
	v := &boardView{}
	from, to := rules.Move{From: square(t, "h7"), To: square(t, "e7")}, square(t, "e7")
	v.show(b.core.Snapshot())
	v.flight = &flight{to: from.From, x: 4.2, y: 2.1}
	b.move(from)
	v.show(b.core.Snapshot())
	if v.flight == nil || v.flight.to != to || v.flight.fromX != 4.2 || v.flight.fromY != 2.1 {
		t.Errorf("after a drag: %+v", v.flight)
	}

	// Another position is not a move.
	start := startXiangqi(t, 322, 381, rules.StartFEN)
	b.snap.Set(start.core.Snapshot())
	b.Frame()
	if b.FrameRequested() {
		t.Error("a new game is animated")
	}

	b = startXiangqi(t, 322, 381, rules.StartFEN)
	b.SetReduceMotion(true)
	b.move(rules.Move{From: square(t, "h2"), To: square(t, "e2")})
	b.Frame()
	if b.FrameRequested() || !b.piece(b.at("e2")) {
		t.Error("a move is animated with reduced motion")
	}
}

// What the board shows changes the picture, in both skins.
func TestBoardMarks(t *testing.T) {
	for _, id := range []string{settings.SkinPavilion, settings.SkinQingxi} {
		b := startXiangqi(t, 322, 381, rules.StartFEN)
		look := skin.Of(id)
		b.skin.Set(look)
		b.Frame()
		k := fit(ui.Rect{W: b.w, H: b.h}).k
		want := func(what string, p ui.Point, dx, dy float32, c s.Color) {
			t.Helper()
			wantColour(t, b.Tester, id+": "+what, p.X+dx*k, p.Y+dy*k, c)
		}
		b.ClickAt(b.at("h2"))
		want("where the piece can go", b.at("e2"), 0, 0, look.Marks.Target)
		lift := float32(0)
		if id == settings.SkinPavilion {
			lift = 4
		}
		want("the piece selected", b.at("h2"), 17.5, -lift, look.Marks.Selected)
		b.ClickAt(b.at("e2"))
		b.Advance(time.Second)
		want("the last move", b.at("e2"), 18, 15, look.Marks.Last)

		b = startXiangqi(t, 322, 381, "4k4/9/9/9/9/9/9/9/4R4/3K5 b - - 0 1")
		b.skin.Set(look)
		b.Frame()
		want("the king in check", b.at("e9"), 18.5, 0, look.Marks.Check)
	}
}

func TestBoardJieqi(t *testing.T) {
	g, err := jieqi.NewVisibleGame("xxxxkxxxx/9/1x5x1/x1x1x1x1x/9/9/X1X1X1X1X/1X5X1/9/XXXXKXXXX w - - 0 1", jieqi.RedViewer)
	if err != nil {
		t.Fatal(err)
	}
	b := startBoard(t, 322, 381, board.NewJieqi(g, true, false), func(m rules.Move) {
		if err := g.Play(m, rules.Rook, jieqi.Capture{}); err != nil {
			t.Fatal(err)
		}
	})
	look := skin.Of(settings.SkinQingxi)
	b.skin.Set(look)
	b.Frame()
	dark := func(name string) bool { // the dot in the middle, over red or black
		c := b.at(name)
		got := b.Image().RGBAAt(int(c.X), int(c.Y))
		return got.R > 180 && got.G > 180 && got.B > 180
	}
	if !dark("h2") || !dark("h7") {
		t.Error("dark pieces are not drawn dark")
	}
	b.Drag(b.at("h2"), b.at("h4"))
	b.wantTaps("a dark piece's drag", "h2", "h4")
	if f := b.snap.Peek().Squares[square(t, "h4")]; f.Dark || f.Piece.Kind != rules.Rook {
		t.Errorf("the dark piece became %+v", f)
	}
}
