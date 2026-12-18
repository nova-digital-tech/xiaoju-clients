package view

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/account"
	"github.com/nova-digital-tech/xiaoju-clients/core/settings"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/page"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
)

func publishSettings(f *fakeCore, tt interface{ Frame() }, s settings.Snapshot) {
	s.Skins, s.DefaultSkin = settings.Catalogue, settings.DefaultSkin
	f.l.Snapshot(s)
	tt.Frame()
}

// The switches and the skin cards call the core; what shows is the core's.
func TestSettings(t *testing.T) {
	f, a, tt := openPage(t, core.PageSettings, signedIn(ratedMe("小橘", "f")))
	publishSettings(f, tt, settings.Snapshot{Skin: settings.SkinPavilion, MoveSound: true, Coordinates: true})
	for _, text := range []string{"系统设置", "落子音效", "棋盘坐标", "棋盘皮肤", "当前：山亭夜弈", "山亭夜弈", "暮色亭台 · 木桌木盘", "使用中",
		"青溪石枰", "青绿山水 · 河边石盘", "使用", "界面语言", "跟随系统"} {
		wantText(t, tt, text)
	}
	click(t, tt, "关闭")
	click(t, tt, "开启") // already on: nothing
	click(t, tt, "隐藏")
	click(t, tt, "青溪石枰")
	wantCalls(t, f, "sound false", "coordinates false", "skin qingxi")

	publishSettings(f, tt, settings.Snapshot{Skin: settings.SkinQingxi, MoveSound: false, Coordinates: false})
	wantText(t, tt, "当前：青溪石枰")
	if got := a.Skin.Peek(); got != skin.Of(settings.SkinQingxi) {
		t.Error("the game's skin is not 青溪石枰")
	}
	click(t, tt, "开启")
	click(t, tt, "显示")
	// A tap on a card's small board chooses it too.
	r, ok := tt.Find("山亭夜弈")
	if !ok {
		t.Fatal("no card 山亭夜弈")
	}
	tt.ClickAt(ui.Point{X: r.X + 40, Y: r.Y + r.H/2})
	wantCalls(t, f, "sound false", "coordinates false", "skin qingxi", "sound true", "coordinates true", "skin pavilion")
	wantPath(t, a, "/settings")
	checkReads(t, tt)
}

// A language shows at once, on the same page, and 跟随系统 goes back to the
// system's, English here.
func TestSettingsLanguage(t *testing.T) {
	f, a, tt := openPage(t, core.PageSettings, account.Snapshot{State: account.SignedIn, Me: guestMe})
	publishSettings(f, tt, settings.Snapshot{Skin: settings.SkinPavilion, MoveSound: true, Coordinates: true})
	for _, c := range []struct{ option, title, row string }{
		{"English", "Settings", "English"},
		{"繁體中文", "系統設定", "繁體中文"},
		{"简体中文", "系统设置", "简体中文"},
	} {
		click(t, tt, rowOf(tt, "界面语言", "Language", "介面語言"))
		click(t, tt, c.option)
		wantText(t, tt, c.title)
		wantText(t, tt, c.row)
		wantPath(t, a, "/settings")
	}
	testLanguage.system = "en"
	t.Cleanup(func() { testLanguage.system = "zh-Hans" })
	click(t, tt, "界面语言")
	click(t, tt, "跟随系统")
	if got := testLanguage.chosen; got != "" {
		t.Errorf("chosen %q, want the system's", got)
	}
	wantText(t, tt, "Follow system")
	wantText(t, tt, "Board skin")
	if len(f.calls) != 0 {
		t.Errorf("the core was called: %q", f.calls)
	}
	checkReads(t, tt)
}

// rowOf is the first of the texts the window shows.
func rowOf(tt interface{ HasText(string) bool }, texts ...string) string {
	for _, s := range texts {
		if tt.HasText(s) {
			return s
		}
	}
	return texts[0]
}

// The log-in pages show the system's language whatever was chosen (product
// doc §15.3), their toasts too; MyGo keeps the choice, which shows again on
// leaving them and after a restart, also one made before the app was closed
// on a log-in page.
func TestLogInLanguage(t *testing.T) {
	testLanguage.system = "en"
	t.Cleanup(func() { testLanguage.system = "zh-Hans" })
	f, a, tt := openPage(t, core.PageSettings, account.Snapshot{State: account.SignedIn, Me: guestMe})
	click(t, tt, "Language")
	click(t, tt, "繁體中文")
	a.Router.Back()
	tt.Frame()
	tt.Advance(time.Second)
	wantPath(t, a, "/home")

	zh, en := locales.In("zh-Hant"), locales.In("en")
	for _, arg := range []string{"", page.PhoneArg} {
		click(t, tt, zh.Account())
		click(t, tt, zh.LogInOrSignUp())
		if arg != "" {
			click(t, tt, en.PhoneLogIn())
		}
		wantPath(t, a, target("/login", arg))
		wantText(t, tt, en.PageLogin())
		wantNoText(t, tt, zh.PageLogin())
		if arg == "" {
			wantText(t, tt, en.Slogan())
		} else {
			wantText(t, tt, en.PhoneHint())
		}
		wantText(t, tt, en.TermsOfService())
		wantText(t, tt, en.Back())
		f.l.Notify(core.Toast{Code: "rate-limited"})
		tt.Frame()
		wantText(t, tt, en.CodeRateLimited())
		tt.Advance(3 * time.Second)
		if testLanguage.chosen != "zh-Hant" {
			t.Errorf("on log-in: chosen %q, want zh-Hant still", testLanguage.chosen)
		}
		for ui.Untrack(a.Router.Path) != "/home" {
			a.Router.Back()
			tt.Frame()
			tt.Advance(time.Second)
		}
		wantText(t, tt, zh.HomePlay())
	}

	// Closed on the log-in page, the app opens there again in the system's
	// language, and after logging in shows the choice kept.
	notify(f, tt, core.Navigate{To: core.PageLogin})
	tt.Close()
	f, a, tt = startKept(t, testLanguage.chosen)
	notify(f, tt, core.Navigate{To: core.PageLogin})
	wantText(t, tt, en.PageLogin())
	publish(f, tt, account.Snapshot{State: account.SignedIn, Me: guestMe})
	notify(f, tt, core.Navigate{To: core.PageHome})
	wantPath(t, a, "/home")
	wantText(t, tt, zh.HomePlay())
	checkReads(t, tt)
}
