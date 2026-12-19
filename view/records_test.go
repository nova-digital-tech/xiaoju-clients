package view

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core"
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

func publishRecords(f *fakeCore, tt *ui.Tester, s record.Snapshot) {
	f.l.Snapshot(s)
	tt.Frame()
	tt.Advance(time.Second)
}

// openRecords goes from the home page to the records page.
func openRecords(t *testing.T) (*fakeCore, *App, *ui.Tester) {
	t.Helper()
	f, a, tt := start(t)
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
		recordGame(10, protocol.SourceRated, "red", "black", protocol.BySide[string]{Red: "小橘", Black: "阿七"}),
	}})
	for _, want := range []string{"对局记录 · 12 场", "人机对战", "12/05 21:53 · 执红 · 1 步", "象棋自由场 · 松风", "12/05 21:53 · 执黑 · 2 步", "棋力测评 · 阿七", "1 / 2"} {
		wantText(t, tt, want)
	}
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

// A record opens its replay: the step keys, 局面推演 into the editor and 沙盘
// call the core; leaving closes the replay.
func TestRecordReplay(t *testing.T) {
	f, a, tt := openRecords(t)
	publishRecords(f, tt, record.Snapshot{Pages: 1, Total: 1, Games: []record.Game{
		recordGame(3, protocol.SourceFriend, "red", "red", protocol.BySide[string]{Red: "小橘", Black: "山月"}, "h2e2", "h9g7"),
	}})
	click(t, tt, "好友对战 · 山月")
	wantPath(t, a, "/records/3")
	wantCall(t, f, "replay 3")
	f.l.Snapshot(local.ReplaySnapshot{Active: true, Board: startBoard(), Total: 2})
	tt.Frame()
	wantText(t, tt, "好友对战 · 山月 · 12/05 · 共 2 步")
	wantText(t, tt, "第 0 / 2 步")
	f.calls = nil
	for _, key := range []string{"起始", "上一步", "下一步", "末步"} {
		click(t, tt, key)
	}
	wantCalls(t, f, "replay next", "replay last") // nothing before the start
	click(t, tt, "沙盘")
	wantCall(t, f, "replay sandbox")
	click(t, tt, "关闭")
	f.calls = nil
	click(t, tt, "局面推演")
	wantCalls(t, f, "replay editor")
	wantPath(t, a, "/game/editor")
	a.Router.Back()
	tt.Advance(time.Second)
	wantPath(t, a, "/records/3")
	tt.Key(0, ui.KeyBack)
	tt.Advance(time.Second)
	wantPath(t, a, "/records")
	wantCall(t, f, "close replay")
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

// On the real core, the step keys reach every move of a game, forward and
// back.
func TestReplayEveryMove(t *testing.T) {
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
	a.Router.Push("/records/1") // no record 1 while signed out: the replay comes from OpenReplay
	g.sync()

	var moves []rules.Move
	for _, s := range []string{"h2e2", "h9g7", "h0g2", "i9h9"} {
		moves = append(moves, parseMove(t, s))
	}
	if err := c.OpenReplay(rules.StartFEN, moves); err != nil {
		t.Fatal(err)
	}
	g.sync()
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
