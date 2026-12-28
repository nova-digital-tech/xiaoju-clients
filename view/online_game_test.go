package view

import (
	"fmt"
	"github.com/nova-digital-tech/xiaoju-clients/core/record"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/account"
	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/core/mode"
	"github.com/nova-digital-tech/xiaoju-clients/core/online"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/core/room"
	"github.com/nova-digital-tech/xiaoju-clients/core/settings"
)

// onlineGame is a game at the start, the user Red, Red to move: a free
// xiangqi game with ten minutes and a 60 s move limit, each side with its
// three requests.
func onlineGame() online.Snapshot {
	full := protocol.AsksLeft{Draw: 3, Takeback: 3}
	return online.Snapshot{
		Active: true, GameID: "g1", Game: online.GameXiangqi, Mode: "free", You: rules.Red,
		Players: [2]online.Player{
			rules.Red:   {ID: "u1", Name: "小橘", Level: 3},
			rules.Black: {ID: "u2", Name: "松风"},
		},
		Control:  protocol.Control{BaseMs: 600000, MoveLimitMs: 60000},
		Board:    startBoard(),
		Online:   [2]bool{true, true},
		AsksLeft: [2]protocol.AsksLeft{full, full},
		Clock:    online.Clock{Ms: [2]int64{600000, 600000}},
	}
}

// openOnline shows g on the game page over the mode page it was matched
// from, with the fake core.
func openOnline(t *testing.T, g online.Snapshot) (*fakeCore, *App, *ui.Tester) {
	t.Helper()
	f, a, tt := start(t)
	publish(f, tt, account.Snapshot{State: account.SignedIn, Me: newMe})
	notify(f, tt, core.Navigate{To: core.PageHome})
	notify(f, tt, core.Navigate{To: core.PageMode, Arg: g.Game + "/" + g.Mode})
	publishOnline(f, tt, g)
	notify(f, tt, core.Navigate{To: core.PageGame, Arg: g.GameID})
	wantPath(t, a, "/game/"+g.GameID)
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read untracked: %v", u)
	}
	f.calls = nil
	return f, a, tt
}

func publishOnline(f *fakeCore, tt *ui.Tester, g online.Snapshot) {
	f.l.Snapshot(g)
	tt.Frame()
	tt.Advance(time.Second)
}

// hasLabel reports whether an element has the text or label.
func hasLabel(tt *ui.Tester, label string) bool {
	_, ok := tt.Find(label)
	return ok
}

// The page shows both players with their names, ranks and clocks, the side to
// move lit, and the opponent's clock standing while the user's runs.
func TestOnlineGamePlayers(t *testing.T) {
	g := onlineGame()
	f, a, tt := openOnline(t, g)
	for _, want := range []string{"象棋自由场", "小橘", "松风", "未定级", "10:00", "步时 1:00"} {
		wantText(t, tt, want)
	}
	if !hasLabel(tt, "小橘 轮到走棋") || hasLabel(tt, "松风 轮到走棋") {
		t.Errorf("Red to move is not lit on the user's plate: %q", tt.Texts())
	}
	// The user's clock runs from the server's deadline, rounded up; the other
	// stands.
	now := a.window.Now().UnixMilli()
	g.Clock = online.Clock{Ms: [2]int64{600000, 600000}, Running: true, Active: rules.Red, Deadline: now + 60000}
	publishOnline(f, tt, g)
	tt.Advance(5 * time.Second)
	wantText(t, tt, "9:55")
	wantText(t, tt, "步时 0:55")
	wantText(t, tt, "10:00")
	// A publish with the same clock, its deadline moved by a new time offset, does
	// not start the main time again from the server's value.
	g.Clock.Deadline += 3
	publishOnline(f, tt, g)
	if n := slices.Index(tt.Texts(), "10:00"); n < 0 || slices.Contains(tt.Texts()[n+1:], "10:00") {
		t.Errorf("the user's main time went back to 10:00: %q", tt.Texts())
	}
	// A placed player's rank by its name, an unplaced one 未定级.
	g.Players[rules.Black] = online.Player{ID: "u2", Name: "松风", Level: 1}
	publishOnline(f, tt, g)
	if !tt.HasText("童生") {
		t.Errorf("the placed opponent's rank: %q", tt.Texts())
	}
	g.Players[rules.Black].Level = 0
	publishOnline(f, tt, g)
	wantText(t, tt, "未定级")
}

// 求和 asks after a confirmation that says what is left; once the three are
// used it is grey with its reason.
func TestOnlineGameDraw(t *testing.T) {
	g := onlineGame()
	f, _, tt := openOnline(t, g)
	click(t, tt, "棋局菜单")
	click(t, tt, "求和")
	wantText(t, tt, "对方同意后，本局为和棋。本局还可求和 3 次。")
	click(t, tt, "发送求和")
	if !slices.Contains(f.calls, "ask draw") {
		t.Fatalf("calls %q, want ask draw", f.calls)
	}
	g.AsksLeft[rules.Red].Draw = 0
	publishOnline(f, tt, g)
	f.calls = nil
	click(t, tt, "棋局菜单")
	wantText(t, tt, "次数已用完")
	click(t, tt, "求和")
	if len(f.calls) > 0 || tt.HasText("发送求和") {
		t.Fatalf("a grey 求和 did something: %q", f.calls)
	}
}

// 悔棋 is open in a free or friend xiangqi game and grey, with its reason, in a rated
// game, in jieqi and once its three are used.
func TestOnlineGameUndo(t *testing.T) {
	for name, c := range map[string]struct {
		change func(*online.Snapshot)
		modes  mode.Snapshot
		reason string // "" for open
	}{
		"free":           {func(*online.Snapshot) {}, mode.Snapshot{}, ""},
		"rated":          {func(g *online.Snapshot) { g.Mode = "rated" }, mode.Snapshot{}, "本模式不可悔棋"},
		"rated by rules": {func(g *online.Snapshot) { g.Mode = "rated" }, mode.Snapshot{Loaded: true, Rules: []protocol.ModeRule{{Game: "xiangqi", Mode: "rated", Takeback: true}}}, ""},
		"free by rules":  {func(*online.Snapshot) {}, mode.Snapshot{Loaded: true, Rules: []protocol.ModeRule{{Game: "xiangqi", Mode: "free"}}}, "本模式不可悔棋"},
		"jieqi":          {func(g *online.Snapshot) { g.Game = online.GameJieqi }, mode.Snapshot{}, "揭棋不可悔棋"},
		"friend":         {func(g *online.Snapshot) { g.Mode = "friend" }, mode.Snapshot{Loaded: true, Rules: []protocol.ModeRule{{Game: "xiangqi", Mode: "free"}}}, ""},
		"friend jieqi":   {func(g *online.Snapshot) { g.Mode, g.Game = "friend", online.GameJieqi }, mode.Snapshot{}, "揭棋不可悔棋"},
		"used up":        {func(g *online.Snapshot) { g.AsksLeft[rules.Red].Takeback = 0 }, mode.Snapshot{}, "次数已用完"},
	} {
		t.Run(name, func(t *testing.T) {
			g := onlineGame()
			c.change(&g)
			f, a, tt := openOnline(t, g)
			a.Mode.Set(c.modes)
			tt.Frame()
			click(t, tt, "棋局菜单")
			click(t, tt, "悔棋")
			if c.reason != "" {
				wantText(t, tt, c.reason)
				if tt.HasText("发送请求") {
					t.Fatal("a grey 悔棋 asks")
				}
				return
			}
			wantText(t, tt, "对方同意后，撤回你的上一步。本局还可请求 3 次。")
			click(t, tt, "发送请求")
			if !slices.Contains(f.calls, "ask takeback") {
				t.Fatalf("calls %q", f.calls)
			}
		})
	}
}

// clickPrefix clicks the element whose text starts with prefix, as a line
// whose countdown moves.
func clickPrefix(t *testing.T, tt *ui.Tester, prefix string) {
	t.Helper()
	for _, s := range tt.Texts() {
		if strings.HasPrefix(s, prefix) {
			click(t, tt, s)
			return
		}
	}
	t.Fatalf("no text starting %q: %q", prefix, tt.Texts())
}

// noRequestCalls fails when the calls hold a request action.
func noRequestCalls(t *testing.T, f *fakeCore, after string) {
	t.Helper()
	for _, c := range f.calls {
		if c == "withdraw" || strings.HasPrefix(c, "answer") || c == "online leave" {
			t.Fatalf("%s sent %q", after, f.calls)
		}
	}
}

// The user's request opens P18's waiting dialog. Escape and Back only close
// it; the line over the board opens it again, and 撤回 withdraws.
func TestOnlineGameMyRequest(t *testing.T) {
	g := onlineGame()
	f, a, tt := openOnline(t, g)
	g.Asking, g.Pending = true, online.Ask{Kind: online.AskDraw, From: rules.Red, ExpiresAt: a.window.Now().UnixMilli() + 15000}
	publishOnline(f, tt, g)
	for _, want := range []string{"等待对方回应", "对方 15 秒内未回应，视为拒绝。", "撤回", "回到棋局"} {
		wantText(t, tt, want)
	}
	tt.Advance(5 * time.Second)
	wantText(t, tt, "已等待 5 秒")
	for _, key := range []ui.Key{ui.KeyEscape, ui.KeyBack} {
		tt.Key(0, key)
		tt.Advance(time.Second)
		if tt.HasText("回到棋局") {
			t.Fatalf("key %v leaves the dialog open: %q", key, tt.Texts())
		}
		noRequestCalls(t, f, fmt.Sprint("key ", key))
		if !tt.HasText("回到棋局") {
			clickPrefix(t, tt, "已向对方求和")
		}
		if !tt.HasText("回到棋局") {
			t.Fatalf("the line does not open the dialog again: %q", tt.Texts())
		}
	}
	click(t, tt, "回到棋局")
	noRequestCalls(t, f, "回到棋局")
	clickPrefix(t, tt, "已向对方求和")
	click(t, tt, "撤回")
	if !slices.Equal(f.calls, []string{"withdraw"}) {
		t.Fatalf("calls %q", f.calls)
	}
	// A takeback has its own title.
	g.Pending = online.Ask{Kind: online.AskTakeback, From: rules.Red, ExpiresAt: a.window.Now().UnixMilli() + 15000}
	publishOnline(f, tt, g)
	wantText(t, tt, "等待对方同意悔棋")
	g.Asking = false
	publishOnline(f, tt, g)
	if tt.HasText("回到棋局") || tt.HasText("撤回") {
		t.Errorf("the closed request stays: %q", tt.Texts())
	}
}

// The opponent's request opens a dialog saying what accepting does, with 拒绝
// and 同意; Escape and Back neither refuse nor accept.
func TestOnlineGameTheirRequest(t *testing.T) {
	for kind, want := range map[string][2]string{
		online.AskDraw:     {"松风 请求和棋", "同意后，本局为和棋。15 秒内未回应，视为拒绝。"},
		online.AskTakeback: {"松风 请求悔棋", "同意后，撤回对方的上一步。15 秒内未回应，视为拒绝。"},
	} {
		t.Run(kind, func(t *testing.T) {
			g := onlineGame()
			f, a, tt := openOnline(t, g)
			g.Asking, g.Pending = true, online.Ask{Kind: kind, From: rules.Black, ExpiresAt: a.window.Now().UnixMilli() + 15000}
			publishOnline(f, tt, g)
			wantText(t, tt, want[0])
			wantText(t, tt, want[1])
			wantText(t, tt, "剩余 15 秒")
			tt.Key(0, ui.KeyEscape)
			tt.Advance(time.Second)
			noRequestCalls(t, f, "Escape")
			if tt.HasText(want[0]) {
				t.Fatal("Escape leaves the dialog open")
			}
			clickPrefix(t, tt, "对方请求")
			tt.Key(0, ui.KeyBack)
			tt.Advance(time.Second)
			noRequestCalls(t, f, "Back")
			if tt.HasText(want[0]) {
				t.Fatal("Back leaves the dialog open")
			}
			clickPrefix(t, tt, "对方请求")
			click(t, tt, "拒绝")
			// A new request opens the dialog again.
			g.Pending.ExpiresAt += 20000
			publishOnline(f, tt, g)
			click(t, tt, "同意")
			if !slices.Equal(f.calls, []string{"answer false", "answer true"}) {
				t.Fatalf("calls %q", f.calls)
			}
		})
	}
}

// A lost connection opens 连接中断: 重新连接 closes it and tries at once, 退出 asks whether to
// leave, and Escape leaves nothing. The clocks stand at the moment it was
// lost and take the server's once it is restored.
func TestOnlineGameReconnect(t *testing.T) {
	g := onlineGame()
	f, a, tt := openOnline(t, g)
	now := a.window.Now().UnixMilli()
	g.Clock = online.Clock{Ms: [2]int64{600000, 600000}, Running: true, Active: rules.Red, Deadline: now + 60000}
	publishOnline(f, tt, g)
	tt.Advance(19 * time.Second)
	wantText(t, tt, "9:41")
	wantText(t, tt, "步时 0:41")
	// Lost a second later (publishOnline lets one pass): frozen there.
	g.Reconnecting = true
	publishOnline(f, tt, g)
	tt.Advance(10 * time.Second)
	for _, want := range []string{"连接中断", "网络恢复后可继续本局。60 秒内未连回，本局判负。", "重新连接", "9:40", "步时 0:40"} {
		wantText(t, tt, want)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	noRequestCalls(t, f, "Escape")
	wantText(t, tt, "9:40")
	click(t, tt, "连接中断，正在重新连接…")
	click(t, tt, "重新连接")
	if tt.HasText("网络恢复后可继续本局。60 秒内未连回，本局判负。") || !slices.Equal(f.calls, []string{"reconnect"}) {
		t.Fatalf("重新连接: %q %q", f.calls, tt.Texts())
	}
	f.calls = nil
	// 退出 asks; its confirmation waits for the connection, which a quit needs.
	click(t, tt, "连接中断，正在重新连接…")
	click(t, tt, "退出")
	wantText(t, tt, "确定退出棋局？")
	wantText(t, tt, "连接恢复后才能确认")
	click(t, tt, "确认退出")
	if len(f.calls) > 0 || !tt.HasText("确定退出棋局？") {
		t.Fatalf("a quit while offline: %q %q", f.calls, tt.Texts())
	}
	// The server's game after the reconnect: Black to move, other clocks.
	g.Reconnecting = false
	g.Board.Turn = rules.Black
	g.Clock = online.Clock{Ms: [2]int64{540000, 580000}, Running: true, Active: rules.Black, Deadline: a.window.Now().UnixMilli() + 50000}
	publishOnline(f, tt, g)
	if tt.HasText("连接中断，正在重新连接…") || tt.HasText("重新连接") {
		t.Error("the lost connection is still shown")
	}
	wantText(t, tt, "9:00")
	wantText(t, tt, "9:40")
	wantText(t, tt, "步时 0:50")
	if !hasLabel(tt, "松风 轮到走棋") {
		t.Errorf("the server's side to move is not lit: %q", tt.Texts())
	}
	// Back, the confirmation stays open and now sends the quit, once.
	if tt.HasText("连接中断") || tt.HasText("连接恢复后才能确认") {
		t.Errorf("still offline: %q", tt.Texts())
	}
	click(t, tt, "确认退出")
	if !slices.Equal(f.calls, []string{"online leave"}) {
		t.Fatalf("calls %q", f.calls)
	}
	// The opponent away: when it loses.
	g.ForfeitAt[rules.Black] = a.window.Now().UnixMilli() + 30000
	publishOnline(f, tt, g)
	wantText(t, tt, "对方已断线，30 秒内未连回判负")
}

// Leaving a game under way asks first, then quits it once; the game stands
// until the server answers, and the core goes back without the result.
func TestOnlineGameLeave(t *testing.T) {
	g := onlineGame()
	f, a, tt := openOnline(t, g)
	tt.Key(0, ui.KeyBack)
	tt.Advance(time.Second)
	wantText(t, tt, "确定退出棋局？")
	tt.Key(0, ui.KeyEnter) // 继续对局 has the focus
	tt.Advance(time.Second)
	if len(f.calls) > 0 || tt.HasText("确定退出棋局？") {
		t.Fatalf("继续对局: calls %q, %q", f.calls, tt.Texts())
	}
	tt.Key(0, ui.KeyBack)
	tt.Advance(time.Second)
	click(t, tt, "确认退出")
	if !slices.Equal(f.calls, []string{"online leave"}) {
		t.Fatalf("calls %q", f.calls)
	}
	wantPath(t, a, "/game/g1")
	g.Quitting = true
	publishOnline(f, tt, g)
	tt.Key(0, ui.KeyBack) // nothing is asked or sent again
	tt.Advance(time.Second)
	if tt.HasText("确定退出棋局？") || len(f.calls) != 1 {
		t.Fatalf("while quitting: calls %q, %q", f.calls, tt.Texts())
	}
	g.Over = true
	g.Result = online.Result{Winner: rules.Black, Reason: online.ReasonQuit}
	publishOnline(f, tt, g)
	if hasLabel(tt, "再来一局") {
		t.Errorf("the user's own quit shows a result: %q", tt.Texts())
	}
	// Refused, or lost to another end: the game as it is, with its result.
	g.Quitting, g.Final = false, true
	g.Result = online.Result{Winner: rules.Red, Reason: "resign"}
	publishOnline(f, tt, g)
	wantText(t, tt, "红方胜 · 认输")
	click(t, tt, "退出")
	if !slices.Equal(f.calls, []string{"online leave", "online leave"}) {
		t.Fatalf("calls %q", f.calls)
	}
	wantPath(t, a, "/mode/xiangqi/free")
}

// The questions say what is at stake: that a rated game counts, and what
// becomes of a friend's room, for the host and the guest.
func TestOnlineGameQuestions(t *testing.T) {
	const counts, too, kept = "本局结果计入测评。", "你将同时离开房间。", "房间保留，你将返回房间。"
	for _, c := range []struct {
		name, mode string
		room       room.Snapshot
		want       []string
	}{
		{"free", "free", room.Snapshot{}, nil},
		{"rated", "rated", room.Snapshot{}, []string{counts}},
		{"host", "friend", room.Snapshot{Room: aRoom(nil), Host: true}, []string{kept}},
		{"guest", "friend", room.Snapshot{Room: aRoom(nil)}, []string{too}},
	} {
		t.Run(c.name, func(t *testing.T) {
			for _, id := range []string{settings.SkinPavilion, settings.SkinChunxiao} {
				for _, w := range []float32{360, 640, 1280} {
					g := onlineGame()
					g.Mode = c.mode
					f, _, tt := openOnline(t, g)
					f.l.Snapshot(c.room)
					publishSettings(f, tt, settings.Snapshot{Skin: id})
					tt.Resize(w, 800)
					tt.Frame()
					ask := func(wide, item string) string {
						t.Helper()
						label := wide
						if w < 1280 {
							click(t, tt, "棋局菜单")
							label = item
						}
						click(t, tt, label)
						tt.Advance(time.Second)
						shown := strings.Join(tt.Texts(), "\n")
						tt.Key(0, ui.KeyEscape)
						tt.Advance(time.Second)
						return shown
					}
					leaving, resigning := ask("退出棋局", "退出"), ask("认输", "认输")
					for _, line := range []string{counts, too, kept} {
						if want := slices.Contains(c.want, line); strings.Contains(leaving, line) != want {
							t.Errorf("%s %v, leaving: %q is not %v in %q", id, w, line, want, leaving)
						}
					}
					if !strings.Contains(leaving, "退出视为认输") || !strings.Contains(resigning, "确认后查看结算") ||
						strings.Contains(resigning, counts) != (c.mode == "rated") {
						t.Errorf("%s %v: %q, %q", id, w, leaving, resigning)
					}
					if len(f.calls) > 0 {
						t.Errorf("%s %v: calls %q", id, w, f.calls)
					}
				}
			}
		})
	}
}

// Resigning is confirmed and stays for the result.
func TestOnlineGameResignWide(t *testing.T) {
	g := onlineGame()
	f, a, tt := openOnline(t, g)
	tt.Resize(1280, 800)
	tt.Frame()
	click(t, tt, "认输")
	tt.Advance(time.Second)
	click(t, tt, "确认认输")
	if !slices.Equal(f.calls, []string{"online resign"}) {
		t.Fatalf("calls %q", f.calls)
	}
	g.Over, g.Final = true, true
	g.Result = online.Result{Winner: rules.Black, Reason: "resign"}
	publishOnline(f, tt, g)
	wantPath(t, a, "/game/g1")
	wantText(t, tt, "黑方胜 · 认输")
	if hasLabel(tt, "退出棋局") {
		t.Error("the arrow stays beside the result's own 退出")
	}
}

// The window's close button asks while the game is under way, in any
// connection, and neither answer sends anything.
func TestOnlineGameWindowClose(t *testing.T) {
	quits := catchQuit(t)
	g := onlineGame()
	f, a, tt := openOnline(t, g)
	for _, w := range []float32{360, 640, 1280} {
		tt.Resize(w, 800)
		tt.Frame()
		if a.MayClose() {
			t.Fatal("the window closes on a game under way")
		}
		tt.Advance(time.Second)
		wantText(t, tt, "退出应用后将断开连接，棋钟继续走。\n未及时重连或用时耗尽将判负。")
		click(t, tt, "继续对局")
		tt.Advance(time.Second)
	}
	g.Reconnecting = true
	publishOnline(f, tt, g)
	if a.MayClose() {
		t.Fatal("the window closes while reconnecting")
	}
	tt.Advance(time.Second)
	click(t, tt, "退出应用")
	if *quits != 1 || !a.MayClose() || len(f.calls) > 0 {
		t.Errorf("quits %d, calls %q", *quits, f.calls)
	}
}

// An accepted draw ends as a draw; 再来一局 matches again in the same mode
// from its page.
func TestOnlineGameDrawnAndAgain(t *testing.T) {
	g := onlineGame()
	f, a, tt := openOnline(t, g)
	g.Over, g.Final = true, true
	g.Result = online.Result{Drawn: true, Reason: "draw-agreed"}
	publishOnline(f, tt, g)
	wantText(t, tt, "和棋 · 双方同意和棋")
	wantText(t, tt, "和")
	click(t, tt, "再来一局")
	if !slices.Equal(f.calls, []string{"online leave", "match xiangqi free"}) {
		t.Fatalf("calls %q", f.calls)
	}
	wantPath(t, a, "/mode/xiangqi/free")
	// Back before the core publishes the match cancels it, and the page stays.
	wantText(t, tt, "取消匹配")
	tt.Key(0, ui.KeyBack)
	tt.Advance(time.Second)
	if !slices.Equal(f.calls, []string{"online leave", "match xiangqi free", "cancel match"}) {
		t.Fatalf("calls %q", f.calls)
	}
	wantPath(t, a, "/mode/xiangqi/free")
}

// A rated game's result shows the rating change and the rank; a new rank
// shows apart; before placement the progress.
func TestOnlineGameRating(t *testing.T) {
	cases := []struct {
		name string
		r    online.Rating
		want []string
		not  string
	}{
		{"same rank", online.Rating{Placed: true, PlacedBefore: true, ScoreBefore: 456, ScoreAfter: 472, LevelBefore: 8, LevelAfter: 8}, []string{"举人·中", "456 → 472 分（+16）", "距 举人·上 还差 28 分"}, "新等级"},
		{"lost", online.Rating{Placed: true, PlacedBefore: true, ScoreBefore: 1200, ScoreAfter: 1185, LevelBefore: 13, LevelAfter: 13}, []string{"1,200 → 1,185 分（-15）", "距 进士·二甲 还差 149 分"}, "新等级"},
		{"promoted", online.Rating{Placed: true, PlacedBefore: true, ScoreBefore: 488, ScoreAfter: 506, LevelBefore: 8, LevelAfter: 9}, []string{"488 → 506 分（+18）", "晋升成功 · 新段位举人·上"}, "新等级"},
		{"demoted", online.Rating{Placed: true, PlacedBefore: true, ScoreBefore: 405, ScoreAfter: 390, LevelBefore: 8, LevelAfter: 7}, []string{"405 → 390 分（-15）", "新等级 · 举人·下"}, "晋升"},
		{"drawn", online.Rating{Placed: true, PlacedBefore: true, ScoreBefore: 3300, ScoreAfter: 3300, LevelBefore: 18, LevelAfter: 18}, []string{"状元", "3,300 → 3,300 分（+0）"}, "还差"},
		{"placed", online.Rating{Placed: true, Done: 5, Total: 5, ScoreAfter: 1100, LevelAfter: 13}, []string{"1,100 分", "新等级 · 进士·三甲"}, ""},
		{"placing", online.Rating{Done: 2, Total: 5}, []string{"定级中 2/5"}, "新等级"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := onlineGame()
			g.Mode = "rated"
			f, _, tt := openOnline(t, g)
			g.Over, g.Final = true, true
			g.Result = online.Result{Winner: rules.Red, Reason: "checkmate", Rated: true, Rating: c.r}
			publishOnline(f, tt, g)
			wantText(t, tt, "红方胜 · 绝杀")
			for _, w := range c.want {
				wantText(t, tt, w)
			}
			if c.not != "" && tt.HasText(c.not) {
				t.Errorf("shows %q: %q", c.not, tt.Texts())
			}
		})
	}
}

// In jieqi a dark piece the user took shows what it was; one the opponent
// took stays dark to the user.
func TestOnlineGameJieqiCaptured(t *testing.T) {
	g := onlineGame()
	g.Game = online.GameJieqi
	g.Board.Captured = []board.Cell{
		{Piece: rules.Piece{Color: rules.Black, Kind: rules.Rook}, Dark: true}, // taken by the user, told
		{Piece: rules.Piece{Color: rules.Red}, Dark: true},                     // taken by the opponent, not told
	}
	_, _, tt := openOnline(t, g)
	if !hasLabel(tt, "红方吃子 車") {
		t.Errorf("the user's capture: %q", tt.Texts())
	}
	if !hasLabel(tt, "黑方吃子 暗") {
		t.Errorf("the opponent's capture of a dark piece: %q", tt.Texts())
	}
	wantText(t, tt, "揭棋自由场")
}

// 复盘 on the result of a finished xiangqi game opens the replay of the local record
// it became (product doc 12.2); it does nothing until that record is kept, and a jieqi
// game has none.
func TestOnlineGameReview(t *testing.T) {
	g := onlineGame()
	f, a, tt := openOnline(t, g)
	g.Over, g.Final = true, true
	g.Result = online.Result{Drawn: true, Reason: "draw-agreed"}
	publishOnline(f, tt, g)
	_ = tt.Click("复盘") // no record yet: the button is off
	tt.Advance(time.Second)
	if slices.Contains(f.calls, "replay 7") {
		t.Fatalf("calls %q before the record is kept", f.calls)
	}
	publishRecords(f, tt, record.Snapshot{Pages: 1, Total: 1, Online: map[string]int{"g1": 7}})
	click(t, tt, "复盘")
	if !slices.Contains(f.calls, "records 0") || !slices.Contains(f.calls, "replay 7") {
		t.Fatalf("calls %q", f.calls)
	}
	wantPath(t, a, "/records/7")

	j := onlineGame()
	j.GameID, j.Game = "g2", online.GameJieqi
	f, _, tt = openOnline(t, j)
	j.Over, j.Final = true, true
	j.Result = online.Result{Drawn: true, Reason: "draw-agreed"}
	publishOnline(f, tt, j)
	if hasLabel(tt, "复盘") {
		t.Error("a jieqi game offers 复盘")
	}
	// A passed check says nothing; a failed one says so on the result.
	j.Check = online.CheckPassed
	publishOnline(f, tt, j)
	if tt.HasText("发牌校验未通过，本局结果存疑") {
		t.Error("the check failure shown after a passed check")
	}
	j.Check = online.CheckFailed
	publishOnline(f, tt, j)
	wantText(t, tt, "发牌校验未通过，本局结果存疑")
}

// A press on the board enlarges it to look at the final position; another
// press and the system's Back bring it back. No key changes meanwhile: an
// upright window only puts the text away, whose room the board takes, and a
// wide one keeps all of its result beside the board.
func TestResultPutAway(t *testing.T) {
	g := onlineGame()
	g.Over, g.Final = true, true
	g.Result = online.Result{Drawn: true, Reason: "draw-agreed"}
	const told = "和棋 · 双方同意和棋"
	keys := []string{"再来一局", "录入棋谱", "复盘", "退出"}
	for _, id := range []string{settings.SkinPavilion, settings.SkinChunxiao} {
		for _, z := range [][2]float32{{320, 548}, {360, 700}, {390, 844}, {640, 820}, {820, 1180}, {1280, 800}} {
			f, a, tt := openOnline(t, g)
			publishSettings(f, tt, settings.Snapshot{Skin: id, Coordinates: true})
			publishOnline(f, tt, g)
			publishRecords(f, tt, record.Snapshot{Pages: 1, Total: 1, Online: map[string]int{"g1": 7}})
			tt.Resize(z[0], z[1])
			tt.Advance(time.Second)
			at := func() (r []ui.Rect) {
				for _, k := range keys {
					box, ok := tt.Find(k)
					if !ok {
						t.Fatalf("%s %v: no %q among %q", id, z, k, tt.Texts())
					}
					r = append(r, box)
				}
				return r
			}
			before, small := at(), boxOf(t, tt, fmt.Sprint(id, z), "看棋盘")
			wantText(t, tt, told)

			click(t, tt, "看棋盘")
			tt.Advance(time.Second)
			large := boxOf(t, tt, fmt.Sprint(id, z), "回到结算") // what the enlarged board is called
			if large.W <= small.W {
				t.Errorf("%s %v: the board is %v enlarged, %v before", id, z, large, small)
			}
			if after := at(); !slices.Equal(after, before) {
				t.Errorf("%s %v: the keys move, %v to %v", id, z, before, after)
			}
			if n := len(slices.DeleteFunc(tt.Texts(), func(s string) bool { return s != "回到结算" })); n != 1 {
				t.Errorf("%s %v: 回到结算 %d times in %q", id, z, n, tt.Texts())
			}
			if wide := z[0] > z[1]; wide != tt.HasText(told) {
				t.Errorf("%s %v: the result's text shows %v enlarged", id, z, !wide)
			} else if !wide && large.Y+large.H > before[0].Y {
				t.Errorf("%s %v: the board %v lies on 再来一局 %v", id, z, large, before[0])
			}
			if hasLabel(tt, "沙盘") || hasLabel(tt, "棋局菜单") || hasLabel(tt, "认输") {
				t.Errorf("%s %v: the game's tools show: %q", id, z, tt.Texts())
			}

			tt.ClickAt(ui.Point{X: large.X + large.W/2, Y: large.Y + large.H/2})
			tt.Advance(time.Second)
			if again := boxOf(t, tt, fmt.Sprint(id, z), "看棋盘"); again != small || !tt.HasText(told) ||
				slices.ContainsFunc(f.calls, func(c string) bool { return strings.HasPrefix(c, "online tap") }) {
				t.Fatalf("%s %v: after a press on the board: %v, was %v; calls %q", id, z, again, small, f.calls)
			}
			click(t, tt, "看棋盘")
			tt.Advance(time.Second)
			tt.Key(0, ui.KeyBack) // brings the board back, and leaves nothing
			tt.Advance(time.Second)
			if !hasLabel(tt, "看棋盘") || slices.Contains(f.calls, "online leave") {
				t.Fatalf("%s %v: after Back: %q, calls %q", id, z, tt.Texts(), f.calls)
			}

			// 复盘 works beside the enlarged board too. The replay opens over
			// the game: Back there returns to it, and it is not left.
			click(t, tt, "看棋盘")
			tt.Advance(time.Second)
			click(t, tt, "复盘")
			wantPath(t, a, "/records/7")
			if !a.MayClose() { // the window's close button quits the app
				t.Fatal("the window asks on the replay")
			}
			tt.Key(0, ui.KeyBack)
			tt.Advance(time.Second)
			wantPath(t, a, "/game/g1")
			if !hasLabel(tt, "再来一局") || !a.MayClose() || slices.Contains(f.calls, "online leave") {
				t.Fatalf("%s %v: back from the replay: %q, calls %q", id, z, tt.Texts(), f.calls)
			}
		}
	}

	// A jieqi game has no replay, enlarged or not.
	j := onlineGame()
	j.GameID, j.Game = "g2", online.GameJieqi
	f, _, tt := openOnline(t, j)
	j.Over, j.Final = true, true
	j.Result = online.Result{Drawn: true, Reason: "draw-agreed"}
	publishOnline(f, tt, j)
	click(t, tt, "看棋盘")
	tt.Advance(time.Second)
	if hasLabel(tt, "复盘") || !hasLabel(tt, "再来一局") {
		t.Errorf("jieqi, after 看棋盘: %q", tt.Texts())
	}
}
