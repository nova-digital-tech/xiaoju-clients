package view

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core/chat"
	"github.com/nova-digital-tech/xiaoju-clients/core/lan"
	"github.com/nova-digital-tech/xiaoju-clients/core/local"
	"github.com/nova-digital-tech/xiaoju-clients/core/online"
	"github.com/nova-digital-tech/xiaoju-clients/core/settings"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// square is where sq is drawn on the page's board.
func square(t *testing.T, tt *ui.Tester, sq rules.Square) ui.Point {
	return (&computerGame{t: t, Tester: tt}).at(sq)
}

// play taps a piece and where it goes, then drags another across the board.
func play(t *testing.T, tt *ui.Tester) {
	t.Helper()
	tt.ClickAt(square(t, tt, sq(4, 0)))
	tt.Advance(100 * time.Millisecond)
	tt.ClickAt(square(t, tt, sq(4, 1)))
	tt.Advance(100 * time.Millisecond)
	from, to := square(t, tt, sq(1, 2)), square(t, tt, sq(1, 5))
	tt.Press(from, 0)
	tt.MoveTo(ui.Point{X: (from.X + to.X) / 2, Y: (from.Y + to.Y) / 2})
	tt.MoveTo(to)
	tt.Release(to)
	tt.Advance(time.Second)
}

// taps are the calls that touch a board.
func taps(calls []string) (out []string) {
	for _, c := range calls {
		if strings.Contains(c, "tap ") {
			out = append(out, c)
		}
	}
	return out
}

// From the press on 沙盘 until the core's sandbox is there, nothing done on the
// board reaches the game: in a matched game, a friend game, Wi-Fi play and
// against the computer. A second press asks for no second sandbox; once it is
// there the board is the sandbox's alone; and after 返回实战, once the core
// closed it, the game's again.
func TestTrialOpeningTakesNoTap(t *testing.T) {
	check := func(mode string, f *fakeCore, tt *ui.Tester, ask, tap string) {
		t.Helper()
		f.calls = nil
		click(t, tt, "沙盘")
		play(t, tt)
		if hasLabel(tt, "返回实战") {
			t.Fatalf("%s: the sandbox shows before the core's answer", mode)
		}
		if err := tt.Click("沙盘"); err == nil { // the key is still there, and asks no more
			tt.Advance(time.Second)
		}
		play(t, tt)
		if !slices.Equal(f.calls, []string{ask}) {
			t.Fatalf("%s: while the sandbox opens the page called %q, want only %q", mode, f.calls, ask)
		}

		f.answer(tt, trialOf(t))
		tt.Advance(time.Second)
		f.calls = nil
		play(t, tt)
		if got := taps(f.calls); len(got) == 0 || slices.ContainsFunc(got, func(c string) bool { return !strings.HasPrefix(c, "sandbox tap ") }) {
			t.Fatalf("%s: in the sandbox the board called %q", mode, f.calls)
		}

		// Leaving: until the core's sandbox is gone the game takes nothing yet.
		f.calls = nil
		click(t, tt, "返回实战")
		play(t, tt)
		if !slices.Equal(f.calls, []string{"close sandbox"}) {
			t.Fatalf("%s: while the sandbox closes the page called %q", mode, f.calls)
		}
		f.answer(tt, local.SandboxSnapshot{})
		tt.Advance(time.Second)
		f.calls = nil
		tt.ClickAt(square(t, tt, sq(4, 0)))
		tt.Advance(time.Second)
		if !slices.Equal(f.calls, []string{tap}) {
			t.Fatalf("%s: back in the game a tap called %q, want %q", mode, f.calls, tap)
		}
	}
	for _, mode := range []string{"free", "friend", "wifi"} {
		g := onlineGame()
		switch mode {
		case "friend":
			g.Mode = "friend"
		case "wifi":
			g.Mode, g.RoomCode = "friend", lan.RoomCode
		}
		f, _, tt := openOnline(t, g)
		check(mode, f, tt, "online sandbox", "online tap e0")
	}
	f, _, tt := openGame(t, userGame())
	check("computer", f, tt, "local sandbox", "tap e0")
}

// Closed while it opens, by Escape or by Back, the sandbox stays closed when
// its answer comes late; opened again meanwhile, only the answer to the new
// request opens it. An answer that opened nothing gives the board back.
func TestTrialLateAndRefusedAnswers(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyEscape, ui.KeyBack} {
		f, _, tt := openOnline(t, onlineGame())
		click(t, tt, "沙盘") // request 1
		tt.Key(0, key)
		tt.Advance(time.Second)
		wantCalls(t, f, "online sandbox", "close sandbox")
		if tt.HasText("确定退出") {
			t.Fatalf("%v left the game, not the sandbox: %q", key, tt.Texts())
		}
		click(t, tt, "沙盘") // the second request
		late := trialOf(t, "h2e2")
		late.Ask = 1
		f.l.Snapshot(late) // the first request's sandbox
		tt.Frame()
		tt.Advance(time.Second)
		if hasLabel(tt, "返回实战") || tt.HasText("炮二平五") {
			t.Fatalf("%v: an older sandbox shows as the new one: %q", key, tt.Texts())
		}
		f.calls = nil
		play(t, tt)
		wantCalls(t, f)
		f.reply(tt, local.SandboxSnapshot{}, 2) // and its closing
		play(t, tt)
		wantCalls(t, f)
		f.answer(tt, trialOf(t)) // the second request, numbered 3
		tt.Advance(time.Second)
		if !hasLabel(tt, "返回实战") || !hasLabel(tt, "沙盘推演 · 红方走 · 第 0 步") {
			t.Fatalf("%v: the new sandbox did not open: %q", key, tt.Texts())
		}

		// Closed with nothing asked anew, a late sandbox opens nothing, and
		// the game has its board back once that sandbox is gone.
		f, _, tt = openOnline(t, onlineGame())
		click(t, tt, "沙盘")
		tt.Key(0, key)
		tt.Advance(time.Second)
		f.reply(tt, trialOf(t), 1)
		tt.Advance(time.Second)
		f.calls = nil
		play(t, tt)
		if hasLabel(tt, "返回实战") || len(f.calls) > 0 {
			t.Fatalf("%v: a late sandbox opened, or the board called %q", key, f.calls)
		}
		f.reply(tt, local.SandboxSnapshot{}, 2)
		tt.ClickAt(square(t, tt, sq(4, 0)))
		tt.Advance(time.Second)
		wantCalls(t, f, "online tap e0")
	}

	// Refused: the answer has the request's number and no sandbox.
	f, _, tt := openOnline(t, onlineGame())
	click(t, tt, "沙盘")
	f.answer(tt, local.SandboxSnapshot{})
	tt.Advance(time.Second)
	if hasLabel(tt, "返回实战") || !hasLabel(tt, "沙盘") {
		t.Fatalf("after a refusal: %q", tt.Texts())
	}
	f.calls = nil
	tt.ClickAt(square(t, tt, sq(4, 0)))
	tt.Advance(time.Second)
	wantCalls(t, f, "online tap e0")
	f.calls = nil
	click(t, tt, "沙盘") // and it can be asked for again
	f.answer(tt, trialOf(t))
	tt.Advance(time.Second)
	if !hasLabel(tt, "返回实战") {
		t.Fatalf("no sandbox after a refusal: %q", tt.Texts())
	}
}

// The game ends while its sandbox opens: the result shows, the request is
// withdrawn, and the late sandbox opens nothing.
func TestTrialOpeningGameEnds(t *testing.T) {
	g := onlineGame()
	f, _, tt := openOnline(t, g)
	click(t, tt, "沙盘")
	g.Over, g.Final = true, true
	g.Result = online.Result{Winner: rules.Black, Reason: "checkmate"}
	publishOnline(f, tt, g)
	if !slices.Contains(f.calls, "close sandbox") {
		t.Fatalf("the end did not withdraw the sandbox: %q", f.calls)
	}
	f.answer(tt, trialOf(t))
	tt.Advance(3 * time.Second)
	wantText(t, tt, "黑方胜 · 绝杀")
	if hasLabel(tt, "返回实战") || hasLabel(tt, "沙盘推演 · 红方走 · 第 0 步") {
		t.Fatalf("the sandbox over the result: %q", tt.Texts())
	}
}

// That the opponent moved is said only while it is so: it is the user's turn
// in a game with more moves than when it was last the opponent's, or than
// when the sandbox opened. The trial is as it was through all of it.
func TestTrialNotice(t *testing.T) {
	const line = "对手已落子，轮到你走"
	for _, you := range []rules.Color{rules.Red, rules.Black} {
		for _, size := range [][2]float32{{360, 740}, {1280, 800}} {
			at := fmt.Sprintf("%v %v", you, size)
			them := you.Opponent()
			g := onlineGame()
			g.You, g.Board.Turn = you, them
			g.Moves = []rules.Move{parseMove(t, "h2e2")}
			f, tt := openTrial(t, g, settings.SkinPavilion, size, trialOf(t, "b0c2"))
			moved := func(n int, turn rules.Color) {
				g.Moves = make([]rules.Move, n)
				g.Board.Turn = turn
				publishOnline(f, tt, g)
			}
			want := func(step string, shown bool) {
				t.Helper()
				if tt.HasText(line) != shown {
					t.Errorf("%s: %s: the line shows %v, want %v: %q", at, step, !shown, shown, tt.Texts())
				}
				if !hasLabel(tt, "返回实战") || len(f.calls) > 0 {
					t.Errorf("%s: %s: the sandbox was touched: %q", at, step, f.calls)
				}
				if size[0] > size[1] && !tt.HasText("马八进七") {
					t.Errorf("%s: %s: the trial move is gone: %q", at, step, tt.Texts())
				}
			}
			want("opened on their turn", false)
			moved(1, them)
			want("the same position again", false)
			moved(2, you)
			want("they moved", true)
			moved(2, you)
			want("the same position again", true)
			moved(1, them)
			want("their move was taken back", false)
			if size[0] > size[1] && !tt.HasText("实战 · 对方思考") {
				t.Errorf("%s: the plate does not say it is their turn: %q", at, tt.Texts())
			}
			moved(2, you)
			want("they moved again", true)
			moved(0, you)
			want("the server set an earlier position, the user to move", false)
			moved(1, them)
			moved(2, you)
			want("and they moved", true)
			g.Reconnecting = true
			moved(2, you)
			g.Reconnecting = false
			moved(3, them)
			want("after a reconnection it is their turn", false)
			moved(4, you)
			want("they moved after it", true)

			// Closed and opened again on the user's turn: nothing to say.
			click(t, tt, "返回实战")
			f.answer(tt, local.SandboxSnapshot{})
			tt.Advance(time.Second)
			if tt.HasText(line) {
				t.Errorf("%s: the line outlasts the sandbox", at)
			}
			click(t, tt, "沙盘")
			f.answer(tt, trialOf(t, "b0c2"))
			tt.Advance(time.Second)
			f.calls = nil
			want("opened on the user's turn", false)
			// The user's own move, sent before and confirmed now, is not the opponent's.
			moved(5, them)
			want("the user's move was confirmed", false)
			moved(5, them)
			want("and confirmed again", false)
			moved(6, you)
			want("they answered it", true)
			g.Over = true
			g.Result = online.Result{Winner: them, Reason: "resign"}
			publishOnline(f, tt, g)
			tt.Advance(3 * time.Second)
			if tt.HasText(line) || hasLabel(tt, "返回实战") {
				t.Errorf("%s: the sandbox outlasts the game: %q", at, tt.Texts())
			}
		}
	}
}

// opens are the SetChatOpen calls since the last look.
func (f *fakeCore) opens() []bool {
	out := f.chatOpen
	f.chatOpen = nil
	return out
}

// In a wide window the chat is in sight, and the core is told so; under the
// sandbox's moves it is not, and is told that, once each way however often
// the sandbox opens. What arrives meanwhile is unread, also after the window
// turned upright, until the chat is seen again. What was typed stays, and a
// field nobody sees takes no key.
func TestTrialHidesTheChat(t *testing.T) {
	g := onlineGame()
	g.Mode = "friend"
	f, _, tt := openOnline(t, g)
	tt.Resize(1280, 800)
	tt.Frame()
	publishChat(f, tt, chatOf(g))
	tt.Advance(time.Second)
	if got := f.opens(); len(got) == 0 || !got[len(got)-1] {
		t.Fatalf("a wide window's chat is not told open: %v", got)
	}
	if err := tt.Focus("聊天输入"); err != nil {
		t.Fatal(err)
	}
	tt.Type("这步")
	tt.Frame()
	in, out := func() {
		click(t, tt, "沙盘")
		f.answer(tt, trialOf(t, "h2e2"))
		tt.Advance(time.Second)
	}, func() {
		click(t, tt, "返回实战")
		f.answer(tt, local.SandboxSnapshot{})
		tt.Advance(time.Second)
	}
	in()
	if got := f.opens(); !slices.Equal(got, []bool{false}) {
		t.Fatalf("entering the sandbox told the core %v, want one false", got)
	}
	if _, ok := tt.AccessNamed("聊天输入"); ok {
		t.Error("the hidden chat's field is still offered")
	}
	// Keys go nowhere: nothing is sent, nothing is added to the draft.
	f.calls = nil
	tt.Type("好险")
	tt.Key(0, ui.KeyEnter)
	tt.Advance(time.Second)
	if slices.ContainsFunc(f.calls, func(c string) bool { return strings.HasPrefix(c, "chat ") }) {
		t.Fatalf("the hidden chat sent: %q", f.calls)
	}
	out()
	if got := f.opens(); !slices.Equal(got, []bool{true}) {
		t.Fatalf("back in the wide game the core was told %v, want one true", got)
	}
	if !tt.HasText("2/50") { // the draft is as it was left: two characters
		t.Fatalf("the draft after the sandbox: %q", tt.Texts())
	}
	in()
	f.opens()
	// A message arrives; the core, told the chat is shut, counts it unread.
	c := chatOf(g, chat.Message{Kind: chat.KindText, Text: "在吗"})
	c.Unread = 1
	publishChat(f, tt, c)
	tt.Resize(360, 740) // upright, still in the sandbox
	tt.Frame()
	tt.Advance(time.Second)
	if got := f.opens(); len(got) > 0 {
		t.Fatalf("turning upright in the sandbox told the core %v", got)
	}
	out()
	if got := f.opens(); len(got) > 0 {
		t.Fatalf("leaving the sandbox upright told the core %v: the chat is still shut", got)
	}
	if !hasLabel(tt, "聊天，有未读消息") {
		t.Fatalf("the unread message is not marked: %q", tt.Texts())
	}
	in()
	tt.Resize(1280, 800)
	tt.Frame()
	tt.Advance(time.Second)
	if got := f.opens(); len(got) > 0 {
		t.Fatalf("turning wide in the sandbox told the core %v", got)
	}
	out()
	if got := f.opens(); !slices.Equal(got, []bool{true}) {
		t.Fatalf("back in the wide game the core was told %v, want one true", got)
	}
	for range 5 {
		in()
		out()
	}
	if got := f.opens(); !slices.Equal(got, []bool{false, true, false, true, false, true, false, true, false, true}) {
		t.Fatalf("five rounds told the core %v", got)
	}
	if err := tt.Focus("聊天输入"); err != nil {
		t.Fatal(err)
	}
	tt.Type("好险！")
	tt.Key(0, ui.KeyEnter)
	tt.Advance(time.Second)
	wantCall(t, f, "chat text 好险！")
}

// fitWindows are the windows the sandbox's copy is checked in: five phones, a
// wide upright window, a wide one and a full screen.
var fitWindows = [][2]float32{{320, 548}, {360, 640}, {390, 760}, {412, 800}, {430, 840}, {640, 900}, {1280, 800}, {1920, 1080}}

// In every language, skin and window, with one, two, three and four digits of
// trial moves, what the sandbox says fits where it is said: the line under
// the board in its strip, the three keys' labels in their keys, and all of it
// in the window. The line is read whole whatever it shows.
func TestTrialCopyFits(t *testing.T) {
	label := func(text string, size float32) float32 {
		return ui.ShapeText(text, s.Of(component.TextStyle(theme.Text14), s.FontSize(size), s.FontWeight(s.Semibold)), 0).Width
	}
	copies := map[string]struct {
		keys        [3]string
		full, short string // of the line, with %s for the count
		notice      string
	}{
		"zh-Hans": {[3]string{"撤回", "重置", "返回实战"}, "沙盘推演 · 黑方走 · 第 %s 步", "沙盘 · 黑方 · %s", "对手已落子，轮到你走"},
		"zh-Hant": {[3]string{"撤回", "重置", "返回實戰"}, "沙盤推演 · 黑方走 · 第 %s 步", "沙盤 · 黑方 · %s", "對手已落子，輪到你走"},
		"en":      {[3]string{"Undo", "Reset", "Return"}, "Sandbox trial · Black to move · move %s", "Sandbox · Black · %s", "Opponent moved. Your turn"},
	}
	for _, look := range trialSkins {
		for lang, c := range copies {
			for _, size := range fitWindows {
				at := fmt.Sprintf("%s %s %v", look, lang, size)
				g := onlineGame()
				g.Board.Turn = rules.Black
				f, _, tt := openOnline(t, g)
				tt.SetLocale(lang)
				publishSettings(f, tt, settings.Snapshot{Skin: look, Coordinates: true})
				tt.Resize(size[0], size[1])
				tt.Frame()
				tt.Advance(time.Second)
				before := mustFind(t, tt, map[string]string{"zh-Hans": "棋盘", "zh-Hant": "棋盤", "en": "Board"}[lang])
				if err := tt.Click(map[string]string{"zh-Hans": "沙盘", "zh-Hant": "沙盤", "en": "Sandbox"}[lang]); err != nil {
					t.Fatalf("%s: %v", at, err)
				}
				window := ui.Rect{W: size[0], H: size[1]}
				for _, n := range []int{1, 12, 123, 1234} {
					count := strings.Replace(fmt.Sprint(n), "1234", "1,234", 1) // as the catalogs write a number
					sb := trialOf(t, "h2e2")
					sb.Ply, sb.Total = n, n
					f.answer(tt, sb)
					tt.Advance(time.Second)
					for _, key := range c.keys {
						r := keyRect(t, tt, key)
						if w := label(key, 15); !within(r, window) || w > r.W-8 {
							t.Errorf("%s: the key %q is %.1f wide in %v", at, key, w, r)
						}
					}
					if size[0] > size[1] {
						continue
					}
					full := fmt.Sprintf(c.full, count)
					strip, ok := tt.AccessByRole(ui.RoleStatus, full)
					if !ok {
						t.Fatalf("%s: the line is not read whole as %q: %q", at, full, tt.Texts())
					}
					if r := strip.Bounds; !within(r, window) || r.W <= 2*theme.TrialStripPad {
						t.Errorf("%s: the strip at %v", at, r)
					}
					room := strip.Bounds.W - 2*theme.TrialStripPad
					text := clampSize(strip.Bounds.W / 15)
					// The whole line is always there, as what the strip is read
					// as; the short one only when it is what shows.
					if short := fmt.Sprintf(c.short, count); tt.HasText(short) {
						if w := label(short, theme.TrialStripLeast); n < 1000 && w > room+0.5 {
							t.Errorf("%s: the short line %q is %.1f wide at its least size, in %.1f", at, short, w, room)
						}
					} else if w := label(full, text); w > room+0.5 {
						t.Errorf("%s: the whole line shows, %.1f wide in %.1f", at, w, room)
					}
				}
				if in := mustFind(t, tt, map[string]string{"zh-Hans": "棋盘", "zh-Hant": "棋盤", "en": "Board"}[lang]); in != before {
					t.Errorf("%s: the board moved from %v to %v", at, before, in)
				}
				// A wide plate's turn is said whole beside its clocks: the plate
				// less its sides, the two gaps, the game's time and the move's.
				if lang == "en" {
					for _, line := range []string{"Live · To move", "Live · Thinking", "Live · Waiting"} {
						if w := label(line, 12); w > 260-2*theme.Space16-2*theme.Space8-theme.PlateCardStep-62 { // 260: the left column
							t.Errorf("%s: the plate's %q is %.1f wide", at, line, w)
						}
					}
				}
				// The opponent's move is said within its bar, or within the column.
				g.Moves, g.Board.Turn = append(g.Moves, rules.Move{}), rules.Red
				publishOnline(f, tt, g)
				if r := mustFind(t, tt, c.notice); !within(r, window) || size[0] < size[1] && label(c.notice, 13) > theme.TrialNoticeWidth-8 {
					t.Errorf("%s: the notice %q at %v", at, c.notice, r)
				}
			}
		}
	}
}

func clampSize(v float32) float32 {
	return max(theme.TrialStripLeast, min(theme.TrialStripText, v))
}
