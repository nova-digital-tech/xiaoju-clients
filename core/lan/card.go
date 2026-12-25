package lan

import (
	"strconv"
	"strings"

	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
)

// Card is what a host announces in the local network for the list of nearby rooms.
type Card struct {
	ID       string // of the room, for as long as it is open
	Serial   int64  // grows with every change: of two cards of a room the higher counts
	Host     Profile
	Settings protocol.RoomSettings
	Full     bool // somebody sits with the host
	Playing  bool
	Locked   bool // asks for a password
	Away     bool // the host's app is in the background and may not answer
	Addrs    []string
}

// Card describes the room as it is now; what the room does not know is left out.
func (r *Room) Card() Card {
	host := Profile{Name: r.host.player.Name}
	if a := r.host.player.Avatar; a != nil {
		host.Avatar = *a
	}
	return Card{Host: host, Settings: r.settings, Full: r.guest != nil, Playing: r.playing(), Locked: r.password != ""}
}

// maxAddrs keeps the addresses within the 255 bytes of an entry of a text record.
const maxAddrs = 8

// Text is the card as a text record (platform.Nearby).
func (c Card) Text() map[string]string {
	state, flag := "", func(on bool) string {
		if on {
			return "1"
		}
		return ""
	}
	switch {
	case c.Playing:
		state = "playing"
	case c.Full:
		state = "full"
	}
	return map[string]string{
		"id": c.ID, "n": strconv.FormatInt(c.Serial, 10), "name": c.Host.Name, "avatar": c.Host.Avatar,
		"game": c.Settings.Game, "side": c.Settings.HostSide,
		"base": strconv.FormatInt(c.Settings.BaseMs, 10), "move": strconv.FormatInt(c.Settings.MoveLimitMs, 10),
		"give": strings.Join(c.Settings.Handicap, ","), "state": state, "at": Invite(c.Addrs[:min(len(c.Addrs), maxAddrs)], ""),
		"lock": flag(c.Locked), "away": flag(c.Away),
	}
}

// CardOf reads a card that any device may have sent; ok is false when it names no
// room that could be played in or no address in a local network.
func CardOf(text map[string]string) (c Card, ok bool) {
	num := func(key string) int64 { n, _ := strconv.ParseInt(text[key], 10, 64); return n }
	c = Card{
		ID: text["id"], Serial: num("n"), Host: preset(Profile{Name: text["name"], Avatar: text["avatar"]}),
		Settings: protocol.RoomSettings{Game: text["game"], HostSide: text["side"], BaseMs: num("base"), MoveLimitMs: num("move"), Handicap: []string{}},
		Playing:  text["state"] == "playing", Addrs: Addrs(text["at"]),
		Locked: text["lock"] != "", Away: text["away"] != "",
	}
	c.Full = c.Playing || text["state"] == "full"
	if text["give"] != "" {
		c.Settings.Handicap = strings.Split(text["give"], ",")
	}
	_, err := newGame(c.Settings, true, 0)
	return c, err == nil && c.ID != "" && c.Host.valid() && len(c.Addrs) > 0
}
