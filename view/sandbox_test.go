package view

import (
	"slices"
	"testing"
	"time"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/core/local"
	"github.com/nova-digital-tech/xiaoju-clients/core/online"
)

// 沙盘 under the board of an online xiangqi game opens the sandbox; the game
// under it goes on, and after closing the page shows the server's latest
// position and clocks. When the game ends meanwhile the sandbox closes and
// the result shows.
func TestOnlineGameSandbox(t *testing.T) {
	g := onlineGame()
	f, _, tt := openOnline(t, g)
	click(t, tt, "沙盘")
	wantCall(t, f, "online sandbox")
	f.l.Snapshot(local.SandboxSnapshot{Active: true, Board: startBoard()})
	tt.Frame()
	tt.Advance(time.Second)
	for _, want := range []string{"撤回", "重置"} {
		wantText(t, tt, want)
	}
	if !hasLabel(tt, "关闭") {
		t.Fatalf("no close button: %q", tt.Texts())
	}

	// The server's move and clocks arrive under the sandbox.
	g.Clock.Ms = [2]int64{rules.Red: 590000, rules.Black: 600000}
	g.Board.Turn = rules.Black
	publishOnline(f, tt, g)
	f.calls = nil
	click(t, tt, "关闭")
	tt.Advance(time.Second)
	wantCalls(t, f, "close sandbox")
	f.l.Snapshot(local.SandboxSnapshot{})
	tt.Frame()
	tt.Advance(time.Second)
	if tt.HasText("重置") {
		t.Fatal("the sandbox is still shown")
	}
	wantText(t, tt, "9:50")
	if !hasLabel(tt, "松风 轮到走棋") {
		t.Errorf("the latest turn is not shown: %q", tt.Texts())
	}

	// Open again; the game ends meanwhile.
	click(t, tt, "沙盘")
	f.l.Snapshot(local.SandboxSnapshot{Active: true, Board: startBoard()})
	tt.Frame()
	tt.Advance(time.Second)
	f.calls = nil
	g.Over, g.Final = true, true
	g.Result = online.Result{Winner: rules.Black, Reason: "checkmate"}
	publishOnline(f, tt, g)
	if !slices.Contains(f.calls, "close sandbox") {
		t.Fatalf("the end did not close the sandbox: %q", f.calls)
	}
	wantText(t, tt, "黑方胜 · 绝杀")
	if tt.HasText("重置") {
		t.Fatal("the sandbox is still shown over the result")
	}
}

// A jieqi game has no sandbox.
func TestJieqiGameNoSandbox(t *testing.T) {
	g := onlineGame()
	g.Game = online.GameJieqi
	_, _, tt := openOnline(t, g)
	if hasLabel(tt, "沙盘") {
		t.Fatalf("沙盘 in a jieqi game: %q", tt.Texts())
	}
}

// In a game against the computer, on the real core, the sandbox starts on the
// game's position and its moves change nothing in the game; closing it
// discards them.
func TestComputerGameSandbox(t *testing.T) {
	g := startComputerGame(t, "入门")
	g.move(parseMove(t, "h2e2"), false)
	before := g.snap()
	click(t, g.Tester, "沙盘")
	g.sync()
	sb := g.a.Sandbox.Peek()
	if !sb.Active || sb.Board.Squares != before.Board.Squares || sb.Board.Turn != rules.Red {
		t.Fatalf("sandbox %+v, want the game's position", sb.Board)
	}
	for _, text := range []string{"b0c2", "b9c7"} {
		m := parseMove(t, text)
		g.core.SandboxTap(m.From)
		g.core.SandboxTap(m.To)
	}
	g.sync()
	if !g.a.Sandbox.Peek().CanUndo {
		t.Fatal("trial moves not played")
	}
	click(t, g.Tester, "撤回")
	g.sync()
	click(t, g.Tester, "重置")
	g.sync()
	if sb := g.a.Sandbox.Peek(); sb.CanUndo || sb.Board.Squares != before.Board.Squares {
		t.Fatal("重置 did not go back to the position opened on")
	}
	if now := g.snap(); now.Plies != before.Plies || now.Board.Squares != before.Board.Squares {
		t.Fatal("the sandbox changed the game")
	}
	click(t, g.Tester, "关闭")
	g.sync()
	if g.a.Sandbox.Peek().Active {
		t.Fatal("the sandbox is still open")
	}
	if u := g.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

// A simulated game opens the sandbox on its position too.
func TestSimulationSandbox(t *testing.T) {
	g := startEditor(t)
	g.Drag(g.at(sq(4, 9)), g.at(sq(3, 9)))
	g.sync()
	g.Drag(g.center("红方車，还可放 2 枚"), g.at(sq(0, 0)))
	g.sync()
	click(t, g.Tester, "开始")
	g.sync()
	click(t, g.Tester, "沙盘")
	g.sync()
	if sb := g.a.Sandbox.Peek(); !sb.Active || sb.Board.Squares != g.snap().Board.Squares {
		t.Fatalf("sandbox %+v, want the simulated game's position", sb.Board)
	}
}

// A piece picked up before the first trial move can be dropped with 重置,
// which shows the position opened on with nothing selected.
func TestSandboxResetDropsSelection(t *testing.T) {
	g := startComputerGame(t, "入门")
	before := g.snap().Board
	click(t, g.Tester, "沙盘")
	g.sync()
	horse := sq(1, 0)
	g.ClickAt(g.at(horse)) // the board on top is the sandbox's
	g.sync()
	if sb := g.a.Sandbox.Peek().Board; sb.Selected != horse || len(sb.Targets) == 0 {
		t.Fatalf("not selected: %v %v", sb.Selected, sb.Targets)
	}
	if g.snap().Board.Selected == horse {
		t.Fatal("the tap reached the game's board")
	}
	click(t, g.Tester, "重置")
	g.sync()
	sb := g.a.Sandbox.Peek()
	if sb.Board.Selected != board.NoSquare || len(sb.Board.Targets) != 0 || sb.CanUndo {
		t.Fatalf("after 重置: selected %v, targets %v", sb.Board.Selected, sb.Board.Targets)
	}
	if sb.Board.Squares != before.Squares || sb.Board.Turn != rules.Red {
		t.Fatal("after 重置 the board is not the position opened on")
	}
}
