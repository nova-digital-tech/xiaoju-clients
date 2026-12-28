package view

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/account"
	"github.com/nova-digital-tech/xiaoju-clients/core/match"
	"github.com/nova-digital-tech/xiaoju-clients/core/mode"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
)

// modes is what GET /v1/modes might say; the times are not the product's so
// that the page cannot have them written in.
var modes = mode.Snapshot{Loaded: true, Rules: []protocol.ModeRule{
	{Game: "xiangqi", Mode: "rated", BaseMs: 12 * 60000, MoveLimitMs: 45000},
	{Game: "xiangqi", Mode: "free", BaseMs: 8 * 60000, Takeback: true},
	{Game: "jieqi", Mode: "rated", BaseMs: 15 * 60000, MoveLimitMs: 90000},
	{Game: "jieqi", Mode: "free", BaseMs: 9 * 60000, MoveLimitMs: 30000},
}}

// openMode shows the mode page of arg for me, with the modes loaded.
func openMode(t *testing.T, me *protocol.Me, arg string) (*fakeCore, *App, *ui.Tester) {
	t.Helper()
	f, a, tt := start(t)
	publish(f, tt, account.Snapshot{State: account.SignedIn, Me: me})
	f.l.Snapshot(modes)
	notify(f, tt, core.Navigate{To: core.PageHome})
	notify(f, tt, core.Navigate{To: core.PageMode, Arg: arg})
	wantPath(t, a, "/mode/"+arg)
	return f, a, tt
}

func sendMatch(f *fakeCore, tt *ui.Tester, s match.Snapshot) {
	f.l.Snapshot(s)
	tt.Frame()
}

func wantClean(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
	if d := tt.DisposedMemos(); len(d) > 0 {
		t.Errorf("disposed memos: %v", d)
	}
}

// A rating page shows the account, its rank with the badge, the score and the
// best rank; 玩法 is folded, opens in place with the server's times, and
// closes again; 测评 starts matching in that queue (P09, P12).
func TestRatingPage(t *testing.T) {
	me := *newMe
	level, best, score := 3, 5, 456
	me.Ratings.Xiangqi = protocol.Strength{Placed: true, PlacementTotal: 5, Level: &level, BestLevel: &best, Score: &score}
	f, _, tt := openMode(t, &me, "xiangqi/rated")
	wantOrder(t, tt, "棋力测评", "棋友123456", "童生·拔萃", "456 分", "历史最高", "秀才·二等", "玩法", "局时 12 分钟 · 步时 45 秒", "测评")
	wantNoText(t, tt, "对局规则", "揭棋玩法")

	click(t, tt, "玩法")
	wantOrder(t, tt, "收起", "对局规则", "局时 12 分钟，步时 45 秒。", "不能悔棋。", "计分与等级", "完成 5 场测评后定级；定级之前显示「未定级」和定级进度，不显示测评分。", "测评")
	wantNoText(t, tt, "揭棋玩法", "不计测评分。")
	click(t, tt, "玩法")
	wantNoText(t, tt, "对局规则")
	wantText(t, tt, "局时 12 分钟 · 步时 45 秒")

	click(t, tt, "测评")
	wantCalls(t, f, "match xiangqi rated")
	wantClean(t, tt)
}

// An account before placement sees 未定级 and its progress, and no score.
func TestRatingPageUnrated(t *testing.T) {
	me := *newMe
	me.Ratings.Jieqi = protocol.Strength{PlacementGames: 2, PlacementTotal: 5}
	_, _, tt := openMode(t, &me, "jieqi/rated")
	wantOrder(t, tt, "揭棋测评", "未定级", "定级中 2/5", "玩法")
	wantNoText(t, tt, "历史最高")
	for _, s := range tt.Texts() {
		if strings.HasSuffix(s, " 分") {
			t.Errorf("a score shows: %q", s)
		}
	}
	click(t, tt, "玩法")
	// jieqi's pages tell how jieqi is played first
	wantOrder(t, tt, "揭棋玩法", "对局规则", "局时 15 分钟，步时 1 分 30 秒。", "不能悔棋。", "计分与等级")
}

// The free page has no rank; its 玩法 says the game is unrated and, where the
// server opens it, that moves can be taken back; 开始匹配 joins its queue (P34).
func TestFreePage(t *testing.T) {
	f, _, tt := openMode(t, newMe, "xiangqi/free")
	wantOrder(t, tt, "象棋自由场", newMe.Name, "玩法", "开始匹配")
	wantNoText(t, tt, "未定级", "历史最高")
	click(t, tt, "玩法")
	wantOrder(t, tt, "对局规则", "局时 8 分钟，步时不限。", "每局可请求悔棋 3 次，每次悔一步，需对方同意。", "不计测评分。")
	wantNoText(t, tt, "计分与等级", "揭棋玩法")

	// Times the server changes show at once.
	changed := modes.Clone()
	changed.Rules[1].BaseMs = 20 * 60000
	f.l.Snapshot(changed)
	tt.Frame()
	wantText(t, tt, "局时 20 分钟，步时不限。")

	click(t, tt, "开始匹配")
	wantCalls(t, f, "match xiangqi free")
}

// A registered account's free page shows its record of free games, or that there is none.
func TestFreePageRecord(t *testing.T) {
	me := *newMe
	me.Ratings.Jieqi.Free = protocol.FreeRecord{Games: 6, Wins: 3, Draws: 1, Losses: 2}
	me.Ratings.Jieqi.Games, me.Ratings.Jieqi.Wins = 9, 9 // rated games are not shown here
	_, _, tt := openMode(t, &me, "jieqi/free")
	wantOrder(t, tt, "自由场战绩", "6 局　3 胜　1 和　2 负", "玩法")
	_, _, tt = openMode(t, newMe, "xiangqi/free")
	wantOrder(t, tt, "自由场战绩", "尚无自由场对局", "玩法")
}

// Without the server's rules the page reads them, and 玩法 leaves the times
// and the takeback out rather than guess.
func TestModePageLoads(t *testing.T) {
	f, _, tt := start(t)
	publish(f, tt, account.Snapshot{State: account.SignedIn, Me: newMe})
	notify(f, tt, core.Navigate{To: core.PageHome})
	notify(f, tt, core.Navigate{To: core.PageMode, Arg: "jieqi/free"})
	wantCalls(t, f, "modes")
	click(t, tt, "玩法")
	wantText(t, tt, "每局可提出求和 3 次，对方同意即为和棋。")
	for _, s := range tt.Texts() {
		if strings.HasPrefix(s, "局时") || strings.Contains(s, "悔棋") {
			t.Errorf("shows %q before the rules came", s)
		}
	}
}

// Matching (P17): the time waited counts up; 取消匹配 and Back both leave the
// queue and keep the page; while the cancel is on its way the button is off;
// once the wait ends the page is shown again. A wait in another queue is not
// this page's.
func TestMatching(t *testing.T) {
	f, a, tt := openMode(t, newMe, "jieqi/free")
	sendMatch(f, tt, match.Snapshot{State: match.Starting, Game: "jieqi", Mode: "free"})
	wantText(t, tt, "00:00")
	wantText(t, tt, "正在寻找对手")
	wantNoText(t, tt, "开始匹配", "玩法")

	sendMatch(f, tt, match.Snapshot{State: match.Queued, Game: "jieqi", Mode: "free", Since: a.window.Now().Add(-65 * time.Second)})
	tt.Advance(time.Second)
	if !tt.HasText("01:05") && !tt.HasText("01:06") {
		t.Errorf("the time waited is not 01:05; the window shows %q", tt.Texts())
	}
	tt.Advance(2 * time.Second)
	if !tt.HasText("01:07") && !tt.HasText("01:08") {
		t.Errorf("the time waited does not count; the window shows %q", tt.Texts())
	}

	click(t, tt, "取消匹配")
	tt.Key(0, ui.KeyBack)
	tt.Advance(time.Second)
	wantPath(t, a, "/mode/jieqi/free")
	wantCalls(t, f, "cancel match", "cancel match")

	sendMatch(f, tt, match.Snapshot{State: match.Cancelling, Game: "jieqi", Mode: "free", Since: a.window.Now()})
	wantText(t, tt, "正在取消匹配…")
	f.calls = nil
	click(t, tt, "取消中…")
	wantCalls(t, f)

	sendMatch(f, tt, match.Snapshot{})
	tt.Advance(time.Second)
	wantText(t, tt, "开始匹配")
	wantNoText(t, tt, "正在寻找对手")
	back(t, a, tt, "/home")

	notify(f, tt, core.Navigate{To: core.PageMode, Arg: "xiangqi/free"})
	sendMatch(f, tt, match.Snapshot{State: match.Queued, Game: "jieqi", Mode: "free", Since: a.window.Now()})
	wantText(t, tt, "开始匹配")
	wantClean(t, tt)
}

// A match found while waiting opens the game page over the mode page.
func TestMatchFound(t *testing.T) {
	f, a, tt := openMode(t, newMe, "xiangqi/rated")
	sendMatch(f, tt, match.Snapshot{State: match.Queued, Game: "xiangqi", Mode: "rated", Since: a.window.Now()})
	wantText(t, tt, "取消匹配")
	sendMatch(f, tt, match.Snapshot{})
	notify(f, tt, core.Navigate{To: core.PageGame, Arg: "g1"})
	wantPath(t, a, "/game/g1")
}

// Back pressed right after the start, before the core has published a thing,
// cancels the start and keeps the page; the page waits until the core says
// how it ended.
func TestBackBeforeQueued(t *testing.T) {
	f, a, tt := openMode(t, newMe, "xiangqi/free")
	click(t, tt, "开始匹配")
	tt.Key(0, ui.KeyBack)
	tt.Advance(time.Second)
	wantPath(t, a, "/mode/xiangqi/free")
	wantCalls(t, f, "match xiangqi free", "cancel match")
	wantText(t, tt, "取消匹配")

	sendMatch(f, tt, match.Snapshot{State: match.Starting, Game: "xiangqi", Mode: "free"})
	sendMatch(f, tt, match.Snapshot{})
	tt.Advance(time.Second)
	wantText(t, tt, "开始匹配")
	back(t, a, tt, "/home")
}

// A start the core ignores, while it waits in another queue, leaves the page
// as it was, and Back leaves it.
func TestStartWhileQueuedElsewhere(t *testing.T) {
	f, a, tt := openMode(t, newMe, "xiangqi/free")
	sendMatch(f, tt, match.Snapshot{State: match.Queued, Game: "jieqi", Mode: "free", Since: a.window.Now()})
	click(t, tt, "开始匹配")
	wantText(t, tt, "开始匹配")
	back(t, a, tt, "/home")
}

// Times that are not whole minutes show as the server gives them, in 玩法
// folded and open. Matching shows no times.
func TestModeTimesExact(t *testing.T) {
	f, a, tt := start(t)
	publish(f, tt, account.Snapshot{State: account.SignedIn, Me: newMe})
	f.l.Snapshot(mode.Snapshot{Loaded: true, Rules: []protocol.ModeRule{{Game: "xiangqi", Mode: "free", BaseMs: 90000, MoveLimitMs: 45500}}})
	notify(f, tt, core.Navigate{To: core.PageHome})
	notify(f, tt, core.Navigate{To: core.PageMode, Arg: "xiangqi/free"})
	wantText(t, tt, "局时 1 分 30 秒 · 步时 45.5 秒")
	click(t, tt, "玩法")
	wantText(t, tt, "局时 1 分 30 秒，步时 45.5 秒。")
	click(t, tt, "收起")
	tt.SetLocale("en")
	wantText(t, tt, "1 min 30 s a game · 45.5 s a move")
	sendMatch(f, tt, match.Snapshot{State: match.Queued, Game: "xiangqi", Mode: "free", Since: a.window.Now()})
	wantNoText(t, tt, "1 min 30 s a game · 45.5 s a move")
}
