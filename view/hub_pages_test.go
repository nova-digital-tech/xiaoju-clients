package view

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/account"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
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

// wantDivider checks that the dashed line of the ticket labelled label lies on
// the top of its stub, top below the inside of the border: the renderer puts
// the line on the two rows of pixels beside that edge.
func wantDivider(t *testing.T, tt *ui.Tester, label string, top float32) {
	t.Helper()
	r, ok := tt.Find(label)
	if !ok {
		t.Fatalf("no %q; the window shows %q", label, tt.Texts())
	}
	x, y := int(r.X+theme.TicketInset+1), int(r.Y+theme.TicketBorder+top)
	img := tt.Image()
	paper := img.RGBAAt(x, y-2)
	if img.RGBAAt(x, y-1) == paper || img.RGBAAt(x, y) == paper || img.RGBAAt(x, y+1) != paper {
		t.Errorf("%s: the dashed line is not on the top of the stub (rows %d to %d: %v %v %v %v)", label, y-2, y+1,
			paper, img.RGBAAt(x, y-1), img.RGBAAt(x, y), img.RGBAAt(x, y+1))
	}
}

// The home page's 象棋 and 揭棋 open their pages (P08, P11); each entry opens
// its page and Back returns to the home page. An account sees its rank and its
// game's free record.
func TestHubPages(t *testing.T) {
	f, a, tt := start(t)
	me := *newMe
	level, best, score := 3, 5, 456
	me.Ratings.Xiangqi = protocol.Strength{Placed: true, Level: &level, BestLevel: &best, Score: &score, Free: protocol.FreeRecord{Games: 32, Wins: 18}}
	jLevel, jBest, jScore := 2, 4, 802
	me.Ratings.Jieqi = protocol.Strength{Placed: true, Level: &jLevel, BestLevel: &jBest, Score: &jScore, Free: protocol.FreeRecord{Games: 7, Wins: 3}}
	publish(f, tt, account.Snapshot{State: account.SignedIn, Me: &me})
	notify(f, tt, core.Navigate{To: core.PageHome})
	tt.Resize(360, 779) // where the home page's parts are at whole pixels
	tt.Advance(time.Second)
	wantDivider(t, tt, "象棋", 91)
	wantDivider(t, tt, "揭棋", 91)
	tt.Resize(360, 740)
	tt.Advance(time.Second)

	click(t, tt, "象棋")
	wantPath(t, a, "/xiangqi")
	// Three cards of one rank, each with what this account has in xiangqi; the
	// best rank is the rating page's.
	wantOrder(t, tt, "选择对战模式", "棋力测评", "正式匹配 · 计入测评分", "童生·拔萃", "· 456 分", "自由场", "随机匹配 · 不计分", "32 局 · 18 胜",
		"人机对战", "选择难度 · 可让子", "入门 · 初级 · 中级 · 高级", "一着不慎，满盘皆输")
	wantNoText(t, tt, "历史最高", "练 习", "秀才·二等")
	// The mouse stands where it pressed 象棋, which is on this card now: off it.
	if r, ok := tt.Find("一着不慎，满盘皆输"); ok {
		tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
		tt.Advance(time.Second)
	}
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
	wantOrder(t, tt, "选择对战模式", "揭棋测评", "正式匹配 · 计入测评分", "士卒·二阶", "· 802 分", "自由场", "随机匹配 · 不计分", "7 局 · 3 胜", "胜不骄，败不馁")
	wantNoText(t, tt, "人机对战", "登录后可测评", "历史最高", "32 局 · 18 胜")
	click(t, tt, "揭棋测评")
	wantPath(t, a, "/mode/jieqi/rated")
	back(t, a, tt, "/jieqi")
	click(t, tt, "自由场")
	wantPath(t, a, "/mode/jieqi/free")
	back(t, a, tt, "/jieqi")
	click(t, tt, "返回")
	wantPath(t, a, "/home")

	// Before placement the card says 未定级, with no score.
	publish(f, tt, account.Snapshot{State: account.SignedIn, Me: newMe})
	click(t, tt, "揭棋")
	wantText(t, tt, "未定级")
	wantText(t, tt, "0 局 · 0 胜")
	wantNoText(t, tt, " 分") // a score
}

// Without an account the user plays against the computer, and is told to log in
// for rated and free play, with the way to the log-in page (P33).
func TestHubPagesLocal(t *testing.T) {
	f, a, tt := start(t)
	publish(f, tt, localUser)
	notify(f, tt, core.Navigate{To: core.PageHome})

	for _, game := range []struct{ entry, rated, path string }{{"象棋", "棋力测评", "/xiangqi"}, {"揭棋", "揭棋测评", "/jieqi"}} {
		click(t, tt, game.entry)
		wantPath(t, a, game.path)
		wantText(t, tt, "登录后可测评")
		wantText(t, tt, "登录后可匹配")
		wantNoText(t, tt, "历史最高", "未定级", " 局 · ")

		click(t, tt, game.rated)
		wantPath(t, a, game.path)
		wantText(t, tt, "登录后可参加测评")
		wantText(t, tt, "匹配水平相近的对手，胜负计入测评分")
		click(t, tt, "登录 / 注册")
		wantPath(t, a, "/login")
		click(t, tt, "返回")
		wantPath(t, a, game.path)
		wantNoText(t, tt, "登录后可参加测评")

		click(t, tt, "自由场")
		wantText(t, tt, "匹配真人对手，胜负不计测评分")
		wantPath(t, a, game.path)
		tt.Key(0, ui.KeyEscape)
		tt.Advance(time.Second)
		back(t, a, tt, "/home")
	}

	click(t, tt, "象棋")
	click(t, tt, "人机对战")
	click(t, tt, "开始对局")
	wantPath(t, a, "/game/computer")
	wantCalls(t, f, "start novice")
}

// A user who logs in from the prompt of a rated entry goes on to it, over the
// page of that game, after the first-log-in profile of a new account too.
func TestHubLogInReturns(t *testing.T) {
	for name, c := range map[string]struct {
		entry, rated, path string
		newAccount         bool
	}{
		"xiangqi, an account":  {"象棋", "棋力测评", "/xiangqi", false},
		"jieqi, a new account": {"揭棋", "揭棋测评", "/jieqi", true},
	} {
		t.Run(name, func(t *testing.T) {
			f, a, tt := start(t)
			publish(f, tt, localUser)
			notify(f, tt, core.Navigate{To: core.PageHome})
			click(t, tt, c.entry)
			click(t, tt, c.rated)
			click(t, tt, "登录 / 注册")
			click(t, tt, "手机号登录")
			wantPath(t, a, "/login/phone")
			publish(f, tt, account.Snapshot{State: account.SignedIn, Me: newMe})
			if c.newAccount {
				notify(f, tt, core.Navigate{To: core.PageProfileSetup})
				wantPath(t, a, "/profile-setup")
				click(t, tt, "进入小J对弈")
			} else {
				notify(f, tt, core.Navigate{To: core.PageHome})
			}
			wantPath(t, a, "/mode"+c.path+"/rated")
			back(t, a, tt, c.path)
			back(t, a, tt, "/home")
			if ui.Untrack(a.Router.CanGoBack) {
				t.Error("a log-in page lies below the home page")
			}
		})
	}
}

// A prompt left without logging in is forgotten: a later log-in from the home
// page stays there.
func TestHubLogInCancelled(t *testing.T) {
	f, a, tt := start(t)
	publish(f, tt, localUser)
	notify(f, tt, core.Navigate{To: core.PageHome})
	click(t, tt, "象棋")
	click(t, tt, "棋力测评")
	click(t, tt, "登录 / 注册")
	click(t, tt, "返回")
	click(t, tt, "返回")
	wantPath(t, a, "/home")
	click(t, tt, "登录 / 注册")
	publish(f, tt, account.Snapshot{State: account.SignedIn, Me: newMe})
	notify(f, tt, core.Navigate{To: core.PageHome})
	wantPath(t, a, "/home")
}
