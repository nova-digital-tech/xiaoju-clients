// Package account is the account module: the session found at start, the four
// log-ins, the first-log-in profile, the profile, binding and unbinding, and
// logging out (client doc §4, §6; API doc §3.2, §3.3); and what the device
// keeps of a user without an account (Local). The session token is kept only
// in secure storage.
//
// All methods and callbacks run on the core's queue.
package account

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/url"
	"slices"
	"time"

	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/platform"
)

const (
	KeySession = "session" // in secure storage
	KeyLocal   = "local"   // in plain storage
)

// InviteAfter is the game against the computer after which a user without an
// account is told, once, what an account is for (product doc §4.5).
const InviteAfter = 3

// Local is what this device keeps of its user, whether or not they have an
// account (product doc §4.5). It never leaves the device by itself.
type Local struct {
	// Agreed: the user agreed to the two agreements. Nothing is sent to the
	// server before.
	Agreed bool `json:"agreed"`
	// Name and Avatar, a preset code, are those used without an account; empty
	// until the user confirmed them.
	Name   string `json:"name"`
	Avatar string `json:"avatar"`
	// WasName and WasAvatar are those of the account last logged out of, while
	// the device has none of its own: they are offered for these.
	WasName   string `json:"wasName,omitempty"`
	WasAvatar string `json:"wasAvatar,omitempty"`
	// Games counts the finished games against the computer without an account,
	// up to one more than InviteAfter.
	Games int `json:"games"`
}

// DefaultName is a nickname to offer: 棋友 and four digits, as the server
// names a new account.
func DefaultName() string { return fmt.Sprintf("棋友%04d", rand.IntN(10000)) }

// State is where the account stands.
type State int

const (
	SignedOut State = iota // without an account: only what works on this device
	SignedIn
)

// Snapshot is what the account module publishes.
type Snapshot struct {
	State State
	// Me is the account signed in; nil when signed out.
	Me    *protocol.Me
	Local Local
	// Busy is true while a log-in or an account request is under way; other
	// calls are ignored meanwhile.
	Busy bool
	// SmsResendAt is when another SMS code may be asked for; zero before any.
	SmsResendAt time.Time
	// WeChat and QQ say whether the device offers that log-in method.
	WeChat, QQ bool
	// History is the phone numbers that logged in on this device, the last
	// first. HistoryUnread: it could not be read, and shows as empty.
	History       []Remembered
	HistoryUnread bool
}

func (s Snapshot) Clone() Snapshot {
	if s.Me != nil {
		me := s.Me.Clone()
		s.Me = &me
	}
	s.History = slices.Clone(s.History)
	return s
}

// Invite says whether to tell the user, after the game just ended, what an
// account is for.
func (s Snapshot) Invite() bool { return s.State == SignedOut && s.Local.Games == InviteAfter }

// Events are the module's callbacks to the core; any may be nil.
type Events struct {
	// SignedIn follows a log-in (restored false) or the session found at
	// start (restored true). isNew asks for the first-log-in profile.
	SignedIn func(id string, isNew, restored bool)
	// SignedOut follows Logout.
	SignedOut func()
	// Toast reports a failure by its status code.
	Toast func(code string)
}

type Config struct {
	Secure  platform.SecureStorage
	Storage platform.Storage
	Login   platform.Login // callbacks on the queue
	Clock   platform.Clock
	Do      protocol.Do
	Publish func(Snapshot)
	Events  Events
}

// stored is the session as kept in secure storage.
type stored struct {
	Token string      `json:"token"`
	Me    protocol.Me `json:"me"`
}

// Account is the account module.
type Account struct {
	cfg   Config
	state State
	token string
	me    protocol.Me
	local Local
	busy  bool
	sms   time.Time
	// gen changes whenever the session ends, so a reply to a request made
	// under an earlier session is dropped.
	gen int
	// unsaved: the last save of the session failed, and the user was told.
	unsaved bool

	history []Remembered
	// unread: the history could not be read; spoiled: it made no sense.
	unread, spoiled bool
	// visit is the SMS log-in under way, and via the number the session was
	// opened with, known until the app quits.
	visit *visit
	via   *Phone
}

func New(cfg Config) *Account { return &Account{cfg: cfg} }

// Token is the session token; empty when signed out.
func (a *Account) Token() string { return a.token }

// Me is the account signed in; the zero Me when signed out.
func (a *Account) Me() protocol.Me { return a.me.Clone() }

// Name is the user's nickname: the account's, or without one the device's.
func (a *Account) Name() string {
	if a.state == SignedIn {
		return a.me.Name
	}
	return a.local.Name
}

// Avatar is the user's avatar, as Name; empty without one.
func (a *Account) Avatar() string {
	if a.state != SignedIn {
		return a.local.Avatar
	}
	if a.me.Avatar == nil {
		return ""
	}
	return *a.me.Avatar
}

// Start looks for a session (product doc §4.1): one signs in at once and
// refreshes the account; without one, or when it could not be read, the module
// stays signed out and sends nothing.
func (a *Account) Start() {
	if data, err := a.cfg.Storage.Load(KeyLocal); err == nil {
		_ = json.Unmarshal(data, &a.local) // unreadable: the guide asks again
	}
	a.loadHistory()
	if data, err := a.cfg.Secure.Load(KeySession); err == nil {
		var s stored
		if json.Unmarshal(data, &s) == nil && s.Token != "" && s.Me.ID != "" {
			a.token, a.me, a.state = s.Token, s.Me, SignedIn
			a.publish()
			a.signedIn(false, true)
			a.Refresh()
			return
		}
		_ = a.cfg.Secure.Delete(KeySession) // unreadable: as good as none
	}
	a.publish()
}

// Agree keeps that the user agreed to the two agreements.
func (a *Account) Agree() { a.setLocal(func(l *Local) { l.Agreed = true }) }

// Agreed says whether the user agreed to the two agreements; to log in they had to.
func (a *Account) Agreed() bool { return a.local.Agreed || a.state == SignedIn }

// SetLocalProfile keeps the nickname and the preset avatar used without an
// account.
func (a *Account) SetLocalProfile(name, avatar string) {
	a.setLocal(func(l *Local) { l.Name, l.Avatar, l.WasName, l.WasAvatar = name, avatar, "", "" })
}

// ComputerGameEnded counts a finished game against the computer without an
// account; CloseInvite ends Snapshot.Invite for good.
func (a *Account) ComputerGameEnded() {
	if a.state == SignedOut && a.local.Games <= InviteAfter {
		a.setLocal(func(l *Local) { l.Games++ })
	}
}

func (a *Account) CloseInvite() { a.setLocal(func(l *Local) { l.Games = InviteAfter + 1 }) }

// setLocal changes what the device keeps. When it cannot be saved it lasts
// until the app quits, and the user is told.
func (a *Account) setLocal(f func(*Local)) {
	was := a.local
	f(&a.local)
	if a.local == was {
		return
	}
	data, err := json.Marshal(a.local)
	if err == nil {
		err = a.cfg.Storage.Save(KeyLocal, data)
	}
	a.publish()
	if err != nil {
		a.toastCode(protocol.CodeStorageFailed)
	}
}

// SendSmsCode asks for an SMS code for purpose (protocol.PurposeLogin or
// PurposeBind).
func (a *Account) SendSmsCode(phone, purpose string) {
	var out protocol.SmsSent
	a.call("POST", "/v1/auth/sms/send", protocol.SmsSendRequest{Phone: phone, Purpose: purpose}, &out, func() {
		a.sms = a.cfg.Clock.Now().Add(time.Duration(out.RetryAfterMs) * time.Millisecond)
	})
}

// LoginSms logs in with an SMS code. Once it succeeds the number goes first
// in the history when remember is true, and leaves it otherwise.
func (a *Account) LoginSms(phone Phone, code string, remember bool) {
	a.login("/v1/auth/sms/login", protocol.SmsCodeRequest{Phone: phone.Full(), Code: code}, &visit{phone: phone, remember: remember})
}

func (a *Account) LoginOneTap() {
	a.authorize(platform.LoginOneTap, func(cred string) {
		a.login("/v1/auth/one-tap", protocol.CredentialRequest{Credential: cred}, nil)
	})
}

func (a *Account) LoginWeChat() {
	a.authorize(platform.LoginWeChat, func(code string) {
		a.login("/v1/auth/wechat", protocol.WechatCodeRequest{Code: code}, nil)
	})
}

func (a *Account) LoginQQ() {
	a.authorize(platform.LoginQQ, func(cred string) {
		a.login("/v1/auth/qq", protocol.CredentialRequest{Credential: cred}, nil)
	})
}

// Refresh reads the account again.
func (a *Account) Refresh() { a.changeMe("GET", "/v1/me", nil) }

// SetProfile saves the nickname and the preset avatar of the first-log-in
// profile in one request; an empty one stays as it is.
func (a *Account) SetProfile(name, avatar string) {
	var in protocol.UpdateMe
	if name != "" {
		in.Name = &name
	}
	if avatar != "" {
		in.Avatar = &avatar
	}
	a.changeMe("PATCH", "/v1/me", in)
}

func (a *Account) BindPhone(phone, code string) {
	a.changeMe("POST", "/v1/me/bindings/phone", protocol.SmsCodeRequest{Phone: phone, Code: code})
}

func (a *Account) BindPhoneOneTap() {
	a.authorize(platform.LoginOneTap, func(cred string) {
		a.changeMe("POST", "/v1/me/bindings/phone", protocol.CredentialRequest{Credential: cred})
	})
}

func (a *Account) BindWeChat() {
	a.authorize(platform.LoginWeChat, func(code string) {
		a.changeMe("POST", "/v1/me/bindings/wechat", protocol.WechatCodeRequest{Code: code})
	})
}

func (a *Account) BindQQ() {
	a.authorize(platform.LoginQQ, func(cred string) {
		a.changeMe("POST", "/v1/me/bindings/qq", protocol.CredentialRequest{Credential: cred})
	})
}

// Unbind removes a log-in method (protocol.MethodPhone, MethodWeChat, MethodQQ).
func (a *Account) Unbind(method string) {
	a.changeMe("DELETE", "/v1/me/bindings/"+url.PathEscape(method), nil)
}

// Logout tells the server and signs out at once, whatever its answer.
func (a *Account) Logout() {
	if a.state != SignedIn {
		return
	}
	a.cfg.Do("POST", "/v1/auth/logout", nil, nil, nil, func(error) {})
	a.end()
	if a.cfg.Events.SignedOut != nil {
		a.cfg.Events.SignedOut()
	}
}

// Invalidate ends the session after the server refused its token: the token
// leaves secure storage. It reports false when no session was open.
func (a *Account) Invalidate() bool {
	if a.state != SignedIn {
		return false
	}
	a.end()
	return true
}

func (a *Account) end() {
	if a.local.Name == "" {
		avatar := ""
		if a.me.Avatar != nil {
			avatar = *a.me.Avatar
		}
		a.setLocal(func(l *Local) { l.WasName, l.WasAvatar = a.me.Name, avatar })
	}
	if a.cfg.Secure.Delete(KeySession) != nil {
		_ = a.cfg.Secure.Save(KeySession, []byte("{}")) // no session either, to Start
	}
	a.gen++
	a.via, a.visit = nil, nil
	a.state, a.token, a.me, a.busy = SignedOut, "", protocol.Me{}, false
	a.publish()
}

// login posts a log-in and signs in with the session it returns; v is not nil
// for one by SMS code.
func (a *Account) login(path string, in any, v *visit) {
	if a.state == SignedIn || a.busy {
		return
	}
	var s protocol.Session
	a.visit = v
	a.call("POST", path, in, &s, func() {
		a.codeUsed(in)
		a.token, a.me, a.state = s.Token, s.Account, SignedIn
		a.save()
		if v != nil {
			a.visited(v)
		}
		a.publish() // first, as Start does: the page the event opens shows the account
		a.signedIn(s.IsNew, false)
	})
}

// changeMe makes an account request whose reply is the account.
func (a *Account) changeMe(method, path string, in any) {
	if a.state != SignedIn {
		return
	}
	var me protocol.Me
	a.call(method, path, in, &me, func() {
		a.codeUsed(in)
		a.me = me
		a.save()
		a.renamed()
	})
}

// codeUsed ends the wait for another SMS code once the server took the code
// of the request in: a used code frees the interval there, and a log-in right
// after a log-out needs a new one.
func (a *Account) codeUsed(in any) {
	if _, ok := in.(protocol.SmsCodeRequest); ok {
		a.sms = time.Time{}
	}
}

// authorize asks the provider for a credential, then calls next with it.
func (a *Account) authorize(m platform.LoginMethod, next func(string)) {
	if a.busy {
		return
	}
	a.setBusy(true)
	gen := a.gen
	a.cfg.Login.Authorize(m, func(cred string, err error) {
		if gen != a.gen {
			return
		}
		a.setBusy(false)
		if err != nil {
			a.toastCode(protocol.CodeLoginFailed)
			return
		}
		next(cred)
	})
}

// call makes one request at a time; ok runs on success, before the snapshot
// is published. A failure is shown as a toast, except unauthorized, which
// the core handles for every module.
func (a *Account) call(method, path string, in, out any, ok func()) {
	if a.busy {
		return
	}
	a.setBusy(true)
	gen := a.gen
	a.cfg.Do(method, path, nil, in, out, func(err error) {
		if gen != a.gen {
			return
		}
		a.busy, a.visit = false, nil
		if err == nil {
			ok()
		}
		a.publish()
		if err != nil {
			a.toast(err)
		}
	})
}

func (a *Account) signedIn(isNew, restored bool) {
	if a.cfg.Events.SignedIn != nil {
		a.cfg.Events.SignedIn(a.me.ID, isNew, restored)
	}
}

// save keeps the session for the next start. When it cannot, the session lasts
// until the app quits, and the user is told once.
func (a *Account) save() {
	data, err := json.Marshal(stored{a.token, a.me})
	if err == nil {
		err = a.cfg.Secure.Save(KeySession, data)
	}
	if err != nil && !a.unsaved {
		a.toastCode(protocol.CodeStorageFailed)
	}
	a.unsaved = err != nil
}

func (a *Account) toast(err error) {
	if code, ok := protocol.Shown(err); ok {
		a.toastCode(code)
	}
}

func (a *Account) toastCode(code string) {
	if a.cfg.Events.Toast != nil {
		a.cfg.Events.Toast(code)
	}
}

func (a *Account) setBusy(b bool) {
	a.busy = b
	a.publish()
}

func (a *Account) publish() {
	s := Snapshot{State: a.state, Local: a.local, Busy: a.busy, SmsResendAt: a.sms,
		History: slices.Clone(a.history), HistoryUnread: a.unread || a.spoiled,
		WeChat: a.cfg.Login.Installed(platform.LoginWeChat), QQ: a.cfg.Login.Installed(platform.LoginQQ)}
	if a.state == SignedIn {
		me := a.me.Clone()
		s.Me = &me
	}
	a.cfg.Publish(s)
}
