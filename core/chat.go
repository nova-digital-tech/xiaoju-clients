package core

import "github.com/nova-digital-tech/xiaoju-clients/core/chat"

// The UI's calls into the chat of the online game. Each change publishes a
// new chat.Snapshot; a refusal raises a Toast with its status code.

// SendChat sends a message of kind (chat.KindText, KindEmoji, KindQuick):
// content is the text, or the code of the emoji or quick phrase.
func (c *Core) SendChat(kind, content string) { c.post(func() { c.chat.Send(kind, content) }) }

// MuteChat blocks or unblocks the opponent's messages for this game.
func (c *Core) MuteChat(on bool) { c.post(func() { c.chat.Mute(on) }) }

// SetChatOpen tells the core the chat is shown or was closed; messages that
// arrive while it is not shown count as unread.
func (c *Core) SetChatOpen(open bool) { c.post(func() { c.chat.SetOpen(open) }) }

// ReportOpponent reports the opponent of a matched game; note may be empty.
func (c *Core) ReportOpponent(reason, note string) { c.post(func() { c.chat.Report(reason, note) }) }

// ShowPlayer opens the card of the game's player with the account id id.
func (c *Core) ShowPlayer(id string) { c.post(func() { c.chat.ShowCard(id) }) }

// HidePlayer closes the player card.
func (c *Core) HidePlayer() { c.post(c.chat.HideCard) }

func (c *Core) newChat() *chat.Chat {
	return chat.New(chat.Config{
		Request: c.wsRequest,
		Do:      c.request,
		Local:   func(serverMs int64) int64 { return c.localTime(serverMs).UnixMilli() },
		Publish: func(s chat.Snapshot) { publish(c, s) },
		Toast:   func(code string) { c.notify(Toast{code}) },
	})
}
