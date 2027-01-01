package view

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core/lan"
	"github.com/nova-digital-tech/xiaoju-clients/core/local"
	"github.com/nova-digital-tech/xiaoju-clients/core/online"
	"github.com/nova-digital-tech/xiaoju-clients/core/settings"
)

// trialGame is a game page on the fake core, and what its calls are named.
type trialGame struct {
	mode     string
	f        *fakeCore
	a        *App
	tt       *ui.Tester
	ask, tap string
}

// trialGames opens one game of each kind that has a sandbox: matched, with a
// friend, over Wi-Fi and against the computer.
func trialGames(t *testing.T) []trialGame {
	var out []trialGame
	for _, mode := range []string{"free", "friend", "wifi"} {
		g := onlineGame()
		switch mode {
		case "friend":
			g.Mode = "friend"
		case "wifi":
			g.Mode, g.RoomCode = "friend", lan.RoomCode
		}
		f, a, tt := openOnline(t, g)
		out = append(out, trialGame{mode, f, a, tt, "online sandbox", "online tap e0"})
	}
	f, a, tt := openGame(t, userGame())
	f.calls = nil
	return append(out, trialGame{"computer", f, a, tt, "local sandbox", "tap e0"})
}

// quiet plays on the board and fails if the page called the core for it.
func (g trialGame) quiet(t *testing.T, when string) {
	t.Helper()
	g.f.calls = nil
	play(t, g.tt)
	if len(g.f.calls) > 0 {
		t.Fatalf("%s: %s: the board called %q", g.mode, when, g.f.calls)
	}
}

// free taps a square and wants the game to have it.
func (g trialGame) free(t *testing.T, when string) {
	t.Helper()
	g.f.calls = nil
	g.tt.ClickAt(square(t, g.tt, sq(4, 0)))
	g.tt.Advance(time.Second)
	if !slices.Equal(g.f.calls, []string{g.tap}) {
		t.Fatalf("%s: %s: a tap called %q, want %q", g.mode, when, g.f.calls, g.tap)
	}
}

// cancel presses key and wants it to have closed the sandbox, once, and
// nothing else: no question about leaving the game.
func (g trialGame) cancel(t *testing.T, key ui.Key, when string) {
	t.Helper()
	g.f.calls = nil
	g.tt.Key(0, key)
	g.tt.Advance(time.Second)
	if !slices.Equal(g.f.calls, []string{"close sandbox"}) || g.tt.HasText("确定退出") {
		t.Fatalf("%s: %s: the key called %q; the window shows %q", g.mode, when, g.f.calls, g.tt.Texts())
	}
}

var cancelKeys = []ui.Key{ui.KeyEscape, ui.KeyBack}

// A sandbox cancelled while it opens keeps the board from the game until the
// core has done that closing: before any answer, after the late sandbox, and
// through a second key, which is not one for the game either.
func TestTrialCancelBeforeOpeningReply(t *testing.T) {
	for _, key := range cancelKeys {
		// A: cancelled, the closing done before anything else arrives.
		for _, g := range trialGames(t) {
			click(t, g.tt, "沙盘") // 1
			g.cancel(t, key, "opening")
			g.quiet(t, "cancelled, no answer yet")
			g.f.calls = nil
			g.tt.Key(0, key) // again: still the sandbox's key
			g.tt.Advance(time.Second)
			if len(g.f.calls) > 0 || g.tt.HasText("确定退出") {
				t.Fatalf("%s: a second key while closing called %q; the window shows %q", g.mode, g.f.calls, g.tt.Texts())
			}
			g.f.reply(g.tt, local.SandboxSnapshot{}, 2)
			g.free(t, "the closing done")
		}
		// B: the sandbox comes late, then its closing.
		for _, g := range trialGames(t) {
			click(t, g.tt, "沙盘")
			g.cancel(t, key, "opening")
			g.quiet(t, "cancelled, no answer yet")
			g.f.reply(g.tt, trialOf(t, "h2e2"), 1)
			g.tt.Advance(time.Second)
			if hasLabel(g.tt, "返回实战") {
				t.Fatalf("%s: the cancelled sandbox opened", g.mode)
			}
			g.quiet(t, "the cancelled sandbox arrived")
			g.f.reply(g.tt, local.SandboxSnapshot{}, 2)
			g.free(t, "the closing done")
		}
		// C: asked again before anything of the first arrives.
		for _, g := range trialGames(t) {
			click(t, g.tt, "沙盘") // A is 1
			g.cancel(t, key, "opening")
			click(t, g.tt, "沙盘") // B is 3
			g.f.reply(g.tt, trialOf(t, "h2e2"), 1)
			g.tt.Advance(time.Second)
			if hasLabel(g.tt, "返回实战") || g.tt.HasText("炮二平五") {
				t.Fatalf("%s: A's sandbox opened as B's: %q", g.mode, g.tt.Texts())
			}
			g.quiet(t, "A's sandbox arrived")
			g.f.reply(g.tt, local.SandboxSnapshot{}, 2)
			g.quiet(t, "A's closing done, B not answered")
			g.f.reply(g.tt, trialOf(t), 3)
			g.tt.Advance(time.Second)
			if !hasLabel(g.tt, "返回实战") || !hasLabel(g.tt, "沙盘推演 · 红方走 · 第 0 步") {
				t.Fatalf("%s: B's sandbox did not open clean: %q", g.mode, g.tt.Texts())
			}
			g.f.calls = nil
			play(t, g.tt)
			if got := taps(g.f.calls); len(got) == 0 || len(got) != len(g.f.calls) || got[0] != "sandbox tap e0" {
				t.Fatalf("%s: in B the board called %q", g.mode, g.f.calls)
			}
		}
		// D: the core opened nothing.
		for _, g := range trialGames(t) {
			click(t, g.tt, "沙盘") // 1
			g.cancel(t, key, "opening")
			g.f.reply(g.tt, local.SandboxSnapshot{}, 1) // refused: not yet the closing
			g.quiet(t, "refused after the cancel")
			g.f.reply(g.tt, local.SandboxSnapshot{}, 2)
			g.free(t, "refusal and closing both here")
			g.f.calls = nil
			click(t, g.tt, "沙盘") // 3
			g.f.reply(g.tt, local.SandboxSnapshot{}, 3)
			g.tt.Advance(time.Second)
			g.free(t, "refused")
			click(t, g.tt, "沙盘") // 4, after a refusal
			g.f.reply(g.tt, trialOf(t), 4)
			g.tt.Advance(time.Second)
			if !hasLabel(g.tt, "返回实战") {
				t.Fatalf("%s: no sandbox after a refusal", g.mode)
			}
			g.cancel(t, key, "open") // 5
			g.quiet(t, "closing an open sandbox")
			g.f.reply(g.tt, local.SandboxSnapshot{}, 5)
			g.free(t, "closed")
		}
	}
}

// The game's end, another size or skin, many rounds and leaving the page, each
// while the sandbox opens or closes: one closing for each sandbox asked for,
// no lock left, and nothing after the page is gone.
func TestTrialCancelLifecycle(t *testing.T) {
	closes := func(calls []string) (n int) {
		for _, c := range calls {
			if c == "close sandbox" {
				n++
			}
		}
		return n
	}
	// The game ends while the sandbox closes, and while it opens.
	for _, closing := range []bool{true, false} {
		g := onlineGame()
		f, _, tt := openOnline(t, g)
		click(t, tt, "沙盘")
		if closing {
			tt.Key(0, ui.KeyEscape)
			tt.Advance(time.Second)
		}
		g.Over, g.Final = true, true
		g.Result = online.Result{Winner: rules.Black, Reason: "checkmate"}
		publishOnline(f, tt, g)
		if n := closes(f.calls); n != 1 {
			t.Fatalf("closing %v: the end closed the sandbox %d times: %q", closing, n, f.calls)
		}
		f.reply(tt, trialOf(t), 1)
		f.reply(tt, local.SandboxSnapshot{}, 2)
		tt.Advance(3 * time.Second)
		wantText(t, tt, "黑方胜 · 绝杀")
		if hasLabel(tt, "返回实战") {
			t.Fatalf("closing %v: the sandbox over the result", closing)
		}
	}
	// Another size and skin while it closes; then many rounds.
	for _, g := range trialGames(t) {
		click(t, g.tt, "沙盘") // 1
		g.cancel(t, ui.KeyEscape, "opening")
		g.tt.Resize(1280, 800)
		g.tt.Frame()
		publishSettings(g.f, g.tt, settings.Snapshot{Skin: settings.SkinChunxiao, Coordinates: true})
		g.tt.Advance(time.Second)
		g.quiet(t, "resized and reskinned while closing")
		g.f.reply(g.tt, local.SandboxSnapshot{}, 2)
		g.free(t, "closed after the resize")
		g.tt.Resize(360, 740)
		g.tt.Frame()
		g.tt.Advance(time.Second)
		timers := g.tt.Timers()
		for range 20 {
			click(t, g.tt, "沙盘")
			g.cancel(t, ui.KeyBack, "a round")
			g.quiet(t, "a round, closing")
			g.f.answer(g.tt, local.SandboxSnapshot{})
		}
		g.free(t, "after twenty rounds")
		if now := g.tt.Timers(); now > timers {
			t.Errorf("%s: twenty rounds left %d timers, %d before", g.mode, now, timers)
		}
	}
	// The page is left while the sandbox opens. The router keeps a page it
	// can go forward to; once it drops the page, the sandbox is closed, once,
	// and what arrives after that moves nothing. A sandbox the core still has
	// for a page that is gone does not hold the next game's board.
	for _, g := range trialGames(t) {
		click(t, g.tt, "沙盘")
		g.f.calls = nil
		g.a.Router.Back()
		g.a.Router.Push("/settings") // no way forward to the game's page now
		g.tt.Frame()
		g.tt.Advance(time.Second)
		if n := closes(g.f.calls); n != 1 {
			t.Fatalf("%s: leaving closed the sandbox %d times: %q", g.mode, n, g.f.calls)
		}
		path := ui.Untrack(g.a.Router.Path)
		g.f.calls = nil
		g.f.reply(g.tt, trialOf(t), 1)
		g.f.reply(g.tt, local.SandboxSnapshot{}, 2)
		g.tt.Advance(time.Second)
		if len(g.f.calls) > 0 || ui.Untrack(g.a.Router.Path) != path || hasLabel(g.tt, "返回实战") {
			t.Fatalf("%s: after the page was left: calls %q, path %q", g.mode, g.f.calls, ui.Untrack(g.a.Router.Path))
		}
	}
	f, _, tt := openOnline(t, onlineGame())
	f.l.Snapshot(trialOf(t, "h2e2")) // not this page's
	tt.Frame()
	trialGame{"free", f, nil, tt, "online sandbox", "online tap e0"}.free(t, "another page's sandbox in the core")
}
