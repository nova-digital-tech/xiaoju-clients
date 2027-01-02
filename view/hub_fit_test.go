package view

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/account"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
)

// grouped is n as the catalogs write a number: in threes.
func grouped(n int) string {
	if n < 1000 {
		return fmt.Sprint(n)
	}
	return fmt.Sprintf("%d,%03d", n/1000, n%1000)
}

// cardFits checks a mode card as it is drawn: each of its lines is whole
// (the room it has is wider than the line), ends before the arrow, and ends
// on a light ground, not on the picture's subject. tail is "" for a card
// whose third line has none; short says the card has a short form of its
// summary, and so an unseen element that measures the whole.
func cardFits(t *testing.T, tt *ui.Tester, what, title, note, summary, tail string, short bool) {
	t.Helper()
	card, ok := modeCardOf(tt, title)
	if !ok {
		t.Errorf("%s: no card %q; the window shows %q", what, title, tt.Texts())
		return
	}
	img := tt.Image()
	left, end := card.X+card.W*0.07, card.X+card.W-46+0.5
	light := func(x, y float32) bool {
		c := img.RGBAAt(int(x), int(y))
		return int(c.R)+int(c.G)+int(c.B) > 3*165
	}
	for _, line := range []string{title, note} {
		r, ok := tt.Find(line)
		if !ok || r.X < left-1 || r.X+r.W > end {
			t.Errorf("%s: %q is at %v in the card %v (found %v)", what, line, r, card, ok)
		} else if !light(r.X+r.W+3, r.Y+r.H/2) {
			t.Errorf("%s: %q ends on the picture's subject", what, line)
		}
	}
	texts := tt.Texts()
	at, said := slices.Index(texts, summary), 0
	for _, v := range texts {
		if v == summary {
			said++
		}
	}
	shown, ok := tt.Find(summary)
	var reach float32
	switch {
	case !ok || at < 0:
		t.Errorf("%s: no %q; the window shows %q", what, summary, texts)
		return
	case !short:
		// A card without a short form says its summary once, with nothing
		// beside it that only measures.
		if said != 1 || shown.X < left-1 {
			t.Errorf("%s: %q is said %d times, at %v", what, summary, said, shown)
		}
		reach = shown.X + shown.W
	default:
		// The first element saying summary is the one that measures it, as
		// wide as the words are; the one after it is what the card shows,
		// which is the short form where the whole has no room.
		if at+1 >= len(texts) {
			t.Errorf("%s: nothing is shown after the measure of %q", what, summary)
			return
		}
		reach = left + shown.W
		if form := texts[at+1]; form != summary {
			r, _ := tt.Find(form)
			if r.W >= shown.W || r.X < left-1 {
				t.Errorf("%s: %q is shown for %q and is no shorter, or out of place: %v", what, form, summary, r)
			}
			reach = r.X + r.W
		} else if said != 2 {
			t.Errorf("%s: %q is said %d times, want the measure and the line", what, summary, said)
		}
	}
	if tail != "" {
		r, ok := tt.Find(tail)
		if !ok || r.X < reach-0.5 || r.X > reach+6 {
			t.Errorf("%s: %q is at %v after %q, which ends at %v (found %v)", what, tail, r, summary, reach, ok)
		}
		reach = r.X + r.W
	}
	// A line that was cut fills its room to the last pixel.
	if reach > end-1 {
		t.Errorf("%s: %q %q reaches %v in the card %v: cut, or under the arrow", what, summary, tail, reach, card)
	}
	if !light(reach+3, card.Y+card.H/2+26) {
		t.Errorf("%s: %q %q ends on the picture's subject", what, summary, tail)
	}
}

// The cards in the three languages at the sizes of the design, with ranks
// and scores and records of every length, before placement and without an
// account: no line is cut, none runs under the arrow, and none ends on the
// picture's subject. The score and the numbers of the record are whole.
func TestHubCardsFitTheirWords(t *testing.T) {
	type words struct {
		rated, ratedNote, free, freeNote, computer, computerNote string
		ranks                                                    map[int]string // as the card says them
		score                                                    func(int) string
		record                                                   func(games, wins int) string
		unrated, logIn, freeLogIn, levels                        string
	}
	for lang, w := range map[string]words{
		"zh-Hans": {"棋力测评", "正式匹配 · 计入测评分", "自由场", "随机匹配 · 不计分", "人机对战", "选择难度 · 可让子",
			map[int]string{1: "童生", 3: "童生·拔萃", 9: "举人·上", 13: "进士·三甲", 18: "状元"},
			func(n int) string { return "· " + grouped(n) + " 分" }, func(g, w int) string { return grouped(g) + " 局 · " + grouped(w) + " 胜" },
			"未定级", "登录后可测评", "登录后可匹配", "入门 · 初级 · 中级 · 高级"},
		"zh-Hant": {"棋力測評", "正式匹配 · 計入測評分", "自由場", "隨機匹配 · 不計分", "人機對戰", "選擇難度 · 可讓子",
			map[int]string{1: "童生", 3: "童生·拔萃", 9: "舉人·上", 13: "進士·三甲", 18: "狀元"},
			func(n int) string { return "· " + grouped(n) + " 分" }, func(g, w int) string { return grouped(g) + " 局 · " + grouped(w) + " 勝" },
			"未定級", "登入後可測評", "登入後可匹配", "入門 · 初級 · 中級 · 高級"},
		"en": {"Rated", "Ranked · affects rating", "Free play", "Random opponent · unrated", "Play the computer", "Pick a level · handicaps",
			map[int]string{1: "Academy Candidate", 3: "Academy Candidate · Distinction", 9: "Provincial Graduate I", 13: "Palace Graduate · Third Class", 18: "First Laureate"},
			func(n int) string {
				if n == 1 {
					return "· 1 pt"
				}
				return "· " + grouped(n) + " pts"
			},
			func(g, w int) string {
				if g == 1 {
					return fmt.Sprintf("1 game · %d won", w)
				}
				return grouped(g) + " games · " + grouped(w) + " won"
			},
			"Unranked", "Log in to play rated games", "Log in to match", "Novice · Easy · Medium · Hard"},
	} {
		for _, size := range [][2]float32{{320, 548}, {360, 640}, {390, 760}, {430, 840}, {430, 836}} {
			f, _, tt := start(t)
			tt.SetLocale(lang)
			tt.Resize(size[0], size[1])
			show := func(s account.Snapshot) {
				publish(f, tt, s)
				notify(f, tt, core.Navigate{To: core.PageXiangqi})
				tt.MoveTo(ui.Point{X: size[0] / 2, Y: size[1] - 3})
				tt.Advance(time.Second)
			}
			for _, c := range []struct{ level, score, games, wins int }{{1, 1, 0, 0}, {3, 456, 1, 1}, {9, 734, 32, 18}, {13, 1334, 2, 0}, {18, 3200, 12345, 6789}} {
				what := fmt.Sprintf("%s %v rank %d", lang, size, c.level)
				me := *newMe
				me.Ratings.Xiangqi = protocol.Strength{Placed: true, Level: &c.level, Score: &c.score, Free: protocol.FreeRecord{Games: c.games, Wins: c.wins}}
				show(account.Snapshot{State: account.SignedIn, Me: &me})
				// In the two Chinese the whole name has room: the short one is English's.
				cardFits(t, tt, what, w.rated, w.ratedNote, w.ranks[c.level], w.score(c.score), true)
				cardFits(t, tt, what, w.free, w.freeNote, w.record(c.games, c.wins), "", false)
				cardFits(t, tt, what, w.computer, w.computerNote, w.levels, "", true)
			}
			show(account.Snapshot{State: account.SignedIn, Me: newMe})
			cardFits(t, tt, lang+" before placement", w.rated, w.ratedNote, w.unrated, "", true)
			show(localUser)
			cardFits(t, tt, lang+" without an account", w.rated, w.ratedNote, w.logIn, "", true)
			cardFits(t, tt, lang+" without an account", w.free, w.freeNote, w.freeLogIn, "", false)
		}
	}
}

// The English record says one game and several games.
func TestHubFreeRecordPlural(t *testing.T) {
	for games, want := range map[int]string{0: "0 games · 0 won", 1: "1 game · 1 won", 2: "2 games · 1 won", 1234: "1,234 games · 1 won"} {
		f, _, tt := start(t)
		tt.SetLocale("en")
		me := *newMe
		me.Ratings.Xiangqi.Free = protocol.FreeRecord{Games: games, Wins: min(games, 1)}
		publish(f, tt, account.Snapshot{State: account.SignedIn, Me: &me})
		notify(f, tt, core.Navigate{To: core.PageXiangqi})
		tt.Advance(time.Second)
		if !tt.HasExactText(want) {
			t.Errorf("%d games: no %q; the window shows %q", games, want, tt.Texts())
		}
	}
}

// The page that creates a room, as it is laid out: the key at its foot ends
// 16 over the end of the page, the board is 20 over the key at least and is
// 9.2 by 4.3, nothing is out of the window, and a phone's safe areas count
// once. Where the board would be under 276 wide a line stands for it.
func TestCreatePageMeasures(t *testing.T) {
	for _, c := range []struct {
		wifi              bool
		w, u, top, bottom float32
		board             float32 // 0: in a panel
	}{
		{false, 320, 548, 0, 0, 288}, {true, 320, 548, 0, 0, 0},
		{true, 360, 620, 0, 0, 285}, {true, 360, 625, 0, 0, 292}, {true, 360, 630, 0, 0, 299}, {true, 360, 635, 0, 0, 305}, {true, 360, 640, 0, 0, 312},
		{true, 360, 614, 0, 0, 277}, {true, 360, 613, 0, 0, 276}, {true, 360, 612, 0, 0, 0}, // on both sides of where the board has 276
		{false, 360, 640, 0, 0, 312.8}, {true, 390, 760, 0, 0, 312.8}, {false, 390, 760, 47, 34, 312.8}, {true, 412, 800, 0, 0, 312.8},
		{true, 430, 840, 0, 0, 312.8}, {false, 430, 840, 59, 34, 312.8}, {true, 430, 836, 0, 0, 312.8}, {false, 430, 836, 0, 0, 312.8},
	} {
		what := fmt.Sprintf("wifi %v, %v by %v", c.wifi, c.w, c.u)
		var tt *ui.Tester
		if c.wifi {
			_, _, tt = openFriendLocal(t)
		} else {
			_, _, tt = openFriend(t)
		}
		tt.SetInsets(c.top, 0, c.bottom, 0)
		tt.Resize(c.w, c.u+c.top+c.bottom)
		click(t, tt, "创建房间")
		tt.Advance(time.Second)
		end := c.top + c.u // of the page's content
		var key ui.Rect
		for _, a := range tt.AccessAll() {
			if a.Role == ui.RoleButton && a.Name == "创建房间" {
				key = a.Bounds
			}
		}
		if d := end - key.Y - key.H; d < 15.99 || d > 16.01 || key.H != 44 {
			t.Errorf("%s: the key %v ends %v over the end of the page", what, key, d)
		}
		r, ok := tt.Find("让子棋盘")
		if ok != (c.board > 0) {
			t.Errorf("%s: the board on the page %v, want %v", what, ok, c.board > 0)
			continue
		}
		if !ok {
			if row := mustFind(t, tt, "让子设置，未让子"); row.Y+row.H > key.Y {
				t.Errorf("%s: the line of the pieces %v reaches the key %v", what, row, key)
			}
			continue
		}
		if r.W < c.board-0.01 || r.W > c.board+0.01 || r.W < 276 || r.H < r.W*4.3/9.2-0.01 || r.H > r.W*4.3/9.2+0.01 {
			t.Errorf("%s: the board is %v, want it %v wide", what, r, c.board)
		}
		if gap := key.Y - r.Y - r.H; gap < 19.99 {
			t.Errorf("%s: the board ends %v over the key", what, gap)
		}
		t.Logf("%s: key %.2f over the end, board %.1f wide, %.2f over the key", what, end-key.Y-key.H, r.W, key.Y-r.Y-r.H)
	}
}
