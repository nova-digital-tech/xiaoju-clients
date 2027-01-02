package view

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/account"
	"github.com/nova-digital-tech/xiaoju-clients/core/local"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/core/record"
	"github.com/nova-digital-tech/xiaoju-clients/platform/mock"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/page"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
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
	a.Account.Set(account.Snapshot{State: account.SignedIn, Me: newMe}) // 模拟棋局 needs an account
	click(t, g.Tester, "模拟棋局")
	g.sync()
	wantPath(t, a, "/game/editor")
	if !g.study().Active {
		t.Fatal("the editor is not open")
	}
	if u := g.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
	return g
}

func (g *computerGame) study() local.StudySnapshot { return g.a.Study.Peek() }

func (g *computerGame) editor() local.EditorSnapshot { return g.study().Editor }

// play makes the moves on the board.
func (g *computerGame) play(moves ...string) {
	g.t.Helper()
	for _, s := range moves {
		m := parseMove(g.t, s)
		g.ClickAt(g.at(m.From))
		g.sync()
		g.ClickAt(g.at(m.To))
		g.sync()
	}
}

// startMate sets up a game of two rooks against the black king, which
// a1a10 mates: 0,0 to 0,9.
func startMate(t *testing.T) *computerGame {
	t.Helper()
	g := startEditor(t)
	g.Drag(g.at(sq(4, 9)), g.at(sq(3, 9)))
	g.sync()
	g.Drag(g.center("红方車，还可放 2 枚"), g.at(sq(1, 8)))
	g.sync()
	g.Drag(g.center("红方車，还可放 1 枚"), g.at(sq(0, 0)))
	g.sync()
	click(t, g.Tester, "开始模拟")
	g.sync()
	return g
}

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
	// Dragged from the tray it stays picked, as after a tap: the next goes by
	// a tap alone.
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
// can, by 移走 while it is picked or a drag back to the trays, and 撤销 puts it
// back. A piece picked in a tray leaves 撤销 as it is.
func TestEditorMoveAndRemove(t *testing.T) {
	g := startEditor(t)
	g.Drag(g.at(sq(4, 0)), g.at(sq(3, 0)))
	g.sync()
	g.ClickAt(g.at(sq(4, 9)))
	g.sync()
	if hasLabel(g.Tester, "移走") {
		t.Fatal("移走 for a king")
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
	if hasLabel(g.Tester, "撤销") {
		t.Fatal("撤销 beside 移走")
	}
	click(t, g.Tester, "移走")
	g.sync()
	if g.editor().Squares[sq(0, 0)] != (rules.Piece{}) {
		t.Fatal("picked rook not removed")
	}
	click(t, g.Tester, "撤销")
	g.sync()
	if g.editor().Squares[sq(0, 0)] != redRook {
		t.Fatal("撤销 did not put the rook back")
	}
	g.ClickAt(g.center("红方馬，还可放 2 枚"))
	g.sync()
	if hasLabel(g.Tester, "移走") || !hasLabel(g.Tester, "撤销") {
		t.Fatal("移走 for a piece of the tray")
	}
	g.ClickAt(g.center("红方馬，还可放 2 枚"))
	g.sync()
	// Turned round, the board still gives the piece under the pointer.
	g.core.StudyFlip()
	g.sync()
	turned := func(q rules.Square) ui.Point { return g.at(sq(8-int(q.File()), 9-int(q.Rank()))) }
	for _, to := range []string{"红方車已用完", "黑方卒，还可放 5 枚"} { // either side's tray
		from := sq(8, 0)
		if to != "红方車已用完" {
			from = sq(0, 0)
		}
		g.Drag(turned(from), g.center(to))
		g.sync()
		if g.editor().Squares[from] != (rules.Piece{}) {
			t.Fatalf("the rook dragged to %s was not removed", to)
		}
	}
	click(t, g.Tester, "撤销")
	g.sync()
	click(t, g.Tester, "撤销")
	g.sync()
	if g.editor().Squares[sq(8, 0)] != redRook || g.editor().Squares[sq(0, 0)] != redRook {
		t.Fatal("撤销 did not put the dragged rooks back")
	}
	for _, from := range []rules.Square{sq(8, 0), sq(0, 0)} {
		g.Drag(turned(from), g.center("红方兵，还可放 5 枚"))
		g.sync()
	}
	if g.editor().Remaining[rules.Red][rules.Rook] != 2 {
		t.Fatal("dragged rook not removed")
	}
	if !hasLabel(g.Tester, "红方車，还可放 2 枚") {
		t.Fatalf("trays not back: %q", g.Texts())
	}
}

// A position the rules refuse does not start and says why;
// the board still takes the change that mends it.
func TestEditorRefusedStart(t *testing.T) {
	g := startEditor(t)
	if err := g.Click("开始模拟"); err != nil {
		t.Fatal(err)
	}
	g.sync()
	wantText(t, g.Tester, "请隔开将帅，或移动将帅")
	if g.study().Playing {
		t.Fatal("started")
	}
	g.Advance(3 * time.Second)
	g.Drag(g.center("红方兵，还可放 5 枚"), g.at(sq(0, 0))) // where no pawn can be
	g.sync()
	wantText(t, g.Tester, "请调整兵、卒的位置")
	g.Drag(g.at(sq(4, 9)), g.at(sq(3, 9)))
	g.sync()
	g.Drag(g.center("红方車，还可放 2 枚"), g.at(sq(0, 0)))
	g.sync()
	click(t, g.Tester, "开始模拟")
	g.sync()
	if !g.study().Playing || !hasLabel(g.Tester, "红方行棋 · 第 0 / 0 步") {
		t.Fatalf("not started: %q", g.Texts())
	}
}

// Both sides are the user's, Black first here. Zero moves end at once; the end
// goes back to the position set up.
func TestSimulationPlay(t *testing.T) {
	g := startEditor(t)
	g.Drag(g.at(sq(4, 9)), g.at(sq(3, 9)))
	g.sync()
	g.Drag(g.center("红方車，还可放 2 枚"), g.at(sq(0, 0)))
	g.sync()
	click(t, g.Tester, "黑方先行")
	g.sync()
	setUp := g.editor().Squares
	board, _ := g.Find("棋盘")
	click(t, g.Tester, "开始模拟")
	g.sync()
	if now, _ := g.Find("棋盘"); now != board {
		t.Errorf("the board moved from %v to %v", board, now)
	}
	wantText(t, g.Tester, "黑方行棋 · 第 0 / 0 步")
	click(t, g.Tester, "结束模拟")
	g.sync()
	if g.study().Playing || g.HasText("结束模拟？") {
		t.Fatal("zero moves did not end at once")
	}
	click(t, g.Tester, "开始模拟")
	g.sync()
	g.play("d9d8", "a0a5")
	if s := g.study(); s.Ply != 2 || s.Total != 2 || !g.HasText("第 2 / 2 步") {
		t.Fatalf("played %d of %d: %q", s.Ply, s.Total, g.Texts())
	}
	click(t, g.Tester, "起始")
	g.sync()
	click(t, g.Tester, "着法")
	g.sync()
	wantText(t, g.Tester, "着法记录")
	g.Key(0, ui.KeyBack)
	g.sync()
	if g.HasText("着法记录") || !g.study().Active {
		t.Fatal("Back did not close only the list")
	}
	click(t, g.Tester, "着法")
	g.sync()
	click(t, g.Tester, "第 1 步 · 黑方 · "+g.study().Moves[0][0])
	g.sync()
	if g.study().Ply != 1 || g.HasText("着法记录") {
		t.Fatalf("at move %d: %q", g.study().Ply, g.Texts())
	}
	g.Key(0, ui.KeyRight)
	g.sync()
	if g.study().Ply != 2 {
		t.Fatal("the arrow key does not step")
	}
	click(t, g.Tester, "结束模拟")
	g.sync()
	wantText(t, g.Tester, "本次模拟共 2 步，将恢复起始局面")
	click(t, g.Tester, "取消")
	g.sync()
	if !g.study().Playing {
		t.Fatal("取消 ended it")
	}
	click(t, g.Tester, "结束模拟")
	g.sync()
	click(t, g.Tester, "直接结束")
	g.sync()
	if s := g.study(); s.Playing || s.Editor.Squares != setUp || s.Editor.Side != rules.Black || !g.HasText("自由摆棋") {
		t.Fatalf("not back at the position set up: %q", g.Texts())
	}
	g.Key(0, ui.KeyBack)
	g.sync()
	wantPath(t, g.a, "/home")
	if g.study().Active {
		t.Fatal("the study stays open")
	}
	click(t, g.Tester, "模拟棋局")
	g.core.Sync()
	g.Frame()
	if g.editor().Squares != setUp || !g.HasText("继续上次的模拟？") {
		t.Fatalf("the draft is not back: %q", g.Texts())
	}
	wantClean(t, g.Tester)
}

// Another move from an earlier position asks before it replaces the later
// ones; the same move goes forward.
func TestSimulationBranch(t *testing.T) {
	g := startEditor(t)
	g.Drag(g.at(sq(4, 9)), g.at(sq(3, 9)))
	g.sync()
	g.Drag(g.center("红方車，还可放 2 枚"), g.at(sq(0, 0)))
	g.sync()
	click(t, g.Tester, "开始模拟")
	g.sync()
	g.play("a0a5", "d9d8", "a5a6")
	click(t, g.Tester, "上一步")
	click(t, g.Tester, "上一步")
	g.sync()
	g.play("d9d8")
	if s := g.study(); s.Ply != 2 || s.Total != 3 {
		t.Fatalf("the same move: %d of %d", s.Ply, s.Total)
	}
	g.play("a5a4")
	wantText(t, g.Tester, "将替换当前步之后的 1 步。")
	g.Key(0, ui.KeyEscape)
	g.sync()
	if s := g.study(); s.Total != 3 || s.Replacing != 0 {
		t.Fatalf("cancelled: %+v", s)
	}
	g.play("a5a4")
	click(t, g.Tester, "先保存原棋谱")
	g.sync()
	wantText(t, g.Tester, "原棋谱 · 共 3 步")
	click(t, g.Tester, "取消")
	g.sync()
	wantText(t, g.Tester, "替换后续走法？")
	click(t, g.Tester, "确认改走")
	g.sync()
	if s := g.study(); s.Ply != 3 || s.Total != 3 || s.Board.Squares[sq(0, 4)].Piece != redRook {
		t.Fatalf("not replaced: %d of %d", s.Ply, s.Total)
	}
}

// The game stays on the page once it is over: no result, no move, no sandbox,
// and the way back.
func TestSimulationEndOfGame(t *testing.T) {
	g := startMate(t)
	g.play("a0a9")
	g.Advance(3 * time.Second)
	wantText(t, g.Tester, "黑方被绝杀 · 第 1 / 1 步")
	if g.HasText("红方胜 · 绝杀") || hasLabel(g.Tester, "沙盘") || g.a.Record.Peek().Total > 0 {
		t.Fatalf("a result, a sandbox or a record: %q", g.Texts())
	}
	g.play("d9d8")
	if g.study().Total != 1 {
		t.Fatal("a move after the end")
	}
	click(t, g.Tester, "上一步")
	g.sync()
	wantText(t, g.Tester, "红方行棋 · 第 0 / 1 步")
	click(t, g.Tester, "沙盘")
	g.sync()
	g.play("a0a5")
	wantText(t, g.Tester, "试走 1 步")
	if s := g.study(); s.Ply != 0 || s.Total != 1 {
		t.Fatalf("the sandbox changed the game: %+v", s)
	}
	g.Key(0, ui.KeyBack)
	g.sync()
	if g.a.Sandbox.Peek().Active || !g.study().Playing {
		t.Fatal("Back did not leave only the sandbox")
	}
	click(t, g.Tester, "菜单")
	g.sync()
	click(t, g.Tester, "重新开始")
	g.sync()
	wantText(t, g.Tester, "将保存完整主线，包含当前步之后的走法。")
	click(t, g.Tester, "直接重开")
	g.sync()
	if s := g.study(); !s.Playing || s.Total != 0 {
		t.Fatalf("not started again: %+v", s)
	}
}

// 标准开局 and 清空棋盘 ask before they replace a position, and 撤销 takes them
// back.
func TestEditorMenu(t *testing.T) {
	g := startEditor(t)
	click(t, g.Tester, "标准开局") // only the kings: nothing to ask
	g.sync()
	if g.editor().Squares != standardSquares() {
		t.Fatal("standard start not set up")
	}
	menu := func(label string) {
		t.Helper()
		click(t, g.Tester, "菜单")
		g.sync()
		click(t, g.Tester, label)
		g.sync()
	}
	menu("清空棋盘")
	wantText(t, g.Tester, "清空棋盘？")
	click(t, g.Tester, "取消")
	g.sync()
	if g.editor().Squares != standardSquares() {
		t.Fatal("cancelled 清空 cleared")
	}
	menu("清空棋盘")
	click(t, g.Tester, "清空")
	g.sync()
	if g.editor().Remaining[rules.Red][rules.Pawn] != 5 || g.editor().Squares[sq(4, 0)] != redKing {
		t.Fatalf("not cleared: %v", g.editor().Squares)
	}
	menu("清空棋盘")
	if g.HasText("清空棋盘？") {
		t.Fatal("清空 asks on the kings alone")
	}
	click(t, g.Tester, "撤销")
	g.sync()
	if g.editor().Squares != standardSquares() {
		t.Fatal("not undone")
	}
	g.Drag(g.at(sq(0, 0)), g.at(sq(0, 1)))
	g.sync()
	click(t, g.Tester, "标准开局")
	g.sync()
	wantText(t, g.Tester, "恢复标准开局？")
	click(t, g.Tester, "恢复")
	g.sync()
	if g.editor().Squares != standardSquares() {
		t.Fatal("standard start not set up again")
	}
	menu("翻转棋盘")
	if !g.editor().Flipped {
		t.Fatal("not flipped")
	}
	// Turned, the board still takes a drag where the piece shows.
	turned := func(s rules.Square) ui.Point { return g.at(rules.NewSquare(8-s.File(), 9-s.Rank())) }
	g.Drag(turned(sq(0, 0)), turned(sq(0, 1)))
	g.sync()
	if g.editor().Squares[sq(0, 1)] != redRook {
		t.Fatal("a drag on the turned board went elsewhere")
	}
}

// 复制局面 copies what the board shows with the side to move there, however it
// is turned, and says when the clipboard refuses it.
func TestSimulationCopy(t *testing.T) {
	g := startEditor(t)
	copied := func(want string) {
		t.Helper()
		g.SetClipboard("")
		click(t, g.Tester, "菜单")
		g.sync()
		click(t, g.Tester, "复制局面")
		wantText(t, g.Tester, "已复制局面（FEN）")
		if got := g.Clipboard(); got != want {
			t.Errorf("copied %q, want %q", got, want)
		}
		g.Advance(3 * time.Second)
	}
	copied("4k4/9/9/9/9/9/9/9/9/4K4 w - - 0 1") // no game starts from it
	g.Drag(g.center("红方車，还可放 2 枚"), g.at(sq(4, 3)))
	g.sync()
	click(t, g.Tester, "黑方先行")
	g.sync()
	click(t, g.Tester, "菜单")
	g.sync()
	click(t, g.Tester, "翻转棋盘")
	g.sync()
	copied("4k4/9/9/9/9/9/4R4/9/9/4K4 b - - 0 1")
	click(t, g.Tester, "菜单")
	g.sync()
	click(t, g.Tester, "翻转棋盘")
	g.sync()
	click(t, g.Tester, "开始模拟")
	g.sync()
	g.play("e9d9", "e3e4")
	copied("3k5/9/9/9/9/4R4/9/9/9/4K4 b - - 0 1")
	click(t, g.Tester, "上一步")
	g.sync()
	copied("3k5/9/9/9/9/9/4R4/9/9/4K4 w - - 0 1")

	g.SetClipboard("")
	g.FailClipboard(errors.New("refused"))
	click(t, g.Tester, "菜单")
	g.sync()
	click(t, g.Tester, "复制局面")
	wantText(t, g.Tester, "复制失败，请允许访问剪贴板后重试")
}

// From the home page nothing is lost on the way out, which is said, unless
// nothing was set up. What is kept asks on the way in whether to go on.
func TestSimulationLeaveAndResume(t *testing.T) {
	g := startEditor(t)
	leave := func() {
		t.Helper()
		click(t, g.Tester, "返回")
		g.core.Sync()
		g.Frame()
		wantPath(t, g.a, "/home")
	}
	enter := func() {
		t.Helper()
		g.Advance(3 * time.Second)
		click(t, g.Tester, "模拟棋局")
		g.sync()
	}
	leave()
	if g.HasText("进度已保留，下次可继续") {
		t.Fatal("a bare board is said to be kept")
	}
	enter()
	g.Drag(g.at(sq(4, 9)), g.at(sq(3, 9)))
	g.sync()
	g.Drag(g.center("红方車，还可放 2 枚"), g.at(sq(0, 0)))
	g.sync()
	setUp := g.editor().Squares
	answer := func(yes string) {
		t.Helper()
		wantText(t, g.Tester, "继续上次的模拟？")
		wantText(t, g.Tester, "上次摆好的局面还没有走棋")
		click(t, g.Tester, yes)
		g.sync()
	}
	leave()
	wantText(t, g.Tester, "进度已保留，下次可继续")
	enter()
	answer("继续")
	if g.study().Playing || g.editor().Squares != setUp {
		t.Fatal("the position set up is not back")
	}
	click(t, g.Tester, "开始模拟")
	g.sync()
	leave()
	enter()
	answer("重新摆棋")
	pieces := 0
	for _, p := range g.editor().Squares {
		if p.Kind != rules.NoKind {
			pieces++
		}
	}
	if g.study().Playing || pieces != 2 {
		t.Fatalf("set up again with %d pieces", pieces)
	}
	leave()
	enter()
	if g.HasText("继续上次的模拟？") {
		t.Fatal("asked with only the kings kept")
	}
	g.Drag(g.center("红方車，还可放 2 枚"), g.at(sq(0, 0)))
	g.sync()
	click(t, g.Tester, "开始模拟")
	g.sync()
	g.play("a0a5", "d9d8")
	click(t, g.Tester, "上一步")
	g.sync()
	leave()
	enter()
	wantText(t, g.Tester, "继续上次的模拟？")
	wantText(t, g.Tester, "上次的模拟共 2 步，停在第 1 步")
	wantText(t, g.Tester, "重新摆棋后，未保存的走法将丢失。")
	click(t, g.Tester, "继续")
	g.sync()
	if s := g.study(); s.Ply != 1 || s.Total != 2 || g.HasText("继续上次的模拟？") {
		t.Fatalf("went on at %d of %d", s.Ply, s.Total)
	}
	leave()
	enter()
	g.Key(0, ui.KeyEscape) // no answer, also Android's Back: the game stays
	g.sync()
	wantPath(t, g.a, "/game/editor")
	if g.study().Total != 2 {
		t.Fatal("Back dropped the moves")
	}
	leave()
	enter()
	click(t, g.Tester, "重新摆棋")
	g.sync()
	if s := g.study(); s.Playing || s.Total != 0 || s.Editor.Squares != setUp {
		t.Fatalf("not back at the position set up: %+v", s)
	}
	wantClean(t, g.Tester)
}

// A study no draft keeps asks before its moves are lost, saves the whole line
// and leaves only once the server has it.
func TestSimulationLeaveUnkept(t *testing.T) {
	f, a, tt := openStudy(t)
	leave := func() {
		t.Helper()
		click(t, tt, "返回")
		tt.Advance(time.Second)
		wantText(t, tt, "返回上一页？")
		wantPath(t, a, "/game/editor")
	}
	leave()
	click(t, tt, "取消")
	tt.Advance(time.Second)
	wantCalls(t, f)
	leave()
	click(t, tt, "保存并返回")
	tt.Advance(time.Second)
	wantText(t, tt, "原棋谱 · 共 3 步")
	click(t, tt, "保存并返回")
	save := fmt.Sprintf("study save 模拟棋局 · 3 步 true %d", local.StudyStay)
	wantCalls(t, f, save)
	answer := func(r record.Snapshot) {
		f.l.Snapshot(r)
		tt.Frame()
		tt.Advance(time.Second)
	}
	answer(record.Snapshot{Busy: true})
	answer(record.Snapshot{})
	wantText(t, tt, "保存失败，请重试")
	wantPath(t, a, "/game/editor")
	click(t, tt, "保存并返回")
	answer(record.Snapshot{Busy: true})
	answer(record.Snapshot{SavedID: "9"})
	wantCalls(t, f, save, save, "close study")
	wantPath(t, a, "/home")
	wantText(t, tt, "已保存到我的棋谱")

	f, a, tt = openStudy(t)
	leave()
	click(t, tt, "直接返回")
	tt.Advance(time.Second)
	wantCalls(t, f, "close study")
	wantPath(t, a, "/home")
	if tt.HasText("进度已保留，下次可继续") {
		t.Fatal("lost moves are said to be kept")
	}
}

func standardSquares() [rules.Squares]rules.Piece {
	e, _ := local.EditorFrom(rules.StartFEN)
	return e.Snapshot().Squares
}

// openStudy opens the page on a study of three moves, shown at the second.
func openStudy(t *testing.T) (*fakeCore, *App, *ui.Tester) {
	t.Helper()
	f, a, tt := start(t)
	notify(f, tt, core.Navigate{To: core.PageHome})
	f.l.Snapshot(account.Snapshot{State: account.SignedIn, Me: &protocol.Me{ID: "u_1"}})
	st := local.NewStudy()
	st.Edit((*local.Editor).Standard)
	st.Start()
	for _, s := range []string{"h2e2", "h9g7", "h0g2"} {
		m := parseMove(t, s)
		st.Tap(m.From)
		st.Tap(m.To)
	}
	st.Jump(2)
	f.l.Snapshot(st.Snapshot())
	notify(f, tt, core.Navigate{To: core.PageGame, Arg: page.EditorArg})
	tt.Advance(time.Second)
	f.calls = nil
	return f, a, tt
}

// Saving on the way out keeps the whole line, is sent once, and stays with the
// name typed when the server fails; only its success closes it.
func TestSimulationSave(t *testing.T) {
	f, _, tt := openStudy(t)
	click(t, tt, "结束模拟")
	tt.Advance(time.Second)
	click(t, tt, "保存并结束")
	tt.Advance(time.Second)
	wantText(t, tt, "原棋谱 · 共 3 步")
	click(t, tt, "取消")
	tt.Advance(time.Second)
	wantText(t, tt, "结束模拟？") // back to the question
	click(t, tt, "保存并结束")
	tt.Advance(time.Second)
	click(t, tt, "保存并结束")
	want := fmt.Sprintf("study save 模拟棋局 · 3 步 true %d", local.StudyEnd)
	wantCalls(t, f, want)
	answer := func(r record.Snapshot) {
		f.l.Snapshot(r)
		tt.Frame()
		tt.Advance(time.Second)
	}
	answer(record.Snapshot{Busy: true})
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	tt.Click("保存并结束")
	wantText(t, tt, "原棋谱 · 共 3 步")
	wantCalls(t, f, want)
	answer(record.Snapshot{})
	wantText(t, tt, "保存失败，请重试")
	click(t, tt, "保存并结束")
	wantCalls(t, f, want, want)
	answer(record.Snapshot{Busy: true})
	answer(record.Snapshot{SavedID: "9"})
	if tt.HasText("原棋谱 · 共 3 步") || tt.HasText("结束模拟？") || !tt.HasText("已保存到我的棋谱") {
		t.Fatalf("after the save: %q", tt.Texts())
	}

	// From the menu only the moves up to the one shown.
	f.calls = nil
	click(t, tt, "菜单")
	tt.Advance(time.Second)
	click(t, tt, "保存棋谱")
	tt.Advance(time.Second)
	wantText(t, tt, "红方先行 · 保存至第 2 步")
	click(t, tt, "保存到我的棋谱")
	wantCalls(t, f, fmt.Sprintf("study save 模拟棋局 · 2 步 false %d", local.StudyStay))
}

// In both skins, three languages and each layout the board keeps its place
// through every state, the keys are in the window, and nothing lies over the
// board but 沙盘's corner.
func TestStudyLayout(t *testing.T) {
	words := map[string][]string{
		"zh-Hans": {"开始模拟", "结束模拟", "沙盘", "退出沙盘", "菜单", "着法", "末步"},
		"zh-Hant": {"開始模擬", "結束模擬", "沙盤", "退出沙盤", "選單", "著法", "末步"},
		"en":      {"Start", "Finish", "Sandbox", "Leave the sandbox", "Menu", "Moves", "End"},
	}
	for _, id := range []string{"pavilion", "chunxiao"} {
		for i, size := range [][2]float32{{360, 640}, {360, 700}, {430, 932}, {640, 820}, {1088, 680}, {1280, 800}} {
			w, h := size[0], size[1]
			for _, lang := range []string{"zh-Hans", "zh-Hant", "en"} {
				if lang != "zh-Hans" && i%2 == 0 {
					continue
				}
				at := fmt.Sprintf("study-%s-%vx%v-%s", id, w, h, lang)
				g := startEditor(t)
				g.Resize(w, h)
				g.a.Skin.Set(skin.Of(id))
				g.SetLocale(lang)
				g.core.StudyStandard()
				g.sync()
				g.Advance(3 * time.Second)
				l := words[lang]
				var board ui.Rect
				check := func(state string, labels ...string) {
					t.Helper()
					b := component.BoardGrid(skin.Of(id), g.mustFind(t, map[string]string{"zh-Hans": "棋盘", "zh-Hant": "棋盤", "en": "Board"}[lang]))
					if board == (ui.Rect{}) {
						board = b
					}
					if b != board {
						t.Errorf("%s %s: the board is at %v, was at %v", at, state, b, board)
					}
					for _, label := range labels {
						r, ok := g.Find(label)
						in := float32(0) // as in TestSurfaceLayouts
						if label == l[2] {
							in = r.H * 7 / 44
						}
						if !ok || r.W == 0 || r.X < 0 || r.Y < 0 || r.X+r.W > w || r.Y+r.H-in > h {
							t.Errorf("%s %s: %s at %v", at, state, label, r)
						}
						if r.X < b.X+b.W && b.X < r.X+r.W && r.Y < b.Y+b.H && b.Y < r.Y+r.H {
							t.Errorf("%s %s: %s at %v covers the board at %v", at, state, label, r, b)
						}
					}
				}
				check("edit", l[0], l[4])
				g.core.StudyStart()
				for _, s := range []string{"h2e2", "h9g7", "h0g2", "b9c7", "b0c2", "a9b9"} {
					m := parseMove(t, s)
					g.core.StudyTap(m.From)
					g.core.StudyTap(m.To)
				}
				g.sync()
				g.Advance(3 * time.Second)
				check("play", l[2], l[4])
				if w < 800 {
					click(t, g.Tester, l[5])
					g.sync()
					click(t, g.Tester, l[5])
					g.sync()
				}
				click(t, g.Tester, l[2])
				g.sync()
				check("trial", l[3])
				g.core.CloseSandbox()
				g.sync()
				click(t, g.Tester, l[4])
				g.sync()
				g.Key(0, ui.KeyEscape)
				g.sync()
				click(t, g.Tester, l[1])
				g.sync()
				click(t, g.Tester, map[string]string{"zh-Hans": "保存并结束", "zh-Hant": "儲存並結束", "en": "Save and finish"}[lang])
				g.sync()
				g.Key(0, ui.KeyEscape)
				g.sync()
				g.Key(0, ui.KeyEscape)
				g.sync()
				g.core.StudyJump(2)
				g.core.StudyTap(sq(1, 0))
				g.core.StudyTap(sq(0, 2))
				g.sync()
				g.core.StudyBranch(false)
				g.core.StudyEnd()
				g.sync()
				g.core.StudyClear()
				g.core.StudyPlace(redRook, sq(0, 0))
				g.sync()
				from := ui.Point{X: board.X + board.W/8, Y: board.Y + board.H/9*8} // no piece there
				g.ClickAt(ui.Point{X: board.X, Y: board.Y + board.H})
				g.sync()
				check("picked")
				g.ClickAt(ui.Point{X: board.X, Y: board.Y + board.H})
				g.sync()
				g.Press(ui.Point{X: board.X, Y: board.Y + board.H}, 0)
				g.MoveTo(from)
				g.Frame()
				check("dragged")
				g.Release(from)
				g.sync()
				if g.editor().Squares[sq(1, 1)] != redRook {
					t.Errorf("%s: the drag did not land", at)
				}
				if u := g.DisposedMemos(); len(u) > 0 {
					t.Errorf("%s: disposed memos %v", at, u)
				}
			}
		}
	}
}

// The window crossing from one layout to another keeps the study, the sandbox
// and what is asked; a list open over the upright page closes.
func TestStudyBandChange(t *testing.T) {
	g := startMate(t)
	g.play("b8b7", "d9e9")
	click(t, g.Tester, "着法")
	g.sync()
	resize := func(w, h float32) {
		t.Helper()
		before := g.study()
		g.Resize(w, h)
		g.sync()
		if now := g.study(); now.Ply != before.Ply || now.Total != before.Total || now.Playing != before.Playing {
			t.Fatalf("%vx%v: the study went from %+v to %+v", w, h, before, now)
		}
		wantClean(t, g.Tester)
	}
	resize(1280, 800)
	wantText(t, g.Tester, "着法记录") // the right panel
	resize(640, 820)
	if g.HasText("着法记录") {
		t.Fatal("the list stays open")
	}
	click(t, g.Tester, "沙盘")
	g.sync()
	resize(1280, 800)
	wantText(t, g.Tester, "试走记录")
	click(t, g.Tester, "退出沙盘")
	g.sync()
	click(t, g.Tester, "结束模拟")
	g.sync()
	resize(360, 700)
	wantText(t, g.Tester, "结束模拟？")
	click(t, g.Tester, "直接结束")
	g.sync()
	resize(1280, 800)
	g.Drag(g.center("黑方卒，还可放 5 枚"), g.at(sq(0, 6)))
	g.sync()
	if g.editor().Squares[sq(0, 6)].Kind != rules.Pawn {
		t.Fatal("no drag from the box of the wide window")
	}
}

func (g *computerGame) mustFind(t *testing.T, label string) ui.Rect {
	t.Helper()
	r, ok := g.Find(label)
	if !ok {
		t.Fatalf("no %q; the window shows %q", label, g.Texts())
	}
	return r
}

// What the core says of a study left reaches the window a moment later. By
// then the user may have logged out, or in as another: it is shown only to
// the account that left the study.
func TestStudyLeftIsShownToItsAccount(t *testing.T) {
	g := startEditor(t)
	l := listener{g.a}
	const me, kept, failed = "u_1", "进度已保留，下次可继续", "保存失败，请检查存储空间"
	g.a.accountNow.Store(me) // as Snapshot does, on the core's goroutine
	shown := func(n core.StudyKept, text string) bool {
		t.Helper()
		g.Advance(5 * time.Second) // the toast before is gone
		l.Notify(n)                // on its way to the window
		g.Frame()
		return g.HasText(text)
	}
	if !shown(core.StudyKept{Account: me}, kept) {
		t.Fatal("kept is not shown to the account that left")
	}
	if !shown(core.StudyKept{Account: me, Failed: true}, failed) {
		t.Fatal("a failure is not shown to the account that left")
	}
	// The note is made, the account changes, and only then the window runs.
	for _, now := range []string{"", "u_2"} {
		g.Advance(5 * time.Second)
		g.a.accountNow.Store(me)
		l.Notify(core.StudyKept{Account: me})
		l.Notify(core.StudyKept{Account: me, Failed: true})
		g.a.accountNow.Store(now)
		g.Frame()
		if g.HasText(kept) || g.HasText(failed) {
			t.Fatalf("with the account now %q: the toast of %q is shown", now, me)
		}
	}
	// The real thing: the core publishes its account, here none.
	g.a.accountNow.Store(me)
	g.core.Logout()
	g.core.Sync()
	l.Snapshot(account.Snapshot{})
	if now, _ := g.a.accountNow.Load().(string); now != "" {
		t.Fatalf("logged out, the window still takes notes for %q", now)
	}
	l.Snapshot(account.Snapshot{State: account.SignedIn, Me: &protocol.Me{ID: "u_2"}})
	if now, _ := g.a.accountNow.Load().(string); now != "u_2" {
		t.Fatalf("logged in as u_2, the window takes notes for %q", now)
	}
}
