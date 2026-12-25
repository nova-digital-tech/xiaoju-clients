package view

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/account"
	"github.com/nova-digital-tech/xiaoju-clients/core/local"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/core/record"
	"github.com/nova-digital-tech/xiaoju-clients/platform/mock"
)

// recordGame is a finished record; winner "" is a draw.
func recordGame(id int, source, side, winner string, players protocol.BySide[string], moves ...string) record.Game {
	reason := "resign"
	g := record.Game{ID: id, Side: side, RecordInput: protocol.RecordInput{Source: source, StartFEN: rules.StartFEN, Moves: moves, Players: players,
		PlayedAt: time.Date(2026, 12, 5, 21, 53, 0, 0, time.Local).UnixMilli()}}
	g.Result.Reason = &reason
	if winner != "" {
		g.Result.Winner = &winner
	}
	return g
}

func rated(g record.Game, change int) record.Game {
	g.RatingChange = &change
	return g
}

func publishRecords(f *fakeCore, tt *ui.Tester, s record.Snapshot) {
	f.l.Snapshot(s)
	tt.Frame()
	tt.Advance(time.Second)
}

// openRecords goes from the home page to the records page.
func openRecords(t *testing.T) (*fakeCore, *App, *ui.Tester) {
	t.Helper()
	f, a, tt := start(t)
	publish(f, tt, account.Snapshot{State: account.SignedIn, Me: newMe})
	notify(f, tt, core.Navigate{To: core.PageHome})
	click(t, tt, "对局记录")
	wantPath(t, a, "/records")
	wantCall(t, f, "records 0")
	return f, a, tt
}

// The list shows each record's kind and opponent, time, side, moves and
// result seal, and turns the pages the core gives.
func TestRecordsList(t *testing.T) {
	f, _, tt := openRecords(t)
	publishRecords(f, tt, record.Snapshot{Page: 0, Pages: 2, Total: 12, Games: []record.Game{
		recordGame(12, protocol.SourceComputer, "red", "red", protocol.BySide[string]{Red: "小橘"}, "h2e2"),
		recordGame(11, protocol.SourceFree, "black", "", protocol.BySide[string]{Red: "松风", Black: "小橘"}, "h2e2", "h9g7"),
		rated(recordGame(10, protocol.SourceRated, "red", "black", protocol.BySide[string]{Red: "小橘", Black: "阿七"}), -8),
		rated(recordGame(9, protocol.SourceRated, "red", "red", protocol.BySide[string]{Red: "小橘", Black: "阿七"}), 12),
	}})
	for _, want := range []string{"对局记录 · 12 场", "人机对战", "12月5日 21:53 · 执红 · 1 步", "象棋自由场 · 松风", "12月5日 21:53 · 执黑 · 2 步", "棋力测评 · 阿七", "-8", "+12", "1 / 2"} {
		wantText(t, tt, want)
	}
	// Dates and counts follow the language.
	tt.SetLocale("en")
	for _, want := range []string{"Game records · 12", "Dec 5, 9:53 PM · Red · 1 move", "Dec 5, 9:53 PM · Black · 2 moves"} {
		wantText(t, tt, want)
	}
	tt.SetLocale("zh-Hant")
	wantText(t, tt, "12月5日 下午9:53 · 執紅 · 1 步")
	tt.SetLocale("zh-Hans")
	for _, seal := range []string{"胜", "和", "负"} {
		if !hasLabel(tt, seal) {
			t.Errorf("no seal %s: %q", seal, tt.Texts())
		}
	}
	f.calls = nil
	click(t, tt, "‹ 上一页") // the first page has none before it
	click(t, tt, "下一页 ›")
	wantCalls(t, f, "records 1")
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

// Without records the page says so, and 去下一局 goes back home.
func TestRecordsEmpty(t *testing.T) {
	f, a, tt := openRecords(t)
	publishRecords(f, tt, record.Snapshot{})
	wantText(t, tt, "暂无对局记录")
	click(t, tt, "去下一局")
	wantPath(t, a, "/home")
}

// A record opens its replay, paused at its start: the step keys and 从这里下 call
// the core, the replay has no other tools, and leaving closes it.
func TestRecordReplay(t *testing.T) {
	f, a, tt := openRecords(t)
	publishRecords(f, tt, record.Snapshot{Pages: 1, Total: 1, Games: []record.Game{
		recordGame(3, protocol.SourceFriend, "red", "red", protocol.BySide[string]{Red: "小橘", Black: "山月"}, "h2e2", "h9g7"),
	}})
	click(t, tt, "好友对战 · 山月")
	wantPath(t, a, "/records/3")
	wantCall(t, f, "replay 3")
	f.l.Snapshot(local.ReplaySnapshot{Active: true, Board: startBoard(), Total: 2, Moves: local.MoveNames{{"炮二平五", "马8进7"}, {"炮二平五", "馬8進7"}}})
	tt.Frame()
	wantText(t, tt, "好友对战 · 山月 · 12月5日 · 共 2 步")
	wantText(t, tt, "0 / 2 步")
	f.calls = nil
	tt.Advance(5 * time.Second)
	for _, key := range []string{"起始", "上一步", "下一步", "末步"} {
		if r, ok := tt.Find(key); !ok || r.H < 44 || r.W < 44 {
			t.Errorf("%s is %v, want 44 by 44 at least", key, r)
		}
		click(t, tt, key)
	}
	wantCalls(t, f, "replay step 1", "replay jump 2") // nothing before the start
	for _, gone := range []string{"局面推演", "沙盘", "收起"} {
		if hasLabel(tt, gone) {
			t.Errorf("the replay has %s", gone)
		}
	}
	click(t, tt, "从这里下")
	wantCall(t, f, "replay sandbox")
	f.calls = nil
	tt.Key(0, ui.KeyBack) // out of the trial, not of the page
	tt.Advance(time.Second)
	wantCalls(t, f, "close sandbox")
	wantPath(t, a, "/records/3")
	tt.Key(0, ui.KeyBack)
	tt.Advance(time.Second)
	wantPath(t, a, "/records")
	wantCall(t, f, "close replay")
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

// replayCore opens the app on the real core at the home page and a replay of
// moves at /records/<id>. Signed out there are no records, so the replay comes
// from OpenReplay, as the row's ReplayRecord would open it.
func replayCore(t *testing.T) *computerGame {
	t.Helper()
	clk := mock.NewClock(time.Unix(1000, 0))
	c := core.New(core.Platform{
		Storage: mock.NewStorage(), Secure: mock.NewSecureStorage(), Clock: clk,
		Socket: mock.NewServer(), Login: mock.NewLogin(), App: mock.App{},
	})
	t.Cleanup(c.Close)
	a := New(c)
	g := &computerGame{Tester: ui.NewTester(a.View, 360, 740), t: t, a: a, core: c, clk: clk}
	t.Cleanup(g.Close)
	g.SetLocale("zh-Hans")
	g.sync()
	a.navigate(core.Navigate{To: core.PageHome})
	g.sync()
	return g
}

// openReplay shows a replay of moves at /records/<id>.
func (g *computerGame) openReplay(id string, moves ...string) {
	g.t.Helper()
	g.openMoves("/records/"+id, moves...)
}

func (g *computerGame) openMoves(path string, moves ...string) {
	g.t.Helper()
	var ms []rules.Move
	for _, s := range moves {
		ms = append(ms, parseMove(g.t, s))
	}
	if err := g.core.OpenReplay(rules.StartFEN, ms); err != nil {
		g.t.Fatal(err)
	}
	g.a.Router.Push(path)
	g.sync()
}

// Back before the core's first replay snapshot still closes the replay, after
// the request that opens it.
func TestReplayBackBeforeSnapshot(t *testing.T) {
	f, a, tt := openRecords(t)
	publishRecords(f, tt, record.Snapshot{Pages: 1, Total: 1, Games: []record.Game{
		recordGame(3, protocol.SourceFriend, "red", "red", protocol.BySide[string]{Red: "小橘", Black: "山月"}, "h2e2"),
	}})
	f.calls = nil
	click(t, tt, "好友对战 · 山月")
	tt.Key(0, ui.KeyBack)
	tt.Advance(time.Second)
	wantPath(t, a, "/records")
	wantCalls(t, f, "replay 3", "close replay")
}

// On the real core, the step keys reach every move of a game, forward and
// back.
func TestReplayEveryMove(t *testing.T) {
	g := replayCore(t)
	texts := []string{"h2e2", "h9g7", "h0g2", "i9h9"}
	g.openReplay("1", texts...)
	a := g.a
	moves := make([]rules.Move, len(texts))
	for i, s := range texts {
		moves[i] = parseMove(t, s)
	}
	// positions[i] is the board after i moves.
	game, _ := rules.NewGame(rules.StartFEN, rules.Options{})
	positions := []string{game.FEN()}
	for _, m := range moves {
		if err := game.Play(m); err != nil {
			t.Fatal(err)
		}
		positions = append(positions, game.FEN())
	}
	check := func(ply int) {
		t.Helper()
		r := a.Replay.Peek()
		if r.Ply != ply {
			t.Fatalf("ply %d, want %d", r.Ply, ply)
		}
		want, _ := local.EditorFrom(positions[ply])
		for sq, p := range want.Snapshot().Squares {
			if r.Board.Squares[sq].Piece != p {
				t.Fatalf("ply %d: square %d holds %v, want %v", ply, sq, r.Board.Squares[sq].Piece, p)
			}
		}
	}
	check(0)
	for i := 1; i <= len(moves); i++ {
		click(t, g.Tester, "下一步")
		g.sync()
		check(i)
	}
	for i := len(moves) - 1; i >= 0; i-- {
		click(t, g.Tester, "上一步")
		g.sync()
		check(i)
	}
	click(t, g.Tester, "末步")
	g.sync()
	check(len(moves))
	click(t, g.Tester, "起始")
	g.sync()
	check(0)
}

// 局面推演 of a saved game opens the simulation on the position shown. Back from
// it, set up or played, returns to the replay at the same move, paused.
func TestReplayToEditorExits(t *testing.T) {
	g := replayCore(t)
	g.a.Record.Set(record.Snapshot{Detail: &protocol.Record{RecordSummary: savedSummary("1", "车兵残局", protocol.SourceFree)}})
	g.openMoves("/saved-games/1", "h2e2", "h9g7", "h0g2")
	click(t, g.Tester, "下一步")
	click(t, g.Tester, "下一步")
	g.sync()
	click(t, g.Tester, "棋谱管理")
	click(t, g.Tester, "局面推演")
	g.sync()
	wantPath(t, g.a, "/game/editor")
	if !g.study().Active {
		t.Fatal("the editor is not open")
	}
	g.Key(0, ui.KeyBack)
	g.sync()
	wantPath(t, g.a, "/saved-games/1")
	if r := g.a.Replay.Peek(); !r.Active || r.Ply != 2 {
		t.Fatalf("back from the editor: replay %+v, want move 2", r)
	}

	click(t, g.Tester, "棋谱管理")
	click(t, g.Tester, "局面推演")
	g.sync()
	click(t, g.Tester, "开始模拟")
	g.sync()
	if !g.study().Playing {
		t.Fatal("not started")
	}
	g.play("b0c2")
	click(t, g.Tester, "返回")
	g.sync()
	g.shot("study-ask-quit")
	wantPath(t, g.a, "/game/editor")
	click(t, g.Tester, "直接返回")
	g.sync()
	wantPath(t, g.a, "/saved-games/1")
	if r := g.a.Replay.Peek(); !r.Active || r.Ply != 2 || g.study().Active {
		t.Fatalf("back from the game: replay %+v, want move 2", r)
	}
	if u := g.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

// Back from the replay to the list closes it.
func TestReplayBackCloses(t *testing.T) {
	g := replayCore(t)
	g.a.Router.Push("/records")
	g.sync()
	g.openReplay("1", "h2e2")
	g.Key(0, ui.KeyBack)
	g.sync()
	wantPath(t, g.a, "/records")
	if g.a.Replay.Peek().Active {
		t.Fatal("the replay stays open")
	}
}
