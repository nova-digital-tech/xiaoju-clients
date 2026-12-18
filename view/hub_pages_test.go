package view

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/account"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
)

func back(t *testing.T, a *App, tt *ui.Tester, want string) {
	t.Helper()
	tt.Key(0, ui.KeyBack)
	tt.Advance(time.Second)
	wantPath(t, a, want)
}

// wantOrder checks that the texts show in this order.
func wantOrder(t *testing.T, tt *ui.Tester, want ...string) {
	t.Helper()
	texts, at := tt.Texts(), -1
	for _, w := range want {
		i := slices.Index(texts, w)
		if i <= at {
			t.Fatalf("%q is missing or out of order in %q", w, texts)
		}
		at = i
	}
}

// The home page's 象棋 and 揭棋 open their pages (P08, P11); each entry opens
// its page and Back returns to the home page. An account sees its rank.
func TestHubPages(t *testing.T) {
	f, a, tt := start(t)
	me := *newMe
	level, best, score := 3, 5, 456
	me.Ratings.Xiangqi = protocol.Strength{Level: &level, BestLevel: &best, Score: &score}
	publish(f, tt, account.Snapshot{State: account.SignedIn, Me: &me})
	notify(f, tt, core.Navigate{To: core.PageHome})

	click(t, tt, "象棋")
	wantPath(t, a, "/xiangqi")
	wantOrder(t, tt, "棋力测评", "自由场", "人机对战", "一着不慎，满盘皆输")
	wantText(t, tt, "童生·拔萃")
	wantText(t, tt, "456 分")
	wantText(t, tt, "历史最高")
	click(t, tt, "棋力测评")
	wantPath(t, a, "/mode/xiangqi/rated")
	back(t, a, tt, "/xiangqi")
	click(t, tt, "自由场")
	wantPath(t, a, "/mode/xiangqi/free")
	back(t, a, tt, "/xiangqi")
	click(t, tt, "人机对战")
	wantText(t, tt, "开始对局")
	click(t, tt, "关闭")
	wantNoText(t, tt, "开始对局")
	back(t, a, tt, "/home")

	click(t, tt, "揭棋")
	wantPath(t, a, "/jieqi")
	wantOrder(t, tt, "揭棋测评", "自由场", "胜不骄，败不馁")
	wantNoText(t, tt, "人机对战", "登录后可测评")
	wantText(t, tt, "未定级") // no jieqi rank yet
	click(t, tt, "揭棋测评")
	wantPath(t, a, "/mode/jieqi/rated")
	back(t, a, tt, "/jieqi")
	click(t, tt, "自由场")
	wantPath(t, a, "/mode/jieqi/free")
	back(t, a, tt, "/jieqi")
	click(t, tt, "返回")
	wantPath(t, a, "/home")
}

// A guest plays free games and against the computer, and is told to log in on
// the rated entry, with the way to the log-in page (P33).
func TestHubPagesGuest(t *testing.T) {
	f, a, tt := start(t)
	publish(f, tt, account.Snapshot{State: account.SignedIn, Me: guestMe})
	notify(f, tt, core.Navigate{To: core.PageHome})

	for _, game := range []struct{ entry, rated, path string }{{"象棋", "棋力测评", "/xiangqi"}, {"揭棋", "揭棋测评", "/jieqi"}} {
		click(t, tt, game.entry)
		wantPath(t, a, game.path)
		wantText(t, tt, "游客")
		wantText(t, tt, "登录后可测评")
		wantNoText(t, tt, "历史最高", "未定级")

		click(t, tt, game.rated)
		wantPath(t, a, game.path)
		wantText(t, tt, "登录后可参加测评")
		wantText(t, tt, "测评分和段位记在正式账号上")
		click(t, tt, "登录 / 注册")
		wantPath(t, a, "/login")
		click(t, tt, "返回")
		wantPath(t, a, game.path)
		wantNoText(t, tt, "登录后可参加测评")

		click(t, tt, "自由场")
		wantPath(t, a, "/mode"+game.path+"/free")
		back(t, a, tt, game.path)
		back(t, a, tt, "/home")
	}

	click(t, tt, "象棋")
	click(t, tt, "人机对战")
	click(t, tt, "开始对局")
	wantPath(t, a, "/game/computer")
	wantCalls(t, f, "modes", "start novice")
}
