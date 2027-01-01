package view

import (
	"bytes"
	"image"
	"image/jpeg"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/assets"
	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/core/chat"
	"github.com/nova-digital-tech/xiaoju-clients/core/online"
	"github.com/nova-digital-tech/xiaoju-clients/core/settings"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// openChunxiao opens an online game in 海棠春晓 in a window of w by h.
func openChunxiao(t *testing.T, g online.Snapshot, w, h float32) (*fakeCore, *ui.Tester) {
	t.Helper()
	f, _, tt := openOnline(t, g)
	publishSettings(f, tt, settings.Snapshot{Skin: settings.SkinChunxiao, Coordinates: true})
	tt.Resize(w, h)
	tt.Frame()
	tt.Frame()
	return f, tt
}

// The narrower layouts have the upright picture, three columns the wide one,
// covering the window from its middle.
func TestChunxiaoScene(t *testing.T) {
	mean := func(im image.Image, r image.Rectangle) (out [3]float64) {
		n := 0.0
		for y := r.Min.Y; y < r.Max.Y; y++ {
			for x := r.Min.X; x < r.Max.X; x++ {
				a, b, c, _ := im.At(x, y).RGBA()
				out[0], out[1], out[2], n = out[0]+float64(a>>8), out[1]+float64(b>>8), out[2]+float64(c>>8), n+1
			}
		}
		for i := range out {
			out[i] /= n
		}
		return
	}
	_, tt := openChunxiao(t, onlineGame(), 640, 820)
	for _, c := range []struct {
		w, h float64
		data []byte
	}{{640, 820, assets.SceneChunxiao}, {1280, 800, assets.SceneChunxiaoWide}, {360, 700, assets.SceneChunxiao}} {
		tt.Resize(float32(c.w), float32(c.h))
		tt.Frame()
		tt.Frame()
		picture, err := jpeg.Decode(bytes.NewReader(c.data))
		if err != nil {
			t.Fatal(err)
		}
		pw, ph := float64(picture.Bounds().Dx()), float64(picture.Bounds().Dy())
		k := max(c.w/pw, c.h/ph)
		// The corners of the window, which nothing covers.
		for _, at := range [][2]float64{{0, 0}, {c.w - 8, 0}} {
			x, y := (at[0]-(c.w-pw*k)/2)/k, (at[1]-(c.h-ph*k)/2)/k
			want := mean(picture, image.Rect(int(x), int(y), int(x+8/k), int(y+8/k)))
			got := mean(tt.Image(), image.Rect(int(at[0]), int(at[1]), int(at[0])+8, int(at[1])+8))
			for i := range got {
				if math.Abs(got[i]-want[i]) > 12 {
					t.Errorf("%v×%v at %v: %.0f, want %.0f", c.w, c.h, at, got, want)
					break
				}
			}
		}
	}
}

// From top to bottom: the opponent, what they took, the board, what the user
// took beside the sandbox, the user, the two keys; all in the window and clear
// of each other, with the keys large enough to press.
func TestChunxiaoPortrait(t *testing.T) {
	g := onlineGame()
	g.Board.Captured = everyPiece()
	for _, size := range [][2]float32{{360, 700}, {390, 844}, {640, 820}, {360, 640}, {320, 568}} {
		_, tt := openChunxiao(t, g, size[0], size[1])
		find := func(label string) ui.Rect {
			t.Helper()
			r, ok := tt.Find(label)
			if !ok {
				t.Fatalf("%v: no %s: %q", size, label, tt.Texts())
			}
			// Of the sandbox's key only the middle is drawn: the rest of what takes
			// a press may pass the window's edge beside a board grown up to it.
			in := float32(0)
			if label == "沙盘" {
				in = r.W * 7 / 44
			}
			if r.X < 0 || r.Y < 0 || r.X+r.W-in > size[0]+0.5 || r.Y+r.H > size[1]+0.5 {
				t.Errorf("%v: %s at %v leaves the window", size, label, r)
			}
			return r
		}
		y := float32(0)
		const reds, blacks = " 車 車 馬 馬 相 相 仕 仕 炮 炮 兵 兵 兵 兵 兵", " 車 車 馬 馬 象 象 士 士 砲 砲 卒 卒 卒 卒 卒"
		for _, label := range []string{"松风", "黑方吃子" + reds, "棋盘", "红方吃子" + blacks, "小橘 轮到走棋", "棋局菜单"} {
			r := find(label)
			// The rows of the pieces taken are higher than what they draw.
			if mid := r.Y + r.H/2; mid < y {
				t.Errorf("%v: the middle of %s at %v, over what is above it, down to %v", size, label, mid, y)
			}
			y = r.Y + r.H
			if strings.Contains(label, "吃子") {
				y = r.Y + r.H/2
			}
		}
		mine, tool := find("红方吃子"+blacks), find("沙盘")
		if mine.X+mine.W > tool.X {
			t.Errorf("%v: the user's pieces %v reach the sandbox %v", size, mine, tool)
		}
		for _, key := range []string{"棋局菜单", "聊天", "沙盘"} {
			if r := find(key); r.W < 44 || r.H < 44 {
				t.Errorf("%v: %s is %v×%v", size, key, r.W, r.H)
			}
		}
		// The sandbox's key as it is drawn stays off the plate and the keys.
		plate, keys := find("小橘 轮到走棋"), find("聊天")
		if tool.Y+tool.H/2+theme.ToolSmall/2*tool.H/theme.ToolKey > plate.Y+0.5 || plate.Y+plate.H > keys.Y {
			t.Errorf("%v: sandbox %v, plate %v, keys %v", size, tool, plate, keys)
		}
	}
}

// everyPiece is all that can be taken of both sides, one kind after another.
func everyPiece() (out []board.Cell) {
	for _, k := range []struct {
		kind rules.Kind
		n    int
	}{{rules.Rook, 2}, {rules.Knight, 2}, {rules.Bishop, 2}, {rules.Advisor, 2}, {rules.Cannon, 2}, {rules.Pawn, 5}} {
		for range k.n {
			for _, side := range []rules.Color{rules.Red, rules.Black} {
				out = append(out, board.Cell{Piece: rules.Piece{Color: side, Kind: k.kind}})
			}
		}
	}
	return out
}

// Where the Design System has the parts of the upright page of 360 by 700, and how
// large its keys are drawn, which is less than what takes a press.
func TestChunxiaoDraft(t *testing.T) {
	_, tt := openChunxiao(t, onlineGame(), 360, 700)
	near := func(what string, got, want float32) {
		t.Helper()
		if math.Abs(float64(got-want)) > 1.5 {
			t.Errorf("%s at %v, want %v", what, got, want)
		}
	}
	find := func(label string) ui.Rect {
		t.Helper()
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("no %s: %q", label, tt.Texts())
		}
		return r
	}
	grid := component.BoardGrid(skin.Of(settings.SkinChunxiao), find("棋盘"))
	near("the first crossing's x", grid.X, 30.9)
	near("the first crossing's y", grid.Y, 153.4)
	near("the pitch", grid.W/8, 37.3)
	for _, c := range []struct {
		label      string
		x, y, w, h float32
	}{{"松风", 14, 47.4, 332, 47.7}, {"小橘 轮到走棋", 14, 577.8, 332, 47.7}} {
		r := find(c.label)
		near(c.label+" x", r.X, c.x)
		near(c.label+" y", r.Y, c.y)
		near(c.label+" width", r.W, c.w)
		near(c.label+" height", r.H, c.h)
	}
	for label, at := range map[string]ui.Point{"沙盘": {X: 338.4, Y: 555.3}, "棋局菜单": {X: 32, Y: 668}, "聊天": {X: 328, Y: 668}} {
		r := find(label)
		near(label+" x", r.X+r.W/2, at.X)
		near(label+" y", r.Y+r.H/2, at.Y)
	}
	above, below := find("黑方吃子"), find("红方吃子")
	near("what Black took", above.Y+above.H/2, 109.9)
	near("what Red took", below.Y+below.H/2, 555.3)

	// What differs from the scene around each key's middle is the key.
	im := tt.Image()
	face := func(x, y int) bool { // the porcelain light of a key, on the row of its middle
		c := im.RGBAAt(x, y)
		return c.R > 215 && c.G > 200 && c.B > 195
	}
	if !face(32-13, 668+9) || !face(338-11, 555-12) {
		t.Error("a key is not drawn where it is pressed")
	}
	from, to := 0, 0
	for x := 300; x < 352; x++ {
		if face(x, 555) {
			if from == 0 {
				from = x
			}
			to = x
		}
	}
	near("the sandbox's left edge", float32(from), 325)
	near("the sandbox's right edge", float32(to), 350)
}

// Without pieces taken the row keeps its place, so the board does not jump at
// the first.
func TestChunxiaoBoardStays(t *testing.T) {
	g := onlineGame()
	f, tt := openChunxiao(t, g, 360, 700)
	before, _ := tt.Find("棋盘")
	same := func(when string) {
		t.Helper()
		if after, _ := tt.Find("棋盘"); after != before {
			t.Errorf("%s: the board moves from %v to %v", when, before, after)
		}
	}
	g.Board.Captured = everyPiece()[:1]
	publishOnline(f, tt, g)
	same("the first piece taken")
	g.Board.Captured = everyPiece()
	publishOnline(f, tt, g)
	same("all taken")
	publishChat(f, tt, chatOf(g))
	f.l.Snapshot(chatOf(g, chat.Message{Kind: chat.KindText, Text: "你好，请多指教"}, chat.Message{Kind: chat.KindText, Text: "来吧！", Mine: true}))
	tt.Frame()
	tt.Frame()
	if !tt.HasText("你好，请多指教") {
		t.Fatalf("no message at the plate: %q", tt.Texts())
	}
	same("messages at the plates")
	click(t, tt, "棋局菜单")
	tt.Advance(time.Second)
	same("the menu open")
	click(t, tt, "关闭")
	tt.Advance(time.Second)
	same("the menu closed")
	publishSettings(f, tt, settings.Snapshot{Skin: settings.SkinPavilion, Coordinates: true})
	publishSettings(f, tt, settings.Snapshot{Skin: settings.SkinChunxiao, Coordinates: true})
	same("the skin and back")
	for _, w := range []float32{1280, 640, 360} {
		tt.Resize(w, 700)
		if w == 1280 {
			tt.Resize(w, 800)
		}
		tt.Frame()
		tt.Frame()
	}
	same("a wide window and back")
	click(t, tt, "沙盘")
	if n := len(f.calls); n == 0 || !strings.Contains(f.calls[n-1], "sandbox") {
		t.Errorf("the sandbox's key: calls %q", f.calls)
	}
}

// The wide window: both side panels of one size and level, the plates in the
// left one with the user's below, whatever side they play, and the board in
// the middle, also with nobody to chat with and with the longest names.
func TestChunxiaoWide(t *testing.T) {
	for _, c := range []struct {
		name string
		do   func(*online.Snapshot)
	}{
		{"red", func(*online.Snapshot) {}},
		{"black", func(g *online.Snapshot) { g.You, g.Board.Flipped = rules.Black, true }},
		{"long names", func(g *online.Snapshot) {
			g.Players[rules.Red].Name, g.Players[rules.Black].Name = "江南烟雨楼台中的小橘子棋手", "WWWWWWWWWWWWWWWWWWWW"
		}},
		{"friend", func(g *online.Snapshot) { g.Mode = "friend" }},
	} {
		for _, lang := range []string{"zh-Hans", "en", "zh-Hant"} {
			g := onlineGame()
			c.do(&g)
			f, tt := openChunxiao(t, g, 1280, 800)
			tt.SetLocale(lang)
			tt.Frame()
			tt.Frame()
			them, me := g.Players[g.You.Opponent()].Name, g.Players[g.You].Name
			find := func(label string) ui.Rect {
				t.Helper()
				r, ok := tt.Find(label)
				if !ok {
					t.Fatalf("%s %s: no %q in %q", c.name, lang, label, tt.Texts())
				}
				return r
			}
			turn := map[string]string{"zh-Hans": " 轮到走棋", "en": " to move", "zh-Hant": " 輪到走棋"}[lang]
			names := map[bool]string{true: turn}
			top := find(them + names[g.You != rules.Red])
			bottom := find(me + names[g.You == rules.Red])
			want := func(what string, got, want ui.Rect) {
				t.Helper()
				for _, d := range []float32{got.X - want.X, got.Y - want.Y, got.W - want.W, got.H - want.H} {
					if math.Abs(float64(d)) > 1 {
						t.Errorf("%s %s: %s at %v, want %v", c.name, lang, what, got, want)
						return
					}
				}
			}
			want("the opponent's plate", top, ui.Rect{X: 39.4, Y: 152, W: 260, H: 118})
			want("the user's plate", bottom, ui.Rect{X: 39.4, Y: 490, W: 260, H: 118})
			leave := find(map[string]string{"zh-Hans": "退出棋局", "en": "Leave the game", "zh-Hant": "退出棋局"}[lang])
			want("the arrow", leave, ui.Rect{X: 33.4, Y: 88, W: 44, H: 44})
			b := find(map[string]string{"zh-Hans": "棋盘", "en": "Board", "zh-Hant": "棋盤"}[lang])
			if math.Abs(float64(b.X+b.W/2-640)) > 1 {
				t.Errorf("%s %s: the board %v is not in the middle", c.name, lang, b)
			}
			last := find(map[string]string{"zh-Hans": "认输", "en": "Resign", "zh-Hant": "認輸"}[lang])
			if last.Y < bottom.Y+bottom.H || last.Y+last.H > 728 || last.X+last.W > 301 {
				t.Errorf("%s %s: resigning %v leaves the panel", c.name, lang, last)
			}
			if len(f.calls) > 0 {
				t.Errorf("calls %q", f.calls)
			}
		}
	}
}

// Changing the skin and back with a piece picked keeps it picked and asks
// nothing of the core.
func TestSkinChangeKeepsSelection(t *testing.T) {
	g := onlineGame()
	from := parseSquare(t, "h2")
	g.Board.Selected, g.Board.Targets = from, []rules.Square{parseSquare(t, "e2")}
	f, _, tt := openOnline(t, g)
	tt.Resize(360, 700)
	f.calls = nil
	for _, id := range []string{settings.SkinPavilion, settings.SkinChunxiao, settings.SkinPavilion} {
		publishSettings(f, tt, settings.Snapshot{Skin: id, Coordinates: true})
		tt.Frame()
		tt.Advance(time.Second)
		look := skin.Of(id)
		r, _ := tt.Find("棋盘")
		grid := component.BoardGrid(look, r)
		c, want := tt.Image().RGBAAt(int(grid.X+grid.W/2), int(grid.Y+7*grid.H/9)), look.Marks.Target
		if c.R != want.R || c.G != want.G || c.B != want.B {
			t.Errorf("%s: where the piece can go is %v, want %v", id, c, want)
		}
	}
	if len(f.calls) > 0 {
		t.Errorf("calls %q", f.calls)
	}
}

// 揭棋 has no sandbox in any layout, and only the user's own captures of dark
// pieces are named.
func TestChunxiaoJieqi(t *testing.T) {
	g := onlineGame()
	g.Game = online.GameJieqi
	g.Board.Captured = []board.Cell{
		{Piece: rules.Piece{Color: rules.Black, Kind: rules.Rook}, Dark: true},
		{Piece: rules.Piece{Color: rules.Red}, Dark: true},
	}
	_, tt := openChunxiao(t, g, 360, 700)
	for _, size := range [][2]float32{{360, 700}, {640, 820}, {1280, 800}} {
		tt.Resize(size[0], size[1])
		tt.Frame()
		if hasLabel(tt, "沙盘") {
			t.Errorf("%v: a sandbox in 揭棋", size)
		}
		if !hasLabel(tt, "红方吃子 車") || !hasLabel(tt, "黑方吃子 暗") {
			t.Errorf("%v: %q", size, tt.Texts())
		}
	}
}
