// Package chat is the chat of an online game (client doc §6, 聊天; api/ws.md
// §7): send, receive, the unread mark, blocking the opponent, and reporting
// the opponent over HTTP (API doc §3.6), and the player card, with a player's
// public profile (product doc §11.1). A friend game allows text, emoji and
// quick phrases; a matched game quick phrases only.
//
// All methods and callbacks run on the core's queue.
package chat

import (
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"unicode/utf8"

	"github.com/nova-digital-tech/xiaoju-clients/core/conn"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
)

// Kinds of message (ws.md 7.2).
const (
	KindText  = "text"
	KindEmoji = "emoji"
	KindQuick = "quick"
)

// MaxText is the longest text, in characters (ws.md 7.2).
const MaxText = 50

// Message is one chat message. A text has Text; an emoji or a quick phrase
// has Code, which the UI shows in its own language.
type Message struct {
	Mine       bool
	Kind       string
	Code, Text string
	At         int64 // the device's time, in milliseconds since the epoch
}

// Snapshot is the chat of the open online game; the zero Snapshot means none.
type Snapshot struct {
	Active bool
	GameID string
	// Text, Emoji and Quick tell what this game allows to be sent.
	Text, Emoji, Quick bool
	// CanReport: the opponent can be reported, in matched games only.
	// Reporting: a report is on its way, and no other is sent meanwhile.
	// Reported: a report of this game was received by the server.
	CanReport, Reporting, Reported bool
	// Muted: the opponent's messages are blocked for this game.
	Muted bool
	// shortcut: the list keeps every message of the game and is copied on each publish; cap it if games with thousands of messages are ever seen.
	Messages []Message
	// Refused are the user's texts the server's filter refused (chat-blocked):
	// never delivered, shown to the user only, each after the message it
	// followed.
	Refused []Refusal
	// Unread counts the opponent's messages that arrived while the chat was
	// not shown (SetOpen); the UI marks the chat button when it is not 0.
	Unread int
	// Card is the player card open over the game, nil for none.
	Card *Card
}

// Refusal is a text of the user's that was not sent: Code is the server's
// status code, After how many of Messages came before it.
type Refusal struct {
	Text, Code string
	After      int
}

// Card is the player card of one of the game's players.
type Card struct {
	ID string // the account's internal id
	// Profile is the player's public profile, nil until the server sent it.
	Profile *protocol.PublicProfile
}

// Clone returns a copy that shares nothing with s.
func (s Snapshot) Clone() Snapshot {
	s.Messages = slices.Clone(s.Messages)
	s.Refused = slices.Clone(s.Refused)
	if s.Card != nil {
		card := *s.Card
		if card.Profile != nil {
			p := card.Profile.Clone()
			card.Profile = &p
		}
		s.Card = &card
	}
	return s
}

// Do makes an HTTP request and calls done on the queue (conn.Conn.Do).
type Do func(method, path string, query url.Values, in, out any, done func(error))

type Config struct {
	// Request sends a message on the long connection (conn.Conn.Request).
	Request func(conn.Request, conn.Done)
	Do      Do
	// Local turns a time of the server into the device's time, both in
	// milliseconds since the epoch.
	Local   func(serverMs int64) int64
	Publish func(Snapshot)
	// Toast reports a failure by its status code.
	Toast func(code string)
}

// Chat is the chat module.
type Chat struct {
	cfg  Config
	s    Snapshot
	you  string // the user's side in the game, as the server names it
	open bool   // the UI is showing the chat
}

func New(cfg Config) *Chat { return &Chat{cfg: cfg} }

// Handle takes a message of the server. game-start and game open the chat of
// their game; a game already open keeps its messages, since the server sends
// none again after a reconnect (ws.md 7.3). chat is a message of either
// side. Everything else is ignored. data is read during the call only.
func (c *Chat) Handle(data []byte) {
	var h protocol.Head
	if json.Unmarshal(data, &h) != nil {
		return
	}
	switch h.Type {
	case protocol.TypeGameStart, protocol.TypeGame:
		var m protocol.GameMsg
		if json.Unmarshal(data, &m) != nil {
			return
		}
		g := m.Game
		if !c.s.Active || c.s.GameID != g.GameID {
			// Anything but a friend game is a matched one: quick phrases only.
			friend := g.Mode == protocol.SourceFriend
			c.s = Snapshot{Active: true, GameID: g.GameID, Text: friend, Emoji: friend, Quick: true, CanReport: !friend}
		}
		c.you, c.s.Muted = g.You, g.ChatMuted
		c.cfg.Publish(c.s)
	case protocol.TypeChat:
		var m protocol.Chat
		if json.Unmarshal(data, &m) != nil || !c.s.Active {
			return
		}
		mine := m.From == c.you
		if c.s.Muted && !mine {
			return // the server stops forwarding; one already on its way is dropped here
		}
		c.s.Messages = append(c.s.Messages, Message{Mine: mine, Kind: m.Kind, Code: m.Code, Text: m.Text, At: c.cfg.Local(m.At)})
		if !mine && !c.open {
			c.s.Unread++
		}
		c.cfg.Publish(c.s)
	}
}

// Send sends a message of kind: content is the text of a KindText, else the
// code of the emoji or quick phrase. What the game does not allow is refused
// here with the server's status code and not sent.
func (c *Chat) Send(kind, content string) {
	if !c.s.Active || content == "" {
		return
	}
	allowed := map[string]bool{KindText: c.s.Text, KindEmoji: c.s.Emoji, KindQuick: c.s.Quick}[kind]
	m := &protocol.ChatRequest{Head: protocol.Head{Type: protocol.TypeChat}, Kind: kind, Code: content}
	if kind == KindText {
		m.Code, m.Text = "", content
	}
	switch {
	case !allowed:
		c.cfg.Toast(protocol.CodeChatNotAllowed)
	case utf8.RuneCountInString(m.Text) > MaxText:
		c.cfg.Toast(protocol.CodeChatTooLong)
	default:
		c.request(m, func(code string) bool {
			if kind != KindText || code != protocol.CodeChatBlocked {
				return false
			}
			c.s.Refused = append(c.s.Refused, Refusal{Text: content, Code: code, After: len(c.s.Messages)})
			c.cfg.Publish(c.s)
			return true
		})
	}
}

// Mute blocks (true) or unblocks the opponent's messages for this game.
func (c *Chat) Mute(on bool) {
	if c.s.Active {
		c.request(&protocol.MuteChat{Head: protocol.Head{Type: protocol.TypeMuteChat}, On: on}, nil)
	}
}

// request sends m for the open game. The reply is the user's own message or
// chat-muted; a refusal becomes a toast unless refused, when not nil, takes
// its status code and returns true.
func (c *Chat) request(m conn.Request, refused func(code string) bool) {
	id := c.s.GameID
	c.cfg.Request(m, func(data []byte, err error) {
		if !c.s.Active || c.s.GameID != id {
			return
		}
		if err != nil {
			if code := protocol.CodeOf(err); refused == nil || !refused(code) {
				c.cfg.Toast(code)
			}
			return
		}
		var muted protocol.ChatMuted
		if json.Unmarshal(data, &muted) == nil && muted.Type == protocol.TypeChatMuted {
			c.s.Muted = muted.On
			c.cfg.Publish(c.s)
			return
		}
		c.Handle(data)
	})
}

// SetOpen tells the module the UI shows the chat (true) or closed it. While
// it is shown nothing counts as unread.
func (c *Chat) SetOpen(open bool) {
	c.open = open
	if open && c.s.Unread != 0 {
		c.s.Unread = 0
		c.cfg.Publish(c.s)
	}
}

// Report reports the opponent of the open game with a reason code and an
// optional note; the server attaches the game's chat. Only a matched game
// can be reported, and once; while a report is on its way another is not
// sent, and after a failure the user may try again.
func (c *Chat) Report(reason, note string) {
	if !c.s.Active || !c.s.CanReport || c.s.Reporting || c.s.Reported {
		return
	}
	c.s.Reporting = true
	c.cfg.Publish(c.s)
	id := c.s.GameID
	in := protocol.ReportRequest{GameID: id, Reason: reason}
	if note != "" {
		in.Note = &note
	}
	c.cfg.Do(http.MethodPost, "/v1/reports", nil, in, nil, func(err error) {
		// unauthorized ends the session in the core, which shows log-in.
		if code := protocol.CodeOf(err); err != nil && code != protocol.CodeUnauthorized {
			c.cfg.Toast(code)
		}
		if c.s.Active && c.s.GameID == id {
			c.s.Reporting, c.s.Reported = false, err == nil
			c.cfg.Publish(c.s)
		}
	})
}

// ShowCard opens the card of the game's player with the account id id and
// asks the server for the player's public profile. A failure closes the card
// and shows a toast.
func (c *Chat) ShowCard(id string) {
	if !c.s.Active || id == "" {
		return
	}
	card := &Card{ID: id}
	c.s.Card = card
	c.cfg.Publish(c.s)
	var p protocol.PublicProfile
	c.cfg.Do(http.MethodGet, "/v1/players/"+url.PathEscape(id), nil, nil, &p, func(err error) {
		if c.s.Card != card { // closed, or another card opened since
			return
		}
		if err != nil {
			if code := protocol.CodeOf(err); code != protocol.CodeUnauthorized {
				c.cfg.Toast(code)
			}
			c.s.Card = nil
		} else {
			c.s.Card = &Card{ID: id, Profile: &p}
		}
		c.cfg.Publish(c.s)
	})
}

// HideCard closes the player card.
func (c *Chat) HideCard() {
	if c.s.Card != nil {
		c.s.Card = nil
		c.cfg.Publish(c.s)
	}
}

// Close ends the chat: the game was closed or the session ended.
func (c *Chat) Close() {
	c.open = false
	if c.s.Active {
		c.s = Snapshot{}
		c.cfg.Publish(c.s)
	}
}
