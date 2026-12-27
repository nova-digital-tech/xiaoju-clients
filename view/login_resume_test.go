package view

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/account"
	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/core/local"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/core/record"
)

// friendOnline opens the friend page without an account, on 在线对战.
func friendOnline(t *testing.T) (*fakeCore, *App, *ui.Tester) {
	t.Helper()
	f, a, tt := start(t)
	publish(f, tt, localUser)
	send(f, tt, friendTimes)
	click(t, tt, "好友对战")
	click(t, tt, "在线对战")
	return f, a, tt
}

// A way into an online room pressed without an account opens its own panel
// once the user has logged in, and sends nothing for them; the panel does not
// come again with the page.
func TestFriendLogInOpensThePanel(t *testing.T) {
	open := func(tt *ui.Tester) string { // the panel shown: "" for none
		switch texts := tt.Texts(); {
		case slices.Contains(texts, "房间号"):
			return "加入房间"
		case slices.Contains(texts, "让子棋盘"):
			return "创建房间"
		}
		return ""
	}
	for _, way := range []string{"创建房间", "加入房间"} {
		f, a, tt := friendOnline(t)
		click(t, tt, way)
		logInHere(t, f, a, tt)
		wantPath(t, a, "/friend")
		if got := open(tt); got != way {
			t.Fatalf("%s: the panel shown is %q", way, got)
		}
		wantNoText(t, tt, "登录后可联网约战好友")
		for _, call := range f.calls {
			if strings.HasPrefix(call, "create") || strings.HasPrefix(call, "join") {
				t.Errorf("%s: %q was sent for the user", way, call)
			}
		}
		tt.Key(0, ui.KeyEscape)
		tt.Advance(time.Second)
		back(t, a, tt, "/home")
		click(t, tt, "好友对战")
		if got := open(tt); got != "" {
			t.Errorf("%s: the page opened again shows the panel %q", way, got)
		}
	}
}

// A new account goes on after its first profile.
func TestFriendLogInNewAccount(t *testing.T) {
	f, a, tt := friendOnline(t)
	click(t, tt, "加入房间")
	click(t, tt, "登录 / 注册")
	tt.Advance(time.Second)
	publish(f, tt, account.Snapshot{State: account.SignedIn, Me: newMe})
	notify(f, tt, core.Navigate{To: core.PageProfileSetup})
	wantPath(t, a, "/profile-setup")
	notify(f, tt, core.Navigate{To: core.PageHome})
	tt.Advance(time.Second)
	wantPath(t, a, "/friend")
	if !slices.Contains(tt.Texts(), "房间号") {
		t.Error("no panel for the room number")
	}
}

// Going back from the log-in keeps the page as it was, and what was asked is
// forgotten: a later log-in of its own ends at home.
func TestLogInCanceled(t *testing.T) {
	f, a, tt := friendOnline(t)
	click(t, tt, "创建房间")
	click(t, tt, "登录 / 注册")
	tt.Advance(time.Second)
	wantPath(t, a, "/login")
	back(t, a, tt, "/friend")
	wantWay(t, tt, "在线对战")
	wantNoText(t, tt, "让子设置")
	publish(f, tt, account.Snapshot{State: account.SignedIn, Me: newMe})
	notify(f, tt, core.Navigate{To: core.PageHome})
	tt.Advance(time.Second)
	wantPath(t, a, "/home")
	click(t, tt, "好友对战")
	wantNoText(t, tt, "让子设置")
}

// 录入棋谱 in a replay without an account: after the log-in the core is asked
// for the same game, which the account took over under another id, and for the
// move shown; its page opens the panel of that game, and saves it by its new id.
func TestReplayLogInSaves(t *testing.T) {
	f, a, tt := start(t)
	publish(f, tt, localUser)
	click(t, tt, "对局记录")
	g := recordGame(3, protocol.SourceComputer, "red", "red", protocol.BySide[string]{Red: "小橘", Black: "电脑"}, "h2e2", "h9g7")
	publishRecords(f, tt, record.Snapshot{Pages: 1, Total: 1, Games: []record.Game{g}})
	click(t, tt, tt.Texts()[slices.IndexFunc(tt.Texts(), func(s string) bool { return strings.HasPrefix(s, "人机对战") })])
	wantPath(t, a, "/records/3")
	replay := local.ReplaySnapshot{Active: true, Board: startBoard(), Ply: 1, Total: 2, Moves: local.MoveNames{{"炮二平五", "马8进7"}, {"炮二平五", "馬8進7"}}}
	f.l.Snapshot(replay)
	tt.Frame()
	click(t, tt, "录入棋谱")
	wantText(t, tt, "登录后可用棋谱")
	f.calls = nil
	logInHere(t, f, a, tt)
	wantPath(t, a, "/home")
	wantCalls(t, f, "close replay", "replay like "+fmt.Sprint(g.PlayedAt), "replay jump 1")

	// The account's records: an older game of its own first, then this one as 7.
	other := recordGame(6, protocol.SourceFriend, "red", "", protocol.BySide[string]{Red: "小橘", Black: "山月"}, "c3c4")
	other.PlayedAt--
	g.ID = 7
	publishRecords(f, tt, record.Snapshot{Pages: 1, Total: 2, Games: []record.Game{g, other}})
	f.l.Snapshot(replay)
	notify(f, tt, core.Navigate{To: core.PageRecords, Arg: "7"})
	tt.Advance(time.Second)
	wantPath(t, a, "/records/7")
	wantText(t, tt, "1 / 2 步")
	wantText(t, tt, "人机对战 · 电脑 · 共 2 步")
	f.calls = nil
	click(t, tt, "保存")
	if len(f.calls) != 1 || !strings.HasPrefix(f.calls[0], "save record 7 ") {
		t.Fatalf("calls %q", f.calls)
	}
	// Opened again, the replay asks nothing.
	tt.Key(0, ui.KeyEscape)
	back(t, a, tt, "/home")
	notify(f, tt, core.Navigate{To: core.PageRecords, Arg: "7"})
	tt.Advance(time.Second)
	wantNoText(t, tt, "人机对战 · 电脑 · 共 2 步")
}

// The account has no such game: the list of records says so, and no panel opens
// on another game.
func TestReplayLogInGameGone(t *testing.T) {
	f, a, tt := start(t)
	publish(f, tt, localUser)
	click(t, tt, "对局记录")
	g := recordGame(3, protocol.SourceComputer, "red", "red", protocol.BySide[string]{Red: "小橘", Black: "电脑"}, "h2e2", "h9g7")
	publishRecords(f, tt, record.Snapshot{Pages: 1, Total: 1, Games: []record.Game{g}})
	click(t, tt, tt.Texts()[slices.IndexFunc(tt.Texts(), func(s string) bool { return strings.HasPrefix(s, "人机对战") })])
	f.l.Snapshot(local.ReplaySnapshot{Active: true, Board: startBoard(), Total: 2})
	tt.Frame()
	click(t, tt, "录入棋谱")
	logInHere(t, f, a, tt)
	other := recordGame(3, protocol.SourceFriend, "red", "", protocol.BySide[string]{Red: "小橘", Black: "山月"}, "c3c4")
	other.PlayedAt--
	publishRecords(f, tt, record.Snapshot{Pages: 1, Total: 1, Games: []record.Game{other}})
	notify(f, tt, core.Navigate{To: core.PageRecords})
	wantPath(t, a, "/records")
	wantText(t, tt, "没有找到原来的对局，无法录入棋谱")
	tt.Advance(4 * time.Second)
	f.l.Snapshot(local.ReplaySnapshot{Active: true, Board: startBoard(), Total: 1})
	click(t, tt, tt.Texts()[slices.IndexFunc(tt.Texts(), func(s string) bool { return strings.HasPrefix(s, "好友对战") })])
	wantPath(t, a, "/records/3")
	wantNoText(t, tt, "请输入棋谱名称", "好友对战 · 山月 · 共 1 步")
}

// 录入棋谱 in the result of a game against the computer comes back to that
// result with the panel open; the invitation's log-in opens none.
func TestComputerResultLogInSaves(t *testing.T) {
	g := userGame()
	g.Plies = 2
	g.Board.Status = rules.Status{Over: true, Winner: rules.Red, Reason: rules.ReasonCheckmate}
	f, a, tt := openGame(t, g)
	publish(f, tt, localUser)
	tt.Advance(3 * time.Second)
	click(t, tt, "录入棋谱")
	wantText(t, tt, "登录后可用棋谱")
	f.calls = nil
	logInHere(t, f, a, tt)
	wantPath(t, a, "/game/computer")
	wantText(t, tt, "人机对战 · 共 2 步")
	wantCalls(t, f)
	click(t, tt, "保存")
	if len(f.calls) != 1 || !strings.HasPrefix(f.calls[0], "save local ") {
		t.Fatalf("calls %q", f.calls)
	}
}

// The same after a Wi-Fi game, which stays shown through the log-in.
func TestWifiResultLogInSaves(t *testing.T) {
	f, a, tt := openWifiGame(t, true)
	g := wifiGame()
	finish(f, tt, &g)
	tt.Advance(3 * time.Second)
	click(t, tt, "录入棋谱")
	wantText(t, tt, "登录后可用棋谱")
	f.calls = nil
	logInHere(t, f, a, tt)
	wantPath(t, a, "/game")
	wantText(t, tt, "请输入棋谱名称")
	wantCalls(t, f)
	click(t, tt, "保存")
	if len(f.calls) != 1 || !strings.HasPrefix(f.calls[0], "save online ") {
		t.Fatalf("calls %q", f.calls)
	}
}

// replayAtNine is the replay of a long game on the real core, without an
// account, at move 9 of 24.
func replayAtNine(t *testing.T) *computerGame {
	t.Helper()
	g := replayPage(t, 360, 700, rules.StartFEN, longGame...)
	g.pick("9", "直接跳转")
	g.wantPly(9)
	return g
}

// toLogIn presses 录入棋谱 and goes on to the log-in page.
func (g *computerGame) toLogIn() {
	g.t.Helper()
	g.press("录入棋谱")
	g.pass(time.Second) // the prompt comes up
	wantText(g.t, g.Tester, "登录后可用棋谱")
	g.press("登录 / 注册")
	g.pass(time.Second)
	wantPath(g.t, g.a, "/login")
}

// wantReplay checks the core's replay and the page's: the game, the move and
// the position shown.
func (g *computerGame) wantReplay(ply int, squares [rules.Squares]board.Cell) {
	g.t.Helper()
	wantPath(g.t, g.a, "/records/1")
	r := g.a.Replay.Peek()
	if !r.Active || r.Ply != ply || r.Total != len(longGame) {
		g.t.Fatalf("replay active %v at %d of %d; want %d of %d", r.Active, r.Ply, r.Total, ply, len(longGame))
	}
	if r.Board.Squares != squares {
		g.t.Fatalf("at move %d the position is another", ply)
	}
	wantText(g.t, g.Tester, fmt.Sprintf("%d / %d 步", ply, len(longGame)))
}

// The log-in page over a replay is not the end of the replay: going back from
// it, the game is at the move and the position it was at, the keys work, and
// nothing plays. Leaving the replay itself still closes it.
func TestReplayLogInCanceled(t *testing.T) {
	g := replayAtNine(t)
	fen := g.a.Replay.Peek().Board.Squares
	g.toLogIn()
	if r := g.a.Replay.Peek(); !r.Active || r.Ply != 9 {
		t.Fatalf("on the log-in page the replay is active %v at %d", r.Active, r.Ply)
	}
	g.Key(0, ui.KeyBack)
	g.pass(time.Second)
	g.wantReplay(9, fen)
	wantNoText(t, g.Tester, "登录后可用棋谱", "请输入棋谱名称")
	g.press("下一步")
	g.wantPly(10)
	g.press("上一步")
	g.wantReplay(9, fen)
	g.pass(5 * time.Second)
	g.wantReplay(9, fen)

	// A log-in that failed, then back.
	g.toLogIn()
	g.a.toast("unavailable") // as the core tells of a failed log-in
	g.pass(4 * time.Second)
	wantPath(t, g.a, "/login")
	g.Key(0, ui.KeyBack)
	g.pass(time.Second)
	g.wantReplay(9, fen)

	// Out of the replay for good.
	g.Key(0, ui.KeyBack)
	g.pass(time.Second)
	wantPath(t, g.a, "/records")
	if r := g.a.Replay.Peek(); r.Active {
		t.Errorf("the replay stays open after its page: %+v", r.Ply)
	}
	if u := g.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

// A replay that played stops for the log-in page and stays stopped after it.
func TestReplayLogInWhilePlaying(t *testing.T) {
	g := replayAtNine(t)
	idle := g.Timers()
	g.press("自动播放")
	g.pass(1550 * time.Millisecond)
	g.wantPly(10)
	fen := g.a.Replay.Peek().Board.Squares
	g.toLogIn()
	g.pass(5 * time.Second)
	g.wantPly(10)
	g.Key(0, ui.KeyBack)
	g.pass(5 * time.Second)
	g.wantReplay(10, fen)
	if hasLabel(g.Tester, "停止") {
		t.Error("it still says that it plays")
	}
	if n := g.Timers(); n > idle {
		t.Errorf("%d timers, %d before the play", n, idle)
	}
	g.press("自动播放") // and plays again when asked
	g.pass(1550 * time.Millisecond)
	g.wantPly(11)
}

// The save given up with the log-in stays given up: a log-in of its own later
// ends at home, asks the core for no game and opens no panel.
func TestReplayLogInCanceledThenLogIn(t *testing.T) {
	f, a, tt := start(t)
	publish(f, tt, localUser)
	click(t, tt, "对局记录")
	g := recordGame(3, protocol.SourceComputer, "red", "red", protocol.BySide[string]{Red: "小橘", Black: "电脑"}, "h2e2", "h9g7")
	publishRecords(f, tt, record.Snapshot{Pages: 1, Total: 1, Games: []record.Game{g}})
	click(t, tt, tt.Texts()[slices.IndexFunc(tt.Texts(), func(s string) bool { return strings.HasPrefix(s, "人机对战") })])
	wantPath(t, a, "/records/3")
	replay := local.ReplaySnapshot{Active: true, Board: startBoard(), Ply: 1, Total: 2, Moves: local.MoveNames{{"炮二平五", "马8进7"}, {"炮二平五", "馬8進7"}}}
	f.l.Snapshot(replay)
	tt.Frame()
	click(t, tt, "录入棋谱")
	f.calls = nil
	click(t, tt, "登录 / 注册")
	tt.Advance(time.Second)
	wantPath(t, a, "/login")
	wantCalls(t, f) // the replay stays open under the log-in page
	back(t, a, tt, "/records/3")
	wantCalls(t, f)
	wantText(t, tt, "1 / 2 步")
	back(t, a, tt, "/records")
	wantCalls(t, f, "close replay")
	back(t, a, tt, "/home")

	f.calls = nil
	click(t, tt, "登录 / 注册")
	publish(f, tt, account.Snapshot{State: account.SignedIn, Me: newMe})
	notify(f, tt, core.Navigate{To: core.PageHome})
	tt.Advance(time.Second)
	wantPath(t, a, "/home")
	wantCalls(t, f)
	wantNoText(t, tt, "请输入棋谱名称")
}
