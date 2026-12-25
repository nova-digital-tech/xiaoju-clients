package view

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/account"
	"github.com/nova-digital-tech/xiaoju-clients/core/local"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/core/record"
)

func startHome(t *testing.T, me *protocol.Me) (*fakeCore, *App, *ui.Tester) {
	t.Helper()
	f, a, tt := start(t)
	publish(f, tt, account.Snapshot{State: account.SignedIn, Me: me})
	notify(f, tt, core.Navigate{To: core.PageHome})
	wantPath(t, a, "/home")
	return f, a, tt
}

// The whole page is in the window from 320×548 up, in every language, and
// follows a window that changes.
func TestHomeFitsTheWindow(t *testing.T) {
	_, _, tt := startHome(t, newMe)
	for _, lang := range []struct{ tag, first, last string }{{"zh-Hans", "对 弈", "棋谚"}, {"zh-Hant", "對 弈", "棋諺"}, {"en", "PLAY", "Chess proverb"}} {
		tt.SetLocale(lang.tag)
		for _, z := range [][2]float32{{430, 836}, {320, 548}, {360, 640}, {390, 760}, {412, 800}, {430, 840}, {430, 600}, {599, 900}} {
			tt.Resize(z[0], z[1])
			tt.Advance(time.Second)
			before, ok := tt.Find(lang.first)
			if !ok {
				t.Fatalf("%s: the window shows %q", lang.tag, tt.Texts())
			}
			last, ok := tt.Find(lang.last)
			if !ok || last.Y+last.H > z[1] || last.Y+last.H < z[1]-30 {
				t.Errorf("%s %v: the last line is at %v", lang.tag, z, last)
			}
			tt.Scroll(ui.Point{X: z[0] / 2, Y: z[1] / 2}, 0, 200)
			tt.Advance(time.Second)
			if after, _ := tt.Find(lang.first); after != before {
				t.Errorf("%s %v: the page scrolls by %v", lang.tag, z, before.Y-after.Y)
			}
		}
	}
	// Lower than the least: the end is reached by scrolling.
	tt.SetLocale("zh-Hans")
	tt.Resize(320, 440)
	tt.Advance(time.Second)
	tt.Scroll(ui.Point{X: 160, Y: 200}, 0, 400)
	tt.Advance(time.Second)
	if last, ok := tt.Find("棋谚"); !ok || last.Y+last.H > 440 {
		t.Errorf("the end stays out of a low window, at %v", last)
	}
}

// The card of the simulation says how far the draft is.
func TestHomeStudyCard(t *testing.T) {
	f, a, tt := startHome(t, newMe)
	for _, c := range []struct {
		draft        local.DraftSnapshot
		note, action string
	}{
		{local.DraftSnapshot{}, "自由摆棋 · 残局推演", "开始摆棋"},
		{local.DraftSnapshot{Kept: true, Turn: rules.Black}, "上次摆棋 · 黑方先行", "继续摆棋"},
		{local.DraftSnapshot{Kept: true, Playing: true, Total: 12, Turn: rules.Red}, "已推演 12 步 · 红方行棋", "继续研究"},
	} {
		f.l.Snapshot(c.draft)
		tt.Frame()
		tt.Advance(time.Second)
		wantText(t, tt, c.note)
		wantText(t, tt, c.action)
		f.calls = nil
		click(t, tt, "模拟棋局 · "+c.action) // the card is one entry
		wantPath(t, a, "/game/editor")
		wantCalls(t, f, "study")
		a.Router.Back()
		tt.Advance(time.Second)
		wantPath(t, a, "/home")
	}
}

// The records and the saved games are rows of their own, with nothing between.
func TestHomeRows(t *testing.T) {
	f, a, tt := startHome(t, newMe)
	if f.counted == 0 {
		t.Error("the saved games are not counted")
	}
	list := record.Snapshot{Listed: true, Saved: make([]protocol.RecordSummary, 8)}
	for _, c := range []struct {
		what  string
		snap  record.Snapshot
		known bool
	}{{"before the answer", record.Snapshot{}, false}, {"all", list, true}, {"more to come", record.Snapshot{Listed: true, More: true, Saved: list.Saved}, false}} {
		f.l.Snapshot(c.snap)
		tt.Frame()
		if got := slices.Contains(tt.Texts(), "共 8 份棋谱"); got != c.known {
			t.Errorf("%s: number shown %v", c.what, got)
		}
	}
	for title, path := range map[string]string{"对局记录": "/records", "我的棋谱": "/saved-games", "好友对战": "/friend"} {
		click(t, tt, title)
		wantPath(t, a, path)
		a.Router.Back()
		tt.Advance(time.Second)
		wantPath(t, a, "/home")
	}

	f, _, tt = startHome(t, nil)
	wantText(t, tt, "登录后查看")
	if f.counted != 0 {
		t.Error("saved games are counted without an account")
	}
}
