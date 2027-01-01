package component

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/core/settings"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// rest lets the mouse's feedback on the board end.
func rest(b *boardTest) { b.Advance(2 * theme.HoverPieceTime) }

// The mouse over the board, in both skins: a piece of the side to move rises
// and shows the hand; the other side's pieces, an empty point, and everything
// on a board that cannot be moved on answer nothing; a finger, the mouse
// leaving and a window that is not the active one leave nothing behind.
func TestBoardHover(t *testing.T) {
	for _, look := range []string{settings.SkinPavilion, settings.SkinChunxiao} {
		b := startXiangqi(t, 460, 560, rules.StartFEN)
		b.skin.Set(skin.Of(look))
		b.Frame()
		k := fit(b.skin.Peek(), ui.Rect{W: b.w, H: b.h}).k
		m := standOf(b.skin.Peek(), theme.BoardPitch*k)
		bare := b.Image()
		mine, theirs, empty := b.at("b2"), b.at("b7"), b.at("e4")

		b.MoveTo(mine)
		wantCursor(t, b.Tester, look+": my piece", s.CursorPointer)
		rest(b)
		up := b.Image()
		if !raised(bare, up, mine, m, theme.HoverPieceUp*k) {
			t.Errorf("%s: the piece under the mouse is not up by %v", look, theme.HoverPieceUp*k)
		}
		if changed(bare, up, b.at("h2"), m.r+4) {
			t.Errorf("%s: another piece changed", look)
		}
		// Within the square nothing is drawn again.
		idle := b.Stats()
		b.MoveTo(ui.Point{X: mine.X + 3, Y: mine.Y - 2})
		b.MoveTo(ui.Point{X: mine.X - 4, Y: mine.Y + 3})
		b.Advance(time.Second)
		if got := b.Stats(); got.Painted != idle.Painted || b.FrameRequested() {
			t.Errorf("%s: moving within a square paints: %+v, then %+v", look, idle, got)
		}

		for what, p := range map[string]ui.Point{"their piece": theirs, "an empty point": empty} {
			b.MoveTo(p)
			wantCursor(t, b.Tester, look+": "+what, s.CursorDefault)
			rest(b)
			if !equal(bare, b.Image()) {
				t.Errorf("%s: %s answers the mouse, or the piece left stays up", look, what)
			}
		}

		// Fast from one piece to the next: only the last one is up.
		for _, sq := range []string{"a0", "b0", "c0", "d0", "e0"} {
			b.MoveTo(b.at(sq))
		}
		rest(b)
		if im := b.Image(); !raised(bare, im, b.at("e0"), m, theme.HoverPieceUp*k) || changed(bare, im, b.at("c0"), m.r-2) {
			t.Errorf("%s: after a fast pass the wrong pieces are up", look)
		}

		b.SetWindowActive(false)
		rest(b)
		if !equal(bare, b.Image()) {
			t.Errorf("%s: a window that is not active keeps the hover", look)
		}
		b.SetWindowActive(true)

		b.MoveTo(mine)
		rest(b)
		b.MoveTo(ui.Point{X: 2, Y: 2})
		rest(b)
		if !equal(bare, b.Image()) {
			t.Errorf("%s: the hover stays after the mouse left the pieces", look)
		}
		wantCursor(t, b.Tester, look+": off the board", s.CursorDefault)

		// A finger shows nothing of the mouse's.
		b.MoveTo(mine)
		rest(b)
		b.FingerDown(b.at("h2"))
		rest(b)
		if changed(bare, b.Image(), mine, m.r+4) {
			t.Errorf("%s: a finger leaves the mouse's hover", look)
		}
		b.FingerCancel()
		rest(b)
		b.taps = nil
	}
}

// With a piece picked, the point under the mouse that it can go to is marked
// more strongly, and so is the piece it can take; other points are not. No
// tap is sent by moving the mouse.
func TestBoardHoverTargets(t *testing.T) {
	b := startXiangqi(t, 460, 560, rules.StartFEN)
	b.ClickAt(b.at("b2"))
	b.Advance(time.Second)
	b.MoveTo(ui.Point{X: 2, Y: 2})
	rest(b)
	b.wantTaps("pick", "b2")
	picked := b.Image()
	k := fit(b.skin.Peek(), ui.Rect{W: b.w, H: b.h}).k

	goes, takes, not := b.at("b4"), b.at("b9"), b.at("a4")
	b.MoveTo(goes)
	wantCursor(t, b.Tester, "a point to go to", s.CursorPointer)
	rest(b)
	if im := b.Image(); !changed(picked, im, goes, theme.HoverBed*k) || changed(picked, im, b.at("b5"), theme.HoverBed*k) {
		t.Error("the point under the mouse is not the only one marked more strongly")
	}
	b.MoveTo(takes)
	wantCursor(t, b.Tester, "a piece to take", s.CursorPointer)
	rest(b)
	if im := b.Image(); !changed(picked, im, takes, theme.MarkCaptureReach*k) || changed(picked, im, goes, theme.HoverBed*k) {
		t.Error("the piece to take is not marked more strongly, or the point left still is")
	}
	b.MoveTo(not)
	wantCursor(t, b.Tester, "a point it cannot go to", s.CursorDefault)
	rest(b)
	if !equal(picked, b.Image()) {
		t.Error("a point the piece cannot go to answers")
	}
	b.MoveTo(b.at("b2"))
	wantCursor(t, b.Tester, "the piece picked", s.CursorPointer)
	rest(b)
	if !equal(picked, b.Image()) {
		t.Error("the piece picked changes under the mouse")
	}
	b.wantTaps("moving the mouse")

	// Carried, the piece lights where it can go and shows the grabbing hand;
	// one gesture is one move.
	b.Press(b.at("b2"), 0)
	b.MoveTo(ui.Point{X: goes.X, Y: goes.Y + 20})
	b.MoveTo(goes)
	wantCursor(t, b.Tester, "carrying", s.CursorGrabbing)
	b.Release(goes)
	b.Advance(2 * time.Second)
	b.wantTaps("the drag", "b4")
	if b.land != 1 {
		t.Errorf("%d moves landed, want 1", b.land)
	}
	// It is the other side's turn now, and the mouse is over the piece moved.
	wantCursor(t, b.Tester, "after the move", s.CursorDefault)
}

// A board that shows only, one whose side cannot move now, and one whose
// move is with the server answer nothing; when the turn comes while the mouse
// rests on a piece, it answers without the mouse moving.
func TestBoardHoverStates(t *testing.T) {
	g, _ := rules.NewGame(rules.StartFEN, rules.Options{})
	watch := startBoard(t, 460, 560, board.NewXiangqi(rules.StartFEN, g, false, false), func(rules.Move) {})
	bare := watch.Image()
	watch.MoveTo(watch.at("b2"))
	rest(watch)
	wantCursor(t, watch.Tester, "a board that shows only", s.CursorDefault)
	if !equal(bare, watch.Image()) || watch.FrameRequested() {
		t.Error("a board that shows only answers the mouse")
	}

	b := startXiangqi(t, 460, 560, rules.StartFEN)
	bare = b.Image()
	n := b.snap.Peek()
	n.Sending = true
	b.snap.Set(n)
	b.Frame()
	b.MoveTo(b.at("b2"))
	rest(b)
	wantCursor(t, b.Tester, "waiting for the server", s.CursorDefault)
	if !equal(bare, b.Image()) {
		t.Error("a board that waits for the server answers the mouse")
	}
	n.Sending = false
	b.snap.Set(n)
	b.Frame()
	wantCursor(t, b.Tester, "the wait over", s.CursorPointer)
	rest(b)
	if equal(bare, b.Image()) {
		t.Error("the piece under a resting mouse does not answer once it can be moved")
	}
	n.CanMove = false
	b.snap.Set(n)
	b.Frame()
	rest(b)
	wantCursor(t, b.Tester, "not the user's turn", s.CursorDefault)
	if !equal(bare, b.Image()) {
		t.Error("the hover stays when the user can no longer move")
	}

	// Less motion: nothing moves, the piece is lighter in its place.
	still := startXiangqi(t, 460, 560, rules.StartFEN)
	still.SetPreferences(ui.Preferences{ReduceMotion: true})
	still.Frame()
	bare = still.Image()
	k := fit(still.skin.Peek(), ui.Rect{W: still.w, H: still.h}).k
	m := standOf(still.skin.Peek(), theme.BoardPitch*k)
	p := still.at("b2")
	still.MoveTo(p)
	still.Frame()
	if im := still.Image(); raised(bare, im, p, m, theme.HoverPieceUp*k) || !changed(bare, im, p, m.r/2) {
		t.Error("with less motion the piece moves, or shows nothing")
	}
}
