package view

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	qr "github.com/piglig/go-qr/v2"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/account"
	"github.com/nova-digital-tech/xiaoju-clients/core/lan"
	"github.com/nova-digital-tech/xiaoju-clients/core/online"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/core/room"
	"github.com/nova-digital-tech/xiaoju-clients/platform/mock"
)

const wifiAddr = "192.168.1.8:17890"

// awake counts what keeps the screen on; onScan is the open camera's, nil while it is shut.
var (
	awake  int
	onScan func(string)
)

func init() {
	keepAwake = func() func() { awake++; return func() { awake-- } }
	scan = func(onCode func(string)) (ui.NativeWebView, func(), error) {
		onScan = onCode
		return nil, func() { onScan = nil }, nil
	}
}

func wantWay(t *testing.T, tt *ui.Tester, want string) {
	t.Helper()
	for _, way := range []string{"在线对战", "Wi-Fi 对战"} {
		if on := tt.Checked(way); on != (way == want) {
			t.Fatalf("%s chosen: %v, want %s", way, on, want)
		}
	}
}

func openFriendLocal(t *testing.T) (*fakeCore, *App, *ui.Tester) {
	t.Helper()
	f, a, tt := start(t)
	publish(f, tt, localUser)
	click(t, tt, "好友对战")
	wantPath(t, a, "/friend")
	return f, a, tt
}

// openJoin is on the page that joins a Wi-Fi room; a computer has no scanning.
func openJoin(t *testing.T, phone bool) (*fakeCore, *App, *ui.Tester) {
	t.Helper()
	f, a, tt := openFriendLocal(t)
	a.env.Phone = func() bool { return phone }
	click(t, tt, "加入房间")
	wantPath(t, a, "/wifi")
	if bad := tt.Untracked(); len(bad) > 0 {
		t.Errorf("signals read outside tracking: %v", bad)
	}
	f.calls = nil
	return f, a, tt
}

// A signed-in user starts online, may choose Wi-Fi, and starts online again on
// the next visit; with the server down the page stays online and offers Wi-Fi.
func TestFriendWays(t *testing.T) {
	f, a, tt := openFriend(t)
	wantWay(t, tt, "在线对战")
	click(t, tt, "Wi-Fi 对战")
	wantWay(t, tt, "Wi-Fi 对战")
	wantText(t, tt, "选择象棋或揭棋，等待好友")
	back(t, a, tt, "/home")
	click(t, tt, "好友对战")
	wantWay(t, tt, "在线对战")

	send(f, tt, core.Link{Down: true})
	wantWay(t, tt, "在线对战")
	wantText(t, tt, "暂时无法连接")
	f.calls = nil
	click(t, tt, "创建房间") // cannot be taken now
	wantNoText(t, tt, "棋类")
	wantCalls(t, f)
	click(t, tt, "暂时无法连接，可切换至 Wi-Fi 对战")
	wantWay(t, tt, "Wi-Fi 对战")
	wantNoText(t, tt, "暂时无法连接")
	f.calls = nil
	click(t, tt, "创建房间")
	wantPath(t, a, "/create/wifi")
	wantOrder(t, tt, "Wi-Fi", "—　同一 Wi-Fi 或手机热点　—", "密码")
	back(t, a, tt, "/friend")
	wantWay(t, tt, "Wi-Fi 对战") // the way chosen is kept
}

// A Wi-Fi room needs neither account nor server, and has the client's own times.
func TestWifiCreate(t *testing.T) {
	f, a, tt := openFriendLocal(t)
	click(t, tt, "创建房间")
	wantPath(t, a, "/create/wifi")
	for _, text := range []string{"5 分钟", "15 分钟", "60 秒", "让子设置", "可选，4 位数字"} {
		wantText(t, tt, text)
	}
	click(t, tt, "10 分钟")
	click(t, tt, "30 秒")
	tapHalf(t, tt, "b0")
	f.calls = nil
	// The password is set in a panel of four cells: four digits or none.
	click(t, tt, "设置房间密码")
	wantText(t, tt, "4 位数字，留空表示不设密码")
	typeIn(t, tt, "密码", "a12")
	clickKey(t, tt, "完成")
	wantText(t, tt, "密码是 4 位数字")
	tt.Type("345")
	tt.Frame()
	wantNoText(t, tt, "密码是 4 位数字")
	if box, _ := tt.AccessNamed("密码"); tt.HasText("1234") || strings.Contains(box.Value, "1234") {
		t.Errorf("the password shows, or is read out: %q", box.Value)
	}
	clickKey(t, tt, "完成")
	wantText(t, tt, "已设置")
	wantNoText(t, tt, "可选，4 位数字")
	// Closed any other way, the panel changes nothing.
	click(t, tt, "设置房间密码")
	if err := tt.Focus("密码"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyBackspace)
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	wantText(t, tt, "已设置")
	wantCalls(t, f)
	clickKey(t, tt, "创建房间")
	wantCalls(t, f, "host wifi xiangqi red 600000 30000 [b0] 1234")
	send(f, tt, core.Wifi{Failed: protocol.CodeUnavailable})
	wantText(t, tt, "暂时无法创建房间，请稍后再试")
	wantPath(t, a, "/create/wifi") // with what was chosen
	if !tt.Checked("10 分钟") {
		t.Error("a failure lost the settings")
	}

	// A jieqi room carries no piece chosen for xiangqi, and no password once it is taken away.
	tt.Advance(5 * time.Second) // the toast is gone
	click(t, tt, "揭棋")
	click(t, tt, "设置房间密码")
	if err := tt.Focus("密码"); err != nil {
		t.Fatal(err)
	}
	for range 4 {
		tt.Key(0, ui.KeyBackspace)
	}
	clickKey(t, tt, "完成")
	f.calls = nil
	clickKey(t, tt, "创建房间")
	wantCalls(t, f, "host wifi jieqi red 600000 30000 []")
}

// On a computer the address is typed; what is none is refused at the input, and
// a failure shows there.
func TestWifiJoinTyped(t *testing.T) {
	f, a, tt := openJoin(t, false)
	wantNoText(t, tt, "扫码")
	typeIn(t, tt, "如 192.168.1.8:17890", "8.8.8.8")
	click(t, tt, "加入")
	wantText(t, tt, "请检查地址，例如 192.168.1.8:17890")
	wantCalls(t, f)
	if err := tt.Focus("如 192.168.1.8:17890"); err != nil {
		t.Fatal(err)
	}
	for range len("8.8.8.8") {
		tt.Key(0, ui.KeyBackspace)
	}
	typeIn(t, tt, "如 192.168.1.8:17890", "192。168。1。8：17890")
	wantNoText(t, tt, "请检查地址，例如 192.168.1.8:17890")
	click(t, tt, "加入")
	wantCalls(t, f, "join wifi ["+wifiAddr+"]")
	send(f, tt, core.Wifi{Active: true, Joining: true})
	tt.Advance(time.Second)
	wantText(t, tt, "正在连接房主的设备…")
	click(t, tt, "取消")
	wantCalls(t, f, "join wifi ["+wifiAddr+"]", "cancel wifi")
	send(f, tt, core.Wifi{})
	tt.Advance(time.Second)

	for _, c := range [][2]string{
		{protocol.CodeUnavailable, "没有找到房间。请确认两台设备连着同一个 Wi-Fi，房间也还开着"},
		{protocol.CodeRoomFull, "房间已满"},
		{protocol.CodeUnsupportedVersion, "请都更新到最新版本，再来对弈。"},
	} {
		click(t, tt, "加入") // the address is kept
		send(f, tt, core.Wifi{Active: true, Joining: true})
		send(f, tt, core.Wifi{Failed: c[0]})
		tt.Advance(time.Second)
		wantText(t, tt, c[1])
	}
	click(t, tt, "知道了")
	wantNoText(t, tt, "请都更新到最新版本，再来对弈。")

	// Leaving the page gives up.
	f.calls = nil
	back(t, a, tt, "/friend")
	wantCalls(t, f, "cancel wifi")
}

// A phone scans first. Another code is told apart; after a failure the camera is
// off until asked for again, and it goes with the page.
func TestWifiJoinScanned(t *testing.T) {
	f, a, tt := openJoin(t, true)
	see := func(text string) {
		t.Helper()
		if onScan == nil {
			t.Fatal("the camera is off")
		}
		onScan(text)
		tt.Frame()
		tt.Advance(time.Second)
	}
	see("https://example.com")
	wantText(t, tt, "这不是房间的二维码")
	wantCalls(t, f)
	if onScan != nil {
		t.Fatal("the camera is on beside the failure")
	}
	click(t, tt, "重新扫码")
	see("10.0.0.5:17890," + wifiAddr + "#0123")
	wantCalls(t, f, "join wifi [10.0.0.5:17890 "+wifiAddr+"] 0123")
	send(f, tt, core.Wifi{Active: true, Joining: true})
	tt.Advance(time.Second)
	if onScan != nil {
		t.Fatal("the camera is on while the host is looked for")
	}
	send(f, tt, core.Wifi{Failed: protocol.CodeUnavailable})
	tt.Advance(time.Second)
	click(t, tt, "输入地址")
	wantNoText(t, tt, "没有找到房间。请确认两台设备连着同一个 Wi-Fi，房间也还开着")
	click(t, tt, "扫码")
	if onScan == nil {
		t.Fatal("the camera is off")
	}
	back(t, a, tt, "/friend")
	if onScan != nil {
		t.Fatal("the camera is on after the page was left")
	}
}

func wifiRoom(guest *protocol.RoomGuest, host bool) room.Snapshot {
	r := aRoom(guest)
	r.Code = lan.RoomCode
	return room.Snapshot{Room: r, Host: host}
}

// The host's room has the invitation in place of a number: a QR code a camera
// reads and the address, or that there is no Wi-Fi. The screen stays on.
func TestWifiRoom(t *testing.T) {
	awake = 0 // other tests end with a room open
	f, a, tt := openRoom(t, wifiRoom(nil, true))
	wantNoText(t, tt, "房间号")
	send(f, tt, core.Wifi{Active: true})
	if awake != 1 {
		t.Fatalf("kept awake %d times", awake)
	}
	wantOrder(t, tt, "Wi-Fi 房间", "等待好友加入", "点「邀请好友」，请好友扫码或输入地址")
	click(t, tt, "邀请好友")
	wantText(t, tt, "尚未连接 Wi-Fi")
	send(f, tt, core.Wifi{Active: true, Addrs: []string{wifiAddr, "10.0.0.5:17890"}})
	tt.Advance(time.Second)
	wantText(t, tt, wifiAddr+"\n10.0.0.5:17890")
	r, ok := tt.Find("房间二维码")
	if !ok {
		t.Fatal("no QR code")
	}
	got, err := qr.Decode(tt.Image())
	if err != nil || got.Text != wifiAddr+",10.0.0.5:17890" {
		t.Fatalf("the code at %v reads %+v, %v", r, got, err)
	}
	send(f, tt, core.Wifi{Active: true, Addrs: []string{wifiAddr, "10.0.0.5:17890"}, Password: "0123"})
	tt.Advance(time.Second)
	wantText(t, tt, "密码 0123")
	if got, err := qr.Decode(tt.Image()); err != nil || got.Text != wifiAddr+",10.0.0.5:17890#0123" {
		t.Fatalf("the code reads %+v, %v", got, err)
	}
	click(t, tt, "复制地址") // without the password
	if got := lan.Addrs(tt.Clipboard()); !slices.Equal(got, []string{wifiAddr, "10.0.0.5:17890"}) {
		t.Fatalf("copied %q", tt.Clipboard())
	}
	send(f, tt, wifiRoom(&roomGuest, true))
	tt.Advance(time.Second)
	wantNoText(t, tt, "邀请好友", "等待好友加入")
	wantOrder(t, tt, "棋友123456", "房主", "松风", "棋友 · 未准备")
	f.calls = nil
	tt.Key(0, ui.KeyBack)
	tt.Advance(time.Second)
	wantText(t, tt, "好友会一并离开这个房间。")
	click(t, tt, "取消")
	wantCalls(t, f)
	wantPath(t, a, "/room/wifi")
	send(f, tt, core.Wifi{Failed: protocol.CodeUnavailable})
	if awake != 0 {
		t.Fatal("still kept awake")
	}
}

func wifiGame() online.Snapshot {
	g := onlineGame()
	g.Mode, g.RoomCode = "friend", lan.RoomCode
	return g
}

// openWifiGame shows a Wi-Fi game to its host or to the one invited.
func openWifiGame(t *testing.T, host bool) (*fakeCore, *App, *ui.Tester) {
	t.Helper()
	f, a, tt := start(t)
	publish(f, tt, localUser)
	send(f, tt, wifiRoom(&roomGuest, host))
	send(f, tt, core.Wifi{Active: true})
	t.Cleanup(func() { f.l.Snapshot(core.Wifi{}); tt.Frame() })
	notify(f, tt, core.Navigate{To: core.PageFriend})
	publishOnline(f, tt, wifiGame())
	notify(f, tt, core.Navigate{To: core.PageGame, Arg: "g1"})
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read untracked: %v", u)
	}
	f.calls = nil
	return f, a, tt
}

// No chat, no ranks and no player card.
func TestWifiGame(t *testing.T) {
	for _, size := range [][2]float32{{360, 740}, {1280, 800}} {
		_, _, tt := openWifiGame(t, true)
		tt.Resize(size[0], size[1])
		tt.Advance(time.Second)
		wantText(t, tt, "象棋 · Wi-Fi")
		wantText(t, tt, "房主")
		wantText(t, tt, "好友")
		for _, label := range tt.Texts() {
			if strings.Contains(label, "聊天") || strings.Contains(label, "未定级") || strings.Contains(label, "资料") {
				t.Errorf("%v shows %q", size, label)
			}
		}
	}
}

// The host waits for the friend: leaving opens the same dialog and never asks to
// resign, and 退出 leaves it to the core.
func TestWifiFriendAway(t *testing.T) {
	f, a, tt := openWifiGame(t, true)
	g := wifiGame()
	g.Online[rules.Black] = false
	g.ForfeitAt[rules.Black] = a.window.Now().Add(48 * time.Second).UnixMilli()
	publishOnline(f, tt, g)
	wantText(t, tt, "好友的连接断开了")
	wantText(t, tt, "剩余 48 秒")
	click(t, tt, "继续等待")
	wantNoText(t, tt, "好友的连接断开了")
	tt.Key(0, ui.KeyBack)
	tt.Advance(time.Second)
	wantNoText(t, tt, "确定退出棋局？")
	wantText(t, tt, "好友的连接断开了")
	wantCalls(t, f)
	click(t, tt, "退出")
	wantCalls(t, f, "online leave")

	// Back in time: the wait ends by itself.
	f, a, tt = openWifiGame(t, true)
	g.ForfeitAt[rules.Black] = a.window.Now().Add(48 * time.Second).UnixMilli()
	publishOnline(f, tt, g)
	publishOnline(f, tt, wifiGame())
	wantNoText(t, tt, "好友的连接断开了")
}

// The friend waits for the host; a game that ended void says so, without a result
// or a second word about the connection.
func TestWifiHostAway(t *testing.T) {
	f, a, tt := openWifiGame(t, false)
	g := wifiGame()
	g.Reconnecting = true
	publishOnline(f, tt, g)
	wantText(t, tt, "房主的连接断开了")
	g.Reconnecting, g.Over = false, true
	g.Result = online.Result{Drawn: true, Reason: protocol.ReasonVoid}
	publishOnline(f, tt, g)
	send(f, tt, room.Snapshot{})
	send(f, tt, core.Wifi{Failed: protocol.CodeUnavailable})
	tt.Advance(3 * time.Second)
	wantNoText(t, tt, "房主的连接断开了")
	wantNoText(t, tt, "与房主的连接断开了")
	wantText(t, tt, "本局作废")
	wantNoText(t, tt, "再来一局")
	click(t, tt, "知道了")
	wantCalls(t, f, "online leave")
	wantPath(t, a, "/friend")

	// Leaving instead of waiting: straight to the friend page.
	f, a, tt = openWifiGame(t, false)
	g = wifiGame()
	g.Reconnecting = true
	publishOnline(f, tt, g)
	click(t, tt, "退出")
	wantCalls(t, f, "online leave")
	wantPath(t, a, "/friend")
}

// wifiSide is a whole app: the pages over the real core.
type wifiSide struct {
	c  *core.Core
	a  *App
	tt *ui.Tester
}

type wifiPlay struct {
	t     *testing.T
	net   *mock.Network
	clock *mock.Clock
	sides [2]*wifiSide // the host and the friend
}

func (p *wifiPlay) wait(d time.Duration) {
	for ; d >= 0; d -= time.Second {
		if d > 0 {
			p.clock.Advance(time.Second)
		}
		for range 12 {
			p.sides[0].c.Sync()
			p.sides[1].c.Sync()
		}
		for _, s := range p.sides {
			s.tt.Frame()
			if d > 0 {
				s.tt.Advance(time.Second)
			}
		}
	}
}

func (p *wifiPlay) click(side int, label string) {
	p.t.Helper()
	if err := p.sides[side].tt.Click(label); err != nil {
		p.t.Fatalf("side %d: %v; the window shows %q", side, err, p.sides[side].tt.Texts())
	}
	p.wait(time.Second)
}

func (p *wifiPlay) want(side int, path string, texts ...string) {
	p.t.Helper()
	wantPath(p.t, p.sides[side].a, path)
	for _, text := range texts {
		wantText(p.t, p.sides[side].tt, text)
	}
}

func newWifiPlay(t *testing.T) *wifiPlay {
	var now time.Time
	probe := ui.NewTester(func() { now = ui.Current().Now() }, 10, 10)
	probe.Close()
	p := &wifiPlay{t: t, net: mock.NewNetwork(), clock: mock.NewClock(now)}
	for i, name := range []string{"松风", "竹影"} {
		c := core.New(core.Platform{Storage: mock.NewStorage(), Secure: mock.NewSecureStorage(), Clock: p.clock,
			Socket: p.net, Listen: p.net, Nearby: p.net, Login: mock.NewLogin(), App: mock.App{}, URL: "ws://test/ws"})
		t.Cleanup(c.Close)
		a := New(c)
		tt := ui.NewTester(a.View, 360, 740)
		t.Cleanup(tt.Close)
		tt.SetLocale("zh-Hans")
		a.env.Phone = func() bool { return true }
		c.SetLocalProfile(name, "m")
		p.sides[i] = &wifiSide{c, a, tt}
	}
	p.wait(time.Second)
	for _, s := range p.sides {
		s.a.navigate(core.Navigate{To: core.PageHome})
		s.a.env.Open(core.PageFriend, "")
	}
	p.wait(time.Second)
	return p
}

// begin opens a room on one device, joins it from the other by its QR code or from the list, and
// starts a game.
func (p *wifiPlay) begin(scanned bool) {
	p.t.Helper()
	p.click(0, "创建房间")
	clickKey(p.t, p.sides[0].tt, "创建房间")
	p.wait(time.Second)
	p.want(0, "/room/wifi", "等待好友加入")
	p.click(0, "邀请好友")
	img, err := qr.Decode(p.sides[0].tt.Image())
	if err != nil {
		p.t.Fatal(err)
	}
	p.click(1, "加入房间")
	p.want(1, "/nearby", "松风", "象棋 · 5 分钟 · 步时 不限")
	if scanned {
		p.click(1, "扫码或输入地址")
		onScan(img.Text)
	} else {
		p.click(1, "加入松风的房间")
	}
	p.wait(time.Second)
	p.want(1, "/room/wifi", "棋友 · 未准备", "松风")
	p.want(0, "/room/wifi", "棋友 · 未准备", "竹影")
	p.click(1, "准备")
	p.click(0, "开始对局")
	for i := range p.sides {
		if path := ui.Untrack(p.sides[i].a.Router.Path); !strings.HasPrefix(path, "/game/") {
			p.t.Fatalf("side %d on %s", i, path)
		}
		p.want(i, ui.Untrack(p.sides[i].a.Router.Path), "象棋 · Wi-Fi", "松风", "竹影")
	}
}

// Two apps play over a fake local network from the friend page to the result, back
// in the room to a second game that a lost connection makes void.
func TestWifiPlay(t *testing.T) {
	p := newWifiPlay(t)
	p.begin(true)
	p.click(1, "棋局菜单")
	p.click(1, "认输")
	p.click(1, "确认认输")
	p.wait(4 * time.Second)
	for i := range p.sides {
		p.want(i, ui.Untrack(p.sides[i].a.Router.Path), "再来一局")
	}
	p.click(0, "再来一局")
	p.click(1, "再来一局")
	p.want(0, "/room/wifi")
	p.want(1, "/room/wifi")
	p.click(1, "准备")
	p.click(0, "开始对局")

	p.net.SetDown(true)
	p.wait(2 * time.Second)
	p.want(0, ui.Untrack(p.sides[0].a.Router.Path), "好友的连接断开了")
	p.want(1, ui.Untrack(p.sides[1].a.Router.Path), "房主的连接断开了")
	p.net.SetDown(false)
	p.wait(5 * time.Second)
	wantNoText(t, p.sides[0].tt, "好友的连接断开了")
	wantNoText(t, p.sides[1].tt, "房主的连接断开了")
	p.net.SetDown(true)
	p.wait(62 * time.Second)
	for i := range p.sides {
		p.want(i, ui.Untrack(p.sides[i].a.Router.Path), "本局作废")
		p.click(i, "知道了")
	}
	p.want(0, "/room/wifi")
	p.want(1, "/friend")
}

// Leaving while the connection is lost: the host goes back to the room, the friend
// to the friend page.
func TestWifiLeaveWhileAway(t *testing.T) {
	p := newWifiPlay(t)
	p.begin(false)
	p.net.SetDown(true)
	p.wait(2 * time.Second)
	p.click(0, "退出")
	p.click(1, "退出")
	p.want(0, "/room/wifi")
	p.want(1, "/friend")
	wantNoText(t, p.sides[0].tt, "本局作废")
	wantNoText(t, p.sides[1].tt, "本局作废")
}

// The pages fit their windows in every language.
func TestWifiLayout(t *testing.T) {
	for _, lang := range []string{"zh-Hans", "zh-Hant", "en"} {
		for _, size := range [][2]float32{{320, 568}, {390, 844}} {
			t.Run(fmt.Sprintf("%s-%v", lang, size[0]), func(t *testing.T) {
				f, a, tt := start(t)
				tt.SetLocale(lang)
				tt.Resize(size[0], size[1])
				check := func(state string) {
					t.Helper()
					tt.Frame()
					tt.Advance(time.Second)
					for _, label := range tt.Texts() {
						if r, ok := tt.Find(label); ok && (r.X < 0 || r.X+r.W > size[0]+0.5) {
							t.Errorf("%s: %q at %v is out of the window", state, label, r)
						}
					}
				}
				publish(f, tt, account.Snapshot{Local: account.Local{Agreed: true}})
				check("guide")
				publish(f, tt, localUser)
				notify(f, tt, core.Navigate{To: core.PageHome})
				check("home")
				a.env.Phone = func() bool { return true }
				send(f, tt, core.Nearby{Can: true})
				notify(f, tt, core.Navigate{To: core.PageFriend})
				check("friend")
				click(t, tt, map[string]string{"zh-Hans": "创建房间", "zh-Hant": "創建房間", "en": "Create a room"}[lang])
				check("create")
				tt.Key(0, ui.KeyBack)
				tt.Advance(time.Second)
				a.env.Open(core.PageNearby, "")
				check("nearby-none")
				send(f, tt, core.Nearby{Can: true, Denied: true})
				check("nearby-denied")
				send(f, tt, core.Nearby{Can: true, Rooms: nearbyCards()})
				check("nearby")
				click(t, tt, map[string]string{"zh-Hans": "加入松风的房间", "zh-Hant": "加入松风的房間", "en": "Join 松风's room"}[lang])
				check("password")
				a.env.Router.Back()
				tt.Advance(time.Second)
				a.env.Open(core.PageJoinWifi, "")
				check("scan")
				a.env.Router.Back()
				tt.Advance(time.Second)
				a.env.Phone = func() bool { return false }
				a.env.Open(core.PageJoinWifi, "")
				check("type")
				send(f, tt, wifiRoom(nil, true))
				notify(f, tt, core.Navigate{To: core.PageRoom, Arg: lan.RoomCode})
				send(f, tt, core.Wifi{Active: true, Addrs: []string{wifiAddr}, Password: "0123"})
				check("room")
				click(t, tt, map[string]string{"zh-Hans": "邀请好友", "zh-Hant": "邀請好友", "en": "Invite a friend"}[lang])
				check("invite")
				send(f, tt, wifiRoom(&roomGuest, true))
				check("seated")
				g := wifiGame()
				publishOnline(f, tt, g)
				notify(f, tt, core.Navigate{To: core.PageGame, Arg: "g1"})
				check("game")
				g.ForfeitAt[rules.Black] = a.window.Now().Add(48 * time.Second).UnixMilli()
				publishOnline(f, tt, g)
				check("away")
				g.Over, g.Result = true, online.Result{Drawn: true, Reason: protocol.ReasonVoid}
				publishOnline(f, tt, g)
				check("void")
				send(f, tt, core.Wifi{})
			})
		}
	}
}

func nearbyCards() []lan.Card {
	card := func(id, name, avatar, game string, base, move int64, state int) lan.Card {
		return lan.Card{ID: id, Host: lan.Profile{Name: name, Avatar: avatar}, Full: state > 0, Playing: state > 1, Addrs: []string{wifiAddr},
			Settings: protocol.RoomSettings{Game: game, HostSide: "red", BaseMs: base, MoveLimitMs: move, Handicap: []string{}}}
	}
	first := card("1", "松风", "m", "xiangqi", 600000, 60000, 0)
	first.Settings.Handicap = []string{"b0", "h0"}
	first.Locked, first.Away = true, true
	return []lan.Card{first, card("2", "山月", "f", "jieqi", 900000, 0, 1), card("3", "阿七", "", "xiangqi", 300000, 30000, 2)}
}

// The list fills by itself; a room is joined from it, a taken one says so, and a
// room not listed by its address. The search goes with the page.
func TestNearbyRooms(t *testing.T) {
	f, a, tt := openFriendLocal(t)
	a.env.Phone = func() bool { return true }
	wantText(t, tt, "扫码或输入地址") // where rooms cannot be looked for
	send(f, tt, core.Nearby{Can: true})
	wantText(t, tt, "查找附近房间，或扫码加入")
	f.calls = nil
	click(t, tt, "加入房间")
	wantPath(t, a, "/nearby")
	wantCalls(t, f, "look nearby")
	if bad := tt.Untracked(); len(bad) > 0 {
		t.Errorf("signals read outside tracking: %v", bad)
	}
	wantText(t, tt, "附近还没有房间")
	send(f, tt, core.Nearby{Can: true, Denied: true})
	wantText(t, tt, "需要「本地网络」权限")
	send(f, tt, core.Nearby{Can: true, Rooms: nearbyCards()})
	wantNoText(t, tt, "附近还没有房间")
	wantText(t, tt, "象棋 · 10 分钟 · 步时 60 秒")
	wantOrder(t, tt, "松风", "有密码", "象棋 · 10 分钟 · 步时 60 秒", "让 2 子 · 房主暂时离开")
	wantText(t, tt, "已满")
	wantText(t, tt, "对局中")
	if hasLabel(tt, "加入山月的房间") || hasLabel(tt, "加入阿七的房间") {
		t.Error("a room that is full, or whose game is on, can be joined")
	}
	f.calls = nil
	click(t, tt, "加入松风的房间") // asks for the password first
	wantText(t, tt, "输入房间密码")
	wantText(t, tt, "向房主索取 4 位数字密码")
	wantCalls(t, f)
	typeIn(t, tt, "密码", "12")
	clickKey(t, tt, "加入房间")
	wantText(t, tt, "密码是 4 位数字")
	wantCalls(t, f)
	tt.Type("3456")
	if tt.HasText("1234") {
		t.Error("the password shows in the cells")
	}
	// Closing the panel gives up, on the page as it was; the room asks again.
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	wantCalls(t, f)
	wantPath(t, a, "/nearby")
	click(t, tt, "加入松风的房间")
	typeIn(t, tt, "密码", "1234")
	clickKey(t, tt, "加入房间")
	wantCalls(t, f, "join wifi ["+wifiAddr+"] 1234 wait")
	send(f, tt, core.Wifi{Active: true, Joining: true, Waiting: true})
	wantText(t, tt, "等房主回来…")
	for _, c := range [][2]string{{protocol.CodeWrongPassword, "密码不对，请再试一次"}, {protocol.CodePasswordLock, "输错次数太多，请 30 秒后再试"}} {
		send(f, tt, core.Wifi{Failed: c[0]})
		tt.Advance(time.Second)
		wantText(t, tt, c[1])
		typeIn(t, tt, "密码", "9999")
		tt.Frame()
		wantNoText(t, tt, c[1])
		clickKey(t, tt, "加入房间")
	}
	send(f, tt, core.Wifi{Active: true, Joining: true})
	wantText(t, tt, "正在连接房主的设备…")
	send(f, tt, core.Wifi{Failed: protocol.CodeRoomFull})
	tt.Advance(time.Second)
	wantText(t, tt, "房间已满")
	f.calls = nil
	click(t, tt, "扫码或输入地址")
	wantPath(t, a, "/wifi")
	if !slices.Contains(f.calls, "stop nearby") {
		t.Errorf("still looking: %q", f.calls)
	}
	f.calls = nil
	back(t, a, tt, "/nearby")
	if !slices.Contains(f.calls, "look nearby") {
		t.Errorf("not looking again: %q", f.calls)
	}
	send(f, tt, core.Nearby{Can: true})
	click(t, tt, "由我创建房间")
	wantPath(t, a, "/create/wifi")
	if !slices.Contains(f.calls, "stop nearby") {
		t.Errorf("still looking under the page that creates: %q", f.calls)
	}
	clickKey(t, tt, "创建房间")
	if got := f.calls[len(f.calls)-1]; !strings.HasPrefix(got, "host wifi ") {
		t.Errorf("calls %q", f.calls)
	}
}

// openDenied is the list of nearby rooms with the local network refused, on a
// system whose page of settings is at url ("" for a system without one).
func openDenied(t *testing.T, url string) (*fakeCore, *App, *ui.Tester) {
	t.Helper()
	old := networkSettings
	networkSettings = url
	t.Cleanup(func() { networkSettings = old })
	f, a, tt := openFriendLocal(t)
	wantCalls(t, f) // opening the page of ways asks for nothing
	send(f, tt, core.Nearby{Can: true})
	click(t, tt, "加入房间")
	wantPath(t, a, "/nearby")
	send(f, tt, core.Nearby{Can: true, Denied: true})
	wantText(t, tt, "需要「本地网络」权限")
	wantText(t, tt, "允许后才能找到身边的好友，\n对局只在两台设备之间进行")
	f.calls = nil
	return f, a, tt
}

// With the local network refused the page says why and 去设置 opens the system's
// page; back in the app the search starts again, and finds rooms once allowed.
// The address can be typed all along.
func TestNearbyDenied(t *testing.T) {
	const url = "app-settings://"
	f, a, tt := openDenied(t, url)
	wantNoText(t, tt, "请在系统设置里允许使用本地网络")
	if r, ok := tt.Find("去设置"); !ok || r.Y+r.H > 740 {
		t.Fatalf("去设置 at %v", r)
	}
	click(t, tt, "去设置")
	if got := tt.OpenedURLs(); len(got) != 1 || got[0] != url {
		t.Fatalf("opened %q", got)
	}
	wantCalls(t, f) // nothing more until the user is back
	tt.SetWindowActive(false)
	tt.Frame()
	tt.SetWindowActive(true)
	tt.Frame()
	wantCalls(t, f, "stop nearby", "look nearby")
	wantText(t, tt, "去设置") // still refused, as far as is known
	send(f, tt, core.Nearby{Can: true, Rooms: nearbyCards()})
	wantNoText(t, tt, "需要「本地网络」权限", "去设置")
	wantText(t, tt, "松风")
	// Allowed: coming back to the window asks for nothing more.
	f.calls = nil
	tt.SetWindowActive(false)
	tt.Frame()
	tt.SetWindowActive(true)
	tt.Frame()
	wantCalls(t, f)

	send(f, tt, core.Nearby{Can: true, Denied: true})
	click(t, tt, "扫码或输入地址")
	wantPath(t, a, "/wifi")
}

// A system with no page to open gets the way there in words, and no key.
func TestNearbyDeniedNoSettings(t *testing.T) {
	_, a, tt := openDenied(t, "")
	wantText(t, tt, "请在系统设置里允许使用本地网络")
	if tt.HasText("去设置") {
		t.Error("去设置 with no page to open")
	}
	click(t, tt, "扫码或输入地址")
	wantPath(t, a, "/wifi")
}

// The address of the system's page is one MyGo opens: it refuses a URL with
// nothing after the colon, and then the key does nothing.
func TestNetworkSettingsOpens(t *testing.T) {
	for _, url := range settingsPages {
		_, _, tt := openDenied(t, url)
		click(t, tt, "去设置")
		if got := tt.OpenedURLs(); len(got) != 1 || got[0] != url {
			t.Errorf("%s: opened %q", url, got)
		}
	}
}

// A listed room nobody answers for is said to be gone, in the words for a room
// that is no more; the core takes it off the list.
func TestNearbyRoomGone(t *testing.T) {
	f, a, tt := openFriendLocal(t)
	send(f, tt, core.Nearby{Can: true})
	click(t, tt, "加入房间")
	wantPath(t, a, "/nearby")
	cards := nearbyCards()
	cards[0].Locked, cards[0].Away = false, false
	send(f, tt, core.Nearby{Can: true, Rooms: cards})
	click(t, tt, "加入松风的房间")
	send(f, tt, core.Wifi{Active: true, Joining: true})
	send(f, tt, core.Wifi{Failed: protocol.CodeUnavailable})
	tt.Advance(time.Second)
	wantText(t, tt, "房间不存在或已解散")
	wantNoText(t, tt, "没有找到房间。请确认两台设备连着同一个 Wi-Fi，房间也还开着")
	send(f, tt, core.Nearby{Can: true, Rooms: cards[1:]})
	wantNoText(t, tt, "松风")
	wantPath(t, a, "/nearby")
}
