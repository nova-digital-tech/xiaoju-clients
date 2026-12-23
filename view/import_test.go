package view

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/account"
	"github.com/nova-digital-tech/xiaoju-clients/core/local"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/core/record"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
)

const (
	importPGN = "[Game \"Chinese Chess\"]\n[Event \"五羊杯\"]\n[Red \"吕钦\"]\n1. 炮二平五 马8进7 2. 马二进三 1-0"
	pasteFEN  = "4k4/9/9/9/9/9/4R4/9/9/4K4 b - - 0 1"
)

// pressImport presses 导入棋谱: that of an empty list, or that of the menu.
func pressImport(t *testing.T, tt *ui.Tester) {
	t.Helper()
	for _, l := range [][2]string{{"导入棋谱", "更多操作"}, {"匯入棋譜", "更多操作"}, {"Import a game", "More"}} {
		if tt.HasText(l[0]) || tt.HasText(l[1]) && tt.Click(l[1]) == nil {
			tt.Advance(time.Second)
			if tt.HasText(l[0]) {
				click(t, tt, l[0])
				return
			}
		}
	}
	t.Fatalf("no way to import: %q", tt.Texts())
}

// pickFile has button pressed, 导入 being pressImport's, and the file chosen,
// and waits for the page to show want.
func pickFile(t *testing.T, tt *ui.Tester, button, want, name, text string, err error) {
	t.Helper()
	old := openFile
	defer func() { openFile = old }()
	called := make(chan struct{})
	openFile = func() (string, []byte, error) { defer close(called); return name, []byte(text), err }
	if button == "导入" {
		pressImport(t, tt)
	} else {
		click(t, tt, button)
	}
	<-called
	for range 200 {
		if tt.Frame(); want != "" && tt.HasText(want) || slices.ContainsFunc([]string{"保存到我的棋谱", "儲存到我的棋譜", "Save to my games"}, tt.HasText) {
			break
		}
		time.Sleep(time.Millisecond)
	}
	tt.Advance(time.Second)
	if want != "" {
		wantText(t, tt, want)
	}
}

// typeName types at the end of the name, whose input is under its label.
func typeName(tt *ui.Tester, text string) {
	r, _ := tt.Find("棋谱名称")
	tt.ClickAt(ui.Point{X: 290, Y: r.Y + r.H + 30})
	tt.Type(text)
}

// A game is imported from the empty list: named, sent once, tried again after a
// failure with the name typed, and opened by its new id.
func TestImportGame(t *testing.T) {
	f, a, tt := openSaved(t)
	answer(f, tt, record.Snapshot{})
	wantText(t, tt, "暂无棋谱")
	f.calls = nil
	pickFile(t, tt, "导入", "源文件　a.pgn", "a.pgn", importPGN, nil)
	wantText(t, tt, "红方先行  ·  共 3 步")
	if len(f.calls) > 0 {
		t.Fatalf("sent before the user agreed: %q", f.calls)
	}
	typeName(tt, "乙")
	click(t, tt, "保存到我的棋谱")
	wantCalls(t, f, "save import 五羊杯乙")
	in := f.imported
	if in.Source != protocol.SourceSimulation || in.StartFEN != rules.StartFEN || !slices.Equal(in.Moves, []string{"h2e2", "h9g7", "h0g2"}) ||
		in.Players.Red != "吕钦" || in.Result.Winner == nil || *in.Result.Winner != "red" {
		t.Errorf("sent %+v", in)
	}

	publishRecords(f, tt, record.Snapshot{Busy: true})
	_ = tt.Click("保存到我的棋谱") // under way: nothing more is sent
	wantCalls(t, f, "save import 五羊杯乙")
	publishRecords(f, tt, record.Snapshot{})
	wantText(t, tt, "保存失败，请重试")
	wantPath(t, a, "/saved-games")

	click(t, tt, "重试")
	wantCalls(t, f, "save import 五羊杯乙", "save import 五羊杯乙")
	f.calls = nil
	row := savedSummary("r9", "五羊杯乙", protocol.SourceSimulation)
	row.PlayedAt = in.PlayedAt // none in the file, so none is shown
	answer(f, tt, record.Snapshot{SavedID: "r9", Saved: []protocol.RecordSummary{row}})
	wantCalls(t, f, "saved open r9")
	wantPath(t, a, "/saved-games/r9")
	publishRecords(f, tt, record.Snapshot{Saved: []protocol.RecordSummary{row}, Detail: &protocol.Record{RecordSummary: row, StartFEN: in.StartFEN, Moves: in.Moves}})
	f.l.Snapshot(local.ReplaySnapshot{Active: true, Board: startBoard(), Total: 3})
	tt.Frame()
	wantText(t, tt, " · 共 3 步")
	click(t, tt, "返回")
	wantPath(t, a, "/saved-games")
	if slices.ContainsFunc(tt.Texts(), func(s string) bool { return strings.Contains(s, "1月1日") }) {
		t.Errorf("a date nobody gave: %q", tt.Texts())
	}
	wantNoNewReads(t, tt)
}

// The name offered can be too long, and is then the user's to shorten; a name of
// a game there already is taken as it is.
func TestImportName(t *testing.T) {
	f, _, tt := openSaved(t)
	row := savedSummary("r1", "同名", protocol.SourceFree)
	answer(f, tt, record.Snapshot{Saved: []protocol.RecordSummary{row}})
	f.calls = nil
	long := strings.Repeat("😀", 11)
	pickFile(t, tt, "导入", "名称最多 20 个字", "b.pgn", strings.Replace(importPGN, "五羊杯", long, 1), nil)
	_ = tt.Click("保存到我的棋谱")
	wantCalls(t, f)
	typeName(tt, "")
	tt.Key(0, ui.KeyBackspace)
	tt.Advance(time.Second)
	click(t, tt, "保存到我的棋谱")
	wantCalls(t, f, "save import "+strings.Repeat("😀", 10))

	f.calls = nil
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	pickFile(t, tt, "导入", "源文件　同名.pgn", "同名.pgn", "1. 炮二平五", nil)
	click(t, tt, "保存到我的棋谱")
	wantCalls(t, f, "save import 同名")
}

// Nothing is sent for a file canceled or refused, a preview closed, or a guest,
// who is asked to log in before any file is chosen.
func TestImportNothing(t *testing.T) {
	f, a, tt := openSaved(t)
	answer(f, tt, record.Snapshot{})
	f.calls = nil
	pickFile(t, tt, "导入", "", "", "", nil)
	if tt.HasText("无法导入棋谱") || tt.HasText("保存到我的棋谱") {
		t.Error("a canceled choice opens a panel")
	}
	again := "导入"
	for _, c := range []struct {
		name, text string
		err        error
		say        string
	}{
		{"a.txt", importPGN, nil, "请选择 .pgn 文件。"},
		{"a.pgn", "", nil, "文件是空的。"},
		{"a.pgn", "1. 炮二平五 马8进7 2. 帅五进二", nil, "第 3 步不符合走棋规则。"},
		{"a.pgn", importPGN + " 马8进7", nil, "分不清每一局从哪里开始、到哪里结束。"},
		{"a.pgn", "[FEN \"4k4/9/9/9/9/9/9/9/9/4K4 w - - 0 1\"]", nil, "请调整局面，避免将帅照面"},
		{"a.pgn", "", errors.New("denied"), "文件无法读取。"},
	} {
		pickFile(t, tt, again, "无法导入棋谱", c.name, c.text, c.err)
		found := false
		for _, s := range tt.Texts() {
			found = found || strings.Contains(s, strings.TrimSuffix(c.say, "。")) && strings.Contains(s, "未保存任何棋谱。")
		}
		if !found {
			t.Errorf("%s: %q", c.say, tt.Texts())
		}
		again = "重新选择"
	}
	click(t, tt, "取消")
	pickFile(t, tt, "导入", "含评注或变着，仅保存主线", "a.pgn", importPGN+" {好}", nil)
	wantText(t, tt, "仅保存主线")
	click(t, tt, "关闭")
	if tt.HasText("仅保存主线") {
		t.Error("the preview stays")
	}
	wantCalls(t, f)

	publish(f, tt, account.Snapshot{State: account.SignedIn, Me: guestMe})
	old := openFile
	defer func() { openFile = old }()
	openFile = func() (string, []byte, error) { t.Error("a guest is asked for a file"); return "", nil, nil }
	pressImport(t, tt)
	click(t, tt, "登录 / 注册")
	wantPath(t, a, "/login")
}

// A file read after the user left the page, or changed the account, opens
// nothing.
func TestImportStale(t *testing.T) {
	old := openFile
	defer func() { openFile = old }()
	for name, away := range map[string]func(*fakeCore, *App, *ui.Tester){
		"left": func(_ *fakeCore, a *App, _ *ui.Tester) { a.Router.Back() },
		"account": func(f *fakeCore, _ *App, tt *ui.Tester) {
			publish(f, tt, account.Snapshot{State: account.SignedIn, Me: newMe})
		},
	} {
		f, a, tt := openSaved(t)
		answer(f, tt, record.Snapshot{})
		f.calls = nil
		let, done := make(chan struct{}), make(chan struct{})
		openFile = func() (string, []byte, error) { defer close(done); <-let; return "a.pgn", []byte(importPGN), nil }
		pressImport(t, tt)
		away(f, a, tt)
		tt.Frame()
		tt.Advance(time.Second)
		close(let)
		<-done
		for range 30 {
			tt.Frame()
			time.Sleep(time.Millisecond)
		}
		tt.Advance(time.Second)
		if tt.HasText("保存到我的棋谱") {
			t.Errorf("%s: the preview opens", name)
		}
	}
}

// 粘贴局面 shows the position copied and sets it up only once confirmed, with the
// board turned as it was; anything else leaves the editor alone.
func TestEditorPaste(t *testing.T) {
	g := startEditor(t)
	click(t, g.Tester, "更多操作")
	click(t, g.Tester, "翻转棋盘")
	g.sync()
	before := g.editor()
	paste := func(text string) {
		t.Helper()
		g.SetClipboard(text)
		click(t, g.Tester, "更多操作")
		click(t, g.Tester, "粘贴局面")
	}
	for text, say := range map[string]string{
		"": "剪贴板中没有 FEN 文本", "你好": "请检查 FEN 格式和先行方。", strings.Repeat("9/", 5000): "请检查 FEN 格式和先行方。",
		"4k4/9/9/9/9/9/9/9/9/4K4 w - - 0 1": "请调整局面，避免将帅照面",
	} {
		paste(text)
		wantText(t, g.Tester, "无法粘贴局面")
		if !slices.ContainsFunc(g.Texts(), func(s string) bool {
			return strings.Contains(s, say) && strings.Contains(s, "当前局面已保留。")
		}) {
			t.Errorf("%.20q: %q", text, g.Texts())
		}
		click(t, g.Tester, "取消")
	}
	paste(pasteFEN)
	wantText(t, g.Tester, "剪贴板中的局面")
	wantText(t, g.Tester, "黑方先行")
	click(t, g.Tester, "关闭")
	g.sync()
	if g.editor() != before {
		t.Fatal("changed without a yes")
	}

	paste("x")
	g.SetClipboard("4k4/9/9/9/9/9/4R4/9/9/4K4 b")
	click(t, g.Tester, "重新粘贴")
	click(t, g.Tester, "替换当前局面")
	g.sync()
	ed := g.editor()
	if ed.FEN() != pasteFEN || !ed.Flipped || ed.Start != "" {
		t.Errorf("set up %s, flipped %v", ed.FEN(), ed.Flipped)
	}
	wantPath(t, g.a, "/game/editor")
	wantNoNewReads(t, g.Tester)
}

// The panels in both skins, three languages and the sizes of the design note:
// what the user types and presses is inside the window. REPLAY_SHOTS keeps the
// pictures.
func TestImportLayout(t *testing.T) {
	keep := os.Getenv("REPLAY_SHOTS") != ""
	inside := func(g *computerGame, w, h float32, labels ...string) {
		t.Helper()
		for _, l := range labels {
			r, ok := g.Find(l)
			if !ok || r.X < 0 || r.Y < 0 || r.X+r.W > w || r.Y+r.H > h || r.W == 0 {
				t.Errorf("%vx%v %s: %v %v", w, h, l, r, ok)
			}
		}
	}
	for _, id := range []string{"pavilion", "chunxiao"} {
		for i, size := range [][2]float32{{320, 568}, {360, 700}, {390, 844}, {640, 820}, {1088, 680}, {1280, 800}} {
			w, h := size[0], size[1]
			name := fmt.Sprintf("%s-%vx%v", id, w, h)
			g := bookPage(t, w, h, id, "甲", "h2e2")
			g.a.navigate(core.Navigate{To: core.PageSavedGames})
			g.a.Skin.Set(skin.Of(id))
			g.sync()
			lang := []string{"zh-Hans", "zh-Hant", "en"}[i%3]
			g.SetLocale(lang) // makes the page anew
			g.Advance(time.Second)
			pickFile(t, g.Tester, "导入", "", "春季赛第三轮红方主场对局完整版记录文件.pgn", importPGN, nil)
			inside(g, w, h, map[string][]string{"zh-Hans": {"棋谱名称", "保存到我的棋谱"}, "zh-Hant": {"棋譜名稱", "儲存到我的棋譜"}, "en": {"Game name", "Save to my games"}}[lang]...)
			if keep {
				g.shot("import-" + name)
			}
			if w < 640 {
				g.SetInsets(20, 0, 280, 0) // the keyboard
				g.Advance(time.Second)
				inside(g, w, h-280, map[string][]string{"zh-Hans": {"棋谱名称", "保存到我的棋谱"}, "zh-Hant": {"棋譜名稱", "儲存到我的棋譜"}, "en": {"Game name", "Save to my games"}}[lang]...)
				if keep {
					g.shot("keyboard-" + name)
				}
			}

			e := startEditor(t)
			e.Resize(w, h)
			e.a.Skin.Set(skin.Of(id))
			e.sync()
			click(t, e.Tester, "更多操作")
			if keep {
				e.shot("menu-" + name)
			}
			e.SetClipboard(strings.Replace(rules.StartFEN, " w ", []string{" w ", " b "}[i%2], 1))
			click(t, e.Tester, "粘贴局面")
			e.SetLocale(lang)
			e.Advance(time.Second)
			inside(e, w, h, map[string]string{"zh-Hans": "替换当前局面", "zh-Hant": "替換目前局面", "en": "Replace the position"}[lang])
			if keep {
				e.shot("paste-" + name)
			}
		}
	}
}
