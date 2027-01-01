package view

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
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

// The card in both skins and every layout (visual spec 3.16). In an upright
// window it is a card of its own by the plate it opens from, pointing at the
// avatar, inside the window (C); in a wide one it is as wide as the plate and
// goes on from its edge, in the left column (B). The plates with their clocks
// and the board stay where they are, and the wide window's actions stay in
// sight.
func TestPlayerCardPlace(t *testing.T) {
	for _, look := range []string{settings.SkinPavilion, settings.SkinChunxiao} {
		for _, size := range cardWindows {
			for _, id := range []string{"u2", "u1"} {
				g := cardGame()
				f, tt := openCard(t, g, look, size[0], size[1])
				kind := map[float32]string{360: "phone", 640: "medium", 1280: "wide"}[size[0]]
				name := strings.Join([]string{look, map[string]string{"u1": "me", "u2": "opp"}[id], kind}, "-")
				if id == "u2" {
					cardShot(t, tt, look+"-game-"+kind)
				}
				them, me, board := mustFind(t, tt, "松风"), mustFind(t, tt, "小橘 轮到走棋"), mustFind(t, tt, "棋盘")
				clocks := len(findAll(tt, "10:00"))
				publishChat(f, tt, cardOf(g, id, 86))
				tt.Advance(time.Second)
				cardShot(t, tt, name)
				card := mustFind(t, tt, "棋手资料")
				wantText(t, tt, "象棋战绩")
				wide, mine := size[0] == 1280, id == "u1"
				plate := them
				if mine {
					plate = me
				}
				high := float32(168)
				if mine {
					high = 118
				}
				if wide {
					if d := card.W - plate.W; d > 1 || d < -1 {
						t.Errorf("%s: the card is %v wide, its plate %v", name, card.W, plate.W)
					}
					if d := card.X - plate.X; d > 1 || d < -1 {
						t.Errorf("%s: the card %v does not go on from its plate %v", name, card, plate)
					}
					gap := card.Y - (plate.Y + plate.H)
					if mine {
						gap = plate.Y - (card.Y + card.H)
					}
					if gap > 0.5 || gap < -2 {
						t.Errorf("%s: the card %v is %v from its plate %v", name, card, gap, plate)
					}
					if !apart(card, board) {
						t.Errorf("%s: the card %v is over the board %v", name, card, board)
					}
					for _, key := range []string{"求和", "认输"} {
						if r := mustFind(t, tt, key); !apart(card, r) {
							t.Errorf("%s: the card %v is over %s %v", name, card, key, r)
						}
					}
				} else {
					z := min(1.16, (size[0]-16)/274)
					if d := card.W - 274*z; d > 1 || d < -1 {
						t.Errorf("%s: %v wide, want %v", name, card.W, 274*z)
					}
					if d := card.H - high*z; d > 1.5 || d < -1.5 {
						t.Errorf("%s: %v high, want %v", name, card.H, high*z)
					}
					if !within(card, ui.Rect{X: 8, W: size[0] - 16, H: size[1]}) {
						t.Errorf("%s: the card %v leaves the window", name, card)
					}
					up := mine && look == settings.SkinChunxiao
					gap := card.Y - (plate.Y + plate.H)
					if up {
						gap = plate.Y - (card.Y + card.H)
					}
					if gap < 7 || gap > 11 {
						t.Errorf("%s: the card %v is %v from its plate %v", name, card, gap, plate)
					}
				}
				for _, p := range []ui.Rect{them, me} {
					if !apart(card, p) && !wide {
						t.Errorf("%s: the card %v is over the plate %v", name, card, p)
					}
				}
				if now := mustFind(t, tt, "棋盘"); now != board {
					t.Errorf("%s: the board moves from %v to %v", name, board, now)
				}
				if a, b := mustFind(t, tt, "松风"), mustFind(t, tt, "小橘 轮到走棋"); a != them || b != me {
					t.Errorf("%s: the plates move to %v and %v from %v and %v", name, a, b, them, me)
				}
				if n := len(findAll(tt, "10:00")); n != clocks {
					t.Errorf("%s: %d clocks show, %d before the card", name, n, clocks)
				}
				tt.Key(0, ui.KeyEscape)
				wantCall(t, f, "hide player")
				publishChat(f, tt, chatOf(g))
				tt.Advance(time.Second)
				if hasLabel(tt, "棋手资料") {
					t.Errorf("%s: Escape leaves the card", name)
				}
				if u := tt.Untracked(); len(u) > 0 {
					t.Errorf("signals read untracked: %v", u)
				}
			}
		}
	}
}

// In a wide window the card is uncovered from the edge it shares with the
// plate: on the way, the part by the plate shows as it will stay and the far
// part not yet; going, the same backwards. With less motion asked for it is
// there at once.
func TestPlayerCardUncovers(t *testing.T) {
	for _, look := range []string{settings.SkinPavilion, settings.SkinChunxiao} {
		for _, id := range []string{"u2", "u1"} {
			what := look + " " + id
			g := cardGame()
			f, tt := openCard(t, g, look, 1280, 800)
			tt.MoveTo(ui.Point{X: 1, Y: 1})
			tt.Advance(time.Second)
			prepared(t, tt)
			shut := tt.Image()
			publishChat(f, tt, cardOf(g, id, 86))
			tt.Advance(time.Second)
			open := tt.Image()
			card := mustFind(t, tt, "棋手资料")
			// The sixth of the card by the plate and the sixth farthest from it,
			// at its left edge: the status of the game, hidden meanwhile, is in the
			// middle. What moves is not compared to the pixel.
			near := ui.Rect{X: card.X, Y: card.Y + 4, W: 24, H: card.H / 6}
			far := ui.Rect{X: card.X, Y: card.Y + card.H*5/6 - 4, W: 24, H: card.H / 6}
			if id == "u1" { // it opens upwards
				near, far = far, near
			}
			part := func(im *image.RGBA, r ui.Rect) string {
				return cut(im, r)
			}
			half := func(when string) {
				t.Helper()
				im := tt.Image()
				if part(im, near) == part(shut, near) {
					t.Errorf("%s, %s: the part by the plate does not show", what, when)
				}
				if part(im, far) != part(shut, far) {
					t.Errorf("%s, %s: the far part shows already", what, when)
				}
			}
			tt.Key(0, ui.KeyEscape)
			f.l.Snapshot(chatOf(g))
			tt.Frame()
			tt.Advance(32 * time.Millisecond)
			half("going")
			tt.Advance(time.Second)
			if string(tt.Image().Pix) != string(shut.Pix) {
				t.Errorf("%s: something of the card is left", what)
			}
			f.l.Snapshot(cardOf(g, id, 86))
			tt.Frame()
			tt.Advance(32 * time.Millisecond)
			half("coming")
			cardShot(t, tt, "uncover-"+look+"-"+id)

			tt.Advance(time.Second)
			tt.Key(0, ui.KeyEscape)
			publishChat(f, tt, chatOf(g))
			tt.Advance(time.Second)
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.Frame()
			f.l.Snapshot(cardOf(g, id, 86))
			tt.Frame()
			tt.Frame()
			if part(tt.Image(), far) != part(open, far) {
				t.Errorf("%s: with less motion the card is not there at once", what)
			}
		}
	}
}

// In an upright window the card grows in from its arrow and goes out again:
// on the way it shows, and not yet, or no longer, as it stays.
func TestPlayerCardGrows(t *testing.T) {
	for _, look := range []string{settings.SkinPavilion, settings.SkinChunxiao} {
		g := cardGame()
		f, tt := openCard(t, g, look, 390, 760)
		tt.MoveTo(ui.Point{X: 1, Y: 1})
		tt.Advance(time.Second)
		prepared(t, tt)
		shut := string(tt.Image().Pix)
		f.l.Snapshot(cardOf(g, "u2", 86))
		tt.Frame()
		tt.Advance(32 * time.Millisecond)
		coming := string(tt.Image().Pix)
		tt.Advance(time.Second)
		open := string(tt.Image().Pix)
		if coming == shut || coming == open {
			t.Errorf("%s: the card does not grow in", look)
		}
		tt.Key(0, ui.KeyEscape)
		f.l.Snapshot(chatOf(g))
		tt.Frame()
		tt.Advance(32 * time.Millisecond)
		if going := string(tt.Image().Pix); going == shut || going == open {
			t.Errorf("%s: the card does not go out", look)
		}
		if tt.Advance(time.Second); string(tt.Image().Pix) != shut {
			t.Errorf("%s: something of the card is left", look)
		}
	}
}

// cut is the pixels of im inside r, row by row.
func cut(im *image.RGBA, r ui.Rect) string {
	var b strings.Builder
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		b.Write(im.Pix[im.PixOffset(int(r.X), y):im.PixOffset(int(r.X+r.W), y)])
	}
	return b.String()
}

// findAll is every text of the window that is label.
func findAll(tt *ui.Tester, label string) (out []string) {
	for _, text := range tt.Texts() {
		if text == label {
			out = append(out, text)
		}
	}
	return out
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
				targets = append(targets, "退出棋局", "设置", "好棋！")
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

// A press on the other player's plate shows that player's card in this one's
// place: it asks for that card and closes nothing, one card shows, by the
// plate pressed. A press on the plate the card came from closes it.
func TestPlayerCardSwitch(t *testing.T) {
	for _, look := range []string{settings.SkinPavilion, settings.SkinChunxiao} {
		for _, size := range cardWindows {
			what := fmt.Sprintf("%s %v", look, size)
			g := cardGame()
			f, tt := openCard(t, g, look, size[0], size[1])
			keys := map[string]ui.Rect{"u2": mustFind(t, tt, "松风 资料"), "u1": mustFind(t, tt, "小橘 资料")}
			plates := map[string]ui.Rect{"u2": mustFind(t, tt, "松风"), "u1": mustFind(t, tt, "小橘 轮到走棋")}
			publishChat(f, tt, cardOf(g, "u2", 86))
			for _, id := range []string{"u1", "u2", "u1"} {
				f.calls = nil
				tt.MoveTo(middle(keys[id]))
				if got := tt.Cursor(); got != s.CursorPointer {
					t.Errorf("%s: cursor %v on the other player's plate", what, got)
				}
				tt.ClickAt(middle(keys[id]))
				tt.Frame()
				if !slices.Equal(f.calls, []string{"player " + id}) {
					t.Fatalf("%s: a press on the plate of %s calls %q", what, id, f.calls)
				}
				publishChat(f, tt, cardOf(g, id, 12))
				card, plate := mustFind(t, tt, "棋手资料"), plates[id]
				near := card.Y+card.H <= plate.Y+2 && card.Y+card.H >= plate.Y-12 || card.Y >= plate.Y+plate.H-2 && card.Y <= plate.Y+plate.H+12
				if !near {
					t.Errorf("%s: the card %v is not by the plate of %s %v", what, card, id, plate)
				}
				wantText(t, tt, "12")
				if got := hasLabel(tt, "屏蔽消息"); got != (id == "u2") {
					t.Errorf("%s: the card of %s offers blocking: %v", what, id, got)
				}
				if u := tt.Untracked(); len(u) > 0 {
					t.Errorf("%s: signals read untracked: %v", what, u)
				}
			}
			// The same plate again closes it.
			f.calls = nil
			tt.ClickAt(middle(keys["u1"]))
			tt.Advance(time.Second)
			if !slices.Equal(f.calls, []string{"hide player"}) {
				t.Errorf("%s: a press on the card's own plate calls %q", what, f.calls)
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
