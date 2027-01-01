package view

import (
	"bytes"
	"errors"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/account"
	"github.com/nova-digital-tech/xiaoju-clients/core/lan"
	"github.com/nova-digital-tech/xiaoju-clients/core/match"
	"github.com/nova-digital-tech/xiaoju-clients/core/online"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/core/room"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/page"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// pavilionSizes are the windows the draft is drawn for: the page between the
// system's bars, and the bars at the top and the bottom.
var pavilionSizes = [][4]float32{{320, 548, 20, 0}, {360, 640, 28, 16}, {390, 760, 47, 34}, {412, 800, 32, 24}, {430, 840, 59, 34}, {430, 836, 0, 0}}

// sized gives the window a page of size between bars; for the pictures, in
// the language PAVILION_LANG names.
func sized(tt *ui.Tester, z [4]float32) {
	if lang := os.Getenv("PAVILION_LANG"); lang != "" && os.Getenv("PAVILION_SHOTS") != "" {
		tt.SetLocale(lang)
	}
	tt.SetInsets(z[2], 0, z[3], 0)
	tt.Resize(z[0], z[1]+z[2]+z[3])
	tt.Advance(time.Second)
	tt.Frame() // what follows a size measured in the last frame is placed in this one
}

// shot saves the window's picture where PAVILION_SHOTS says, for a look at it
// beside the draft's.
func shot(t *testing.T, tt *ui.Tester, name string, z [4]float32) {
	t.Helper()
	dir := os.Getenv("PAVILION_SHOTS")
	if dir == "" {
		return
	}
	var b bytes.Buffer
	if err := errors.Join(png.Encode(&b, tt.Image()), os.WriteFile(filepath.Join(dir, fmt.Sprintf("%s-%vx%v.png", name, z[0], z[1])), b.Bytes(), 0o600)); err != nil {
		t.Fatal(err)
	}
}

// TestPavilionShots saves the pages of 一亭候友 with the draft's own sample at
// the draft's sizes, the mist and the arrival at rest as in the draft's pictures.
func TestPavilionShots(t *testing.T) {
	if os.Getenv("PAVILION_SHOTS") == "" {
		t.Skip("PAVILION_SHOTS is not set")
	}
	me := &protocol.Me{ID: "u1", Number: "XJ10826", Name: "小橘", Avatar: ptr("f")}
	other := protocol.Player{ID: "u2", Name: "松风", Avatar: ptr("m")}
	aRoom := func(g *protocol.RoomGuest, code string) *protocol.Room {
		return &protocol.Room{Code: code, Phase: protocol.PhaseWaiting, Host: protocol.RoomHost{Player: protocol.Player{ID: me.ID, Name: me.Name, Avatar: me.Avatar}, Online: true},
			Guest: g, Settings: protocol.RoomSettings{Game: "xiangqi", HostSide: "red", BaseMs: 600000}}
	}
	ready := &protocol.RoomGuest{Player: other, Online: true, Ready: true}
	long := protocol.Player{ID: "u2", Name: "春风又绿江南岸Player20261227", Avatar: ptr("m")}
	// This account as the guest of a host with a long nickname who plays Black.
	asGuest := func(isReady bool, code string) room.Snapshot {
		r := aRoom(&protocol.RoomGuest{Player: protocol.Player{ID: me.ID, Name: "明月松间照Guest2026", Avatar: me.Avatar}, Online: true, Ready: isReady}, code)
		r.Host.Player, r.Settings.HostSide = long, "black"
		return room.Snapshot{Room: r}
	}
	for _, z := range pavilionSizes {
		for name, waited := range map[string]time.Duration{"match": 12, "matchWide": 24, "matchLong": 65, "matchCancel": 12, "matchFound": 12, "matchFoundLong": 12} {
			f, a, tt := start(t)
			tt.SetReduceMotion(true)
			if strings.HasPrefix(name, "matchFound") {
				found := page.MatchFound{Opponent: other, Red: true}
				if name == "matchFoundLong" {
					found = page.MatchFound{Opponent: long}
				}
				var at time.Time // three seconds from the picture
				a.env.Found = func() *page.MatchFound {
					if at.IsZero() {
						at = a.window.Now().Add(3 * time.Second)
					}
					found.StartAt = at
					return &found
				}
			}
			publish(f, tt, account.Snapshot{State: account.SignedIn, Me: me})
			f.l.Snapshot(modes)
			notify(f, tt, core.Navigate{To: core.PageHome})
			notify(f, tt, core.Navigate{To: core.PageMode, Arg: "xiangqi/rated"})
			sized(tt, z)
			s := match.Snapshot{State: match.Queued, Game: "xiangqi", Mode: "rated", Since: a.window.Now().Add(-waited * time.Second)}
			if name == "matchCancel" {
				s.State = match.Cancelling
			}
			sendMatch(f, tt, s)
			tt.Frame()
			shot(t, tt, name, z)
		}
		for name, s := range map[string]room.Snapshot{
			"room":           {Room: aRoom(nil, "5821047"), Host: true},
			"roomParty":      {Room: aRoom(ready, "5821047"), Host: true},
			"wifiRoom":       {Room: aRoom(nil, lan.RoomCode), Host: true},
			"wifiReady":      {Room: aRoom(ready, lan.RoomCode), Host: true},
			"roomGuestLong":  asGuest(false, "5821047"),
			"roomGuestReady": asGuest(true, "5821047"),
			"wifiGuestLong":  asGuest(true, lan.RoomCode),
			"friends":        {},
			"wifiTab":        {},
		} {
			f, _, tt := start(t)
			tt.SetReduceMotion(true)
			publish(f, tt, account.Snapshot{State: account.SignedIn, Me: me})
			send(f, tt, friendTimes)
			send(f, tt, core.Nearby{Can: true})
			notify(f, tt, core.Navigate{To: core.PageHome})
			notify(f, tt, core.Navigate{To: core.PageFriend})
			if name == "wifiTab" {
				click(t, tt, "Wi-Fi 对战")
			}
			if s.Room != nil {
				send(f, tt, s)
				send(f, tt, core.Wifi{Active: s.Room.Code == lan.RoomCode})
				notify(f, tt, core.Navigate{To: core.PageRoom, Arg: s.Room.Code})
			}
			sized(tt, z)
			shot(t, tt, name, z)
		}
	}
}

// windowsOf are the draft's windows with the widths between them, the two
// heights on either side of a low window, and a few on the way of a resize.
func windowsOf() [][4]float32 {
	all := append([][4]float32{}, pavilionSizes...)
	for _, z := range [][4]float32{{340, 599, 20, 0}, {340, 600, 20, 0}, {375, 700, 44, 34}, {402, 780, 50, 30}} {
		all = append(all, z)
	}
	for w := float32(320); w <= 430; w += 22 { // a window dragged larger
		all = append(all, [4]float32{w, 548 + (w-320)*2.6, 24, 20})
	}
	return all
}

// inWindow fails for any text that is not whole in the page between the bars.
func inWindow(t *testing.T, tt *ui.Tester, z [4]float32, where string) {
	t.Helper()
	for _, name := range tt.Texts() {
		if r, ok := tt.Find(name); ok && (r.X < -0.5 || r.X+r.W > z[0]+0.5 || r.Y < z[2]-0.5 || r.Y+r.H > z[1]+z[2]+0.5) {
			t.Errorf("%s: %q at %v is out of the page", where, name, r)
		}
	}
}

// below fails unless each text is under the one before it, none over another.
func below(t *testing.T, tt *ui.Tester, where string, texts ...string) {
	t.Helper()
	end := float32(0)
	for _, name := range texts {
		r, ok := tt.Find(name)
		if !ok {
			t.Errorf("%s: no %q; the window shows %q", where, name, tt.Texts())
			return
		}
		if r.Y < end-0.5 {
			t.Errorf("%s: %q at %v starts over the end of the text before it, %v", where, name, r, end)
		}
		end = r.Y + r.H
	}
}

// natural is how wide words are on one line in a style, by the font's own
// measures: what a text needs to show whole.
func natural(words string, step theme.TextStyle, more ...s.Attr) float32 {
	return ui.ShapeText(words, s.Of(component.TextStyle(step), s.Of(more...), s.NoWrap(true)), 0).Width
}

// meet reports whether two boxes share any room.
func meet(a, b ui.Rect) bool {
	return a.X < b.X+b.W && b.X < a.X+a.W && a.Y < b.Y+b.H && b.Y < a.Y+a.H
}

// boxOf is the box of a text the window must show; the test ends without it.
func boxOf(t *testing.T, tt *ui.Tester, where, text string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(text)
	if !ok {
		t.Fatalf("%s: no %q; the window shows %q", where, text, tt.Texts())
	}
	return r
}

// wholeTitle fails when the page's title has less room than its words need.
func wholeTitle(t *testing.T, tt *ui.Tester, where, title string) {
	t.Helper()
	r := boxOf(t, tt, where, title)
	if need := natural(title, theme.Title18, s.LetterSpacing(1)); r.W+0.5 < need {
		t.Errorf("%s: the title %q is cut: %v wide, it needs %v", where, title, r.W, need)
	}
}

// wholeVerse fails unless the saying shows whole, inside the page's margins
// and clear of these boxes.
func wholeVerse(t *testing.T, tt *ui.Tester, z [4]float32, where, saying string, clear ...ui.Rect) ui.Rect {
	t.Helper()
	r := boxOf(t, tt, where, saying)
	// Drawn at its own width, never cut: at the smallest size it is set in it still needs less.
	latin := saying[0] < 0x80
	least := natural(saying, theme.Kai16, s.FontSize(theme.VerseLeast), s.LetterSpacing(theme.VerseTracking))
	if latin {
		least = natural(saying, theme.VerseLatin, s.FontSize(theme.VerseLeast), s.LetterSpacing(theme.VerseTrackingLatin))
	}
	if r.W+0.5 < least {
		t.Errorf("%s: the saying is cut: %v wide, it needs %v at its smallest", where, r.W, least)
	}
	if r.X < 12-0.5 || r.X+r.W > z[0]-12+0.5 {
		t.Errorf("%s: the saying at %v reaches the page's sides", where, r)
	}
	for _, c := range clear {
		if meet(r, c) {
			t.Errorf("%s: the saying at %v is over %v", where, r, c)
		}
	}
	return r
}

var matchTexts = map[string]map[string]string{
	"zh-Hans": {"redBefore": "我方执红 ·\u00a0", "redAfter": "执黑", "blackBefore": "我方执黑 ·\u00a0", "blackAfter": "执红", "title": "匹配对手", "search": "正在寻找对手", "wide": "正在扩大匹配范围", "wideNote": "继续为你寻找合适的棋友", "long": "等待时间较长", "longNote": "仍在寻找对手", "bot": "改为人机对战 ›",
		"cancelling": "正在取消匹配…", "cancel": "取消匹配", "off": "取消中…", "found": "匹配成功", "say": "观棋不语，落子无悔", "sayFound": "棋逢对手，乐在其中", "start": "3 秒后开局"},
	"en": {"redBefore": "You play Red ·\u00a0", "redAfter": "\u00a0plays Black", "blackBefore": "You play Black ·\u00a0", "blackAfter": "\u00a0plays Red", "title": "Matchmaking", "search": "Looking for an opponent", "wide": "Widening the search", "wideNote": "Still looking for a good match", "long": "This is taking a while", "longNote": "Still looking for an opponent", "bot": "Play the computer ›",
		"cancelling": "Cancelling the search…", "cancel": "Cancel", "off": "Cancelling…", "found": "Match found", "say": "Watch in silence, move without regret", "sayFound": "A good match is its own reward", "start": "Starts in 3 s"},
	"zh-Hant": {"redBefore": "我方執紅 ·\u00a0", "redAfter": "執黑", "blackBefore": "我方執黑 ·\u00a0", "blackAfter": "執紅", "title": "匹配對手", "search": "正在尋找對手", "wide": "正在擴大匹配範圍", "wideNote": "繼續為你尋找合適的棋友", "long": "等待時間較長", "longNote": "仍在尋找對手", "bot": "改為人機對戰 ›",
		"cancelling": "正在取消匹配…", "cancel": "取消匹配", "off": "取消中…", "found": "匹配成功", "say": "觀棋不語，落子無悔", "sayFound": "棋逢對手，樂在其中", "start": "3 秒後開局"},
}

// Matching is whole in every window, in each of the four modes, each state and
// each language: its lines stand one under another over the saying and the
// key, nothing leaves the page, and the key ends over the bar at the bottom.
func TestMatchLayout(t *testing.T) {
	long := protocol.Player{ID: "u2", Name: "春风又绿江南岸Player20261227"}
	for _, arg := range []string{"xiangqi/rated", "xiangqi/free", "jieqi/rated", "jieqi/free"} {
		game, mode, _ := strings.Cut(arg, "/")
		for _, state := range []string{"search", "wide", "long", "cancelling", "found"} {
			f, a, tt := start(t)
			tt.SetReduceMotion(true)
			var at time.Time
			if state == "found" {
				a.env.Found = func() *page.MatchFound {
					if at.IsZero() {
						at = a.window.Now().Add(3 * time.Second)
					}
					return &page.MatchFound{Opponent: long, Red: game == "xiangqi", StartAt: at}
				}
			}
			publish(f, tt, account.Snapshot{State: account.SignedIn, Me: newMe})
			f.l.Snapshot(modes)
			notify(f, tt, core.Navigate{To: core.PageHome})
			notify(f, tt, core.Navigate{To: core.PageMode, Arg: arg})
			for lang, say := range matchTexts {
				tt.SetLocale(lang)
				for _, z := range windowsOf() {
					sized(tt, z)
					at = time.Time{}
					waited := map[string]time.Duration{"wide": 24, "long": 65}[state] * time.Second
					s := match.Snapshot{State: match.Queued, Game: game, Mode: mode, Since: a.window.Now().Add(-waited)}
					if state == "cancelling" {
						s.State = match.Cancelling
					}
					sendMatch(f, tt, s)
					tt.Frame()
					where := fmt.Sprintf("%s, %s, %s, %v", arg, state, lang, z)
					inWindow(t, tt, z, where)
					lines := []string{say["title"]}
					switch state {
					case "found":
						lines = append(lines, say["found"], say["sayFound"], say["start"])
					case "wide":
						lines = append(lines, say["wide"], say["wideNote"], say["say"], say["cancel"])
					case "long":
						note := say["bot"]
						if game == "jieqi" {
							note = say["longNote"]
						}
						lines = append(lines, say["long"], note, say["say"], say["cancel"])
					case "cancelling":
						lines = append(lines, say["cancelling"], say["say"], say["off"])
					default:
						lines = append(lines, say["search"], say["say"], say["cancel"])
					}
					below(t, tt, where, lines...)
					wholeTitle(t, tt, where, say["title"])
					// The key is 44 high around its text and ends over the bar at the bottom.
					key := boxOf(t, tt, where, lines[len(lines)-1])
					if key.Y+key.H/2+22 > z[1]+z[2]+0.5 {
						t.Errorf("%s: the key at %v ends under the page", where, key)
					}
					saying := say["say"]
					if state == "found" {
						saying = say["sayFound"]
					}
					wholeVerse(t, tt, z, where, saying, ui.Rect{X: 0, Y: key.Y + key.H/2 - 22, W: z[0], H: 44})
					if state == "found" {
						wantNoText(t, tt, say["cancel"])
						// The two avatars with their rings, as the page places them, and the seals on them.
						w := z[0]
						gap, r := min(w*0.329, 148), min(26, w*0.064)
						sealOf := func(mark string) ui.Rect {
							m := boxOf(t, tt, where, mark)
							return ui.Rect{X: m.X + m.W/2 - 10.5, Y: m.Y + m.H/2 - 10.5, W: 21, H: 21}
						}
						mine, theirs := "blackBefore", "blackAfter"
						seals := []ui.Rect{sealOf(map[string]string{"zh-Hans": "黑", "zh-Hant": "黑", "en": "B"}[lang]), sealOf(map[string]string{"zh-Hans": "红", "zh-Hant": "紅", "en": "R"}[lang])}
						if game == "xiangqi" {
							mine, theirs = "redBefore", "redAfter"
							seals[0], seals[1] = seals[1], seals[0]
						}
						// A seal stands at 0.81 r right of and 0.72 r under its avatar's middle.
						taken := append([]ui.Rect{}, seals...)
						for i, sign := range []float32{-1, 1} {
							cy := seals[i].Y + 10.5 - 0.72*r
							taken = append(taken, ui.Rect{X: w/2 + sign*gap - r - 3.5, Y: cy - r - 3.5, W: 2*r + 7, H: 2*r + 7})
						}
						if d := seals[0].X + 10.5 - (w/2 - gap + 0.81*r); d < -1 || d > 1 {
							t.Fatalf("%s: this account's seal is %v from where the avatar has it", where, d)
						}
						// The words about the sides are whole; only the nickname between them is cut.
						before, name, after := boxOf(t, tt, where, say[mine]), boxOf(t, tt, where, long.Name), boxOf(t, tt, where, say[theirs])
						for words, box := range map[string]ui.Rect{say[mine]: before, say[theirs]: after} {
							if need := natural(words, theme.Text14); box.W+0.5 < need {
								t.Errorf("%s: %q is cut: %v wide, it needs %v", where, words, box.W, need)
							}
						}
						if before.X+before.W > name.X+0.5 || name.X+name.W > after.X+0.5 || name.W < 28 {
							t.Errorf("%s: the sides' line is %v, %v, %v", where, before, name, after)
						}
						// In the narrowest window the nickname is cut, or the case tests nothing.
						if need := natural(long.Name, theme.Text14); z[0] == 320 && name.W >= need {
							t.Fatalf("%s: the nickname is not cut (%v of %v)", where, name.W, need)
						}
						title := boxOf(t, tt, where, say["found"])
						if need := natural(say["found"], theme.Title18); title.W+0.5 < need {
							t.Errorf("%s: %q is cut: %v wide, it needs %v", where, say["found"], title.W, need)
						}
						for _, box := range taken {
							for what, words := range map[string]ui.Rect{"the title": title, "the words before the nickname": before, "the nickname": name, "the words after it": after} {
								if meet(words, box) {
									t.Errorf("%s: %s at %v is over an avatar or its seal at %v", where, what, words, box)
								}
							}
						}
					}
				}
			}
		}
	}
}

// The wait goes through its stages with the time waited, which the server
// does not tell: searching, a wider search from 20 s, a long wait from 60 s.
// Only a long wait in xiangqi offers a game against the computer.
func TestMatchStages(t *testing.T) {
	for _, game := range []string{"xiangqi", "jieqi"} {
		f, a, tt := openMode(t, newMe, game+"/free")
		sendMatch(f, tt, match.Snapshot{State: match.Queued, Game: game, Mode: "free", Since: a.window.Now()})
		wantOrder(t, tt, "匹配对手", "00:00", "正在寻找对手", "观棋不语，落子无悔", "取消匹配")
		wantNoText(t, tt, "VS", "正在扩大匹配范围", "改为人机对战 ›", "棋友123456")
		tt.Advance(19 * time.Second)
		wantText(t, tt, "正在寻找对手")
		tt.Advance(2 * time.Second)
		wantOrder(t, tt, "正在扩大匹配范围", "继续为你寻找合适的棋友", "取消匹配")
		tt.Advance(40 * time.Second)
		wantText(t, tt, "等待时间较长")
		wantNoText(t, tt, "继续为你寻找合适的棋友")
		if game == "jieqi" {
			wantText(t, tt, "仍在寻找对手")
			wantNoText(t, tt, "改为人机对战 ›")
		} else {
			wantText(t, tt, "改为人机对战 ›")
		}
		if !tt.HasText("01:01") && !tt.HasText("01:02") {
			t.Errorf("%s: the time waited is not 01:01; the window shows %q", game, tt.Texts())
		}
		wantClean(t, tt)
	}
}

// longWait opens xiangqi free matching a minute into its wait.
func longWait(t *testing.T) (*fakeCore, *App, *ui.Tester, match.Snapshot) {
	t.Helper()
	f, a, tt := openMode(t, newMe, "xiangqi/free")
	s := match.Snapshot{State: match.Queued, Game: "xiangqi", Mode: "free", Since: a.window.Now().Add(-61 * time.Second)}
	sendMatch(f, tt, s)
	f.calls = nil
	return f, a, tt, s
}

// sheetOpen reports whether the settings of a game against the computer show.
func sheetOpen(tt *ui.Tester) bool { return tt.HasText("随机") }

// 改为人机对战 cancels first; the settings of a game against the computer open
// once the core says this cancel took the account out of the queue
// (match.Snapshot.Left), and not before. While the cancel is on its way there
// is nothing to press again.
func TestMatchToComputer(t *testing.T) {
	f, a, tt, s := longWait(t)
	click(t, tt, "改为人机对战 ›")
	wantCalls(t, f, "cancel match")
	wantNoText(t, tt, "随机") // the settings are not open yet
	s.State = match.Cancelling
	sendMatch(f, tt, s)
	wantNoText(t, tt, "改为人机对战 ›", "随机")
	f.calls = nil
	click(t, tt, "取消中…")
	wantCalls(t, f)

	sendMatch(f, tt, match.Snapshot{Left: 1})
	tt.Advance(time.Second)
	wantPath(t, a, "/mode/xiangqi/free")
	wantText(t, tt, "随机")
	wantText(t, tt, "开始匹配")
	wantClean(t, tt)

	// The settings shut, the next wait cancelled the plain way opens nothing.
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	s.State, s.Left = match.Queued, 1
	sendMatch(f, tt, s)
	click(t, tt, "取消匹配")
	s.State = match.Cancelling
	sendMatch(f, tt, s)
	sendMatch(f, tt, match.Snapshot{Left: 2})
	tt.Advance(time.Second)
	if sheetOpen(tt) {
		t.Error("a plain cancel opened the settings")
	}
}

// Tapped fast and often, 改为人机对战 cancels once and opens the settings once.
func TestMatchToComputerTappedTwice(t *testing.T) {
	f, _, tt, s := longWait(t)
	at, ok := tt.Find("改为人机对战 ›")
	if !ok {
		t.Fatal("no 改为人机对战")
	}
	for range 3 {
		tt.ClickAt(ui.Point{X: at.X + at.W/2, Y: at.Y + at.H/2}) // no frame between: the core has not answered
	}
	tt.Frame()
	s.State = match.Cancelling
	sendMatch(f, tt, s)
	tt.ClickAt(ui.Point{X: at.X + at.W/2, Y: at.Y + at.H/2}) // where the key was
	tt.Frame()
	// The core drops every cancel but the first (match.Cancel, tested there);
	// here nothing is sent once the page shows the cancel under way.
	if n := len(f.calls); n < 1 || n > 3 || f.calls[0] != "cancel match" {
		t.Errorf("calls %q", f.calls)
	}
	sendMatch(f, tt, match.Snapshot{Left: 1})
	tt.Advance(time.Second)
	n := 0
	for _, text := range tt.Texts() {
		if text == "随机" {
			n++
		}
	}
	if n != 1 {
		t.Errorf("%d settings open; the window shows %q", n, tt.Texts())
	}
}

// Every end of the wait but a confirmed cancel drops the wish: the settings
// do not open then, nor later when the page is seen again. Each case replays
// the snapshots the core publishes for it (core.TestMatchLeftThroughTheCore).
func TestMatchToComputerOnlyAfterAConfirmedCancel(t *testing.T) {
	type step struct {
		state match.State
		left  int
	}
	const idle, queued, cancelling = match.Idle, match.Queued, match.Cancelling
	for _, c := range []struct {
		name  string
		steps []step
		game  bool // a game starts at the end
		then  func(f *fakeCore, a *App, tt *ui.Tester)
	}{
		{name: "game-start before the cancel's answer", steps: []step{{cancelling, 0}, {idle, 0}}, game: true},
		{name: "already-in-game before game-start", steps: []step{{cancelling, 0}, {queued, 0}, {idle, 0}}, game: true},
		{name: "the connection lost while cancelling", steps: []step{{cancelling, 0}, {idle, 0}}},
		{name: "the cancel refused: still queued", steps: []step{{cancelling, 0}, {queued, 0}}},
		{name: "the cancel refused: not queued", steps: []step{{cancelling, 0}, {idle, 0}}},
		{name: "signed out while cancelling", steps: []step{{cancelling, 0}, {idle, 0}}, then: func(f *fakeCore, a *App, tt *ui.Tester) {
			publish(f, tt, account.Snapshot{State: account.SignedOut})
			tt.Advance(time.Second)
			publish(f, tt, account.Snapshot{State: account.SignedIn, Me: newMe})
			notify(f, tt, core.Navigate{To: core.PageHome})
			notify(f, tt, core.Navigate{To: core.PageMode, Arg: "xiangqi/free"})
		}},
		{name: "the cancel owed, answered after the handshake", steps: []step{{cancelling, 0}, {idle, 0}}, then: func(f *fakeCore, a *App, tt *ui.Tester) {
			// Nothing is published when the owed cancel is answered; the link coming back changes nothing.
			send(f, tt, core.Link{Down: true})
			tt.Advance(3 * time.Second)
			send(f, tt, core.Link{})
		}},
		{name: "the wait ended before the cancel was taken", steps: []step{{idle, 0}}, game: true},
	} {
		f, a, tt, s := longWait(t)
		click(t, tt, "改为人机对战 ›")
		for _, st := range c.steps {
			next := match.Snapshot{Left: st.left}
			if st.state != idle {
				next = s
				next.State, next.Left = st.state, st.left
			}
			sendMatch(f, tt, next)
			if sheetOpen(tt) {
				t.Fatalf("%s: the settings opened at %+v", c.name, st)
			}
		}
		if c.game {
			// The game is played to its end, and the player comes back.
			game := onlineGame()
			publishOnline(f, tt, game)
			notify(f, tt, core.Navigate{To: core.PageGame, Arg: game.GameID})
			wantPath(t, a, "/game/"+game.GameID)
			if sheetOpen(tt) {
				t.Fatalf("%s: the settings opened over the game", c.name)
			}
			game.Over, game.Final = true, true
			game.Result = online.Result{Drawn: true, Reason: "draw-agreed"}
			publishOnline(f, tt, game)
			tt.Advance(2 * time.Second)
			back(t, a, tt, "/mode/xiangqi/free")
		}
		if c.then != nil {
			c.then(f, a, tt)
		}
		tt.Advance(2 * time.Second)
		if sheetOpen(tt) {
			t.Errorf("%s: the settings opened; the window shows %q", c.name, tt.Texts())
		}
		// Nor does a later cancel, confirmed, bring the old wish back.
		if last := c.steps[len(c.steps)-1]; last.state == queued || c.game || c.then == nil {
			s.State, s.Left = match.Queued, 0
			sendMatch(f, tt, s)
			s.State = match.Cancelling
			sendMatch(f, tt, s)
			sendMatch(f, tt, match.Snapshot{Left: 1})
			tt.Advance(time.Second)
			if sheetOpen(tt) {
				t.Errorf("%s: a later cancel opened the settings", c.name)
			}
		}
		wantClean(t, tt)
	}
}

// A confirmed cancel that arrives while the page is not seen opens nothing,
// then or when the page is seen again.
func TestMatchToComputerUnseen(t *testing.T) {
	f, a, tt, s := longWait(t)
	click(t, tt, "改为人机对战 ›")
	s.State = match.Cancelling
	sendMatch(f, tt, s)
	a.env.Open(core.PageSettings, "")
	tt.Advance(time.Second)
	sendMatch(f, tt, match.Snapshot{Left: 1})
	back(t, a, tt, "/mode/xiangqi/free")
	tt.Advance(time.Second)
	if sheetOpen(tt) {
		t.Error("the settings opened on a page that was left")
	}
	wantText(t, tt, "开始匹配")
}

// A game found opens at once: the server's clocks run from game-start, so the
// page holds nothing back, whatever the wait showed. 匹配成功 with its countdown
// shows only where a time to get ready is given, which the core never does.
func TestMatchFoundOpensAtOnce(t *testing.T) {
	f, a, tt, _ := longWait(t)
	wantNoText(t, tt, "匹配成功")
	sendMatch(f, tt, match.Snapshot{})
	f.l.Notify(core.Navigate{To: core.PageGame, Arg: "g1"})
	tt.Frame()
	wantPath(t, a, "/game/g1")
	if a.env.Found != nil {
		t.Error("the app shows a countdown before a game")
	}
}

// 匹配成功, shown alone: both players with their sides, no way to cancel, and
// the seconds to the time given, counted on the clock.
func TestMatchFoundCountdown(t *testing.T) {
	f, a, tt := start(t)
	at := a.window.Now().Add(10 * time.Second)
	a.env.Found = func() *page.MatchFound {
		return &page.MatchFound{Opponent: protocol.Player{ID: "u2", Name: "松风"}, StartAt: at}
	}
	publish(f, tt, account.Snapshot{State: account.SignedIn, Me: newMe})
	f.l.Snapshot(modes)
	notify(f, tt, core.Navigate{To: core.PageHome})
	notify(f, tt, core.Navigate{To: core.PageMode, Arg: "xiangqi/rated"})
	at = a.window.Now().Add(3 * time.Second)
	sendMatch(f, tt, match.Snapshot{State: match.Queued, Game: "xiangqi", Mode: "rated", Since: a.window.Now()})
	wantOrder(t, tt, "匹配成功", "我方执黑 ·\u00a0", "松风", "执红", "棋逢对手，乐在其中", "3 秒后开局")
	wantNoText(t, tt, "取消匹配", "正在寻找对手", "00:0")
	tt.Advance(1100 * time.Millisecond)
	wantText(t, tt, "2 秒后开局")
	tt.Advance(5 * time.Second)
	wantText(t, tt, "0 秒后开局")
}

// Matching wakes once a second for the time waited and paces the mist while
// it is seen, and wakes nothing behind another page, in a hidden window, or
// once the wait is over.
func TestMatchTimers(t *testing.T) {
	f, a, tt := openMode(t, newMe, "xiangqi/free")
	idle := tt.Timers()
	sendMatch(f, tt, match.Snapshot{State: match.Queued, Game: "xiangqi", Mode: "free", Since: a.window.Now()})
	tt.Advance(3 * time.Second)
	wantTimers(t, tt, "waiting", idle+2) // the second's tick, and the mist's next frame
	tt.SetWindowHidden(true)
	tt.Advance(time.Second)
	wantTimers(t, tt, "hidden", idle)
	tt.Advance(10 * time.Second)
	wantTimers(t, tt, "hidden for long", idle)
	tt.SetWindowHidden(false)
	tt.Advance(2 * time.Second)
	wantTimers(t, tt, "shown again", idle+2)
	if !tt.HasText("00:16") && !tt.HasText("00:17") {
		t.Errorf("the time waited did not catch up; the window shows %q", tt.Texts())
	}
	a.env.Open(core.PageSettings, "")
	tt.Advance(time.Second)
	wantPath(t, a, "/settings")
	wantTimers(t, tt, "behind the settings", idle)
	back(t, a, tt, "/mode/xiangqi/free")
	tt.Advance(time.Second)
	wantTimers(t, tt, "back", idle+2)
	// With less motion asked for, only the second's tick is left.
	tt.SetReduceMotion(true)
	tt.Advance(2 * time.Second)
	wantTimers(t, tt, "less motion", idle+1)
	sendMatch(f, tt, match.Snapshot{})
	tt.Advance(time.Second)
	wantTimers(t, tt, "the wait over", idle)
	wantClean(t, tt)
}

var roomTexts = map[string]map[string]string{
	"zh-Hans": {"stateReady": "已准备", "stateUnready": "未准备", "copy": "复制", "host": "房主", "isReady": "棋友 · 已准备", "unready": "棋友 · 未准备", "say": "棋逢对手，将遇良才", "wait": "等待好友加入", "share": "分享邀请", "invite": "邀请好友", "start": "开始对局", "ready": "准备", "cancel": "取消准备", "code": "房间号", "waitHost": "等待房主开始", "dissolve": "解散房间", "waitReady": "等待好友准备", "title": "好友房间", "wifiTitle": "Wi-Fi 房间", "edit": "修改设置"},
	"en":      {"stateReady": "Ready", "stateUnready": "Not ready", "copy": "Copy", "host": "Host", "isReady": "Friend · Ready", "unready": "Friend · Not ready", "say": "A worthy opponent makes a fine game", "wait": "Waiting for a friend", "share": "Share the invite", "invite": "Invite a friend", "start": "Start", "ready": "Ready", "cancel": "Not ready", "code": "Room no.", "waitHost": "Waiting for the host to start", "waitReady": "Waiting for your friend to get ready", "title": "Friend room", "wifiTitle": "Wi-Fi room", "edit": "Settings", "dissolve": "Close"},
	"zh-Hant": {"stateReady": "已準備", "stateUnready": "未準備", "copy": "複製", "host": "房主", "isReady": "棋友 · 已準備", "unready": "棋友 · 未準備", "say": "棋逢對手，將遇良才", "wait": "等待好友加入", "share": "分享邀請", "invite": "邀請好友", "start": "開始對局", "ready": "準備", "cancel": "取消準備", "code": "房間號", "waitHost": "等待房主開始", "dissolve": "解散房間", "waitReady": "等待好友準備", "title": "好友房間", "wifiTitle": "Wi-Fi 房間", "edit": "修改設定"},
}

// A room page is whole in every window, in each language and each state of an
// online and of a Wi-Fi room: nothing leaves the page or lies over another
// thing, a long nickname stays in its half, and the saying and the main key
// are where they are in every state of the room.
func TestRoomLayout(t *testing.T) {
	long := roomGuest
	long.Player.Name, long.Ready = "春风又绿江南岸Player20261227", true
	mixed := roomGuest
	mixed.Player.Name = "Ann小橘の棋123"
	random := func(s room.Snapshot) room.Snapshot { s.Room.Settings.HostSide = "random"; return s }
	jieqi := func(s room.Snapshot) room.Snapshot {
		s.Room.Settings.Game, s.Room.Settings.Handicap = "jieqi", nil
		return s
	}
	type place struct{ say, key ui.Rect }
	for _, wifi := range []bool{false, true} {
		of := func(g *protocol.RoomGuest, host bool) room.Snapshot {
			if wifi {
				return wifiRoom(g, host)
			}
			return room.Snapshot{Room: aRoom(g), Host: host}
		}
		fixed := map[string]place{} // by language and window
		for _, c := range []struct {
			name string
			snap room.Snapshot
			key  string
		}{
			{"host waiting", of(nil, true), "start"},
			{"host with a guest", of(&mixed, true), "start"},
			{"host with a guest ready", of(&long, true), "start"},
			{"guest", of(&mixed, false), "ready"},
			{"guest ready", of(&long, false), "cancel"},
			{"random sides", random(of(&long, true)), "start"},
			{"jieqi", jieqi(of(&long, false)), "cancel"},
		} {
			f, _, tt := openRoom(t, c.snap)
			tt.SetReduceMotion(true)
			send(f, tt, core.Wifi{Active: wifi})
			send(f, tt, core.Nearby{Can: true})
			for lang, say := range roomTexts {
				tt.SetLocale(lang)
				for _, z := range windowsOf() {
					sized(tt, z)
					where := fmt.Sprintf("wifi %v, %s, %s, %v", wifi, c.name, lang, z)
					inWindow(t, tt, z, where)
					at := func(what string) ui.Rect {
						r, ok := tt.Find(say[what])
						if !ok {
							t.Fatalf("%s: no %q; the window shows %q", where, say[what], tt.Texts())
						}
						return r
					}
					saying, key := at("say"), at(c.key)
					lines := []string{}
					if !wifi {
						lines = append(lines, say["code"])
					}
					if c.snap.Room.Guest == nil {
						second := say["share"]
						if wifi {
							second = say["invite"]
						}
						lines = append(lines, say["wait"], say["say"], second, say[c.key])
					} else {
						// The two seated are side by side: the nickname and the role of each, over the saying.
						lines = append(lines, c.snap.Room.Host.Player.Name, say["say"])
						if c.key == "cancel" {
							lines = append(lines, say["waitHost"])
						}
						if g := c.snap.Room.Guest; c.snap.Host && !g.Ready {
							lines = append(lines, say["waitReady"])
						}
						lines = append(lines, say[c.key])
						wantNoText(t, tt, say["wait"], say["share"], say["invite"])
					}
					header(t, tt, where, z, say, c.snap.Host, wifi)
					below(t, tt, where, lines...)
					if key.Y+key.H/2+22 > z[1]+z[2]+0.5 {
						t.Errorf("%s: the key at %v ends under the page", where, key)
					}
					// The saying and the main key stay where the first state had them,
					// on the host's page and on the guest's.
					id := fmt.Sprint(lang, z)
					now := place{saying, ui.Rect{Y: key.Y + key.H/2}}
					if was, ok := fixed[id]; !ok {
						fixed[id] = now
					} else if was != now {
						t.Errorf("%s: the saying and the key at %v, in another state at %v", where, now, was)
					}
					if g := c.snap.Room.Guest; g != nil {
						// This account is on the left: its nickname ends before the middle, the other's before the margin.
						mine, theirs := c.snap.Room.Host.Player.Name, g.Player.Name
						if !c.snap.Host {
							mine, theirs = theirs, mine
						}
						if n, ok := tt.Find(mine); !ok || n.X+n.W > z[0]/2-6+0.5 {
							t.Errorf("%s: this account's nickname at %v, %v", where, n, ok)
						}
						if n, ok := tt.Find(theirs); !ok || n.X < z[0]/2+10 || n.X+n.W > z[0]-14+0.5 {
							t.Errorf("%s: the other's nickname at %v, %v", where, n, ok)
						}
					}
					// The title is whole.
					title := map[bool]map[string]string{
						false: {"zh-Hans": "好友房间", "zh-Hant": "好友房間", "en": "Friend room"},
						true:  {"zh-Hans": "Wi-Fi 房间", "zh-Hant": "Wi-Fi 房間", "en": "Wi-Fi room"},
					}[wifi][lang]
					wholeTitle(t, tt, where, title)
					// The saying is whole, in the margins, clear of the keys and of the
					// birds of the hills, which a room has to the right of it.
					w, u, bar := z[0], z[1], z[3]
					high := min(0.56*w, 0.247*u)
					birds := ui.Rect{X: (202 + 103) * w / 360, Y: z[2] + u - high + 5*(high+bar)/100, W: 35 * w / 360, H: 15 * (high + bar) / 100}
					keys := ui.Rect{X: 0, Y: z[2] + u - 60, W: w, H: 44}
					if c.snap.Room.Guest == nil {
						keys = ui.Rect{X: 0, Y: z[2] + u - 118, W: w, H: 102}
					}
					wholeVerse(t, tt, z, where, say["say"], birds, keys)
					if !wifi {
						// The room number: the label, the number and the button, each whole, none over another.
						label, number, copied := at("code"), boxOf(t, tt, where, c.snap.Room.Code), at("copy")
						// copied is the button's word; the button has 12 of padding on each side of it.
						if label.X+label.W+4 > number.X+0.5 || number.X+number.W+4 > copied.X-12+0.5 {
							t.Errorf("%s: the room number's parts meet: label %v, number %v, button %v", where, label, number, copied)
						}
						if need := natural(say["code"], theme.Text12); label.W+0.5 < need {
							t.Errorf("%s: the label is cut: %v wide, it needs %v", where, label.W, need)
						}
						// The number is never set smaller than 22 without spacing; it has the width of all its digits.
						if need := natural(c.snap.Room.Code, theme.Numeral30, s.FontSize(theme.RoomCodeLeast)); number.W+0.5 < need {
							t.Errorf("%s: the number is cut: %v wide, it needs %v at its smallest", where, number.W, need)
						}
						if need := natural(say["copy"], theme.Text14, s.FontWeight(s.Semibold), s.LetterSpacing(1)); copied.W+0.5 < need {
							t.Errorf("%s: the button's word is cut: %v wide, %q needs %v", where, copied.W, say["copy"], need)
						}
						if copied.X+copied.W+12 > w-12+0.5 || label.X < 12-0.5 {
							t.Errorf("%s: the room number's parts leave the plate: label %v, button %v", where, label, copied)
						}
					}
					if g := c.snap.Room.Guest; g != nil {
						// The role and the state of each seat show whole, in the seat's half;
						// the nickname over them is the only text that is cut.
						guestRole, state := say["unready"], say["stateUnready"]
						if g.Ready {
							guestRole, state = say["isReady"], say["stateReady"]
						}
						// Where the role and the state are wider than the seat even at 10, the
						// state shows alone: that, never a cut one.
						if !tt.HasExactText(guestRole) {
							if lang != "en" || z[0] > 345 {
								t.Errorf("%s: the seat shows %q without the role", where, state)
							}
							guestRole = state
						}
						mine, theirs := say["host"], guestRole
						if !c.snap.Host {
							mine, theirs = theirs, mine
						}
						for i, role := range []string{mine, theirs} {
							box := boxOf(t, tt, where, role)
							from, to := float32(12), w/2-6
							if i == 1 {
								from, to = w/2+10, w-12
							}
							if box.X < from-0.5 || box.X+box.W > to+0.5 {
								t.Errorf("%s: %q at %v leaves its seat, %v to %v", where, role, box, from, to)
							}
							// Set no smaller than 10, at which it still needs less than it has.
							if need := natural(role, theme.Text12, s.FontSize(theme.RoleLeast)); box.W+0.5 < need {
								t.Errorf("%s: %q is cut: %v wide, it needs %v at its smallest", where, role, box.W, need)
							}
							if box.H < 10 {
								t.Errorf("%s: %q is %v high", where, role, box.H)
							}
						}
					}
					// Nothing scrolls.
					tt.Scroll(ui.Point{X: z[0] / 2, Y: z[2] + z[1]/2}, 0, 200)
					tt.Advance(time.Second)
					if after := at("say"); after != saying {
						t.Errorf("%s: the page scrolls by %v", where, saying.Y-after.Y)
					}
				}
			}
		}
	}
}

// showsExactly reports whether the window shows a text that is exactly one of these.
func showsExactly(tt *ui.Tester, texts ...string) bool {
	for _, name := range tt.Texts() {
		if slices.Contains(texts, name) {
			return true
		}
	}
	return false
}

// A room goes from one who waits to two seated and back: the guest sits down,
// gets ready, takes it back, leaves and comes again. The seals of the sides show
// only in xiangqi with the host's side chosen.
func TestRoomSeats(t *testing.T) {
	for _, wifi := range []bool{false, true} {
		of := func(g *protocol.RoomGuest) room.Snapshot {
			if wifi {
				return wifiRoom(g, true)
			}
			return room.Snapshot{Room: aRoom(g), Host: true}
		}
		f, _, tt := openRoom(t, of(nil))
		send(f, tt, core.Wifi{Active: wifi})
		send(f, tt, core.Nearby{Can: true})
		alone := func() {
			t.Helper()
			wantText(t, tt, "等待好友加入")
			wantNoText(t, tt, "松风", "棋友123456", "未准备", "已准备")
			if showsExactly(tt, "红", "黑", "VS") {
				t.Errorf("wifi %v: a seal with nobody seated; the window shows %q", wifi, tt.Texts())
			}
			click(t, tt, "开始对局")
			wantCalls(t, f)
		}
		alone()
		g := roomGuest
		send(f, tt, of(&g))
		wantOrder(t, tt, "黑", "棋友123456", "房主", "红", "松风", "棋友 · 未准备", "开始对局")
		wantNoText(t, tt, "等待好友加入", "房主 · ")
		click(t, tt, "开始对局")
		wantCalls(t, f) // the server starts a room only with its guest ready
		g.Ready = true
		send(f, tt, of(&g))
		wantText(t, tt, "棋友 · 已准备")
		click(t, tt, "开始对局")
		wantCalls(t, f, "start room")
		f.calls = nil
		g.Ready = false
		send(f, tt, of(&g))
		wantOrder(t, tt, "棋友123456", "松风", "棋友 · 未准备")
		send(f, tt, of(nil))
		tt.Advance(time.Second)
		alone()
		send(f, tt, of(&g))
		wantOrder(t, tt, "棋友123456", "松风", "棋友 · 未准备")

		for name, change := range map[string]func(*protocol.RoomSettings){
			"random": func(s *protocol.RoomSettings) { s.HostSide = "random" },
			"jieqi":  func(s *protocol.RoomSettings) { s.Game, s.Handicap = "jieqi", nil },
		} {
			s := of(&g)
			change(&s.Room.Settings)
			send(f, tt, s)
			if showsExactly(tt, "红", "黑") {
				t.Errorf("wifi %v, %s: a seal of a side; the window shows %q", wifi, name, tt.Texts())
			}
		}
		wantClean(t, tt)
	}
}

// 分享邀请 of an online room hands the number to the system's share sheet, or
// copies it; where there is no sheet, sharing copies too.
func TestRoomShare(t *testing.T) {
	f, a, tt := start(t)
	var shared []string
	works := true
	a.env.Share = func(text string) bool { shared = append(shared, text); return works }
	publish(f, tt, account.Snapshot{State: account.SignedIn, Me: newMe})
	send(f, tt, friendTimes)
	notify(f, tt, core.Navigate{To: core.PageHome})
	notify(f, tt, core.Navigate{To: core.PageFriend})
	send(f, tt, room.Snapshot{Room: aRoom(nil), Host: true})
	notify(f, tt, core.Navigate{To: core.PageRoom, Arg: "1234567"})

	click(t, tt, "分享邀请")
	wantOrder(t, tt, "房间号 1234567", "分享给好友", "复制房间号")
	click(t, tt, "分享给好友")
	tt.Advance(time.Second)
	if len(shared) != 1 || !strings.Contains(shared[0], "1234567") {
		t.Errorf("shared %q", shared)
	}
	wantNoText(t, tt, "复制房间号")

	works = false
	click(t, tt, "分享邀请")
	click(t, tt, "分享给好友")
	if got := tt.Clipboard(); got != "1234567" {
		t.Errorf("clipboard %q", got)
	}
	wantText(t, tt, "房间号已复制")
	tt.Advance(time.Second)

	tt.SetClipboard("")
	click(t, tt, "分享邀请")
	click(t, tt, "复制房间号")
	if got := tt.Clipboard(); got != "1234567" {
		t.Errorf("clipboard %q", got)
	}
	// The sheet shuts when the friend sits down.
	click(t, tt, "分享邀请")
	g := roomGuest
	send(f, tt, room.Snapshot{Room: aRoom(&g), Host: true})
	tt.Advance(time.Second)
	wantNoText(t, tt, "复制房间号", "分享邀请")
}

// A room at rest wakes nothing and, the mist held still, asks for no frame.
func TestRoomSetsNoTimer(t *testing.T) {
	f, _, tt := start(t)
	idle := tt.Timers()
	tt.SetReduceMotion(true)
	publish(f, tt, account.Snapshot{State: account.SignedIn, Me: newMe})
	send(f, tt, friendTimes)
	notify(f, tt, core.Navigate{To: core.PageHome})
	notify(f, tt, core.Navigate{To: core.PageFriend})
	g := roomGuest
	send(f, tt, room.Snapshot{Room: aRoom(&g), Host: true})
	notify(f, tt, core.Navigate{To: core.PageRoom, Arg: "1234567"})
	tt.Advance(5 * time.Second)
	wantTimers(t, tt, "a room", idle)
	if tt.FrameRequested() {
		t.Error("a room at rest asks for frames")
	}
}

// The mist drifts while the room is seen, paced by a timer, and stands still
// in a hidden window and behind another page.
func TestPavilionMistStops(t *testing.T) {
	_, a, tt := openRoom(t, room.Snapshot{Room: aRoom(nil), Host: true})
	tt.Advance(time.Second)
	wantTimers(t, tt, "seen", 1)
	tt.SetWindowHidden(true)
	tt.Advance(time.Second)
	wantTimers(t, tt, "hidden", 0)
	tt.SetWindowHidden(false)
	tt.Advance(time.Second)
	wantTimers(t, tt, "seen again", 1)
	a.env.Open(core.PageSettings, "")
	tt.Advance(time.Second)
	wantTimers(t, tt, "behind another page", 0)
	if tt.FrameRequested() {
		t.Error("frames are asked for behind another page")
	}
}

// A frame of the drifting mist paints the mist alone: the sky, the pavilion,
// the hills and the page's texts are copied from the frame before, nothing is
// laid out, measured or shaped again, and no binding runs. (Counted once by
// hand, 2026-12-28: the two still layers draw 0 times in 2 s of mist.)
func TestPavilionMistPaintsItself(t *testing.T) {
	for name, open := range map[string]func() *ui.Tester{
		"a room": func() *ui.Tester {
			_, _, tt := openRoom(t, room.Snapshot{Room: aRoom(nil), Host: true})
			return tt
		},
		"matching": func() *ui.Tester {
			f, a, tt := openMode(t, newMe, "xiangqi/free")
			sendMatch(f, tt, match.Snapshot{State: match.Queued, Game: "xiangqi", Mode: "free", Since: a.window.Now()})
			return tt
		},
	} {
		tt := open()
		tt.Advance(1500 * time.Millisecond)
		before := tt.Stats()
		// 0.4 s, between two of matching's seconds: twelve frames of the mist at 30 a second.
		tt.Advance(400 * time.Millisecond)
		got := tt.Stats()
		frames := got.Frames - before.Frames
		if frames < 6 || frames > 14 {
			t.Errorf("%s: %d frames in 0.4 s, want about 12", name, frames)
		}
		// The mist and the ten boxes it is in, down from the window, paint anew;
		// what else they hold, the sky and the pavilion among it, is copied.
		if n := got.Painted - before.Painted; n > 10*frames {
			t.Errorf("%s: %d nodes painted in %d frames, want the mist and what holds it", name, n, frames)
		}
		if n := got.Reused - before.Reused; n < 2*frames {
			t.Errorf("%s: %d subtrees copied in %d frames: the still layers paint again", name, n, frames)
		}
		if got.Measured != before.Measured || got.Arranged != before.Arranged || got.Shaped != before.Shaped || got.Made != before.Made {
			t.Errorf("%s: the mist lays the page out again: %+v, before %+v", name, got, before)
		}
		if n := got.Bindings - before.Bindings; n > frames {
			t.Errorf("%s: %d bindings ran in %d frames", name, n, frames)
		}
		t.Logf("%s: %d frames, painted %d, reused %d, bindings %d", name, frames, got.Painted-before.Painted, got.Reused-before.Reused, got.Bindings-before.Bindings)
	}
}

// header checks a room's header: on the host's page 解散房间 in the back
// button's place and 修改设置 on the right, neither over the title, which is
// whole and in the window's middle; on the guest's page neither of the two.
func header(t *testing.T, tt *ui.Tester, where string, z [4]float32, say map[string]string, host, wifi bool) {
	t.Helper()
	name := say["title"]
	if wifi {
		name = say["wifiTitle"]
	}
	// The page is named by its title too: the title's own box is the smallest so named.
	var title ui.Rect
	for _, a := range tt.AccessAll() {
		if a.Name == name && (title.W == 0 || a.Bounds.W*a.Bounds.H < title.W*title.H) {
			title = a.Bounds
		}
	}
	if title.W == 0 || title.H > 44 {
		t.Errorf("%s: no title %q in the header: %v", where, name, title)
		return
	}
	if full := natural(name, theme.Title18, s.LetterSpacing(1)); title.W+0.5 < full {
		t.Errorf("%s: the title %q is cut: %v wide, it needs %v", where, name, title.W, full)
	}
	if mid := title.X + title.W/2; mid < z[0]/2-0.75 || mid > z[0]/2+0.75 {
		t.Errorf("%s: the title's middle is at %v, the window's at %v", where, mid, z[0]/2)
	}
	if !host {
		wantNoText(t, tt, say["dissolve"], say["edit"], say["waitReady"])
		return
	}
	out, _ := tt.Find(say["dissolve"])
	edit, _ := tt.Find(say["edit"])
	if out.W == 0 || edit.W == 0 || out.X+out.W > title.X-4 || title.X+title.W > edit.X-4 {
		t.Errorf("%s: the header has %q at %v, the title at %v, %q at %v", where, say["dissolve"], out, title, say["edit"], edit)
	}
	if out.Y < z[2]-0.5 || out.Y+out.H > z[2]+44.5 || out.X < 0 {
		t.Errorf("%s: %q at %v is out of the header", where, say["dissolve"], out)
	}
}
