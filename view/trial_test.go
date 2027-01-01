package view

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core/local"
	"github.com/nova-digital-tech/xiaoju-clients/core/online"
	"github.com/nova-digital-tech/xiaoju-clients/core/settings"
)

// trialOf is the core's sandbox on the start position after moves.
func trialOf(t testing.TB, moves ...string) local.SandboxSnapshot {
	t.Helper()
	sb, err := local.NewSandbox(rules.StartFEN)
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range moves {
		m, err := rules.ParseMove(text)
		if err != nil {
			t.Fatal(err)
		}
		sb.Tap(m.From)
		sb.Tap(m.To)
	}
	return sb.Snapshot()
}

// openTrial shows g in look in a window of size, with the sandbox open on sb.
func openTrial(t *testing.T, g online.Snapshot, look string, size [2]float32, sb local.SandboxSnapshot) (*fakeCore, *ui.Tester) {
	t.Helper()
	f, _, tt := openOnline(t, g)
	publishSettings(f, tt, settings.Snapshot{Skin: look, Coordinates: true})
	tt.Resize(size[0], size[1])
	tt.Frame()
	tt.Advance(time.Second)
	click(t, tt, "沙盘")
	f.answer(tt, sb)
	tt.Advance(time.Second)
	f.calls = nil
	return f, tt
}

// TestTrialShots writes pictures of the game page and its sandbox into the
// directory XJ_SHOTS names, for a look at them; without it, it is skipped.
func TestTrialShots(t *testing.T) {
	dir := os.Getenv("XJ_SHOTS")
	if dir == "" {
		t.Skip("XJ_SHOTS is not set")
	}
	shot := func(tt *ui.Tester, name string) {
		w, err := os.Create(filepath.Join(dir, name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		defer w.Close()
		if err := png.Encode(w, tt.Image()); err != nil {
			t.Fatal(err)
		}
	}
	for _, look := range []string{settings.SkinPavilion, settings.SkinChunxiao} {
		for _, size := range [][2]float32{{360, 740}, {640, 900}, {1280, 800}, {1920, 1080}} {
			g := onlineGame()
			g.Players[rules.Black].Name = "一二三四五六七八九十甲乙"
			name := fmt.Sprintf("%s-%.0fx%.0f", look, size[0], size[1])
			f, _, tt := openOnline(t, g)
			publishSettings(f, tt, settings.Snapshot{Skin: look, Coordinates: true})
			tt.Resize(size[0], size[1])
			tt.Frame()
			tt.Advance(time.Second)
			shot(tt, name+"-game")
			key := mustFind(t, tt, g.Players[rules.Black].Name+" 资料")
			tt.MoveTo(ui.Point{X: key.X + key.W - 8, Y: key.Y + key.H/2})
			tt.Advance(time.Second)
			shot(tt, name+"-nick")
			tt.MoveTo(ui.Point{X: size[0] / 2, Y: size[1] / 2})
			tt.Advance(time.Second)
			click(t, tt, "沙盘")
			f.answer(tt, trialOf(t, "h2e2", "h9g7", "h0g2"))
			tt.Advance(time.Second)
			shot(tt, name+"-sandbox")
			g.Moves, g.Board.Turn = append(g.Moves, rules.Move{}), rules.Red
			publishOnline(f, tt, g)
			shot(tt, name+"-sandbox-notice")
			publishChat(f, tt, cardOf(g, "u2", 86))
			shot(tt, name+"-sandbox-card")
		}
		// The sandbox's copy where it has the least room, and in a wide window.
		for _, lang := range []string{"zh-Hans", "en"} {
			for _, size := range [][2]float32{{320, 548}, {1280, 800}} {
				g := onlineGame()
				g.Board.Turn = rules.Black
				name := fmt.Sprintf("%s-%.0fx%.0f-%s", look, size[0], size[1], lang)
				f, _, tt := openOnline(t, g)
				tt.SetLocale(lang)
				publishSettings(f, tt, settings.Snapshot{Skin: look, Coordinates: true})
				tt.Resize(size[0], size[1])
				tt.Frame()
				tt.Advance(time.Second)
				if err := tt.Click(map[string]string{"zh-Hans": "沙盘", "en": "Sandbox"}[lang]); err != nil {
					t.Fatal(err)
				}
				sb := trialOf(t, "h2e2", "h9g7", "h0g2")
				sb.Ply, sb.Total = 12, 12
				f.answer(tt, sb)
				tt.Advance(time.Second)
				shot(tt, name+"-sandbox")
				g.Moves, g.Board.Turn = append(g.Moves, rules.Move{}), rules.Red
				publishOnline(f, tt, g)
				shot(tt, name+"-sandbox-notice")
			}
		}
	}
}

// keyRect is what the button named name takes of the window.
func keyRect(t *testing.T, tt *ui.Tester, name string) ui.Rect {
	t.Helper()
	k, ok := tt.AccessByRole(ui.RoleButton, name)
	if !ok {
		t.Fatalf("no button %q: %q", name, tt.Texts())
	}
	return k.Bounds
}

var trialSkins = []string{settings.SkinPavilion, settings.SkinChunxiao}

// trialWindows are five phones, two upright tablets, and three desktop
// windows, the last a full screen.
var trialWindows = [][2]float32{{320, 568}, {360, 640}, {375, 667}, {390, 844}, {430, 932}, {640, 900}, {820, 1180}, {1280, 800}, {1440, 900}, {1920, 1080}}

// In every skin and window the sandbox is on the game's own board: the board
// is where it was and as large, before, in and after it; nothing is a panel
// over the page; its three keys are in the window and take a finger; and it
// says it is the sandbox. Another size and another skin keep it.
func TestTrialKeepsTheBoard(t *testing.T) {
	for _, look := range trialSkins {
		for _, size := range trialWindows {
			name := fmt.Sprintf("%s %v", look, size)
			g := onlineGame()
			f, _, tt := openOnline(t, g)
			publishSettings(f, tt, settings.Snapshot{Skin: look, Coordinates: true})
			tt.Resize(size[0], size[1])
			tt.Frame()
			tt.Advance(time.Second)
			before := mustFind(t, tt, "棋盘")
			if key := keyRect(t, tt, "沙盘"); key.W < 43.9 || key.H < 43.9 {
				t.Errorf("%s: 沙盘 takes %v, less than a finger", name, key)
			}
			click(t, tt, "沙盘")
			f.answer(tt, trialOf(t, "h2e2"))
			tt.Advance(time.Second)
			f.calls = nil
			if in := mustFind(t, tt, "棋盘"); in != before {
				t.Errorf("%s: the board moved from %v to %v", name, before, in)
			}
			window := ui.Rect{W: size[0], H: size[1]}
			for _, key := range []string{"撤回", "重置", "返回实战"} {
				if r := keyRect(t, tt, key); !within(r, window) || r.H < 43.9 || r.W < 43.9 {
					t.Errorf("%s: the key %s at %v", name, key, r)
				}
			}
			if hasLabel(tt, "沙盘") || hasLabel(tt, "关闭") || hasLabel(tt, "棋局菜单") || hasLabel(tt, "退出棋局") {
				t.Errorf("%s: the game's keys stay in the sandbox: %q", name, tt.Texts())
			}
			wide := size[0] > size[1]
			if wide != hasLabel(tt, "推演着法") || wide != tt.HasText("炮二平五") {
				t.Errorf("%s: the trial moves: %q", name, tt.Texts())
			}
			if !hasLabel(tt, "沙盘推演 · 黑方走 · 第 1 步") && !hasLabel(tt, "沙盘推演 · 黑方走 · 第 1 步 · 实战计时中 · 试走不计入棋局") {
				t.Errorf("%s: the sandbox does not say what it is: %q", name, tt.Texts())
			}
			// Another skin, then another window and back: still the sandbox.
			other := settings.SkinChunxiao
			if look == other {
				other = settings.SkinPavilion
			}
			publishSettings(f, tt, settings.Snapshot{Skin: other, Coordinates: true})
			tt.Resize(size[1], size[0])
			tt.Frame()
			tt.Advance(time.Second)
			publishSettings(f, tt, settings.Snapshot{Skin: look, Coordinates: true})
			tt.Resize(size[0], size[1])
			tt.Frame()
			tt.Advance(time.Second)
			if len(f.calls) > 0 || !hasLabel(tt, "返回实战") {
				t.Errorf("%s: a new size or skin left the sandbox: %q", name, f.calls)
			}
			if in := mustFind(t, tt, "棋盘"); in != before {
				t.Errorf("%s: the board is at %v after the changes, was %v", name, in, before)
			}
			click(t, tt, "返回实战")
			f.answer(tt, local.SandboxSnapshot{})
			tt.Advance(time.Second)
			if after := mustFind(t, tt, "棋盘"); after != before || !hasLabel(tt, "沙盘") {
				t.Errorf("%s: after the sandbox the board is at %v, was %v: %q", name, after, before, tt.Texts())
			}
			if tt.FrameRequested() {
				t.Errorf("%s: the page at rest asks for frames", name)
			}
		}
	}
}

// A tap on the board goes to the sandbox while it is on and to the game
// otherwise, never to both.
func TestTrialTapsTheSandbox(t *testing.T) {
	f, tt := openTrial(t, onlineGame(), settings.SkinPavilion, [2]float32{360, 740}, trialOf(t))
	king := (&computerGame{t: t, Tester: tt}).at(sq(4, 0))
	tt.ClickAt(king)
	tt.Advance(time.Second)
	wantCalls(t, f, "sandbox tap e0")
	click(t, tt, "返回实战")
	f.answer(tt, local.SandboxSnapshot{})
	tt.Advance(time.Second)
	f.calls = nil
	tt.ClickAt(king)
	tt.Advance(time.Second)
	wantCalls(t, f, "online tap e0")
}

// The game goes on under the sandbox: the clocks run on the plates, a move of
// the opponent is said and leaves the trial as it is, and 返回实战 shows the
// game's latest position.
func TestTrialUnderTheGame(t *testing.T) {
	for _, size := range [][2]float32{{360, 740}, {1280, 800}} {
		g := onlineGame()
		g.Board.Turn = rules.Black
		g.Clock.Running, g.Clock.Active = true, rules.Black
		f, tt := openTrial(t, g, settings.SkinPavilion, size, trialOf(t, "h2e2"))
		if tt.HasText("对手已落子，轮到你走") {
			t.Fatalf("%v: said before the opponent moved", size)
		}
		tt.Advance(3 * time.Second)
		if count(tt, "10:00") != 1 {
			t.Errorf("%v: the clock stands under the sandbox: %q", size, tt.Texts())
		}
		g.Moves, g.Board.Turn = append(g.Moves, parseMove(t, "h9g7")), rules.Red
		g.Clock.Active = rules.Red
		publishOnline(f, tt, g)
		if !tt.HasText("对手已落子，轮到你走") {
			t.Errorf("%v: the opponent's move is not said: %q", size, tt.Texts())
		}
		if len(f.calls) > 0 || !hasLabel(tt, "返回实战") {
			t.Errorf("%v: the opponent's move touched the sandbox: %q", size, f.calls)
		}
		if size[0] > size[1] && !tt.HasText("实战 · 轮到你走") {
			t.Errorf("%v: the plate does not say whose turn the game's is: %q", size, tt.Texts())
		}
		click(t, tt, "返回实战")
		wantCalls(t, f, "close sandbox")
		f.answer(tt, local.SandboxSnapshot{})
		tt.Advance(time.Second)
		if tt.HasText("对手已落子，轮到你走") || hasLabel(tt, "返回实战") {
			t.Errorf("%v: the sandbox stays: %q", size, tt.Texts())
		}
		if !hasLabel(tt, "小橘 轮到走棋") {
			t.Errorf("%v: the game's latest turn is not shown: %q", size, tt.Texts())
		}
	}
}

// Escape and Back close what is open over the sandbox first, the player's
// card, then the sandbox, and only then ask about leaving the game.
func TestTrialEscape(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyEscape, ui.KeyBack} {
		g := cardGame()
		f, tt := openTrial(t, g, settings.SkinPavilion, [2]float32{1280, 800}, trialOf(t, "h2e2"))
		publishChat(f, tt, cardOf(g, "u2", 86))
		if !hasLabel(tt, "棋手资料") || !hasLabel(tt, "返回实战") {
			t.Fatalf("the card over the sandbox: %q", tt.Texts())
		}
		f.calls = nil
		tt.Key(0, ui.KeyEscape) // a dialog's own key
		tt.Advance(time.Second)
		wantCalls(t, f, "hide player")
		publishChat(f, tt, chatOf(g))
		if !hasLabel(tt, "返回实战") || !tt.HasText("炮二平五") {
			t.Fatalf("closing the card left the sandbox: %q", tt.Texts())
		}
		f.calls = nil
		tt.Key(0, key)
		tt.Advance(time.Second)
		wantCalls(t, f, "close sandbox")
		f.answer(tt, local.SandboxSnapshot{})
		tt.Advance(time.Second)
		if hasLabel(tt, "返回实战") || tt.HasText("确定退出") {
			t.Fatalf("%v: after the sandbox closed: %q", key, tt.Texts())
		}
	}
}

// A wide window's plate is one in both skins: the player above, and below the
// turn in words with the game's time and the move's; no 走 on it.
func TestWidePlate(t *testing.T) {
	for _, look := range trialSkins {
		g := onlineGame()
		f, _, tt := openOnline(t, g)
		publishSettings(f, tt, settings.Snapshot{Skin: look, Coordinates: true})
		tt.Resize(1280, 800)
		tt.Frame()
		tt.Advance(time.Second)
		for _, want := range []string{"轮到你走", "等待中", "象 · 童生·拔萃", "步时 1:00"} {
			if !tt.HasText(want) {
				t.Errorf("%s: no %q on the plates: %q", look, want, tt.Texts())
			}
		}
		if count(tt, "走") > 0 {
			t.Errorf("%s: 走 on a wide plate", look)
		}
		mine, theirs := mustFind(t, tt, "小橘 轮到走棋"), mustFind(t, tt, "松风")
		if mine.W != theirs.W || mine.H != theirs.H || mine.X != theirs.X || mine.H <= 0 {
			t.Errorf("%s: the plates %v and %v", look, theirs, mine)
		}
		g.Board.Turn = rules.Black
		publishOnline(f, tt, g)
		if !tt.HasText("对方思考") {
			t.Errorf("%s: the opponent's turn is not said: %q", look, tt.Texts())
		}
	}
}

// count is how many of the window's texts are s.
func count(tt *ui.Tester, s string) (n int) {
	for _, text := range tt.Texts() {
		if text == s {
			n++
		}
	}
	return n
}

// A name the plate cuts shows whole as the mouse rests on it 400 ms, or a
// finger holds it, and such a hold opens no card; a name that fits has no tip,
// and a click on either opens the card as before. The card says a cut name
// whole, and a whole one not again.
func TestNickname(t *testing.T) {
	// The cut names are far too long for any plate, whatever the font: with
	// one near the plate's width, the fonts of Linux and of macOS disagree.
	long, short, mixed := "一二三四五六七八九十甲乙丙丁戊己", "松风", "Xiao橘子Player棋友2027 Grandmaster象棋"
	for _, look := range trialSkins {
		for _, size := range [][2]float32{{360, 740}, {1280, 800}} {
			for _, name := range []string{long, short, mixed} {
				at := fmt.Sprintf("%s %v %s", look, size, name)
				g := cardGame()
				g.Players[rules.Black].Name = name
				f, tt := openCard(t, g, look, size[0], size[1])
				cut := name != short
				n := count(tt, name)
				key := mustFind(t, tt, name+" 资料")
				if key.W <= 0 || key.X < 0 || key.X+key.W > size[0] {
					t.Fatalf("%s: the player's key at %v", at, key)
				}
				on := ui.Point{X: key.X + key.W - 8, Y: key.Y + key.H/2 - 6} // on the name, right of the avatar

				// The mouse.
				tt.MoveTo(on)
				tt.Advance(300 * time.Millisecond)
				if count(tt, name) != n {
					t.Errorf("%s: a tip before the mouse rested", at)
				}
				tt.Advance(200 * time.Millisecond)
				if shown := count(tt, name) > n; shown != cut {
					t.Errorf("%s: tip shown %v, cut %v: %q", at, shown, cut, tt.Texts())
				}
				tt.MoveTo(ui.Point{X: size[0] / 2, Y: size[1] / 2})
				tt.Advance(time.Second)
				if count(tt, name) != n {
					t.Errorf("%s: the tip stays after the mouse left", at)
				}

				// A finger, on a screen of its own.
				f, tt = openCard(t, g, look, size[0], size[1])
				f.calls = nil
				tt.Touch(1, ui.TouchBegan, on) // a screen tells of the finger itself too
				tt.FingerDown(on)
				tt.Advance(700 * time.Millisecond)
				if shown := count(tt, name) > n; shown != cut {
					t.Errorf("%s: held, tip shown %v, cut %v: %q", at, shown, cut, tt.Texts())
				}
				tt.FingerUp(on)
				if cut { // without word of the finger itself, the next press ends the tip
					far := ui.Point{X: size[0] / 2, Y: size[1] - 4}
					tt.FingerDown(far)
					tt.FingerUp(far)
					tt.Advance(time.Second)
					if count(tt, name) != n {
						t.Errorf("%s: the tip outlasts the next press", at)
					}
					tt.FingerDown(on)
					tt.Advance(700 * time.Millisecond)
					tt.FingerUp(on)
				}
				tt.Touch(1, ui.TouchEnded, on)
				tt.Advance(time.Second)
				if count(tt, name) != n {
					t.Errorf("%s: the tip stays after the finger lifted", at)
				}
				if opened := len(f.calls) > 0; opened == cut {
					t.Errorf("%s: after a hold the calls are %q", at, f.calls)
				}
				f.calls = nil
				tt.FingerDown(on)
				tt.Advance(100 * time.Millisecond)
				tt.FingerUp(on)
				tt.Advance(time.Second)
				wantCalls(t, f, "player u2")
				if tt.Timers() > 1 { // the clock's own
					t.Errorf("%s: %d timers left", at, tt.Timers())
				}

				// The card.
				publishChat(f, tt, cardOf(g, "u2", 86))
				card := mustFind(t, tt, "棋手资料")
				if said := count(tt, name) > n; said != cut {
					t.Errorf("%s: the card says the name %v, cut %v", at, said, cut)
				}
				want := float32(168)
				if cut {
					want = 198
				}
				if h := card.H / (card.W / 274); size[0] < size[1] && (h < want-1 || h > want+1) {
					t.Errorf("%s: the card is %v high in its own measure, want %v", at, h, want)
				}
			}
		}
	}
}

// Going in and out of the sandbox again and again leaves nothing behind:
// no timer, no node, and the same work for a round.
func TestTrialLeavesNothing(t *testing.T) {
	for _, size := range [][2]float32{{360, 740}, {1280, 800}} {
		f, tt := openTrial(t, onlineGame(), settings.SkinChunxiao, size, trialOf(t, "h2e2"))
		round := func() {
			click(t, tt, "返回实战")
			f.answer(tt, local.SandboxSnapshot{})
			tt.Advance(time.Second)
			click(t, tt, "沙盘")
			f.answer(tt, trialOf(t, "h2e2"))
			tt.Advance(time.Second)
		}
		round()
		timers, texts := tt.Timers(), len(tt.Texts())
		base := tt.Stats()
		round()
		one := tt.Stats()
		for range 30 {
			round()
		}
		last := tt.Stats()
		round()
		end := tt.Stats()
		if tt.Timers() != timers || len(tt.Texts()) != texts {
			t.Errorf("%v: %d timers and %d texts, were %d and %d", size, tt.Timers(), len(tt.Texts()), timers, texts)
		}
		if a, b := one.Bindings-base.Bindings, end.Bindings-last.Bindings; b > a {
			t.Errorf("%v: a round runs %d bindings after thirty, %d at first", size, b, a)
		}
		if a, b := one.Made-base.Made, end.Made-last.Made; b > a {
			t.Errorf("%v: a round makes %d nodes after thirty, %d at first", size, b, a)
		}
		if tt.FrameRequested() {
			t.Errorf("%v: the sandbox at rest asks for frames", size)
		}
	}
}
