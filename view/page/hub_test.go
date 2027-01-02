package page

import (
	"testing"

	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// The cards of the pages of xiangqi and jieqi at the sizes of the design:
// the values the Design System's hubLayout gives.
func TestHubLayout(t *testing.T) {
	for _, c := range []struct {
		w, u                          float32
		gap, first, card, pair, title float32
	}{
		{320, 548, 10, 82, 101, 111, 19},
		{360, 640, 12, 84, 115, 129, 19},
		{390, 760, 15, 87, 132, 153, 20},
		{412, 800, 16, 88, 138, 161, 20},
		{430, 836, 17, 89, 143, 168, 20},
		{430, 840, 17, 89, 144, 169, 20},
		{1280, 800, 16, 88, 138, 161, 20},
		{320, 400, 10, 82, 101, 111, 19},  // lower than the design's lowest: as there
		{430, 1200, 17, 89, 144, 169, 20}, // and higher than its highest
	} {
		three, two := hubLayoutOf(c.w, c.u, false), hubLayoutOf(c.w, c.u, true)
		if three.gap != c.gap || three.first != c.first || three.card != c.card || two.card != c.pair || three.title != c.title || two.gap != c.gap || two.first != c.first {
			t.Errorf("%v by %v: %+v and %+v, want %+v", c.w, c.u, three, two, c)
		}
		// All of it is on one screen.
		if end := three.first + 3*three.card + 2*three.gap; end > max(c.u, theme.HubLow) {
			t.Errorf("%v by %v: three cards end at %v", c.w, c.u, end)
		}
	}
	// The two lines under a card's title are 12 in a page narrower than 360,
	// 13 from there: by the page's width, whatever the card's.
	for w, want := range map[float32]float32{320: 12, 340: 12, 350: 12, 358: 12, 359: 12, 359.9: 12, 360: 13, 361: 13, 375: 13, 430: 13, 1280: 13} {
		if got := hubLayoutOf(w, 700, false).small; got != want {
			t.Errorf("width %v: the small lines are %v, want %v", w, got, want)
		}
	}
}

// The page that creates a room: the four-row board is on the page where it
// can be 276 wide, and a line opens it in a panel where it cannot.
func TestCreateLayoutBoard(t *testing.T) {
	// rows: two and the two of the times online (4), and the password's over Wi-Fi (5).
	for _, c := range []struct {
		w, u    float32
		rows    int
		board   float32
		compact bool
	}{
		{320, 548, 4, 288, false}, // online, on the smallest page
		{320, 548, 5, 0, true},    // over Wi-Fi there: the panel
		{360, 640, 5, 312, false}, // over Wi-Fi, on the page, a little under its designed width
		{360, 640, 4, 312.8, false},
		{390, 760, 5, 312.8, false},
		{412, 800, 5, 312.8, false},
		{430, 840, 5, 312.8, false},
		{430, 836, 5, 312.8, false},
	} {
		l := createLayoutOf(c.w, c.u, c.rows)
		if l.compact != c.compact || !c.compact && (l.board < c.board-0.01 || l.board > c.board+0.01) {
			t.Errorf("%v by %v, %d rows: board %v, compact %v; want %v, %v", c.w, c.u, c.rows, l.board, l.compact, c.board, c.compact)
		}
	}
	for _, w := range []float32{320, 340, 350, 358, 359, 360, 361, 375, 390, 412, 430} {
		for rows := 2; rows <= 5; rows++ {
			turns, was := 0, true
			for u := float32(200); u <= 900; u++ {
				l := createLayoutOf(w, u, rows)
				if l.board < 0 || l.board > component.HandicapWidth+0.01 || l.board > w-2*l.side-4+0.01 {
					t.Fatalf("%v by %v, %d rows: the board is %v wide", w, u, rows, l.board)
				}
				if l.compact != (l.board < theme.RoomBoardLeast) {
					t.Fatalf("%v by %v, %d rows: board %v, compact %v", w, u, rows, l.board, l.compact)
				}
				if l.compact != was {
					turns, was = turns+1, l.compact
				}
			}
			// From some height on the board is on the page, and stays there.
			if turns != 1 || was {
				t.Errorf("width %v, %d rows: the board comes and goes %d times", w, rows, turns)
			}
		}
	}
}
