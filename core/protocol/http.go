package protocol

import "slices"

// HTTP log-in and account (openapi.yaml; API doc §3.2, §3.3).

// Status codes the client acts on (codes.md §1).
const (
	CodeUnauthorized       = "unauthorized"
	CodeClientTooOld       = "client-too-old"
	CodeUnsupportedVersion = "unsupported-version"
	CodeUnavailable        = "unavailable"
	CodeLoginFailed        = "login-failed"
	CodeInvalidCode        = "invalid-code"
	CodeAlreadyInGame      = "already-in-game"
	CodeNotQueued          = "not-queued"
	CodeRoomNotFound       = "room-not-found"
	CodeRoomFull           = "room-full"
	// Of a Wi-Fi room only, on this client and not in codes.md.
	CodeWrongPassword     = "wrong-password"
	CodePasswordLock      = "password-lock" // after too many wrong ones, for lan.LockTime
	CodeBadMessage        = "bad-message"
	CodeAlreadyInRoom     = "already-in-room"
	CodeAlreadyQueued     = "already-queued"
	CodeNotInRoom         = "not-in-room"
	CodeNotHost           = "not-host"
	CodeNotGuest          = "not-guest"
	CodeNotReady          = "not-ready"
	CodeRoomPlaying       = "room-playing"
	CodeBadSettings       = "bad-settings"
	CodeNotInGame         = "not-in-game"
	CodeGameOver          = "game-over"
	CodeNotYourTurn       = "not-your-turn"
	CodeStaleSeq          = "stale-seq"
	CodeIllegalMove       = "illegal-move"
	CodeAskPending        = "ask-pending"
	CodeNoAsksLeft        = "no-asks-left"
	CodeTakebackDisabled  = "takeback-disabled"
	CodeNothingToTakeBack = "nothing-to-take-back"
	CodeNoPendingAsk      = "no-pending-ask"

	CodeChatNotAllowed = "chat-not-allowed"
	CodeChatTooLong    = "chat-too-long"
	CodeChatBlocked    = "chat-blocked"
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

// Session is the reply to every log-in.
type Session struct {
	Token     string `json:"token"`
	ExpiresAt int64  `json:"expiresAt"`
	Account   Me     `json:"account"`
	IsNew     bool   `json:"isNew"`
}

// Me is one's own account (the Account schema of openapi.yaml).
type Me struct {
	// ID is the account's internal id; users are shown Number.
	ID string `json:"id"`
	// Number is the user number: 7 characters, given at registration.
	Number string `json:"number"`
	// Name is the nickname.
	Name string `json:"name"`
	// Avatar is a preset avatar code (m, f, k) or the address of the WeChat or
	// QQ avatar.
	Avatar   *string  `json:"avatar"`
	Bindings []string `json:"bindings"`
	// MaskedPhone is the bound phone as the server hides it (138****5678 or
	// +65 ****5678); empty without a phone and from a server that sends none.
	// It is shown only after a check of its form, and the phone itself never
	// reaches the client.
	MaskedPhone string  `json:"maskedPhone,omitempty"`
	Ratings     Ratings `json:"ratings"`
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
	PlacementTotal int  `json:"placementTotal"` // rated games that place a player; the server's setting
	Score          *int `json:"score"`
	Level          *int `json:"level"`
	BestLevel      *int `json:"bestLevel"`
	Games          int  `json:"games"`
	Wins           int  `json:"wins"`
	Draws          int  `json:"draws"`
	Losses         int  `json:"losses"`
	// Free is the account's own record of free games (the FreeRecord schema).
	Free FreeRecord `json:"free"`
}

// FreeRecord is a record of free games; Games is the sum of the other three.
type FreeRecord struct {
	Games  int `json:"games"`
	Wins   int `json:"wins"`
	Draws  int `json:"draws"`
	Losses int `json:"losses"`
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

// AppVersion is the reply of GET /v1/app/version (API doc §3.7); DownloadURL is nil when
// the server has none.
type AppVersion struct {
	Platform      string  `json:"platform"`
	MinVersion    string  `json:"minVersion"`
	LatestVersion string  `json:"latestVersion"`
	DownloadURL   *string `json:"downloadUrl"`
}

// Saved games (openapi.yaml, records; API doc §3.5).

// Sources of a saved game (the RecordSource schema).
const (
	SourceRated      = "rated"
	SourceFree       = "free"
	SourceFriend     = "friend"
	SourceComputer   = "computer"
	SourceSimulation = "simulation"
)

// RecordResult is how a game ended. Winner is "red" or "black", nil for a
// draw or no result; Reason is an end reason of codes.md §2, nil if none.
type RecordResult struct {
	Winner *string `json:"winner"`
	Reason *string `json:"reason"`
}

func (r RecordResult) Clone() RecordResult {
	return RecordResult{clonePtr(r.Winner), clonePtr(r.Reason)}
}

// RecordInput saves a game (POST /v1/records).
type RecordInput struct {
	Name     string         `json:"name"`
	Source   string         `json:"source"`
	StartFEN string         `json:"startFen"`
	Moves    []string       `json:"moves"`
	Result   RecordResult   `json:"result"`
	Players  BySide[string] `json:"players"`
	PlayedAt int64          `json:"playedAt"`
}

// RecordSummary is a saved game in the list, without its moves.
type RecordSummary struct {
	ID       string         `json:"id"`
	Name     string         `json:"name"`
	Source   string         `json:"source"`
	Result   RecordResult   `json:"result"`
	Players  BySide[string] `json:"players"`
	PlayedAt int64          `json:"playedAt"`
	SavedAt  int64          `json:"savedAt"`
}

func (r RecordSummary) Clone() RecordSummary {
	r.Result = r.Result.Clone()
	return r
}

// Record is a saved game with all its moves.
type Record struct {
	RecordSummary
	StartFEN string   `json:"startFen"`
	Moves    []string `json:"moves"`
}

func (r Record) Clone() Record {
	r.RecordSummary = r.RecordSummary.Clone()
	r.Moves = slices.Clone(r.Moves)
	return r
}

// RecordPage is one page of GET /v1/records; NextCursor is nil on the last.
type RecordPage struct {
	Items      []RecordSummary `json:"items"`
	NextCursor *string         `json:"nextCursor"`
}

// RecordRename renames a saved game (PATCH /v1/records/{id}).
type RecordRename struct {
	Name string `json:"name"`
}

// Reports (openapi.yaml; API doc §3.6).

// ReportRequest reports the opponent of a game.
type ReportRequest struct {
	GameID string  `json:"gameId"`
	Reason string  `json:"reason"`
	Note   *string `json:"note"`
}

// PublicProfile is another player's public profile (GET /v1/players/{id}),
// shown on the player card.
type PublicProfile struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Avatar  *string `json:"avatar"`
	Ratings struct {
		Xiangqi PublicRating `json:"xiangqi"`
		Jieqi   PublicRating `json:"jieqi"`
	} `json:"ratings"`
}

// Clone returns a copy that shares nothing mutable.
func (p PublicProfile) Clone() PublicProfile {
	p.Avatar = clonePtr(p.Avatar)
	p.Ratings.Xiangqi.Level, p.Ratings.Jieqi.Level = clonePtr(p.Ratings.Xiangqi.Level), clonePtr(p.Ratings.Jieqi.Level)
	return p
}

// PublicRating is one game's public rank and record; Level is nil before
// placement.
type PublicRating struct {
	Level  *int `json:"level"`
	Games  int  `json:"games"`
	Wins   int  `json:"wins"`
	Draws  int  `json:"draws"`
	Losses int  `json:"losses"`
}
