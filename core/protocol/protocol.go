// Package protocol holds hand-written Go types for the messages of the online
// protocol (spec/ws.md). Nullable fields are pointers; a field the protocol
// always sends, null included, has no omitempty, so a decoded message
// encodes back to the same JSON.
package protocol

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"slices"
)

// Version is the protocol version this client speaks.
const Version = 1

// Message types (the "type" field).
const (
	TypeHello          = "hello"
	TypeHelloOK        = "hello-ok"
	TypeError          = "error"
	TypePing           = "ping"
	TypePong           = "pong"
	TypeMatch          = "match"
	TypeQueued         = "queued"
	TypeCancelMatch    = "cancel-match"
	TypeMatchCancelled = "match-cancelled"
	TypeCreateRoom     = "create-room"
	TypeJoinRoom       = "join-room"
	TypeReady          = "ready"
	TypeUpdateRoom     = "update-room"
	TypeStartRoom      = "start-room"
	TypeLeaveRoom      = "leave-room"
	TypeCloseRoom      = "close-room"
	TypeRoom           = "room"
	TypeRoomLeft       = "room-left"
	TypeRoomClosed     = "room-closed"
	TypeGameStart      = "game-start"
	TypeGame           = "game"
	TypeGetGame        = "get-game"
	TypeMove           = "move"
	TypeSync           = "sync"
	TypeSteps          = "steps"
	TypeResign         = "resign"
	TypeQuit           = "quit"
	TypePresence       = "presence"
	TypeAsk            = "ask"
	TypeAsked          = "asked"
	TypeWithdrawAsk    = "withdraw-ask"
	TypeAnswer         = "answer"
	TypeAskClosed      = "ask-closed"
	TypeTakeback       = "takeback"
	TypeChat           = "chat"
	TypeMuteChat       = "mute-chat"
	TypeChatMuted      = "chat-muted"
	TypeGameEnd        = "game-end"
)

// Received holds the types the client can receive, as replies or pushes.
// Anything else is ignored (ws.md 1.3).
var Received = map[string]bool{
	TypeHelloOK: true, TypeError: true, TypePong: true, TypeQueued: true,
	TypeMatchCancelled: true, TypeRoom: true, TypeRoomLeft: true, TypeRoomClosed: true,
	TypeGameStart: true, TypeGame: true, TypeMove: true, TypeSteps: true,
	TypePresence: true, TypeAsked: true, TypeAskClosed: true, TypeTakeback: true,
	TypeChat: true, TypeChatMuted: true, TypeGameEnd: true,
}

// Close codes of the long connection (ws.md 2.3).
const (
	CloseIdle         = 4001 // idle time-out: reconnect
	CloseReplaced     = 4002 // the account connected elsewhere: do not reconnect
	CloseUnauthorized = 4003 // token invalid or expired: back to log-in
	CloseUnavailable  = 4004 // server unavailable: reconnect later
	CloseTooOld       = 4005 // client too old: do not reconnect
)

// Where the account stands at the handshake (hello-ok's resume).
const (
	ResumeNone  = "none"
	ResumeQueue = "queue"
	ResumeRoom  = "room"
	ResumeGame  = "game"
)

// Phases of a friend room.
const (
	PhaseWaiting = "waiting"
	PhasePlaying = "playing"
)

// Head is the part every message has: the type, and the id of a request or
// the re of a reply. A pushed message has neither. Messages without fields of
// their own (cancel-match, start-room, leave-room, close-room, get-game,
// resign, quit, withdraw-ask, ping, match-cancelled, room-left, room-closed)
// are a bare Head.
type Head struct {
	Type string `json:"type"`
	ID   string `json:"id,omitempty"`
	Re   string `json:"re,omitempty"`
}

// SetID sets the request id; the connection module calls it when sending.
func (h *Head) SetID(id string) { h.ID = id }

// Error is the failed reply to a request (ws.md 1.3), and the body of a
// failed HTTP request.
type Error struct {
	Head
	Code    string         `json:"code"`
	Params  map[string]any `json:"params"`
	Message string         `json:"message"`
}

func (e *Error) Error() string { return fmt.Sprintf("%s: %s", e.Code, e.Message) }

// CodeOf is the status code to show for a failed request: the server's, or
// unavailable when no answer came (not connected, time-out, connection lost),
// which no status code covers.
func CodeOf(err error) string {
	var e *Error
	if errors.As(err, &e) && e.Code != "" {
		return e.Code
	}
	return CodeUnavailable
}

// Answered reports whether err is the server's answer; false when none came, so that the
// server may or may not have done what was asked.
func Answered(err error) bool {
	var e *Error
	return errors.As(err, &e)
}

// CodeStorageFailed is a code of this client only, not of codes.md: something could not be
// kept on this device.
const CodeStorageFailed = "storage-failed"

// Codes of this client only, for the phone numbers the log-in page remembers
// (account.Remembered): they could not be read, the one just logged in could
// not be saved, one could not be removed, and they could not be cleared.
const (
	CodeHistoryUnread    = "history-unread"
	CodeHistoryUnsaved   = "history-unsaved"
	CodeHistoryKept      = "history-kept"
	CodeHistoryUncleared = "history-uncleared"
)

// Shown is the status code to show for the result of a request, and false when
// nothing is shown: no error, or unauthorized, which ends the session and shows
// log-in instead.
func Shown(err error) (string, bool) {
	if err == nil {
		return "", false
	}
	code := CodeOf(err)
	return code, code != CodeUnauthorized
}

// Do makes an HTTP request and calls done on the core's queue (conn.Conn.Do).
type Do func(method, path string, query url.Values, in, out any, done func(error))

// BySide holds one value for each side.
type BySide[T any] struct {
	Red   T `json:"red"`
	Black T `json:"black"`
}

// Session (ws.md 2).

type Hello struct {
	Head
	V     int      `json:"v"`
	Token string   `json:"token"`
	App   HelloApp `json:"app"`
	Core  string   `json:"core"`
}

type HelloApp struct {
	Platform string `json:"platform"`
	Version  string `json:"version"`
}

type HelloOK struct {
	Head
	V       int     `json:"v"`
	Now     int64   `json:"now"`
	Account Account `json:"account"`
	Resume  string  `json:"resume"`
}

type Account struct {
	ID string `json:"id"`
}

type Pong struct {
	Head
	Now int64 `json:"now"`
}

// Matching (ws.md 3).

type Match struct {
	Head
	Game string `json:"game"`
	Mode string `json:"mode"`
}

type Queued struct {
	Head
	Game  string `json:"game"`
	Mode  string `json:"mode"`
	Since int64  `json:"since"`
}

// Friend rooms (ws.md 4).

type RoomSettings struct {
	Game        string   `json:"game"`
	HostSide    string   `json:"hostSide"`
	BaseMs      int64    `json:"baseMs"`
	MoveLimitMs int64    `json:"moveLimitMs"`
	Handicap    []string `json:"handicap"`
}

// Same reports whether the two settings make the same game: the pieces given
// are a set, whatever order they are listed in.
func (s RoomSettings) Same(o RoomSettings) bool {
	a, b := slices.Sorted(slices.Values(s.Handicap)), slices.Sorted(slices.Values(o.Handicap))
	return s.Game == o.Game && s.HostSide == o.HostSide && s.BaseMs == o.BaseMs && s.MoveLimitMs == o.MoveLimitMs && slices.Equal(a, b)
}

type Room struct {
	Code     string       `json:"code"`
	Phase    string       `json:"phase"`
	Settings RoomSettings `json:"settings"`
	Host     RoomHost     `json:"host"`
	Guest    *RoomGuest   `json:"guest"`
}

// Clone returns a copy that shares nothing mutable.
func (r Room) Clone() Room {
	r.Settings.Handicap = slices.Clone(r.Settings.Handicap)
	r.Host.Player = r.Host.Player.Clone()
	if r.Guest != nil {
		g := *r.Guest
		g.Player = g.Player.Clone()
		r.Guest = &g
	}
	return r
}

type RoomHost struct {
	Player Player `json:"player"`
	Online bool   `json:"online"`
}

type RoomGuest struct {
	Player Player `json:"player"`
	Online bool   `json:"online"`
	Ready  bool   `json:"ready"`
}

// CreateRoom is create-room; UpdateRoom is update-room.
type CreateRoom struct {
	Head
	Settings RoomSettings `json:"settings"`
}

type UpdateRoom = CreateRoom

type JoinRoom struct {
	Head
	Code string `json:"code"`
}

type Ready struct {
	Head
	Ready bool `json:"ready"`
}

// RoomMsg is the room message: a reply or a push with the whole room.
type RoomMsg struct {
	Head
	Room Room `json:"room"`
}

// Games (ws.md 5).

type Player struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Avatar *string `json:"avatar"`
	Level  *int    `json:"level"`
}

func (p Player) Clone() Player {
	p.Avatar, p.Level = clonePtr(p.Avatar), clonePtr(p.Level)
	return p
}

type Clock struct {
	RedMs        int64   `json:"redMs"`
	BlackMs      int64   `json:"blackMs"`
	RedByoyomi   bool    `json:"redByoyomi"`
	BlackByoyomi bool    `json:"blackByoyomi"`
	Active       *string `json:"active"`
	DeadlineAt   *int64  `json:"deadlineAt"` // nil while no side is timed
	Flagged      *string `json:"flagged"`
}

type Step struct {
	Ply      int     `json:"ply"`
	Move     string  `json:"move"`
	Side     string  `json:"side"`
	Captured *string `json:"captured"`
	Check    bool    `json:"check"`
	Revealed *string `json:"revealed"`
	Clock    Clock   `json:"clock"`
}

type Control struct {
	BaseMs      int64 `json:"baseMs"`
	MoveLimitMs int64 `json:"moveLimitMs"`
	ByoyomiMs   int64 `json:"byoyomiMs"`
	IncrementMs int64 `json:"incrementMs"`
}

type AsksLeft struct {
	Draw     int `json:"draw"`
	Takeback int `json:"takeback"`
}

type PendingAsk struct {
	Kind      string `json:"kind"`
	From      string `json:"from"`
	ExpiresAt int64  `json:"expiresAt"`
}

type Requests struct {
	Left    BySide[AsksLeft] `json:"left"`
	Pending *PendingAsk      `json:"pending"`
}

type Status struct {
	Over   bool    `json:"over"`
	Winner *string `json:"winner"`
	Reason *string `json:"reason"`
}

// Digest is the check value of ws.md 5.4 for a position and a status.
func Digest(gameID string, seq int, fen string, s Status) string {
	str := func(p *string) string {
		if p == nil {
			return ""
		}
		return *p
	}
	sum := sha256.Sum256(fmt.Appendf(nil, "%s|%d|%s|%t|%s|%s", gameID, seq, fen, s.Over, str(s.Winner), str(s.Reason)))
	return hex.EncodeToString(sum[:])[:32]
}

// ReasonVoid is an end of Wi-Fi play only, not of codes.md: a device did not come back, so
// the game has no result and is not recorded.
const ReasonVoid = "void"

// Deal is the jieqi deal: the commitment during the game, start and salt after it.
type Deal struct {
	Commitment string  `json:"commitment"`
	Start      *string `json:"start"`
	Salt       *string `json:"salt"`
}

// Game is the full snapshot of one game, as seen by the receiver.
type Game struct {
	GameID    string         `json:"gameId"`
	Game      string         `json:"game"`
	Mode      string         `json:"mode"`
	RoomCode  *string        `json:"roomCode"`
	You       string         `json:"you"`
	Players   BySide[Player] `json:"players"`
	Online    BySide[bool]   `json:"online"`
	Control   Control        `json:"control"`
	StartFen  string         `json:"startFen"`
	Seq       int            `json:"seq"`
	Fen       string         `json:"fen"`
	Steps     []Step         `json:"steps"`
	Clock     Clock          `json:"clock"`
	Requests  Requests       `json:"requests"`
	ChatMuted bool           `json:"chatMuted"`
	Status    Status         `json:"status"`
	Digest    string         `json:"digest"`
	Deal      *Deal          `json:"deal"`
}

// GameMsg is game-start or game: a message carrying a whole Game.
type GameMsg struct {
	Head
	Game Game `json:"game"`
}

// MoveRequest is the move request; Move is its reply and push.
type MoveRequest struct {
	Head
	Seq  int    `json:"seq"`
	Move string `json:"move"`
}

type Move struct {
	Head
	Seq    int    `json:"seq"`
	Step   Step   `json:"step"`
	Fen    string `json:"fen"`
	Clock  Clock  `json:"clock"`
	Digest string `json:"digest"`
}

type Sync struct {
	Head
	FromSeq int `json:"fromSeq"`
}

type Steps struct {
	Head
	FromSeq int    `json:"fromSeq"`
	Seq     int    `json:"seq"`
	Steps   []Step `json:"steps"`
	Fen     string `json:"fen"`
	Clock   Clock  `json:"clock"`
	Digest  string `json:"digest"`
}

type Presence struct {
	Head
	Side      string `json:"side"`
	Online    bool   `json:"online"`
	ForfeitAt *int64 `json:"forfeitAt"`
}

// Game requests (ws.md 6).

type Ask struct {
	Head
	Kind string `json:"kind"`
}

type Asked struct {
	Head
	Kind      string           `json:"kind"`
	From      string           `json:"from"`
	ExpiresAt int64            `json:"expiresAt"`
	Left      BySide[AsksLeft] `json:"left"`
}

type Answer struct {
	Head
	Accept bool `json:"accept"`
}

type AskClosed struct {
	Head
	Kind    string `json:"kind"`
	From    string `json:"from"`
	Outcome string `json:"outcome"`
}

type Takeback struct {
	Head
	Seq     int    `json:"seq"`
	Removed int    `json:"removed"`
	Fen     string `json:"fen"`
	Clock   Clock  `json:"clock"`
	Digest  string `json:"digest"`
}

// Chat (ws.md 7). ChatRequest is the chat request; Chat is its reply and push.

type ChatRequest struct {
	Head
	Kind string `json:"kind"`
	Code string `json:"code,omitempty"`
	Text string `json:"text,omitempty"`
}

type Chat struct {
	Head
	From string `json:"from"`
	Kind string `json:"kind"`
	Code string `json:"code,omitempty"`
	Text string `json:"text,omitempty"`
	At   int64  `json:"at"`
}

type MuteChat struct {
	Head
	On bool `json:"on"`
}

type ChatMuted = MuteChat

// End (ws.md 8).

type GameEnd struct {
	Head
	GameID string  `json:"gameId"`
	Winner *string `json:"winner"`
	Reason string  `json:"reason"`
	Seq    int     `json:"seq"`
	Digest string  `json:"digest"`
	Rating *Rating `json:"rating"`
	Deal   *Deal   `json:"deal"`
}

type Rating struct {
	Placed      bool      `json:"placed"`
	Placement   Placement `json:"placement"`
	ScoreBefore *int      `json:"scoreBefore"`
	ScoreAfter  *int      `json:"scoreAfter"`
	LevelBefore *int      `json:"levelBefore"`
	LevelAfter  *int      `json:"levelAfter"`
}

type Placement struct {
	Done  int `json:"done"`
	Total int `json:"total"`
}
