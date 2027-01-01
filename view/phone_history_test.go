package view

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/account"
)

var (
	phoneA = account.Phone{Code: "+86", Number: "13812345628"}
	phoneB = account.Phone{Code: "+65", Number: "81234568"}
	phoneC = account.Phone{Code: "+86", Number: "13900007777"}
)

func remembered(n int) []account.Remembered {
	all := []account.Remembered{
		{Phone: phoneA, Name: "棋友甲", Avatar: "m"},
		{Phone: phoneB, Name: "A player with a very long nickname indeed, longer than any row", Avatar: "f"},
		{Phone: phoneC, Name: "棋友丙", Avatar: "k"},
		{Phone: account.Phone{Code: "+86", Number: "13700001111"}, Name: "棋友丁", Avatar: "m"},
		{Phone: account.Phone{Code: "+86", Number: "13600002222"}, Name: "棋友戊", Avatar: "f"},
	}
	return all[:n]
}

// openHistory goes to the phone page of a device that remembers n numbers.
func openHistory(t *testing.T, n int) (*fakeCore, *ui.Tester) {
	t.Helper()
	f, a, tt := start(t)
	publish(f, tt, account.Snapshot{Local: account.Local{Agreed: true}, History: remembered(n)})
	click(t, tt, "登录 / 注册")
	click(t, tt, "手机号登录")
	wantPath(t, a, "/login/phone")
	return f, tt
}

func keep(f *fakeCore, tt *ui.Tester, l []account.Remembered) {
	publish(f, tt, account.Snapshot{Local: account.Local{Agreed: true}, History: l})
}

// noNumbers fails when a remembered number stands whole anywhere a user, or
// assistive technology, could read it.
func noNumbers(t *testing.T, tt *ui.Tester) {
	t.Helper()
	for _, r := range remembered(5) {
		for _, a := range tt.AccessAll() {
			if strings.Contains(a.Name+a.Value+a.Description+a.Placeholder, r.Number) {
				t.Fatalf("%s is in %+v", r.Number, a)
			}
		}
		for _, s := range tt.Texts() {
			if strings.Contains(s, r.Number) {
				t.Fatalf("%s is shown: %q", r.Number, s)
			}
		}
	}
}

// The last number to log in stands in the field with its middle hidden; a code
// is sent to it when asked for, and it logs in, remembered unless told not to.
func TestPhoneHistory(t *testing.T) {
	f, tt := openHistory(t, 3)
	wantText(t, tt, "138****5628")
	if _, typed := tt.AccessNamed("请输入手机号"); typed {
		t.Fatal("a remembered number is in a text input")
	}
	noNumbers(t, tt)
	wantCalls(t, f) // opening the page sends nothing
	click(t, tt, "获取验证码")
	wantCalls(t, f, "send +8613812345628 login")
	f.l.Snapshot(account.Snapshot{Local: account.Local{Agreed: true}, History: remembered(3), SmsResendAt: time.Unix(1_000_000, 0).Add(60 * time.Second)})
	tt.Frame()
	wantText(t, tt, "验证码已发送至 +86 138****5628")
	typeIn(t, tt, "6 位验证码", "052381")
	wantCalls(t, f, "send +8613812345628 login", "sms +8613812345628 052381")
	if !f.remember {
		t.Fatal("not remembered")
	}

	// Another number chosen: the code, and whom it was sent to, do not follow;
	// the wait for the next code does.
	click(t, tt, "+86 138****5628，历史账号")
	wantText(t, tt, "+65 81****68")
	wantText(t, tt, "+86 139****7777")
	noNumbers(t, tt)
	n := len(f.calls)
	clickPrefix(t, tt, "A player with")
	if len(f.calls) != n {
		t.Fatalf("choosing a number called %q", f.calls[n:])
	}
	wantText(t, tt, "81****68")
	if box, _ := tt.AccessNamed("6 位验证码"); box.Value != "" {
		t.Fatalf("the code box holds %q", box.Value)
	}
	if tt.HasText("验证码已发送至 +86 138****5628") {
		t.Fatal("the other number's code is said to be sent")
	}
	wantText(t, tt, "秒后重发")
	tt.Advance(61 * time.Second)
	click(t, tt, "在本机记住账号")
	click(t, tt, "获取验证码")
	typeIn(t, tt, "6 位验证码", "000123")
	if got := f.calls[len(f.calls)-2:]; got[0] != "send +6581234568 login" || got[1] != "sms +6581234568 000123" || f.remember {
		t.Fatalf("calls %q, remembered %v", got, f.remember)
	}

	// The refusal of a log-in says nothing of a number chosen after it.
	click(t, tt, "+65 81****68，历史账号")
	click(t, tt, "棋友丙")
	f.l.Notify(core.Toast{Code: "invalid-code"})
	tt.Frame()
	if tt.HasText("验证码错误或已过期") {
		t.Fatal("the code of another number is shown as wrong for this one")
	}

	// Another number is typed, as on a device that remembers none.
	click(t, tt, "+86 139****7777，历史账号")
	click(t, tt, "使用其他号码")
	typeIn(t, tt, "请输入手机号", "13500009999")
	click(t, tt, "获取验证码")
	if got := f.calls[len(f.calls)-1]; got != "send +8613500009999 login" {
		t.Fatal(got)
	}
	click(t, tt, "历史账号") // back to the list from the field's end
	click(t, tt, "棋友甲")
	wantText(t, tt, "138****5628")
	noNumbers(t, tt)
}

// Removing asks first, and only asks the core; the page follows the list it
// is given then.
func TestPhoneHistoryRemove(t *testing.T) {
	f, tt := openHistory(t, 3)
	l := remembered(3)
	click(t, tt, "+86 138****5628，历史账号")
	clickKey(t, tt, "移除棋友丙")
	wantText(t, tt, "移除这条登录记录？")
	wantText(t, tt, "+86 139****7777\n仅移除本机记录，账号和棋谱保留。")
	click(t, tt, "取消")
	wantCalls(t, f)
	clickKey(t, tt, "移除棋友丙")
	clickKey(t, tt, "移除")
	wantCalls(t, f, "forget +8613900007777")
	keep(f, tt, l[:2]) // not the one chosen: nothing else changes
	wantText(t, tt, "138****5628")

	// It failed, and the list still has it: it can be asked for again.
	clickKey(t, tt, "移除棋友甲")
	clickKey(t, tt, "移除")
	notify(f, tt, core.Toast{Code: "history-kept"})
	wantText(t, tt, "移除失败，请重试")
	clickKey(t, tt, "移除棋友甲")
	clickKey(t, tt, "移除")
	wantCalls(t, f, "forget +8613900007777", "forget +8613812345628", "forget +8613812345628")
	keep(f, tt, l[1:2]) // the one chosen: the next takes its place
	wantText(t, tt, "81****68")
	if tt.HasText("138****5628") {
		t.Fatal("the number removed is still shown")
	}
	keep(f, tt, nil) // the last: an empty field to type in
	if _, typed := tt.AccessNamed("请输入手机号"); !typed || tt.HasText("清除登录记录") || hasLabel(tt, "历史账号") {
		t.Fatalf("with no number left the window shows %q", tt.Texts())
	}
	wantText(t, tt, "在本机记住账号")
}

func TestPhoneHistoryClear(t *testing.T) {
	f, tt := openHistory(t, 5)
	click(t, tt, "清除登录记录")
	wantText(t, tt, "清除本机登录记录？")
	click(t, tt, "取消")
	wantCalls(t, f)
	click(t, tt, "清除登录记录")
	clickKey(t, tt, "清除")
	wantCalls(t, f, "forget all")
	keep(f, tt, nil)
	if _, typed := tt.AccessNamed("请输入手机号"); !typed || tt.HasText("清除登录记录") {
		t.Fatalf("the window shows %q", tt.Texts())
	}
}

// A list that could not be read is asked for once more, and the page is the
// one of a device that remembers nothing.
func TestPhoneHistoryUnread(t *testing.T) {
	f, a, tt := start(t)
	publish(f, tt, account.Snapshot{Local: account.Local{Agreed: true}, HistoryUnread: true})
	click(t, tt, "登录 / 注册")
	click(t, tt, "手机号登录")
	wantPath(t, a, "/login/phone")
	wantCalls(t, f, "read history")
	notify(f, tt, core.Toast{Code: "history-unread"})
	wantText(t, tt, "登录记录读取失败，请输入手机号")
	typeIn(t, tt, "请输入手机号", "13800001234")
	click(t, tt, "获取验证码")
	typeIn(t, tt, "6 位验证码", "123456")
	wantCalls(t, f, "read history", "send +8613800001234 login", "sms +8613800001234 123456")
}

// The list fits every window with five numbers and a long name, in the three
// languages; the keyboard walks it, and Escape shuts it.
func TestPhoneHistoryFits(t *testing.T) {
	opener := map[string]string{"zh-Hans": "+86 138****5628，历史账号", "en": "+86 138****5628, saved accounts", "zh-Hant": "+86 138****5628，歷史帳號"}
	other := map[string]string{"zh-Hans": "使用其他号码", "en": "Use another number", "zh-Hant": "使用其他號碼"}
	for _, size := range [][2]float32{{320, 548}, {360, 640}, {390, 760}, {430, 932}, {768, 1024}, {1280, 800}} {
		for _, lang := range []string{"zh-Hans", "en", "zh-Hant"} {
			t.Run(fmt.Sprint(size, lang), func(t *testing.T) {
				_, tt := openHistory(t, 5)
				tt.Resize(size[0], size[1])
				tt.SetLocale(lang)
				tt.Advance(time.Second)
				field, ok := tt.Find(opener[lang])
				if !ok {
					t.Fatalf("no field; the window shows %q", tt.Texts())
				}
				click(t, tt, opener[lang])
				var rows int
				for _, a := range tt.AccessAll() {
					if a.Role != ui.RoleButton || a.Bounds.Y < field.Y+field.H || a.Bounds.H == 0 {
						continue
					}
					if b := a.Bounds; b.X < field.X-0.5 || b.X+b.W > field.X+field.W+0.5 || b.Y+b.H > size[1]+0.5 {
						t.Errorf("%q at %v is outside the list under %v, or the window", a.Name, b, field)
					}
					if a.Bounds.H < 43.5 {
						t.Errorf("%q is %v high", a.Name, a.Bounds.H)
					}
					rows++
				}
				if rows != 11 { // five to choose, five to remove, and the other number
					t.Fatalf("%d keys in the list", rows)
				}
				noNumbers(t, tt)
				var first string // the number chosen has the focus, and the arrows go on from it
				for _, a := range tt.AccessAll() {
					if a.Focused {
						first = a.Name
					}
				}
				if !strings.Contains(first, "+86 138****5628") {
					t.Errorf("the focus starts on %q", first)
				}
				tt.Key(0, ui.KeyDown)
				if tt.Focused(first) {
					t.Error("Down does not move the focus")
				}
				tt.Key(0, ui.KeyEnd)
				if !tt.Focused(other[lang]) {
					t.Error("End does not reach the last key")
				}
				tt.Key(0, ui.KeyEscape)
				tt.Advance(time.Second)
				if hasLabel(tt, other[lang]) {
					t.Error("Escape leaves the list open")
				}
				if !tt.Focused(opener[lang]) {
					t.Error("the focus is not back on the field")
				}
			})
		}
	}
}
