package view

import (
	"fmt"
	"testing"
	"time"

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

// The host sees the number, the rules and an empty seat; copies the number;
// can start only once the guest sat down and got ready.
func TestRoomHost(t *testing.T) {
	f, _, tt := openRoom(t, room.Snapshot{Room: aRoom(nil), Host: true})
	wantOrder(t, tt, "房间号", "1234567", "复制", "象棋 · 房主执黑 · 10 分钟 · 步时 30 秒 · 让 2 子", "棋友123456", "房主 · 执黑", "等待好友加入", "开始对局")
	click(t, tt, "复制")
	if got := tt.Clipboard(); got != "1234567" {
		t.Errorf("clipboard %q", got)
	}
	wantText(t, tt, "房间号已复制")

	click(t, tt, "开始对局")
	wantCalls(t, f)
	g := roomGuest
	send(f, tt, room.Snapshot{Room: aRoom(&g), Host: true})
	wantOrder(t, tt, "棋友123456", "松风", "受邀棋手 · 执红", "未准备")
	click(t, tt, "开始对局")
	wantCalls(t, f)
	g.Ready = true
	send(f, tt, room.Snapshot{Room: aRoom(&g), Host: true})
	wantText(t, tt, "已准备")
	wantNoText(t, tt, "未准备")
	send(f, tt, room.Snapshot{Room: aRoom(&g), Host: true, Busy: true})
	click(t, tt, "开始对局")
	wantCalls(t, f)
	send(f, tt, room.Snapshot{Room: aRoom(&g), Host: true})
	click(t, tt, "开始对局")
	wantCalls(t, f, "start room")
}

// The host changes the settings from 管理, starting from the room's; the room
// shows what the server sends back.
func TestRoomEdit(t *testing.T) {
	f, _, tt := openRoom(t, room.Snapshot{Room: aRoom(nil), Host: true})
	click(t, tt, "管理")
	click(t, tt, "修改设置")
	wantText(t, tt, "· 已让 2 子")
	click(t, tt, "保存")
	wantCalls(t, f, "update xiangqi black 600000 30000 [b0 h2]")
	wantNoText(t, tt, "让子设置")

	f.calls = nil
	click(t, tt, "管理")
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
	wantText(t, tt, "房主 · 执红")
}

// Dissolving asks first, from 管理 or Back; the core then shows the friend page.
func TestRoomDissolve(t *testing.T) {
	f, a, tt := openRoom(t, room.Snapshot{Room: aRoom(nil), Host: true})
	tt.Key(0, ui.KeyBack)
	tt.Advance(time.Second)
	wantText(t, tt, "解散这个房间？")
	click(t, tt, "取消")
	wantCalls(t, f)
	wantPath(t, a, "/room/1234567")

	click(t, tt, "管理")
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
	wantOrder(t, tt, "棋友123456", "受邀棋手 · 执红", "未准备", "小橘", "房主 · 执黑", "准备")
	wantNoText(t, tt, "管理")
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
	wantOrder(t, tt, "棋友123456", "松风", "未准备", "开始对局")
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

// The room page is whole in every window from 320×548 up, in each language and
// each state of an online and of a Wi-Fi room: nothing scrolls, the saying is
// clear of the keys, 邀请 stays in its seat and a long nickname in its own. In
// the lowest window the plaque is where the draft has it, at 46.
func TestRoomFitsTheWindow(t *testing.T) {
	long := roomGuest
	long.Player.Name, long.Ready = "春风又绿江南岸Player20261227", true
	mixed := roomGuest
	mixed.Player.Name = "Ann小橘の棋123"
	texts := map[string]map[string]string{
		"zh-Hans": {"saying": "棋谚", "invite": "邀请", "wait": "等待好友加入", "inviteKey": "邀请好友", "start": "开始对局", "ready": "准备", "cancel": "取消准备", "code": "房间号", "open": "房间已开，静候好友", "in": "好友已入座", "you": "你已入座", "waitHost": "等待房主开始"},
		"en":      {"saying": "Chess proverb", "invite": "Invite", "wait": "Waiting for a friend", "inviteKey": "Invite a friend", "start": "Start", "ready": "Ready", "cancel": "Not ready", "code": "Room number", "open": "The room is open", "in": "Your friend is seated", "you": "You are seated", "waitHost": "Waiting for the host to start"},
		"zh-Hant": {"saying": "棋諺", "invite": "邀請", "wait": "等待好友加入", "inviteKey": "邀請好友", "start": "開始對局", "ready": "準備", "cancel": "取消準備", "code": "房間號", "open": "房間已開，靜候好友", "in": "好友已入座", "you": "你已入座", "waitHost": "等待房主開始"},
	}
	for _, c := range []struct {
		name       string
		snap       room.Snapshot
		key, plate string // the first key at the foot, and a text of the plaque
		empty      bool
	}{
		{"host waiting", room.Snapshot{Room: aRoom(nil), Host: true}, "start", "code", true},
		{"host with a guest", room.Snapshot{Room: aRoom(&long), Host: true}, "start", "code", false},
		{"guest", room.Snapshot{Room: aRoom(&mixed)}, "ready", "code", false},
		{"guest ready", room.Snapshot{Room: aRoom(&long)}, "cancel", "code", false},
		{"Wi-Fi host waiting", wifiRoom(nil, true), "inviteKey", "open", true},
		{"Wi-Fi host with a guest", wifiRoom(&long, true), "start", "in", false},
		{"Wi-Fi guest", wifiRoom(&mixed, false), "ready", "you", false},
		{"Wi-Fi guest ready", wifiRoom(&long, false), "cancel", "you", false},
	} {
		f, _, tt := openRoom(t, c.snap)
		wifi := c.snap.Room.Code == lan.RoomCode
		send(f, tt, core.Wifi{Active: wifi})
		for lang, say := range texts {
			tt.SetLocale(lang)
			for _, z := range [][2]float32{{320, 548}, {340, 590}, {360, 640}, {375, 700}, {390, 760}, {412, 800}, {430, 840}} {
				tt.Resize(z[0], z[1])
				tt.Advance(time.Second)
				at := func(what string) ui.Rect {
					r, ok := tt.Find(say[what])
					if !ok {
						t.Fatalf("%s, %s, %v: no %q", c.name, lang, z, say[what])
					}
					return r
				}
				fail := func(format string, args ...any) {
					t.Helper()
					t.Errorf("%s, %s, %v: %s", c.name, lang, z, fmt.Sprintf(format, args...))
				}
				// Find gives a key's text: the key is 44 high around it, 36 a small one.
				saying, key := at("saying"), at(c.key)
				keyTop := key.Y + key.H/2 - 22
				if c.key == "cancel" {
					keyTop = at("waitHost").Y // 等待房主开始 is over the key
				}
				if saying.Y+saying.H > keyTop {
					fail("the saying ends at %v, the foot starts at %v", saying.Y+saying.H, keyTop)
				}
				if key.Y+key.H/2+22 > z[1] {
					fail("the key at %v", key)
				}
				for _, name := range tt.Texts() {
					if r, ok := tt.Find(name); ok && (r.X < 0 || r.X+r.W > z[0] || r.Y < 0 || r.Y+r.H > z[1]) {
						fail("%q at %v is out of the window", name, r)
					}
				}
				if c.empty && wifi {
					// The seat ends a padding under 邀请, and the saying a space under the seat.
					wait, invite := at("wait"), at("invite")
					mid := invite.Y + invite.H/2
					if wait.Y+wait.H > mid-18 || mid+18+16 > saying.Y || invite.X < z[0]/2+24+8 || invite.X+invite.W > z[0]-20-8 {
						fail("邀请 at %v, under %v and over the saying at %v", invite, wait, saying)
					}
				}
				if !c.empty {
					// The long nickname is the guest's: on the left for the guest, on the right for the host.
					if n, ok := tt.Find(long.Player.Name); ok {
						left, right := float32(20+8), z[0]/2-24-8
						if c.snap.Host {
							left, right = z[0]/2+24+8, z[0]-20-8
						}
						if n.X < left-1 || n.X+n.W > right+1 {
							fail("the nickname at %v, its seat has %v to %v", n, left, right)
						}
					}
				}
				// A real scroll moves nothing: the plaque, in the scrolling part, stays.
				before := at(c.plate)
				tt.Scroll(ui.Point{X: z[0] / 2, Y: z[1] / 2}, 0, 200)
				tt.Advance(time.Second)
				if after := at(c.plate); after != before {
					fail("the page scrolls by %v", before.Y-after.Y)
				}
				tt.Scroll(ui.Point{X: z[0] / 2, Y: z[1] / 2}, 0, -200)
				tt.Advance(time.Second)
				if z[1] == 548 {
					// The plaque's first text is under its border and padding.
					if top := at(c.plate).Y; lang == "zh-Hans" && (top < 46+16 || top > 46+16+8) {
						fail("the plaque's text at %v, want the plaque at 46", top)
					}
				}
			}
		}
		tt.SetLocale("zh-Hans")
		f.l.Snapshot(core.Wifi{})
		tt.Frame()
	}

	// A window lower than any phone's still shows everything, by scrolling.
	_, _, tt := openRoom(t, room.Snapshot{Room: aRoom(nil), Host: true})
	tt.Resize(320, 400)
	tt.Advance(time.Second)
	before, _ := tt.Find("房间号")
	tt.Scroll(ui.Point{X: 160, Y: 200}, 0, 400)
	tt.Advance(time.Second)
	after, _ := tt.Find("房间号")
	key, _ := tt.Find("开始对局")
	if last, ok := tt.Find("棋谚"); !ok || after.Y >= before.Y || last.Y+last.H > key.Y+key.H/2-22 {
		t.Errorf("in a low window the page scrolls by %v and the saying ends at %v, the key is at %v", before.Y-after.Y, last, key)
	}
}
