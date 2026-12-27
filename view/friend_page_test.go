package view

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/account"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/core/room"
)

// openFriend signs in and opens the friend page from the home page.
func openFriend(t *testing.T) (*fakeCore, *App, *ui.Tester) {
	t.Helper()
	f, a, tt := start(t)
	publish(f, tt, account.Snapshot{State: account.SignedIn, Me: newMe})
	send(f, tt, friendTimes)
	notify(f, tt, core.Navigate{To: core.PageHome})
	click(t, tt, "好友对战")
	wantPath(t, a, "/friend")
	wantOrder(t, tt, "千里对弈", "好友在远方", "在线对战", "Wi-Fi 对战", "创建房间", "设置棋类和局时，邀请好友", "加入房间", "输入好友发来的 7 位房间号", "好友不在身边？用房间号相约对弈", "棋逢对手，将遇良才")
	if bad := tt.Untracked(); len(bad) > 0 {
		t.Errorf("signals read outside tracking: %v", bad)
	}
	return f, a, tt
}

// A xiangqi room carries the host's side, times and the pieces given on the
// host's half; a jieqi room gives none, and its settings hide the half board.
func TestFriendCreate(t *testing.T) {
	f, a, tt := openFriend(t)
	click(t, tt, "创建房间")
	wantText(t, tt, "让子设置")
	click(t, tt, "黑方")
	click(t, tt, "10 分钟")
	click(t, tt, "30 秒")
	tapHalf(t, tt, "b0")
	tapHalf(t, tt, "h2")
	wantText(t, tt, "点选你要让出的棋子，开局时从你这一方拿走")
	f.calls = nil
	click(t, tt, "创建房间")
	wantCalls(t, f, "create xiangqi black 600000 30000 [b0 h2]")

	// The core opens the room; back on the friend page the sheet is shut.
	send(f, tt, room.Snapshot{Room: &protocol.Room{Code: "1234567"}})
	notify(f, tt, core.Navigate{To: core.PageRoom, Arg: "1234567"})
	wantPath(t, a, "/room/1234567")
	send(f, tt, room.Snapshot{})
	notify(f, tt, core.Navigate{To: core.PageFriend})
	wantPath(t, a, "/friend")
	wantNoText(t, tt, "让子设置")

	click(t, tt, "创建房间")
	click(t, tt, "揭棋")
	wantNoText(t, tt, "让子设置")
	click(t, tt, "随机")
	f.calls = nil
	click(t, tt, "创建房间")
	wantCalls(t, f, "create jieqi random 600000 30000 []")
}

// The half board shows whole in a narrow window, its outer pieces in reach.
func TestFriendCreateNarrow(t *testing.T) {
	f, _, tt := openFriend(t)
	tt.Resize(320, 568)
	click(t, tt, "创建房间")
	tt.Advance(time.Second)
	if r, _ := tt.Find("让子棋盘"); r.X < 26 || r.X+r.W > 294 || r.W < 260 {
		t.Errorf("the half board at %v", r)
	}
	tapHalf(t, tt, "a0")
	tapHalf(t, tt, "i0")
	f.calls = nil
	click(t, tt, "创建房间")
	wantCalls(t, f, "create xiangqi red 300000 0 [a0 i0]")
}

// Creating waits for the choices of the modes and for the request under way.
func TestFriendCreateWaits(t *testing.T) {
	f, _, tt := start(t)
	publish(f, tt, account.Snapshot{State: account.SignedIn, Me: newMe})
	notify(f, tt, core.Navigate{To: core.PageFriend})
	click(t, tt, "创建房间")
	wantCalls(t, f, "modes") // not read at sign-in
	click(t, tt, "创建房间")
	wantCalls(t, f, "modes")
	send(f, tt, friendTimes)
	send(f, tt, room.Snapshot{Busy: true})
	click(t, tt, "创建房间")
	wantCalls(t, f, "modes")
	send(f, tt, room.Snapshot{})
	click(t, tt, "创建房间")
	wantCalls(t, f, "modes", "create xiangqi red 300000 0 []")
}

// Each refusal of a room number shows at the input, which keeps the digits;
// editing them takes the text away. Other codes are toasts.
func TestFriendJoin(t *testing.T) {
	f, a, tt := openFriend(t)
	click(t, tt, "加入房间")
	typeIn(t, tt, "房间号", "58a2104")
	click(t, tt, "加入")
	wantText(t, tt, "请输入 7 位房间号")
	wantCalls(t, f)
	typeIn(t, tt, "房间号", "7")
	wantNoText(t, tt, "请输入 7 位房间号")
	for _, c := range [][2]string{
		{"room-not-found", "房间不存在或已解散"},
		{"room-full", "房间已满"},
		{"room-playing", "对局进行中，暂时不能这样做"},
	} {
		code, text := c[0], c[1]
		f.calls = nil
		click(t, tt, "加入")
		wantCalls(t, f, "join 5821047")
		notify(f, tt, core.Toast{Code: code})
		wantText(t, tt, text) // the next round's call shows the digits kept
	}
	if err := tt.Focus("房间号"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyBackspace)
	tt.Frame()
	wantNoText(t, tt, "对局进行中，暂时不能这样做")
	f.calls = nil
	click(t, tt, "加入")
	wantText(t, tt, "请输入 7 位房间号")
	wantCalls(t, f)

	// A refusal that comes after the number was edited is not about the
	// number shown; the number shown gets its own answer.
	typeIn(t, tt, "房间号", "8")
	f.calls = nil
	click(t, tt, "加入")
	wantCalls(t, f, "join 5821048")
	send(f, tt, room.Snapshot{Busy: true})
	if err := tt.Focus("房间号"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyBackspace)
	tt.Type("9")
	send(f, tt, room.Snapshot{})
	notify(f, tt, core.Toast{Code: "room-full"})
	wantNoText(t, tt, "房间已满")
	f.calls = nil
	click(t, tt, "加入")
	wantCalls(t, f, "join 5821049")
	notify(f, tt, core.Toast{Code: "room-full"})
	wantText(t, tt, "房间已满")
	wantPath(t, a, "/friend")

	// A code that is not about the number stays a toast.
	notify(f, tt, core.Toast{Code: "already-in-room"})
	wantText(t, tt, "你已经在好友房间里")
}

// send publishes a snapshot of any module.
func send(f *fakeCore, tt *ui.Tester, v any) {
	f.l.Snapshot(v)
	tt.Frame()
}
