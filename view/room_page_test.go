package view

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/account"
	"github.com/nova-digital-tech/xiaoju-clients/core/lan"
	"github.com/nova-digital-tech/xiaoju-clients/core/online"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/core/room"
)

var (
	roomHost  = protocol.RoomHost{Player: protocol.Player{ID: "u1", Name: "棋友123456"}, Online: true}
	roomGuest = protocol.RoomGuest{Player: protocol.Player{ID: "u2", Name: "松风"}, Online: true}
)

// aRoom is room 1234567, a xiangqi room with the host on Black, ten minutes,
// 30 s a move and two pieces given; guest is nil for an empty seat.
func aRoom(guest *protocol.RoomGuest) *protocol.Room {
	return &protocol.Room{Code: "1234567", Phase: protocol.PhaseWaiting, Host: roomHost, Guest: guest,
		Settings: protocol.RoomSettings{Game: "xiangqi", HostSide: "black", BaseMs: 600000, MoveLimitMs: 30000, Handicap: []string{"b0", "h2"}}}
}

// openRoom signs in and shows the room page over the friend page.
func openRoom(t *testing.T, s room.Snapshot) (*fakeCore, *App, *ui.Tester) {
	t.Helper()
	f, a, tt := start(t)
	publish(f, tt, account.Snapshot{State: account.SignedIn, Me: newMe})
	send(f, tt, friendTimes)
	notify(f, tt, core.Navigate{To: core.PageHome})
	notify(f, tt, core.Navigate{To: core.PageFriend})
	send(f, tt, s)
	notify(f, tt, core.Navigate{To: core.PageRoom, Arg: s.Room.Code})
	wantPath(t, a, "/room/"+s.Room.Code)
	if bad := tt.Untracked(); len(bad) > 0 {
		t.Errorf("signals read outside tracking: %v", bad)
	}
	f.calls = nil
	return f, a, tt
}

// The host sees the number, the rules and nobody yet to play with; copies the
// number; can start only once the guest sat down and got ready.
func TestRoomHost(t *testing.T) {
	f, _, tt := openRoom(t, room.Snapshot{Room: aRoom(nil), Host: true})
	wantOrder(t, tt, "好友房间", "解散房间", "修改设置", "房间号", "1234567", "复制", "象棋 · 房主执黑 · 10 分钟 · 步时 30 秒 · 让 2 子", "等待好友加入", "分享邀请或发送房间号给好友", "棋逢对手，将遇良才", "分享邀请", "开始对局")
	wantNoText(t, tt, "棋友123456", "VS", "等待好友准备")
	click(t, tt, "复制")
	if got := tt.Clipboard(); got != "1234567" {
		t.Errorf("clipboard %q", got)
	}
	wantText(t, tt, "房间号已复制")

	click(t, tt, "开始对局")
	wantCalls(t, f)
	g := roomGuest
	send(f, tt, room.Snapshot{Room: aRoom(&g), Host: true})
	// Why it cannot start yet is said over the key, until the guest is ready.
	wantOrder(t, tt, "黑", "棋友123456", "房主", "红", "松风", "棋友 · 未准备", "等待好友准备", "开始对局")
	wantNoText(t, tt, "等待好友加入", "分享邀请")
	click(t, tt, "开始对局")
	wantCalls(t, f)
	g.Ready = true
	send(f, tt, room.Snapshot{Room: aRoom(&g), Host: true})
	wantText(t, tt, "棋友 · 已准备")
	wantNoText(t, tt, "棋友 · 未准备", "等待好友准备")
	send(f, tt, room.Snapshot{Room: aRoom(&g), Host: true, Busy: true})
	click(t, tt, "开始对局")
	wantCalls(t, f)
	send(f, tt, room.Snapshot{Room: aRoom(&g), Host: true})
	click(t, tt, "开始对局")
	wantCalls(t, f, "start room")
}

// The host changes the settings from 修改设置 in the header, starting from the room's; the room
// shows what the server sends back.
func TestRoomEdit(t *testing.T) {
	f, _, tt := openRoom(t, room.Snapshot{Room: aRoom(nil), Host: true})
	click(t, tt, "修改设置")
	wantText(t, tt, "已让 2 子")
	if hasLabel(tt, "让子棋盘") {
		t.Error("the half board shows in the panel of the settings")
	}
	click(t, tt, "保存")
	wantCalls(t, f, "update xiangqi black 600000 30000 [b0 h2]")
	wantNoText(t, tt, "让子设置")

	// The pieces given are chosen in a panel of their own, which the settings
	// come back from as they were: closed, it changes nothing; 完成 takes it.
	// Closing the settings sends nothing.
	f.calls = nil
	click(t, tt, "修改设置")
	click(t, tt, "5 分钟")
	click(t, tt, "让子设置，已让 2 子")
	wantText(t, tt, "房主让子")
	wantNoText(t, tt, "保存")
	tapHalf(t, tt, "b0")
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	wantText(t, tt, "已让 2 子")
	if !tt.Checked("5 分钟") {
		t.Error("the panel of the pieces lost the time chosen")
	}
	click(t, tt, "让子设置，已让 2 子")
	tapHalf(t, tt, "b0")
	clickKey(t, tt, "完成")
	wantText(t, tt, "已让 1 子")
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	wantCalls(t, f)
	wantNoText(t, tt, "保存")
	click(t, tt, "修改设置")
	wantText(t, tt, "已让 2 子") // from the room again
	click(t, tt, "让子设置，已让 2 子")
	tapHalf(t, tt, "b0")
	clickKey(t, tt, "完成")
	click(t, tt, "保存")
	wantCalls(t, f, "update xiangqi black 600000 30000 [h2]")

	f.calls = nil
	click(t, tt, "修改设置")
	click(t, tt, "揭棋")
	click(t, tt, "红方")
	click(t, tt, "5 分钟")
	click(t, tt, "保存")
	wantCalls(t, f, "update jieqi red 300000 30000 []")
	r := aRoom(nil)
	r.Settings = protocol.RoomSettings{Game: "jieqi", HostSide: "red", BaseMs: 300000, MoveLimitMs: 30000, Handicap: []string{}}
	send(f, tt, room.Snapshot{Room: r, Host: true})
	wantText(t, tt, "揭棋 · 房主执红 · 5 分钟 · 步时 30 秒")
}

// Dissolving asks first, from the header's key or Back; the core then shows the friend page.
func TestRoomDissolve(t *testing.T) {
	f, a, tt := openRoom(t, room.Snapshot{Room: aRoom(nil), Host: true})
	tt.Key(0, ui.KeyBack)
	tt.Advance(time.Second)
	wantText(t, tt, "解散这个房间？")
	click(t, tt, "取消")
	wantCalls(t, f)
	wantPath(t, a, "/room/1234567")

	click(t, tt, "解散房间")
	wantText(t, tt, "房间内的棋手会被移出，房间号随即失效。")
	click(t, tt, "解散房间")
	wantCalls(t, f, "close room")
	send(f, tt, room.Snapshot{})
	notify(f, tt, core.Navigate{To: core.PageFriend})
	wantPath(t, a, "/friend")
}

// The guest gets ready and takes it back, and leaves with Back. When the host
// dissolves the room the guest is on the friend page with a message.
func TestRoomGuest(t *testing.T) {
	g := roomGuest
	g.Player = protocol.Player{ID: newMe.ID, Name: newMe.Name}
	r := aRoom(&g)
	r.Host.Player = protocol.Player{ID: "u3", Name: "小橘"}
	f, a, tt := openRoom(t, room.Snapshot{Room: r})
	wantOrder(t, tt, "红", "棋友123456", "棋友 · 未准备", "黑", "小橘", "房主", "准备")
	wantNoText(t, tt, "修改设置", "解散房间", "等待好友准备")
	wantText(t, tt, "返回")
	click(t, tt, "准备")
	wantCalls(t, f, "ready true")
	g.Ready = true
	send(f, tt, room.Snapshot{Room: r})
	wantText(t, tt, "等待房主开始")
	f.calls = nil
	click(t, tt, "取消准备")
	wantCalls(t, f, "ready false")

	f.calls = nil
	tt.Key(0, ui.KeyBack)
	tt.Advance(time.Second)
	wantCalls(t, f, "leave room")

	send(f, tt, room.Snapshot{})
	notify(f, tt, core.Navigate{To: core.PageFriend})
	notify(f, tt, core.Toast{Code: "room-closed"})
	wantPath(t, a, "/friend")
	wantText(t, tt, "房主已解散房间")
}

// 再来一局 after a friend game asks the core for the room, which brings it back
// with both seated.
func TestRoomPlayAgain(t *testing.T) {
	g := roomGuest
	f, a, tt := openRoom(t, room.Snapshot{Room: aRoom(&g), Host: true})
	game := onlineGame()
	game.Mode, game.RoomCode = "friend", "1234567"
	publishOnline(f, tt, game)
	notify(f, tt, core.Navigate{To: core.PageGame, Arg: game.GameID})
	wantText(t, tt, "好友对战")
	wantNoText(t, tt, "象棋自由场")
	game.Over, game.Final = true, true
	game.Result = online.Result{Drawn: true, Reason: "draw-agreed"}
	publishOnline(f, tt, game)
	click(t, tt, "再来一局")
	wantCalls(t, f, "online leave", "play again")
	notify(f, tt, core.Navigate{To: core.PageRoom, Arg: "1234567"})
	wantPath(t, a, "/room/1234567")
	wantOrder(t, tt, "棋友123456", "松风", "棋友 · 未准备", "开始对局")
}

// friendOver shows a finished friend game of room 1234567 over its room page.
func friendOver(t *testing.T, s room.Snapshot) (*fakeCore, *App, *ui.Tester) {
	t.Helper()
	f, a, tt := openRoom(t, s)
	game := onlineGame()
	game.Mode, game.RoomCode = "friend", "1234567"
	publishOnline(f, tt, game)
	notify(f, tt, core.Navigate{To: core.PageGame, Arg: game.GameID})
	game.Over, game.Final = true, true
	game.Result = online.Result{Drawn: true, Reason: "draw-agreed"}
	publishOnline(f, tt, game)
	f.calls = nil
	return f, a, tt
}

// 返回 after a friend game leaves the room: the guest's seat at once, and the
// host's room once dissolving is confirmed; the core then shows the friend page.
func TestRoomLeaveAfterGame(t *testing.T) {
	g := roomGuest
	f, a, tt := friendOver(t, room.Snapshot{Room: aRoom(&g)})
	click(t, tt, "退出")
	wantCalls(t, f, "online leave", "leave room")
	send(f, tt, room.Snapshot{})
	notify(f, tt, core.Navigate{To: core.PageFriend})
	wantPath(t, a, "/friend")

	f, a, tt = friendOver(t, room.Snapshot{Room: aRoom(&g), Host: true})
	click(t, tt, "退出")
	wantText(t, tt, "解散这个房间？")
	click(t, tt, "取消")
	wantCalls(t, f)
	wantPath(t, a, "/game/g1")
	tt.Key(0, ui.KeyEscape) // Android's Back on the result asks the same
	tt.Advance(time.Second)
	wantText(t, tt, "解散这个房间？")
	click(t, tt, "解散房间")
	wantCalls(t, f, "online leave", "close room")
	send(f, tt, room.Snapshot{})
	notify(f, tt, core.Navigate{To: core.PageFriend})
	wantPath(t, a, "/friend")

	// The room already gone, 返回 goes to the friend page.
	f, a, tt = friendOver(t, room.Snapshot{Room: aRoom(&g)})
	send(f, tt, room.Snapshot{})
	click(t, tt, "退出")
	wantCalls(t, f, "online leave")
	wantPath(t, a, "/friend")
}

// The host's header, in an online room and in a Wi-Fi one: 解散房间 where the
// back button is on other pages, one key of the icon and the words, under the
// mouse's hand, off while a request is under way; 修改设置 on the right. The
// page's only 解散房间 is that key. Dissolving asks first and keeps the room
// with everything in it when the answer is no, or when the server refuses.
func TestRoomHostHeader(t *testing.T) {
	for _, wifi := range []bool{false, true} {
		g := roomGuest
		g.Ready = true
		snap := room.Snapshot{Room: aRoom(&g), Host: true}
		path, warn := "/room/1234567", "房间内的棋手会被移出，房间号随即失效。"
		if wifi {
			snap, path, warn = wifiRoom(&g, true), "/room/wifi", "好友会一并离开这个房间。"
		}
		f, a, tt := openRoom(t, snap)
		key := func() ui.AccessInfo {
			t.Helper()
			var found []ui.AccessInfo
			for _, a := range tt.AccessAll() {
				if a.Role == ui.RoleButton && a.Name == "解散房间" {
					found = append(found, a)
				}
			}
			if len(found) != 1 {
				t.Fatalf("wifi %v: %d keys named 解散房间 in %q", wifi, len(found), tt.Texts())
			}
			return found[0]
		}
		k := key()
		if k.Bounds.W < 94-0.5 || k.Bounds.H != 44 || k.Bounds.X < 0 || !k.Focusable || k.Disabled {
			t.Errorf("wifi %v: the key %+v", wifi, k)
		}
		if tt.HasExactText("返回") {
			t.Errorf("wifi %v: the host has a back button: %q", wifi, tt.Texts())
		}
		// The icon is inside the one key, and it answers the mouse.
		rest := tt.Image()
		tt.MoveTo(ui.Point{X: k.Bounds.X + 12, Y: k.Bounds.Y + 22}) // on the icon
		if tt.Cursor() != s.CursorPointer {
			t.Errorf("wifi %v: cursor %v on the icon", wifi, tt.Cursor())
		}
		tt.Advance(400 * time.Millisecond)
		if string(tt.Image().Pix) == string(rest.Pix) {
			t.Errorf("wifi %v: the key does not answer the mouse", wifi)
		}
		tt.MoveTo(ui.Point{X: 1, Y: 300})
		tt.Advance(400 * time.Millisecond)

		// A press on the icon asks; no keeps the room, the guest still ready.
		tt.ClickAt(ui.Point{X: k.Bounds.X + 12, Y: k.Bounds.Y + 22})
		tt.Advance(time.Second)
		wantText(t, tt, "解散这个房间？")
		wantText(t, tt, warn)
		click(t, tt, "取消")
		wantCalls(t, f)
		wantPath(t, a, path)
		wantText(t, tt, "棋友 · 已准备")
		wantNoText(t, tt, "解散这个房间？")

		// The keyboard presses it as well.
		if err := tt.Focus("解散房间"); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, ui.KeyEnter)
		tt.Advance(time.Second)
		wantText(t, tt, "解散这个房间？")
		click(t, tt, "解散房间") // the dialog's
		wantCalls(t, f, "close room")

		// While the server has not answered the key is off, and Back asks nothing more.
		f.calls = nil
		busy := snap
		busy.Busy = true
		send(f, tt, busy)
		if k := key(); !k.Disabled {
			t.Errorf("wifi %v: the key is on while a request is under way", wifi)
		}
		click(t, tt, "解散房间")
		wantNoText(t, tt, "解散这个房间？")
		wantCalls(t, f)

		// The server refuses: the room is as it was, with what went wrong.
		send(f, tt, snap)
		notify(f, tt, core.Toast{Code: protocol.CodeRoomPlaying})
		wantPath(t, a, path)
		wantText(t, tt, "对局进行中，暂时不能这样做")
		wantOrder(t, tt, "解散房间", "修改设置", "棋友 · 已准备", "开始对局")
		if key().Disabled {
			t.Errorf("wifi %v: the key stays off after a refusal", wifi)
		}

		// It went through: the core shows the friend page.
		click(t, tt, "解散房间")
		click(t, tt, "解散房间")
		wantCalls(t, f, "close room")
		send(f, tt, room.Snapshot{})
		notify(f, tt, core.Navigate{To: core.PageFriend})
		wantPath(t, a, "/friend")
	}
}

// The guest's header has the back button and neither of the host's keys, in
// both kinds of room; Back only leaves the seat. A change of the settings is
// told in words.
func TestRoomGuestHeader(t *testing.T) {
	for _, wifi := range []bool{false, true} {
		g := roomGuest
		g.Player = protocol.Player{ID: newMe.ID, Name: newMe.Name}
		r := aRoom(&g)
		r.Host.Player = protocol.Player{ID: "u3", Name: "小橘"}
		snap := room.Snapshot{Room: r}
		if wifi {
			snap.Room.Code = lan.RoomCode
		}
		f, _, tt := openRoom(t, snap)
		wantText(t, tt, "返回")
		wantNoText(t, tt, "解散房间", "修改设置", "等待好友准备")
		notify(f, tt, core.Toast{Code: room.CodeUpdated})
		wantText(t, tt, "房间设置已更新，请重新准备")
		click(t, tt, "返回")
		wantCalls(t, f, "leave room")
		wantNoText(t, tt, "解散这个房间？")
	}
}
