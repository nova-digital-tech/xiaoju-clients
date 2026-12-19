package view

import (
	"fmt"
	"strings"
	"testing"
	"time"
	"unicode/utf16"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/account"
	"github.com/nova-digital-tech/xiaoju-clients/core/local"
	"github.com/nova-digital-tech/xiaoju-clients/core/online"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/core/record"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
)

func savedSummary(id, name, source string) protocol.RecordSummary {
	return protocol.RecordSummary{ID: id, Name: name, Source: source,
		PlayedAt: time.Date(2026, 12, 5, 21, 53, 0, 0, time.Local).UnixMilli()}
}

// answer publishes the records module busy with a request, the first page's
// among others, and then s.
func answer(f *fakeCore, tt *ui.Tester, s record.Snapshot) {
	busy := s
	busy.Busy, busy.Listing = true, true
	publishRecords(f, tt, busy)
	publishRecords(f, tt, s)
}

func wantNoNewReads(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
	if d := tt.DisposedMemos(); len(d) > 0 {
		t.Errorf("disposed memos: %v", d)
	}
}

// 录入棋谱 in the result of a xiangqi game offers a name, keeps what was typed
// after a failure, and once saved shows 已录入 and the toast.
func TestSaveFromOnlineResult(t *testing.T) {
	g := onlineGame()
	f, a, tt := openOnline(t, g)
	g.Over, g.Final = true, true
	g.Result = online.Result{Winner: rules.Red, Reason: "resign"}
	publishOnline(f, tt, g)
	click(t, tt, "录入棋谱")
	tt.Advance(time.Second)
	name := locales.SavedNameWith("松风", a.window.Now())
	wantText(t, tt, "象棋自由场 · 共 0 步")
	f.calls = nil
	click(t, tt, "保存")
	wantCalls(t, f, "save online "+name)

	answer(f, tt, record.Snapshot{})
	wantText(t, tt, "保存失败，请重试")
	f.calls = nil
	click(t, tt, "重试")
	wantCalls(t, f, "save online "+name)
	answer(f, tt, record.Snapshot{SavedID: "r1"})
	wantText(t, tt, "已保存到我的棋谱")
	wantText(t, tt, "已录入 ✓")
	if tt.HasText("保存失败，请重试") {
		t.Error("the sheet stays open")
	}
	f.calls = nil
	click(t, tt, "已录入 ✓")
	tt.Advance(time.Second)
	if len(f.calls) > 0 || tt.HasText("请输入棋谱名称") {
		t.Errorf("a saved game saves again: %q", f.calls)
	}
	wantNoNewReads(t, tt)
}

// A jieqi game cannot be kept.
func TestNoSaveFromJieqi(t *testing.T) {
	g := onlineGame()
	g.Game = online.GameJieqi
	f, _, tt := openOnline(t, g)
	g.Over, g.Final = true, true
	g.Result = online.Result{Winner: rules.Red, Reason: "resign"}
	publishOnline(f, tt, g)
	wantText(t, tt, "再来一局")
	if tt.HasText("录入棋谱") {
		t.Error("录入棋谱 after a jieqi game")
	}
}

// From a record's replay the record is saved under the name given; a guest is
// told to log in and nothing is sent.
func TestSaveFromReplay(t *testing.T) {
	for _, guest := range []bool{false, true} {
		t.Run(fmt.Sprint("guest ", guest), func(t *testing.T) {
			f, _, tt := openRecords(t)
			if guest {
				publish(f, tt, account.Snapshot{State: account.SignedIn, Me: guestMe})
			}
			publishRecords(f, tt, record.Snapshot{Pages: 1, Total: 1, Games: []record.Game{
				recordGame(3, protocol.SourceFriend, "red", "red", protocol.BySide[string]{Red: "小橘", Black: "山月"}, "h2e2"),
			}})
			click(t, tt, "好友对战 · 山月")
			f.l.Snapshot(local.ReplaySnapshot{Active: true, Board: startBoard(), Total: 1})
			tt.Frame()
			f.calls = nil
			click(t, tt, "录入棋谱")
			tt.Advance(time.Second)
			if guest {
				wantText(t, tt, "录入、查看和管理棋谱需要登录")
				if len(f.calls) > 0 || tt.HasText("请输入棋谱名称") {
					t.Fatalf("a guest saves: %q", f.calls)
				}
				return
			}
			wantText(t, tt, "好友对战 · 山月 · 共 1 步")
			click(t, tt, "保存")
			wantCalls(t, f, "save record 3 与山月 · 12月5日")
			answer(f, tt, record.Snapshot{Pages: 1, Total: 1, Games: []record.Game{
				recordGame(3, protocol.SourceFriend, "red", "red", protocol.BySide[string]{Red: "小橘", Black: "山月"}, "h2e2"),
			}, SavedID: "r9"})
			wantText(t, tt, "已录入 ✓")
			wantNoNewReads(t, tt)
		})
	}
}

// openSaved goes from the home page to the saved games.
func openSaved(t *testing.T) (*fakeCore, *App, *ui.Tester) {
	t.Helper()
	f, a, tt := start(t)
	notify(f, tt, core.Navigate{To: core.PageHome})
	f.calls = nil
	click(t, tt, "我的棋谱")
	wantPath(t, a, "/saved-games")
	wantCalls(t, f, "saved list")
	return f, a, tt
}

// The list shows each saved game's name, day and kind, and asks for more near
// its end.
func TestSavedGamesList(t *testing.T) {
	f, _, tt := openSaved(t)
	if tt.HasText("暂无棋谱") {
		t.Error("empty before the answer")
	}
	var games []protocol.RecordSummary
	for i := range 12 {
		games = append(games, savedSummary(fmt.Sprint("r", i), fmt.Sprint("车兵残局 ", i), protocol.SourceComputer))
	}
	answer(f, tt, record.Snapshot{Saved: games, More: true})
	wantText(t, tt, "车兵残局 0")
	wantText(t, tt, "12月5日 · 人机对战")
	f.calls = nil
	list, _ := tt.Find("车兵残局 3")
	for range 10 {
		tt.Scroll(ui.Point{X: list.X + list.W/2, Y: list.Y}, 0, 400)
		tt.Advance(time.Second)
	}
	wantCall(t, f, "saved more")
	wantNoNewReads(t, tt)
}

// Without saved games the page says so, and 查看对局记录 shows the records in
// its place.
func TestSavedGamesEmpty(t *testing.T) {
	f, a, tt := openSaved(t)
	answer(f, tt, record.Snapshot{})
	wantText(t, tt, "暂无棋谱")
	click(t, tt, "查看对局记录")
	wantPath(t, a, "/records")
	wantCall(t, f, "records 0")
	a.Router.Back()
	tt.Advance(time.Second)
	wantPath(t, a, "/home")
}

// A first page that failed is not shown as an empty list; 重试 asks again.
func TestSavedGamesListFailed(t *testing.T) {
	f, _, tt := openSaved(t)
	answer(f, tt, record.Snapshot{ListFailed: true})
	wantText(t, tt, "棋谱没有加载出来")
	if tt.HasText("暂无棋谱") {
		t.Error("a failed list shown as empty")
	}
	f.calls = nil
	click(t, tt, "重试")
	wantCalls(t, f, "saved list")
	answer(f, tt, record.Snapshot{Saved: []protocol.RecordSummary{savedSummary("r1", "车兵残局", protocol.SourceFree)}})
	wantText(t, tt, "车兵残局")
	if tt.HasText("棋谱没有加载出来") {
		t.Error("the failure stays")
	}
	wantNoNewReads(t, tt)
}

// The detail replays the saved game; its name changes in place, and deleting
// after the question goes back to the list and closes the replay.
func TestSavedGameDetail(t *testing.T) {
	f, a, tt := openSaved(t)
	row := savedSummary("r1", "车兵残局", protocol.SourceSimulation)
	answer(f, tt, record.Snapshot{Saved: []protocol.RecordSummary{row}})
	f.calls = nil
	click(t, tt, "车兵残局")
	wantPath(t, a, "/saved-games/r1")
	wantCalls(t, f, "saved open r1")
	detail := protocol.Record{RecordSummary: row, StartFEN: rules.StartFEN, Moves: []string{"h2e2", "h9g7"}}
	answer(f, tt, record.Snapshot{Saved: []protocol.RecordSummary{row}, Detail: &detail})
	f.l.Snapshot(local.ReplaySnapshot{Active: true, Board: startBoard(), Total: 2})
	tt.Frame()
	wantText(t, tt, "车兵残局 · 共 2 步")
	wantText(t, tt, "第 0 / 2 步")
	f.calls = nil
	click(t, tt, "下一步")
	wantCalls(t, f, "replay next")

	// The name, changed in place.
	click(t, tt, "更多操作")
	tt.Advance(time.Second)
	click(t, tt, "修改名称")
	tt.Advance(time.Second)
	for range len([]rune("车兵残局")) {
		tt.Key(0, ui.KeyBackspace)
	}
	tt.Type("车马残局")
	f.calls = nil
	click(t, tt, "保存")
	wantCalls(t, f, "saved rename r1 车马残局")
	renamed := detail
	renamed.Name = "车马残局"
	answer(f, tt, record.Snapshot{Saved: []protocol.RecordSummary{renamed.RecordSummary}, Detail: &renamed})
	wantText(t, tt, "车马残局 · 共 2 步")
	if tt.HasText("取消") {
		t.Error("still renaming")
	}

	// Deleting, after the question.
	click(t, tt, "更多操作")
	tt.Advance(time.Second)
	click(t, tt, "删除棋谱")
	tt.Advance(time.Second)
	wantText(t, tt, "删除这份棋谱？")
	f.calls = nil
	click(t, tt, "删除")
	wantCalls(t, f, "saved delete r1")
	answer(f, tt, record.Snapshot{})
	wantPath(t, a, "/saved-games")
	wantCall(t, f, "close replay")
	wantText(t, tt, "暂无棋谱")
	if !strings.Contains(strings.Join(f.calls, ","), "close replay") {
		t.Errorf("calls %q", f.calls)
	}
	wantNoNewReads(t, tt)
}

// The list opened while a save is under way waits for its own first page:
// the save ending, well or not, shows neither an empty list nor a failure,
// and the page shows the games the server has once that page arrives.
func TestSavedGamesListAfterSave(t *testing.T) {
	for _, saveOK := range []bool{true, false} {
		f, _, tt := openSaved(t)
		waiting := record.Snapshot{Busy: true, Listing: true, ListFailed: true}
		publishRecords(f, tt, waiting)
		ended := record.Snapshot{Listing: true, ListFailed: true}
		if saveOK {
			ended.Saved = []protocol.RecordSummary{savedSummary("r3", "新棋谱", protocol.SourceComputer)}
		}
		publishRecords(f, tt, ended)
		if tt.HasText("暂无棋谱") || tt.HasText("棋谱没有加载出来") {
			t.Errorf("save %v: the save's end taken for the list's answer", saveOK)
		}
		ended.Busy = true // the first page's request goes out
		publishRecords(f, tt, ended)
		publishRecords(f, tt, record.Snapshot{Saved: []protocol.RecordSummary{
			savedSummary("r2", "车兵残局", protocol.SourceFree), savedSummary("r1", "马炮残局", protocol.SourceFree)}})
		wantText(t, tt, "车兵残局")
		wantText(t, tt, "马炮残局")
		wantNoNewReads(t, tt)
	}
}

// 沙盘 does nothing before the saved game's replay is open, and then opens on
// it.
func TestSavedGameSandboxWaitsForDetail(t *testing.T) {
	f, a, tt := openSaved(t)
	row := savedSummary("r1", "车兵残局", protocol.SourceFree)
	answer(f, tt, record.Snapshot{Saved: []protocol.RecordSummary{row}})
	click(t, tt, "车兵残局")
	wantPath(t, a, "/saved-games/r1")
	f.calls = nil
	click(t, tt, "沙盘")
	tt.Advance(time.Second)
	if len(f.calls) != 0 || tt.HasText("撤回") {
		t.Fatalf("沙盘 before the detail: calls %q", f.calls)
	}
	detail := protocol.Record{RecordSummary: row, StartFEN: rules.StartFEN, Moves: []string{"h2e2"}}
	answer(f, tt, record.Snapshot{Saved: []protocol.RecordSummary{row}, Detail: &detail})
	f.l.Snapshot(local.ReplaySnapshot{Active: true, Board: startBoard(), Total: 1})
	tt.Frame()
	click(t, tt, "沙盘")
	wantCalls(t, f, "replay sandbox")
	wantNoNewReads(t, tt)
}

// The name offered fits the name field in every language, and is saved as
// offered: a long kind title or opponent name is cut, the date kept.
func TestSavedNameFitsTheField(t *testing.T) {
	for _, c := range []struct {
		game record.Game
		row  string
		want string
	}{
		{recordGame(4, protocol.SourceComputer, "red", "red", protocol.BySide[string]{Red: "小橘"}, "h2e2"),
			"Play the computer", "save record 4 Play the co… · Dec 5"},
		{recordGame(5, protocol.SourceFriend, "red", "red", protocol.BySide[string]{Red: "小橘", Black: "Moonlight over the river"}, "h2e2"),
			"Play a friend · Moonlight over the river", "save record 5 vs Moonligh… · Dec 5"},
		{recordGame(6, protocol.SourceFriend, "red", "red", protocol.BySide[string]{Red: "小橘", Black: "😀😀😀😀😀😀"}, "h2e2"),
			"Play a friend · 😀😀😀😀😀😀", "save record 6 vs 😀😀😀😀… · Dec 5"},
	} {
		f, _, tt := openRecords(t)
		tt.SetLocale("en")
		publishRecords(f, tt, record.Snapshot{Pages: 1, Total: 1, Games: []record.Game{c.game}})
		click(t, tt, c.row)
		f.l.Snapshot(local.ReplaySnapshot{Active: true, Board: startBoard(), Total: 1})
		tt.Frame()
		f.calls = nil
		click(t, tt, "Save game")
		tt.Advance(time.Second)
		click(t, tt, "Save")
		wantCalls(t, f, c.want)
		// MyGo's MaxLength counts UTF-16 code units.
		if n := len(utf16.Encode([]rune(strings.TrimPrefix(c.want, fmt.Sprintf("save record %d ", c.game.ID))))); n > 20 {
			t.Errorf("%q is %d units long", c.want, n)
		}
	}
}

// A guest opponent's name in a local record follows the language in the
// list, the replay and the name offered; a registered user named like a
// guest, or a record written before the flag, keeps the name as written.
func TestRecordGuestOpponent(t *testing.T) {
	guest := recordGame(7, protocol.SourceFree, "red", "red", protocol.BySide[string]{Red: "小橘", Black: "游客0042"}, "h2e2")
	guest.Guests.Black = true
	named := recordGame(8, protocol.SourceFree, "red", "red", protocol.BySide[string]{Red: "小橘", Black: "游客0007"}, "h2e2")
	for _, c := range []struct {
		lang, row, header, save string
	}{
		{"en", "Xiangqi free play · Guest 0042", "Xiangqi free play · Guest 0042 · Dec 5 · 1 move", "save record 7 vs Guest 00… · Dec 5"},
		{"zh-Hant", "象棋自由場 · 遊客0042", "象棋自由場 · 遊客0042 · 12月5日 · 共 1 步", "save record 7 與遊客0042 · 12月5日"},
	} {
		t.Run(c.lang, func(t *testing.T) {
			f, _, tt := openRecords(t)
			tt.SetLocale(c.lang)
			publishRecords(f, tt, record.Snapshot{Pages: 1, Total: 2, Games: []record.Game{guest, named}})
			wantText(t, tt, c.row)
			wantText(t, tt, strings.SplitN(c.row, " · ", 2)[0]+" · 游客0007")
			click(t, tt, c.row)
			f.l.Snapshot(local.ReplaySnapshot{Active: true, Board: startBoard(), Total: 1})
			tt.Frame()
			wantText(t, tt, c.header)
			f.calls = nil
			click(t, tt, map[string]string{"en": "Save game", "zh-Hant": "錄入棋譜"}[c.lang])
			tt.Advance(time.Second)
			click(t, tt, map[string]string{"en": "Save", "zh-Hant": "保存"}[c.lang])
			wantCalls(t, f, c.save)
		})
	}
}
