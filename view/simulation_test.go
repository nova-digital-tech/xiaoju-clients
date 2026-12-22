package view

import (
	"errors"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/local"
	"github.com/nova-digital-tech/xiaoju-clients/platform/mock"
)

// startEditor opens the editor from the home page, on the real core. Its
// helpers are those of a game against the computer.
func startEditor(t *testing.T) *computerGame {
	t.Helper()
	clk := mock.NewClock(time.Unix(1000, 0))
	c := core.New(core.Platform{
		Storage: mock.NewStorage(), Secure: mock.NewSecureStorage(), Clock: clk,
		Socket: mock.NewServer(), Login: mock.NewLogin(), App: mock.App{},
	})
	t.Cleanup(c.Close)
	a := New(c)
	g := &computerGame{Tester: ui.NewTester(a.View, 360, 740), t: t, a: a, core: c, clk: clk}
	t.Cleanup(g.Close)
	g.SetLocale("zh-Hans")
	g.sync()
	a.navigate(core.Navigate{To: core.PageHome})
	g.sync()
	click(t, g.Tester, "模拟棋局")
	g.sync()
	wantPath(t, a, "/game/editor")
	if !g.editor().Active {
		t.Fatal("the editor is not open")
	}
	if u := g.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
	return g
}

func (g *computerGame) editor() local.EditorSnapshot { return g.a.Editor.Peek() }

// center is the middle of the element found by label.
func (g *computerGame) center(label string) ui.Point {
	g.t.Helper()
	r, ok := g.Find(label)
	if !ok {
		g.t.Fatalf("no %q; the window shows %q", label, g.Texts())
	}
	return ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
}

func sq(file, rank int) rules.Square { return rules.NewSquare(file, rank) }

var (
	redRook   = rules.Piece{Kind: rules.Rook, Color: rules.Red}
	redKing   = rules.Piece{Kind: rules.King, Color: rules.Red}
	blackKing = rules.Piece{Kind: rules.King, Color: rules.Black}
)

// A piece is placed by a drag or by taps, not beyond its number; its tray
// says when none is left.
func TestEditorTrayLimit(t *testing.T) {
	g := startEditor(t)
	g.Drag(g.center("红方車，还可放 2 枚"), g.at(sq(0, 0)))
	g.sync()
	if g.editor().Squares[sq(0, 0)] != redRook {
		t.Fatalf("dragged rook not placed: %v", g.editor().Squares[sq(0, 0)])
	}
	g.ClickAt(g.center("红方車，还可放 1 枚"))
	g.sync()
	g.ClickAt(g.at(sq(8, 0)))
	g.sync()
	if g.editor().Squares[sq(8, 0)] != redRook {
		t.Fatal("tapped rook not placed")
	}
	g.center("红方車已用完")
	g.Drag(g.center("红方車已用完"), g.at(sq(1, 2)))
	g.ClickAt(g.center("红方車已用完"))
	g.sync()
	g.ClickAt(g.at(sq(2, 2)))
	g.sync()
	if g.editor().Squares[sq(1, 2)] != (rules.Piece{}) || g.editor().Squares[sq(2, 2)] != (rules.Piece{}) || g.editor().Remaining[rules.Red][rules.Rook] != 0 {
		t.Fatal("a rook placed beyond its number")
	}
	// A finger drags too, the piece drawn above it; it lands where the
	// finger lifts.
	from, to := g.center("黑方卒，还可放 5 枚"), g.at(sq(0, 6))
	g.FingerDown(from)
	g.FingerMove(ui.Point{X: from.X, Y: from.Y - 30})
	g.FingerMove(to)
	g.Frame()
	g.FingerUp(to)
	g.sync()
	if g.editor().Squares[sq(0, 6)] != (rules.Piece{Kind: rules.Pawn, Color: rules.Black}) {
		t.Fatal("pawn not placed by a finger")
	}
}

// A king moves by a drag and by taps, and cannot be removed; another piece
// can, by a tap on the removal area or a drag into it.
func TestEditorMoveAndRemove(t *testing.T) {
	g := startEditor(t)
	g.Drag(g.at(sq(4, 0)), g.at(sq(3, 0)))
	g.sync()
	g.ClickAt(g.at(sq(4, 9)))
	g.sync()
	if g.HasText("点这里移除") {
		t.Fatal("removal area for a king")
	}
	g.ClickAt(g.at(sq(5, 9)))
	g.sync()
	if g.editor().Squares[sq(3, 0)] != redKing || g.editor().Squares[sq(5, 9)] != blackKing {
		t.Fatalf("kings not moved: %v", g.editor().Squares)
	}
	g.Drag(g.at(sq(3, 0)), g.center("红方車，还可放 2 枚"))
	g.sync()
	if g.editor().Squares[sq(3, 0)] != redKing {
		t.Fatal("king removed")
	}

	g.Drag(g.center("红方車，还可放 2 枚"), g.at(sq(0, 0)))
	g.sync()
	g.Drag(g.center("红方車，还可放 1 枚"), g.at(sq(8, 0)))
	g.sync()
	g.ClickAt(g.at(sq(0, 0)))
	g.sync()
	g.ClickAt(g.center("点这里移除"))
	g.sync()
	if g.editor().Squares[sq(0, 0)] != (rules.Piece{}) {
		t.Fatal("tapped rook not removed")
	}
	// Dragged into the removal area, which shows once the drag begins.
	from := g.at(sq(8, 0))
	g.Press(from, 0)
	g.MoveTo(ui.Point{X: from.X, Y: from.Y - 20})
	g.Frame()
	bin := g.center("拖到这里移除")
	g.MoveTo(bin)
	g.Release(bin)
	g.sync()
	if g.editor().Squares[sq(8, 0)] != (rules.Piece{}) || g.editor().Remaining[rules.Red][rules.Rook] != 2 {
		t.Fatal("dragged rook not removed")
	}
	if !g.HasText("红方車，还可放 2 枚") {
		t.Fatalf("trays not back: %q", g.Texts())
	}
}

// A position the rules refuse does not start, and says why and where: the
// kings face each other on the editor's first board.
func TestEditorRefusedStart(t *testing.T) {
	g := startEditor(t)
	click(t, g.Tester, "开始")
	g.sync()
	e := g.editor().Error
	wantText(t, g.Tester, "请调整局面，避免将帅照面")
	if e == nil || len(e.Squares) != 2 || g.snap().Active {
		t.Fatalf("started, or marked %+v", e)
	}
	if g.HasText("模拟棋局") {
		t.Fatal("the simulated game shows")
	}
	// The board still takes the change, after which the reason goes.
	g.Drag(g.at(sq(4, 9)), g.at(sq(3, 9)))
	g.sync()
	if g.editor().Squares[sq(3, 9)] != blackKing || g.HasText("请调整局面，避免将帅照面") {
		t.Fatal("the change is not taken, or the reason stays")
	}
	click(t, g.Tester, "开始")
	g.sync()
	wantText(t, g.Tester, "模拟棋局")
}

// The simulated game starts on the position set up, both sides the user's;
// 重新摆棋 from the menu and from the result returns to the editor with the
// position as it was set up.
func TestSimulationReedit(t *testing.T) {
	g := startEditor(t)
	g.Drag(g.at(sq(4, 9)), g.at(sq(3, 9)))
	g.Drag(g.center("红方車，还可放 2 枚"), g.at(sq(0, 0)))
	click(t, g.Tester, "黑方")
	g.sync()
	setUp := g.editor().Squares
	if g.editor().Side != rules.Black {
		t.Fatal("black does not move first")
	}
	click(t, g.Tester, "开始")
	g.sync()
	wantText(t, g.Tester, "模拟棋局")
	if !g.snap().Active || g.snap().Board.Turn != rules.Black {
		t.Fatalf("game %+v", g.snap())
	}
	// Black, then Red: the user moves both.
	g.Drag(g.at(sq(3, 9)), g.at(sq(3, 8)))
	g.sync()
	g.ClickAt(g.at(sq(0, 0)))
	g.sync()
	g.ClickAt(g.at(sq(0, 5)))
	g.sync()
	if g.snap().Plies != 2 {
		t.Fatalf("%d moves played", g.snap().Plies)
	}

	click(t, g.Tester, "棋局菜单")
	click(t, g.Tester, "悔棋")
	g.sync()
	if g.snap().Plies != 1 {
		t.Fatalf("undo left %d moves", g.snap().Plies)
	}
	click(t, g.Tester, "棋局菜单")
	click(t, g.Tester, "重新摆棋")
	g.sync()
	wantText(t, g.Tester, "自由摆棋")
	if g.editor().Squares != setUp || g.editor().Side != rules.Black || g.snap().Active {
		t.Fatal("the editor does not hold the position set up")
	}

	click(t, g.Tester, "开始")
	g.sync()
	g.ClickAt(g.at(sq(3, 9)))
	g.sync()
	g.ClickAt(g.at(sq(3, 8)))
	g.sync()
	click(t, g.Tester, "棋局菜单")
	click(t, g.Tester, "结束模拟")
	g.sync()
	wantText(t, g.Tester, "模拟结束")
	wantText(t, g.Tester, "共 1 步 · 黑方先行")
	click(t, g.Tester, "重新摆棋")
	g.sync()
	if g.editor().Squares != setUp || !g.HasText("自由摆棋") {
		t.Fatal("the result's 重新摆棋 does not return to the position set up")
	}

	// Back leaves the editor and closes it.
	g.Key(0, ui.KeyBack)
	g.sync()
	wantPath(t, g.a, "/home")
	if g.editor().Active {
		t.Fatal("the editor stays open")
	}
}

// 标准开局 and 清空 ask before they replace the setup: cancelled, the moved
// king and the side to move stay.
func TestEditorMoreMenu(t *testing.T) {
	g := startEditor(t)
	g.Drag(g.at(sq(4, 9)), g.at(sq(3, 9)))
	click(t, g.Tester, "黑方")
	g.sync()
	click(t, g.Tester, "更多操作")
	click(t, g.Tester, "标准开局")
	wantText(t, g.Tester, "摆成标准开局？")
	click(t, g.Tester, "取消")
	g.sync()
	if g.editor().Squares[sq(3, 9)] != blackKing || g.editor().Side != rules.Black {
		t.Fatal("cancelled 标准开局 changed the setup")
	}
	click(t, g.Tester, "更多操作")
	click(t, g.Tester, "标准开局")
	click(t, g.Tester, "恢复")
	g.sync()
	if g.editor().Squares != standardSquares() || g.editor().Side != rules.Red {
		t.Fatal("standard start not set up")
	}

	click(t, g.Tester, "更多操作")
	click(t, g.Tester, "清空")
	wantText(t, g.Tester, "清空棋盘？")
	click(t, g.Tester, "取消")
	g.sync()
	if g.editor().Remaining[rules.Red][rules.Pawn] != 0 {
		t.Fatal("cancelled 清空 cleared")
	}
	click(t, g.Tester, "更多操作")
	click(t, g.Tester, "清空")
	click(t, g.Tester, "清空") // the dialog's
	g.sync()
	if g.editor().Remaining[rules.Red][rules.Pawn] != 5 || g.editor().Squares[sq(4, 0)] != redKing {
		t.Fatalf("not cleared: %v", g.editor().Squares)
	}
	// 标准开局 on the standard start, and 清空 on the kings alone, change
	// nothing and ask nothing.
	click(t, g.Tester, "更多操作")
	click(t, g.Tester, "清空")
	if g.HasText("清空棋盘？") {
		t.Fatal("清空 asks on the kings alone")
	}

	click(t, g.Tester, "更多操作")
	click(t, g.Tester, "翻转棋盘")
	g.sync()
	if !g.editor().Flipped {
		t.Fatal("not flipped")
	}
}

// 复制局面 copies the position as edited, with the side chosen, however the
// board is turned, and says when the clipboard refuses it. It changes nothing.
func TestEditorCopyPosition(t *testing.T) {
	g := startEditor(t)
	copied := func(want string) {
		t.Helper()
		before := g.editor()
		g.SetClipboard("")
		click(t, g.Tester, "更多操作")
		wantText(t, g.Tester, "FEN")
		click(t, g.Tester, "复制局面")
		wantText(t, g.Tester, "已复制局面（FEN）")
		if got := g.Clipboard(); got != want {
			t.Errorf("copied %q, want %q", got, want)
		}
		if g.editor() != before {
			t.Error("copying changed the editor")
		}
		g.Advance(3 * time.Second)
	}
	copied("4k4/9/9/9/9/9/9/9/9/4K4 w - - 0 1")
	g.Drag(g.center("红方車，还可放 2 枚"), g.at(sq(4, 3)))
	g.sync()
	click(t, g.Tester, "黑方")
	g.sync()
	const edited = "4k4/9/9/9/9/9/4R4/9/9/4K4 b - - 0 1"
	copied(edited)
	click(t, g.Tester, "更多操作")
	click(t, g.Tester, "翻转棋盘")
	g.sync()
	copied(edited)
	click(t, g.Tester, "红方")
	g.sync()
	// Black is in check with Red to move: no game starts from it, and it is
	// still what the board shows.
	copied("4k4/9/9/9/9/9/4R4/9/9/4K4 w - - 0 1")

	g.SetClipboard("")
	g.FailClipboard(errors.New("refused"))
	click(t, g.Tester, "更多操作")
	click(t, g.Tester, "复制局面")
	wantText(t, g.Tester, "复制失败，请允许访问剪贴板后重试")
	if g.Clipboard() != "" || g.HasText("已复制局面（FEN）") {
		t.Error("a refused copy is said to be made")
	}
	if u := g.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func standardSquares() [rules.Squares]rules.Piece {
	e, _ := local.EditorFrom(rules.StartFEN)
	return e.Snapshot().Squares
}

// The simulated game is reviewed move by move, back to its start and forward
// again, without losing a move; moves are played again at the last.
func TestSimulationReview(t *testing.T) {
	g := startEditor(t)
	g.Drag(g.at(sq(4, 9)), g.at(sq(3, 9)))
	g.sync()
	g.Drag(g.center("红方車，还可放 2 枚"), g.at(sq(0, 0)))
	g.sync()
	click(t, g.Tester, "开始")
	g.sync()
	g.Drag(g.at(sq(4, 0)), g.at(sq(4, 1)))
	g.sync()
	g.Drag(g.at(sq(3, 9)), g.at(sq(3, 8)))
	g.sync()
	live := g.snap().Board.Squares
	click(t, g.Tester, "上一步")
	g.sync()
	if s := g.snap(); s.Shown != 1 || s.Plies != 2 || s.Board.Squares[sq(3, 9)].Piece != blackKing {
		t.Fatalf("one back: shown %d of %d", s.Shown, s.Plies)
	}
	click(t, g.Tester, "回到起点")
	g.sync()
	if s := g.snap(); s.Shown != 0 || s.Board.Squares[sq(4, 0)].Piece != redKing {
		t.Fatalf("at the start: shown %d", s.Shown)
	}
	click(t, g.Tester, "下一步")
	click(t, g.Tester, "下一步")
	g.sync()
	if s := g.snap(); s.Shown != 2 || s.Plies != 2 || s.Board.Squares != live {
		t.Fatalf("forward again: shown %d of %d", s.Shown, s.Plies)
	}
	g.Drag(g.at(sq(4, 1)), g.at(sq(4, 0)))
	g.sync()
	if g.snap().Plies != 3 {
		t.Fatal("no move after the review")
	}
}

// A game ended on the board keeps its result while an earlier position is
// shown, and stepping back to its last position does not open the result
// again.
func TestSimulationReviewAfterEnd(t *testing.T) {
	g := startEditor(t)
	g.Drag(g.at(sq(4, 9)), g.at(sq(3, 9)))
	g.sync()
	g.Drag(g.center("红方車，还可放 2 枚"), g.at(sq(1, 8)))
	g.sync()
	g.Drag(g.center("红方車，还可放 1 枚"), g.at(sq(0, 0)))
	g.sync()
	click(t, g.Tester, "开始")
	g.sync()
	g.Drag(g.at(sq(0, 0)), g.at(sq(0, 9))) // mate
	g.sync()
	g.Advance(3 * time.Second) // the result waits for the seal
	wantText(t, g.Tester, "红方胜 · 绝杀")
	g.Key(0, ui.KeyEscape)
	g.sync()
	if g.HasText("模拟结束") {
		t.Fatal("the result stays")
	}
	click(t, g.Tester, "上一步")
	g.sync()
	if g.HasText("模拟结束") || g.snap().Shown != 0 {
		t.Fatal("the result opened on stepping back")
	}
	click(t, g.Tester, "棋局菜单")
	click(t, g.Tester, "结束模拟")
	g.sync()
	wantText(t, g.Tester, "红方胜 · 绝杀")
	g.Key(0, ui.KeyEscape)
	g.sync()
	click(t, g.Tester, "下一步")
	g.sync()
	if g.HasText("模拟结束") || g.snap().Shown != 1 {
		t.Fatalf("the result opened again on stepping forward: %q", g.Texts())
	}
}
