package view

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/account"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
)

// ratedMe is an account rated in xiangqi and on its way to a rank in jieqi.
func ratedMe(name, avatar string) *protocol.Me {
	return &protocol.Me{ID: "u1", Number: "K7M3PQ9", Name: name, Avatar: ptr(avatar), Bindings: []string{protocol.MethodPhone}, Ratings: protocol.Ratings{
		Xiangqi: protocol.Strength{Placed: true, PlacementGames: 5, PlacementTotal: 5, Score: ptr(456), Level: ptr(8), BestLevel: ptr(8), Games: 128, Wins: 62, Draws: 8, Losses: 58},
		Jieqi:   protocol.Strength{PlacementGames: 2, PlacementTotal: 5, Games: 2, Wins: 1, Losses: 1},
	}}
}

func signedIn(me *protocol.Me) account.Snapshot {
	return account.Snapshot{State: account.SignedIn, Me: me}
}

// openPage shows a page over the home page, with me signed in.
func openPage(t *testing.T, to core.Page, s account.Snapshot) (*fakeCore, *App, *ui.Tester) {
	t.Helper()
	f, a, tt := start(t)
	publish(f, tt, s)
	notify(f, tt, core.Navigate{To: to})
	return f, a, tt
}

func checkReads(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if u, d := tt.Untracked(), tt.DisposedMemos(); len(u)+len(d) > 0 {
		t.Errorf("untracked reads %v, disposed memos %v", u, d)
	}
}

func TestProfile(t *testing.T) {
	f, a, tt := openPage(t, core.PageProfile, signedIn(ratedMe("小橘", "f")))
	for _, text := range []string{"小橘", "编号 XJ K7M 3PQ9", "举人·中", "456 分", "128 局　62 胜　8 和　58 负", "未定级", "定级中 2/5", "2 局　1 胜　0 和　1 负"} {
		wantText(t, tt, text)
	}
	for lang, rank := range map[string]string{"en": "Provincial Graduate II", "zh-Hant": "舉人·中", "zh-Hans": "举人·中"} {
		tt.SetLocale(lang)
		wantText(t, tt, rank)
	}
	tt.SetLocale("zh-Hans")
	// The badge at the row's end shows the rank's name above it while pressed
	// once, and hides it at the next press.
	shown := func(s string) (n int) {
		for _, x := range tt.Texts() {
			if x == s {
				n++
			}
		}
		return n
	}
	for _, rank := range []string{"举人·中", "未定级"} {
		click(t, tt, rank)
		if n := shown(rank); n != 2 {
			t.Errorf("%s pressed: shown %d times, want the badge and its name", rank, n)
		}
		click(t, tt, rank)
		if n := shown(rank); n != 1 {
			t.Errorf("%s pressed again: shown %d times", rank, n)
		}
	}
	wantNoText(t, tt, "暂未开放")
	click(t, tt, "456 分")
	wantText(t, tt, "暂未开放")
	wantPath(t, a, "/profile")

	// Nothing rated yet.
	publish(f, tt, signedIn(&protocol.Me{ID: "u1", Number: "K7M3PQ9", Name: "小橘", Avatar: ptr("f"), Ratings: protocol.Ratings{
		Xiangqi: protocol.Strength{PlacementTotal: 5}, Jieqi: protocol.Strength{PlacementTotal: 5}}}))
	wantText(t, tt, "定级中 0/5")
	wantText(t, tt, "尚未参加测评")
	wantNoText(t, tt, "456 分", "0 分", "举人·中")
	click(t, tt, "返回")
	wantPath(t, a, "/home")
	checkReads(t, tt)
}

// Cancel and the system's Back end the change and leave the account alone.
func TestProfileCancel(t *testing.T) {
	f, a, tt := openPage(t, core.PageProfile, signedIn(ratedMe("小橘", "f")))
	for name, cancel := range map[string]func(){
		"button":  func() { click(t, tt, "取消") },
		"back":    func() { tt.Key(0, ui.KeyBack) },
		"desktop": func() { tt.Key(ui.Cmd, ui.KeyBracketLeft) },
	} {
		click(t, tt, "编辑")
		click(t, tt, "更换头像")
		click(t, tt, "男")
		click(t, tt, "清空")
		tt.Type("松风")
		wantText(t, tt, "2/12 字")
		click(t, tt, "456 分") // the strength takes no press
		wantNoText(t, tt, "暂未开放", "编辑")
		cancel()
		tt.Frame()
		tt.Advance(time.Second)
		wantPath(t, a, "/profile")
		if !tt.HasText("编辑") || !tt.HasText("小橘") {
			t.Errorf("%s: the window shows %q", name, tt.Texts())
		}
	}
	wantCalls(t, f)
	checkReads(t, tt)
}

func TestProfileSave(t *testing.T) {
	old := ratedMe("小橘", "f")
	f, a, tt := openPage(t, core.PageProfile, signedIn(old))
	busy := signedIn(old)
	busy.Busy = true

	click(t, tt, "编辑")
	click(t, tt, "清空")
	click(t, tt, "保存") // no nickname
	wantCalls(t, f)
	tt.Focus("请输入昵称")
	tt.Type("坏名字")
	click(t, tt, "保存")
	wantCalls(t, f, "profile 坏名字 ") // the avatar stays as it is

	// While the save is on its way neither it nor Cancel takes a press.
	publish(f, tt, busy)
	click(t, tt, "保存")
	click(t, tt, "取消")
	tt.Key(0, ui.KeyBack)
	wantCalls(t, f, "profile 坏名字 ")
	wantNoText(t, tt, "编辑")

	// Refused: the text of the code shows, and what was typed stays.
	publish(f, tt, signedIn(old))
	f.l.Notify(core.Toast{Code: "name-blocked"})
	tt.Frame()
	wantText(t, tt, "昵称含有不合适的内容，请换一个")
	wantText(t, tt, "3/12 字")
	wantNoText(t, tt, "编辑")

	click(t, tt, "清空")
	tt.Type("松风")
	click(t, tt, "更换头像")
	click(t, tt, "男")
	click(t, tt, "保存")
	wantCalls(t, f, "profile 坏名字 ", "profile 松风 m")
	publish(f, tt, busy)
	publish(f, tt, signedIn(ratedMe("松风", "m")))
	wantText(t, tt, "编辑")
	wantText(t, tt, "松风")
	click(t, tt, "返回")
	wantPath(t, a, "/home")
	wantText(t, tt, "松风")

	// Saving without a change asks the server for nothing.
	notify(f, tt, core.Navigate{To: core.PageProfile})
	click(t, tt, "编辑")
	click(t, tt, "保存")
	wantText(t, tt, "编辑")
	wantCalls(t, f, "profile 坏名字 ", "profile 松风 m")
	checkReads(t, tt)
}

func TestBindings(t *testing.T) {
	s := signedIn(ratedMe("小橘", "f"))
	f, a, tt := openPage(t, core.PageBindings, s)
	wantText(t, tt, "手机号")
	wantText(t, tt, "已绑定")
	wantNoText(t, tt, "微信", "QQ", "未绑定")
	s.WeChat = true
	publish(f, tt, s)
	wantText(t, tt, "微信")
	wantText(t, tt, "未绑定")
	wantNoText(t, tt, "QQ")
	click(t, tt, "返回")
	wantPath(t, a, "/home")
	wantCalls(t, f)
	checkReads(t, tt)
}

// Each of the 36 ranks has its own name in the three languages.
func TestRankNames(t *testing.T) {
	for _, lang := range []string{"zh-Hans", "en", "zh-Hant"} {
		names := map[string]bool{}
		for _, game := range []string{"xiangqi", "jieqi"} {
			for level := 1; level <= 18; level++ {
				key := fmt.Sprintf("rank_%s_%d", game, level)
				if _, got, ok := locales.Catalog.Message(lang, key); !ok || got != lang {
					t.Errorf("%s has no text for %s", lang, key)
				}
				names[locales.Catalog.Format(lang, key, nil)] = true
			}
		}
		if len(names) != 36 {
			t.Errorf("%s: %d different names, want 36", lang, len(names))
		}
	}
}

// While a save is on its way the nickname and the avatar cannot be changed, so
// the answer is about what the page shows: saved, it returns to the profile;
// refused, it keeps the draft, which can be changed again.
func TestProfileSaveInFlight(t *testing.T) {
	for _, saved := range []bool{true, false} {
		old := ratedMe("小橘", "f")
		f, _, tt := openPage(t, core.PageProfile, signedIn(old))
		click(t, tt, "编辑")
		click(t, tt, "清空")
		tt.Type("松风")
		click(t, tt, "保存")
		busy := signedIn(old)
		busy.Busy = true
		publish(f, tt, busy)

		tt.Type("又改")
		tt.Click("清空")
		tt.Click("更换头像")
		tt.Frame()
		tt.Advance(time.Second)
		wantText(t, tt, "2/12 字")
		wantNoText(t, tt, "选择头像")

		if saved {
			publish(f, tt, signedIn(ratedMe("松风", "f")))
			wantText(t, tt, "编辑")
			wantText(t, tt, "松风")
		} else {
			publish(f, tt, signedIn(old))
			wantText(t, tt, "2/12 字")
			wantNoText(t, tt, "编辑")
			click(t, tt, "更换头像")
			click(t, tt, "男")
			click(t, tt, "保存")
			wantCalls(t, f, "profile 松风 ", "profile 松风 m")
		}
		checkReads(t, tt)
	}
}

// A guest's name, which the server writes as 游客 and a number, is shown in
// the current language; a registered user's nickname is shown as written.
func TestGuestNameFollowsLanguage(t *testing.T) {
	guest := &protocol.Me{ID: "g1", Name: "游客0042", Guest: true}
	registered := &protocol.Me{ID: "u1", Number: "K7M3PQ9", Name: "游客小橘", Avatar: ptr("f")}
	for _, c := range []struct {
		me   *protocol.Me
		page core.Page
		want map[string]string
	}{
		{guest, core.PageHome, map[string]string{"en": "Guest 0042", "zh-Hant": "遊客0042", "zh-Hans": "游客0042"}},
		{guest, core.PageProfile, map[string]string{"en": "Guest 0042", "zh-Hant": "遊客0042", "zh-Hans": "游客0042"}},
		{registered, core.PageHome, map[string]string{"en": "游客小橘", "zh-Hant": "游客小橘", "zh-Hans": "游客小橘"}},
		{registered, core.PageProfile, map[string]string{"en": "游客小橘", "zh-Hant": "游客小橘", "zh-Hans": "游客小橘"}},
	} {
		_, _, tt := openPage(t, c.page, signedIn(c.me))
		for _, lang := range []string{"en", "zh-Hant", "zh-Hans"} {
			tt.SetLocale(lang)
			wantText(t, tt, c.want[lang])
		}
	}
}
