package page

import (
	"math"
	"testing"
)

// The table of the visual spec (P04 首页专用尺寸), at its heights and between.
func TestHomeLayout(t *testing.T) {
	near := func(what string, got, want float32) {
		t.Helper()
		if math.Abs(float64(got-want)) > 0.01 {
			t.Errorf("%s: %v, want %v", what, got, want)
		}
	}
	for _, c := range []struct{ h, top, account, eyebrow, gap, card, under, study, row, bottom, over float32 }{
		{500, 6, 42, 6, 4, 86, 8, 76, 46, 10, 15}, // lower than the least: that, and it scrolls
		{548, 6, 42, 6, 4, 86, 8, 76, 46, 10, 15},
		{627, 6, 48, 6, 4, 104, 10, 88, 48, 16, 24},
		{703, 8, 48, 10, 6, 116, 12, 100, 52, 18, 36},
		{779, 10, 48, 14, 8, 128, 14, 112, 56, 20, 48},
		{937, 16, 48, 22, 12, 152, 20, 136, 64, 24, 72},
		{1037, 16, 48, 22, 12, 152, 20, 136, 64, 24, 172}, // the rest goes over the proverb
	} {
		l := homeLayoutOf(390, c.h)
		near("top", l.top, c.top)
		near("account", l.account, c.account)
		near("eyebrow", l.eyebrow, c.eyebrow)
		near("gap", l.gap, c.gap)
		near("card", l.card, c.card)
		near("under", l.under, c.under)
		near("study", l.study, c.study)
		near("row", l.row, c.row)
		near("bottom", l.bottom, c.bottom)
		near("over the proverb", l.h-l.end-homeProverb-l.bottom, c.over)
		// The hills stand at the foot of the page, clear of the rows.
		if l.hills.h > 172 || l.hills.h > l.h-l.end-14+0.01 || l.hills.w != 390 { // as wide as the page
			t.Errorf("height %v: hills %v", c.h, l.hills)
		}
	}
	for _, c := range []struct{ w, side, name, title, heading, weight, avatar float32 }{
		{320, 14, 14, 16, 17, 500, 40},
		{340, 16, 15, 17, 18.5, 550, 40 + 6*20.0/70},
		{360, 18, 16, 18, 20, 600, 40 + 6*40.0/70},
		{390, 19.5, 16, 18, 20, 600, 46},
		{430, 21.5, 16, 18, 20, 600, 46},
		{599, 83.5, 16, 18, 20, 600, 46}, // the column is 432 wide at most
	} {
		l := homeLayoutOf(c.w, 760)
		near("side", l.side, c.side)
		near("name", l.name, c.name)
		near("title", l.title, c.title)
		near("heading", l.heading, c.heading)
		near("weight", float32(l.weight), c.weight)
		near("avatar", l.avatar, c.avatar)
		near("hills", l.hills.w, min(c.w, 480))
	}
}
