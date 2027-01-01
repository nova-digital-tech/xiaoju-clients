package component

import (
	"fmt"
	"image/color"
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
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// boardTest is a Board in a window of its own on a core board, whose taps the
// core board gets, as the core does it.
type boardTest struct {
	*ui.Tester
	t        *testing.T
	w, h     float32
	core     *board.Board
	play     func(rules.Move)
	snap     *ui.Signal[board.Snapshot]
	skin     *ui.Signal[*skin.Skin]
	taps     []rules.Square
	late     []func() // what the core publishes, when hold is set
	hold     bool
	land     int             // how many moves came down
	mate     rules.Reason    // the last one gave checkmate or stalemate
	refusals int             // how many times the piece picked was refused
	lifts    []board.Call    // the calls of the moves that went up
	input    *ui.Signal[int] // Board's: what the taps mean
}

func startBoard(t *testing.T, w, h float32, core *board.Board, play func(rules.Move)) *boardTest {
	t.Helper()
	b := &boardTest{t: t, w: w, h: h, core: core, play: play,
		snap: ui.NewSignalFunc(core.Snapshot(), nil), skin: ui.NewSignal(skin.Of(settings.SkinPavilion)), input: ui.NewSignal(0)}
	b.Tester = ui.NewTester(func() {
		Board(b.snap.Get, b.skin.Get, func() bool { return true }, func(sq rules.Square) {
			b.taps = append(b.taps, sq)
			if m, ok := core.Tap(sq); ok {
				b.move(m)
				return
			}
			b.publish()
		}, func(c board.Call) { b.lifts = append(b.lifts, c) }, func(_ bool, mate rules.Reason) { b.land, b.mate = b.land+1, mate }, func() { b.refusals++ }, b.input.Get)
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
	b.publish()
}

func (b *boardTest) publish() {
	n := b.core.Snapshot()
	if b.hold {
		b.late = append(b.late, func() { b.snap.Set(n) })
		return
	}
	b.snap.Set(n)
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

// boardWidth and boardHeight are the size of the wooden board, which most of
// the tests draw.
var boardWidth, boardHeight = BoardSize(skin.Of(settings.SkinPavilion))

// at is where a square is in the window.
func (b *boardTest) at(name string) ui.Point {
	b.t.Helper()
	col, row := board.ToView(square(b.t, name), b.snap.Peek().Flipped)
	x, y := fit(b.skin.Peek(), ui.Rect{W: b.w, H: b.h}).point(float32(col), float32(row))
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
	k := fit(b.skin.Peek(), ui.Rect{W: b.w, H: b.h}).k
	m := standOf(b.skin.Peek(), theme.BoardPitch*k)
	c := b.Image().RGBAAt(int(p.X-m.r*0.93), int(p.Y-m.depth/2-2*k))
	rook := b.at("a0") // never moved here
	want := b.Image().RGBAAt(int(rook.X-m.r*0.93), int(rook.Y-m.depth/2-2*k))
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
		g := fit(skin.Of(settings.SkinPavilion), ui.Rect{W: c.w, H: c.h})
		if d := g.k - c.k; d < -1e-4 || d > 1e-4 {
			t.Errorf("%v × %v: scale %v, want %v", c.w, c.h, g.k, c.k)
		}
		b := startXiangqi(t, c.w, c.h, rules.StartFEN)
		for _, corner := range []string{"a0", "i9"} {
			b.ClickAt(b.at(corner))
			b.wantTaps("a corner", corner)
		}
		left, right := g.x-theme.BoardSides*g.k, g.x+(8*theme.BoardPitch+theme.BoardSides)*g.k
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
	b.Advance(userPace.total() / 3)
	if b.piece(b.at("e2")) || b.piece(b.at("h2")) {
		t.Error("the piece is at an end of its way while it moves")
	}
	if b.land != 0 {
		t.Error("the move sounds before the piece lands")
	}
	b.Advance(userPace.total() + 50*time.Millisecond)
	if b.FrameRequested() {
		t.Error("the animation does not end")
	}
	b.Advance(userPace.total())
	if b.land != 1 {
		t.Errorf("the move came down %d times, want once", b.land)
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
// A move goes up, across and down; it sounds as it touches down, and from
// then on a piece may be taken up, while the hand is drawn back too.
func TestBoardMovePace(t *testing.T) {
	b := startXiangqi(t, 322, 381, rules.StartFEN)
	b.move(rules.Move{From: square(t, "h2"), To: square(t, "e2")})
	b.Frame()
	b.Advance(userPace.across + userPace.down - 40*time.Millisecond) // frames step about 26 ms
	if b.land != 0 {
		t.Fatal("the move sounds before the piece is down")
	}
	if len(b.lifts) != 1 || b.lifts[0] != (board.Call{Kind: rules.Cannon, Color: rules.Red, Motion: board.Center}) {
		t.Fatalf("the move went up with calls %+v, want one, 架中炮", b.lifts)
	}
	b.Advance(45 * time.Millisecond)
	if b.land != 1 {
		t.Fatalf("the move came down %d times as the piece touched down, want once", b.land)
	}
	b.ClickAt(b.at("h0"))
	b.wantTaps("a tap once the piece is down", "h0")
	b.Advance(userPace.rest + 30*time.Millisecond)
	if b.land != 1 {
		t.Errorf("the move sounded %d times, want once", b.land)
	}
}

func TestBoardMarks(t *testing.T) {
	for _, id := range []string{settings.SkinPavilion, settings.SkinChunxiao} {
		b := startXiangqi(t, 322, 381, rules.StartFEN)
		look := skin.Of(id)
		b.skin.Set(look)
		b.Frame()
		k := fit(b.skin.Peek(), ui.Rect{W: b.w, H: b.h}).k
		want := func(what string, p ui.Point, dx, dy float32, c s.Color) {
			t.Helper()
			wantColour(t, b.Tester, id+": "+what, p.X+dx*k, p.Y+dy*k, c)
		}
		b.ClickAt(b.at("h2"))
		want("where the piece can go", b.at("e2"), 0, 0, look.Marks.Target)
		b.ClickAt(b.at("e2"))
		b.Advance(time.Second)
		want("the last move", b.at("e2"), theme.MarkLastReach, 15, look.Marks.Last)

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
	look := skin.Of(settings.SkinChunxiao)
	b.skin.Set(look)
	b.Frame()
	dark := func(name string) bool { // the dot in the middle, of the side's colour
		c, want := b.at(name), look.Red.HiddenDot
		if square(t, name).Rank() > 4 {
			want = look.Black.HiddenDot
		}
		got := b.Image().RGBAAt(int(c.X), int(c.Y-standOf(look, theme.BoardPitch).depth/2))
		return got.R == want.R && got.G == want.G && got.B == want.B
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

// A piece let go stays there until the core has decided, then goes on to its
// new square or home.
func TestBoardDropWaits(t *testing.T) {
	for _, c := range []struct {
		name, to string
		lands    string
	}{{"a legal move", "e2", "e2"}, {"an illegal one", "g4", "h2"}} {
		b := startXiangqi(t, boardWidth, boardHeight, rules.StartFEN)
		b.hold = true
		drop := b.at(c.to)
		drop.X += 7 // beside the point, to tell waiting from landing
		still := func(when string) {
			t.Helper()
			for range 4 {
				b.Advance(15 * time.Millisecond)
				if !b.piece(drop) || b.piece(b.at("h2")) {
					t.Fatalf("%s: the piece left where it was let go %s", c.name, when)
				}
			}
		}
		b.Drag(b.at("h2"), drop)
		b.wantTaps(c.name, "h2", c.to)
		still("before the core answered")
		b.late[0]()
		still("when the core selected it")
		b.late[1]()
		b.Frame()
		b.Advance(userPace.total() / 3)
		if b.piece(drop) || !b.FrameRequested() {
			t.Errorf("%s: the piece stays after the core decided", c.name)
		}
		b.Advance(userPace.total())
		if c.lands == "h2" { // refused: it is still picked, and held above its square
			if b.snap.Peek().Selected != square(t, "h2") || b.refusals != 1 {
				t.Errorf("%s: selected %v, refused %d times", c.name, b.snap.Peek().Selected, b.refusals)
			}
			b.ClickAt(b.at("h2"))
			b.late[2]()
			b.MoveTo(ui.Point{X: 1, Y: 1}) // off the piece, which would rise under the mouse
			b.Advance(time.Second)
		}
		if !b.piece(b.at(c.lands)) || b.FrameRequested() {
			t.Errorf("%s: the piece is not on %s", c.name, c.lands)
		}
	}

	// No answer at all: home, in the end.
	b := startXiangqi(t, boardWidth, boardHeight, rules.StartFEN)
	b.hold = true
	b.Drag(b.at("h2"), b.at("e2"))
	b.Advance(dropWait + 10*time.Millisecond)
	b.Advance(userPace.total() + 20*time.Millisecond)
	if !b.piece(b.at("h2")) || b.piece(b.at("e2")) {
		t.Error("a piece without an answer did not go home")
	}

	// An online jieqi move is with the server, the board as before. However long
	// it takes, the piece waits. Then the move is off: refused, or the game
	// ended or the connection was lost, after which the user cannot move either.
	for _, canMove := range []bool{true, false} {
		b = startXiangqi(t, boardWidth, boardHeight, rules.StartFEN)
		b.hold = true
		b.Drag(b.at("h2"), b.at("e2"))
		n := startXiangqi(t, boardWidth, boardHeight, rules.StartFEN).core.Snapshot()
		n.CanMove, n.Sending = false, true
		b.snap.Set(n)
		b.Advance(3 * dropWait)
		if !b.piece(b.at("e2")) || b.piece(b.at("h2")) {
			t.Error("the piece did not wait for the server")
		}
		n.CanMove, n.Sending = canMove, false
		b.snap.Set(n)
		b.Frame()
		b.Advance(userPace.total() + 20*time.Millisecond)
		if !b.piece(b.at("h2")) || b.piece(b.at("e2")) {
			t.Errorf("can move %v: the piece did not go home", canMove)
		}
	}
}

// A move that gives check presses the seal 將軍 at the upper right of the
// board as it lands; it stays a while and goes, and taps go through it.
func TestBoardStampCheck(t *testing.T) {
	b := startXiangqi(t, 2*boardWidth, 2*boardHeight, "4k4/9/9/9/9/9/9/9/3R5/3K5 w - - 0 1")
	const k = 2
	g := fit(b.skin.Peek(), ui.Rect{W: b.w, H: b.h})
	x, y := g.point(theme.StampCheckCol, theme.StampCheckRow)
	ink := ui.Point{X: x - 0.15*theme.StampCheckHeight*k, Y: y} // in the body, left of the characters
	plain := b.Image().RGBAAt(int(ink.X), int(ink.Y))
	b.move(rules.Move{From: square(t, "d1"), To: square(t, "e1")})
	b.Frame()
	b.Advance(userPace.total() / 3)
	if b.Image().RGBAAt(int(ink.X), int(ink.Y)) != plain {
		t.Fatal("the seal is there before the piece lands")
	}
	b.Advance(userPace.total() + stampPress + stampSettle)
	wantColour(t, b.Tester, "the seal", ink.X, ink.Y, theme.SealRed)
	if b.mate != rules.ReasonNone {
		t.Error("a check is told as a checkmate")
	}
	b.taps = nil
	b.ClickAt(b.at("h8")) // under the seal
	b.wantTaps("a tap on the seal", "h8")
	b.Advance(stampCheckStay + stampFade + 50*time.Millisecond)
	if b.Image().RGBAAt(int(ink.X), int(ink.Y)) != plain {
		t.Error("the seal stays")
	}
	if b.FrameRequested() {
		t.Error("the seal's animation does not end")
	}
}

// The piece picked, told to go where it cannot, stays picked and goes from
// side to side for a moment. When the reason is the user's own king, a line of
// text lies on the river for a while; picking a piece alone shows nothing.
func TestBoardRefusal(t *testing.T) {
	// The advisor is pinned: the cannon on the back rank shoots over the
	// elephant and would hit the king.
	b := startXiangqi(t, 322, 381, "C1bak4/9/9/9/9/9/9/9/9/5K3 b - - 0 1")
	e4, e5 := b.at("e4"), b.at("e5")
	river := func() color.RGBA { return b.Image().RGBAAt(int(e4.X)+30, int((e4.Y+e5.Y)/2)) }
	bare := river()
	b.ClickAt(b.at("d9"))
	b.Advance(pickTime + 50*time.Millisecond) // the piece picked is up
	if b.FrameRequested() || b.refusals != 0 || river() != bare {
		t.Fatalf("picking a piece alone is a refusal (told %d times)", b.refusals)
	}
	b.ClickAt(b.at("e8"))
	if sn := b.snap.Peek(); sn.Selected != square(t, "d9") || !sn.KingBound {
		t.Fatalf("the advisor: selected %v, for the king %v", sn.Selected, sn.KingBound)
	}
	b.Frame()
	if !b.FrameRequested() || b.refusals != 1 {
		t.Fatalf("the piece refused does not shake (told %d times)", b.refusals)
	}
	b.Advance(shakeTime / 12) // the first swing's furthest
	if b.piece(b.at("d9")) {
		t.Error("the piece is not moved aside")
	}
	if river() == bare {
		t.Error("no text on the river")
	}
	b.Advance(refusalStay + refusalFade)
	b.Frame()
	if b.FrameRequested() || river() != bare {
		t.Error("the text does not go")
	}

	b.ClickAt(b.at("e9")) // the king can step down, and is not in check
	b.ClickAt(b.at("a5"))
	b.Frame()
	if sn := b.snap.Peek(); sn.Selected != square(t, "e9") || sn.KingBound || b.refusals != 2 {
		t.Fatalf("the king: selected %v, for the king %v, told %d times", sn.Selected, sn.KingBound, b.refusals)
	}
	b.Advance(shakeTime / 12)
	if river() != bare {
		t.Error("text for a move that is only against the rules")
	}
	b.Advance(shakeTime)
	if b.FrameRequested() {
		t.Error("the shake does not end")
	}
}

// Checkmate presses 絕殺 where 將軍 goes, at the upper right of the screen
// whichever way the board is turned: red for the side that gave it, the skin's
// colour of a loss for a user checkmated, for its own longer time. Another
// position takes it away.
func TestBoardStampMate(t *testing.T) {
	const fen, k = "3k5/1R7/9/9/9/9/9/9/9/R3K4 w - - 0 1", 2
	for _, id := range []string{settings.SkinPavilion, settings.SkinChunxiao} {
		for _, lost := range []bool{false, true} {
			g, err := rules.NewGame(fen, rules.Options{})
			if err != nil {
				t.Fatal(err)
			}
			// The user who loses is Black, and sees the board turned.
			b := startBoard(t, 2*boardWidth, 2*boardHeight, board.NewXiangqi(fen, g, !lost, lost), func(m rules.Move) {
				if err := g.Play(m); err != nil {
					t.Fatal(err)
				}
			})
			b.skin.Set(skin.Of(id))
			if lost {
				b.core.Flip()
				b.publish()
			}
			b.Frame()
			if b.snap.Peek().Flipped != lost {
				t.Fatalf("flipped %v", b.snap.Peek().Flipped)
			}
			x, y := fit(b.skin.Peek(), ui.Rect{W: b.w, H: b.h}).point(theme.StampCheckCol, theme.StampCheckRow)
			ink := ui.Point{X: x - 0.15*theme.StampCheckHeight*k, Y: y}
			plain := b.Image().RGBAAt(int(ink.X), int(ink.Y))
			b.move(rules.Move{From: square(t, "a0"), To: square(t, "a9")})
			b.Frame()
			b.Advance(otherPace.total() + stampPress + stampSettle)
			want := skin.Of(id).Seals[0]
			if lost {
				want = skin.Of(id).Seals[1]
			}
			name := fmt.Sprintf("the seal (%s, lost %v)", id, lost)
			wantColour(t, b.Tester, name, ink.X, ink.Y, want)
			if b.mate != rules.ReasonCheckmate {
				t.Error("the listener is not told of the checkmate")
			}
			b.Advance(stampCheckStay) // a check's would be fading
			wantColour(t, b.Tester, name+" past the time of a check's", ink.X, ink.Y, want)

			if err := g.Undo(); err != nil {
				t.Fatal(err)
			}
			b.core.Update()
			b.publish()
			b.Frame()
			if b.Image().RGBAAt(int(ink.X), int(ink.Y)) != plain {
				t.Error("the seal stays after an undo")
			}
		}
	}
}

// Stalemate, which is no check, presses its seal as a checkmate does, in the
// colour of a loss for the user who lost by it, as the move lands or on a jump.
func TestBoardStampStalemate(t *testing.T) {
	const fen, k = "3k5/9/R8/9/9/9/9/9/9/4K4 w - - 0 1", 2
	for _, lost := range []bool{false, true} {
		g, err := rules.NewGame(fen, rules.Options{})
		if err != nil {
			t.Fatal(err)
		}
		b := startBoard(t, 2*boardWidth, 2*boardHeight, board.NewXiangqi(fen, g, !lost, lost), func(m rules.Move) {
			if err := g.Play(m); err != nil {
				t.Fatal(err)
			}
		})
		want := b.skin.Peek().Seals[0]
		if lost {
			want = b.skin.Peek().Seals[1]
		}
		x, y := fit(b.skin.Peek(), ui.Rect{W: b.w, H: b.h}).point(theme.StampCheckCol, theme.StampCheckRow)
		x -= 0.15 * theme.StampCheckHeight * k
		b.move(rules.Move{From: square(t, "a7"), To: square(t, "a8")})
		b.Frame()
		b.Advance(otherPace.total() + stampPress + stampSettle)
		if b.mate != rules.ReasonStalemate {
			t.Fatalf("the listener is told %q", b.mate)
		}
		b.Advance(stampCheckStay) // a check's would be fading
		wantColour(t, b.Tester, fmt.Sprintf("the seal (lost %v)", lost), x, y, want)
	}
}

// A piece off the board is the board's own: its rim has the colour the rook's
// has on a board of the same scale, face up or face down.
func TestPiece(t *testing.T) {
	size := float32(2 * theme.PieceRadius) // the board's scale 1
	tt := start(t, func() {
		ui.Row().Children(func() {
			Piece(size, skin.Of(""), board.Cell{Piece: rules.Piece{Color: rules.Red, Kind: rules.King}})
			Piece(size, skin.Of(""), board.Cell{Piece: rules.Piece{Color: rules.Black}, Dark: true})
		})
	})
	rim := func(i int) color.RGBA {
		return tt.Image().RGBAAt(int(float32(i)*size+size/2-theme.PieceRadius*0.93), int(size/2-3))
	}
	blank := tt.Image().RGBAAt(int(3*size), int(size/2))
	near := func(a, b color.RGBA) bool { // gradients round by one
		d := func(x, y uint8) bool { return max(x, y)-min(x, y) <= 3 }
		return d(a.R, b.R) && d(a.G, b.G) && d(a.B, b.B)
	}
	if near(rim(0), blank) || !near(rim(0), rim(1)) {
		t.Errorf("the rims are %v and %v beside %v", rim(0), rim(1), blank)
	}
	up, down := tt.Image().RGBAAt(int(size/2), int(size/2)), tt.Image().RGBAAt(int(size+size/2), int(size/2))
	if up == down {
		t.Errorf("face up and face down show the same middle, %v", up)
	}
}

// A move the user did not make takes longer on its way than the user's own.
func TestOtherMoveTime(t *testing.T) {
	b := &boardView{}
	from, to := rules.Square(0), rules.Square(9)
	old := board.Snapshot{Selected: board.NoSquare}
	old.Squares[from] = board.Cell{Piece: rules.Piece{Color: rules.Red, Kind: rules.Rook}}
	n := old
	n.Squares[to], n.Squares[from] = old.Squares[from], board.Cell{}
	n.LastMove, n.HasLast = rules.Move{From: from, To: to}, true
	for canMove, want := range map[bool]pace{true: userPace, false: otherPace} {
		old.CanMove = canMove
		b.snap, b.flight = old, nil
		b.show(n)
		if b.flight == nil || b.flight.pace != want {
			t.Errorf("the user could move %v: flight %+v, want %v", canMove, b.flight, want)
		}
	}
}

// A drag let go while the last move is still on its way brings that move down
// first, so each move sounds once.
func TestBoardDragDuringFlight(t *testing.T) {
	b := startXiangqi(t, boardWidth, boardHeight, rules.StartFEN)
	b.move(rules.Move{From: square(t, "h2"), To: square(t, "e2")})
	b.Frame()
	b.Advance(80 * time.Millisecond)
	b.Drag(b.at("h9"), b.at("g7"))
	b.wantTaps("a drag during the flight", "h9", "g7")
	b.Advance(otherPace.total() + userPace.total())
	if b.land != 2 {
		t.Errorf("two moves came down %d times, want 2", b.land)
	}
}

// On a tray the pieces of a kind lie together, a dark one nobody was told of
// last; the order of the game is left alone.
func TestByKind(t *testing.T) {
	cell := func(k rules.Kind) board.Cell { return board.Cell{Piece: rules.Piece{Kind: k}} }
	dark := board.Cell{Dark: true}
	in := []board.Cell{cell(rules.Pawn), dark, cell(rules.Rook), cell(rules.Pawn), cell(rules.Knight), cell(rules.Rook)}
	kept := slices.Clone(in)
	want := []board.Cell{cell(rules.Rook), cell(rules.Rook), cell(rules.Knight), cell(rules.Pawn), cell(rules.Pawn), dark}
	if got := byKind(in); !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if !slices.Equal(in, kept) {
		t.Error("the pieces taken were reordered")
	}
}

// A jump of several moves to a checkmate presses 絕殺 at once, though no piece
// lands. A board turned there, or first shown there, has none.
func TestBoardStampJump(t *testing.T) {
	const fen, k = "3k5/1R7/9/9/9/9/9/9/9/R3K4 w - - 0 1", 2
	g, err := rules.NewGame(fen, rules.Options{})
	if err != nil {
		t.Fatal(err)
	}
	b := startBoard(t, 2*boardWidth, 2*boardHeight, board.NewXiangqi(fen, g, true, true), nil)
	x, y := fit(b.skin.Peek(), ui.Rect{W: b.w, H: b.h}).point(theme.StampCheckCol, theme.StampCheckRow)
	ink := ui.Point{X: x - 0.15*theme.StampCheckHeight*k, Y: y}
	plain := b.Image().RGBAAt(int(ink.X), int(ink.Y))
	none := func(when string) {
		t.Helper()
		b.Advance(stampPress + stampSettle)
		if b.Image().RGBAAt(int(ink.X), int(ink.Y)) != plain {
			t.Errorf("a seal %s", when)
		}
	}
	show := func() {
		b.core.Update()
		b.publish()
		b.Frame()
	}
	for _, m := range []rules.Move{{From: square(t, "e0"), To: square(t, "f0")}, {From: square(t, "d9"), To: square(t, "e9")}, {From: square(t, "a0"), To: square(t, "a9")}} {
		if err := g.Play(m); err != nil {
			t.Fatalf("%v: %v", m, err)
		}
	}
	show()
	b.Advance(stampPress + stampSettle)
	wantColour(t, b.Tester, "the seal", ink.X, ink.Y, theme.SealRed)
	b.Advance(stampMateStay + stampFade + 50*time.Millisecond)
	none("past its time")
	if b.FrameRequested() {
		t.Error("the seal's animation does not end")
	}
	b.core.Flip()
	show()
	none("on turning the board")

	b = startBoard(t, 2*boardWidth, 2*boardHeight, board.NewXiangqi(fen, g, true, true), nil)
	b.Frame()
	none("on a board first shown at the end")
}

// A press belongs to the number of Board's input it began under. Another
// number ends it with no tap, before a frame has passed or after, though the
// board shows the very same position; the piece it carried is back on its
// square; and what is left of the press does nothing. The next press is whole.
func TestBoardInput(t *testing.T) {
	for _, framed := range []bool{false, true} {
		for _, drag := range []bool{false, true} {
			for _, finger := range []bool{false, true} {
				at := fmt.Sprintf("framed %v, drag %v, finger %v", framed, drag, finger)
				b := startXiangqi(t, boardWidth, boardHeight, rules.StartFEN)
				from, to := b.at("h2"), b.at("e2")
				if finger {
					b.FingerDown(from)
				} else {
					b.Press(from, 0)
				}
				if drag {
					if finger {
						b.FingerMove(to)
					} else {
						b.MoveTo(to)
					}
					b.Frame()
					if b.piece(from) || !b.piece(to) {
						t.Fatalf("%s: the piece is not carried", at)
					}
				}
				b.input.Set(1)
				b.input.Set(2) // twice before the board looks
				if framed {
					b.Frame()
					if drag && (!b.piece(from) || b.piece(to)) {
						t.Errorf("%s: the piece is still carried after the press ended", at)
					}
				}
				end := to
				if !drag {
					end = from
				}
				if finger {
					b.FingerMove(end)
					b.FingerUp(end)
				} else {
					b.MoveTo(end)
					b.Release(end)
				}
				b.Advance(userPace.total())
				b.wantTaps(at + ": a press from before the number changed")
				// Under the mouse a piece is drawn lit: only a finger shows it plain.
				if b.piece(to) || finger && !b.piece(from) {
					t.Errorf("%s: the piece did not stay on its square", at)
				}
				if b.land != 0 || b.refusals != 0 || len(b.lifts) != 0 {
					t.Errorf("%s: an ended press was heard: %d landings, %d refusals, %d lifts", at, b.land, b.refusals, len(b.lifts))
				}
				b.Drag(from, to)
				b.wantTaps(at+": the next drag", "h2", "e2")
			}
		}
	}
	// A number that stays leaves a drag alone, whatever else is published.
	b := startXiangqi(t, boardWidth, boardHeight, rules.StartFEN)
	b.Press(b.at("h2"), 0)
	b.MoveTo(b.at("e2"))
	b.snap.Set(b.core.Snapshot())
	b.skin.Set(skin.Of(settings.SkinChunxiao))
	b.Frame()
	b.Release(b.at("e2"))
	b.wantTaps("a drag under the same number", "h2", "e2")
}
