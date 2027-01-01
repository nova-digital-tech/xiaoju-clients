package view

import (
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/account"
	"github.com/nova-digital-tech/xiaoju-clients/core/local"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
)

func ptr[T any](v T) *T { return &v }

// publish sends an account snapshot and lets the page transition end.
func publish(f *fakeCore, tt *ui.Tester, s account.Snapshot) {
	f.l.Snapshot(s)
	tt.Frame()
	tt.Advance(time.Second)
}

func click(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatalf("%v; the window shows %q", err, tt.Texts())
	}
	tt.Advance(time.Second)
}

func typeIn(t *testing.T, tt *ui.Tester, field, text string) {
	t.Helper()
	if err := tt.Focus(field); err != nil {
		t.Fatal(err)
	}
	tt.Type(text)
}

// retype puts text in the place of the nickname.
func retype(t *testing.T, tt *ui.Tester, text string) {
	t.Helper()
	if err := tt.Focus("请输入昵称"); err != nil {
		t.Fatal(err)
	}
	for range 12 {
		tt.Key(0, ui.KeyBackspace)
	}
	tt.Type(text)
}

func wantCalls(t *testing.T, f *fakeCore, want ...string) {
	t.Helper()
	if !slices.Equal(f.calls, want) {
		t.Fatalf("calls %q, want %q", f.calls, want)
	}
}

var (
	// localUser uses the app without an account, newMe has a new one.
	localUser = account.Snapshot{Local: account.Local{Agreed: true, Name: "老棋", Avatar: "k"}}
	newMe     = &protocol.Me{ID: "u1", Number: "K7M3PQ9", Name: "棋友123456", Avatar: ptr("m")}
)

// The start check ends at home, or for a new user at the guide (P01).
func TestStart(t *testing.T) {
	for name, c := range map[string]struct {
		first account.Snapshot
		path  string
	}{
		"a new user":  {account.Snapshot{}, "/guide"},
		"local user":  {localUser, "/home"},
		"session":     {account.Snapshot{State: account.SignedIn, Me: newMe}, "/home"},
		"agreed only": {account.Snapshot{Local: account.Local{Agreed: true}}, "/guide"},
	} {
		t.Run(name, func(t *testing.T) {
			f, a, tt := start(t)
			tt.Frame()
			wantPath(t, a, "/")
			publish(f, tt, c.first)
			wantPath(t, a, c.path)
		})
	}
}

// The guide asks for the agreements before either way on. Without an account
// the nickname and the avatar come next, then home; Back returns to the guide.
func TestGuide(t *testing.T) {
	f, a, tt := start(t)
	publish(f, tt, account.Snapshot{})
	wantOrder(t, tt, "小J对弈", "棋盘已备，请君入座", "登录 / 注册", "棋力测评、在线对弈、保存棋谱", "免注册使用", "人机对战、Wi-Fi 好友对弈", "我已阅读并同意")
	click(t, tt, "免注册使用")
	wantText(t, tt, "请先阅读并同意")
	click(t, tt, "不同意")
	wantCalls(t, f)
	wantPath(t, a, "/guide")
	click(t, tt, "登录 / 注册")
	click(t, tt, "同意并继续")
	wantCalls(t, f, "agree")
	wantPath(t, a, "/login")
	publish(f, tt, account.Snapshot{Local: account.Local{Agreed: true}})

	// Only a log-in that failed says that the server is out of reach.
	click(t, tt, "手机号登录")
	f.l.Notify(core.Toast{Code: "unavailable"})
	tt.Frame()
	wantText(t, tt, "暂时无法连接，可先免注册使用")
	tt.Advance(3 * time.Second)
	click(t, tt, "返回")
	click(t, tt, "返回")
	wantPath(t, a, "/guide")

	click(t, tt, "免注册使用") // agreed already
	wantPath(t, a, "/profile-setup")
	click(t, tt, "返回")
	wantPath(t, a, "/guide")
	click(t, tt, "免注册使用")
	wantOrder(t, tt, "如何称呼你？", "选一个头像，取一个昵称", "男", "女", "棋客", "随机昵称", "资料保存在本机，随时可以修改", "进入首页")
	click(t, tt, "棋客")
	if !tt.Checked("棋客") || tt.Checked("男") {
		t.Error("the avatar pressed is not the one chosen")
	}
	retype(t, tt, "老棋")
	click(t, tt, "进入首页")
	wantCalls(t, f, "agree", "local profile 老棋 k")
	publish(f, tt, localUser)
	wantPath(t, a, "/home")
	wantText(t, tt, "老棋")
	if ui.Untrack(a.Router.CanGoBack) {
		t.Error("the guide lies below the home page")
	}
	if u, d := tt.Untracked(), tt.DisposedMemos(); len(u)+len(d) > 0 {
		t.Errorf("untracked reads %v, disposed memos %v", u, d)
	}
}

// openPhone goes from the guide to the phone page.
func openPhone(t *testing.T) (*fakeCore, *App, *ui.Tester) {
	t.Helper()
	f, a, tt := start(t)
	publish(f, tt, account.Snapshot{Local: account.Local{Agreed: true}})
	click(t, tt, "登录 / 注册")
	click(t, tt, "手机号登录")
	wantPath(t, a, "/login/phone")
	return f, a, tt
}

// A Singapore number has 8 digits and starts with 8 or 9; a number pasted with
// its country code chooses the country.
func TestPhoneCountry(t *testing.T) {
	f, _, tt := openPhone(t)
	click(t, tt, "中国大陆 +86")
	click(t, tt, "新加坡 +65")
	tt.Advance(time.Second)
	typeIn(t, tt, "请输入手机号", "61234567")
	click(t, tt, "获取验证码")
	wantCalls(t, f)             // no mobile number
	typeIn(t, tt, "请输入手机号", "") // the press took the focus
	for range 8 {
		tt.Key(0, ui.KeyBackspace)
	}
	tt.Type("912345678") // one more than fits
	click(t, tt, "获取验证码")
	wantCalls(t, f, "send +6591234567 login")
	f.l.Snapshot(account.Snapshot{Local: account.Local{Agreed: true}, SmsResendAt: time.Unix(1_000_000, 0).Add(60 * time.Second)})
	tt.Frame()
	wantText(t, tt, "验证码已发送至 +65 91****67")

	f, _, tt = openPhone(t)
	typeIn(t, tt, "请输入手机号", "+65 8123 4567")
	click(t, tt, "获取验证码")
	typeIn(t, tt, "6 位验证码", "123456")
	wantCalls(t, f, "send +6581234567 login", "sms +6581234567 123456")
}

func TestPhone(t *testing.T) {
	f, a, tt := openPhone(t)

	click(t, tt, "获取验证码") // no number yet
	wantCalls(t, f)
	typeIn(t, tt, "请输入手机号", "+86 138-0000 1234")
	click(t, tt, "获取验证码")
	wantCalls(t, f, "send +8613800001234 login")

	// The button counts down and takes no press until it ends.
	f.l.Snapshot(account.Snapshot{Local: account.Local{Agreed: true}, SmsResendAt: time.Unix(1_000_000, 0).Add(60 * time.Second)})
	tt.Frame()
	wantText(t, tt, "秒后重发")
	wantText(t, tt, "验证码已发送至 +86 138****1234")
	before := tt.Texts()
	tt.Advance(5 * time.Second)
	if slices.Equal(before, tt.Texts()) {
		t.Error("the countdown stands still")
	}
	tt.Advance(60 * time.Second)
	wantText(t, tt, "获取验证码")

	// The sixth digit logs in.
	typeIn(t, tt, "6 位验证码", "12345")
	wantCalls(t, f, "send +8613800001234 login")
	tt.Type("0")
	wantCalls(t, f, "send +8613800001234 login", "sms +8613800001234 123450")

	// A wrong code shows at the input until it is edited; others are toasts.
	f.l.Notify(core.Toast{Code: "invalid-code"})
	tt.Frame()
	wantText(t, tt, "验证码错误或已过期")
	logIn, _ := tt.AccessByRole(ui.RoleButton, "登录") // the page has the same name
	tt.ClickAt(logIn.Bounds.Center())                // the refused code is not sent again as it is
	wantCalls(t, f, "send +8613800001234 login", "sms +8613800001234 123450")
	tt.Key(0, ui.KeyBackspace)
	if tt.HasText("验证码错误或已过期") {
		t.Error("the error is still shown after an edit")
	}
	// Another number takes no code typed for this one.
	box, _ := tt.AccessNamed("6 位验证码")
	if box.Value != "12345" {
		t.Fatalf("the code box holds %q", box.Value)
	}
	typeIn(t, tt, "请输入手机号", "")
	tt.Key(0, ui.KeyBackspace)
	if box, _ := tt.AccessNamed("6 位验证码"); box.Value != "" {
		t.Errorf("after the number changed the code box holds %q", box.Value)
	}
	tt.Type("4")
	for code, text := range map[string]string{
		"rate-limited": "操作太频繁", "sms-too-fast": "验证码发送太频繁", "provider-unavailable": "登录或短信服务暂时不可用",
		"bad-request": "操作没有成功", "unavailable": "暂时无法连接，可先免注册使用", "client-too-old": "当前版本过旧", "internal": "出了点问题",
	} {
		f.l.Notify(core.Toast{Code: code})
		tt.Frame()
		wantText(t, tt, text)
	}

	// A code refused on one visit is not shown as wrong on the next.
	f.l.Notify(core.Toast{Code: "invalid-code"})
	tt.Frame()
	wantText(t, tt, "验证码错误或已过期")
	tt.Key(0, ui.KeyBack)
	tt.Advance(time.Second)
	wantPath(t, a, "/login")
	click(t, tt, "手机号登录")
	tt.Advance(time.Second)
	wantPath(t, a, "/login/phone")
	if tt.HasText("验证码错误或已过期") {
		t.Error("the error of the earlier visit is shown")
	}
}

func TestProfileSetup(t *testing.T) {
	open := func(t *testing.T) (*fakeCore, *App, *ui.Tester) {
		f, a, tt := start(t)
		f.l.Snapshot(account.Snapshot{State: account.SignedIn, Me: newMe})
		notify(f, tt, core.Navigate{To: core.PageProfileSetup})
		wantPath(t, a, "/profile-setup")
		return f, a, tt
	}
	t.Run("defaults", func(t *testing.T) {
		f, a, tt := open(t)
		click(t, tt, "进入小J对弈")
		wantCalls(t, f)
		wantPath(t, a, "/home")
	})
	t.Run("chosen", func(t *testing.T) {
		f, a, tt := open(t)
		click(t, tt, "更换头像")
		click(t, tt, "女")
		click(t, tt, "清空")
		click(t, tt, "进入小J对弈") // no nickname
		wantCalls(t, f)
		typeIn(t, tt, "请输入昵称", "一二三四五六七八九十一二三") // one more than fits
		wantText(t, tt, "12/12 字")
		click(t, tt, "清空")
		tt.Type("小橘 ") // clearing left the focus in the input
		click(t, tt, "进入小J对弈")
		wantCalls(t, f, "profile 小橘 f")

		// The server refuses it: the page stays, and a second try may pass.
		publish(f, tt, account.Snapshot{State: account.SignedIn, Me: newMe, Busy: true})
		publish(f, tt, account.Snapshot{State: account.SignedIn, Me: newMe})
		wantPath(t, a, "/profile-setup")
		click(t, tt, "进入小J对弈")
		me := &protocol.Me{ID: "u1", Number: "K7M3PQ9", Name: "小橘", Avatar: ptr("f")}
		publish(f, tt, account.Snapshot{State: account.SignedIn, Me: newMe, Busy: true})
		publish(f, tt, account.Snapshot{State: account.SignedIn, Me: me})
		wantPath(t, a, "/home")
		wantText(t, tt, "小橘")
	})
}

// A new account starts with what the user chose on this device, unless its
// avatar came from WeChat or QQ.
func TestProfileSetupFromDevice(t *testing.T) {
	photo := &protocol.Me{ID: "u1", Name: "微信名", Avatar: ptr("https://x/a.jpg")}
	for _, c := range []struct {
		me   *protocol.Me
		note string
		want []string
	}{
		{newMe, "已沿用本机的头像和昵称", []string{"profile 老棋 k"}},
		{photo, "可以稍后在个人资料里修改", nil},
	} {
		f, _, tt := start(t)
		f.l.Snapshot(account.Snapshot{State: account.SignedIn, Me: c.me, Local: localUser.Local})
		notify(f, tt, core.Navigate{To: core.PageProfileSetup})
		wantText(t, tt, c.note)
		click(t, tt, "进入小J对弈")
		wantCalls(t, f, c.want...)
	}
}

func TestHome(t *testing.T) {
	f, a, tt := start(t)
	publish(f, tt, localUser)
	wantText(t, tt, "老棋")
	wantOrder(t, tt, "人机对战立即可用", "登录后可对弈")
	// The draft the core still has of the last account is not this user's.
	send(f, tt, local.DraftSnapshot{Kept: true, Playing: true, Total: 12})
	wantText(t, tt, "开始摆棋")
	wantNoText(t, tt, "继续研究")
	// With the server out of reach the tickets say what still works.
	send(f, tt, core.Link{Down: true})
	wantOrder(t, tt, "可人机对战", "暂时无法连接")
	wantNoText(t, tt, "人机对战立即可用")
	send(f, tt, core.Link{})
	if err := tt.Click("我的棋谱"); err != nil {
		t.Fatal(err)
	}
	// A user without an account is told to log in for the saved games, and nothing is sent.
	tt.Advance(time.Second)
	wantText(t, tt, "棋谱随账号保存，换了设备也能查看")
	wantPath(t, a, "/home")
	if len(f.calls) > 0 {
		t.Fatalf("calls %q", f.calls)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)

	// So for 模拟棋局.
	click(t, tt, "模拟棋局")
	wantText(t, tt, "自由摆棋，推演变化，还可存为棋谱")
	wantPath(t, a, "/home")
	wantCalls(t, f)
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)

	// Xiangqi leads to a game against the computer at the level chosen.
	click(t, tt, "象棋")
	click(t, tt, "人机对战")
	for _, level := range []string{"入门", "初级", "中级", "高级"} {
		wantText(t, tt, level)
		if checked := tt.Checked(level); checked != (level == "入门") {
			t.Errorf("level %s: chosen %v", level, checked)
		}
	}
	click(t, tt, "中级")
	click(t, tt, "开始对局")
	wantCalls(t, f, "start medium")
	wantPath(t, a, "/game/computer")
	tt.Key(0, ui.KeyBack) // no game has come from the core
	tt.Advance(time.Second)
	wantPath(t, a, "/xiangqi")
	click(t, tt, "返回")
	wantPath(t, a, "/home")

	// The user may log in from here, or come back.
	click(t, tt, "登录 / 注册")
	wantPath(t, a, "/login")
	click(t, tt, "返回")
	wantPath(t, a, "/home")
	click(t, tt, "登录 / 注册")
	click(t, tt, "手机号登录")
	publish(f, tt, account.Snapshot{State: account.SignedIn, Me: newMe})
	notify(f, tt, core.Navigate{To: core.PageHome})
	wantPath(t, a, "/home")
	if a.Router.CanGoBack() {
		t.Error("a log-in page lies below the home page")
	}
	wantText(t, tt, "未定级")
	if tt.HasText("人机对战立即可用") || tt.HasText("登录后可对弈") {
		t.Error("an account is told to log in")
	}
}

// openMenu opens the account menu with a tap on the avatar.
func openMenu(t *testing.T, tt *ui.Tester) {
	t.Helper()
	click(t, tt, "账户")
}

func wantNoText(t *testing.T, tt *ui.Tester, texts ...string) {
	t.Helper()
	for _, text := range texts {
		if tt.HasText(text) {
			t.Errorf("the window shows %q", text)
		}
	}
}

// Every entry of the menu leads to its page and Back to the home page.
// Under the name the home page shows the rank in each game, 未定级 before one;
// without an account there is no such line.
func TestHomeRanks(t *testing.T) {
	f, _, tt := start(t)
	level := 3
	me := *newMe
	me.Ratings.Xiangqi.Level = &level
	publish(f, tt, account.Snapshot{State: account.SignedIn, Me: &me})
	for _, want := range []string{"象", "童生·拔萃", "揭", "观棋不语，落子无悔"} {
		wantText(t, tt, want)
	}
	if n := strings.Count(strings.Join(tt.Texts(), "\n"), "未定级"); n != 3 {
		t.Errorf("未定级 shows %d times, want 3: the jieqi rank and the two cards; the window shows %q", n, tt.Texts())
	}
	publish(f, tt, localUser)
	wantNoText(t, tt, "童生·拔萃", "未定级")
}

func TestAccountMenu(t *testing.T) {
	f, a, tt := start(t)
	publish(f, tt, account.Snapshot{State: account.SignedIn, Me: newMe})
	for entry, path := range map[string]string{"个人资料": "/profile", "账号绑定与安全": "/bindings", "系统设置": "/settings"} {
		openMenu(t, tt)
		wantText(t, tt, "编号 XJ K7M 3PQ9")
		wantNoText(t, tt, "登录 / 注册", "资料只存在本机")
		click(t, tt, entry)
		wantPath(t, a, path)
		a.Router.Back()
		tt.Frame()
		tt.Advance(time.Second)
		wantPath(t, a, "/home")
		wantNoText(t, tt, "编号 XJ K7M 3PQ9") // the menu is closed
	}
	if u, d := tt.Untracked(), tt.DisposedMemos(); len(u)+len(d) > 0 {
		t.Errorf("untracked reads %v, disposed memos %v", u, d)
	}
}

func TestLogOut(t *testing.T) {
	f, a, tt := start(t)
	publish(f, tt, account.Snapshot{State: account.SignedIn, Me: newMe})
	openMenu(t, tt)
	click(t, tt, "退出登录")
	wantText(t, tt, "退出当前账号？")
	click(t, tt, "取消")
	wantNoText(t, tt, "退出当前账号？")
	wantCalls(t, f)
	wantPath(t, a, "/home")
	wantText(t, tt, newMe.Name)

	openMenu(t, tt)
	click(t, tt, "退出登录") // the entry; the dialog's button comes with the question
	click(t, tt, "退出登录")
	wantCalls(t, f, "logout")
	publish(f, tt, account.Snapshot{})
	notify(f, tt, core.Navigate{To: core.PageProfileSetup})
	wantPath(t, a, "/profile-setup")
	if ui.Untrack(a.Router.CanGoBack) {
		t.Error("Back leads to the account that logged out")
	}
	wantText(t, tt, "如何称呼你？")
}

func TestLocalMenu(t *testing.T) {
	f, a, tt := start(t)
	publish(f, tt, localUser)
	openMenu(t, tt)
	wantText(t, tt, "资料只存在本机")
	wantText(t, tt, "系统设置")
	wantNoText(t, tt, "编号", "个人资料", "账号绑定与安全", "退出登录")

	// Back from the log-in page changes nothing.
	click(t, tt, "登录 / 注册")
	wantPath(t, a, "/login")
	click(t, tt, "返回")
	wantPath(t, a, "/home")
	wantText(t, tt, localUser.Local.Name)
	wantCalls(t, f)

	// The nickname and the avatar of this device.
	openMenu(t, tt)
	click(t, tt, "头像和昵称")
	wantPath(t, a, "/profile")
	retype(t, tt, "新棋")
	click(t, tt, "保存")
	wantCalls(t, f, "local profile 新棋 k")
	publish(f, tt, account.Snapshot{Local: account.Local{Agreed: true, Name: "新棋", Avatar: "k"}})
	wantPath(t, a, "/home")
	wantText(t, tt, "新棋")

	openMenu(t, tt)
	click(t, tt, "登录 / 注册")
	publish(f, tt, account.Snapshot{State: account.SignedIn, Me: newMe})
	notify(f, tt, core.Navigate{To: core.PageHome})
	wantPath(t, a, "/home")
	wantText(t, tt, newMe.Name)
	openMenu(t, tt)
	wantText(t, tt, "退出登录")
}

// shownName is the nickname in the input, when it is one the 随机昵称 key gives:
// 棋友 and four digits, within the limit of a nickname.
func shownName(tt *ui.Tester) string {
	for _, s := range tt.Texts() {
		if regexp.MustCompile(`^棋友\d{4}$`).MatchString(s) && utf8.RuneCountInString(s) <= 12 {
			return s
		}
	}
	return ""
}

// 随机昵称 fills the nickname with one that keeps the rules, each press; the user
// may still change it, and what is saved is what shows, with the avatar chosen.
// Opened again, the page has them; an account logged in afterwards keeps its own.
func TestRandomNickname(t *testing.T) {
	f, a, tt := start(t)
	publish(f, tt, account.Snapshot{Local: account.Local{Agreed: true}})
	click(t, tt, "免注册使用")
	wantPath(t, a, "/profile-setup")
	retype(t, tt, "")
	if got := shownName(tt); got != "" {
		t.Fatalf("the emptied input shows %q", got)
	}
	// Two presses may give the same name: only that each gives a good one is checked.
	for range 5 {
		click(t, tt, "随机昵称")
		if shownName(tt) == "" {
			t.Fatalf("no random nickname in %q", tt.Texts())
		}
	}
	name := shownName(tt)
	click(t, tt, "女")
	f.calls = nil
	click(t, tt, "进入首页")
	wantCalls(t, f, "local profile "+name+" f")

	// Changed by hand after a random one.
	f, a, tt = start(t)
	publish(f, tt, account.Snapshot{Local: account.Local{Agreed: true}})
	click(t, tt, "免注册使用")
	click(t, tt, "随机昵称")
	retype(t, tt, "阿七")
	if got := shownName(tt); got != "" {
		t.Errorf("the random nickname %q stays after typing", got)
	}
	click(t, tt, "棋客")
	f.calls = nil
	click(t, tt, "进入首页")
	wantCalls(t, f, "local profile 阿七 k")

	// The profile page has what was saved, and its own random key.
	kept := account.Snapshot{Local: account.Local{Agreed: true, Name: "阿七", Avatar: "k"}}
	publish(f, tt, kept)
	wantPath(t, a, "/home")
	openMenu(t, tt)
	click(t, tt, "头像和昵称")
	wantPath(t, a, "/profile")
	wantText(t, tt, "阿七")
	if !tt.Checked("棋客") || tt.Checked("男") || tt.Checked("女") {
		t.Error("the avatar saved is not the one chosen")
	}
	click(t, tt, "随机昵称")
	name = shownName(tt)
	if name == "" {
		t.Fatalf("no random nickname in %q", tt.Texts())
	}
	f.calls = nil
	click(t, tt, "保存")
	wantCalls(t, f, "local profile "+name+" k")
	back(t, a, tt, "/home")

	// An account that logs in shows its own name and avatar; nothing of this
	// device's is sent to it.
	f.calls = nil
	in := kept
	in.State, in.Me = account.SignedIn, newMe
	publish(f, tt, in)
	notify(f, tt, core.Navigate{To: core.PageHome})
	wantText(t, tt, newMe.Name)
	wantNoText(t, tt, "阿七")
	wantCalls(t, f)
	openMenu(t, tt)
	click(t, tt, "个人资料")
	wantText(t, tt, newMe.Name)
	wantNoText(t, tt, "阿七")
	wantCalls(t, f)
}

// After a log-out on a device without a nickname of its own the guide comes
// again, agreed already; 免注册使用 offers the account's nickname, and its avatar
// when that is one of the presets.
func TestGuideAfterLogout(t *testing.T) {
	for avatar, want := range map[string]string{"f": "女", "https://example.com/a.png": "男"} {
		f, a, tt := start(t)
		publish(f, tt, account.Snapshot{State: account.SignedIn, Local: account.Local{Agreed: true}, Me: &protocol.Me{ID: "u1", Name: "小橘", Avatar: &avatar}})
		wantPath(t, a, "/home")
		publish(f, tt, account.Snapshot{Local: account.Local{Agreed: true, WasName: "小橘", WasAvatar: avatar}})
		notify(f, tt, core.Navigate{To: core.PageGuide})
		wantPath(t, a, "/guide")
		if ui.Untrack(a.Router.CanGoBack) {
			t.Error("a page of the account lies below the guide")
		}
		f.calls = nil
		click(t, tt, "免注册使用")
		wantPath(t, a, "/profile-setup")
		wantNoText(t, tt, "请先阅读并同意")
		if !tt.Checked(want) {
			t.Errorf("avatar %q: %s is not the one offered", avatar, want)
		}
		click(t, tt, "进入首页")
		wantCalls(t, f, "local profile 小橘 "+map[string]string{"女": "f", "男": "m"}[want])
	}
}
