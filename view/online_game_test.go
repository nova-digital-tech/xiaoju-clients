package view

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/core/mode"
	"github.com/nova-digital-tech/xiaoju-clients/core/online"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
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
			rules.Black: {ID: "u2", Name: "松风", Guest: true},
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
	notify(f, tt, core.Navigate{To: core.PageHome})
	notify(f, tt, core.Navigate{To: core.PageMode, Arg: g.Game + "/" + g.Mode})
	publishOnline(f, tt, g)
	notify(f, tt, core.Navigate{To: core.PageGame, Arg: g.GameID})
	wantPath(t, a, "/game/"+g.GameID)
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read untracked: %v", u)
	}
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
	for _, want := range []string{"象棋自由场", "小橘", "松风", "游客", "10:00", "步时 1:00"} {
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
	// A placed player's rank by its name, an unplaced one 未定级.
	g.Players[rules.Black] = online.Player{ID: "u2", Name: "松风", Level: 1}
	publishOnline(f, tt, g)
	if tt.HasText("游客") || !tt.HasText("童生") {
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

// 悔棋 is open in a free xiangqi game and grey, with its reason, in a rated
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

// The user's request waits with 撤回; the opponent's has 拒绝 and 同意.
func TestOnlineGameRequests(t *testing.T) {
	g := onlineGame()
	f, a, tt := openOnline(t, g)
	now := a.window.Now().UnixMilli()
	g.Asking, g.Pending = true, online.Ask{Kind: online.AskDraw, From: rules.Red, ExpiresAt: now + 15000}
	publishOnline(f, tt, g)
	wantText(t, tt, "已向对方求和，等待回应 15 秒")
	tt.Advance(5 * time.Second)
	wantText(t, tt, "已向对方求和，等待回应 10 秒")
	click(t, tt, "撤回")
	if !slices.Equal(f.calls, []string{"withdraw"}) {
		t.Fatalf("calls %q", f.calls)
	}
	g.Pending = online.Ask{Kind: online.AskTakeback, From: rules.Black, ExpiresAt: a.window.Now().UnixMilli() + 15000}
	publishOnline(f, tt, g)
	wantText(t, tt, "对方请求悔棋，15 秒内回应")
	click(t, tt, "拒绝")
	click(t, tt, "同意")
	if !slices.Equal(f.calls, []string{"withdraw", "answer false", "answer true"}) {
		t.Fatalf("calls %q", f.calls)
	}
	g.Asking = false
	publishOnline(f, tt, g)
	if tt.HasText("同意") || tt.HasText("撤回") {
		t.Errorf("the closed request stays: %q", tt.Texts())
	}
}

// While the connection is lost the page says so and the clocks stand; once
// restored the server's position and clocks show.
func TestOnlineGameReconnect(t *testing.T) {
	g := onlineGame()
	f, a, tt := openOnline(t, g)
	now := a.window.Now().UnixMilli()
	g.Clock = online.Clock{Ms: [2]int64{600000, 600000}, Running: true, Active: rules.Red, Deadline: now + 60000}
	g.Reconnecting = true
	publishOnline(f, tt, g)
	tt.Advance(5 * time.Second)
	wantText(t, tt, "连接中断，正在重新连接…")
	wantText(t, tt, "10:00")
	// The server's game after the reconnect: Black to move, other clocks.
	g.Reconnecting = false
	g.Board.Turn = rules.Black
	g.Clock = online.Clock{Ms: [2]int64{540000, 580000}, Running: true, Active: rules.Black, Deadline: a.window.Now().UnixMilli() + 60000}
	publishOnline(f, tt, g)
	if tt.HasText("连接中断，正在重新连接…") {
		t.Error("the lost connection is still shown")
	}
	wantText(t, tt, "9:00")
	wantText(t, tt, "9:40")
	if !hasLabel(tt, "松风 轮到走棋") {
		t.Errorf("the server's side to move is not lit: %q", tt.Texts())
	}
	// The opponent away: when it loses.
	g.ForfeitAt[rules.Black] = a.window.Now().UnixMilli() + 30000
	publishOnline(f, tt, g)
	wantText(t, tt, "对方已断线，30 秒内未连回判负")
}

// Leaving a game under way asks first, then quits it; the result follows
// from the server and 返回 closes it.
func TestOnlineGameLeave(t *testing.T) {
	g := onlineGame()
	f, a, tt := openOnline(t, g)
	tt.Key(0, ui.KeyBack)
	tt.Advance(time.Second)
	wantText(t, tt, "退出后本局判负。")
	if len(f.calls) > 0 {
		t.Fatalf("leaving did not ask: %q", f.calls)
	}
	click(t, tt, "确认退出")
	if !slices.Equal(f.calls, []string{"online leave"}) {
		t.Fatalf("calls %q", f.calls)
	}
	wantPath(t, a, "/game/g1")
	g.Over, g.Final = true, true
	g.Result = online.Result{Winner: rules.Black, Reason: "quit"}
	publishOnline(f, tt, g)
	wantText(t, tt, "黑方胜 · 主动退出")
	click(t, tt, "返回")
	if !slices.Equal(f.calls, []string{"online leave", "online leave"}) {
		t.Fatalf("calls %q", f.calls)
	}
	wantPath(t, a, "/mode/xiangqi/free")
}

// In a rated game leaving warns of the rating.
func TestOnlineGameLeaveRated(t *testing.T) {
	g := onlineGame()
	g.Mode = "rated"
	_, _, tt := openOnline(t, g)
	click(t, tt, "棋局菜单")
	click(t, tt, "退出")
	wantText(t, tt, "退出后本局判负，测评分将会变化。")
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
		{"same rank", online.Rating{Placed: true, PlacedBefore: true, ScoreBefore: 1200, ScoreAfter: 1216, LevelBefore: 2, LevelAfter: 2}, []string{"测评分", "1,200 → 1,216 分（+16）"}, "新等级"},
		{"lost", online.Rating{Placed: true, PlacedBefore: true, ScoreBefore: 1200, ScoreAfter: 1185, LevelBefore: 2, LevelAfter: 2}, []string{"1,200 → 1,185 分（-15）"}, "新等级"},
		{"promoted", online.Rating{Placed: true, PlacedBefore: true, ScoreBefore: 1290, ScoreAfter: 1308, LevelBefore: 2, LevelAfter: 3}, []string{"1,290 → 1,308 分（+18）", "新等级"}, ""},
		{"placed", online.Rating{Placed: true, Done: 5, Total: 5, ScoreAfter: 1100, LevelAfter: 1}, []string{"1,100 分", "新等级"}, ""},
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
