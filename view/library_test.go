package view

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core/account"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/core/record"
)

// shelf is five saved games over two months and one without a date; how many
// moves they have is known of two.
func shelf() record.Snapshot {
	day := func(m time.Month, d int) int64 {
		return time.Date(2026, m, d, 12, 0, 0, 0, time.Local).UnixMilli()
	}
	s := record.Snapshot{Plies: map[string]int{"a": 32, "c": 0}}
	for _, g := range []struct {
		id, name string
		at       int64
	}{{"a", "春季赛 甲", day(12, 5)}, {"b", "Final", day(11, 2)}, {"e", "无日期", 0}, {"c", "车兵残局", day(11, 20)}, {"d", "春季赛 乙", day(12, 9)}} {
		s.Saved = append(s.Saved, protocol.RecordSummary{ID: g.id, Name: g.name, Source: protocol.SourceFree, PlayedAt: g.at})
	}
	return s
}

// jobDone publishes the end of the work the page asked for last.
func jobDone(f *fakeCore, tt *ui.Tester, s record.Snapshot, j record.Job) {
	j.Tag = f.tag
	s.Job = j
	publishRecords(f, tt, s)
	s.Job = record.Job{}
	publishRecords(f, tt, s)
	tt.Advance(time.Second)
}

func menuPress(t *testing.T, tt *ui.Tester, row string) {
	t.Helper()
	click(t, tt, "更多操作")
	tt.Advance(time.Second)
	click(t, tt, row)
	tt.Advance(time.Second)
}

// The games stand by month, the latest first, and the search finds names in
// any case.
func TestLibraryMonthsAndSearch(t *testing.T) {
	f, a, tt := openSaved(t)
	answer(f, tt, shelf())
	last := float32(0)
	for _, want := range []string{"2026年12月", "春季赛 乙", "春季赛 甲", "2026年11月", "车兵残局", "Final", "日期未知", "无日期"} {
		r, ok := tt.Find(want)
		if !ok || r.Y <= last {
			t.Fatalf("%s at %v, %v, after %v: %q", want, r, ok, last, tt.Texts())
		}
		last = r.Y
	}
	wantText(t, tt, "12月5日 · 共 32 步")
	wantText(t, tt, "11月20日 · 初始局面")

	click(t, tt, "搜索")
	tt.Advance(time.Second)
	tt.Type(" fINAL ") // the field has the focus
	tt.Advance(time.Second)
	wantText(t, tt, "Final")
	wantNoText(t, tt, "春季赛 甲", "2026年12月", "日期未知")
	tt.Type("x")
	tt.Advance(time.Second)
	wantText(t, tt, "未找到相关棋谱")
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	wantPath(t, a, "/saved-games")
	wantText(t, tt, "春季赛 甲")

	f.calls = nil
	click(t, tt, "车兵残局")
	wantCalls(t, f, "saved open c")
	wantPath(t, a, "/saved-games/c")
	wantNoNewReads(t, tt)
}

// A long press starts choosing with that game. The choice outlives a search,
// whose 全选 touches only what it found, and new pages.
func TestLibraryChoose(t *testing.T) {
	f, a, tt := openSaved(t)
	s := shelf()
	s.More = true
	answer(f, tt, s)
	r, _ := tt.Find("Final")
	p := ui.Point{X: r.X + 20, Y: r.Y + 10}
	tt.FingerDown(p)
	tt.Advance(time.Second)
	tt.FingerUp(p)
	tt.Advance(time.Second)
	wantPath(t, a, "/saved-games")
	wantText(t, tt, "已选 1 份")

	// Not all pages are here: nothing is all.
	click(t, tt, "全选")
	wantText(t, tt, "棋谱还没有全部加载，请稍候")
	wantText(t, tt, "已选 1 份")
	s.More = false
	s.Saved = append(s.Saved, savedSummary("z", "春季赛 丙", protocol.SourceFree))
	publishRecords(f, tt, s)
	wantText(t, tt, "已选 1 份")

	click(t, tt, "搜索")
	tt.Advance(time.Second)
	tt.Type("春季赛")
	tt.Advance(time.Second)
	click(t, tt, "全选")
	wantText(t, tt, "已选 4 份")
	click(t, tt, "取消全选")
	wantText(t, tt, "已选 1 份")
	click(t, tt, "春季赛 丙")
	wantText(t, tt, "已选 2 份")
	tt.Key(0, ui.KeyEscape) // the search
	tt.Advance(time.Second)
	wantText(t, tt, "已选 2 份")
	wantText(t, tt, "导出棋谱（2）")

	// A game deleted elsewhere is chosen no longer.
	s.Saved = s.Saved[:5]
	publishRecords(f, tt, s)
	wantText(t, tt, "已选 1 份")
	tt.Key(0, ui.KeyEscape) // the choice
	tt.Advance(time.Second)
	wantText(t, tt, "我的棋谱")
	wantNoText(t, tt, "已选 1 份", "导出棋谱（1）")
	tt.Key(0, ui.KeyEscape)
	wantPath(t, a, "/home")
	wantNoNewReads(t, tt)
}

// 导出全部 needs every page; the choice stays after a failure and after the
// user canceled, and goes once the file is kept.
func TestLibraryExport(t *testing.T) {
	old := saveFile
	defer func() { saveFile = old }()
	f, _, tt := openSaved(t)
	s := shelf()
	s.More, s.MoreFailed = true, true
	answer(f, tt, s)
	f.calls = nil
	menuPress(t, tt, "导出全部")
	wantCalls(t, f, "saved more")
	wantNoText(t, tt, "导出全部棋谱")
	s.More, s.MoreFailed = false, false
	publishRecords(f, tt, s)
	menuPress(t, tt, "导出全部")
	wantText(t, tt, "导出全部棋谱")
	wantText(t, tt, "合并为一个文件")

	f.calls = nil
	click(t, tt, "确认导出")
	wantCalls(t, f, "saved export d a c b e")
	s.Job = record.Job{Tag: f.tag, Kind: record.JobExport, Running: true, Done: 2, Total: 5}
	publishRecords(f, tt, s)
	wantText(t, tt, "正在读取棋谱 2 / 5")
	jobDone(f, tt, s, record.Job{Kind: record.JobExport, Failed: true, Done: 3, Total: 5})
	wantText(t, tt, "导出失败，请重试")

	save := func(saved bool, err error, press, say string) (name string) {
		t.Helper()
		called := make(chan string, 1)
		saveFile = func(name string, data []byte) (bool, error) {
			if string(data) != "PGN" {
				t.Errorf("data %q", data)
			}
			called <- name
			return saved, err
		}
		click(t, tt, press)
		// No time passes here: a toast shows for two seconds only.
		s.Job = record.Job{Tag: f.tag, Kind: record.JobExport, Data: []byte("PGN"), Done: 5, Total: 5}
		f.l.Snapshot(s)
		tt.Frame()
		name = <-called
		for range 200 {
			if tt.Frame(); tt.HasText(say) {
				break
			}
			time.Sleep(time.Millisecond)
		}
		wantText(t, tt, say)
		s.Job = record.Job{}
		publishRecords(f, tt, s)
		tt.Advance(4 * time.Second)
		return name
	}
	all := "小J对弈_我的棋谱_" + time.Now().Format("20060102") + ".pgn"
	if got := save(false, errors.New("disk"), "重试", "导出失败，请重试"); got != all {
		t.Errorf("all are saved as %s", got)
	}
	save(false, nil, "重试", "已取消导出")
	wantText(t, tt, "已选 5 份")
	click(t, tt, "Final")
	click(t, tt, "导出棋谱（4）")
	tt.Advance(time.Second)
	wantText(t, tt, "导出选中棋谱")
	if got := save(true, nil, "确认导出", "已导出 4 份棋谱"); got != "小J对弈_精选棋谱_4局.pgn" {
		t.Errorf("some are saved as %s", got)
	}
	wantNoText(t, tt, "已选 4 份")

	menuPress(t, tt, "多选棋谱")
	click(t, tt, "Final")
	click(t, tt, "导出棋谱（1）")
	tt.Advance(time.Second)
	wantText(t, tt, "单局文件")
	if got := save(true, nil, "确认导出", "已导出 1 份棋谱"); got != "Final.pgn" {
		t.Errorf("one is saved as %s", got)
	}
	wantNoNewReads(t, tt)
}

// An export stopped, or left with the page, hands over no file.
func TestLibraryExportStopped(t *testing.T) {
	old := saveFile
	defer func() { saveFile = old }()
	saveFile = func(string, []byte) (bool, error) { t.Error("a file is saved"); return false, nil }
	for _, how := range []string{"stop", "leave", "account"} {
		f, a, tt := openSaved(t)
		publish(f, tt, account.Snapshot{State: account.SignedIn, Me: &protocol.Me{ID: "u_1", Name: "小橘"}})
		answer(f, tt, shelf())
		menuPress(t, tt, "导出全部")
		click(t, tt, "确认导出")
		f.calls = nil
		switch how {
		case "stop":
			click(t, tt, "停止")
		case "leave":
			a.Router.Back()
			tt.Frame()
			wantPath(t, a, "/home")
		case "account":
			publish(f, tt, account.Snapshot{State: account.SignedIn, Me: &protocol.Me{ID: "u_other", Name: "山月"}})
		}
		tt.Frame()
		tt.Advance(time.Second)
		if !slices.Contains(f.calls, "saved stop") {
			t.Errorf("%s: calls %q", how, f.calls)
		}
		jobDone(f, tt, shelf(), record.Job{Kind: record.JobExport, Data: []byte("PGN")})
		if how == "account" {
			wantNoText(t, tt, "已选 5 份", "导出全部棋谱")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// fileOf is a file of three good games, the second with a comment, and one
// that cannot be read.
var fileOf = strings.Join([]string{
	importPGN,
	strings.Replace(importPGN, "炮二平五", "炮二平五 {好}", 1),
	"[Game \"Chinese Chess\"]\n[Event \"坏棋谱\"]\n\n1. 炮二平十 *\n",
	importPGN,
}, "\n\n")

// openBatch has a file of several games chosen, and the check answered: the
// first is saved already.
func openBatch(t *testing.T) (*fakeCore, *App, *ui.Tester) {
	t.Helper()
	f, a, tt := openSaved(t)
	answer(f, tt, shelf())
	f.calls = nil
	pickFile(t, tt, "导入", "正在与我的棋谱查重…", "合集.pgn", fileOf, nil)
	if len(f.calls) != 1 || !strings.HasPrefix(f.calls[0], "saved check ") {
		t.Fatalf("calls %q", f.calls)
	}
	jobDone(f, tt, shelf(), record.Job{Kind: record.JobCheck, Duplicate: []bool{true, false, false}})
	wantText(t, tt, "共 4 份 · 已选 2 份 · 1 份异常")
	return f, a, tt
}

// A file of several games: those saved already are not chosen, the broken one
// says why, and only what is chosen and confirmed is sent.
func TestBatchImport(t *testing.T) {
	f, _, tt := openBatch(t)
	for _, tag := range []string{"已存在", "格式异常"} {
		wantText(t, tt, tag)
	}
	f.calls = nil
	click(t, tt, "坏棋谱")
	tt.Advance(time.Second)
	if !strings.Contains(strings.Join(tt.Texts(), "\n"), "其余棋谱仍可正常导入。") {
		t.Errorf("why not: %q", tt.Texts())
	}
	click(t, tt, "返回列表")
	tt.Advance(time.Second)

	click(t, tt, "导入选中（2）")
	tt.Advance(time.Second)
	wantText(t, tt, "无重复项入选")
	if len(f.calls) > 0 {
		t.Fatalf("sent before a yes: %q", f.calls)
	}
	click(t, tt, "确认导入（2）")
	if len(f.batch) != 2 || f.calls[0][:12] != "saved import" {
		t.Fatalf("sent %d, %q", len(f.batch), f.calls)
	}
	s := shelf()
	s.Job = record.Job{Tag: f.tag, Kind: record.JobImport, Running: true, Done: 1, Total: 2, Saved: []bool{true, false}}
	publishRecords(f, tt, s)
	wantText(t, tt, "正在导入 1 / 2")

	// One is refused; the list is asked anew before it is sent again.
	jobDone(f, tt, shelf(), record.Job{Kind: record.JobImport, Done: 2, Total: 2, Saved: []bool{true, false}, Code: "network"})
	all := func() string { return strings.Join(tt.Texts(), "\n") }
	if !strings.Contains(all(), "成功导入 1 份") || !strings.Contains(all(), "未选中 1 份 · 异常跳过 1 份") || !strings.Contains(all(), "保存失败 1 份：") {
		t.Errorf("came to %q", tt.Texts())
	}
	f.calls = nil
	click(t, tt, "重试（1）")
	if len(f.calls) != 2 || f.calls[0] != "saved list" || !strings.HasPrefix(f.calls[1], "saved check ") {
		t.Fatalf("again: %q", f.calls)
	}
	// It was kept after all: nothing is sent twice.
	f.calls = nil
	jobDone(f, tt, shelf(), record.Job{Kind: record.JobCheck, Duplicate: []bool{true, true}})
	for _, c := range f.calls {
		if strings.HasPrefix(c, "saved import") {
			t.Errorf("sent twice: %q", f.calls)
		}
	}
	if !strings.Contains(all(), "成功导入 2 份") {
		t.Errorf("came to %q", tt.Texts())
	}
	click(t, tt, "异常原因")
	tt.Advance(time.Second)
	if !strings.Contains(all(), "坏棋谱") {
		t.Errorf("reasons %q", tt.Texts())
	}
	click(t, tt, "返回结果")
	tt.Advance(time.Second)
	f.calls = nil
	click(t, tt, "完成")
	tt.Advance(time.Second)
	wantCall(t, f, "saved list")
	wantText(t, tt, "我的棋谱")
	wantNoNewReads(t, tt)
}

// A stop keeps what was saved and says what was not; a duplicate is saved
// again only when the user chooses it.
func TestBatchImportStop(t *testing.T) {
	f, _, tt := openBatch(t)
	click(t, tt, "全选")
	click(t, tt, "导入选中（3）")
	tt.Advance(time.Second)
	wantText(t, tt, "另存 1 份")
	click(t, tt, "确认导入（3）")
	f.calls = nil
	click(t, tt, "停止")
	wantCalls(t, f, "saved stop")
	jobDone(f, tt, shelf(), record.Job{Kind: record.JobImport, Done: 1, Total: 3, Saved: []bool{true, false, false}})
	if all := strings.Join(tt.Texts(), "\n"); !strings.Contains(all, "已停止，2 份未保存") || !strings.Contains(all, "成功导入 1 份") {
		t.Errorf("came to %q", tt.Texts())
	}
	click(t, tt, "返回列表")
	tt.Advance(time.Second)
	wantText(t, tt, "已导入")
	wantText(t, tt, "导入选中（2）")
	wantNoNewReads(t, tt)
}

// Without the check nothing can be imported; it is asked again. Leaving gives
// the file up and saves nothing.
func TestBatchImportUnchecked(t *testing.T) {
	f, a, tt := openSaved(t)
	answer(f, tt, shelf())
	pickFile(t, tt, "导入", "正在与我的棋谱查重…", "合集.pgn", fileOf, nil)
	jobDone(f, tt, shelf(), record.Job{Kind: record.JobCheck, Failed: true})
	wantText(t, tt, "查重没有完成，请重试")
	_ = tt.Click("导入选中（0）")
	tt.Advance(time.Second)
	wantNoText(t, tt, "确认导入")
	f.calls = nil
	click(t, tt, "重试")
	if len(f.calls) != 1 || !strings.HasPrefix(f.calls[0], "saved check ") {
		t.Fatalf("again: %q", f.calls)
	}
	f.calls = nil
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	wantCalls(t, f, "saved stop")
	wantPath(t, a, "/saved-games")
	wantText(t, tt, "Final")
}

// A game of the file is looked at before it is chosen.
func TestBatchImportLook(t *testing.T) {
	_, _, tt := openBatch(t)
	r, ok := tt.Find("已存在")
	if !ok {
		t.Fatal("no game that is saved already")
	}
	tt.ClickAt(ui.Point{X: r.X - 40, Y: r.Y + 5})
	tt.Advance(time.Second)
	click(t, tt, "选中这份棋谱")
	tt.Advance(time.Second)
	wantText(t, tt, "共 4 份 · 已选 3 份 · 1 份异常")
}

// The pages at the sizes of the design note, in three languages: the keys are
// inside the window and rows keep their height. REPLAY_SHOTS keeps pictures.
func TestLibraryLayout(t *testing.T) {
	for i, size := range [][2]float32{{320, 568}, {360, 700}, {430, 860}, {640, 820}} {
		lang := []string{"zh-Hans", "en", "zh-Hant", "zh-Hans"}[i]
		w, h := size[0], size[1]
		say := func(hans, hant, en string) string {
			return map[string]string{"zh-Hans": hans, "zh-Hant": hant, "en": en}[lang]
		}
		f, _, tt := openSaved(t)
		g := &computerGame{Tester: tt, t: t}
		g.Resize(w, h)
		g.SetLocale(lang) // makes the page anew
		g.Advance(time.Second)
		at := fmt.Sprintf("%s-%.0fx%.0f", lang, w, h)
		in := func(labels ...string) {
			t.Helper()
			for _, l := range labels {
				r, ok := g.Find(l)
				if !ok || r.X < 0 || r.Y < 0 || r.X+r.W > w+.5 || r.Y+r.H > h+.5 || r.W == 0 {
					t.Errorf("%s %s: %v %v in %q", at, l, r, ok, g.Texts())
				}
			}
		}
		press := func(label string) {
			t.Helper()
			click(t, tt, label)
			g.Advance(time.Second)
		}
		answer(f, tt, record.Snapshot{})
		in(say("导入棋谱", "匯入棋譜", "Import a game"))
		g.shot("library-empty-" + at)

		s := shelf()
		s.Saved[0].Name = "二〇二六年冬月与老友对局之车马兵残局完整版记录"
		publishRecords(f, tt, s)
		more, picked := say("更多操作", "更多操作", "More"), say("导出棋谱（2）", "匯出棋譜（2）", "Export (2)")
		in(more, say("搜索", "搜尋", "Search"), "Final")
		a, _ := g.Find("春季赛 乙")
		b, _ := g.Find(s.Saved[0].Name)
		if b.Y-a.Y != 64 {
			t.Errorf("%s: rows %v apart", at, b.Y-a.Y)
		}
		g.shot("library-" + at)
		press(say("搜索", "搜尋", "Search"))
		tt.Type("春季赛")
		g.Advance(time.Second)
		cancel := say("取消", "取消", "Cancel")
		in(cancel, "春季赛 乙")
		g.shot("library-search-" + at)
		press(cancel)
		publishRecords(f, tt, func() record.Snapshot { s := s; s.More, s.MoreFailed = true, true; return s }())
		in(say("没有加载完，点此重试", "沒有載入完，點此重試", "Not all loaded. Try again"))
		g.shot("library-more-" + at)
		publishRecords(f, tt, s)
		press(more)
		in(say("导入棋谱", "匯入棋譜", "Import a game"), say("导出全部", "匯出全部", "Export all"))
		g.shot("library-menu-" + at)
		press(say("多选棋谱", "多選棋譜", "Select games"))
		press("Final")
		press("春季赛 乙")
		in(say("取消", "取消", "Cancel"), say("全选", "全選", "All"), picked)
		g.shot("library-select-" + at)
		press(picked)
		in(say("确认导出", "確認匯出", "Export"))
		g.shot("library-export-" + at)
		tt.Key(0, ui.KeyEscape)
		g.Advance(time.Second)
		tt.Key(0, ui.KeyEscape)
		g.Advance(time.Second)

		pickFile(t, tt, "导入", say("正在与我的棋谱查重…", "正在與我的棋譜查重…", "Looking for games you already have…"), "春季赛第三轮红方主场对局完整版记录文件.pgn", fileOf, nil)
		jobDone(f, tt, s, record.Job{Kind: record.JobCheck, Duplicate: []bool{true, false, false}})
		send := say("导入选中（2）", "匯入選中（2）", "Import (2)")
		in(send, say("已存在", "已存在", "Saved already"), say("格式异常", "格式異常", "Error"))
		g.shot("batch-" + at)
		r, _ := g.Find(say("已存在", "已存在", "Saved already"))
		g.ClickAt(ui.Point{X: r.X - 30, Y: r.Y + 5})
		g.Advance(time.Second)
		in(say("选中这份棋谱", "選中這份棋譜", "Select this game"))
		g.shot("batch-look-" + at)
		tt.Key(0, ui.KeyEscape)
		g.Advance(time.Second)
		press(send)
		yes := say("确认导入（2）", "確認匯入（2）", "Import (2)")
		in(yes)
		g.shot("batch-confirm-" + at)
		if lang == "en" {
			continue // the key under the panel has the same words
		}
		press(yes)
		jobDone(f, tt, s, record.Job{Kind: record.JobImport, Done: 2, Total: 2, Saved: []bool{true, true}})
		in(say("完成", "完成", ""), say("异常原因", "異常原因", ""))
		g.shot("batch-result-" + at)
	}
}

// A file whose games are all broken lists them, and has nothing to import.
func TestBatchImportAllBad(t *testing.T) {
	f, _, tt := openSaved(t)
	answer(f, tt, shelf())
	f.calls = nil
	bad := "[Event \"坏\"]\n\n1. 炮二平十 *\n"
	pickFile(t, tt, "导入", "共 2 份 · 已选 0 份 · 2 份异常", "坏.pgn", bad+"\n"+bad, nil)
	_ = tt.Click("导入选中（0）")
	_ = tt.Click("全选")
	tt.Advance(time.Second)
	if len(f.calls) > 0 || tt.HasText("确认导入") {
		t.Errorf("something is asked for: %q", f.calls)
	}
}
