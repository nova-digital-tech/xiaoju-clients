package view

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/account"
)

// logInHere logs in from the log-in prompt that is open.
func logInHere(t *testing.T, f *fakeCore, a *App, tt *ui.Tester) {
	t.Helper()
	click(t, tt, "登录 / 注册")
	tt.Advance(time.Second)
	wantPath(t, a, "/login")
	publish(f, tt, account.Snapshot{State: account.SignedIn, Me: newMe})
	notify(f, tt, core.Navigate{To: core.PageHome})
	tt.Advance(time.Second)
}

// wantTags checks how many entries say that they ask to log in.
func wantTags(t *testing.T, tt *ui.Tester, want int) {
	t.Helper()
	n := 0
	for _, s := range tt.Texts() {
		if s == "需登录" {
			n++
		}
	}
	if n != want {
		t.Errorf("需登录 shows %d times, want %d; the window shows %q", n, want, tt.Texts())
	}
}

// What needs an account asks for one where it is pressed, and goes on once the
// user has logged in (product doc §4.5).
func TestLogInGoesOn(t *testing.T) {
	for _, c := range []struct {
		entry, title, path, call string
	}{
		{"我的棋谱", "登录后可用棋谱", "/saved-games", "saved list"},
		{"模拟棋局", "登录后可用模拟棋局", "/game/editor", "study"},
	} {
		f, a, tt := start(t)
		publish(f, tt, localUser)
		click(t, tt, c.entry)
		wantText(t, tt, c.title)
		if len(f.calls) > 0 {
			t.Fatalf("%s: calls %q without an account", c.entry, f.calls)
		}
		logInHere(t, f, a, tt)
		wantPath(t, a, c.path)
		if !slices.Contains(f.calls, c.call) {
			t.Errorf("%s: calls %q, want %q", c.entry, f.calls, c.call)
		}
		back(t, a, tt, "/home")
	}
}

// The friend page opens without an account; making or joining a room asks for
// one and comes back to the page.
func TestFriendLogIn(t *testing.T) {
	for _, entry := range []string{"创建房间", "加入房间"} {
		f, a, tt := start(t)
		publish(f, tt, localUser)
		click(t, tt, "好友对战")
		wantPath(t, a, "/friend")
		wantTags(t, tt, 2)
		click(t, tt, entry)
		wantText(t, tt, "登录后可联网约战好友")
		logInHere(t, f, a, tt)
		wantPath(t, a, "/friend")
		wantNoText(t, tt, "登录后可联网约战好友")
		wantTags(t, tt, 0)
		back(t, a, tt, "/home")
	}
}

// With the server out of reach the user stays who they are: the online
// entries say so and open nothing, and work again with the connection.
func TestServerDown(t *testing.T) {
	f, a, tt := startHome(t, newMe)
	f.l.Snapshot(core.Link{Down: true})
	tt.Frame()
	wantText(t, tt, newMe.Name)
	wantText(t, tt, "暂时无法连接")
	click(t, tt, "我的棋谱")
	wantPath(t, a, "/home")
	wantText(t, tt, "暂时无法连接，恢复后即可继续")
	tt.Advance(4 * time.Second)

	click(t, tt, "象棋")
	for _, entry := range []string{"棋力测评", "自由场"} {
		click(t, tt, entry)
		wantPath(t, a, "/xiangqi")
		wantText(t, tt, "暂时无法连接，恢复后即可继续")
		tt.Advance(4 * time.Second)
	}
	f.l.Snapshot(core.Link{})
	tt.Frame()
	wantNoText(t, tt, "暂时无法连接")
	click(t, tt, "自由场")
	wantPath(t, a, "/mode/xiangqi/free")
}

// After the third game against the computer the result invites a user without
// an account once; closed, it does not come back.
func TestInvite(t *testing.T) {
	const invite = "想与真人对弈？"
	open := func(l account.Local) (*fakeCore, *App, *ui.Tester) {
		g := userGame()
		g.Board.Status = rules.Status{Over: true, Winner: rules.Red, Reason: rules.ReasonCheckmate}
		f, a, tt := openGame(t, g)
		publish(f, tt, account.Snapshot{Local: l})
		tt.Advance(3 * time.Second)
		return f, a, tt
	}
	l := localUser.Local
	l.Games = account.InviteAfter - 1
	_, _, tt := open(l)
	wantNoText(t, tt, invite)

	l.Games = account.InviteAfter
	f, a, tt := open(l)
	wantText(t, tt, invite)
	f.calls = nil
	click(t, tt, "关闭")
	wantCalls(t, f, "close invite")

	f, a, tt = open(l)
	click(t, tt, invite+" 登录后可匹配对手，棋谱也会随账号保存")
	wantPath(t, a, "/login")
	publish(f, tt, account.Snapshot{State: account.SignedIn, Me: newMe, Local: l})
	notify(f, tt, core.Navigate{To: core.PageHome})
	wantPath(t, a, "/game/computer")
	wantNoText(t, tt, invite)
}

// The new pages fit their windows in every language. LOCAL_SHOTS keeps the
// pictures.
func TestLocalUserLayout(t *testing.T) {
	shot := func(tt *ui.Tester, name string) {
		dir := os.Getenv("LOCAL_SHOTS")
		if dir == "" {
			return
		}
		w, err := os.Create(filepath.Join(dir, name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		defer w.Close()
		if err := png.Encode(w, tt.Image()); err != nil {
			t.Fatal(err)
		}
	}
	for _, lang := range []string{"zh-Hans", "zh-Hant", "en"} {
		for _, size := range [][2]float32{{320, 568}, {360, 640}, {390, 844}, {430, 836}} {
			w, h := size[0], size[1]
			at := fmt.Sprintf("%s-%v", lang, w)
			check := func(tt *ui.Tester, state string) {
				t.Helper()
				shot(tt, at+"-"+state)
				for _, label := range tt.Texts() {
					if r, ok := tt.Find(label); ok && (r.X < 0 || r.X+r.W > w+0.5) {
						t.Errorf("%s %s: %q at %v is out of the window", at, state, label, r)
					}
				}
			}
			f, a, tt := start(t)
			tt.SetLocale(lang)
			tt.Resize(w, h)
			publish(f, tt, account.Snapshot{Local: account.Local{Agreed: true}})
			check(tt, "guide")
			notify(f, tt, core.Navigate{To: core.PageProfileSetup})
			check(tt, "name")
			notify(f, tt, core.Navigate{To: core.PageHome})
			publish(f, tt, localUser)
			check(tt, "home")
			a.env.Open(core.PageXiangqi, "")
			tt.Frame()
			tt.Advance(time.Second)
			check(tt, "xiangqi")
			a.Router.Back()
			a.env.Open(core.PageFriend, "")
			tt.Frame()
			tt.Advance(time.Second)
			check(tt, "friend")
			a.env.Open(core.PageLogin, "phone")
			tt.Frame()
			tt.Advance(time.Second)
			check(tt, "phone")

			g := userGame()
			g.Board.Status = rules.Status{Over: true, Winner: rules.Red, Reason: rules.ReasonCheckmate}
			f, _, tt = openGame(t, g)
			tt.SetLocale(lang)
			tt.Resize(w, h)
			l := localUser.Local
			l.Games = account.InviteAfter
			publish(f, tt, account.Snapshot{Local: l})
			tt.Advance(3 * time.Second)
			check(tt, "invite")
			for _, key := range map[string][]string{"zh-Hans": {"再来一局", "退出"}, "zh-Hant": {"再來一局", "退出"}, "en": {"Play again", "Leave"}}[lang] {
				if r, ok := tt.Find(key); !ok || r.Y+r.H > h {
					t.Errorf("%s: %s at %v with the invitation", at, key, r)
				}
			}
		}
	}
}
