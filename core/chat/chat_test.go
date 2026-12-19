package chat

import (
	"encoding/json"
	"errors"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/nova-digital-tech/xiaoju-clients/core/conn"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
)

// env holds the requests the module sent, for the test to answer, and what
// it published.
type env struct {
	c       *Chat
	s       Snapshot
	toasts  []string
	sent    []conn.Request
	done    []conn.Done
	reports []protocol.ReportRequest
	httpErr error
	// held, when set, keeps each report's done for the test to call.
	held      bool
	reportEnd []func(error)
	// gets holds the paths read and their done, for the test to answer.
	gets []string
	got  []func(error)
	outs []any
}

func newEnv(mode string) *env {
	e := &env{}
	e.c = New(Config{
		Request: func(m conn.Request, done conn.Done) {
			e.sent = append(e.sent, m)
			e.done = append(e.done, done)
		},
		Do: func(method, path string, _ url.Values, in, out any, done func(error)) {
			if method == "GET" {
				e.gets, e.got, e.outs = append(e.gets, path), append(e.got, done), append(e.outs, out)
				return
			}
			e.reports = append(e.reports, in.(protocol.ReportRequest))
			if e.held {
				e.reportEnd = append(e.reportEnd, done)
				return
			}
			done(e.httpErr)
		},
		Local:   func(ms int64) int64 { return ms - 1000 },
		Publish: func(s Snapshot) { e.s = s.Clone() },
		Toast:   func(code string) { e.toasts = append(e.toasts, code) },
	})
	e.game("g_1", mode, false)
	return e
}

func (e *env) handle(m any) {
	data, _ := json.Marshal(m)
	e.c.Handle(data)
}

// reply answers the last request.
func (e *env) reply(m any, err error) {
	data, _ := json.Marshal(m)
	e.done[len(e.done)-1](data, err)
}

func (e *env) game(id, mode string, muted bool) {
	e.handle(protocol.GameMsg{Head: protocol.Head{Type: protocol.TypeGameStart},
		Game: protocol.Game{GameID: id, Mode: mode, You: "red", ChatMuted: muted}})
}

func said(from, re, text string) protocol.Chat {
	return protocol.Chat{Head: protocol.Head{Type: protocol.TypeChat, Re: re}, From: from, Kind: KindText, Text: text, At: 5000}
}

func TestMatchedGameAllowsQuickPhrasesOnly(t *testing.T) {
	for _, mode := range []string{"rated", "free"} {
		e := newEnv(mode)
		if s := e.s; !s.Active || s.Text || s.Emoji || !s.Quick || !s.CanReport {
			t.Fatalf("%s: %+v", mode, s)
		}
		e.c.Send(KindText, "你好")
		e.c.Send(KindEmoji, "tea")
		if len(e.sent) != 0 || !reflect.DeepEqual(e.toasts, []string{"chat-not-allowed", "chat-not-allowed"}) {
			t.Fatalf("%s: sent %d, toasts %q", mode, len(e.sent), e.toasts)
		}
		e.c.Send(KindQuick, "good-move")
		if m := e.sent[0].(*protocol.ChatRequest); m.Kind != KindQuick || m.Code != "good-move" || m.Text != "" {
			t.Fatalf("%s: sent %+v", mode, m)
		}
	}
}

func TestFriendGameSendsAndReceives(t *testing.T) {
	e := newEnv("friend")
	if s := e.s; !s.Text || !s.Emoji || !s.Quick || s.CanReport {
		t.Fatalf("%+v", s)
	}
	e.c.Send(KindText, strings.Repeat("好", MaxText+1))
	e.c.Send(KindText, "")
	if len(e.sent) != 0 || !reflect.DeepEqual(e.toasts, []string{"chat-too-long"}) {
		t.Fatalf("sent %d, toasts %q", len(e.sent), e.toasts)
	}
	e.c.Send(KindText, strings.Repeat("好", MaxText))
	e.reply(nil, &protocol.Error{Code: "chat-too-fast"})
	if e.toasts[1] != "chat-too-fast" || len(e.s.Messages) != 0 {
		t.Fatalf("toasts %q, messages %v", e.toasts, e.s.Messages)
	}
	e.c.Send(KindText, "你好")
	if m := e.sent[1].(*protocol.ChatRequest); m.Text != "你好" || m.Code != "" {
		t.Fatalf("sent %+v", m)
	}
	e.reply(said("red", "c1", "你好"), nil)
	e.handle(said("black", "", "请"))
	want := []Message{{Mine: true, Kind: KindText, Text: "你好", At: 4000}, {Kind: KindText, Text: "请", At: 4000}}
	if !reflect.DeepEqual(e.s.Messages, want) {
		t.Fatalf("messages %+v", e.s.Messages)
	}
	// The same game again, after a reconnect, keeps the list; another game starts empty.
	e.game("g_1", "friend", false)
	if len(e.s.Messages) != 2 {
		t.Fatalf("messages lost: %+v", e.s.Messages)
	}
	e.game("g_2", "friend", false)
	if len(e.s.Messages) != 0 || e.s.Unread != 0 {
		t.Fatalf("new game: %+v", e.s)
	}
}

func TestUnread(t *testing.T) {
	e := newEnv("friend")
	e.handle(said("black", "", "一"))
	e.handle(said("red", "", "我的")) // the user's own never counts
	e.handle(said("black", "", "二"))
	if e.s.Unread != 2 {
		t.Fatalf("unread %d, want 2", e.s.Unread)
	}
	e.c.SetOpen(true)
	e.handle(said("black", "", "三"))
	if e.s.Unread != 0 || len(e.s.Messages) != 4 {
		t.Fatalf("shown: %+v", e.s)
	}
	e.c.SetOpen(false)
	e.handle(said("black", "", "四"))
	if e.s.Unread != 1 {
		t.Fatalf("unread %d, want 1", e.s.Unread)
	}
}

func TestMuteKeepsOpponentOut(t *testing.T) {
	e := newEnv("free")
	e.c.Mute(true)
	if m := e.sent[0].(*protocol.MuteChat); m.Type != protocol.TypeMuteChat || !m.On {
		t.Fatalf("sent %+v", m)
	}
	e.reply(protocol.ChatMuted{Head: protocol.Head{Type: protocol.TypeChatMuted, Re: "c1"}, On: true}, nil)
	if !e.s.Muted {
		t.Fatal("not muted")
	}
	e.handle(said("black", "", "吵"))
	e.handle(said("red", "c2", "我的"))
	if len(e.s.Messages) != 1 || !e.s.Messages[0].Mine || e.s.Unread != 0 {
		t.Fatalf("after blocking: %+v", e.s)
	}
	e.c.Mute(false)
	e.reply(protocol.ChatMuted{Head: protocol.Head{Type: protocol.TypeChatMuted}, On: false}, nil)
	e.handle(said("black", "", "好"))
	if e.s.Muted || len(e.s.Messages) != 2 {
		t.Fatalf("after unblocking: %+v", e.s)
	}
	// The server's game says the opponent is blocked, as after a restart.
	e.game("g_9", "free", true)
	e.handle(said("black", "", "吵"))
	if !e.s.Muted || len(e.s.Messages) != 0 {
		t.Fatalf("blocked game: %+v", e.s)
	}
}

func TestReport(t *testing.T) {
	e := newEnv("friend")
	e.c.Report("abuse", "")
	if len(e.reports) != 0 {
		t.Fatal("a friend game was reported")
	}
	e = newEnv("rated")
	e.httpErr = errors.New("no network")
	e.c.Report("abuse", "")
	if e.s.Reported || !reflect.DeepEqual(e.toasts, []string{"unavailable"}) {
		t.Fatalf("failed report: %+v, toasts %q", e.s, e.toasts)
	}
	e.httpErr = nil
	e.c.Report("abuse", "骂人")
	r := e.reports[1]
	if r.GameID != "g_1" || r.Reason != "abuse" || r.Note == nil || *r.Note != "骂人" || e.reports[0].Note != nil || !e.s.Reported {
		t.Fatalf("report %+v, snapshot %+v", r, e.s)
	}
	e.c.Report("abuse", "")
	if len(e.reports) != 2 {
		t.Fatal("reported twice")
	}
}

func TestClosed(t *testing.T) {
	e := newEnv("friend")
	e.c.Send(KindQuick, "hi")
	e.c.Close()
	e.reply(said("red", "c1", ""), nil) // the reply of a closed game is dropped
	e.handle(said("black", "", "在吗"))
	e.c.Send(KindQuick, "hi")
	e.c.Mute(true)
	e.c.Report("abuse", "")
	if !reflect.DeepEqual(e.s, Snapshot{}) || len(e.sent) != 1 || len(e.reports) != 0 {
		t.Fatalf("closed: %+v, sent %d", e.s, len(e.sent))
	}
}

func TestCard(t *testing.T) {
	e := newEnv("rated")
	e.c.ShowCard("u 1")
	if e.s.Card == nil || e.s.Card.ID != "u 1" || e.s.Card.Profile != nil || e.gets[0] != "/v1/players/u%201" {
		t.Fatalf("card %+v, gets %q", e.s.Card, e.gets)
	}
	level := 7
	p := e.outs[0].(*protocol.PublicProfile)
	p.Name, p.Ratings.Xiangqi = "松风", protocol.PublicRating{Level: &level, Games: 32, Wins: 18, Draws: 3, Losses: 11}
	e.got[0](nil)
	if c := e.s.Card; c == nil || c.Profile == nil || c.Profile.Name != "松风" || *c.Profile.Ratings.Xiangqi.Level != 7 || c.Profile.Ratings.Xiangqi.Games != 32 {
		t.Fatalf("loaded card %+v", c)
	}
	// A reply for a card closed or replaced since is dropped.
	e.c.ShowCard("u2")
	e.c.HideCard()
	e.got[1](nil)
	if e.s.Card != nil {
		t.Fatalf("closed card came back: %+v", e.s.Card)
	}
	e.c.ShowCard("u3")
	e.got[2](&protocol.Error{Code: "not-found"})
	if e.s.Card != nil || !reflect.DeepEqual(e.toasts, []string{"not-found"}) {
		t.Fatalf("failed card %+v, toasts %q", e.s.Card, e.toasts)
	}
	// Closing the game closes the card.
	e.c.ShowCard("u4")
	e.c.Close()
	if e.s.Card != nil {
		t.Fatal("card outlived the game")
	}
}

// A report on its way blocks another until it ends; after a failure the user
// may try again, after a success never.
func TestReportPending(t *testing.T) {
	e := newEnv("rated")
	e.held = true
	e.c.Report("abuse", "")
	if !e.s.Reporting || e.s.Reported {
		t.Fatalf("pending: %+v", e.s)
	}
	e.c.Report("cheating", "")
	if len(e.reports) != 1 {
		t.Fatalf("a second report was sent while the first was pending: %+v", e.reports)
	}
	e.reportEnd[0](errors.New("no network"))
	if e.s.Reporting || e.s.Reported || !reflect.DeepEqual(e.toasts, []string{"unavailable"}) {
		t.Fatalf("failed: %+v, toasts %q", e.s, e.toasts)
	}
	e.c.Report("cheating", "")
	if len(e.reports) != 2 || e.reports[1].Reason != "cheating" {
		t.Fatalf("no retry after a failure: %+v", e.reports)
	}
	e.reportEnd[1](nil)
	e.c.Report("stalling", "")
	if e.s.Reporting || !e.s.Reported || len(e.reports) != 2 {
		t.Fatalf("after success: %+v, reports %d", e.s, len(e.reports))
	}
}

// A text the filter refuses is kept for the user, after the message it
// followed, with its code and no toast; it is not a delivered message.
// Other refusals stay toasts.
func TestRefusedText(t *testing.T) {
	e := newEnv("friend")
	e.handle(said("black", "", "你好"))
	e.c.Send(KindText, "臭棋篓子")
	e.reply(nil, &protocol.Error{Code: "chat-blocked"})
	want := []Refusal{{Text: "臭棋篓子", Code: "chat-blocked", After: 1}}
	if !reflect.DeepEqual(e.s.Refused, want) || len(e.s.Messages) != 1 || len(e.toasts) != 0 {
		t.Fatalf("refused %+v, messages %+v, toasts %q", e.s.Refused, e.s.Messages, e.toasts)
	}
	e.c.Send(KindText, "好")
	e.reply(nil, &protocol.Error{Code: "chat-too-fast"})
	e.c.Send(KindQuick, "hello")
	e.reply(nil, &protocol.Error{Code: "chat-blocked"})
	if len(e.s.Refused) != 1 || !reflect.DeepEqual(e.toasts, []string{"chat-too-fast", "chat-blocked"}) {
		t.Fatalf("refused %+v, toasts %q", e.s.Refused, e.toasts)
	}
	e.game("g_2", "friend", false)
	if len(e.s.Refused) != 0 {
		t.Fatal("a refusal outlived its game")
	}
}
