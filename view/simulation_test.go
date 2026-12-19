package view

import (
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

// 清空 and 标准开局 ask first once the board holds more than the kings.
func TestEditorMoreMenu(t *testing.T) {
	g := startEditor(t)
	click(t, g.Tester, "更多操作")
	click(t, g.Tester, "标准开局")
	g.sync()
	if g.editor().Remaining[rules.Red][rules.Pawn] != 0 {
		t.Fatal("standard start not set up from a bare board")
	}
	click(t, g.Tester, "更多操作")
	click(t, g.Tester, "清空")
	wantText(t, g.Tester, "清空棋盘？")
	click(t, g.Tester, "清空") // the dialog's
	g.sync()
	if g.editor().Remaining[rules.Red][rules.Pawn] != 5 || g.editor().Squares[sq(4, 0)] != redKing {
		t.Fatalf("not cleared: %v", g.editor().Squares)
	}
	click(t, g.Tester, "更多操作")
	click(t, g.Tester, "翻转棋盘")
	g.sync()
	if !g.editor().Flipped {
		t.Fatal("not flipped")
	}
}
