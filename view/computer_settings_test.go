package view

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/clock"
	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/mode"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/core/settings"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// friendTimes are the times of friend rooms the settings offer.
var friendTimes = mode.Snapshot{Loaded: true, Friend: protocol.FriendOptions{
	BaseMs: []int64{300000, 600000}, MoveLimitMs: []int64{0, 30000},
}}

// tapHalf taps the piece that starts on sq (named on Red's half) on the half
// board of the settings.
func (g *computerGame) tapHalf(name string) { g.t.Helper(); tapHalf(g.t, g.Tester, name) }

func tapHalf(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	sq, err := rules.ParseSquare(name)
	if err != nil {
		t.Fatal(err)
	}
	box, ok := tt.Find("让子棋盘")
	if !ok {
		t.Fatalf("no half board; the window shows %q", tt.Texts())
	}
	const side = theme.BoardSides * theme.HandicapHalfPitch / theme.BoardPitch
	tt.ClickAt(ui.Point{
		X: box.X + side + float32(sq.File())*theme.HandicapHalfPitch,
		Y: box.Y + side + float32(4-sq.Rank())*theme.HandicapHalfPitch,
	})
	tt.Frame()
}

// Black, a time limit and two pieces given: the computer plays Red without
// them, both clocks run, and running out of time loses.
func TestComputerSettingsHandicapAndTime(t *testing.T) {
	g := startComputerGameWith(t, func(g *computerGame) {
		g.a.Mode.Set(friendTimes)
		g.Frame()
		click(t, g.Tester, "黑方")
		click(t, g.Tester, "5 分钟")
		click(t, g.Tester, "30 秒")
		wantText(t, g.Tester, "· 未让子")
		g.tapHalf("b0")
		g.tapHalf("h2")
		g.tapHalf("a3")
		g.tapHalf("a3") // a second tap takes the mark off
		g.tapHalf("e0") // the king cannot be given
		wantText(t, g.Tester, "· 已让 2 子")
	})
	s := g.snap()
	if !s.Engine[rules.Red] || s.Engine[rules.Black] {
		t.Fatalf("engine seats %v, want Red", s.Engine)
	}
	if !s.Timed {
		t.Fatal("the game has no time limit")
	}
	for name, want := range map[string]bool{"b0": false, "h2": false, "a3": true, "e0": true, "b9": true, "h7": true} {
		sq, _ := rules.ParseSquare(name)
		if m := s.Board.LastMove; sq == m.From || sq == m.To {
			continue // the computer's first move
		}
		if got := !s.Board.Squares[sq].Empty(); got != want {
			t.Errorf("%s: a piece %v, want %v", name, got, want)
		}
	}
	// The computer has moved, so the user's clock runs; both show.
	if v := s.Clock; v.Ms[rules.Red] > 300000 || v.Ms[rules.Black] != 300000 {
		t.Errorf("clocks %v", v.Ms)
	}
	// The UI counts down by itself: the user's main time and move time, the
	// computer's main time with its whole move time.
	g.Advance(10 * time.Second)
	g.wantClock(false, "4:5", "步时 0:30")
	g.wantClock(true, "4:50", "步时 0:20")
	// Both values show in full beside the notes, in either skin and in each
	// language.
	for _, id := range []string{settings.SkinPavilion, settings.SkinQingxi} {
		for lang, step := range map[string]string{"zh-Hans": "步时 0:", "zh-Hant": "步時 0:", "en": "move 0:"} {
			main := "4:"
			if id == settings.SkinQingxi { // a card has the time alone, after its character, with two digits of minutes
				main, step = "04:", "00:"
			}
			g.a.Skin.Set(skin.Of(id))
			g.SetLocale(lang)
			g.Frame()
			g.wantClock(true, main, step)
		}
	}
	g.a.Skin.Set(skin.Of(settings.SkinPavilion))
	g.SetLocale("zh-Hans")
	g.Frame()

	// A move starts the user's move time again after the computer's reply.
	g.core.LocalTap(parseSquare(t, "h9"))
	g.core.LocalTap(parseSquare(t, "g7"))
	g.sync()
	for deadline := time.Now().Add(time.Minute); g.snap().Thinking || g.snap().Board.Turn != rules.Black; g.sync() {
		if time.Now().After(deadline) {
			t.Fatal("the computer does not move")
		}
		time.Sleep(time.Millisecond)
	}
	g.Advance(3 * time.Second)
	g.wantClock(true, "", "步时 0:2")

	// Nobody moves: the move limit runs out first.
	g.clk.Advance(31 * time.Second)
	g.sync()
	if st := g.snap().Board.Status; !st.Over || st.Reason != rules.ReasonTimeout || st.Winner != rules.Red {
		t.Fatalf("status %+v, want a loss on time", st)
	}
	wantText(t, g.Tester, "红方胜 · 超时")
	for _, u := range g.Untracked() {
		t.Errorf("read without tracking: %v", u)
	}
}

// A random side gives either side, the time without a limit when the modes
// have not come.
func TestComputerSettingsRandomSide(t *testing.T) {
	seen := map[bool]bool{}
	for range 20 {
		g := startComputerGameWith(t, func(g *computerGame) { click(t, g.Tester, "随机") })
		s := g.snap()
		if s.Engine[rules.Red] == s.Engine[rules.Black] || s.Timed {
			t.Fatalf("seats %v, timed %v", s.Engine, s.Timed)
		}
		seen[s.Engine[rules.Red]] = true
		if len(seen) == 2 {
			return
		}
	}
	t.Error("random gave the same side twenty times")
}

func parseSquare(t *testing.T, s string) rules.Square {
	t.Helper()
	sq, err := rules.ParseSquare(s)
	if err != nil {
		t.Fatal(err)
	}
	return sq
}

// wantClock checks a clock on the user's plate (right) or the computer's: a
// main time starting with main and a move time starting with step, both laid
// out in full inside the plate's half of the row.
func (g *computerGame) wantClock(right bool, main, step string) {
	g.t.Helper()
	left, end := float32(0), float32(180)
	if right {
		left, end = 180, 360-theme.Space8
	}
	for _, want := range []string{main, step} {
		if !slices.ContainsFunc(g.Texts(), func(s string) bool {
			r, ok := g.Find(s)
			return strings.HasPrefix(s, want) && ok && r.W > 0 && r.X >= left && r.X+r.W <= end
		}) {
			g.t.Errorf("no %q on the plate; the window shows %q", want, g.Texts())
		}
	}
}

// When the modes did not load at sign-in, opening the settings reads them
// again; untimed play needs none, and the times appear once they come.
func TestComputerSettingsReloadsTimes(t *testing.T) {
	f, a, tt := start(t)
	f.l.Snapshot(signedIn(&protocol.Me{ID: "u1", Name: "n"}))
	notify(f, tt, core.Navigate{To: core.PageHome})
	click(t, tt, "象棋")
	click(t, tt, "人机对战")
	if !slices.Contains(f.calls, "modes") {
		t.Fatalf("the modes are not read again; calls %q", f.calls)
	}
	if tt.HasText("局时") {
		t.Fatal("time choices without the modes")
	}
	f.l.Snapshot(friendTimes)
	tt.Frame()
	click(t, tt, "5 分钟")
	click(t, tt, "30 秒")
	click(t, tt, "开始对局")
	tt.Frame()
	if len(f.started) != 1 || f.started[0].Time != (clock.Control{Main: 300000, MoveLimit: 30000}) {
		t.Fatalf("started %+v", f.started)
	}
	// Loaded, they are not read again.
	f.calls = nil
	notify(f, tt, core.Navigate{To: core.PageHome})
	wantPath(t, a, "/home")
	click(t, tt, "象棋")
	click(t, tt, "人机对战")
	wantText(t, tt, "局时")
	if slices.Contains(f.calls, "modes") {
		t.Errorf("the modes are read again; calls %q", f.calls)
	}
}
