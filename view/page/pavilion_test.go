package page

import (
	"math"
	"testing"
	"time"

	"github.com/nova-digital-tech/xiaoju-clients/core/match"
)

// The room's layout is the draft's continuous one, written out here by hand
// for the draft's windows (w, u the page between the bars).
func TestRoomLayoutOfTheDraft(t *testing.T) {
	for _, c := range []struct {
		w, u           float32
		wifi           bool
		k, pavY, infoY float32
	}{
		// space = u-154-113-(ruleY+12); k = min(w/360, space/232, 1.19); info between the scene and the saying
		{320, 548, false, 151.0 / 232, 205.5, (205.5 + 105*151.0/232 + 387) / 2},
		{320, 548, true, 205.0 / 232, 178.5, (178.5 + 105*205.0/232 + 387) / 2},
		{360, 640, false, 1, 251.5, (251.5 + 105 + 478) / 2},
		{360, 640, true, 1, 224.5, (224.5 + 105 + 478) / 2},
		{390, 760, false, 390.0 / 360, 311.5, (311.5 + 105*390.0/360 + 598) / 2},
		{412, 800, true, 412.0 / 360, 304.5, (304.5 + 105*412.0/360 + 638) / 2},
		{430, 840, false, 1.19, 351.5, (351.5 + 105*1.19 + 678) / 2},
		{430, 836, true, 1.19, 322.5, (322.5 + 105*1.19 + 674) / 2},
	} {
		l := roomLayoutOf(c.w, c.u, c.wifi)
		for what, v := range map[string][2]float32{"k": {l.k, c.k}, "pavilion": {l.pavilionY, c.pavY}, "info": {l.infoY, c.infoY}, "verse": {l.verseY, c.u - 154}} {
			if math.Abs(float64(v[0]-v[1])) > 0.01 {
				t.Errorf("%v×%v wifi %v: %s %v, want %v", c.w, c.u, c.wifi, what, v[0], v[1])
			}
		}
	}
	// A page under 600 high has the saying's top a pixel lower; nothing else jumps there.
	low, high := roomLayoutOf(340, 599, false), roomLayoutOf(340, 600, false)
	if !low.small || high.small || math.Abs(float64(high.infoY-low.infoY)) > 1.5 || math.Abs(float64(high.k-low.k)) > 0.01 {
		t.Errorf("599 %+v, 600 %+v", low, high)
	}
}

// In every window the room's parts keep their order and their room: the rules,
// the pavilion, the two lines about who is in, the saying, the keys. Growing
// the window moves each of them evenly.
func TestRoomLayoutHolds(t *testing.T) {
	for _, wifi := range []bool{false, true} {
		var last roomLayout
		for w := float32(320); w <= 600; w += 7 {
			for u := float32(548); u <= 900; u += 1 {
				l := roomLayoutOf(w, u, wifi)
				top, sceneBottom := l.pavilionY-116*l.k, l.pavilionY+105*l.k // the scene is 232 high about its middle
				switch {
				case l.k <= 0.5 || l.k > 1.19:
					t.Fatalf("%v×%v wifi %v: the pavilion is drawn %v times", w, u, wifi, l.k)
				case top < l.ruleY+12-0.01:
					t.Fatalf("%v×%v wifi %v: the pavilion from %v is over the rules at %v", w, u, wifi, top, l.ruleY)
				case l.infoY-23 < sceneBottom-0.01 && l.infoY-23 < l.pavilionY+60*l.k:
					t.Fatalf("%v×%v wifi %v: the avatars at %v are in the pavilion, which ends at %v", w, u, wifi, l.infoY, sceneBottom)
				case l.infoY+23 > l.verseY-7+0.01:
					t.Fatalf("%v×%v wifi %v: the avatars at %v are over the saying at %v", w, u, wifi, l.infoY, l.verseY)
				case l.verseY+22 > u-118:
					t.Fatalf("%v×%v wifi %v: the saying at %v is over the keys", w, u, wifi, l.verseY)
				}
				if u > 548 && (math.Abs(float64(l.infoY-last.infoY)) > 1.6 || math.Abs(float64(l.pavilionY-last.pavilionY)) > 0.6) {
					t.Fatalf("%v×%v wifi %v: a jump from %+v to %+v", w, u, wifi, last, l)
				}
				last = l
			}
		}
	}
}

// Matching's layout in every window: the caption, the pavilion, the lines of
// the state, the saying and the key, in that order and in the page.
func TestMatchLayoutHolds(t *testing.T) {
	for w := float32(320); w <= 600; w += 7 {
		var last matchLayout
		for u := float32(548); u <= 900; u += 1 {
			l := matchLayoutOf(w, u)
			switch {
			case l.k <= 0.5 || l.k > 1.19:
				t.Fatalf("%v×%v: the pavilion is drawn %v times", w, u, l.k)
			case l.cy-133.5*l.k < 62-0.01: // the scene is 267 high about its middle
				t.Fatalf("%v×%v: the pavilion from %v is over the caption", w, u, l.cy-133.5*l.k)
			case l.sy+90 > l.by:
				t.Fatalf("%v×%v: the lines from %v reach the key at %v", w, u, l.sy, l.by)
			case l.by+44 > u:
				t.Fatalf("%v×%v: the key ends at %v", w, u, l.by+44)
			}
			if u > 548 && (math.Abs(float64(l.cy-last.cy)) > 0.6 || math.Abs(float64(l.sy-last.sy)) > 1.6) {
				t.Fatalf("%v×%v: a jump from %+v to %+v", w, u, last, l)
			}
			last = l
		}
	}
	if l := matchLayoutOf(360, 640); l.k != 1 || l.cy != 250 || l.sy != 406 || l.by != 574 {
		t.Errorf("360×640: %+v", l) // the draft's: the pavilion at 250, the lines from 406, the key at 574
	}
}

// The stage of a wait comes from the time waited alone; found and cancelling
// come before it.
func TestWaitPhase(t *testing.T) {
	now := time.Unix(1000, 0)
	queued := func(waited time.Duration) waitView {
		return waitView{Snapshot: match.Snapshot{State: match.Queued, Since: now.Add(-waited)}}
	}
	for _, c := range []struct {
		v    waitView
		want waitPhase
	}{
		{queued(0), waitSearching},
		{queued(19999 * time.Millisecond), waitSearching},
		{queued(20 * time.Second), waitWide},
		{queued(59999 * time.Millisecond), waitWide},
		{queued(time.Minute), waitLong},
		{queued(time.Hour), waitLong},
		{queued(-5 * time.Second), waitSearching}, // the server's clock ahead of this one
		{waitView{Snapshot: match.Snapshot{State: match.Cancelling, Since: now.Add(-time.Hour)}}, waitCancelling},
		{waitView{Snapshot: match.Snapshot{State: match.Queued, Since: now.Add(-time.Hour)}, found: &MatchFound{}}, waitFound},
	} {
		if got := waitPhaseOf(c.v, now); got != c.want {
			t.Errorf("%+v: stage %v, want %v", c.v.Snapshot, got, c.want)
		}
	}
}

// The hills: none where the text leaves under 60 for them, no birds under 90,
// never over the text, and the weak ones for a page of forms.
func TestHillsUnder(t *testing.T) {
	for _, c := range []struct {
		w, u, after float32
		h           float32
		birds       bool
	}{
		{390, 760, 300, 181, true}, // 46.5 % of the width
		{480, 900, 300, 200, true}, // 200 at most
		{320, 548, 300, 148, true},
		{390, 760, 670, 80, false},
		{390, 760, 691, 0, false},
		{390, 760, 800, 0, false},
	} {
		l := hillsUnder(c.w, c.u, c.after, false)
		if l.h != c.h || l.birds != c.birds {
			t.Errorf("%v×%v after %v: %+v, want %v high, birds %v", c.w, c.u, c.after, l, c.h, c.birds)
		}
		if weak := hillsUnder(c.w, c.u, c.after, true); l.h > 0 && (weak.ink != 0.65 || weak.h != l.h) {
			t.Errorf("%v×%v after %v: the weak ones %+v", c.w, c.u, c.after, weak)
		}
	}
	if l := matchHills(360, 640, false); math.Abs(float64(l.h-158.08)) > 0.01 || l.w != 360 || l.shift != 0 {
		t.Errorf("matching's hills %+v", l)
	}
	if l := matchHills(430, 600, true); math.Abs(float64(l.h-148.2)) > 0.01 || l.shift != 103 {
		t.Errorf("a room's hills %+v", l)
	}
}
