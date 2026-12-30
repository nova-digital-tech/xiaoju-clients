package view

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/platform/mock"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-core/rules"
)

// crossing is where sq of a xiangqi board is on the page, as the skin draws it.
func (g *computerGame) crossing(sq rules.Square) ui.Point {
	b := component.BoardGrid(g.a.Skin.Peek(), g.mustFind(g.t, "棋盘"))
	return ui.Point{X: b.X + b.W/8*float32(sq.File()), Y: b.Y + b.H/9*float32(9-sq.Rank())}
}

// In every window the six states of the pages round one board have it at the
// same place, their keys in the window, clear of the board and of each other,
// and large enough to press; the board takes a press at its corners.
func TestSurfaceLayouts(t *testing.T) {
	sizes := [][2]float32{{320, 548}, {360, 640}, {390, 760}, {412, 800}, {430, 840}, {599, 900}, {600, 900}, {640, 900},
		{1087, 680}, {1088, 679}, {1088, 680}, {1280, 800}, {1920, 1080}, {2560, 1080}}
	for _, id := range []string{"pavilion", "chunxiao"} {
		for _, size := range sizes {
			w, h := size[0], size[1]
			var board ui.Rect
			check := func(g *computerGame, state string, keys ...string) {
				t.Helper()
				at := fmt.Sprintf("%s %vx%v %s", id, w, h, state)
				b := component.BoardGrid(skin.Of(id), g.mustFind(t, "棋盘"))
				if board == (ui.Rect{}) {
					board = b
				}
				if b != board {
					t.Errorf("%s: the board at %v, was at %v", at, b, board)
				}
				keys = append(keys, "返回")
				if state == "trial" || state == "replay trial" {
					keys = append(keys[:len(keys)-1], "退出沙盘")
				}
				var were []ui.Rect
				apart := func(a, b ui.Rect) bool {
					const e = 0.01
					return a.X+a.W <= b.X+e || b.X+b.W <= a.X+e || a.Y+a.H <= b.Y+e || b.Y+b.H <= a.Y+e
				}
				for _, k := range keys {
					r, ok := g.Find(k)
					// Of the sandbox's key only the middle is drawn: the rest of what
					// takes a press may pass the window's edge under a board grown up to it.
					in := float32(0)
					if k == "沙盘" {
						in = r.H * 7 / 44
					}
					if !ok || r.X < 0 || r.Y < 0 || r.X+r.W > w || r.Y+r.H-in > h || r.W < 43.99 || r.H < 43.99 {
						t.Errorf("%s: %s at %v, %v", at, k, r, ok)
					}
					if !apart(r, b) {
						t.Errorf("%s: %s at %v is on the board at %v", at, k, r, b)
					}
					for j, o := range were {
						if !apart(r, o) {
							t.Errorf("%s: %s at %v is on %s at %v", at, k, r, keys[j], o)
						}
					}
					were = append(were, r)
				}
			}
			g := startEditor(t)
			g.a.Skin.Set(skin.Of(id))
			g.Resize(w, h)
			g.sync()
			g.Advance(time.Second)
			check(g, "edit", "红方先行", "黑方先行", "菜单", "撤销", "标准开局", "开始模拟")
			for i, at := range []rules.Square{sq(0, 0), sq(8, 0), sq(0, 9), sq(8, 9)} {
				if i%2 == 0 { // it stays picked for the second
					g.ClickAt(g.center([]string{"红方車，还可放 2 枚", "黑方車，还可放 2 枚"}[i/2]))
					g.sync()
				}
				g.ClickAt(g.crossing(at))
				g.sync()
				if g.editor().Squares[at].Kind != rules.Rook {
					t.Errorf("%s %vx%v: nothing placed at the corner %v", id, w, h, at)
				}
			}
			g.core.StudyStandard()
			g.core.StudyStart()
			g.sync()
			g.Advance(time.Second)
			check(g, "play", "菜单", "起始", "下一步", "末步", "结束模拟", "沙盘")
			click(t, g.Tester, "沙盘")
			g.sync()
			g.Advance(time.Second)
			check(g, "trial", "起始", "上一步", "下一步", "末步", "撤回", "重置")

			g = replayPage(t, w, h, rules.StartFEN, "h2e2", "h9g7")
			g.a.Skin.Set(skin.Of(id))
			g.pass(time.Second)
			check(g, "replay", "起始", "上一步", "下一步", "末步", "自动播放", "录入棋谱", "从这里下", "播放进度", "选择步数 · 0 / 2 步", "播放速度 · 1×")
			g.press("从这里下")
			g.pass(time.Second)
			check(g, "replay trial", "起始", "上一步", "下一步", "末步", "撤回", "重置")

			g = bookPage(t, w, h, id, "车兵残局")
			check(g, "position", "棋谱管理", "从这里下")
		}
	}
}

// The trial goes back and forth through its moves, by its keys, the arrows and
// the list; Escape then closes what lies over the page, leaves the full screen,
// and only then the trial, whose source is as it was.
func TestTrialStepsAndEscape(t *testing.T) {
	g := startEditor(t)
	g.core.StudyStandard()
	g.core.StudyStart()
	win := &mock.Window{WorkW: 1920, WorkH: 1080, W: 1280, H: 800}
	g.a.SetWindow(win, mock.NewStorage())
	g.Resize(1280, 800)
	g.sync()
	click(t, g.Tester, "沙盘")
	g.sync()
	g.play("h2e2", "h9g7", "h0g2")
	at := func(ply, total int) {
		t.Helper()
		if s := g.a.Sandbox.Peek(); !s.Active || s.Ply != ply || s.Total != total {
			t.Fatalf("move %d of %d, %v; want %d of %d", s.Ply, s.Total, s.Active, ply, total)
		}
	}
	at(3, 3)
	g.Key(0, ui.KeyLeft)
	g.sync()
	at(2, 3)
	click(t, g.Tester, "第 1 步 · 红方 · 炮二平五")
	g.sync()
	at(1, 3)
	click(t, g.Tester, "末步")
	g.sync()
	at(3, 3)
	click(t, g.Tester, "起始")
	g.sync()
	g.Key(0, ui.KeyRight)
	g.sync()
	at(1, 3)
	g.play("b9c7") // in place of the two after it
	at(2, 2)

	win.Full = true
	g.Key(0, ui.KeyEscape)
	g.sync()
	if win.Full {
		t.Fatal("Escape stays in full screen")
	}
	at(2, 2)
	g.Resize(640, 900)
	g.sync()
	at(2, 2)
	click(t, g.Tester, "着法")
	g.sync()
	g.Key(0, ui.KeyEscape)
	g.sync()
	if g.HasText("试走记录") {
		t.Fatal("Escape leaves the list open")
	}
	at(2, 2)
	g.Key(0, ui.KeyEscape)
	g.sync()
	if g.a.Sandbox.Peek().Active || g.study().Total != 0 || !g.study().Playing {
		t.Fatalf("after the trial: %+v", g.study())
	}
}
