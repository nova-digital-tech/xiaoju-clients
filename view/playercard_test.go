package view

import (
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core/chat"
	"github.com/nova-digital-tech/xiaoju-clients/core/online"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/core/settings"
)

var cardWindows = [][2]float32{{360, 700}, {640, 820}, {1280, 800}}

// cardShot saves the window as name.png in CARD_SHOTS, for a look by eye.
func cardShot(t *testing.T, tt *ui.Tester, name string) {
	dir := os.Getenv("CARD_SHOTS")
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

// cardGame is a rated game with the clocks running.
func cardGame() online.Snapshot {
	g := onlineGame()
	g.Mode = "rated"
	g.Players[rules.Black] = online.Player{ID: "u2", Name: "松风", Level: 8}
	g.Players[rules.Red].Level = 8
	return g
}

func openCard(t *testing.T, g online.Snapshot, look string, w, h float32) (*fakeCore, *ui.Tester) {
	t.Helper()
	f, _, tt := openOnline(t, g)
	publishSettings(f, tt, settings.Snapshot{Skin: look, Coordinates: true})
	tt.Resize(w, h)
	tt.Frame()
	publishChat(f, tt, chatOf(g))
	return f, tt
}

func cardOf(g online.Snapshot, id string, games int) chat.Snapshot {
	c := chatOf(g)
	p := &protocol.PublicProfile{ID: id}
	p.Ratings.Xiangqi = protocol.PublicRating{Games: games, Wins: games / 2, Draws: 9, Losses: games/2 - 9}
	p.Ratings.Jieqi = protocol.PublicRating{Games: 7, Wins: 4, Draws: 1, Losses: 2}
	c.Card = &chat.Card{ID: id, Profile: p}
	return c
}

func mustFind(t *testing.T, tt *ui.Tester, label string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(label)
	if !ok {
		t.Fatalf("no %q: %q", label, tt.Texts())
	}
	return r
}

func within(in, out ui.Rect) bool {
	return in.X >= out.X-0.5 && in.Y >= out.Y-0.5 && in.X+in.W <= out.X+out.W+0.5 && in.Y+in.H <= out.Y+out.H+0.5
}

func apart(a, b ui.Rect) bool {
	return a.X+a.W <= b.X+0.5 || b.X+b.W <= a.X+0.5 || a.Y+a.H <= b.Y+0.5 || b.Y+b.H <= a.Y+0.5
}

// The card in both skins and every layout: its draft size, in the middle of
// the window, or in the left column between the two plates, whose clocks stay
// in sight; the board does not move, and after it closes nor has a plate.
func TestPlayerCardPlace(t *testing.T) {
	for _, look := range []string{settings.SkinPavilion, settings.SkinChunxiao} {
		for _, size := range cardWindows {
			for _, id := range []string{"u2", "u1"} {
				g := cardGame()
				f, tt := openCard(t, g, look, size[0], size[1])
				name := strings.Join([]string{look, map[string]string{"u1": "me", "u2": "opp"}[id], map[float32]string{360: "phone", 640: "medium", 1280: "wide"}[size[0]]}, "-")
				if id == "u2" {
					cardShot(t, tt, look+"-game-"+map[float32]string{360: "phone", 640: "medium", 1280: "wide"}[size[0]])
				}
				them, me, board := mustFind(t, tt, "松风"), mustFind(t, tt, "小橘 轮到走棋"), mustFind(t, tt, "棋盘")
				publishChat(f, tt, cardOf(g, id, 86))
				cardShot(t, tt, name)
				card := mustFind(t, tt, "棋手资料")
				wide, spring := size[0] == 1280, look == settings.SkinChunxiao
				w, h := float32(288), float32(314)
				if wide {
					w = 244
					if spring {
						w, h = 260, 294
					}
				}
				if id == "u1" {
					h = 252
				}
				if wide && !spring {
					w = min(w, them.W) // the column is a little narrower
				}
				if d := card.W - w; d > 1 || d < -1 {
					t.Errorf("%s: %v wide, want %v", name, card.W, w)
				}
				if d := card.H - h; d > 1.5 || d < -1.5 {
					t.Errorf("%s: %v high, want %v", name, card.H, h)
				}
				if now := mustFind(t, tt, "棋盘"); now != board {
					t.Errorf("%s: the board moves from %v to %v", name, board, now)
				}
				if wide {
					if !apart(card, board) {
						t.Errorf("%s: the card %v is over the board %v", name, card, board)
					}
					for _, plate := range []string{"松风 资料", "小橘 资料"} {
						if r := mustFind(t, tt, plate); !apart(card, r) {
							t.Errorf("%s: the card %v is over %s %v", name, card, plate, r)
						}
					}
				} else if d := card.X + card.W/2 - size[0]/2; d > 1 || d < -1 {
					t.Errorf("%s: %v is not in the middle", name, card)
				}
				tt.Key(0, ui.KeyEscape)
				wantCall(t, f, "hide player")
				publishChat(f, tt, chatOf(g))
				if hasLabel(tt, "棋手资料") {
					t.Errorf("%s: Escape leaves the card", name)
				}
				if a, b := mustFind(t, tt, "松风"), mustFind(t, tt, "小橘 轮到走棋"); a != them || b != me {
					t.Errorf("%s: the plates come back at %v and %v, not %v and %v", name, a, b, them, me)
				}
				if u := tt.Untracked(); len(u) > 0 {
					t.Errorf("signals read untracked: %v", u)
				}
			}
		}
	}
}

// The avatar, the name and the rank are one button, at least 44 each way,
// beside the clock; it takes a key too, and has the focus again afterwards.
// A game against the computer has none.
func TestPlayerCardButton(t *testing.T) {
	for _, look := range []string{settings.SkinPavilion, settings.SkinChunxiao} {
		for _, size := range cardWindows {
			for _, name := range []string{"松风", "江南烟雨楼台中的小橘子棋手"} {
				g := cardGame()
				g.Players[rules.Black].Name = name
				f, tt := openCard(t, g, look, size[0], size[1])
				b, plate := mustFind(t, tt, name+" 资料"), mustFind(t, tt, name)
				if b.W < 44 || b.H < 44 || !within(b, plate) {
					t.Errorf("%s %v: the button %v in the plate %v", look, size, b, plate)
				}
				if clock := mustFind(t, tt, "10:00"); !apart(b, clock) {
					t.Errorf("%s %v: the button %v is over the clock %v", look, size, b, clock)
				}
				tt.ClickAt(ui.Point{X: b.X + b.W - 3, Y: b.Y + b.H/2})
				wantCall(t, f, "player u2")
				f.calls = nil
				if err := tt.Focus(name + " 资料"); err != nil {
					t.Fatal(err)
				}
				for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
					tt.Key(0, key)
					wantCall(t, f, "player u2")
					f.calls = nil
					publishChat(f, tt, cardOf(g, "u2", 86))
					tt.Key(0, ui.KeyEscape)
					publishChat(f, tt, chatOf(g))
					if !tt.Focused(name + " 资料") {
						t.Errorf("%s %v: the focus does not come back", look, size)
					}
				}
			}
		}
	}
	_, _, tt := openGame(t, userGame())
	if _, ok := tt.Find("黑方 · 入门"); !ok {
		t.Errorf("no plate in a game against the computer: %q", tt.Texts())
	}
	for _, text := range tt.Texts() {
		if strings.HasSuffix(text, " 资料") {
			t.Errorf("a game against the computer offers %q", text)
		}
	}
}

// A press outside the card closes it and does nothing else, wherever it is.
func TestPlayerCardPressOutside(t *testing.T) {
	for _, look := range []string{settings.SkinPavilion, settings.SkinChunxiao} {
		for _, size := range cardWindows {
			g := cardGame()
			f, tt := openCard(t, g, look, size[0], size[1])
			targets := []string{"棋盘", "松风 资料"}
			if size[0] == 1280 {
				targets = append(targets, "认输", "退出棋局", "设置", "好棋！")
			} else {
				targets = append(targets, "棋局菜单", "聊天")
			}
			for _, target := range targets {
				publishChat(f, tt, cardOf(g, "u2", 86))
				r, ok := tt.Find(target)
				if !ok {
					t.Fatalf("no %s: %q", target, tt.Texts())
				}
				at := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
				if target == "棋盘" {
					at = ui.Point{X: r.X + r.W - 14, Y: r.Y + r.H - 40}
				}
				f.calls = nil
				tt.ClickAt(at)
				tt.Advance(time.Second)
				if !slices.Equal(f.calls, []string{"hide player"}) {
					t.Errorf("%s %v: a press on %s under the card calls %q", look, size, target, f.calls)
				}
				publishChat(f, tt, chatOf(g))
				if hasLabel(tt, "棋手资料") {
					t.Errorf("%s %v: the card stays", look, size)
				}
			}
		}
	}
}

// What the card offers: blocking on every opponent's, reporting in a matched
// game only and once; blocking is the chat's own.
func TestPlayerCardRights(t *testing.T) {
	for _, size := range cardWindows {
		g := cardGame()
		g.Mode = "friend"
		f, tt := openCard(t, g, settings.SkinChunxiao, size[0], size[1])
		publishChat(f, tt, cardOf(g, "u2", 86))
		if tt.HasText("举报") {
			t.Errorf("%v: a friend can be reported", size)
		}
		card, mute := mustFind(t, tt, "棋手资料"), mustFind(t, tt, "屏蔽消息")
		if d := mute.X + mute.W/2 - card.X - card.W/2; d > 1 || d < -1 {
			t.Errorf("%v: blocking %v does not fill the row of %v", size, mute, card)
		}
		click(t, tt, "屏蔽消息")
		wantCall(t, f, "mute true")
		c := cardOf(g, "u2", 86)
		c.Muted = true
		publishChat(f, tt, c)
		if !tt.HasText("取消屏蔽") || !hasLabel(tt, "棋手资料") {
			t.Errorf("%v: blocked: %q", size, tt.Texts())
		}

		g.Mode = "rated"
		c = cardOf(g, "u2", 86)
		c.Reported = true
		publishChat(f, tt, c)
		f.calls = nil
		r := mustFind(t, tt, "已举报")
		tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
		tt.Advance(time.Second)
		if !hasLabel(tt, "棋手资料") || tt.HasText("举报原因") {
			t.Errorf("%v: a second report can be begun: %q", size, tt.Texts())
		}
	}
}

// The card stays with its player as the window and the skin change, the
// game's moves and clocks go on under it, and the game's end closes it.
func TestPlayerCardLasts(t *testing.T) {
	g := cardGame()
	g.Clock.Running = true
	f, tt := openCard(t, g, settings.SkinPavilion, 360, 700)
	publishChat(f, tt, cardOf(g, "u2", 86))
	f.calls = nil
	for _, look := range []string{settings.SkinChunxiao, settings.SkinPavilion} {
		publishSettings(f, tt, settings.Snapshot{Skin: look, Coordinates: true})
		for _, size := range append(cardWindows, [2]float32{360, 700}) {
			tt.Resize(size[0], size[1])
			tt.Frame()
			tt.Advance(time.Second)
			card := mustFind(t, tt, "棋手资料")
			if !tt.HasText("86") || !within(card, ui.Rect{W: size[0], H: size[1]}) {
				t.Errorf("%s %v: the card %v: %q", look, size, card, tt.Texts())
			}
		}
	}
	if len(f.calls) > 0 {
		t.Errorf("calls %q", f.calls)
	}
	if !strings.Contains(strings.Join(tt.Texts(), " "), " 9:4") { // the user's; the other side's stands at 10:00
		t.Errorf("the clock stands: %q", tt.Texts())
	}
	g.Over = true
	g.Result = online.Result{Winner: rules.Red, Reason: "resign"}
	publishOnline(f, tt, g)
	wantCall(t, f, "hide player")
	tt.Advance(time.Second)
	if hasLabel(tt, "棋手资料") {
		t.Error("the card outlasts the game")
	}
}

// Without the profile the counts are dashes; without a rank it says so; in
// 揭棋 the counts are those of 揭棋; the largest counts keep to their columns;
// a low window scrolls.
func TestPlayerCardStates(t *testing.T) {
	g := cardGame()
	g.Game, g.Players[rules.Black].Level = online.GameJieqi, 0
	f, tt := openCard(t, g, settings.SkinPavilion, 360, 700)
	c := chatOf(g)
	c.Card = &chat.Card{ID: "u2"}
	publishChat(f, tt, c)
	if !tt.HasText("–") || !tt.HasText("未定级") || slices.Contains(tt.Texts(), "0") {
		t.Errorf("not loaded: %q", tt.Texts())
	}
	publishChat(f, tt, cardOf(g, "u2", 86))
	if !tt.HasText("7") || tt.HasText("86") {
		t.Errorf("the counts of 揭棋: %q", tt.Texts())
	}

	for _, look := range []string{settings.SkinPavilion, settings.SkinChunxiao} {
		for _, lang := range []string{"zh-Hans", "zh-Hant", "en"} {
			for _, size := range append(cardWindows, [2]float32{320, 300}) {
				g := cardGame()
				g.Players[rules.Black].Name = "WWWWWWWWWWWWWWWWWWWW"
				f, _, tt := openOnline(t, g)
				tt.SetLocale(lang)
				publishSettings(f, tt, settings.Snapshot{Skin: look, Coordinates: true})
				tt.Resize(size[0], size[1])
				publishChat(f, tt, cardOf(g, "u2", 98764))
				cardShot(t, tt, strings.Join([]string{look, lang, map[float32]string{320: "low", 360: "phone", 640: "medium", 1280: "wide"}[size[0]]}, "-"))
				title := map[string]string{"zh-Hans": "棋手资料", "zh-Hant": "棋手資料", "en": "Player"}[lang]
				card := mustFind(t, tt, title)
				if !within(card, ui.Rect{W: size[0], H: size[1]}) {
					t.Errorf("%s %s %v: the card %v leaves the window", look, lang, size, card)
				}
				all, won := mustFind(t, tt, "98764"), mustFind(t, tt, "49382")
				if !apart(all, won) || all.X < card.X {
					t.Errorf("%s %s %v: the counts %v and %v in %v", look, lang, size, all, won, card)
				}
			}
		}
	}
}
