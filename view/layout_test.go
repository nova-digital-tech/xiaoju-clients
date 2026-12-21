package view

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core/chat"
	"github.com/nova-digital-tech/xiaoju-clients/core/settings"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// A window theme.WideWidth wide or wider shows an online game in three columns: the menu's items as keys (without a
// takeback the game never has), the settings key, and the chat in place. A
// narrower one goes back to the portrait layout, its plates at the two ends.
func TestGameLayoutBySize(t *testing.T) {
	g := onlineGame()
	g.Mode = "rated"
	f, _, tt := openOnline(t, g)
	publishChat(f, tt, chatOf(g, chat.Message{Kind: chat.KindQuick, Text: "hello"}))
	has := func(label string) bool { _, ok := tt.Find(label); return ok }

	if !has("棋局菜单") || has("认输") {
		t.Fatalf("a phone shows %q", tt.Texts())
	}
	tt.Resize(1280, 800)
	tt.Frame()
	for _, label := range []string{"求和", "认输", "设置", "快捷语"} {
		if !has(label) {
			t.Errorf("no %q in a wide window; it shows %q", label, tt.Texts())
		}
	}
	if has("棋局菜单") || has("悔棋") || has("退出") {
		t.Errorf("a wide window shows the menu key, a takeback or the leave key: %q", tt.Texts())
	}
	board, _ := tt.Find("棋盘")
	left, _ := tt.Find("认输")
	if board.H < 600 || left.X+left.W > board.X {
		t.Errorf("board %v, 认输 %v", board, left)
	}
	// The left column says whose turn it is, and under it the round and the
	// requests left; a free game has takebacks, a rated one none.
	wantText(t, tt, "轮到你走")
	if !slices.ContainsFunc(tt.Texts(), func(s string) bool {
		return strings.HasPrefix(s, "第 1 回合 · 求和剩 ") && !strings.Contains(s, "悔棋")
	}) {
		t.Errorf("no line of the round and the draw offers left: %q", tt.Texts())
	}
	// The board's tools and the captured pieces go with the board, not with
	// the keys of the left column.
	tool, _ := tt.Find("沙盘")
	if tool.Y < board.Y+board.H || tool.X < board.X || tool.X+tool.W > board.X+board.W+1 {
		t.Errorf("board %v, 沙盘 %v", board, tool)
	}
	for _, label := range []string{"黑方吃子", "红方吃子"} {
		if taken, ok := tt.Find(label); !ok || taken.X < board.X || (taken.Y > board.Y && taken.Y < board.Y+board.H) {
			t.Errorf("board %v, %s %v (found %v)", board, label, taken, ok)
		}
	}

	// Too narrow for three columns: portrait, the plates no wider than PlateMax.
	tt.Resize(1000, 800)
	tt.Frame()
	if plate, ok := tt.Find("松风"); !has("棋局菜单") || !ok || plate.W > theme.PlateMax {
		t.Errorf("at 1000 wide: plate %v; the window shows %q", plate, tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read untracked: %v", u)
	}
}

// A skin with a wide look of its own (青溪石枰) has, from 1080 wide on, no
// panel: each plate says who the player is, the side and both times, the
// round stands over whose turn it is, a key says how many of its requests
// are left, and the board is no wider than its place on the stone.
func TestWideLookOfSkin(t *testing.T) {
	g := onlineGame()
	g.Mode = "friend"
	g.AsksLeft[rules.Red].Takeback = 1
	f, _, tt := openOnline(t, g)
	publishChat(f, tt, chatOf(g))
	publishSettings(f, tt, settings.Snapshot{Skin: settings.SkinQingxi, Coordinates: true})
	// On a phone the cards say who each player is and the side, and the
	// times have two digits of minutes.
	for _, want := range []string{"好友 · 黑方", "你 · 红方", "01:00"} {
		wantText(t, tt, want)
	}
	tt.Resize(theme.WideWidth-1, 720)
	tt.Frame()
	if !hasLabel(tt, "棋局菜单") {
		t.Fatalf("below %v wide the window is not in the portrait layout: %q", theme.WideWidth, tt.Texts())
	}
	// There the smaller plates stand at the two ends, the round and whose
	// turn it is between them.
	for _, want := range []string{"步时", "局时", "第 1 回合", "轮到你走"} {
		wantText(t, tt, want)
	}
	if theirs, ok := tt.Find("松风"); !ok || theirs.W != theme.MidPlateWidth {
		t.Errorf("the opponent's plate in the middle band: %v", theirs)
	}
	tt.Resize(theme.WideWidth, 720)
	tt.Frame()
	for _, want := range []string{"你", "好友", "红", "黑", "步时", "局时", "第 1 回合", "轮到你走", "剩 3 次", "剩 1 次", "好友 · 松风", "更多 ›", "Enter 发送 · Shift+Enter 换行"} {
		wantText(t, tt, want)
	}
	// At 1280 the columns sit as in the draft's 29F: the side columns 304
	// wide, 24 from the board's place of WideBoard, so the left one's title
	// starts at 56 + 16 + 4.
	tt.Resize(1280, 800)
	tt.Frame()
	if r, ok := tt.Find("好友对战"); !ok || r.X < 74 || r.X > 78 {
		t.Errorf("the left column's title is at %v, want x 76", r)
	}
	// A lower window holds the whole stone, so the board is smaller, and the
	// stone's middle is the window's: its grid stands a little above.
	tt.Resize(1280, 720)
	tt.Frame()
	box, _ := tt.Find("棋盘")
	if want := theme.WideBoardPart * (720 - 2*theme.WideEdge) / theme.WideStone; math.Abs(float64(box.W)-want) > 0.5 {
		t.Errorf("the board is %v wide in a window 720 high, want %v", box.W, want)
	}
	if g := component.BoardGrid(box); math.Abs(float64(g.Y+g.H/2-(360-theme.WideGridRise*box.W/theme.WideBoardPhone))) > 1 {
		t.Errorf("the grid's middle is at %v, want %v", g.Y+g.H/2, 360-theme.WideGridRise*box.W/theme.WideBoardPhone)
	}
	tt.Resize(theme.WideWidth, 720)
	tt.Frame()
	if hasLabel(tt, "棋局菜单") || slices.ContainsFunc(tt.Texts(), func(s string) bool { return strings.Contains(s, "求和剩") }) {
		t.Errorf("the wide look shows the menu key or the panel's line: %q", tt.Texts())
	}
	board, _ := tt.Find("棋盘")
	left, _ := tt.Find("认输")
	if board.W > theme.WideBoard || left.X+left.W > board.X {
		t.Errorf("board %v, 认输 %v", board, left)
	}
	// Beside a place to write, the later phrases wait for 更多.
	if late, _ := tt.Find("谢谢，学到了"); late.W > 0 {
		t.Errorf("a later phrase shows before 更多: %v", late)
	}
	click(t, tt, "更多")
	tt.Frame()
	if late, _ := tt.Find("谢谢，学到了"); late.W == 0 {
		t.Errorf("no later phrase after 更多: %q", tt.Texts())
	}
	// The place to write has lines: Shift+Enter starts one, Enter sends.
	typeIn(t, tt, "聊天输入", "好")
	tt.Key(ui.Shift, ui.KeyEnter)
	tt.Type("棋")
	if len(f.calls) != 0 {
		t.Fatalf("Shift+Enter sent: %q", f.calls)
	}
	tt.Key(0, ui.KeyEnter)
	wantCall(t, f, "chat text 好\n棋")
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read untracked: %v", u)
	}
}
