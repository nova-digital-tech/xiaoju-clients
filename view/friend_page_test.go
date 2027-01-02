package view

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/account"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/core/room"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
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

// clickKey presses the key named label that lies lowest in the window: the
// key at a page's or a panel's foot, where the page's title or a row of the
// page below says the same words.
func clickKey(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	var at *ui.Rect
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleButton && a.Name == label && a.Bounds.H > 0 && (at == nil || a.Bounds.Y > at.Y) {
			at = &a.Bounds
		}
	}
	if at == nil {
		t.Fatalf("no key %q; the window shows %q", label, tt.Texts())
	}
	tt.ClickAt(at.Center())
	tt.Advance(time.Second)
}

// A xiangqi room carries the host's side, times and the pieces given on the
// host's half; a jieqi room gives none, and its page hides the half board.
// Creating is a page of its own, which the room takes the place of.
func TestFriendCreate(t *testing.T) {
	f, a, tt := openFriend(t)
	click(t, tt, "创建房间")
	wantPath(t, a, "/create")
	wantOrder(t, tt, "在线", "—　凭 7 位房间号邀请好友　—", "棋类", "执子方", "局时", "步时", "让子设置")
	wantNoText(t, tt, "密码")
	click(t, tt, "黑方")
	click(t, tt, "10 分钟")
	click(t, tt, "30 秒")
	tapHalf(t, tt, "b0")
	tapHalf(t, tt, "h2")
	tapHalf(t, tt, "e0") // the king is not given
	tapHalf(t, tt, "a0")
	tapHalf(t, tt, "a0") // and a piece pressed again is kept
	wantText(t, tt, "点选要让出的棋子，再点一次恢复")
	wantText(t, tt, "· 已让 2 子")
	f.calls = nil
	clickKey(t, tt, "创建房间")
	wantCalls(t, f, "create xiangqi black 600000 30000 [b0 h2]")

	// A request under way is not sent again; one refused leaves the page as it was.
	send(f, tt, room.Snapshot{Busy: true})
	clickKey(t, tt, "创建房间")
	wantCalls(t, f, "create xiangqi black 600000 30000 [b0 h2]")
	send(f, tt, room.Snapshot{})
	notify(f, tt, core.Toast{Code: "already-in-room"})
	wantPath(t, a, "/create")
	wantText(t, tt, "· 已让 2 子")
	if !tt.Checked("黑方") || !tt.Checked("10 分钟") {
		t.Error("a refusal lost the settings")
	}

	// The core opens the room in the page's place: Back from the friend page is home.
	send(f, tt, room.Snapshot{Room: &protocol.Room{Code: "1234567"}})
	notify(f, tt, core.Navigate{To: core.PageRoom, Arg: "1234567"})
	wantPath(t, a, "/room/1234567")
	send(f, tt, room.Snapshot{})
	notify(f, tt, core.Navigate{To: core.PageFriend})
	wantPath(t, a, "/friend")
	wantNoText(t, tt, "让子设置")
	back(t, a, tt, "/home")
	click(t, tt, "好友对战")

	click(t, tt, "创建房间")
	tapHalf(t, tt, "b0")
	click(t, tt, "揭棋")
	wantNoText(t, tt, "让子设置")
	wantText(t, tt, "揭棋不设让子")
	click(t, tt, "随机")
	f.calls = nil
	clickKey(t, tt, "创建房间")
	wantCalls(t, f, "create jieqi random 300000 0 []") // not the piece chosen for xiangqi
	back(t, a, tt, "/friend")
}

// Where the half board has no room on the page a line opens it in a panel:
// 完成 takes what was chosen there, and closing the panel leaves it.
func TestFriendCreateNarrow(t *testing.T) {
	f, a, tt := openFriend(t)
	tt.Resize(320, 548)
	click(t, tt, "创建房间")
	tt.Advance(time.Second)
	// The four rows have room on the smallest page of the design, 288 wide.
	if r, ok := tt.Find("让子棋盘"); !ok || math.Abs(float64(r.W-288)) > 0.01 {
		t.Fatalf("the board on the smallest page: %v, %v", r, ok)
	}
	tt.Resize(320, 530)
	tt.Advance(time.Second)
	if hasLabel(tt, "让子棋盘") {
		t.Fatal("the board shows on a page too low for it")
	}
	click(t, tt, "让子设置，未让子")
	wantText(t, tt, "房主让子")
	if r, _ := tt.Find("让子棋盘"); r.X < 10 || r.X+r.W > 310 || r.W < 240 {
		t.Errorf("the half board at %v", r)
	}
	tapHalf(t, tt, "a0")
	tapHalf(t, tt, "i0")
	clickKey(t, tt, "完成")
	wantNoText(t, tt, "房主让子")
	wantText(t, tt, "已让 2 子")
	click(t, tt, "让子设置，已让 2 子")
	tapHalf(t, tt, "b0")
	tt.Key(0, ui.KeyEscape) // not taken
	tt.Advance(time.Second)
	wantText(t, tt, "已让 2 子")
	click(t, tt, "10 分钟")
	f.calls = nil
	clickKey(t, tt, "创建房间")
	wantCalls(t, f, "create xiangqi red 600000 0 [a0 i0]")
	wantPath(t, a, "/create")

	// In a higher window the half board is on the page, with what was chosen.
	tt.Resize(430, 836)
	tt.Advance(time.Second)
	wantText(t, tt, "· 已让 2 子")
	if r, ok := tt.Find("让子棋盘"); !ok || r.X < 20 || r.X+r.W > 410 {
		t.Errorf("the half board at %v", r)
	}
}

// The page follows the window: at the six sizes of the design, between them,
// and on both sides of the heights where the half board gives way, everything
// lies in the window, nothing over anything else, the key at the foot.
func TestCreateFits(t *testing.T) {
	for _, wifi := range []bool{false, true} {
		f, a, tt := openFriend(t)
		if wifi {
			click(t, tt, "Wi-Fi 对战")
		}
		click(t, tt, "创建房间")
		_ = f
		for _, z := range [][2]float32{{320, 548}, {360, 640}, {390, 760}, {412, 800}, {430, 840}, {430, 836},
			{320, 480}, {340, 590}, {360, 599}, {360, 600}, {360, 601}, {375, 639}, {375, 640}, {375, 641}, {400, 700}, {500, 900}, {900, 700}} {
			tt.Resize(z[0], z[1])
			tt.Advance(time.Second)
			name := fmt.Sprintf("wifi %v at %v×%v", wifi, z[0], z[1])
			var key ui.Rect
			for _, n := range tt.AccessAll() {
				if n.Role == ui.RoleButton && n.Name == "创建房间" && n.Bounds.Y > key.Y {
					key = n.Bounds
				}
			}
			if key.W <= 0 || key.H < 44 || key.X < 0 || key.X+key.W > z[0] || key.Y+key.H > z[1] {
				t.Errorf("%s: the key at %v", name, key)
			}
			last := float32(theme.RoomBar)
			parts := []string{"棋类", "执子方", "局时", "步时"}
			if wifi {
				parts = append(parts, "密码")
			}
			if hasLabel(tt, "让子棋盘") {
				parts = append(parts, "让子棋盘")
			} else {
				parts = append(parts, "让子设置")
			}
			for _, label := range parts {
				r := mustFind(t, tt, label)
				if r.W <= 0 || r.H <= 0 || r.X < 0 || r.X+r.W > z[0] || r.Y < last-0.5 || r.Y+r.H > key.Y+0.5 {
					t.Errorf("%s: %s at %v, after %v and over the key at %v", name, label, r, last, key.Y)
				}
				last = r.Y + r.H
			}
		}
		wantPath(t, a, map[bool]string{false: "/create", true: "/create/wifi"}[wifi])
		tt.Close()
	}
}

// Creating waits for the choices of the modes and for the request under way.
func TestFriendCreateWaits(t *testing.T) {
	f, _, tt := start(t)
	publish(f, tt, account.Snapshot{State: account.SignedIn, Me: newMe})
	notify(f, tt, core.Navigate{To: core.PageFriend})
	click(t, tt, "创建房间")
	wantCalls(t, f, "modes") // not read at sign-in
	clickKey(t, tt, "创建房间")
	wantCalls(t, f, "modes")
	send(f, tt, friendTimes)
	send(f, tt, room.Snapshot{Busy: true})
	clickKey(t, tt, "创建房间")
	wantCalls(t, f, "modes")
	send(f, tt, room.Snapshot{})
	clickKey(t, tt, "创建房间")
	wantCalls(t, f, "modes", "create xiangqi red 300000 0 []")
}

// cells reads the seven cells of the room number.
func cells(t *testing.T, tt *ui.Tester) string {
	t.Helper()
	box, ok := tt.AccessNamed("7 位房间号")
	if !ok {
		t.Fatalf("no cells; the window shows %q", tt.Texts())
	}
	return box.Value
}

// The room number is typed into one input under seven cells. Nothing is sent
// before the key is pressed, or Enter, with all seven digits. Each refusal
// shows under the cells, which keep the digits; editing them takes the text
// away. Other codes are toasts.
func TestFriendJoin(t *testing.T) {
	f, a, tt := openFriend(t)
	click(t, tt, "加入房间")
	wantPath(t, a, "/join")
	wantOrder(t, tt, "在线", "输入好友发来的 7 位房间号", "粘贴房间号", "棋逢对手，将遇良才")
	inputs := 0
	for _, n := range tt.AccessAll() {
		if n.Role == ui.RoleTextField {
			inputs++
		}
	}
	if inputs != 1 {
		t.Errorf("%d inputs, want the one under the cells", inputs)
	}
	f.calls = nil
	typeIn(t, tt, "7 位房间号", "58a2104")
	if got := cells(t, tt); got != "582104" {
		t.Fatalf("typed %q", got)
	}
	clickKey(t, tt, "加入房间") // six digits
	tt.Key(0, ui.KeyEnter)
	wantCalls(t, f)
	tt.Type("7")
	tt.Type("9") // full
	tt.Advance(time.Second)
	if got := cells(t, tt); got != "5821047" {
		t.Fatalf("typed %q", got)
	}
	wantCalls(t, f) // the last digit sends nothing
	wantText(t, tt, "清空")
	for _, c := range [][2]string{
		{"room-not-found", "房间不存在或已解散"},
		{"room-full", "房间已满"},
		{"room-playing", "对局进行中，暂时不能这样做"},
	} {
		code, text := c[0], c[1]
		f.calls = nil
		clickKey(t, tt, "加入房间")
		wantCalls(t, f, "join 5821047")
		notify(f, tt, core.Toast{Code: code})
		wantText(t, tt, text) // the next round's call shows the digits kept
	}
	tt.Key(0, ui.KeyBackspace)
	tt.Frame()
	wantNoText(t, tt, "对局进行中，暂时不能这样做")
	f.calls = nil
	clickKey(t, tt, "加入房间")
	wantCalls(t, f)

	// Enter sends, once while the request is under way. A refusal that comes
	// after the number was edited is not about the number shown; the number
	// shown gets its own answer.
	tt.Type("8")
	tt.Key(0, ui.KeyEnter)
	wantCalls(t, f, "join 5821048")
	send(f, tt, room.Snapshot{Busy: true})
	tt.Key(0, ui.KeyEnter)
	clickKey(t, tt, "加入房间")
	tt.Type("1") // nothing is typed meanwhile
	wantCalls(t, f, "join 5821048")
	send(f, tt, room.Snapshot{})
	tt.Key(0, ui.KeyBackspace)
	tt.Type("9")
	notify(f, tt, core.Toast{Code: "room-full"})
	wantNoText(t, tt, "房间已满")
	f.calls = nil
	clickKey(t, tt, "加入房间")
	wantCalls(t, f, "join 5821049")
	notify(f, tt, core.Toast{Code: "room-full"})
	wantText(t, tt, "房间已满")
	wantPath(t, a, "/join")

	// A code that is not about the number stays a toast.
	notify(f, tt, core.Toast{Code: "already-in-room"})
	wantText(t, tt, "你已经在好友房间里")

	// The room takes the page's place; a refusal that comes after the page was
	// left is a toast, and the page opened again starts empty.
	back(t, a, tt, "/friend")
	notify(f, tt, core.Toast{Code: "room-full"})
	click(t, tt, "加入房间")
	if got := cells(t, tt); got != "" {
		t.Errorf("the page opened again holds %q", got)
	}
	tt.Advance(5 * time.Second)
	wantNoText(t, tt, "房间已满")
	typeIn(t, tt, "7 位房间号", "0012345")
	f.calls = nil
	clickKey(t, tt, "加入房间")
	wantCalls(t, f, "join 0012345") // the zeros in front are kept
	send(f, tt, room.Snapshot{Room: &protocol.Room{Code: "0012345"}})
	notify(f, tt, core.Navigate{To: core.PageRoom, Arg: "0012345"})
	wantPath(t, a, "/room/0012345")
	send(f, tt, room.Snapshot{})
	notify(f, tt, core.Navigate{To: core.PageFriend})
	back(t, a, tt, "/home")
}

// The clipboard is read when 粘贴房间号 is pressed and not before; the digits in
// it become the number, and 清空 empties the cells. The system's own paste
// replaces the number too.
func TestFriendJoinPaste(t *testing.T) {
	f, _, tt := openFriend(t)
	tt.SetClipboard("房间号 012-3456，快来")
	click(t, tt, "加入房间")
	if got := cells(t, tt); got != "" {
		t.Fatalf("the page read the clipboard by itself: %q", got)
	}
	click(t, tt, "粘贴房间号")
	if got := cells(t, tt); got != "0123456" {
		t.Fatalf("pasted %q", got)
	}
	wantCalls(t, f) // a paste joins nothing
	click(t, tt, "清空")
	if got := cells(t, tt); got != "" {
		t.Fatalf("cleared to %q", got)
	}
	tt.SetClipboard("no number")
	click(t, tt, "粘贴房间号")
	wantText(t, tt, "剪贴板里没有房间号")
	tt.SetClipboard("7 7 7 1 2 3 4 5 6")
	typeIn(t, tt, "7 位房间号", "55")
	tt.Key(ui.Cmd, ui.KeyV)
	tt.Frame()
	if got := cells(t, tt); got != "7771234" {
		t.Fatalf("the system's paste gave %q", got)
	}
	// A digit pressed is the one the next digit replaces.
	box := mustFind(t, tt, "7 位房间号")
	tt.ClickAt(ui.Point{X: box.X + box.W*1.5/7, Y: box.Y + box.H/2})
	tt.Type("0")
	tt.Frame()
	if got := cells(t, tt); got != "7071234" {
		t.Fatalf("replacing a digit gave %q", got)
	}
}

// As the keyboard comes up the saying goes and the pavilion gives way; the
// cells, the refusal and the key that joins stay in what is left of the window,
// at every size. Without room for them all the page scrolls, not shrinks.
func TestJoinKeyboard(t *testing.T) {
	f, _, tt := openFriend(t)
	click(t, tt, "加入房间")
	typeIn(t, tt, "7 位房间号", "5821047")
	clickKey(t, tt, "加入房间")
	notify(f, tt, core.Toast{Code: "room-full"})
	for _, z := range [][2]float32{{320, 548}, {360, 640}, {390, 760}, {412, 800}, {430, 840}, {430, 836}, {340, 600}, {375, 641}} {
		for _, keyboard := range []float32{0, 260, 336} {
			tt.Resize(z[0], z[1])
			tt.SetInsets(0, 0, keyboard, 0)
			tt.Advance(time.Second)
			name := fmt.Sprintf("%v×%v, keyboard %v", z[0], z[1], keyboard)
			end := z[1] - keyboard
			var key ui.Rect
			for _, n := range tt.AccessAll() {
				if n.Role == ui.RoleButton && n.Name == "加入房间" && n.Bounds.Y > key.Y {
					key = n.Bounds
				}
			}
			box, text := mustFind(t, tt, "7 位房间号"), mustFind(t, tt, "房间已满")
			if box.H != 48 || box.X < 0 || box.X+box.W > z[0] || box.Y < theme.RoomBar {
				t.Errorf("%s: the cells at %v", name, box)
			}
			if !(box.Y+box.H <= text.Y && text.Y+text.H <= key.Y && key.Y+key.H <= end+0.5) {
				t.Errorf("%s: cells %v, refusal %v, key %v, in a window ending at %v", name, box, text, key, end)
			}
			if said := tt.HasText("棋逢对手，将遇良才"); said != (keyboard == 0) {
				t.Errorf("%s: the saying shows: %v", name, said)
			}
		}
	}
}

// send publishes a snapshot of any module.
func send(f *fakeCore, tt *ui.Tester, v any) {
	f.l.Snapshot(v)
	tt.Frame()
}
