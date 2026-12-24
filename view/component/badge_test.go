package component

import (
	"fmt"
	"image"
	"math"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// badgeSizes are the sizes the pages use (visual spec 3.7): the plate and
// the friend room, the profile, the matching card, the rating page.
var badgeSizes = []float32{18, 24, 52, 64, 124}

// badgeLevels are the 18 ranks of a game and the unrated state (nil).
func badgeLevels() []*int {
	out := []*int{nil}
	for l := 1; l <= 18; l++ {
		out = append(out, &l)
	}
	return out
}

func levelName(l *int) string {
	if l == nil {
		return "unrated"
	}
	return fmt.Sprint(*l)
}

// painted is the box around the pixels inside r that differ from the page.
func painted(img *image.RGBA, r ui.Rect) (box image.Rectangle, n int) {
	page := theme.Page
	box = image.Rectangle{Min: image.Pt(math.MaxInt, math.MaxInt)}
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			c := img.RGBAAt(x, y)
			if max(c.R, page.R)-min(c.R, page.R)+max(c.G, page.G)-min(c.G, page.G)+max(c.B, page.B)-min(c.B, page.B) < 12 {
				continue
			}
			n++
			box = box.Union(image.Rect(x, y, x+1, y+1))
		}
	}
	return box, n
}

// Each rank of both games and the unrated state draw a badge at each size,
// in the same proportions; ranks of different tiers differ.
func TestRankBadge(t *testing.T) {
	for _, game := range []string{"xiangqi", "jieqi"} {
		levels := badgeLevels()
		for _, size := range badgeSizes {
			// One row per size: the unrated badge, then ranks 1 to 18.
			tt := ui.NewTester(func() {
				ui.Row().Style(s.Size(s.Fill, s.Fill), s.Gap(4), s.Background(theme.Page)).Children(func() {
					for _, l := range levels {
						RankBadge(game, func() *int { return l }, size).Label(levelName(l))
					}
				})
			}, 19*(124+4), 200)
			t.Cleanup(tt.Close)
			img := tt.Image()
			crops := map[string]*image.RGBA{}
			for _, l := range levels {
				name := levelName(l)
				r := find(t, tt, name)
				if r.W != size || math.Abs(float64(r.H-size*rankBadgeAspect)) > 0.5 {
					t.Errorf("%s %s at %v: %v × %v", game, name, size, r.W, r.H)
				}
				box, n := painted(img, r)
				if n < int(r.W*r.H)/5 {
					t.Errorf("%s %s at %v: %d pixels painted", game, name, size, n)
					continue
				}
				// The shape fills its box in the same proportion at each size.
				if aspect := float64(box.Dy()) / float64(box.Dx()); aspect < 0.9 || aspect > 2.1 {
					t.Errorf("%s %s at %v: painted %v", game, name, size, box)
				}
				crops[name] = img.SubImage(image.Rect(int(r.X), int(r.Y), int(r.X+r.W), int(r.Y+r.H))).(*image.RGBA)
			}
			// Tiers are 1–3, 4–6, … 13–15, then one rank each: the first
			// rank of each tier against the next tier's, and unrated against
			// the lowest rank.
			for _, pair := range [][2]string{{"unrated", "1"}, {"1", "4"}, {"4", "7"}, {"7", "10"}, {"10", "13"}, {"13", "16"}, {"16", "17"}, {"17", "18"}} {
				if same(crops[pair[0]], crops[pair[1]]) {
					t.Errorf("%s at %v: ranks %s and %s look the same", game, size, pair[0], pair[1])
				}
			}
			// The sub-ranks show from 24 up, where the nails are wide enough.
			if size >= 24 && (same(crops["1"], crops["2"]) || same(crops["2"], crops["3"])) {
				t.Errorf("%s at %v: the sub-ranks of tier 1 look the same", game, size)
			}
		}
	}
}

// The same rank keeps its proportions: the box of what it paints, over the
// badge's width, stays within a pixel or two across the sizes.
func TestRankBadgeProportions(t *testing.T) {
	for _, game := range []string{"xiangqi", "jieqi"} {
		for _, l := range []*int{nil, ptr(1), ptr(10), ptr(18)} {
			var ref [2]float64
			for i, size := range []float32{30, 52, 64, 124} {
				tt := start(t, func() { RankBadge(game, func() *int { return l }, size).Label("badge") })
				box, _ := painted(tt.Image(), find(t, tt, "badge"))
				got := [2]float64{float64(box.Dx()) / float64(size), float64(box.Dy()) / float64(size)}
				if i == 0 {
					ref = got
				} else if math.Abs(got[0]-ref[0]) > 0.06 || math.Abs(got[1]-ref[1]) > 0.06 {
					t.Errorf("%s %s at %v: painted %.2f × %.2f of the width, at 52 %.2f × %.2f", game, levelName(l), size, got[0], got[1], ref[0], ref[1])
				}
			}
		}
	}
}

func ptr(v int) *int { return &v }

func same(a, b *image.RGBA) bool {
	if a == nil || b == nil {
		return false
	}
	diff := 0
	for y := range a.Rect.Dy() {
		for x := range a.Rect.Dx() {
			ca, cb := a.RGBAAt(a.Rect.Min.X+x, a.Rect.Min.Y+y), b.RGBAAt(b.Rect.Min.X+x, b.Rect.Min.Y+y)
			if max(ca.R, cb.R)-min(ca.R, cb.R) > 24 || max(ca.G, cb.G)-min(ca.G, cb.G) > 24 || max(ca.B, cb.B)-min(ca.B, cb.B) > 24 {
				diff++
			}
		}
	}
	return diff < 4
}

func rect(r ui.Rect) image.Rectangle {
	return image.Rect(int(r.X), int(r.Y), int(r.X+r.W), int(r.Y+r.H))
}

// The empty badge has its dashed ring from 30 up, whichever size is drawn
// first.
func TestRankBadgeUnratedOrder(t *testing.T) {
	for _, game := range []string{"xiangqi", "jieqi"} {
		wen := game == "xiangqi"
		for size, ring := range map[float32]bool{24: false, 29: false, 30: true, 52: true} {
			if got := strings.Contains(badgeLook(wen, nil, size).doc(), "stroke-dasharray"); got != ring {
				t.Errorf("%s at %v: dashed ring %v", game, size, got)
			}
		}
		// Drawn after the other size, or first, each looks the same.
		for _, size := range []float32{24, 30} {
			other := 54 - size
			var crops [2]*image.RGBA
			for i, before := range []bool{true, false} {
				badges.Clear()
				if before {
					rankBadgeSVG(wen, nil, other)
				}
				tt := start(t, func() { RankBadge(game, func() *int { return nil }, size).Label("badge") })
				img := tt.Image()
				crops[i] = img.SubImage(rect(find(t, tt, "badge"))).(*image.RGBA)
			}
			if !same(crops[0], crops[1]) {
				t.Errorf("%s at %v: drawn after %v it looks different", game, size, other)
			}
		}
	}
}

// From 30 up a badge has all its detail (visual spec 3.7): tier 3's
// key-pattern border is drawn at 30 and not below.
func TestRankBadgeMediumDetail(t *testing.T) {
	for game, pattern := range map[string]string{"xiangqi": "M97.2 52.6v-5.4h5.6v3.7h-3v-1.8", "jieqi": "v-5h5.4v3.5h-2.9v-1.7"} {
		for size, want := range map[float32]bool{24: false, 29: false, 30: true, 40: true, 124: true} {
			if got := strings.Contains(badgeLook(game == "xiangqi", ptr(7), size).doc(), pattern); got != want {
				t.Errorf("%s tier 3 at %v: key pattern %v", game, size, got)
			}
		}
	}
}

// The tassel of tier 8 has its three strands, in a dark line.
func TestRankBadgeTassel(t *testing.T) {
	for game, bot := range map[string]int{"xiangqi": 163, "jieqi": 177} {
		doc := badgeLook(game == "xiangqi", ptr(18), 124).doc()
		y := bot + 12
		want := fmt.Sprintf(`<path d="M98 %dl-1.1 18M100 %dv19M102 %dl1.1 18" stroke="%s"`, y, y, y, hex(theme.RankShade))
		if !strings.Contains(doc, want) {
			t.Errorf("%s: no strands %s", game, want)
		}
	}
}
