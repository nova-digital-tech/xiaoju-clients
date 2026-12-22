package view

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/core/online"
	"github.com/nova-digital-tech/xiaoju-clients/core/record"
	"github.com/nova-digital-tech/xiaoju-clients/core/settings"
	"github.com/nova-digital-tech/xiaoju-clients/platform/mock"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// boardSize is how wide the board is drawn now, and the middle of its element.
func boardSize(t *testing.T, tt *ui.Tester, look *skin.Skin) (w float32, mid ui.Point) {
	t.Helper()
	r, ok := tt.Find("棋盘")
	if !ok {
		t.Fatalf("no board; the window shows %q", tt.Texts())
	}
	return component.BoardGrid(look, r).W, ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
}

// finish ends g for its players with a rated result, without letting time pass.
func finish(f *fakeCore, tt *ui.Tester, g *online.Snapshot) {
	g.Over, g.Final = true, true
	g.Result = online.Result{Winner: g.You, Reason: "resign", Rated: true, Rating: online.Rating{Placed: true, PlacedBefore: true, ScoreBefore: 456, ScoreAfter: 472, LevelBefore: 8, LevelAfter: 8}}
	f.l.Snapshot(*g)
	tt.Frame()
}

// In each layout and skin the board draws in to its part of its size, the
// result and its keys have their place clear of it and in the window, and the
// game's own keys are gone; enlarged, the board has its size again.
func TestResultLayout(t *testing.T) {
	for _, id := range []string{settings.SkinPavilion, settings.SkinChunxiao} {
		for _, c := range []struct {
			w, h, part float32
			wide       bool
		}{{360, 700, theme.ResultBoard, false}, {360, 640, 0, false}, {640, 820, theme.ResultBoard, false}, {1280, 800, theme.ResultBoardWide, true}, {1280, 720, theme.ResultBoardWide, true}} {
			t.Run(fmt.Sprintf("%s %v×%v", id, c.w, c.h), func(t *testing.T) {
				g := onlineGame()
				g.Mode = "rated"
				f, a, tt := openOnline(t, g)
				a.SetWindow(&mock.Window{WorkW: 1920, WorkH: 1080, W: int(c.w), H: int(c.h)}, mock.NewStorage())
				publishSettings(f, tt, settings.Snapshot{Skin: id, Coordinates: true})
				tt.Resize(c.w, c.h)
				tt.Frame()
				tt.Frame()
				before, _ := boardSize(t, tt, skin.Of(id))
				finish(f, tt, &g)
				tt.Advance(time.Second)
				now, _ := boardSize(t, tt, skin.Of(id))
				if got := now / before; c.part > 0 && math.Abs(float64(got-c.part)) > 0.015 {
					t.Errorf("the board is %v of its size, want %v", got, c.part)
				}
				area, _ := tt.Find("看棋盘")
				again, _ := tt.Find("再来一局")
				var row []ui.Rect
				for _, label := range []string{"录入棋谱", "复盘", "退出"} {
					r, ok := tt.Find(label)
					if !ok {
						t.Fatalf("no %s: %q", label, tt.Texts())
					}
					row = append(row, r)
					if r.Y < again.Y+again.H || r.Y+r.H > c.h || r.X < 0 || r.X+r.W > c.w || math.Abs(float64(r.W-row[0].W)) > 1 {
						t.Errorf("%s at %v, below %v", label, r, again)
					}
				}
				if c.wide {
					if again.X+again.W > area.X {
						t.Errorf("再来一局 %v reaches the board %v", again, area)
					}
				} else if again.Y < area.Y+area.H {
					t.Errorf("再来一局 %v over the board %v", again, area)
				}
				if area.X < 0 || area.Y < 0 || area.X+area.W > c.w || area.Y+area.H > c.h {
					t.Errorf("the board %v leaves the window", area)
				}
				for _, gone := range []string{"棋局菜单", "沙盘", "认输", "设置"} {
					if hasLabel(tt, gone) {
						t.Errorf("%s is still there", gone)
					}
				}
				if c.wide && !hasLabel(tt, "快捷语") && !tt.HasText("快捷语") {
					t.Errorf("no chat: %q", tt.Texts())
				}
				click(t, tt, "看棋盘")
				if now, _ := boardSize(t, tt, skin.Of(id)); c.part > 0 && math.Abs(float64(now/before-1)) > 0.015 {
					t.Errorf("enlarged, the board is %v of its size", now/before)
				}
				if !hasLabel(tt, "胜") {
					t.Error("the seal is gone from the enlarged board")
				}
			})
		}
	}
}

// The board draws in after its delay and is there after its time; until the
// keys begin to show a press on one does nothing. A game begun meanwhile ends
// it all; with less motion, or for a game found over, nothing moves.
func TestResultAnimation(t *testing.T) {
	g := onlineGame()
	f, _, tt := openOnline(t, g)
	pavilion := skin.Of(settings.SkinPavilion)
	full, _ := boardSize(t, tt, pavilion)
	playing := g
	finish(f, tt, &g)
	sealed := func() bool {
		at := sealAt(t, tt, pavilion, true)
		c, want := tt.Image().RGBAAt(int(at.X-theme.ResultSeals[0]*0.26), int(at.Y-theme.ResultSeals[0]*0.26)), theme.SealRed
		return c.R == want.R && c.G == want.G && c.B == want.B
	}
	tt.Advance(50 * time.Millisecond)
	if w, _ := boardSize(t, tt, pavilion); w != full {
		t.Errorf("the board draws in at once: %v of %v", w, full)
	}
	f.calls = nil
	_ = tt.Click("退出")
	if len(f.calls) > 0 {
		t.Fatalf("a key not yet seen was pressed: %q", f.calls)
	}
	tt.Advance(200 * time.Millisecond)
	if w, _ := boardSize(t, tt, pavilion); w >= full || w <= full*theme.ResultBoard+1 {
		t.Errorf("under way the board is %v of %v", w, full)
	}
	if sealed() {
		t.Error("the seal is there before its time")
	}
	leave, _ := tt.Find("退出")
	face := func() any { return tt.Image().RGBAAt(int(leave.X)+12, int(leave.Y+leave.H/2)) }
	early := face()
	f.l.Snapshot(playing)
	tt.Frame()
	tt.Frame()
	if w, _ := boardSize(t, tt, pavilion); w != full || hasLabel(tt, "胜") || hasLabel(tt, "再来一局") || !hasLabel(tt, "棋局菜单") {
		t.Errorf("a new game has a board of %v, %q", w, tt.Texts())
	}
	tt.Advance(time.Second)
	if hasLabel(tt, "再来一局") {
		t.Error("the old result comes up in the new game")
	}
	finish(f, tt, &g)
	tt.Advance(time.Second)
	if face() == early {
		t.Error("the keys show before their time")
	}
	if w, _ := boardSize(t, tt, pavilion); math.Abs(float64(w/full-theme.ResultBoard)) > 0.015 || !sealed() {
		t.Errorf("at the end: board %v of %v, seal %v", w, full, sealed())
	}

	// Found over.
	f, _, tt = openOnline(t, g)
	if w, _ := boardSize(t, tt, pavilion); math.Abs(float64(w/full-theme.ResultBoard)) > 0.015 || !sealed() {
		t.Errorf("found over: board %v, seal %v", w, sealed())
	}
	f.calls = nil
	_ = tt.Click("退出")
	if len(f.calls) == 0 {
		t.Error("the keys of a game found over wait")
	}

	// Less motion.
	f, _, tt = openOnline(t, playing)
	tt.SetReduceMotion(true)
	publishSettings(f, tt, settings.Snapshot{Skin: settings.SkinPavilion, Coordinates: true})
	finish(f, tt, &g)
	tt.Frame()
	if w, _ := boardSize(t, tt, pavilion); math.Abs(float64(w/full-theme.ResultBoard)) > 0.015 || !sealed() {
		t.Errorf("with less motion: board %v, seal %v", w, sealed())
	}
}

// The seal keeps off a piece on the board's lower right corner of the screen,
// whichever way the board is turned.
func TestResultSealKeepsOffTheCorner(t *testing.T) {
	const fen = "3k5/9/9/9/9/9/9/9/9/R3K4 w - - 0 1" // a1: lower left for Red, upper right for Black
	for _, id := range []string{settings.SkinPavilion, settings.SkinChunxiao} {
		for _, c := range []struct {
			fen   string
			black bool
			low   bool
		}{
			{fen, false, false}, {fen, true, false},
			{"3k5/9/9/9/9/9/9/9/9/4K3R w - - 0 1", false, true},
			{"r2k5/9/9/9/9/9/9/9/9/4K4 w - - 0 1", true, true},
		} {
			gm, err := rules.NewGame(c.fen, rules.Options{})
			if err != nil {
				t.Fatal(err)
			}
			g := userGame()
			g.Board = board.NewXiangqi(c.fen, gm, !c.black, c.black).Snapshot()
			outcome := 0
			if c.black { // the seal is the user's, not Red's
				g.Engine, outcome = [2]bool{rules.Red: true}, 1
			}
			g.Board.Status = rules.Status{Over: true, Winner: rules.Red, Reason: rules.ReasonTimeout}
			f, _, tt := openGame(t, g)
			publishSettings(f, tt, settings.Snapshot{Skin: id, Coordinates: true})
			tt.Advance(time.Second)
			if !hasLabel(tt, []string{"胜", "负"}[outcome]) {
				t.Errorf("%s black %v: %q", id, c.black, tt.Texts())
			}
			at, want := sealAt(t, tt, skin.Of(id), c.low), skin.Of(id).Seals[outcome]
			found := false
			for dx := -2; dx <= 2; dx++ {
				for dy := -2; dy <= 2; dy++ {
					p := tt.Image().RGBAAt(int(at.X-theme.ResultSeals[0]*0.26)+dx, int(at.Y-theme.ResultSeals[0]*0.26)+dy)
					found = found || p.R == want.R && p.G == want.G && p.B == want.B
				}
			}
			if !found {
				t.Errorf("%s %+v: no seal at %v", id, c, at)
			}
		}
	}
}

// A window dragged from one layout to another keeps the result as it is: a
// game kept stays kept, an enlarged board stays enlarged, nothing moves again
// and nothing is asked of the core.
func TestResultAcrossLayouts(t *testing.T) {
	g := onlineGame()
	f, _, tt := openOnline(t, g)
	finish(f, tt, &g)
	tt.Advance(time.Second)
	click(t, tt, "录入棋谱")
	click(t, tt, "保存")
	answer(f, tt, record.Snapshot{SavedID: "r1"})
	f.calls = nil
	for _, size := range [][2]float32{{640, 820}, {1280, 800}, {360, 700}, {1280, 720}} {
		tt.Resize(size[0], size[1])
		tt.Frame()
		wantText(t, tt, "已录入 ✓")
		w, _ := boardSize(t, tt, skin.Of(settings.SkinPavilion))
		tt.Advance(time.Second)
		if later, _ := boardSize(t, tt, skin.Of(settings.SkinPavilion)); later != w {
			t.Errorf("%v: the board moves again, %v to %v", size, w, later)
		}
	}
	click(t, tt, "看棋盘")
	tt.Resize(640, 820)
	tt.Frame()
	if !hasLabel(tt, "回到结算") || hasLabel(tt, "再来一局") {
		t.Errorf("the enlarged board does not last: %q", tt.Texts())
	}
	if slices.ContainsFunc(f.calls, func(c string) bool { return c != "records 0" }) {
		t.Errorf("calls %q", f.calls)
	}
}

// A simulated game ended by the user has no winner, so no seal; its board
// enlarges like the others', and Back goes from there to the result and from
// the result to the game.
func TestSimulationResult(t *testing.T) {
	g := startEditor(t)
	g.Drag(g.at(sq(4, 9)), g.at(sq(3, 9)))
	g.Drag(g.center("红方車，还可放 2 枚"), g.at(sq(0, 0)))
	click(t, g.Tester, "开始")
	g.sync()
	end := func() {
		t.Helper()
		click(t, g.Tester, "棋局菜单")
		click(t, g.Tester, "结束模拟")
		g.sync()
		wantText(t, g.Tester, "模拟结束")
	}
	end()
	for _, seal := range []string{"胜", "负", "和"} {
		if hasLabel(g.Tester, seal) {
			t.Errorf("a seal %s", seal)
		}
	}
	for _, label := range []string{"录入棋谱", "重新摆棋", "退出"} {
		wantText(t, g.Tester, label)
	}
	click(t, g.Tester, "看棋盘")
	g.sync()
	if g.HasText("模拟结束") || !hasLabel(g.Tester, "回到结算") || hasLabel(g.Tester, "复盘") {
		t.Fatalf("enlarged: %q", g.Texts())
	}
	g.Drag(g.at(sq(4, 0)), g.at(sq(4, 1)))
	g.sync()
	if g.snap().Plies != 0 {
		t.Fatal("a move on the enlarged board")
	}
	if g.HasText("模拟结束") { // the drag ended as a press
		click(t, g.Tester, "看棋盘")
		g.sync()
	}
	g.Key(0, ui.KeyBack)
	g.sync()
	wantText(t, g.Tester, "模拟结束")
	g.Key(0, ui.KeyBack)
	g.sync()
	if g.HasText("模拟结束") || !g.snap().Active || g.HasText("自由摆棋") {
		t.Fatalf("Back on the result: %q", g.Texts())
	}
	g.Drag(g.at(sq(4, 0)), g.at(sq(4, 1)))
	g.sync()
	if g.snap().Plies != 1 {
		t.Fatal("the game does not go on")
	}
	end()
}

// Checkmate waits for its seal once; every other end shows its result at once.
func TestResultStarts(t *testing.T) {
	for reason, wait := range map[rules.Reason]bool{rules.ReasonCheckmate: true, rules.ReasonResign: false, rules.ReasonTimeout: false} {
		g := userGame()
		_, a, tt := openGame(t, g)
		g.Board.Status = rules.Status{Over: true, Winner: rules.Black, Reason: reason}
		a.Local.Set(g)
		tt.Frame()
		if shown := hasLabel(tt, "负"); shown == wait {
			t.Errorf("%s: the result shows at once: %v", reason, shown)
		}
		if wait {
			tt.Advance(600*time.Millisecond + component.StampMateTime - 50*time.Millisecond)
			if hasLabel(tt, "负") {
				t.Errorf("%s: the result comes before the seal has gone", reason)
			}
			tt.Advance(100 * time.Millisecond)
			if !hasLabel(tt, "负") {
				t.Errorf("%s: the result comes late", reason)
			}
		}
	}
}
