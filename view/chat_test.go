package view

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core/chat"
	"github.com/nova-digital-tech/xiaoju-clients/core/online"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
)

// chatOf is the chat of g as the core publishes it.
func chatOf(g online.Snapshot, msgs ...chat.Message) chat.Snapshot {
	friend := g.Mode == "friend"
	return chat.Snapshot{Active: true, GameID: g.GameID, Text: friend, Emoji: friend, Quick: true, CanReport: !friend, Messages: msgs}
}

func publishChat(f *fakeCore, tt *ui.Tester, c chat.Snapshot) {
	f.l.Snapshot(c)
	tt.Frame()
	tt.Advance(time.Second)
}

func wantCall(t *testing.T, f *fakeCore, want string) {
	t.Helper()
	if !slices.Contains(f.calls, want) {
		t.Fatalf("calls %q, want %q", f.calls, want)
	}
}

// A matched game offers the quick phrases only; one sent closes the chat,
// and each message shows as a bubble at its sender's plate for about three
// seconds, in the language of the interface.
func TestChatQuickPhrases(t *testing.T) {
	g := onlineGame()
	f, _, tt := openOnline(t, g)
	publishChat(f, tt, chatOf(g))
	click(t, tt, "聊天")
	wantText(t, tt, "聊天 · 松风")
	wantText(t, tt, "匹配对局只能发送快捷语")
	if hasLabel(tt, "聊天输入") || hasLabel(tt, "发送") {
		t.Fatalf("a matched game offers text: %q", tt.Texts())
	}
	click(t, tt, "好棋！")
	wantCall(t, f, "chat quick good-move")
	if tt.HasText("匹配对局只能发送快捷语") {
		t.Fatal("the chat stayed open")
	}
	publishChat(f, tt, chatOf(g, chat.Message{Mine: true, Kind: chat.KindQuick, Code: "good-move"}, chat.Message{Kind: chat.KindQuick, Code: "thanks"}))
	wantText(t, tt, "好棋！")
	wantText(t, tt, "谢谢，学到了")
	tt.SetLocale("en")
	tt.Frame()
	wantText(t, tt, "Good move!")
	tt.Advance(3 * time.Second)
	if tt.HasText("Good move!") || tt.HasText("Thanks, I learned something") {
		t.Fatalf("bubbles outlived three seconds: %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read untracked: %v", u)
	}
}

// A friend game takes text of at most 50 characters; the count turns the
// send key off past it. An unread message marks the chat key.
func TestChatText(t *testing.T) {
	g := onlineGame()
	g.Mode = "friend"
	f, _, tt := openOnline(t, g)
	c := chatOf(g, chat.Message{Kind: chat.KindText, Text: "在吗"})
	c.Unread = 1
	publishChat(f, tt, c)
	click(t, tt, "聊天，有未读消息")
	wantText(t, tt, "在吗")
	tt.Focus("聊天输入")
	tt.Type(strings.Repeat("好", 51))
	tt.Frame()
	wantText(t, tt, "51/50")
	f.calls = nil
	click(t, tt, "发送")
	if slices.ContainsFunc(f.calls, func(c string) bool { return strings.HasPrefix(c, "chat ") }) {
		t.Fatalf("51 characters were sent: %q", f.calls)
	}
	typeIn(t, tt, "聊天输入", "")
	for range 51 {
		tt.Key(0, ui.KeyBackspace)
	}
	tt.Type("这步好险！")
	tt.Frame()
	wantText(t, tt, "5/50")
	click(t, tt, "发送")
	wantCall(t, f, "chat text 这步好险！")
	// The sheet stays open; a text the filter refused shows there with why,
	// and not as a message or a bubble.
	c.Unread = 0
	c.Refused = []chat.Refusal{{Text: "臭棋篓子", Code: "chat-blocked", After: 1}}
	publishChat(f, tt, c)
	wantText(t, tt, "聊天 · 松风")
	wantText(t, tt, "臭棋篓子")
	wantText(t, tt, "消息含有不合适的内容，没有发出")
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if tt.HasText("臭棋篓子") {
		t.Fatalf("a refused text shows over the game: %q", tt.Texts())
	}
}

// Blocking the opponent; once blocked, the opponent's bubble no longer shows.
func TestChatMute(t *testing.T) {
	g := onlineGame()
	f, _, tt := openOnline(t, g)
	publishChat(f, tt, chatOf(g))
	click(t, tt, "聊天")
	click(t, tt, "屏蔽")
	wantCall(t, f, "mute true")
	c := chatOf(g)
	c.Muted = true
	publishChat(f, tt, c)
	wantText(t, tt, "已屏蔽")
	wantText(t, tt, "取消屏蔽")
	c.Messages = []chat.Message{{Kind: chat.KindQuick, Code: "wait"}}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	publishChat(f, tt, c)
	if tt.HasText("请稍等") {
		t.Fatalf("a blocked opponent's bubble shows: %q", tt.Texts())
	}
}

// A matched game's opponent is reported with one of the three reasons, once;
// a friend game has no report.
func TestChatReport(t *testing.T) {
	g := onlineGame()
	f, _, tt := openOnline(t, g)
	publishChat(f, tt, chatOf(g))
	click(t, tt, "聊天")
	// While a report is on its way, 举报 is off in the chat and on the card.
	pending := chatOf(g)
	pending.Reporting = true
	publishChat(f, tt, pending)
	click(t, tt, "举报")
	if tt.HasText("辱骂") {
		t.Fatal("the report sheet opened while a report was pending")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	pending.Card = &chat.Card{ID: "u2"}
	publishChat(f, tt, pending)
	click(t, tt, "举报")
	if tt.HasText("辱骂") {
		t.Fatal("the card's 举报 opened the report sheet while a report was pending")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	publishChat(f, tt, chatOf(g))
	click(t, tt, "聊天")
	click(t, tt, "举报")
	for _, r := range []string{"作弊", "辱骂", "故意拖延"} {
		wantText(t, tt, r)
	}
	click(t, tt, "辱骂")
	wantCall(t, f, "report abuse")
	c := chatOf(g)
	c.Reported = true
	publishChat(f, tt, c)
	wantText(t, tt, "已提交举报")

	g.Mode = "friend"
	f, _, tt = openOnline(t, g)
	publishChat(f, tt, chatOf(g))
	click(t, tt, "聊天")
	if hasLabel(tt, "举报") {
		t.Fatal("a friend game can be reported")
	}
}

// A press on an avatar opens the player's card: the opponent's with
// blocking and reporting; a guest's without a rank; the user's own with the
// rank and neither action.
func TestPlayerCard(t *testing.T) {
	g := onlineGame()
	f, _, tt := openOnline(t, g)
	publishChat(f, tt, chatOf(g))
	click(t, tt, "松风 资料")
	wantCall(t, f, "player u2")
	c := chatOf(g)
	p := &protocol.PublicProfile{ID: "u2", Name: "松风", Guest: true}
	p.Ratings.Xiangqi = protocol.PublicRating{Games: 32, Wins: 18, Draws: 3, Losses: 11}
	c.Card = &chat.Card{ID: "u2", Profile: p}
	publishChat(f, tt, c)
	for _, want := range []string{"松风", "游客", "32", "18", "3", "11", "总局", "屏蔽消息", "举报"} {
		wantText(t, tt, want)
	}
	if !hasLabel(tt, "棋手资料") {
		t.Fatalf("the card has no name: %q", tt.Texts())
	}
	if tt.HasText("未定级") {
		t.Fatalf("a guest's card shows a rank: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	wantCall(t, f, "hide player")
	publishChat(f, tt, chatOf(g))

	click(t, tt, "小橘 资料")
	wantCall(t, f, "player u1")
	c.Card = &chat.Card{ID: "u1"}
	publishChat(f, tt, c)
	wantText(t, tt, "总局")
	if tt.HasText("屏蔽消息") {
		t.Fatalf("the user's own card offers blocking: %q", tt.Texts())
	}
}
