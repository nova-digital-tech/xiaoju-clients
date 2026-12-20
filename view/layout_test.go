package view

import (
	"testing"

	"github.com/nova-digital-tech/xiaoju-clients/core/chat"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// A window that holds the board at full height between two side columns
// shows an online game in three columns: the menu's items as keys (without a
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
	for _, label := range []string{"求和", "认输", "退出", "设置", "快捷语"} {
		if !has(label) {
			t.Errorf("no %q in a wide window; it shows %q", label, tt.Texts())
		}
	}
	if has("棋局菜单") || has("悔棋") {
		t.Errorf("a wide window shows the menu key or a takeback: %q", tt.Texts())
	}
	board, _ := tt.Find("棋盘")
	left, _ := tt.Find("认输")
	if board.H < 700 || left.X+left.W > board.X {
		t.Errorf("board %v, 认输 %v", board, left)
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
