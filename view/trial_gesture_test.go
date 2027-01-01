package view

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core/lan"
	"github.com/nova-digital-tech/xiaoju-clients/core/local"
	"github.com/nova-digital-tech/xiaoju-clients/core/online"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/core/record"
)

// sameGames opens one game of each kind that has a sandbox, each with exactly
// the board sb has: the same pieces, side to move and way round, so that
// nothing of what the board shows tells the game from its sandbox.
func sameGames(t *testing.T, sb local.SandboxSnapshot) []trialGame {
	var out []trialGame
	for _, mode := range []string{"free", "friend", "wifi"} {
		g := onlineGame()
		g.Board = sb.Board
		switch mode {
		case "friend":
			g.Mode = "friend"
		case "wifi":
			g.Mode, g.RoomCode = "friend", lan.RoomCode
		}
		f, a, tt := openOnline(t, g)
		out = append(out, trialGame{mode, f, a, tt, "online sandbox", "online tap e0"})
	}
	g := userGame()
	g.Board = sb.Board
	f, a, tt := openGame(t, g)
	f.calls = nil
	return append(out, trialGame{"computer", f, a, tt, "local sandbox", "tap e0"})
}

// hand is a press on the board that is not let go yet: of the mouse, or of a
// finger.
type hand struct {
	g      trialGame
	finger bool
	at     ui.Point
}

// cannon and its aim: a piece of the side to move and where it may go.
func cannon(t *testing.T, tt *ui.Tester) (from, to ui.Point) {
	return square(t, tt, sq(1, 2)), square(t, tt, sq(1, 5))
}

// hold presses the cannon and, with drag, carries it to where it may go.
func (g trialGame) hold(t *testing.T, finger, drag bool) *hand {
	from, to := cannon(t, g.tt)
	h := &hand{g: g, finger: finger, at: from}
	if finger {
		g.tt.FingerDown(from)
	} else {
		g.tt.Press(from, 0)
	}
	if drag {
		mid := ui.Point{X: (from.X + to.X) / 2, Y: (from.Y + to.Y) / 2}
		for _, p := range []ui.Point{mid, to} {
			if finger {
				g.tt.FingerMove(p)
			} else {
				g.tt.MoveTo(p)
			}
		}
		h.at = to
	}
	g.tt.Frame()
	return h
}

// drop lets the press go and returns what the page called for it.
func (h *hand) drop() []string {
	h.g.f.calls = nil
	if h.finger {
		h.g.tt.FingerUp(h.at)
	} else {
		h.g.tt.Release(h.at)
	}
	h.g.tt.Advance(time.Second)
	return h.g.f.calls
}

// open opens the sandbox sb by its key, pressed with the mouse or, while the
// mouse is held, by the keyboard.
func (g trialGame) open(t *testing.T, sb local.SandboxSnapshot, keyboard bool) {
	t.Helper()
	if keyboard {
		if err := g.tt.Focus("沙盘"); err != nil {
			t.Fatal(err)
		}
		g.tt.Key(0, ui.KeyEnter)
		g.tt.Frame()
	} else {
		click(t, g.tt, "沙盘")
	}
	g.f.answer(g.tt, sb)
	g.tt.Advance(time.Second)
	if !hasLabel(g.tt, "返回实战") {
		t.Fatalf("%s: the sandbox did not open: %q", g.mode, g.tt.Texts())
	}
}

// fresh wants a new tap on the cannon to go to what the board now is.
func (g trialGame) fresh(t *testing.T, when, want string) {
	t.Helper()
	from, _ := cannon(t, g.tt)
	g.f.calls = nil
	g.tt.ClickAt(from)
	g.tt.Advance(time.Second)
	if !slices.Equal(g.f.calls, []string{want}) {
		t.Fatalf("%s: %s: a new tap called %q, want %q", g.mode, when, g.f.calls, want)
	}
}

// gameTap is what a tap on the cannon is called in the game of g.
func (g trialGame) gameTap() string {
	if g.mode == "computer" {
		return "tap b2"
	}
	return "online tap b2"
}

// A press or a drag begun in the sandbox and let go after the game has its
// board back does nothing in the game, whichever key closed the sandbox and
// whenever the core confirms; a tap made after it is the game's as ever.
func TestTrialGestureAcrossExit(t *testing.T) {
	sb := trialOf(t)
	for _, key := range cancelKeys {
		for _, drag := range []bool{false, true} {
			for _, finger := range []bool{false, true} {
				for _, late := range []bool{false, true} {
					for _, g := range sameGames(t, sb) {
						at := fmt.Sprintf("%s key %v drag %v finger %v late %v", g.mode, key, drag, finger, late)
						g.open(t, sb, false) // request 1
						h := g.hold(t, finger, drag)
						g.tt.Key(0, key) // closing 2
						g.tt.Frame()
						if late {
							g.tt.Advance(time.Second)
							g.f.reply(g.tt, sb, 1) // an old snapshot of the sandbox first
						}
						g.f.reply(g.tt, local.SandboxSnapshot{}, 2)
						g.tt.Advance(100 * time.Millisecond)
						if !hasLabel(g.tt, "沙盘") || hasLabel(g.tt, "返回实战") {
							t.Fatalf("%s: the game is not back", at)
						}
						if got := h.drop(); len(got) > 0 {
							t.Errorf("%s: the sandbox's press called %q in the game", at, got)
						}
						g.fresh(t, at, g.gameTap())
					}
				}
			}
		}
	}
}

// A press or a drag begun in the game and let go in the sandbox does nothing
// in either; nor does one begun in a sandbox and let go in the next one, on
// the same position.
func TestTrialGestureAcrossOpening(t *testing.T) {
	sb := trialOf(t)
	for _, drag := range []bool{false, true} {
		for _, g := range sameGames(t, sb) {
			at := fmt.Sprintf("%s drag %v", g.mode, drag)
			h := g.hold(t, false, drag)
			g.open(t, sb, true)
			if got := h.drop(); len(got) > 0 {
				t.Errorf("%s: the game's press called %q once the sandbox was open", at, got)
			}
			g.fresh(t, at, "sandbox tap b2")

			// Sandbox A, back to the game, sandbox B, and only then let go.
			g.f.answer(g.tt, sb) // nothing picked
			h = g.hold(t, false, drag)
			g.tt.Key(0, ui.KeyEscape)
			g.tt.Frame()
			g.f.answer(g.tt, local.SandboxSnapshot{})
			g.open(t, sb, true)
			if got := h.drop(); len(got) > 0 {
				t.Errorf("%s: sandbox A's press called %q in sandbox B", at, got)
			}
			g.fresh(t, at+", in B", "sandbox tap b2")
		}
	}
}

// What changes whose board it is, or which way round, ends a press without a
// tap: 重置, the board turned, the game's end. A press the system cancelled
// stays ended when the button is let go.
func TestTrialGestureEnds(t *testing.T) {
	sb := trialOf(t)
	for _, drag := range []bool{false, true} {
		at := fmt.Sprintf("drag %v", drag)
		// 重置 and 撤回, by the keyboard while the mouse is held.
		moved := trialOf(t, "h2e2", "h9g7")
		for _, key := range []string{"重置", "撤回"} {
			g := sameGames(t, moved)[0]
			g.open(t, moved, false)
			h := g.hold(t, false, drag)
			if err := g.tt.Focus(key); err != nil {
				t.Fatal(err)
			}
			g.tt.Key(0, ui.KeyEnter)
			g.f.answer(g.tt, moved) // the same position again, as it happens
			if got := taps(h.drop()); len(got) > 0 {
				t.Errorf("%s: after %s the press called %q", at, key, got)
			}
			g.fresh(t, at+" after "+key, "sandbox tap b2")
		}
		// The board is turned under the press.
		game := onlineGame()
		f, a, tt := openOnline(t, game)
		g := trialGame{"free", f, a, tt, "online sandbox", "online tap e0"}
		h := g.hold(t, false, drag)
		game.Board.Flipped = !game.Board.Flipped
		publishOnline(f, tt, game)
		if got := h.drop(); len(got) > 0 {
			t.Errorf("%s: after the board turned the press called %q", at, got)
		}
		// The game ends under the press: in the game, and in its sandbox.
		for _, trying := range []bool{false, true} {
			game := onlineGame()
			game.Board = sb.Board
			f, a, tt := openOnline(t, game)
			g := trialGame{"free", f, a, tt, "online sandbox", "online tap e0"}
			if trying {
				g.open(t, sb, false)
			}
			h := g.hold(t, false, drag)
			game.Over, game.Final = true, true
			game.Result = online.Result{Winner: rules.Black, Reason: "resign"}
			publishOnline(f, tt, game)
			f.answer(tt, local.SandboxSnapshot{})
			if got := taps(h.drop()); len(got) > 0 {
				t.Errorf("%s: trying %v: after the end the press called %q", at, trying, got)
			}
		}
		// Cancelled by the system, then let go.
		for _, finger := range []bool{false, true} {
			g := sameGames(t, sb)[0]
			h := g.hold(t, finger, drag)
			if finger {
				g.tt.FingerCancel()
			} else {
				g.tt.CancelPress()
			}
			g.tt.Frame()
			if got := h.drop(); len(got) > 0 {
				t.Errorf("%s: finger %v: a cancelled press called %q", at, finger, got)
			}
			g.fresh(t, at+" after a cancel", g.gameTap())
		}
		// The page is left under the press.
		g = sameGames(t, sb)[0]
		h = g.hold(t, false, drag)
		g.a.Router.Back()
		g.a.Router.Push("/settings")
		g.tt.Frame()
		if got := taps(h.drop()); len(got) > 0 {
			t.Errorf("%s: after the page was left the press called %q", at, got)
		}
	}
}

// What has nothing to do with whose board it is leaves a drag alone: the
// clock's ticks, a chat message, the opponent's move under the sandbox. Taps
// and drags do what they did, by the mouse and by a finger, in the game and in
// the sandbox, and the first tap after a press that was ended is not lost.
func TestTrialGestureKept(t *testing.T) {
	sb := trialOf(t)
	for _, finger := range []bool{false, true} {
		game := onlineGame()
		game.Mode = "friend"
		game.Board = sb.Board
		f, a, tt := openOnline(t, game)
		g := trialGame{"friend", f, a, tt, "online sandbox", "online tap e0"}
		at := fmt.Sprintf("finger %v", finger)

		// In the game: the clock runs and a message arrives under the drag.
		h := g.hold(t, finger, true)
		tt.Advance(3 * time.Second)
		game.Clock.Ms[rules.Red] -= 3000
		publishOnline(f, tt, game)
		publishChat(f, tt, chatOf(game))
		if got := taps(h.drop()); !slices.Equal(got, []string{"online tap b2", "online tap b5"}) {
			t.Errorf("%s: a drag in the game called %q", at, got)
		}
		g.fresh(t, at, "online tap b2")

		// In the sandbox: the opponent moves in the game under the drag.
		g.open(t, sb, false)
		h = g.hold(t, finger, true)
		game.Moves, game.Clock.Ms[rules.Black] = append(game.Moves, rules.Move{}), 590000
		publishOnline(f, tt, game)
		tt.Advance(2 * time.Second)
		if got := taps(h.drop()); !slices.Equal(got, []string{"sandbox tap b2", "sandbox tap b5"}) {
			t.Errorf("%s: a drag in the sandbox, the opponent moving, called %q", at, got)
		}
		g.fresh(t, at+" in the sandbox", "sandbox tap b2")
		// A press alone, held through the same, is the tap it was.
		h = g.hold(t, finger, false)
		tt.Advance(2 * time.Second)
		if got := taps(h.drop()); !slices.Equal(got, []string{"sandbox tap b2"}) {
			t.Errorf("%s: a press in the sandbox called %q", at, got)
		}
	}
}

// A replay's trial is on the replay's own board too: a press held in one trial
// and let go in the next, opened on the same position, does nothing there.
func TestReplayTrialGesture(t *testing.T) {
	f, _, tt := openRecords(t)
	publishRecords(f, tt, record.Snapshot{Pages: 1, Total: 1, Games: []record.Game{
		recordGame(3, protocol.SourceFriend, "red", "red", protocol.BySide[string]{Red: "小橘", Black: "山月"}, "h2e2", "h9g7"),
	}})
	click(t, tt, "好友对战 · 山月")
	sb := trialOf(t)
	f.l.Snapshot(local.ReplaySnapshot{Active: true, Board: sb.Board, Total: 2, Moves: local.MoveNames{{"炮二平五", "马8进7"}, {"炮二平五", "馬8進7"}}})
	tt.Frame()
	tt.Advance(time.Second)
	for _, drag := range []bool{false, true} {
		click(t, tt, "从这里下")
		f.answer(tt, sb)
		tt.Advance(time.Second)
		from, to := cannon(t, tt)
		end := from
		tt.Press(from, 0)
		if drag {
			tt.MoveTo(to)
			end = to
		}
		tt.Key(0, ui.KeyBack) // out of the trial
		tt.Frame()
		f.answer(tt, local.SandboxSnapshot{})
		if err := tt.Focus("从这里下"); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		f.answer(tt, sb)
		tt.Advance(time.Second)
		f.calls = nil
		tt.Release(end)
		tt.Advance(time.Second)
		if got := taps(f.calls); len(got) > 0 {
			t.Errorf("drag %v: the first trial's press called %q in the second", drag, got)
		}
		f.calls = nil
		tt.ClickAt(from)
		tt.Advance(time.Second)
		if got := taps(f.calls); !slices.Equal(got, []string{"sandbox tap b2"}) {
			t.Errorf("drag %v: a new tap in the second trial called %q", drag, got)
		}
		tt.Key(0, ui.KeyBack)
		tt.Frame()
		f.answer(tt, local.SandboxSnapshot{})
		tt.Advance(time.Second)
	}
}

// On the pages whose board is a study's or its sandbox's (the replay, a saved
// game, the simulation), whatever puts the sandbox on another position ends
// the press that is held: 重置, 撤回, a step, a jump. Let go afterwards, the
// press does nothing, though its piece is where it was; the next tap is whole.
func TestSurfaceTrialGesture(t *testing.T) {
	sb := trialOf(t, "h2e2", "h9g7") // Red to move, the cannon on b2 as at the start
	sb.Ply = 1                       // a step each way, from the middle
	pages := map[string]func() (*fakeCore, *ui.Tester){
		"replay": func() (*fakeCore, *ui.Tester) {
			f, _, tt := openRecords(t)
			publishRecords(f, tt, record.Snapshot{Pages: 1, Total: 1, Games: []record.Game{
				recordGame(3, protocol.SourceFriend, "red", "red", protocol.BySide[string]{Red: "小橘", Black: "山月"}, "h2e2", "h9g7"),
			}})
			click(t, tt, "好友对战 · 山月")
			f.l.Snapshot(local.ReplaySnapshot{Active: true, Board: sb.Board, Total: 2, Moves: local.MoveNames{{"炮二平五", "马8进7"}, {"炮二平五", "馬8進7"}}})
			tt.Frame()
			tt.Advance(time.Second)
			click(t, tt, "从这里下")
			return f, tt
		},
		"simulation": func() (*fakeCore, *ui.Tester) {
			f, _, tt := openStudy(t)
			click(t, tt, "沙盘")
			return f, tt
		},
	}
	keys := map[string]string{"重置": "sandbox reset", "撤回": "sandbox undo", "上一步": "sandbox step -1", "下一步": "sandbox step 1", "起始": "sandbox jump 0", "末步": "sandbox jump 2"}
	for name, open := range pages {
		for _, size := range [][2]float32{{360, 740}, {1280, 800}} {
			for key, call := range keys {
				for _, drag := range []bool{false, true} {
					for _, finger := range []bool{false, true} {
						at := fmt.Sprintf("%s %v, %s, drag %v, finger %v", name, size, key, drag, finger)
						f, tt := open()
						tt.Resize(size[0], size[1])
						tt.Frame()
						f.answer(tt, sb)
						tt.Advance(time.Second)
						h := (trialGame{mode: name, f: f, tt: tt}).hold(t, finger, drag)
						if err := tt.Focus(key); err != nil {
							t.Fatalf("%s: %v; the window shows %q", at, err, tt.Texts())
						}
						f.calls = nil
						tt.Key(0, ui.KeyEnter)
						tt.Frame()
						if !slices.Equal(f.calls, []string{call}) {
							t.Fatalf("%s: the key called %q, want %q", at, f.calls, call)
						}
						f.answer(tt, sb) // the cannon is where it was
						tt.Advance(time.Second)
						if got := taps(h.drop()); len(got) > 0 {
							t.Errorf("%s: the press from before called %q", at, got)
						}
						h.g.fresh(t, at, "sandbox tap b2")
						f.answer(tt, sb)
						h = h.g.hold(t, finger, true)
						if got := taps(h.drop()); !slices.Equal(got, []string{"sandbox tap b2", "sandbox tap b5"}) {
							t.Errorf("%s: the next drag called %q", at, got)
						}
					}
				}
			}
		}
	}
}
