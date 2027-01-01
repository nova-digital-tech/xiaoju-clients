package view

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/account"
	"github.com/nova-digital-tech/xiaoju-clients/core/settings"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// keys are what takes a press among what the window shows now.
func keys(tt *ui.Tester) (found []ui.AccessInfo) {
	for _, a := range tt.AccessAll() {
		switch a.Role {
		case ui.RoleButton, ui.RoleRadio, ui.RoleCheckBox:
			if !a.Disabled && a.Bounds.W > 0 && a.Bounds.H > 0 {
				found = append(found, a)
			}
		}
	}
	return found
}

// Off the game pages the mouse shows a hand on everything that takes a press
// (visual spec 3.6.1), with an account and without one.
func TestHandOnEveryKey(t *testing.T) {
	pages := []struct {
		page core.Page
		arg  string
	}{
		{core.PageHome, ""}, {core.PageXiangqi, ""}, {core.PageJieqi, ""}, {core.PageFriend, ""}, {core.PageRecords, ""},
		{core.PageSavedGames, ""}, {core.PageProfile, ""}, {core.PageBindings, ""}, {core.PageSettings, ""}, {core.PageLogin, ""},
		{core.PageProfileSetup, ""}, {core.PageMode, "xiangqi/rated"}, {core.PageMode, "xiangqi/free"}, {core.PageMode, "jieqi/rated"}, {core.PageGuide, ""}, {core.PageNearby, ""}, {core.PageJoinWifi, ""},
	}
	for _, signedIn := range []bool{true, false} {
		f, _, tt := start(t)
		if signedIn {
			publish(f, tt, account.Snapshot{State: account.SignedIn, Me: newMe})
		}
		notify(f, tt, core.Navigate{To: core.PageHome})
		tt.Resize(1280, 800) // a desktop's window
		for _, p := range pages {
			notify(f, tt, core.Navigate{To: p.page, Arg: p.arg})
			tt.Advance(time.Second)
			found := keys(tt)
			if len(found) == 0 {
				t.Errorf("%v %s: nothing to press", p.page, p.arg)
			}
			for _, a := range found {
				tt.MoveTo(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
				if got := tt.Cursor(); got != s.CursorPointer {
					t.Errorf("%v %s, account %v: cursor %v on %q", p.page, p.arg, signedIn, got, a.Name)
				}
			}
		}
	}
}

// gameShot saves the window as name.png in GAME_SHOTS, for a look by eye.
func gameShot(t *testing.T, tt *ui.Tester, name string) {
	dir := os.Getenv("GAME_SHOTS")
	if dir == "" {
		return
	}
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, tt.Image()); err != nil {
		t.Fatal(err)
	}
}

// gameSizes are the windows the game pages are checked in: five phones, a
// widened upright window, a wide one and a full screen.
var gameSizes = [][2]float32{{320, 548}, {360, 640}, {390, 760}, {412, 800}, {430, 840}, {640, 900}, {1280, 800}, {1920, 1080}}

// On a game's page every key that can be pressed shows the hand and answers
// the mouse (visual spec 3.6.2), in both skins and every size; a key that is
// off, the clocks and the status answer nothing, and nothing of a hover is
// left once the mouse is away.
func TestGameKeysAnswer(t *testing.T) {
	for _, look := range []string{settings.SkinPavilion, settings.SkinChunxiao} {
		for _, size := range gameSizes {
			g := cardGame()
			f, tt := openCard(t, g, look, size[0], size[1])
			what := fmt.Sprintf("%s %vx%v", look, size[0], size[1])
			tt.MoveTo(ui.Point{X: 1, Y: 1})
			tt.Advance(2 * time.Second)
			prepared(t, tt)
			rest := tt.Image()
			found := keys(tt)
			if len(found) < 3 {
				t.Fatalf("%s: the game page has %d keys", what, len(found))
			}
			for _, a := range found {
				at := middle(a.Bounds)
				tt.MoveTo(at)
				if got := tt.Cursor(); got != s.CursorPointer {
					t.Errorf("%s: cursor %v on %q", what, got, a.Name)
				}
				tt.Advance(400 * time.Millisecond)
				if string(tt.Image().Pix) == string(rest.Pix) {
					t.Errorf("%s: %q does not answer the mouse", what, a.Name)
				}
				if a.Name == "认输" {
					gameShot(t, tt, fmt.Sprintf("resign-hover-%s-%v", look, size[0]))
				}
			}
			tt.MoveTo(ui.Point{X: 1, Y: 1})
			tt.Advance(400 * time.Millisecond)
			if string(tt.Image().Pix) != string(rest.Pix) {
				t.Errorf("%s: something of a hover is left", what)
			}
			// The clocks take no press and answer nothing.
			clock := mustFind(t, tt, "10:00")
			tt.MoveTo(middle(clock))
			tt.Advance(400 * time.Millisecond)
			if tt.Cursor() != s.CursorDefault || string(tt.Image().Pix) != string(rest.Pix) {
				t.Errorf("%s: a clock answers the mouse", what)
			}
			// The opponent's turn: the board answers nothing, the keys still do.
			g.Board.CanMove = false
			publishOnline(f, tt, g)
			tt.Advance(time.Second)
			board := mustFind(t, tt, "棋盘")
			waiting := tt.Image()
			tt.MoveTo(ui.Point{X: board.X + board.W/2, Y: board.Y + board.H*0.87})
			tt.Advance(400 * time.Millisecond)
			if tt.Cursor() != s.CursorDefault || string(tt.Image().Pix) != string(waiting.Pix) {
				t.Errorf("%s: the board answers the mouse while the opponent is to move", what)
			}
			if u := tt.Untracked(); len(u) > 0 {
				t.Errorf("%s: signals read untracked: %v", what, u)
			}
		}
	}

	// A key that is off: no hand, no change.
	_, _, tt := openGame(t, userGame())
	tt.Resize(1280, 800)
	tt.MoveTo(ui.Point{X: 1, Y: 1})
	tt.Advance(2 * time.Second)
	prepared(t, tt)
	rest := tt.Image()
	off := false
	for _, a := range tt.AccessAll() {
		if a.Role != ui.RoleButton || !a.Disabled || a.Bounds.W == 0 {
			continue
		}
		off = true
		tt.MoveTo(middle(a.Bounds))
		tt.Advance(400 * time.Millisecond)
		if tt.Cursor() == s.CursorPointer || string(tt.Image().Pix) != string(rest.Pix) {
			t.Errorf("%q is off and answers the mouse", a.Name)
		}
	}
	if !off {
		t.Error("no key of a new game against the computer is off")
	}
}

// The chat of a wide window in a friend game: Enter sends, Shift+Enter breaks
// the line, and Enter while an input method composes is the method's own; a
// blank text and one past 50 characters are not sent, and the send key is off
// then. A matched game has the quick phrases alone.
func TestChatEntry(t *testing.T) {
	for _, look := range []string{settings.SkinPavilion, settings.SkinChunxiao} {
		g := onlineGame()
		g.Mode = "friend"
		f, tt := openCard(t, g, look, 1280, 800)
		sent := func() (out []string) {
			for _, c := range f.calls {
				if strings.HasPrefix(c, "chat ") {
					out = append(out, c)
				}
			}
			return out
		}
		sendOff := func() bool {
			for _, a := range tt.AccessAll() {
				if a.Name == "发送" {
					return a.Disabled
				}
			}
			t.Fatalf("%s: no send key: %q", look, tt.Texts())
			return false
		}
		wantText(t, tt, "好友 · 松风")
		wantText(t, tt, "Enter 发送，Shift + Enter 换行")
		if !sendOff() {
			t.Errorf("%s: the send key is on with nothing written", look)
		}
		field := mustFind(t, tt, "聊天输入")
		tt.MoveTo(middle(field))
		if got := tt.Cursor(); got != s.CursorText {
			t.Errorf("%s: cursor %v on the chat's field", look, got)
		}
		gameShot(t, tt, "chat-"+look)
		if err := tt.Focus("聊天输入"); err != nil {
			t.Fatal(err)
		}
		tt.Type("   ")
		tt.Key(0, ui.KeyEnter)
		if got := sent(); len(got) != 0 || !sendOff() {
			t.Errorf("%s: a blank text: sent %q, send key off %v", look, got, sendOff())
		}
		for range 3 {
			tt.Key(0, ui.KeyBackspace)
		}
		tt.Type("第一行")
		tt.Key(ui.Shift, ui.KeyEnter)
		tt.Type("第二行")
		tt.Frame()
		if got := sent(); len(got) != 0 {
			t.Errorf("%s: Shift+Enter sent %q", look, got)
		}
		tt.Compose("ni", 2)
		tt.Key(0, ui.KeyEnter)
		if got := sent(); len(got) != 0 {
			t.Errorf("%s: Enter while composing sent %q", look, got)
		}
		tt.Compose("", 0)
		if sendOff() {
			t.Errorf("%s: the send key is off with a text written", look)
		}
		tt.Key(0, ui.KeyEnter)
		if got := sent(); len(got) != 1 || got[0] != "chat text 第一行\n第二行" {
			t.Errorf("%s: Enter sent %q", look, got)
		}
		f.calls = nil
		tt.Type(strings.Repeat("好", 51))
		tt.Frame()
		wantText(t, tt, "51/50")
		tt.Key(0, ui.KeyEnter)
		if got := sent(); len(got) != 0 || !sendOff() {
			t.Errorf("%s: 51 characters: sent %q, send key off %v", look, got, sendOff())
		}
		tt.Key(0, ui.KeyBackspace)
		tt.Frame()
		if sendOff() {
			t.Errorf("%s: the send key is off at 50 characters", look)
		}
		click(t, tt, "发送")
		if got := sent(); len(got) != 1 {
			t.Errorf("%s: the send key sent %q", look, got)
		}
		// The key at the title opens the sheet that blocks and reports.
		click(t, tt, "更多聊天操作")
		wantText(t, tt, "聊天 · 松风")
		tt.Key(0, ui.KeyEscape)
		tt.Advance(time.Second)
		if u := tt.Untracked(); len(u) > 0 {
			t.Errorf("%s: signals read untracked: %v", look, u)
		}

		rated := cardGame()
		_, tt = openCard(t, rated, look, 1280, 800)
		wantText(t, tt, "对手 · 松风")
		if hasLabel(tt, "聊天输入") || tt.HasText("发送") {
			t.Errorf("%s: a matched game takes text: %q", look, tt.Texts())
		}
		phrase := mustFind(t, tt, "好棋！")
		tt.MoveTo(ui.Point{X: 1, Y: 1})
		tt.Advance(time.Second)
		prepared(t, tt)
		rest := tt.Image()
		tt.MoveTo(middle(phrase))
		tt.Advance(400 * time.Millisecond)
		if tt.Cursor() != s.CursorPointer || string(tt.Image().Pix) == string(rest.Pix) {
			t.Errorf("%s: a quick phrase does not answer the mouse", look)
		}
	}
}

// same says whether two pictures of the window are the same inside r.
func same(a, b *image.RGBA, r image.Rectangle) bool {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
				return false
			}
		}
	}
	return true
}

func middle(r ui.Rect) ui.Point { return ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2} }

func inside(p ui.Point, r ui.Rect) bool {
	return p.X >= r.X && p.X < r.X+r.W && p.Y >= r.Y && p.Y < r.Y+r.H
}

// The avatar, the name and the ranks at the top of the home page are one key
// to the account menu (visual spec 3.6.1): the hand shows on all of it, the
// avatar alone answers, and 登录 / 注册 and the settings key stay their own.
func TestAccountZone(t *testing.T) {
	long := *newMe
	long.Name = "一位名字特别特别长的棋友甲乙丙丁"
	cases := []struct {
		what  string
		snap  account.Snapshot
		texts []string
	}{
		{"an account", account.Snapshot{State: account.SignedIn, Me: newMe}, []string{newMe.Name, "未定级"}},
		{"a long name", account.Snapshot{State: account.SignedIn, Me: &long}, []string{long.Name, "未定级"}},
		{"no account", localUser, []string{localUser.Local.Name}},
		{"no account, a long name", account.Snapshot{Local: account.Local{Agreed: true, Name: long.Name, Avatar: "k"}}, []string{long.Name}},
	}
	menuOpen := func(tt *ui.Tester) bool {
		_, ok := tt.AccessByRole(ui.RoleButton, locales.PageSettings())
		return ok
	}
	for _, c := range cases {
		for _, z := range [][2]float32{{320, 548}, {360, 640}, {390, 760}, {412, 800}, {430, 840}, {520, 900}} {
			f, a, tt := start(t)
			publish(f, tt, c.snap)
			notify(f, tt, core.Navigate{To: core.PageHome})
			tt.Resize(z[0], z[1])
			tt.Advance(time.Second)
			fail := func(format string, args ...any) {
				t.Helper()
				t.Errorf("%s, %v: "+format, append([]any{c.what, z}, args...)...)
			}
			var zone, settings, logIn ui.AccessInfo
			for _, k := range keys(tt) {
				switch {
				case k.Name == locales.Account():
					zone = k
				case k.Name == locales.AccountMenu():
					settings = k
				case k.Name == locales.LogInOrSignUp():
					logIn = k
				}
			}
			if zone.Name == "" || settings.Name == "" || !apart(zone.Bounds, settings.Bounds) {
				t.Fatalf("%s, %v: the account's zone at %v, the settings key at %v", c.what, z, zone.Bounds, settings.Bounds)
			}
			if c.snap.Me == nil && (logIn.Name == "" || !apart(zone.Bounds, logIn.Bounds) || !apart(logIn.Bounds, settings.Bounds)) {
				t.Fatalf("%s, %v: the zone at %v, 登录 / 注册 at %v, the settings key at %v", c.what, z, zone.Bounds, logIn.Bounds, settings.Bounds)
			}
			if zone.Bounds.X < 0 || settings.Bounds.X+settings.Bounds.W > z[0] {
				fail("the zone at %v and the settings key at %v leave the window", zone.Bounds, settings.Bounds)
			}

			rest := tt.Image()
			d := zone.Bounds.H // the avatar is as high as the zone
			face := ui.Point{X: zone.Bounds.X + d/2, Y: zone.Bounds.Y + d/2}
			glow := image.Pt(int(face.X+d/2)+4, int(face.Y))
			// Beyond the avatar's light nothing may change.
			beyond := image.Rect(int(zone.Bounds.X+d)+theme.HoverAvatarReach+1, 0, int(z[0]), int(z[1]))
			points := []ui.Point{face, {X: zone.Bounds.X + zone.Bounds.W - 1.5, Y: zone.Bounds.Y + 1.5}} // and the zone's own room
			for _, s := range c.texts {
				r, ok := tt.Find(s)
				if !ok {
					t.Fatalf("%s, %v: no %q", c.what, z, s)
				}
				if r.X+r.W > z[0] { // a long name is cut at the zone's end
					r.W = zone.Bounds.X + zone.Bounds.W - r.X
				}
				points = append(points, middle(r))
			}
			var first *image.RGBA
			for i, p := range points {
				if !inside(p, zone.Bounds) {
					fail("point %d at %v is outside the zone %v", i, p, zone.Bounds)
					continue
				}
				tt.MoveTo(p)
				if got := tt.Cursor(); got != s.CursorPointer {
					fail("point %d at %v: cursor %v", i, p, got)
				}
				tt.Advance(400 * time.Millisecond)
				over := tt.Image()
				if g, was := over.RGBAAt(glow.X, glow.Y), rest.RGBAAt(glow.X, glow.Y); g == was || g.R <= g.B+20 {
					fail("point %d at %v: no warm light around the avatar: %v, was %v", i, p, g, was)
				}
				if !same(over, rest, beyond) {
					fail("point %d at %v: more than the avatar answers the mouse", i, p)
				}
				if first == nil {
					first = over
				} else if string(over.Pix) != string(first.Pix) {
					fail("point %d at %v: the look changes as the mouse moves inside the zone", i, p)
				}
				tt.Press(p, 0)
				tt.Advance(400 * time.Millisecond)
				down := tt.Image()
				if string(down.Pix) == string(over.Pix) {
					fail("point %d at %v: pressed, the avatar is no smaller", i, p)
				}
				if !same(down, rest, beyond) {
					fail("point %d at %v: pressed, more than the avatar moves", i, p)
				}
				tt.Release(p)
				tt.Advance(time.Second)
				if !menuOpen(tt) {
					fail("point %d at %v: a press opens no account menu", i, p)
				}
				tt.Key(0, ui.KeyEscape)
				tt.Advance(time.Second)
				if menuOpen(tt) {
					t.Fatalf("%s, %v: the menu stays open", c.what, z)
				}
				tt.MoveTo(ui.Point{X: z[0] - 2, Y: z[1] - 2})
				tt.Advance(400 * time.Millisecond)
			}

			// With less motion asked for the avatar keeps its size.
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.Frame()
			p := points[len(points)-1]
			tt.MoveTo(p)
			tt.Frame()
			over := tt.Image()
			tt.Press(p, 0)
			tt.Advance(400 * time.Millisecond)
			if string(tt.Image().Pix) != string(over.Pix) {
				fail("less motion: pressed, something moves")
			}
			tt.CancelPress()
			tt.SetPreferences(ui.Preferences{})
			tt.Frame()

			// The keys beside the zone are their own: no light on the avatar, one action each.
			tt.MoveTo(middle(settings.Bounds))
			tt.Advance(400 * time.Millisecond)
			if g := tt.Image().RGBAAt(glow.X, glow.Y); g != rest.RGBAAt(glow.X, glow.Y) {
				fail("the mouse on the settings key lights the avatar")
			}
			if logIn.Name != "" {
				tt.MoveTo(middle(logIn.Bounds))
				tt.Advance(400 * time.Millisecond)
				if g := tt.Image().RGBAAt(glow.X, glow.Y); g != rest.RGBAAt(glow.X, glow.Y) {
					fail("the mouse on 登录 / 注册 lights the avatar")
				}
				tt.ClickAt(middle(logIn.Bounds))
				tt.Advance(time.Second)
				if menuOpen(tt) {
					fail("登录 / 注册 opens the account menu too")
				}
				wantPath(t, a, "/login")
			}
		}
	}
}

// A rank's badge on the profile page shows the rank's name above it under the
// mouse (the visual draft's .bh:hover .tip), and a press keeps it there.
func TestBadgeTip(t *testing.T) {
	for lang, rank := range map[string]string{"zh-Hans": "举人·中", "zh-Hant": "舉人·中", "en": "Provincial Graduate II"} {
		f, _, tt := start(t)
		publish(f, tt, signedIn(ratedMe("小橘", "f")))
		notify(f, tt, core.Navigate{To: core.PageHome})
		notify(f, tt, core.Navigate{To: core.PageProfile})
		tt.SetLocale(lang)
		tt.Resize(390, 760)
		tt.Advance(time.Second)
		rest := tt.Image()
		for _, name := range []string{rank, locales.Unrated()} {
			k, ok := tt.AccessByRole(ui.RoleButton, name)
			if !ok {
				t.Fatalf("%s: no badge %q", lang, name)
			}
			fail := func(format string, args ...any) {
				t.Helper()
				t.Errorf("%s, %s: "+format, append([]any{lang, name}, args...)...)
			}
			p := middle(k.Bounds)
			// The tip's ground, above the badge and inside the window.
			tip := func() (r image.Rectangle) {
				img := tt.Image()
				for y := int(k.Bounds.Y) - theme.StrengthTip - 4; y < int(k.Bounds.Y); y++ {
					for x := 0; x < 390; x++ {
						if c := img.RGBAAt(x, y); c != rest.RGBAAt(x, y) && max(c.R, theme.Ink.R)-min(c.R, theme.Ink.R) < 3 && max(c.G, theme.Ink.G)-min(c.G, theme.Ink.G) < 3 {
							r = r.Union(image.Rect(x, y, x+1, y+1))
						}
					}
				}
				return r
			}
			shown := func(what string, want bool) {
				t.Helper()
				tt.Advance(400 * time.Millisecond)
				r := tip()
				if got := r.Dy() >= theme.StrengthTip-2; got != want {
					fail("%s: the tip shown %v (%v), want %v", what, got, r, want)
				}
				if want && (r.Min.X < 2 || r.Max.X > 388 || r.Dx() < 30) {
					fail("%s: the tip at %v is cut", what, r)
				}
			}
			shown("at rest", false)
			tt.MoveTo(p)
			if got := tt.Cursor(); got != s.CursorPointer {
				fail("cursor %v on the badge", got)
			}
			shown("under the mouse", true)
			// Only the tip is new: no ground, no edge on the badge.
			if below := image.Rect(0, int(k.Bounds.Y)+1, 390, 760); !same(tt.Image(), rest, below) {
				img, d := tt.Image(), image.Rectangle{}
				for y := below.Min.Y; y < below.Max.Y; y++ {
					for x := 0; x < 390; x++ {
						if img.RGBAAt(x, y) != rest.RGBAAt(x, y) {
							d = d.Union(image.Rect(x, y, x+1, y+1))
						}
					}
				}
				fail("under the mouse the badge itself changes, in %v; the badge is at %v", d, k.Bounds)
			}
			tt.SetWindowActive(false)
			shown("the window not active", false)
			tt.SetWindowActive(true)
			shown("the window active again", true)
			tt.MoveTo(ui.Point{X: 30, Y: 700})
			shown("the mouse gone", false)
			// The tip takes no press of its own and keeps none from what is under it.
			above := ui.Point{X: p.X, Y: k.Bounds.Y - theme.StrengthTip/2}
			tt.MoveTo(p)
			shown("under the mouse again", true)
			tt.MoveTo(above)
			shown("the mouse on the tip", false)

			tt.ClickAt(p) // pressed: it stays as the mouse leaves
			tt.MoveTo(ui.Point{X: 30, Y: 700})
			shown("pressed, the mouse gone", true)
			tt.ClickAt(p)
			tt.MoveTo(ui.Point{X: 30, Y: 700})
			shown("pressed again, the mouse gone", false)

			// A finger: a tap shows it, the next hides it, and no hover is left.
			tt.FingerDown(p)
			tt.FingerUp(p)
			shown("tapped", true)
			tt.FingerDown(p)
			tt.FingerUp(p)
			shown("tapped again", false)
			tt.MoveTo(ui.Point{X: 30, Y: 700})
			tt.Advance(400 * time.Millisecond)
		}
		if n := tt.Timers(); n != 0 {
			t.Errorf("%s: %d timers left running", lang, n)
		}
	}

	// While the profile is edited the strength is greyed: no hand, no tip, no press.
	f, _, tt := start(t)
	publish(f, tt, signedIn(ratedMe("小橘", "f")))
	notify(f, tt, core.Navigate{To: core.PageHome})
	notify(f, tt, core.Navigate{To: core.PageProfile})
	tt.Resize(390, 760)
	click(t, tt, locales.Edit())
	rest := tt.Image()
	n := 0
	for _, k := range tt.AccessAll() {
		if k.Name != locales.Unrated() && k.Name != "举人·中" || k.Role != ui.RoleButton {
			continue
		}
		n++
		if !k.Disabled {
			t.Fatalf("the badge of %v is not off", k)
		}
		tt.MoveTo(middle(k.Bounds))
		tt.Advance(400 * time.Millisecond)
		tt.ClickAt(middle(k.Bounds))
		tt.Advance(400 * time.Millisecond)
		// Around the badge: the caret of the name's input blinks above.
		around := image.Rect(0, int(k.Bounds.Y)-theme.StrengthTip-4, 390, int(k.Bounds.Y+k.Bounds.H))
		if tt.Cursor() == s.CursorPointer || !same(tt.Image(), rest, around) {
			t.Errorf("a badge that is off answers the mouse: cursor %v", tt.Cursor())
		}
	}
	if n != 2 {
		t.Errorf("%d badges off, want 2", n)
	}
}

// The rows of the pages say a press by their ink alone: what they show stays
// where it is (visual spec 3.6.1, 功能行), with less motion asked for or not.
func TestPageRowsHoldStill(t *testing.T) {
	dark := func(img *image.RGBA, r image.Rectangle) (box image.Rectangle) {
		for y := r.Min.Y; y < r.Max.Y; y++ {
			for x := r.Min.X; x < r.Max.X; x++ {
				if img.RGBAAt(x, y).R < 60 { // the ink itself, not its soft edge, which the ground under it tints
					box = box.Union(image.Rect(x, y, x+1, y+1))
				}
			}
		}
		return box
	}
	pages := []struct {
		page core.Page
		rows []string
	}{
		{core.PageHome, []string{locales.PageFriend(), locales.HomeRecords(), locales.HomeSavedGames()}},
		{core.PageProfile, []string{"456 分"}},
		{core.PageSettings, []string{locales.Language()}},
	}
	for _, still := range []bool{false, true} {
		f, _, tt := start(t)
		publish(f, tt, signedIn(ratedMe("小橘", "f")))
		notify(f, tt, core.Navigate{To: core.PageHome})
		tt.Resize(390, 760)
		tt.SetPreferences(ui.Preferences{ReduceMotion: still})
		for _, pg := range pages {
			notify(f, tt, core.Navigate{To: pg.page})
			tt.Advance(time.Second)
			for _, label := range pg.rows {
				r, ok := tt.Find(label)
				if !ok {
					t.Fatalf("%v: no %q; the window shows %q", pg.page, label, tt.Texts())
				}
				p := middle(r)
				tt.MoveTo(p)
				tt.Advance(400 * time.Millisecond)
				over := tt.Image()
				tt.Press(p, 0)
				tt.Advance(400 * time.Millisecond)
				down := tt.Image()
				line := image.Rect(0, int(r.Y)-4, 390, int(r.Y+r.H)+4)
				if was, is := dark(over, line), dark(down, line); was.Empty() || was != is {
					t.Errorf("less motion %v, %s: pressed, the row's ink went from %v to %v", still, label, was, is)
				}
				if string(down.Pix) == string(over.Pix) {
					t.Errorf("less motion %v, %s: a press shows nothing", still, label)
				}
				tt.CancelPress()
				tt.MoveTo(ui.Point{X: 388, Y: 758})
				tt.Advance(400 * time.Millisecond)
			}
		}
	}
}

// What assistive technology has of the account's zone on the home page: one
// key named 账户 that says the name and the rank in each game, or that the
// user has no account; the key at the right is named for the menu it opens.
func TestHomeAccountAccessibility(t *testing.T) {
	f, _, tt := startHome(t, newMe)
	tt.Advance(time.Second)
	named := func(name string) (found []ui.AccessInfo) {
		for _, k := range keys(tt) {
			if k.Name == name {
				found = append(found, k)
			}
		}
		return found
	}
	// want checks the zone's description, and that each key is there once.
	want := func(what, says string, logIn bool) {
		t.Helper()
		tt.Advance(time.Second)
		zone, menu := named(locales.Account()), named(locales.AccountMenu())
		if len(zone) != 1 || len(menu) != 1 || zone[0].Role != ui.RoleButton || menu[0].Role != ui.RoleButton {
			t.Fatalf("%s: %d keys named %q and %d named %q, want one button each", what, len(zone), locales.Account(), len(menu), locales.AccountMenu())
		}
		if zone[0].Description != says {
			t.Errorf("%s: the zone says %q, want %q", what, zone[0].Description, says)
		}
		if menu[0].Description != "" || !apart(zone[0].Bounds, menu[0].Bounds) {
			t.Errorf("%s: the menu key says %q, at %v by the zone at %v", what, menu[0].Description, menu[0].Bounds, zone[0].Bounds)
		}
		if got := len(named(locales.LogInOrSignUp())); got != map[bool]int{true: 1, false: 0}[logIn] {
			t.Errorf("%s: %d keys to log in", what, got)
		}
		// Nothing inside the zone is a second stop, and nothing says the same again.
		for _, a := range tt.AccessAll() {
			if a.ParentID == zone[0].ID && (a.Role == ui.RoleButton || a.Name == zone[0].Description) {
				t.Errorf("%s: inside the zone, %v %q", what, a.Role, a.Name)
			}
		}
	}
	want("a new account", "棋友123456，象棋未定级，揭棋未定级", false)

	// A rank in each game, then a new name and a new rank.
	me := ratedMe("小橘", "f")
	me.Ratings.Jieqi.Level = ptr(3)
	publish(f, tt, signedIn(me))
	jieqi := locales.Catalog.Format("zh-Hans", "rank_jieqi_3", nil)
	want("ranked", "小橘，象棋举人·中，揭棋"+jieqi, false)
	for lang, says := range map[string]string{
		"zh-Hant": "小橘，象棋舉人·中，揭棋" + locales.Catalog.Format("zh-Hant", "rank_jieqi_3", nil),
		"en":      "小橘, Xiangqi Provincial Graduate II, Jieqi " + locales.Catalog.Format("en", "rank_jieqi_3", nil),
	} {
		tt.SetLocale(lang)
		want(lang, says, false)
		if n := named(locales.Catalog.Format(lang, "accountMenu", nil)); len(n) != 1 {
			t.Errorf("%s: %d menu keys in that language", lang, len(n))
		}
	}
	tt.SetLocale("zh-Hans")
	renamed := *me
	renamed.Name = "老橘"
	renamed.Ratings.Xiangqi.Level = ptr(9)
	publish(f, tt, signedIn(&renamed))
	want("renamed, a rank up", "老橘，象棋"+locales.Catalog.Format("zh-Hans", "rank_xiangqi_9", nil)+"，揭棋"+jieqi, false)

	// Logged out to the device's own user, and in again.
	publish(f, tt, localUser)
	notify(f, tt, core.Navigate{To: core.PageHome})
	want("no account", "老棋，本机用户", true)
	for lang, says := range map[string]string{"zh-Hant": "老棋，本機用戶", "en": "老棋, local user"} {
		tt.SetLocale(lang)
		want("no account, "+lang, says, true)
	}
	tt.SetLocale("zh-Hans")
	publish(f, tt, signedIn(newMe))
	notify(f, tt, core.Navigate{To: core.PageHome})
	want("logged in again", "棋友123456，象棋未定级，揭棋未定级", false)

	// The keyboard still presses the zone, and the menu key opens the same menu.
	open := func() bool { _, ok := tt.AccessByRole(ui.RoleButton, locales.PageSettings()); return ok }
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		for _, name := range []string{locales.Account(), locales.AccountMenu()} {
			if err := tt.Focus(name); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, key)
			tt.Advance(time.Second)
			if !open() {
				t.Errorf("%v on %q opens no account menu", key, name)
			}
			tt.Key(0, ui.KeyEscape)
			tt.Advance(time.Second)
		}
	}
}
