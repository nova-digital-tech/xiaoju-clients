package view

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/local"
	"github.com/nova-digital-tech/xiaoju-clients/core/room"
)

// The pieces given go with xiangqi: a room changed to jieqi and back gives
// none, whatever else was chosen stays, and new ones can be chosen and sent.
func TestGameChangeClearsHandicapOnline(t *testing.T) {
	f, _, tt := openFriend(t)
	click(t, tt, "创建房间")
	click(t, tt, "黑方")
	click(t, tt, "10 分钟")
	click(t, tt, "30 秒")
	tapHalf(t, tt, "h2")
	wantText(t, tt, "· 已让 1 子")
	if !tt.Checked("右炮，已让") {
		t.Fatal("the right cannon is not given")
	}
	click(t, tt, "揭棋")
	f.calls = nil
	clickKey(t, tt, "创建房间")
	wantCalls(t, f, "create jieqi black 600000 30000 []")
	click(t, tt, "象棋")
	wantText(t, tt, "· 未让子")
	if tt.Checked("右炮，已让") || !hasLabel(tt, "右炮，可让") {
		t.Error("the right cannon is still given after jieqi")
	}
	if !tt.Checked("黑方") || !tt.Checked("10 分钟") || !tt.Checked("30 秒") {
		t.Error("changing the game lost the other settings")
	}
	f.calls = nil
	clickKey(t, tt, "创建房间")
	wantCalls(t, f, "create xiangqi black 600000 30000 []")
	tapHalf(t, tt, "b0")
	f.calls = nil
	clickKey(t, tt, "创建房间")
	wantCalls(t, f, "create xiangqi black 600000 30000 [b0]")
}

// The same over Wi-Fi, where the password stays too.
func TestGameChangeClearsHandicapWifi(t *testing.T) {
	f, _, tt := openFriendLocal(t)
	click(t, tt, "创建房间")
	click(t, tt, "10 分钟")
	click(t, tt, "设置房间密码")
	typeIn(t, tt, "密码", "1234")
	clickKey(t, tt, "完成")
	wantText(t, tt, "已设置")
	tapHalf(t, tt, "h2")
	tapHalf(t, tt, "a0")
	wantText(t, tt, "· 已让 2 子")
	click(t, tt, "揭棋")
	f.calls = nil
	clickKey(t, tt, "创建房间")
	wantCalls(t, f, "host wifi jieqi red 600000 0 [] 1234")
	click(t, tt, "象棋")
	wantText(t, tt, "· 未让子")
	wantText(t, tt, "已设置")
	if !tt.Checked("10 分钟") {
		t.Error("changing the game lost the time")
	}
	f.calls = nil
	clickKey(t, tt, "创建房间")
	wantCalls(t, f, "host wifi xiangqi red 600000 0 [] 1234")
}

// The host changing the settings of a room: the room's pieces are in the
// panel as long as the game is not changed; changed to jieqi and back they
// are gone, and saved so; a panel left without saving changes nothing, and
// opens again with the room's own settings.
func TestGameChangeClearsHandicapInRoom(t *testing.T) {
	f, _, tt := openRoom(t, room.Snapshot{Room: aRoom(nil), Host: true})
	f.calls = nil
	click(t, tt, "修改设置")
	wantText(t, tt, "已让 2 子") // the room's, with nothing changed
	click(t, tt, "让子设置，已让 2 子")
	if !tt.Checked("左马，已让") || !tt.Checked("右炮，已让") {
		t.Error("the room's pieces are not marked in the panel")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)

	// Changed and left: nothing is sent, and the room's settings are back.
	click(t, tt, "揭棋")
	wantNoText(t, tt, "让子设置")
	click(t, tt, "象棋")
	wantText(t, tt, "未让子")
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	wantCalls(t, f)
	click(t, tt, "修改设置")
	wantText(t, tt, "已让 2 子")
	if !tt.Checked("象棋") || !tt.Checked("黑方") || !tt.Checked("10 分钟") {
		t.Error("a panel left without saving changed what the next one shows")
	}

	// Changed and saved: no piece is given, the rest is the room's.
	click(t, tt, "揭棋")
	click(t, tt, "象棋")
	wantText(t, tt, "未让子")
	click(t, tt, "保存")
	wantCalls(t, f, "update xiangqi black 600000 30000 []")

	// Changed to jieqi and saved: none either.
	f.calls = nil
	click(t, tt, "修改设置")
	click(t, tt, "揭棋")
	click(t, tt, "保存")
	wantCalls(t, f, "update jieqi black 600000 30000 []")
}

func openComputer(t *testing.T, w, h float32) (*fakeCore, *ui.Tester) {
	t.Helper()
	f, _, tt := start(t)
	tt.Resize(w, h)
	publish(f, tt, localUser)
	notify(f, tt, core.Navigate{To: core.PageXiangqi})
	click(t, tt, "人机对战")
	tt.Advance(time.Second)
	return f, tt
}

// startKeyShows checks that 开始对局 is whole inside a window h high.
func startKeyShows(t *testing.T, tt *ui.Tester, h float32) {
	t.Helper()
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleButton && a.Name == "开始对局" {
			if a.Bounds.H < 44 || a.Bounds.Y+a.Bounds.H > h {
				t.Errorf("开始对局 is at %v in a window %v high", a.Bounds, h)
			}
			return
		}
	}
	t.Error("no 开始对局")
}

// In a small window the settings of a game against the computer have a line
// for the pieces given, which opens a panel of its own: 完成 takes what was
// chosen there, any other way out leaves it, and the other settings stay.
func TestComputerHandicapPanel(t *testing.T) {
	f, tt := openComputer(t, 320, 548)
	if hasLabel(tt, "让子棋盘") {
		t.Fatal("the board is in the settings on a page 320 wide")
	}
	startKeyShows(t, tt, 548)
	click(t, tt, "初级")
	click(t, tt, "黑方")
	click(t, tt, "5 分钟")
	click(t, tt, "60 秒")
	startKeyShows(t, tt, 548)
	click(t, tt, "让子设置，未让子")
	wantNoText(t, tt, "开始对局")
	wantText(t, tt, "点选要让出的棋子，再点一次恢复")
	if r := mustFind(t, tt, "让子棋盘"); r.X < 10 || r.X+r.W > 310 || r.W < 240 {
		t.Errorf("the board in the panel is at %v", r)
	}
	tapHalf(t, tt, "b0")
	tapHalf(t, tt, "h2")
	wantText(t, tt, "· 已让 2 子")
	click(t, tt, "清除")
	wantText(t, tt, "· 未让子")
	tapHalf(t, tt, "h2")
	// The user plays Black, so the computer's pieces are Red's.
	if !tt.Checked("右炮，已让") || !hasLabel(tt, "左一兵，可让") {
		t.Error("the panel does not show the computer's red pieces, or not the one given")
	}
	clickKey(t, tt, "完成")
	wantText(t, tt, "已让 1 子")
	for _, kept := range []string{"初级", "黑方", "5 分钟", "60 秒"} {
		if !tt.Checked(kept) {
			t.Errorf("the panel of the pieces lost %s", kept)
		}
	}
	// Escape, the key that shuts the panel and a press outside it leave the choice.
	for what, leave := range map[string]func(){
		"Escape":  func() { tt.Key(0, ui.KeyEscape) },
		"关闭":      func() { click(t, tt, "关闭") },
		"outside": func() { tt.ClickAt(ui.Point{X: 160, Y: 5}) },
	} {
		click(t, tt, "让子设置，已让 1 子")
		tapHalf(t, tt, "a0")
		click(t, tt, "清除")
		tapHalf(t, tt, "i0")
		leave()
		tt.Advance(time.Second)
		if !hasLabel(tt, "让子设置，已让 1 子") || !tt.Checked("初级") {
			t.Fatalf("%s: the settings are not back as they were; the window shows %q", what, tt.Texts())
		}
	}
	click(t, tt, "开始对局")
	if len(f.started) != 1 {
		t.Fatalf("games started: %d", len(f.started))
	}
	cfg := f.started[0]
	if sq, _ := rules.ParseSquare("h2"); len(cfg.Handicap) != 1 || cfg.Handicap[0] != sq || !cfg.Engine[rules.Red] || cfg.Engine[rules.Black] ||
		cfg.Level != local.LevelBeginner || cfg.Time.Main != 300000 || cfg.Time.MoveLimit != 60000 {
		t.Errorf("the game asked for: %+v", cfg)
	}
}

// The board is in the settings where the page is 360 wide and high enough
// for the lines, the board and the key, and not a pixel narrower; a time
// limit adds a line, which counts. What was chosen stays through all of it.
func TestComputerHandicapRoom(t *testing.T) {
	for _, c := range []struct {
		w, h         float32
		plain, timed bool // the board is in the settings: without a time limit, with one
	}{
		{320, 548, false, false},
		{359, 740, false, false},
		{360, 740, true, true},
		{390, 760, true, true},
		{390, 560, true, false}, // wide enough, too low with the fourth line
		{390, 500, false, false},
		{430, 836, true, true},
	} {
		_, tt := openComputer(t, c.w, c.h)
		if got := hasLabel(tt, "让子棋盘"); got != c.plain {
			t.Errorf("%v by %v: the board in the settings %v, want %v", c.w, c.h, got, c.plain)
		}
		startKeyShows(t, tt, c.h)
		click(t, tt, "5 分钟")
		tt.Advance(time.Second)
		if got := hasLabel(tt, "让子棋盘"); got != c.timed {
			t.Errorf("%v by %v, with a time limit: the board in the settings %v, want %v", c.w, c.h, got, c.timed)
		}
		startKeyShows(t, tt, c.h)
		click(t, tt, "不限时")
		tt.Advance(time.Second)
		if got := hasLabel(tt, "让子棋盘"); got != c.plain {
			t.Errorf("%v by %v, the time limit taken off: the board in the settings %v, want %v", c.w, c.h, got, c.plain)
		}
	}

	// A piece given on the board is given in the line of a smaller window,
	// and on the board of a larger one again.
	_, tt := openComputer(t, 430, 836)
	tapHalf(t, tt, "h2")
	click(t, tt, "高级")
	tt.Resize(320, 548)
	tt.Advance(time.Second)
	if !hasLabel(tt, "让子设置，已让 1 子") || hasLabel(tt, "让子棋盘") || !tt.Checked("高级") {
		t.Errorf("after the window shrank: %q", tt.Texts())
	}
	click(t, tt, "让子设置，已让 1 子")
	tapHalf(t, tt, "a0")
	clickKey(t, tt, "完成")
	tt.Resize(430, 836)
	tt.Advance(time.Second)
	// The user plays Red, so the pieces are Black's.
	if !tt.Checked("右炮，已让") || !tt.Checked("左车，已让") || !hasLabel(tt, "左一卒，可让") || !tt.Checked("高级") {
		t.Errorf("after the window grew: %q", tt.Texts())
	}
	wantText(t, tt, "· 已让 2 子")
}

// A game started from the small panel lacks the pieces chosen there on the
// computer's side, whichever side that is.
func TestComputerHandicapPanelStarts(t *testing.T) {
	for _, side := range []string{"红方", "黑方"} {
		g := startComputerGameWith(t, func(g *computerGame) {
			g.Resize(320, 548)
			g.Advance(time.Second)
			click(t, g.Tester, side)
			click(t, g.Tester, "让子设置，未让子")
			g.tapHalf("a0")
			g.tapHalf("h2")
			clickKey(t, g.Tester, "完成")
			wantText(t, g.Tester, "已让 2 子")
		})
		s := g.snap()
		computer := rules.Black
		if side == "黑方" {
			computer = rules.Red
		}
		if !s.Engine[computer] {
			t.Fatalf("%s: the computer plays %v", side, s.Engine)
		}
		count := map[rules.Color]map[rules.Kind]int{rules.Red: {}, rules.Black: {}}
		for _, cell := range s.Board.Squares {
			if !cell.Empty() {
				count[cell.Piece.Color][cell.Piece.Kind]++
			}
		}
		n := func(c rules.Color) (all int) {
			for _, v := range count[c] {
				all += v
			}
			return all
		}
		if n(computer) != 14 || n(computer.Opponent()) != 16 || count[computer][rules.Rook] != 1 || count[computer][rules.Cannon] != 1 {
			t.Errorf("%s: the computer has %v, the user %v", side, count[computer], count[computer.Opponent()])
		}
	}
}
