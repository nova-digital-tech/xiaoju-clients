package view

import (
	"math"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/account"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
)

func ratedUser() account.Snapshot {
	me := *newMe
	level, best, score := 3, 5, 456
	me.Ratings.Xiangqi = protocol.Strength{Placed: true, Level: &level, BestLevel: &best, Score: &score, Free: protocol.FreeRecord{Games: 32, Wins: 18}}
	return account.Snapshot{State: account.SignedIn, Me: &me}
}

// The cards follow the page at the sizes of the design and under a phone's
// safe areas, which count once: the first card's top, the cards' height and
// the distance between them are the Design System's, and all of them are
// over the saying, on one screen.
func TestHubCardsFollowThePage(t *testing.T) {
	round := func(v float64) float32 { return float32(math.Round(v)) }
	for _, size := range [][4]float32{{320, 548}, {360, 640}, {390, 760}, {412, 800}, {430, 840}, {430, 836}, {390, 760, 47, 34}, {360, 640, 28, 16},
		{340, 600}, {350, 600}, {358, 700}, {359, 700}, {360, 700}, {361, 700}, {375, 700}} {
		w, u, top, bottom := size[0], size[1], size[2], size[3]
		q := math.Min(1, math.Max(0, float64(u-548)/292))
		gap := round(10 + 7*q)
		for _, page := range []struct {
			to    core.Page
			cards []string
			high  float32
			end   string
		}{
			{core.PageXiangqi, []string{"棋力测评", "自由场", "人机对战"}, round(101 + 43*q), "一着不慎，满盘皆输"},
			{core.PageJieqi, []string{"揭棋测评", "自由场"}, round(111 + 58*q), "胜不骄，败不馁"},
		} {
			f, _, tt := start(t)
			tt.SetInsets(top, 0, bottom, 0)
			tt.Resize(w, u+top+bottom)
			publish(f, tt, ratedUser())
			notify(f, tt, core.Navigate{To: page.to})
			tt.Advance(time.Second)
			at := top + 72 + gap
			for _, title := range page.cards {
				r, ok := modeCardOf(tt, title)
				if !ok {
					t.Fatalf("%v: no card %s", size, title)
				}
				if math.Abs(float64(r.Y-at)) > 0.01 || math.Abs(float64(r.H-page.high)) > 0.01 || r.X < 14 || math.Abs(float64(r.X+r.X+r.W-w)) > 0.01 {
					t.Errorf("%v: %s is at %v, want its top at %v and %v high", size, title, r, at, page.high)
				}
				at += page.high + gap
			}
			if r := mustFind(t, tt, page.end); at-gap > r.Y || r.Y+r.H > u+top {
				t.Errorf("%v: the cards end at %v and the saying is at %v, on a page %v high", size, at-gap, r, u)
			}
		}
	}
}

// modeCardOf finds the card whose title is title: the one key whose name starts with it.
func modeCardOf(tt *ui.Tester, title string) (ui.Rect, bool) {
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleButton && (strings.HasPrefix(a.Name, title+"，") || strings.HasPrefix(a.Name, title+", ")) {
			return a.Bounds, true
		}
	}
	return ui.Rect{}, false
}

// A card is one key for the mouse, the keyboard and a screen reader: its name
// holds the title, what the way to play is and the line about the account,
// and nothing inside it is a node of its own. Under the mouse the hand shows
// and the card answers, with less motion too; pressed it answers again.
func TestHubCardIsOneKey(t *testing.T) {
	f, a, tt := start(t)
	publish(f, tt, ratedUser())
	notify(f, tt, core.Navigate{To: core.PageXiangqi})
	tt.Advance(time.Second)
	want := []string{"棋力测评，正式匹配 · 计入测评分，童生·拔萃 · 456 分", "自由场，随机匹配 · 不计分，32 局 · 18 胜", "人机对战，选择难度 · 可让子，入门 · 初级 · 中级 · 高级"}
	var got []string
	for _, n := range tt.AccessAll() {
		for _, title := range []string{"棋力测评", "自由场", "人机对战", "正式匹配", "随机匹配", "选择难度", "童生", "32 局", "入门"} {
			if strings.HasPrefix(n.Name, title) {
				got = append(got, n.Name)
				if n.Role != ui.RoleButton {
					t.Errorf("%q has the role %v", n.Name, n.Role)
				}
			}
		}
	}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("the nodes of the cards: %q, want %q", got, want)
	}

	for _, still := range []bool{false, true} {
		tt.SetPreferences(ui.Preferences{ReduceMotion: still})
		tt.MoveTo(ui.Point{X: 180, Y: 60})
		tt.Advance(time.Second)
		rest := tt.Image()
		r, _ := modeCardOf(tt, "自由场")
		in := ui.Point{X: r.X + 20, Y: r.Y + r.H - 6} // a corner of the card, not on its text
		tt.MoveTo(in)
		tt.Advance(time.Second)
		over := tt.Image()
		if tt.Cursor() != s.CursorPointer || string(over.Pix) == string(rest.Pix) {
			t.Errorf("less motion %v: the card does not answer the mouse", still)
		}
		tt.Press(in, 0)
		tt.Advance(time.Second)
		if string(tt.Image().Pix) == string(over.Pix) {
			t.Errorf("less motion %v: the card does not answer a press", still)
		}
		tt.Release(in)
		tt.Advance(time.Second)
		wantPath(t, a, "/mode/xiangqi/free")
		back(t, a, tt, "/xiangqi")
	}
	tt.SetPreferences(ui.Preferences{})

	// The keyboard opens a card as the mouse does.
	if err := tt.Focus(want[0]); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Advance(time.Second)
	wantPath(t, a, "/mode/xiangqi/rated")
}

// The cards in the three languages, with and without an account: every line
// is the catalog's, and jieqi has no game against the computer in any.
func TestHubCardsLanguages(t *testing.T) {
	for lang, c := range map[string]struct{ label, rated, free, computer, record, logIn string }{
		"zh-Hans": {"选择对战模式", "棋力测评", "自由场", "人机对战", "32 局 · 18 胜", "登录后可匹配"},
		"zh-Hant": {"選擇對戰模式", "棋力測評", "自由場", "人機對戰", "32 局 · 18 勝", "登入後可匹配"},
		"en":      {"CHOOSE A MODE", "Rated", "Free play", "Play the computer", "32 games · 18 won", "Log in to match"},
	} {
		f, _, tt := start(t)
		tt.SetLocale(lang)
		publish(f, tt, ratedUser())
		notify(f, tt, core.Navigate{To: core.PageXiangqi})
		tt.Advance(time.Second)
		for _, text := range []string{c.label, c.rated, c.free, c.computer, c.record} {
			if !tt.HasExactText(text) {
				t.Errorf("%s: no %q; the window shows %q", lang, text, tt.Texts())
			}
		}
		notify(f, tt, core.Navigate{To: core.PageJieqi})
		tt.Advance(time.Second)
		if tt.HasExactText(c.computer) {
			t.Errorf("%s: jieqi offers the game against the computer", lang)
		}
		publish(f, tt, localUser)
		if !tt.HasExactText(c.logIn) || tt.HasExactText(c.record) {
			t.Errorf("%s: without an account the free card shows %q", lang, tt.Texts())
		}
	}
}

// The four-row board on the page that creates a Wi-Fi room, which has the
// password's line besides the others: in a panel on the smallest page of the
// design, on the page at 360 by 640, at its designed width from there.
func TestWifiCreateBoardRoom(t *testing.T) {
	for size, want := range map[[2]float32]float32{{320, 548}: 0, {360, 640}: 312, {390, 760}: 312.8, {430, 836}: 312.8} {
		_, _, tt := openFriendLocal(t)
		tt.Resize(size[0], size[1])
		click(t, tt, "创建房间")
		tt.Advance(time.Second)
		r, ok := tt.Find("让子棋盘")
		if ok != (want > 0) || ok && (math.Abs(float64(r.W-want)) > 0.01 || math.Abs(float64(r.H-want*4.3/9.2)) > 0.01) {
			t.Errorf("%v: the board %v, %v; want it %v wide", size, r, ok, want)
		}
		if want > 0 {
			// Over the key at the foot, clear of it.
			for _, a := range tt.AccessAll() {
				if a.Role == ui.RoleButton && a.Name == "创建房间" && r.Y+r.H+20 > a.Bounds.Y+0.01 {
					t.Errorf("%v: the board ends at %v, the key is at %v", size, r.Y+r.H, a.Bounds)
				}
			}
			continue
		}
		click(t, tt, "让子设置，未让子")
		wantText(t, tt, "房主让子")
		tapHalf(t, tt, "h2")
		clickKey(t, tt, "完成")
		wantText(t, tt, "已让 1 子")
		// A higher window has the board on the page, with what was chosen; jieqi has none.
		tt.Resize(360, 640)
		tt.Advance(time.Second)
		if !tt.Checked("右炮，已让") {
			t.Error("the piece chosen in the panel is not marked on the page")
		}
		click(t, tt, "揭棋")
		if hasLabel(tt, "让子棋盘") {
			t.Error("a jieqi room shows the handicap board")
		}
	}
}
