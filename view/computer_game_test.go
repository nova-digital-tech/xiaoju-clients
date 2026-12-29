package view

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/core/local"
	"github.com/nova-digital-tech/xiaoju-clients/core/settings"
	"github.com/nova-digital-tech/xiaoju-clients/engine"
	"github.com/nova-digital-tech/xiaoju-clients/platform/mock"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// computerGame is the app on the real core, with the game opened from the
// home page at a level.
type computerGame struct {
	*ui.Tester
	t    *testing.T
	a    *App
	core *core.Core
	clk  *mock.Clock // the core's
}

func startComputerGame(t *testing.T, level string) *computerGame {
	t.Helper()
	return startComputerGameWith(t, func(g *computerGame) { click(t, g.Tester, level) })
}

// startComputerGameWith opens the settings, lets choose make its choices,
// and starts the game.
func startComputerGameWith(t *testing.T, choose func(*computerGame)) *computerGame {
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
	click(t, g.Tester, "象棋")
	click(t, g.Tester, "人机对战")
	choose(g)
	click(t, g.Tester, "开始对局")
	g.sync()
	wantPath(t, a, "/game/computer")
	return g
}

// sync shows what the core has done so far, a second of its clock on: the
// computer does not answer at once.
//
// The engine searches on a goroutine of its own and the page and the core answer
// each other by posting, so each step waits for the one before it: on a machine
// with few processors nothing else makes them end in time.
func (g *computerGame) sync() {
	g.core.SyncSearch() // the search has ended, its move waits on the clock
	g.clk.Advance(time.Second)
	g.core.SyncSearch()
	g.Frame()
	g.Advance(time.Second)
	// What the page asked of the core in that frame, as closing the game it left.
	g.core.SyncSearch()
	g.Frame()
}

func (g *computerGame) snap() local.Snapshot { return g.a.Local.Peek() }

// at is where a square is in the window.
func (g *computerGame) at(sq rules.Square) ui.Point {
	g.t.Helper()
	box, ok := g.Find("棋盘")
	if !ok {
		g.t.Fatalf("no board; the window shows %q", g.Texts())
	}
	// As wide as the room, with the first line at the board's side.
	const sides = 2 * theme.BoardSides
	const width = 8*theme.BoardPitch + sides
	const height = 9*theme.BoardPitch + theme.BoardTop + theme.BoardBottom + theme.BoardThickness + theme.BoardShadowDrop
	k := min(box.W/width, box.H/height)
	col, row := board.ToView(sq, false)
	return ui.Point{
		X: box.X + (box.W-width*k)/2 + (theme.BoardSides+float32(col)*theme.BoardPitch)*k,
		Y: box.Y + (box.H-height*k)/2 + (theme.BoardTop+float32(row)*theme.BoardPitch)*k,
	}
}

// move plays m, by a drag or by two taps, and waits for the computer's reply.
func (g *computerGame) move(m rules.Move, drag bool) {
	g.t.Helper()
	if drag {
		g.Drag(g.at(m.From), g.at(m.To))
	} else {
		g.ClickAt(g.at(m.From))
		g.sync()
		g.ClickAt(g.at(m.To))
	}
	g.sync()
	for deadline := time.Now().Add(time.Minute); g.snap().Thinking; g.sync() {
		if time.Now().After(deadline) {
			g.t.Fatal("the computer does not move")
		}
		time.Sleep(time.Millisecond)
	}
}

// A whole game at each level comes to its end by taps and drags, and the page
// says how it ended.
func TestComputerGameToTheEnd(t *testing.T) {
	for level, user := range map[string]int{"入门": 2, "初级": 1, "中级": 1, "高级": 1} {
		t.Run(level, func(t *testing.T) {
			g := startComputerGame(t, level)
			var moves []rules.Move
			for !g.snap().Board.Status.Over {
				m, err := engine.Search(context.Background(), engine.Request{Start: rules.StartFEN, Moves: moves, Depth: user, Seed: uint64(len(moves))})
				if err != nil {
					t.Fatal(err)
				}
				g.move(m, len(moves)%4 == 0)
				b := g.snap().Board
				moves = append(moves, m)
				if b.LastMove != m {
					moves = append(moves, b.LastMove)
				} else if !b.Status.Over {
					t.Fatalf("after %v: last move %v, over %v", m, b.LastMove, b.Status.Over)
				}
			}
			st := g.snap().Board.Status
			t.Logf("%d plies, %+v", len(moves), st)
			g.Advance(3 * time.Second) // after a checkmate the result waits for the seal
			end := map[bool]string{true: "红方胜 · ", false: "黑方胜 · "}[st.Winner == rules.Red]
			if st.Drawn {
				end = "和棋 · "
			}
			if !slices.ContainsFunc(g.Texts(), func(s string) bool { return strings.HasPrefix(s, end) }) {
				t.Errorf("%+v: no result; the window shows %q", st, g.Texts())
			}
			// The result shows over the board, with the seal of the user's side.
			seal := map[bool]string{true: "胜", false: "负"}[st.Winner == rules.Red]
			if st.Drawn {
				seal = "和"
			}
			wantText(t, g.Tester, seal)
			// Nothing is at stake any more: the page closes without asking.
			click(t, g.Tester, "退出")
			wantPath(t, g.a, "/xiangqi")
		})
	}
}

func parseMove(t *testing.T, s string) rules.Move {
	t.Helper()
	m, err := rules.ParseMove(s)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// wantTurn checks whose plate is lit.
func (g *computerGame) wantTurn(player string) {
	g.t.Helper()
	if _, ok := g.Find(player + " 轮到走棋"); !ok {
		g.t.Errorf("it is not the turn of %q", player)
	}
}

func TestComputerGameUndoRestartResign(t *testing.T) {
	g := startComputerGame(t, "初级")
	wantText(t, g.Tester, "黑方 · 初级")
	g.wantTurn("")
	first := g.snap().Board.Squares
	// Undo takes back the user's move and the reply, again and again.
	g.move(parseMove(t, "h2e2"), false)
	second := g.snap().Board
	g.move(parseMove(t, "h0g2"), true)
	g.menu("悔棋")
	g.sync()
	if b := g.snap().Board; b.Squares != second.Squares || b.LastMove != second.LastMove || !b.CanMove {
		t.Fatalf("after one undo: last move %v, want %v", b.LastMove, second.LastMove)
	}
	g.menu("悔棋")
	g.sync()
	if b := g.snap().Board; b.Squares != first || b.HasLast || g.snap().CanUndo {
		t.Fatal("two undos do not lead back to the start")
	}

	// A restart asks first.
	g.move(parseMove(t, "b2e2"), false)
	g.menu("重新开始")
	click(t, g.Tester, "取消")
	g.sync()
	if !g.snap().Board.HasLast {
		t.Fatal("restarted without a yes")
	}
	g.menu("重新开始")
	g.confirm()
	if g.snap().Board.Squares != first || g.snap().Level != local.LevelBeginner {
		t.Fatal("not restarted at the same level")
	}

	// So does resigning, and then the game can be played again.
	g.menu("认输")
	g.confirm()
	wantText(t, g.Tester, "黑方胜 · 认输")
	wantText(t, g.Tester, "负")
	click(t, g.Tester, "再来一局")
	g.sync()
	if g.snap().Board.Status.Over || g.snap().Board.Squares != first {
		t.Fatal("no new game")
	}
	for _, u := range g.Untracked() {
		t.Errorf("read without tracking: %v", u)
	}
	for _, m := range g.DisposedMemos() {
		t.Errorf("memo used after its page: %v", m)
	}
}

// The window's close button quits the app: at once but while a game is under
// way, where it asks first, instead of whatever the page was asking. Neither
// answer goes back, resigns or leaves the game.
func TestComputerGameWindowClose(t *testing.T) {
	quits := catchQuit(t)
	g := startComputerGame(t, "入门")
	g.move(parseMove(t, "h2e2"), false)
	before := g.snap().Board
	for _, size := range [][2]float32{{360, 740}, {640, 820}, {1280, 800}} {
		g.Resize(size[0], size[1])
		g.sync()
		if g.a.MayClose() {
			t.Fatalf("%v: the window closes on a game under way", size)
		}
		g.sync()
		wantText(t, g.Tester, "确定退出应用？")
		wantText(t, g.Tester, "退出应用后，当前人机对局将中断。")
		g.Key(0, ui.KeyEnter) // 继续对局 has the focus
		g.sync()
		if b := g.snap().Board; b.Squares != before.Squares || b.Status.Over || g.HasText("确定退出应用？") || *quits > 0 {
			t.Fatalf("%v: after 继续对局: over %v, quits %d; the window shows %q", size, b.Status.Over, *quits, g.Texts())
		}
	}
	g.Resize(360, 740)
	g.sync()
	g.menu("重新开始")
	if g.a.MayClose() {
		t.Fatal("the window closes the next time")
	}
	g.sync()
	if g.HasText("重新开始？") {
		t.Error("two questions at once")
	}
	click(t, g.Tester, "退出应用")
	g.sync()
	if *quits != 1 || !g.a.MayClose() {
		t.Fatalf("the app does not quit: %d", *quits)
	}
	wantPath(t, g.a, "/game/computer")
	if s := g.snap(); !s.Active || s.Board.Status.Over {
		t.Error("quitting the app ended the game")
	}
}

// catchQuit counts the times the app is told to quit, in place of doing so.
func catchQuit(t *testing.T) *int {
	n, real := 0, quit
	quit = func() { n++ }
	t.Cleanup(func() { quit = real })
	return &n
}

// With the game over nothing is at stake: the window closes at once.
func TestComputerGameWindowCloseOver(t *testing.T) {
	g := startComputerGame(t, "入门")
	g.menu("认输")
	g.confirm()
	wantText(t, g.Tester, "黑方胜 · 认输")
	if !g.a.MayClose() {
		t.Error("the window asks on a finished game")
	}
	wantPath(t, g.a, "/game/computer")
	g.sync()
	click(t, g.Tester, "退出")
	g.sync()
	wantPath(t, g.a, "/xiangqi")
	if !g.a.MayClose() {
		t.Error("the window asks on the xiangqi page")
	}
}

// menu opens the game menu and chooses label in it.
func (g *computerGame) menu(label string) {
	g.t.Helper()
	click(g.t, g.Tester, "棋局菜单")
	click(g.t, g.Tester, label)
}

// confirm presses the right button of the dialog open, whose label the page
// below may share: it is level with the left one.
func (g *computerGame) confirm() {
	g.t.Helper()
	r, ok := g.Find("取消")
	if !ok {
		r, ok = g.Find("继续对局")
	}
	if !ok {
		g.t.Fatalf("no question; the window shows %q", g.Texts())
	}
	g.ClickAt(ui.Point{X: 360 - 60, Y: r.Y + r.H/2})
	g.sync()
}

// Every way back asks first while the game goes on. Yes loses it and goes back
// at once, without the result.
func TestComputerGameLeave(t *testing.T) {
	for name, back := range map[string]func(*computerGame){
		"menu":             func(g *computerGame) { g.menu("退出") },
		"system back":      func(g *computerGame) { g.Key(0, ui.KeyBack) },
		"command bracket":  func(g *computerGame) { g.Key(ui.Cmd, ui.KeyBracketLeft) },
		"alt and an arrow": func(g *computerGame) { g.Key(ui.Alt, ui.KeyLeft) },
		"wide, pavilion":   func(g *computerGame) { wideLeave(g, settings.SkinPavilion) },
		"wide, spring":     func(g *computerGame) { wideLeave(g, settings.SkinChunxiao) },
	} {
		t.Run(name, func(t *testing.T) {
			g := startComputerGame(t, "入门")
			g.move(parseMove(t, "h2e2"), false)
			back(g)
			g.sync()
			wantPath(t, g.a, "/game/computer")
			wantText(t, g.Tester, "确定退出棋局？")
			g.Key(0, ui.KeyEscape) // also Android's Back
			g.sync()
			wantPath(t, g.a, "/game/computer")
			if g.HasText("确定退出棋局？") || g.snap().Board.Status.Over {
				t.Fatal("the question did not end with the game going on")
			}
			back(g)
			g.sync()
			yes, ok := g.Find("确认退出")
			if !ok {
				t.Fatalf("no question; the window shows %q", g.Texts())
			}
			at := ui.Point{X: yes.X + yes.W/2, Y: yes.Y + yes.H/2}
			g.ClickAt(at) // twice, before the core answers
			g.ClickAt(at)
			g.sync()
			wantPath(t, g.a, "/xiangqi")
			if g.snap().Active || g.HasText("再来一局") {
				t.Errorf("the game is still there: %q", g.Texts())
			}
		})
	}
}

// wideLeave presses 退出棋局 at the top of a wide window's left column.
func wideLeave(g *computerGame, id string) {
	g.t.Helper()
	g.a.Skin.Set(skin.Of(id))
	g.Resize(1280, 800)
	g.sync()
	click(g.t, g.Tester, "退出棋局")
}

// From the second game on the window asks too: the page of the game before is destroyed
// only after the new one has registered its question.
func TestSecondGameWindowClose(t *testing.T) {
	g := startComputerGame(t, "入门")
	g.menu("认输")
	g.confirm()
	click(t, g.Tester, "退出")
	g.sync()
	wantPath(t, g.a, "/xiangqi")
	click(t, g.Tester, "人机对战")
	click(t, g.Tester, "开始对局")
	g.sync()
	wantPath(t, g.a, "/game/computer")
	g.move(parseMove(t, "h2e2"), false)
	if g.a.MayClose() {
		t.Error("the window closes on the second game under way")
	}
}
