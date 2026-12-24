package view

import (
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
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

// wantBadge checks what the rated ticket labelled label shows in the badge's
// place: a badge of the lowest tier ("ranked"), the empty badge ("unrated"),
// or neither but the dashed frame ("guest"). The faces of the two badges have
// colours of their own.
func wantBadge(t *testing.T, tt *ui.Tester, label, want string) {
	t.Helper()
	r, ok := tt.Find(label)
	if !ok {
		t.Fatalf("no %q; the window shows %q", label, tt.Texts())
	}
	img := tt.Image()
	x0, y0 := int(r.X+theme.TicketBorder+theme.Space24), int(r.Y+theme.TicketBorder)
	count := func(c s.Color) (n int) {
		for y := y0; y < y0+theme.TicketTopRow; y++ {
			for x := x0; x < x0+theme.TicketMark; x++ {
				p := img.RGBAAt(x, y)
				if max(p.R, c.R)-min(p.R, c.R) <= 3 && max(p.G, c.G)-min(p.G, c.G) <= 3 && max(p.B, c.B)-min(p.B, c.B) <= 3 {
					n++
				}
			}
		}
		return n
	}
	ranked, unrated := count(theme.RankBase[0].Mix(theme.RankMute, .18)), count(theme.RankUnratedFace)
	// The dashed frame's left side: some of its pixels differ from the paper.
	frame := 0
	paper := img.RGBAAt(x0+theme.TicketMark/2, y0+theme.TicketTopRow/2)
	for y := y0; y < y0+theme.TicketTopRow; y++ {
		if img.RGBAAt(x0, y) != paper {
			frame++
		}
	}
	var got string
	switch {
	case ranked > 300 && unrated < ranked/10:
		got = "ranked"
	case unrated > 300 && ranked < unrated/10: // the empty badge's metal comes near a ranked face
		got = "unrated"
	case ranked < 10 && unrated < 10 && frame > 20:
		got = "guest"
	}
	if got != want {
		t.Errorf("%s: %d pixels of a ranked face, %d of the empty badge's, %d of the frame; want %s", label, ranked, unrated, frame, want)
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
// rank's badge.
func TestHubPages(t *testing.T) {
	f, a, tt := start(t)
	me := *newMe
	level, best, score := 3, 5, 456
	me.Ratings.Xiangqi = protocol.Strength{Placed: true, Level: &level, BestLevel: &best, Score: &score}
	jLevel, jBest, jScore := 2, 4, 802
	me.Ratings.Jieqi = protocol.Strength{Placed: true, Level: &jLevel, BestLevel: &jBest, Score: &jScore}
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
	wantOrder(t, tt, "正式匹配 · 计入测评分", "童生·拔萃", "456 分", "历史最高", "秀才·二等", "自由场", "人机对战", "一着不慎，满盘皆输")
	wantBadge(t, tt, "棋力测评", "ranked")
	wantDivider(t, tt, "棋力测评", theme.TicketTopRow)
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
	wantOrder(t, tt, "正式匹配 · 计入揭棋测评分", "士卒·二阶", "802 分", "历史最高", "伍长·三阶", "自由场", "胜不骄，败不馁")
	wantBadge(t, tt, "揭棋测评", "ranked")
	wantDivider(t, tt, "揭棋测评", theme.TicketTopRow)
	wantNoText(t, tt, "人机对战", "登录后可测评")
	click(t, tt, "揭棋测评")
	wantPath(t, a, "/mode/jieqi/rated")
	back(t, a, tt, "/jieqi")
	click(t, tt, "自由场")
	wantPath(t, a, "/mode/jieqi/free")
	back(t, a, tt, "/jieqi")
	click(t, tt, "返回")
	wantPath(t, a, "/home")

	// Before placement the ticket says 未定级, with no score.
	publish(f, tt, account.Snapshot{State: account.SignedIn, Me: newMe})
	click(t, tt, "揭棋")
	wantBadge(t, tt, "揭棋测评", "unrated")
	if n := strings.Count(strings.Join(tt.Texts(), "\n"), "未定级"); n != 2 {
		t.Errorf("未定级 shows %d times, want 2: the rank and the best; the window shows %q", n, tt.Texts())
	}
	wantNoText(t, tt, " 分") // a score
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
		wantBadge(t, tt, game.rated, "guest")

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
	// each free page reads the modes, which the fake core never sends
	wantCalls(t, f, "modes", "modes", "modes", "start novice")
}

// A guest who logs in from the prompt of a rated entry comes back to the page
// of that game over the home page, after the first-log-in profile of a new
// account too, and can then open the rated entry (P33: 登录后回到原处).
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
			publish(f, tt, account.Snapshot{State: account.SignedIn, Me: guestMe})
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
			wantPath(t, a, c.path)
			wantNoText(t, tt, "登录后可测评")
			click(t, tt, c.rated)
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
	publish(f, tt, account.Snapshot{State: account.SignedIn, Me: guestMe})
	notify(f, tt, core.Navigate{To: core.PageHome})
	click(t, tt, "象棋")
	click(t, tt, "棋力测评")
	click(t, tt, "登录 / 注册")
	click(t, tt, "返回")
	click(t, tt, "返回")
	wantPath(t, a, "/home")
	click(t, tt, "登录")
	publish(f, tt, account.Snapshot{State: account.SignedIn, Me: newMe})
	notify(f, tt, core.Navigate{To: core.PageHome})
	wantPath(t, a, "/home")
}
