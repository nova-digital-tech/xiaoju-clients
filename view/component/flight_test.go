package component

import (
	"encoding/json"
	"math"
	"os"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core/board"
)

// flightStep is where a piece on its way is at one time of its move.
type flightStep struct {
	Ms         int
	X, Y, Lift float32
	Flying     bool
	Landed     int
}

// How a move goes is settled (approved 2026-12): its way, its easing and the
// time of each part, for the user's moves and the others', are those of
// testdata/flight.json, written by the code before the pieces changed their
// size (piece and selection 组合一). XIAOJU_WRITE_FLIGHT=1 writes it again,
// which is for a change of the move itself and nothing else.
func TestFlightIsUnchanged(t *testing.T) {
	from, to := rules.Square(7+2*9), rules.Square(4+2*9)
	got := map[string][]flightStep{}
	for name, canMove := range map[string]bool{"user": true, "other": false} {
		landed := 0
		v := &boardView{names: names{}, onLand: func(bool, rules.Reason) { landed++ }}
		old := board.Snapshot{Selected: board.NoSquare, CanMove: canMove}
		old.Squares[from] = board.Cell{Piece: rules.Piece{Color: rules.Red, Kind: rules.Cannon}}
		n := old
		n.Squares[to], n.Squares[from] = old.Squares[from], board.Cell{}
		n.LastMove, n.HasLast = rules.Move{From: from, To: to}, true
		v.show(old)
		v.show(n)
		if v.flight == nil {
			t.Fatalf("%s: a move does not fly", name)
		}
		flying := true
		tt := ui.NewTester(func() {
			ui.Box().Style(s.Size(s.Fill, s.Fill)).Draw(func(p *ui.Painter, _ ui.Rect) {
				if flying {
					flying = v.advance(p)
				}
			})
		}, 100, 100)
		tt.Frame()
		for ms := 0; ms <= 800; ms += 20 {
			f := v.flight
			got[name] = append(got[name], flightStep{ms, f.x, f.y, f.lift, flying, landed})
			tt.Advance(20 * time.Millisecond)
		}
		tt.Close()
	}
	const file = "testdata/flight.json"
	if os.Getenv("XIAOJU_WRITE_FLIGHT") != "" {
		data, _ := json.MarshalIndent(got, "", " ")
		if err := os.WriteFile(file, append(data, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]flightStep{}
	if err := json.Unmarshal(data, &want); err != nil {
		t.Fatal(err)
	}
	for name, steps := range want {
		if len(got[name]) != len(steps) {
			t.Fatalf("%s: %d steps, want %d", name, len(got[name]), len(steps))
		}
		for i, w := range steps {
			// The file was written on arm64, which fuses a multiplication
			// and an addition into one rounding: elsewhere the last digit of
			// a place may differ.
			g := got[name][i]
			near := func(a, b float32) bool { return math.Abs(float64(a-b)) < 1e-5 }
			if !near(g.X, w.X) || !near(g.Y, w.Y) || !near(g.Lift, w.Lift) || g.Ms != w.Ms || g.Flying != w.Flying || g.Landed != w.Landed {
				t.Errorf("%s at %d ms: %+v, want %+v", name, w.Ms, g, w)
			}
		}
	}
	if userPace != (pace{0, 280 * time.Millisecond, 120 * time.Millisecond, 130 * time.Millisecond}) || otherPace != (pace{130 * time.Millisecond, 340 * time.Millisecond, 130 * time.Millisecond, 160 * time.Millisecond}) {
		t.Errorf("the paces are %v and %v", userPace, otherPace)
	}
}
