package view

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core"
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
		"海棠春晓", "春日湖景 · 花瓷玉子", "使用", "界面语言", "简体中文"} {
		wantText(t, tt, text)
	}
	click(t, tt, "关闭")
	click(t, tt, "开启") // already on: nothing
	click(t, tt, "隐藏")
	click(t, tt, "海棠春晓")
	wantCalls(t, f, "sound false", "coordinates false", "skin chunxiao")

	publishSettings(f, tt, settings.Snapshot{Skin: settings.SkinChunxiao, MoveSound: false, Coordinates: false})
	wantText(t, tt, "当前：海棠春晓")
	if got := a.Skin.Peek(); got != skin.Of(settings.SkinChunxiao) {
		t.Error("the game's skin is not 海棠春晓")
	}
	click(t, tt, "开启")
	click(t, tt, "显示")
	// A tap on a card's small board chooses it too.
	r, ok := tt.Find("山亭夜弈")
	if !ok {
		t.Fatal("no card 山亭夜弈")
	}
	tt.ClickAt(ui.Point{X: r.X + 40, Y: r.Y + r.H/2})
	wantCalls(t, f, "sound false", "coordinates false", "skin chunxiao", "sound true", "coordinates true", "skin pavilion")
	wantPath(t, a, "/settings")
	checkReads(t, tt)
}

// A language shows at once, on the same page.
func TestSettingsLanguage(t *testing.T) {
	f, a, tt := openPage(t, core.PageSettings, localUser)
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
	if got := testLanguage.chosen; got != "zh-Hans" {
		t.Errorf("chosen %q, want zh-Hans", got)
	}
	if len(f.calls) != 0 {
		t.Errorf("the core was called: %q", f.calls)
	}
	checkReads(t, tt)
}

// Following the system is not a choice (product doc §15.3): with none made,
// the page names the system's language, English here, and marks it among the
// three, and nothing is kept until one is pressed.
func TestSettingsLanguageFollowsTheSystem(t *testing.T) {
	testLanguage.system = "en"
	t.Cleanup(func() { testLanguage.system = "zh-Hans" })
	f, _, tt := openPage(t, core.PageSettings, localUser)
	publishSettings(f, tt, settings.Snapshot{Skin: settings.SkinPavilion})
	wantText(t, tt, "Settings")
	click(t, tt, "Language")
	choices := 0
	for _, r := range tt.AccessAll() {
		if r.Role != ui.RoleRadio {
			continue
		}
		choices++
		if want := r.Name == "English"; r.Checked != want {
			t.Errorf("%s checked %v, want %v", r.Name, r.Checked, want)
		}
	}
	if choices != 3 {
		t.Errorf("%d choices, want 3", choices)
	}
	for _, gone := range []string{"Follow system", "跟随系统", "跟隨系統"} {
		if tt.HasText(gone) {
			t.Errorf("%s is offered", gone)
		}
	}
	if got := testLanguage.chosen; got != "" {
		t.Errorf("chosen %q before any press", got)
	}
	click(t, tt, "繁體中文")
	if got := testLanguage.chosen; got != "zh-Hant" {
		t.Errorf("chosen %q, want zh-Hant", got)
	}
	wantText(t, tt, "系統設定")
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

// The log-in pages show the language chosen, as every page does (product doc
// §15.3), their toasts too, also after the app was closed on a log-in page.
func TestLogInLanguage(t *testing.T) {
	testLanguage.system = "en"
	t.Cleanup(func() { testLanguage.system = "zh-Hans" })
	f, a, tt := openPage(t, core.PageSettings, localUser)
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
			click(t, tt, zh.PhoneLogIn())
		}
		wantPath(t, a, target("/login", arg))
		wantNoText(t, tt, en.TermsOfService())
		if arg == "" {
			wantText(t, tt, zh.Slogan())
		} else {
			wantText(t, tt, zh.PhoneHint())
		}
		wantText(t, tt, zh.TermsOfService())
		f.l.Notify(core.Toast{Code: "rate-limited"})
		tt.Frame()
		wantText(t, tt, zh.CodeRateLimited())
		tt.Advance(3 * time.Second)
		for ui.Untrack(a.Router.Path) != "/home" {
			a.Router.Back()
			tt.Frame()
			tt.Advance(time.Second)
		}
		wantText(t, tt, zh.HomePlay())
	}

	// Closed on the log-in page, the app opens there again in the language
	// chosen.
	notify(f, tt, core.Navigate{To: core.PageLogin})
	tt.Close()
	f, a, tt = startKept(t, testLanguage.chosen)
	notify(f, tt, core.Navigate{To: core.PageLogin})
	wantText(t, tt, zh.Slogan())
	wantNoText(t, tt, en.Slogan())
	checkReads(t, tt)
}
