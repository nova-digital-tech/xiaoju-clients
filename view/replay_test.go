package view

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core/local"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/core/record"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
)

// longGame is a game of 24 moves that begins as the draft's.
var longGame = []string{
	"h2e2", "h9g7", "h0g2", "c6c5", "i0h0", "b9c7", "g3g4", "i9h9", "b0c2", "g6g5", "h0h4", "d9e8",
	"c3c4", "c5c4", "h4h6", "c4c3", "c2e1", "c9e7", "a0a1", "a9b9", "a1c1", "b7b5", "c1c3", "h7i7",
}

// shot saves the window as name.png in REPLAY_SHOTS, for a look by eye.
func (g *computerGame) shot(name string) {
	dir := os.Getenv("REPLAY_SHOTS")
	if dir == "" {
		return
	}
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		g.t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, g.Image()); err != nil {
		g.t.Fatal(err)
	}
}

// replayPage opens the replay of moves from start at a size, over the list of
// records, with its record.
func replayPage(t *testing.T, w, h float32, start string, moves ...string) *computerGame {
	t.Helper()
	g := replayCore(t)
	g.Resize(w, h)
	r := recordGame(1, protocol.SourceComputer, "red", "red", protocol.BySide[string]{Red: "小橘"}, moves...)
	r.StartFEN = start
	g.a.Record.Set(record.Snapshot{Pages: 1, Total: 1, Games: []record.Game{r}})
	g.a.Router.Push("/records")
	var ms []rules.Move
	for _, m := range moves {
		ms = append(ms, parseMove(t, m))
	}
	if err := g.core.OpenReplay(start, ms); err != nil {
		t.Fatal(err)
	}
	g.a.Router.Push("/records/1")
	g.pass(time.Second)
	return g
}

// pass lets d go by, and the core answer in between.
func (g *computerGame) pass(d time.Duration) {
	const step, frames = 50 * time.Millisecond, 32 * time.Millisecond // Advance's and Frame's own
	for ; d > 0; d -= step {
		g.Advance(step - frames)
		g.core.Sync()
		g.Frame()
	}
}

func (g *computerGame) press(label string) {
	g.t.Helper()
	if err := g.Click(label); err != nil {
		g.t.Fatalf("%v; the window shows %q", err, g.Texts())
	}
	g.core.Sync()
	g.Frame()
}

func (g *computerGame) wantPly(want int) {
	g.t.Helper()
	if got := g.a.Replay.Peek().Ply; got != want {
		g.t.Fatalf("move %d, want %d", got, want)
	}
}

// pick opens the dialog that picks a move, types text and presses key.
func (g *computerGame) pick(text, key string) {
	g.t.Helper()
	i := slices.IndexFunc(g.Texts(), func(s string) bool { return strings.HasPrefix(s, "选择步数 · ") })
	if i < 0 {
		g.t.Fatalf("no key of the move: %q", g.Texts())
	}
	g.press(g.Texts()[i])
	typeIn(g.t, g.Tester, "目标步数", text) // the number offered is selected
	g.press(key)
}

// From move 8 the replay plays to 18 and stays there; a later play goes past it
// to the end, and then from the start again.
func TestReplayPlaysToTarget(t *testing.T) {
	g := replayPage(t, 360, 700, rules.StartFEN, longGame...)
	g.pass(5 * time.Second)
	g.wantPly(0) // it opens paused
	g.pick("8", "直接跳转")
	g.wantPly(8)
	g.pick("18", "播放到此")
	wantText(t, g.Tester, "至 18 步")
	g.pass(1400 * time.Millisecond) // the press took some frames
	g.wantPly(8)
	g.pass(100 * time.Millisecond)
	g.wantPly(9)
	g.pass(9*1500*time.Millisecond - 200*time.Millisecond)
	g.wantPly(17)
	g.pass(200 * time.Millisecond)
	g.wantPly(18)
	g.pass(10 * time.Second)
	g.wantPly(18)
	if hasLabel(g.Tester, "停止") || g.HasText("至 18 步") {
		t.Fatalf("still playing at the target: %q", g.Texts())
	}

	g.press("自动播放")
	g.pass(20 * time.Second)
	g.wantPly(24)
	g.press("重播")
	g.wantPly(0)
	g.pass(1600 * time.Millisecond)
	g.wantPly(1)
	g.press("停止")
	g.pass(5 * time.Second)
	g.wantPly(1)
	g.press("自动播放") // goes on from the move shown
	g.pass(1550 * time.Millisecond)
	g.wantPly(2)
	if u := g.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

// The dialog takes whole numbers of the game's moves, and a target only past
// the move shown; anything else is explained there and moves nothing.
func TestReplayTargetErrors(t *testing.T) {
	g := replayPage(t, 360, 700, rules.StartFEN, longGame...)
	g.pick("8", "直接跳转")
	for _, c := range [][3]string{
		{"25", "直接跳转", "请输入 0 至 24 的整数"},
		{"", "播放到此", "请输入 0 至 24 的整数"},
		{"-1", "直接跳转", "请输入 0 至 24 的整数"},
		{"8", "播放到此", "请选择当前步之后的目标，或直接跳转"},
	} {
		if c[0] == "" {
			g.press("选择步数 · 8 / 24 步")
			if err := g.Focus("目标步数"); err != nil {
				t.Fatal(err)
			}
			g.Key(0, ui.KeyBackspace)
			g.press(c[1])
		} else {
			g.pick(c[0], c[1])
		}
		wantText(t, g.Tester, c[2])
		g.pass(2 * time.Second)
		g.wantPly(8)
		g.Key(0, ui.KeyEscape)
		g.pass(time.Second)
		if g.HasText(c[2]) {
			t.Fatalf("Escape leaves the dialog: %q", g.Texts())
		}
	}
	wantPath(t, g.a, "/records/1")
	g.pick("0", "直接跳转")
	g.wantPly(0)
}

// The speed changes the pace alone: no move more, the play and its target kept,
// and one timer however often it is pressed.
func TestReplaySpeed(t *testing.T) {
	g := replayPage(t, 360, 700, rules.StartFEN, longGame...)
	g.pick("6", "播放到此")
	one := g.Timers()
	for _, now := range []string{"1×", "2×", "0.5×", "1×"} {
		g.press("播放速度 · " + now)
	}
	g.wantPly(0)
	if n := g.Timers(); n > one {
		t.Fatalf("%d timers, want %d", n, one)
	}
	wantText(t, g.Tester, "至 6 步")
	g.pass(650 * time.Millisecond) // 2×
	g.wantPly(0)
	g.pass(100 * time.Millisecond)
	g.wantPly(1)
	g.press("播放速度 · 2×")
	g.pass(2850 * time.Millisecond) // 0.5×
	g.wantPly(1)
	g.pass(200 * time.Millisecond)
	g.wantPly(2)
	g.pass(20 * time.Second)
	g.wantPly(6)
	for range 7 { // seven presses: it plays
		_ = g.Click("自动播放")
		_ = g.Click("停止")
	}
	g.pass(10 * time.Second)
	g.wantPly(6)
}

// Whatever the user does with the position, or whatever hides the page, stops
// the replay for good.
func TestReplayStops(t *testing.T) {
	for name, c := range map[string]struct {
		do   func(g *computerGame)
		back func(g *computerGame) // undoes do; nil for nothing
		ply  int
	}{
		"step back":  {do: func(g *computerGame) { g.press("上一步") }, ply: 9},
		"step":       {do: func(g *computerGame) { g.press("下一步") }, ply: 11},
		"to the end": {do: func(g *computerGame) { g.press("末步") }, ply: 24},
		"arrow key":  {do: func(g *computerGame) { g.Key(0, ui.KeyRight) }, ply: 11},
		"space":      {do: func(g *computerGame) { g.Key(0, ui.KeySpace) }, ply: 10},
		"bar": {do: func(g *computerGame) {
			b, _ := g.Find("播放进度")
			g.Drag(ui.Point{X: b.X + b.W*10/24, Y: b.Y + b.H/2}, ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
		}, ply: 12},
		"bar at the same move": {do: func(g *computerGame) {
			b, _ := g.Find("播放进度")
			g.ClickAt(ui.Point{X: b.X + b.W*10/24, Y: b.Y + b.H/2})
		}, ply: 10},
		"list":         {do: func(g *computerGame) { g.press("着法") }, back: func(g *computerGame) { g.press("着法") }, ply: 10},
		"dialog":       {do: func(g *computerGame) { g.press("选择步数 · 10 / 24 步") }, back: func(g *computerGame) { g.press("取消") }, ply: 10},
		"save":         {do: func(g *computerGame) { g.press("录入棋谱") }, back: func(g *computerGame) { g.Key(0, ui.KeyEscape) }, ply: 10},
		"trial":        {do: func(g *computerGame) { g.press("从这里下") }, back: func(g *computerGame) { g.press("退出沙盘") }, ply: 10},
		"hidden":       {do: func(g *computerGame) { g.SetWindowHidden(true) }, back: func(g *computerGame) { g.SetWindowHidden(false) }, ply: 10},
		"background":   {do: func(g *computerGame) { g.a.suspended() }, ply: 10},
		"another page": {do: func(g *computerGame) { g.a.Router.Push("/settings") }, ply: 0}, // the core's replay closes with it
	} {
		t.Run(name, func(t *testing.T) {
			g := replayPage(t, 360, 700, rules.StartFEN, longGame...)
			g.pick("9", "直接跳转")
			g.press("自动播放")
			g.pass(1550 * time.Millisecond)
			g.wantPly(10)
			c.do(g)
			g.pass(5 * time.Second)
			g.wantPly(c.ply)
			if c.back != nil {
				c.back(g)
				g.pass(5 * time.Second)
				g.wantPly(c.ply)
			}
			if hasLabel(g.Tester, "停止") {
				t.Error("it still says that it plays")
			}
			if u := g.Untracked(); len(u) > 0 {
				t.Errorf("untracked reads: %v", u)
			}
		})
	}
}

// Another game opened while one played is not moved by the first one's timer.
func TestReplayLeftWhilePlaying(t *testing.T) {
	g := replayPage(t, 360, 700, rules.StartFEN, longGame...)
	idle := g.Timers()
	g.press("自动播放")
	g.pass(1400 * time.Millisecond)
	g.Key(0, ui.KeyBack)
	g.core.Sync()
	g.Frame()
	wantPath(t, g.a, "/records")
	g.openReplay("2", "b0c2", "b9c7")
	g.pass(5 * time.Second)
	g.wantPly(0)
	if n := g.Timers(); n > idle {
		t.Errorf("%d timers, %d before", n, idle)
	}
}

// From move 18 two moves are tried and one taken back; the replay comes back as
// it was, paused, and what is saved is the whole game.
func TestReplayTrialKeepsTheGame(t *testing.T) {
	g := replayPage(t, 360, 700, rules.StartFEN, longGame...)
	g.press("播放速度 · 1×")
	g.pick("18", "直接跳转")
	g.pass(time.Second)
	before := g.a.Replay.Peek().Clone()
	g.press("从这里下")
	for _, want := range []string{"沙盘试走", "源自对局回放 · 第 18 步", "红方行棋　初始局面", "试走 0 步"} {
		wantText(t, g.Tester, want)
	}
	if err := g.Click("撤回"); err == nil && g.a.Sandbox.Peek().CanUndo {
		t.Error("something to take back before the first move")
	}
	try := func(from, to string) {
		t.Helper()
		m := parseMove(t, from+to)
		g.ClickAt(g.at(m.From))
		g.pass(100 * time.Millisecond)
		if len(g.a.Sandbox.Peek().Board.Targets) == 0 {
			t.Fatalf("no targets of %s", from)
		}
		g.ClickAt(g.at(m.To))
		g.pass(time.Second)
	}
	try("a0", "a1")
	try("a9", "b9")
	wantText(t, g.Tester, "红方行棋　车1平2")
	wantText(t, g.Tester, "试走 2 步")
	g.press("着法")
	for _, want := range []string{"试走记录", "车九进一", "车1平2"} {
		wantText(t, g.Tester, want)
	}
	g.press("着法")
	g.press("撤回")
	wantText(t, g.Tester, "黑方行棋　车九进一")
	wantText(t, g.Tester, "试走 1 步")

	// Neither the layout nor the skin ends the trial.
	g.Resize(1280, 800)
	g.a.Skin.Set(skin.Of("chunxiao"))
	g.pass(time.Second)
	wantText(t, g.Tester, "试走 1 步")
	g.Resize(360, 700)
	g.pass(time.Second)
	wantText(t, g.Tester, "黑方行棋　车九进一")

	g.press("退出沙盘")
	g.pass(5 * time.Second)
	if now := g.a.Replay.Peek(); !reflect.DeepEqual(now.Clone(), before) {
		t.Fatalf("after the trial: %+v, want %+v", now, before)
	}
	if g.a.Sandbox.Peek().Active {
		t.Error("the trial is still open")
	}
	for _, want := range []string{"对局回放", "18 / 24 步", "播放速度 · 2×", "自动播放"} {
		wantText(t, g.Tester, want)
	}
	g.press("从这里下") // the moves tried are gone
	wantText(t, g.Tester, "试走 0 步")
	g.Key(0, ui.KeyBack)
	g.pass(time.Second)
	wantPath(t, g.a, "/records/1")
	g.wantPly(18)
}

// 录入棋谱 in the middle of a replay sends the record, whole, by its id.
func TestReplaySavesTheRecord(t *testing.T) {
	f, _, tt := openRecords(t)
	g := recordGame(3, protocol.SourceFriend, "red", "red", protocol.BySide[string]{Red: "小橘", Black: "山月"}, "h2e2", "h9g7")
	publishRecords(f, tt, record.Snapshot{Pages: 1, Total: 1, Games: []record.Game{g}})
	click(t, tt, "好友对战 · 山月")
	f.l.Snapshot(local.ReplaySnapshot{Active: true, Board: startBoard(), Ply: 1, Total: 2, Moves: local.MoveNames{{"炮二平五", "马8进7"}, {"炮二平五", "馬8進7"}}})
	tt.Frame()
	click(t, tt, "录入棋谱")
	wantText(t, tt, "好友对战 · 山月 · 共 2 步")
	f.calls = nil
	click(t, tt, "保存")
	if len(f.calls) != 1 || !strings.HasPrefix(f.calls[0], "save record 3 ") {
		t.Fatalf("calls %q", f.calls)
	}
}

// 着法 opens the list and closes it, as a press outside, Escape and a move
// chosen do; the board under it takes no press.
func TestReplayMoveList(t *testing.T) {
	g := replayPage(t, 360, 700, rules.StartFEN, longGame...)
	open := func() bool { return g.HasText("着法记录") }
	g.press("着法")
	if !open() || hasLabel(g.Tester, "收起") {
		t.Fatalf("the list: %q", g.Texts())
	}
	for name, shut := range map[string]func(){
		"着法":      func() { g.press("着法") },
		"outside": func() { g.ClickAt(ui.Point{X: 180, Y: 10}) },
		"Escape":  func() { g.Key(0, ui.KeyEscape) },
		"Back":    func() { g.Key(0, ui.KeyBack) },
	} {
		if !open() {
			g.press("着法")
		}
		shut()
		g.pass(time.Second)
		if open() {
			t.Fatalf("%s leaves the list open", name)
		}
		wantPath(t, g.a, "/records/1")
		g.wantPly(0)
	}
	g.press("着法")
	g.pass(time.Second)
	panel, _ := g.Find("着法记录")
	if want := (ui.Rect{X: 16, Y: 25, W: 328, H: 650}); panel != want {
		t.Errorf("the list at %v, want %v", panel, want)
	}
	first, _ := g.Find("第 1 步 · 红方 · 炮二平五")
	if first.Y != 25+84 || first.H < 44 || first.W < 100 {
		t.Errorf("the first move at %v", first)
	}
	g.press("第 8 步 · 黑方 · 车9平8")
	g.pass(5 * time.Second)
	g.wantPly(8)
	if open() {
		t.Fatal("a move chosen leaves the list open")
	}

	// A wide window always shows it; the language writes it.
	g.Resize(1280, 800)
	g.pass(time.Second)
	if !open() || hasLabel(g.Tester, "着法") {
		t.Fatalf("wide: %q", g.Texts())
	}
	g.press("第 9 步 · 红方 · 马八进七")
	g.wantPly(9)
	g.SetLocale("zh-Hant")
	g.pass(time.Second)
	wantText(t, g.Tester, "傌八進七")
	g.wantPly(9)
}

// Black opens: Red's cell of the first round is empty, and the last row of a
// game that Black ends has both.
func TestReplayBlackFirst(t *testing.T) {
	g := replayPage(t, 1280, 800, strings.Replace(rules.StartFEN, " w ", " b ", 1), "h9g7", "h2e2", "b9c7")
	wantText(t, g.Tester, "黑方行棋")
	wantText(t, g.Tester, "共 3 步")
	first, _ := g.Find("第 1 步 · 黑方 · 马8进7")
	second, _ := g.Find("第 2 步 · 红方 · 炮二平五")
	third, _ := g.Find("第 3 步 · 黑方 · 马2进3")
	if first.X != third.X || second.Y != third.Y || first.Y >= second.Y || second.X >= first.X {
		t.Errorf("cells at %v, %v, %v", first, second, third)
	}
}

// A record without a move has nothing to play or step, but can be tried from.
func TestReplayWithoutMoves(t *testing.T) {
	for _, wide := range []bool{false, true} {
		w, h := float32(360), float32(700)
		if wide {
			w, h = 1280, 800
		}
		g := replayPage(t, w, h, strings.Replace(rules.StartFEN, " w ", " b ", 1))
		for _, gone := range []string{"起始", "自动播放", "末步", "播放进度", "选择步数 · 0 / 0 步"} {
			if hasLabel(g.Tester, gone) {
				t.Errorf("wide %v: %s without a move", wide, gone)
			}
		}
		g.Key(0, ui.KeySpace)
		g.Key(0, ui.KeyRight)
		g.pass(5 * time.Second)
		g.wantPly(0)
		if wide {
			wantText(t, g.Tester, "暂无着法记录")
			wantText(t, g.Tester, "黑方先行")
		} else {
			wantText(t, g.Tester, "黑方先行，可从此局面开始试走")
			if hasLabel(g.Tester, "着法") {
				t.Error("着法 without a move")
			}
		}
		g.press("从这里下")
		g.pass(time.Second)
		wantText(t, g.Tester, "沙盘试走")
		if wide {
			wantText(t, g.Tester, "等待落子")
		}
	}
}

// A trial that Black begins shows no round before its first move.
func TestReplayTrialBlackFirst(t *testing.T) {
	g := replayPage(t, 1280, 800, strings.Replace(rules.StartFEN, " w ", " b ", 1))
	g.press("从这里下")
	if g.HasText("01") {
		t.Fatalf("a round without a move: %q", g.Texts())
	}
}

// Changing the window's size and the skin leaves a replay that plays alone.
func TestReplayPlaysThroughLayouts(t *testing.T) {
	g := replayPage(t, 360, 700, rules.StartFEN, longGame...)
	idle := g.Timers()
	g.press("自动播放")
	g.pass(1000 * time.Millisecond)
	g.Resize(1280, 800)
	g.Frame()
	g.a.Skin.Set(skin.Of("chunxiao"))
	g.Frame()
	g.Resize(640, 820)
	g.Frame()
	if n := g.Timers(); n != idle+1 {
		t.Fatalf("%d timers more, want 1", n-idle)
	}
	g.wantPly(0)
	g.pass(550 * time.Millisecond)
	g.wantPly(1)
	g.pass(1500 * time.Millisecond)
	g.wantPly(2)
}

// manyMoves is a legal game of n moves: knights and rooks come and go, so that
// nothing is taken and no position ends it.
func manyMoves(t *testing.T, n int) []string {
	t.Helper()
	game, err := rules.NewGame(rules.StartFEN, rules.Options{})
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for i := range n {
		legal := game.LegalMoves()
		if len(legal) == 0 {
			t.Fatalf("the game ends after %d moves", i)
		}
		m := legal[(i*7)%len(legal)]
		if err := game.Play(m); err != nil {
			t.Fatal(err)
		}
		out = append(out, m.String())
	}
	return out
}

// In every size, skin and language each part has its place: nothing leaves the
// window or its panel, and the board keeps clear of the panels.
func TestReplayLayouts(t *testing.T) {
	long := manyMoves(t, 130)
	for _, size := range [][2]float32{{320, 568}, {360, 700}, {640, 820}, {1088, 680}, {1280, 720}, {1280, 800}} {
		for _, id := range []string{"pavilion", "chunxiao"} {
			for _, lang := range []string{"zh-Hans", "en"} {
				t.Run(fmt.Sprintf("%vx%v %s %s", size[0], size[1], id, lang), func(t *testing.T) {
					g := replayPage(t, size[0], size[1], rules.StartFEN, long...)
					g.a.Skin.Set(skin.Of(id))
					g.SetLocale(lang)
					g.core.ReplayJump(119)
					g.pass(time.Second)
					say := func(zh, en string) string {
						if lang == "en" {
							return en
						}
						return zh
					}
					window := ui.Rect{W: size[0], H: size[1]}
					in := func(label string) ui.Rect {
						t.Helper()
						r, ok := g.Find(label)
						if !ok {
							t.Fatalf("no %s: %q", label, g.Texts())
						}
						if r.X < window.X || r.Y < window.Y || r.X+r.W > window.W || r.Y+r.H > window.H {
							t.Errorf("%s at %v leaves the window", label, r)
						}
						return r
					}
					b := in(say("棋盘", "Board"))
					if min(b.W, b.H*0.9) < size[0]*0.8 && size[0] < 600 {
						t.Errorf("board %v is small", b)
					}
					keys := []string{say("起始", "Start"), say("上一步", "Back"), say("自动播放", "Auto-play"), say("下一步", "Forward"), say("末步", "End"),
						say("选择步数 · 119 / 130 步", "Go to move · 119 / 130"), say("播放进度", "Progress"), say("播放速度 · 1×", "Speed · 1×"),
						say("录入棋谱", "Save game"), say("从这里下", "Play from here")}
					if size[0] < 1000 {
						keys = append(keys, say("着法", "Moves"))
					}
					var at []ui.Rect
					for _, k := range keys {
						r := in(k)
						if r.W < 44 || r.H < 44 {
							t.Errorf("%s is %v", k, r)
						}
						if r.X < b.X+b.W && b.X < r.X+r.W && r.Y < b.Y+b.H && b.Y < r.Y+r.H {
							t.Errorf("%s at %v lies on the board %v", k, r, b)
						}
						for i, o := range at {
							if r.X < o.X+o.W && o.X < r.X+r.W && r.Y < o.Y+o.H && o.Y < r.Y+r.H {
								t.Errorf("%s at %v lies on %s at %v", k, r, keys[i], o)
							}
						}
						at = append(at, r)
					}
					name := fmt.Sprintf("%s-%vx%v-%s", id, size[0], size[1], lang)
					g.shot(name)
					if size[0] < 1000 {
						g.press(say("着法", "Moves"))
						g.pass(500 * time.Millisecond)
						g.shot(name + "-list")
					}
					// The list has come to the move shown.
					_, notes := g.a.Replay.Peek(), g.a.Replay.Peek().Moves[rules.Simplified]
					in(say("第 119 步 · 红方 · ", "Move 119 · Red · ") + notes[118])
					if size[0] < 1000 {
						g.press(say("着法", "Moves"))
					}
					g.press(say("选择步数 · 119 / 130 步", "Go to move · 119 / 130"))
					g.pass(500 * time.Millisecond)
					in(say("播放到此", "Play to it"))
					g.shot(name + "-target")
					g.Key(0, ui.KeyEscape)
					g.press(say("从这里下", "Play from here"))
					g.pass(time.Second)
					in(say("退出沙盘", "Leave the sandbox"))
					g.shot(name + "-trial")
				})
			}
		}
	}
}

// The pictures for the delivery: a target set and a trial, in both skins.
func TestReplayPictures(t *testing.T) {
	if os.Getenv("REPLAY_SHOTS") == "" {
		t.Skip("REPLAY_SHOTS names no directory")
	}
	for _, id := range []string{"pavilion", "chunxiao"} {
		for _, wide := range []bool{false, true} {
			name, w, h := id+"-portrait", float32(360), float32(700)
			if wide {
				name, w, h = id+"-wide", 1280, 800
			}
			g := replayPage(t, w, h, rules.StartFEN, longGame...)
			g.a.Skin.Set(skin.Of(id))
			g.core.ReplayJump(8)
			g.pass(time.Second)
			g.shot(name)
			if !wide {
				g.press("着法")
				g.pass(time.Second)
				g.shot(name + "-list")
				g.press("着法")
			}
			g.press("选择步数 · 8 / 24 步")
			g.pass(time.Second)
			g.shot(name + "-target")
			g.press("取消")
			g.pick("18", "播放到此")
			g.pass(3100 * time.Millisecond)
			g.shot(name + "-playing")
			g.press("末步")
			g.pick("18", "直接跳转")
			g.press("从这里下")
			for _, sq := range []string{"a0", "a1", "a9", "b9", "g2"} {
				s, err := rules.ParseSquare(sq)
				if err != nil {
					t.Fatal(err)
				}
				g.core.SandboxTap(s)
				g.pass(time.Second)
			}
			g.shot(name + "-trial")
		}
	}
}

// bookPage opens a saved game over the list of saved games, with the real core
// playing it.
func bookPage(t *testing.T, w, h float32, id, name string, moves ...string) *computerGame {
	t.Helper()
	g := replayCore(t)
	g.Resize(w, h)
	g.a.Skin.Set(skin.Of(id))
	r := protocol.Record{RecordSummary: savedSummary("1", name, protocol.SourceFree), StartFEN: rules.StartFEN, Moves: moves}
	g.a.Record.Set(record.Snapshot{Saved: []protocol.RecordSummary{r.RecordSummary}, Detail: &r})
	g.a.Router.Push("/saved-games")
	var ms []rules.Move
	for _, m := range moves {
		ms = append(ms, parseMove(t, m))
	}
	if err := g.core.OpenReplay(rules.StartFEN, ms); err != nil {
		t.Fatal(err)
	}
	g.a.Router.Push("/saved-games/1")
	g.pass(time.Second)
	return g
}

// The detail of a saved game fits every window in both skins, with its moves
// and without, and so do its dialogs.
func TestSavedGameFits(t *testing.T) {
	const long = "二〇二六年冬月与老友对局之车马兵残局"
	for _, size := range [][2]float32{{320, 568}, {360, 700}, {390, 844}, {640, 820}, {1088, 680}, {1280, 800}} {
		for _, id := range []string{"pavilion", "chunxiao"} {
			for kind, moves := range map[string][]string{"book": longGame, "end": nil} {
				name := "车兵残局"
				if kind == "book" && size[0] != 360 {
					name = long
				}
				g := bookPage(t, size[0], size[1], id, name, moves...)
				at := fmt.Sprintf("%s-%s-%.0fx%.0f", kind, id, size[0], size[1])
				in := func(labels ...string) {
					t.Helper()
					for _, l := range labels {
						r, ok := g.Find(l)
						if !ok || r.X < 0 || r.Y < 0 || r.X+r.W > size[0]+.5 || r.Y+r.H > size[1]+.5 || r.H < 32 {
							t.Errorf("%s: %s at %v, %v", at, l, r, ok)
						}
					}
				}
				in("棋盘", "返回", "棋谱管理", "从这里下")
				g.shot(at)
				g.press("棋谱管理")
				g.pass(time.Second)
				in("修改名称", "导出棋谱 PGN", "局面推演", "删除棋谱", "取消")
				g.shot(at + "-manage")
				g.press("修改名称")
				g.pass(time.Second)
				g.SetInsets(0, 0, size[1]*.45, 0) // the keyboard
				g.pass(time.Second)
				in("保存", "取消")
				if r, _ := g.Find("保存"); r.Y+r.H > size[1]*.55 {
					t.Errorf("%s: the keyboard covers 保存 at %v", at, r)
				}
				g.shot(at + "-rename")
			}
		}
	}
}

// Moves tried from a saved game, and the editor opened from it, one pasted into
// included, leave its record and its place as they were.
func TestSavedGameStaysAsItWas(t *testing.T) {
	g := bookPage(t, 360, 700, "pavilion", "车兵残局", longGame...)
	g.press("末步")
	g.press("上一步")
	g.press("从这里下")
	g.pass(time.Second)
	g.Key(0, ui.KeyBack)
	g.pass(time.Second)
	g.wantPly(len(longGame) - 1)
	g.press("棋谱管理")
	g.pass(time.Second)
	g.press("局面推演")
	g.pass(time.Second)
	if p := g.a.Router.Path(); p != "/game/editor" {
		t.Fatalf("at %s", p)
	}
	g.SetClipboard(pasteFEN)
	g.press("菜单")
	g.pass(time.Second)
	g.press("粘贴局面")
	g.pass(time.Second)
	g.press("替换当前局面")
	g.pass(time.Second)
	if fen := g.a.Study.Peek().Editor.FEN(); fen != pasteFEN {
		t.Errorf("the editor holds %s", fen)
	}
	g.press("返回")
	g.pass(time.Second)
	g.wantPly(len(longGame) - 1)
	d := g.a.Record.Peek().Detail
	if d.StartFEN != rules.StartFEN || strings.Join(d.Moves, " ") != strings.Join(longGame, " ") {
		t.Errorf("the saved game changed: %+v", d)
	}
}
