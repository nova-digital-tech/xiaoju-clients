package protocol

import "slices"

// HTTP log-in and account (openapi.yaml; API doc §3.2, §3.3).

// Status codes the client acts on (codes.md §1).
const (
	CodeUnauthorized  = "unauthorized"
	CodeUnavailable   = "unavailable"
	CodeLoginFailed   = "login-failed"
	CodeAlreadyInGame = "already-in-game"
	CodeNotQueued     = "not-queued"
	CodeRoomNotFound  = "room-not-found"
)

// Log-in methods that can be bound (codes.md §5).
const (
	MethodPhone  = "phone"
	MethodWeChat = "wechat"
	MethodQQ     = "qq"
)

// Purposes of an SMS code.
const (
	PurposeLogin = "login"
	PurposeBind  = "bind"
)

// CredentialRequest carries the credential of the one-tap SDK or the QQ SDK.
type CredentialRequest struct {
	Credential string `json:"credential"`
}

// WechatCodeRequest carries the code of the WeChat SDK.
type WechatCodeRequest struct {
	Code string `json:"code"`
}

// SmsCodeRequest logs in or binds with a phone number and its SMS code.
type SmsCodeRequest struct {
	Phone string `json:"phone"`
	Code  string `json:"code"`
}

type SmsSendRequest struct {
	Phone   string `json:"phone"`
	Purpose string `json:"purpose"`
}

type SmsSent struct {
	RetryAfterMs int64 `json:"retryAfterMs"`
}

type GuestRequest struct {
	GuestID string `json:"guestId"`
}

// Session is the reply to every log-in.
type Session struct {
	Token     string `json:"token"`
	ExpiresAt int64  `json:"expiresAt"`
	Account   Me     `json:"account"`
	IsNew     bool   `json:"isNew"`
}

// Me is one's own account (the Account schema of openapi.yaml).
type Me struct {
	ID string `json:"id"`
	// Name is the nickname.
	Name string `json:"name"`
	// Avatar is a preset avatar code (m, f) or the address of the WeChat or
	// QQ avatar; nil for a guest.
	Avatar   *string  `json:"avatar"`
	Guest    bool     `json:"guest"`
	Bindings []string `json:"bindings"`
	Ratings  Ratings  `json:"ratings"`
}

// Clone returns a copy that shares nothing mutable.
func (m Me) Clone() Me {
	m.Avatar = clonePtr(m.Avatar)
	m.Bindings = slices.Clone(m.Bindings)
	m.Ratings = Ratings{m.Ratings.Xiangqi.Clone(), m.Ratings.Jieqi.Clone()}
	return m
}

type Ratings struct {
	Xiangqi Strength `json:"xiangqi"`
	Jieqi   Strength `json:"jieqi"`
}

// Strength is the rating information of one game (the Rating schema of
// openapi.yaml). Score, Level and BestLevel are nil before placement.
type Strength struct {
	Placed         bool `json:"placed"`
	PlacementGames int  `json:"placementGames"`
	Score          *int `json:"score"`
	Level          *int `json:"level"`
	BestLevel      *int `json:"bestLevel"`
	Games          int  `json:"games"`
	Wins           int  `json:"wins"`
	Draws          int  `json:"draws"`
	Losses         int  `json:"losses"`
}

func (s Strength) Clone() Strength {
	s.Score, s.Level, s.BestLevel = clonePtr(s.Score), clonePtr(s.Level), clonePtr(s.BestLevel)
	return s
}

// UpdateMe changes the nickname, the avatar or both; nil fields are left out.
type UpdateMe struct {
	Name   *string `json:"name,omitempty"`
	Avatar *string `json:"avatar,omitempty"`
}

func clonePtr[T any](p *T) *T {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

// Mode information (openapi.yaml; API doc §3.4).

// PlacementTotal is the number of rated games that place a player (the
// Rating schema of openapi.yaml).
const PlacementTotal = 5

// Modes is the reply of GET /v1/modes.
type Modes struct {
	Modes  []ModeRule    `json:"modes"`
	Friend FriendOptions `json:"friend"`
}

// ModeRule is the rules of one matched mode: a game and rated or free.
type ModeRule struct {
	Game        string `json:"game"`
	Mode        string `json:"mode"`
	BaseMs      int64  `json:"baseMs"`
	MoveLimitMs int64  `json:"moveLimitMs"`
	Takeback    bool   `json:"takeback"`
}

// FriendOptions is what a friend room may choose from; a move limit of 0
// means none.
type FriendOptions struct {
	BaseMs      []int64 `json:"baseMs"`
	MoveLimitMs []int64 `json:"moveLimitMs"`
}
