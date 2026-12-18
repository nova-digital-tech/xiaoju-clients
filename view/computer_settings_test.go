package view

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core/mode"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// friendTimes are the times of friend rooms the settings offer.
var friendTimes = mode.Snapshot{Loaded: true, Friend: protocol.FriendOptions{
	BaseMs: []int64{300000, 600000}, MoveLimitMs: []int64{0, 30000},
}}

// tapHalf taps the piece that starts on sq (named on Red's half) on the half
// board of the settings.
func (g *computerGame) tapHalf(name string) {
	g.t.Helper()
	sq, err := rules.ParseSquare(name)
	if err != nil {
		g.t.Fatal(err)
	}
	box, ok := g.Find("让子棋盘")
	if !ok {
		g.t.Fatalf("no half board; the window shows %q", g.Texts())
	}
	const side = theme.BoardSides * theme.HandicapHalfPitch / theme.BoardPitch
	g.ClickAt(ui.Point{
		X: box.X + side + float32(sq.File())*theme.HandicapHalfPitch,
		Y: box.Y + side + float32(4-sq.Rank())*theme.HandicapHalfPitch,
	})
	g.Frame()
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
	g.Advance(2 * time.Second) // the UI counts down by itself
	for _, prefix := range []string{"红方 · 入门 · 4:", "黑方 · 4:5"} {
		if !slices.ContainsFunc(g.Texts(), func(s string) bool { return strings.HasPrefix(s, prefix) }) {
			t.Errorf("no clock %q; the window shows %q", prefix, g.Texts())
		}
	}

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
