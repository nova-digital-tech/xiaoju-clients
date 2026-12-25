package core

import (
	"strings"
	"testing"

	"github.com/nova-digital-tech/xiaoju-clients/core/chat"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/platform/mock"
)

func heard(sc *mock.ServerConn, from, re, kind, code string) {
	push(sc, protocol.Chat{Head: protocol.Head{Type: protocol.TypeChat, Re: re}, From: from, Kind: kind, Code: code, At: serverEpoch + 1000})
}

// onlineSnaps counts the game module's snapshots a listener received.
func onlineSnaps(rec *recorder) (n int) {
	for _, l := range rec.log {
		if strings.HasPrefix(l, "snap online.Snapshot") {
			n++
		}
	}
	return n
}

// A matched game through the fake server: text is unavailable, a message of
// the opponent reaches the chat and leaves the game's snapshot alone, and
// after blocking the opponent's messages stay out of the list.
func TestChatInMatchedGame(t *testing.T) {
	c, gs, server, rec := onlineCore(t, serverGame(t, "red"))
	gs.on = func(sc *mock.ServerConn, typ, id string) {
		switch typ {
		case "chat":
			heard(sc, "red", id, chat.KindQuick, "good-move")
		case "mute-chat":
			push(sc, protocol.ChatMuted{Head: protocol.Head{Type: protocol.TypeChatMuted, Re: id}, On: true})
		}
	}
	if s := snapOf[chat.Snapshot](c); !s.Active || s.GameID != "g_1" || s.Text || s.Emoji || !s.Quick {
		t.Fatalf("matched game: %+v", s)
	}
	c.SendChat(chat.KindText, "你好")
	c.Sync()
	if last := rec.log[len(rec.log)-1]; last != note(Toast{protocol.CodeChatNotAllowed}) {
		t.Fatalf("text in a matched game: %s", last)
	}

	games := onlineSnaps(rec)
	c.SendChat(chat.KindQuick, "good-move")
	c.Sync()
	heard(server.Last(), "black", "", chat.KindQuick, "thanks")
	c.Sync()
	s := snapOf[chat.Snapshot](c)
	if len(s.Messages) != 2 || !s.Messages[0].Mine || s.Messages[1].Mine || s.Messages[1].Code != "thanks" || s.Messages[1].At != 1000 || s.Unread != 1 {
		t.Fatalf("chat: %+v", s)
	}
	if n := onlineSnaps(rec); n != games {
		t.Fatalf("chat published %d snapshots of the game", n-games)
	}

	c.MuteChat(true)
	c.Sync()
	heard(server.Last(), "black", "", chat.KindQuick, "hurry")
	c.Sync()
	if s := snapOf[chat.Snapshot](c); !s.Muted || len(s.Messages) != 2 {
		t.Fatalf("after blocking: %+v", s)
	}
	if n := onlineSnaps(rec); n != games {
		t.Fatalf("blocking published %d snapshots of the game", n-games)
	}

	// The chat goes with its game: here the session ends.
	c.post(c.signedOut)
	if s := snapOf[chat.Snapshot](c); s.Active || len(s.Messages) != 0 {
		t.Fatalf("after the game closed: %+v", s)
	}
}

func TestChatInFriendGameAndReport(t *testing.T) {
	pg := serverGame(t, "black")
	code := "1234567"
	pg.Mode, pg.RoomCode = protocol.SourceFriend, &code
	e := newAccountEnv()
	e.http.set("POST /v1/auth/sms/login", testSession(false))
	e.http.set("POST /v1/reports", "")
	c, rec := e.start(t)
	c.LoginSms("+8613800000000", "123456")
	c.Sync()
	push(e.server.Last(), protocol.GameMsg{Head: protocol.Head{Type: protocol.TypeGameStart}, Game: pg})
	c.Sync()
	if s := snapOf[chat.Snapshot](c); !s.Text || !s.Emoji || !s.Quick || s.CanReport {
		t.Fatalf("friend game: %+v", s)
	}
	n := len(rec.log)
	c.ReportOpponent("abuse", "")
	c.Sync()
	if len(rec.log) != n {
		t.Fatalf("report in a friend game: %q", rec.log[n:])
	}

	pg.GameID, pg.Mode, pg.RoomCode = "g_2", protocol.SourceRated, nil
	push(e.server.Last(), protocol.GameMsg{Head: protocol.Head{Type: protocol.TypeGameStart}, Game: pg})
	c.ReportOpponent("abuse", "")
	c.Sync()
	if s := snapOf[chat.Snapshot](c); s.GameID != "g_2" || !s.CanReport || !s.Reported {
		t.Fatalf("report: %+v", s)
	}
}
