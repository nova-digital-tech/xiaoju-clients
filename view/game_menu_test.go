package view

import (
	"github.com/nova-digital-tech/xiaoju-clients/core/record"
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
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// openGame shows g on the game page over the home page, with the fake core.
func openGame(t *testing.T, g local.Snapshot) (*fakeCore, *App, *ui.Tester) {
	t.Helper()
	f, a, tt := start(t)
	notify(f, tt, core.Navigate{To: core.PageHome})
	a.Local.Set(g)
	notify(f, tt, core.Navigate{To: core.PageGame, Arg: "computer"})
	wantPath(t, a, "/game/computer")
	return f, a, tt
}

// userGame is a game at the start, the user Red.
func userGame() local.Snapshot {
	return local.Snapshot{Active: true, Board: startBoard(), Engine: [2]bool{rules.Black: true}, Level: local.LevelNovice}
}

func startBoard() board.Snapshot {
	g, err := rules.NewGame(rules.StartFEN, rules.Options{})
	if err != nil {
		panic(err)
	}
	return board.NewXiangqi(rules.StartFEN, g, false, true).Snapshot()
}

// The menu opens upwards from its key in the order of the product doc; what
// cannot be used is grey, with its reason, and does nothing.
func TestGameMenu(t *testing.T) {
	f, a, tt := openGame(t, userGame())
	key, _ := tt.Find("棋局菜单")
	click(t, tt, "棋局菜单")
	var ys []float32
	for _, label := range []string{"悔棋", "重新开始", "设置", "认输", "退出"} {
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("no %s; the window shows %q", label, tt.Texts())
		}
		if len(ys) > 0 && r.Y <= ys[len(ys)-1] || r.Y >= key.Y {
			t.Errorf("%s at %v: not in order above the key at %v", label, r.Y, key.Y)
		}
		ys = append(ys, r.Y)
	}
	// 认输 and 退出 stand apart, below a wider gap.
	if step, apart := ys[2]-ys[1], ys[3]-ys[2]; apart <= step {
		t.Errorf("the keys that end the game are %v below the rest, the others %v apart", apart, step)
	}
	wantText(t, tt, "尚未走棋")
	click(t, tt, "悔棋")
	if slices.Contains(f.calls, "undo") || !tt.HasText("尚未走棋") {
		t.Fatalf("a grey 悔棋 did something: %q", f.calls)
	}
	// The menu key shows 关闭 in its place while the menu is open.
	if r, ok := tt.Find("关闭"); !ok || r != key {
		t.Fatalf("关闭 at %v, want it on the menu key at %v", r, key)
	}
	// It closes by that key, by a press outside, and by Escape.
	for _, shut := range []func(){
		func() { tt.ClickAt(ui.Point{X: key.X + key.W/2, Y: key.Y + key.H/2}) },
		func() { tt.ClickAt(ui.Point{X: 300, Y: 100}) },
		func() { tt.Key(0, ui.KeyEscape) },
	} {
		if !tt.HasText("尚未走棋") {
			click(t, tt, "棋局菜单")
		}
		shut()
		tt.Advance(time.Second)
		if tt.HasText("尚未走棋") || tt.HasText("认输") {
			t.Fatal("the menu does not close")
		}
	}
	if len(f.calls) > 0 {
		t.Fatalf("closing the menu did something: %q", f.calls)
	}

	g := userGame()
	g.CanUndo = true
	a.Local.Set(g)
	tt.Frame()
	click(t, tt, "棋局菜单")
	if tt.HasText("尚未走棋") {
		t.Error("悔棋 is grey with a move to take back")
	}
	click(t, tt, "悔棋")
	click(t, tt, "棋局菜单")
	click(t, tt, "认输")
	wantText(t, tt, "确认认输？")
	if !slices.Contains(f.calls, "undo") {
		t.Errorf("calls %q, want an undo", f.calls)
	}

	// Once the game is over, the result covers the menu; 退出 leaves.
	g.CanUndo = false
	g.Board.Status = rules.Status{Over: true, Winner: rules.Black, Reason: rules.ReasonResign}
	a.Local.Set(g)
	tt.Frame()
	tt.Advance(time.Second)
	// 复盘 waits for the game's local record, and opens its replay over the
	// game, from the card and from the board's tools once the card is away.
	_ = tt.Click("复盘")
	if slices.ContainsFunc(f.calls, func(c string) bool { return strings.HasPrefix(c, "replay") }) {
		t.Fatalf("复盘 without a record: %q", f.calls)
	}
	publishRecords(f, tt, record.Snapshot{Pages: 1, Total: 1, Local: 5})
	click(t, tt, "看棋盘")
	tt.Advance(time.Second)
	click(t, tt, "复盘")
	if !slices.Contains(f.calls, "replay 5") || slices.Contains(f.calls, "close") {
		t.Fatalf("calls %q", f.calls)
	}
	wantPath(t, a, "/records/5")
	a.Router.Back()
	tt.Advance(time.Second)
	if hasLabel(tt, "回到结算") {
		click(t, tt, "回到结算")
		tt.Advance(time.Second)
	}
	click(t, tt, "退出")
	if !slices.Contains(f.calls, "close") {
		t.Errorf("退出 did not close the game: %q", f.calls)
	}
	for _, u := range tt.Untracked() {
		t.Errorf("read without tracking: %v", u)
	}
	for _, m := range tt.DisposedMemos() {
		t.Errorf("memo used after its page: %v", m)
	}
}

// Escape on the result of a game goes back, as 返回 does.
func TestResultEscape(t *testing.T) {
	g := userGame()
	g.Board.Status = rules.Status{Over: true, Winner: rules.Black, Reason: rules.ReasonTimeout}
	f, _, tt := openGame(t, g)
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if !slices.Contains(f.calls, "close") {
		t.Errorf("Escape on the result did not leave: %q", f.calls)
	}
}

// The result shows over the final board for each way a game ends, with the
// seal of the user's side and the reason.
func TestResultCard(t *testing.T) {
	for _, c := range []struct {
		status     rules.Status
		seal, text string
	}{
		{rules.Status{Over: true, Winner: rules.Red, Reason: rules.ReasonCheckmate}, "胜", "红方胜 · 绝杀"},
		{rules.Status{Over: true, Winner: rules.Black, Reason: rules.ReasonCheckmate}, "负", "黑方胜 · 绝杀"},
		{rules.Status{Over: true, Drawn: true, Reason: rules.ReasonRepetition}, "和", "和棋 · 同一局面多次重复"},
		{rules.Status{Over: true, Winner: rules.Black, Reason: rules.ReasonResign}, "负", "黑方胜 · 认输"},
		{rules.Status{Over: true, Winner: rules.Black, Reason: rules.ReasonTimeout}, "负", "黑方胜 · 超时"},
	} {
		t.Run(c.text, func(t *testing.T) {
			g := userGame()
			f, a, tt := openGame(t, g)
			if tt.HasText("再来一局") {
				t.Fatal("a result while the game goes on")
			}
			g.Board.Status = c.status
			a.Local.Set(g)
			tt.Frame()
			tt.Advance(time.Second)
			if c.status.Reason == rules.ReasonCheckmate {
				// The seal 絕殺 has its time on the board first.
				if tt.HasText(c.text) {
					t.Error("the result is there before the seal of the checkmate has gone")
				}
				tt.Advance(2 * time.Second)
			}
			if !hasLabel(tt, c.seal) {
				t.Errorf("no seal %s: %q", c.seal, tt.Texts())
			}
			wantText(t, tt, c.text)
			// The board stays below it, and takes no tap.
			if _, ok := tt.Find("棋盘"); !ok {
				t.Error("no final board")
			}
			tt.ClickAt(ui.Point{X: 20, Y: 300})
			if slices.ContainsFunc(f.calls, func(s string) bool { return len(s) > 3 && s[:3] == "tap" }) {
				t.Errorf("the board took a tap under the result: %q", f.calls)
			}
			click(t, tt, "再来一局")
			if !slices.Contains(f.calls, "restart") {
				t.Errorf("calls %q, want a restart", f.calls)
			}
			a.Local.Set(userGame())
			tt.Frame()
			tt.Advance(time.Second)
			if tt.HasText("再来一局") {
				t.Error("the result stays on a new game")
			}
		})
	}
}

// The pieces each side has taken show by its side of the board.
func TestCapturedPieces(t *testing.T) {
	g := userGame()
	g.Board.Captured = []board.Cell{
		{Piece: rules.Piece{Color: rules.Red, Kind: rules.Pawn}},
		{Piece: rules.Piece{Color: rules.Black, Kind: rules.Pawn}},
		{Piece: rules.Piece{Color: rules.Black, Kind: rules.Knight}},
	}
	_, _, tt := openGame(t, g)
	top, ok := tt.Find("黑方吃子 兵")
	if !ok {
		t.Fatalf("no captures of the computer; the window shows %q", tt.Texts())
	}
	bottom, ok := tt.Find("红方吃子 卒 馬")
	if !ok {
		t.Fatal("no captures of the user")
	}
	b, _ := tt.Find("棋盘")
	if top.Y >= b.Y || bottom.Y < b.Y+b.H {
		t.Errorf("captures at %v and %v, the board from %v to %v", top.Y, bottom.Y, b.Y, b.Y+b.H)
	}
}

// The board settings open over a game; a new skin shows at once and the game
// goes on.
func TestBoardSettingsInGame(t *testing.T) {
	f, a, tt := openGame(t, userGame())
	publishSettings(f, tt, settings.Snapshot{Skin: settings.SkinPavilion, MoveSound: true, Coordinates: true})
	click(t, tt, "棋局菜单")
	click(t, tt, "设置")
	for _, text := range []string{"棋盘设置", "落子音效", "棋盘坐标", "当前：山亭夜弈", "海棠春晓"} {
		wantText(t, tt, text)
	}
	click(t, tt, "隐藏")
	click(t, tt, "海棠春晓")
	wantCalls(t, f, "coordinates false", "skin chunxiao")
	publishSettings(f, tt, settings.Snapshot{Skin: settings.SkinChunxiao, MoveSound: false, Coordinates: false})
	if a.Skin.Peek() != skin.Of(settings.SkinChunxiao) {
		t.Fatal("the skin did not change")
	}
	wantText(t, tt, "当前：海棠春晓")
	// The sheet closes by its button, the first 关闭, before the move
	// sound's; the game is still there and takes taps.
	click(t, tt, "关闭")
	if tt.HasText("棋盘设置") {
		t.Fatalf("the settings do not close; the window shows %q", tt.Texts())
	}
	if _, ok := tt.Find("棋盘"); !ok || !a.Local.Peek().Active {
		t.Fatal("the game is gone")
	}
	b, _ := tt.Find("棋盘")
	tt.ClickAt(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	if !slices.ContainsFunc(f.calls, func(s string) bool { return len(s) > 3 && s[:3] == "tap" }) {
		t.Errorf("the board takes no tap after the settings: %q", f.calls)
	}
}

// A game that ends with the menu open, as on time, closes it for the result.
func TestGameMenuClosesAtTheEnd(t *testing.T) {
	g := userGame()
	_, a, tt := openGame(t, g)
	click(t, tt, "棋局菜单")
	wantText(t, tt, "尚未走棋")
	g.Board.Status = rules.Status{Over: true, Winner: rules.Black, Reason: rules.ReasonTimeout}
	a.Local.Set(g)
	tt.Frame()
	tt.Advance(time.Second)
	if tt.HasText("对局已结束") || tt.HasText("尚未走棋") {
		t.Errorf("the menu stays open under the result; the window shows %q", tt.Texts())
	}
	wantText(t, tt, "黑方胜 · 超时")
}

// sealAt is the middle of the result's seal: at the board's lower right edge,
// lower when low says a piece stands on the corner.
func sealAt(t *testing.T, tt *ui.Tester, look *skin.Skin, low bool) ui.Point {
	t.Helper()
	r, ok := tt.Find("棋盘")
	if !ok {
		t.Fatalf("no board; the window shows %q", tt.Texts())
	}
	g, row := component.BoardGrid(look, r), float32(theme.ResultSealRow)
	if low {
		row = theme.ResultSealRowLow
	}
	return ui.Point{X: g.X + theme.ResultSealCol*g.W/8, Y: g.Y + row*g.W/8}
}

// The seal takes the colour of the outcome in each skin: in 海棠春晓 a loss is
// ink (visual spec 3.8).
func TestResultSealColours(t *testing.T) {
	for _, id := range []string{settings.SkinPavilion, settings.SkinChunxiao} {
		for outcome, st := range []rules.Status{
			{Over: true, Winner: rules.Red, Reason: rules.ReasonCheckmate},
			{Over: true, Winner: rules.Black, Reason: rules.ReasonTimeout},
			{Over: true, Drawn: true, Reason: rules.ReasonRepetition},
		} {
			g := userGame()
			g.Board.Status = st
			f, _, tt := openGame(t, g)
			publishSettings(f, tt, settings.Snapshot{Skin: id, Coordinates: true})
			tt.Advance(time.Second)
			if !hasLabel(tt, []string{"胜", "负", "和"}[outcome]) {
				t.Fatalf("no seal; the window shows %q", tt.Texts())
			}
			// Inside the inner frame, top left of the character. A few
			// pixels round it, as a speck of paper may lie on one.
			at := sealAt(t, tt, skin.Of(id), true)
			x, y := int(at.X-theme.ResultSeals[0]*0.26), int(at.Y-theme.ResultSeals[0]*0.26)
			want := skin.Of(id).Seals[outcome]
			found := false
			for dx := -2; dx <= 2 && !found; dx++ {
				for dy := -2; dy <= 2 && !found; dy++ {
					at := tt.Image().RGBAAt(x+dx, y+dy)
					found = at.R == want.R && at.G == want.G && at.B == want.B
				}
			}
			if !found {
				t.Errorf("%s, outcome %d: seal %v, want %v", id, outcome, tt.Image().RGBAAt(x, y), want)
			}
		}
	}
}
