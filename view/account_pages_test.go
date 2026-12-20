package view

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/account"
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

func wantCalls(t *testing.T, f *fakeCore, want ...string) {
	t.Helper()
	if !slices.Equal(f.calls, want) {
		t.Fatalf("calls %q, want %q", f.calls, want)
	}
}

var (
	guestMe = &protocol.Me{ID: "g1", Name: "游客8372", Guest: true}
	newMe   = &protocol.Me{ID: "u1", Number: "K7M3PQ9", Name: "棋友123456", Avatar: ptr("m")}
)

// The start check waits for the core, then leaves for log-in or home (P01).
func TestStart(t *testing.T) {
	for name, c := range map[string]struct {
		first, then account.Snapshot
		waits       bool
		path        string
	}{
		"nothing found":      {first: account.Snapshot{}, path: "/login"},
		"session":            {first: account.Snapshot{State: account.SignedIn, Me: newMe}, path: "/home"},
		"guest":              {first: account.Snapshot{State: account.Starting, Busy: true}, then: account.Snapshot{State: account.SignedIn, Me: guestMe}, waits: true, path: "/home"},
		"guest log-in fails": {first: account.Snapshot{State: account.Starting, Busy: true}, then: account.Snapshot{}, waits: true, path: "/login"},
	} {
		t.Run(name, func(t *testing.T) {
			f, a, tt := start(t)
			tt.Frame()
			wantPath(t, a, "/")
			publish(f, tt, c.first)
			if c.waits {
				wantPath(t, a, "/")
				publish(f, tt, c.then)
			}
			wantPath(t, a, c.path)
		})
	}
}

// Every log-in asks for the agreements first, and goes on once they are agreed to.
func TestAgreement(t *testing.T) {
	f, _, tt := start(t)
	publish(f, tt, account.Snapshot{})
	click(t, tt, "游客登录")
	wantText(t, tt, "请先阅读并同意")
	click(t, tt, "不同意")
	wantCalls(t, f)
	click(t, tt, "游客登录")
	click(t, tt, "同意并登录")
	wantCalls(t, f, "guest")
	click(t, tt, "游客登录") // agreed already
	wantCalls(t, f, "guest", "guest")
}

func TestPhone(t *testing.T) {
	f, a, tt := start(t)
	publish(f, tt, account.Snapshot{})
	click(t, tt, "我已阅读并同意 《用户协议》 《隐私政策》")
	click(t, tt, "手机号登录")
	wantPath(t, a, "/login/phone")

	click(t, tt, "获取验证码") // no number yet
	wantCalls(t, f)
	typeIn(t, tt, "请输入手机号", "+86 138-0000 1234")
	click(t, tt, "获取验证码")
	wantCalls(t, f, "send 13800001234 login")

	// The button counts down and takes no press until it ends.
	f.l.Snapshot(account.Snapshot{SmsResendAt: time.Unix(1_000_000, 0).Add(60 * time.Second)})
	tt.Frame()
	wantText(t, tt, "秒后重发")
	wantText(t, tt, "验证码已发送至 138 0000 1234")
	before := tt.Texts()
	tt.Advance(5 * time.Second)
	if slices.Equal(before, tt.Texts()) {
		t.Error("the countdown stands still")
	}
	tt.Advance(60 * time.Second)
	wantText(t, tt, "获取验证码")

	// The sixth digit logs in.
	typeIn(t, tt, "6 位验证码", "12345")
	wantCalls(t, f, "send 13800001234 login")
	tt.Type("0")
	wantCalls(t, f, "send 13800001234 login", "sms 13800001234 123450")

	// A wrong code shows at the input until it is edited; others are toasts.
	f.l.Notify(core.Toast{Code: "invalid-code"})
	tt.Frame()
	wantText(t, tt, "验证码错误或已过期")
	tt.Click("登录") // the refused code is not sent again as it is
	wantCalls(t, f, "send 13800001234 login", "sms 13800001234 123450")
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
		"bad-request": "操作没有成功", "unavailable": "暂时连不上服务器", "client-too-old": "当前版本过旧", "internal": "出了点问题",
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

func TestHome(t *testing.T) {
	f, a, tt := start(t)
	publish(f, tt, account.Snapshot{State: account.SignedIn, Me: guestMe})
	wantText(t, tt, "游客8372")
	wantText(t, tt, "登录后可测评")
	if err := tt.Click("我的棋谱"); err != nil {
		t.Fatal(err)
	}
	// A guest is told to log in for the saved games, and nothing is sent.
	tt.Advance(time.Second)
	wantText(t, tt, "录入、查看和管理棋谱需要登录")
	wantPath(t, a, "/home")
	if len(f.calls) > 0 {
		t.Fatalf("calls %q", f.calls)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)

	// 模拟棋局 opens the editor with the two kings.
	click(t, tt, "模拟棋局")
	wantPath(t, a, "/game/editor")
	if !slices.Contains(f.calls, "editor ") {
		t.Fatalf("calls %q", f.calls)
	}
	a.Router.Back()
	tt.Advance(time.Second)
	f.calls = nil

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
	wantCalls(t, f, "modes", "start medium") // no modes yet: opening reads them
	wantPath(t, a, "/game/computer")
	tt.Key(0, ui.KeyBack) // no game has come from the core
	tt.Advance(time.Second)
	wantPath(t, a, "/xiangqi")
	click(t, tt, "返回")
	wantPath(t, a, "/home")

	// A guest may log in from here, or come back.
	click(t, tt, "登录")
	wantPath(t, a, "/login")
	if tt.HasText("游客登录") {
		t.Error("a guest is offered guest log-in")
	}
	click(t, tt, "返回")
	wantPath(t, a, "/home")
	click(t, tt, "登录")
	click(t, tt, "手机号登录")
	publish(f, tt, account.Snapshot{State: account.SignedIn, Me: newMe})
	notify(f, tt, core.Navigate{To: core.PageHome})
	wantPath(t, a, "/home")
	if a.Router.CanGoBack() {
		t.Error("a log-in page lies below the home page")
	}
	wantText(t, tt, "未定级")
	if tt.HasText("登录后可测评") {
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
// a guest has no such line.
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
	publish(f, tt, account.Snapshot{State: account.SignedIn, Me: guestMe})
	wantNoText(t, tt, "童生·拔萃", "未定级")
}

func TestAccountMenu(t *testing.T) {
	f, a, tt := start(t)
	publish(f, tt, account.Snapshot{State: account.SignedIn, Me: newMe})
	for entry, path := range map[string]string{"个人资料": "/profile", "账号绑定与安全": "/bindings", "系统设置": "/settings"} {
		openMenu(t, tt)
		wantText(t, tt, "编号 XJ K7M 3PQ9")
		wantNoText(t, tt, "登录 / 注册", "游客数据只保存在本机")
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
	notify(f, tt, core.Navigate{To: core.PageLogin})
	wantPath(t, a, "/login")
	if ui.Untrack(a.Router.CanGoBack) {
		t.Error("Back leads to the account that logged out")
	}
	wantText(t, tt, "游客登录")
}

func TestGuestMenu(t *testing.T) {
	f, a, tt := start(t)
	publish(f, tt, account.Snapshot{State: account.SignedIn, Me: guestMe})
	openMenu(t, tt)
	wantText(t, tt, "游客数据只保存在本机；测评和棋谱需登录")
	wantText(t, tt, "系统设置")
	wantNoText(t, tt, "编号", "个人资料", "账号绑定与安全", "退出登录")

	// Back from the log-in page leaves the guest a guest.
	click(t, tt, "登录 / 注册")
	wantPath(t, a, "/login")
	click(t, tt, "返回")
	wantPath(t, a, "/home")
	wantText(t, tt, guestMe.Name)
	wantCalls(t, f)

	openMenu(t, tt)
	click(t, tt, "登录 / 注册")
	publish(f, tt, account.Snapshot{State: account.SignedIn, Me: newMe})
	notify(f, tt, core.Navigate{To: core.PageHome})
	wantPath(t, a, "/home")
	wantText(t, tt, newMe.Name)
	openMenu(t, tt)
	wantText(t, tt, "退出登录")
}
