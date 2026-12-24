// Package account is the account module: the session found at start or the
// guest identity, the five log-ins, the first-log-in profile, the profile,
// binding and unbinding, and logging out (client doc §4, §6; API doc §3.2,
// §3.3). The session token and the guest identity are kept only in secure
// storage.
//
// All methods and callbacks run on the core's queue.
package account

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/url"
	"time"

	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/platform"
)

// Keys in secure storage.
const (
	KeySession = "session"
	KeyGuest   = "guest"
)

// State is where the account stands.
type State int

const (
	SignedOut State = iota // the log-in page
	Starting               // at start, logging in with the guest identity found
	SignedIn
)

// Snapshot is what the account module publishes.
type Snapshot struct {
	State State
	// Me is the account signed in; nil when signed out.
	Me *protocol.Me
	// Busy is true while a log-in or an account request is under way; other
	// calls are ignored meanwhile.
	Busy bool
	// SmsResendAt is when another SMS code may be asked for; zero before any.
	SmsResendAt time.Time
	// WeChat and QQ say whether the device offers that log-in method.
	WeChat, QQ bool
}

func (s Snapshot) Clone() Snapshot {
	if s.Me != nil {
		me := s.Me.Clone()
		s.Me = &me
	}
	return s
}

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
	busy  bool
	sms   time.Time
	// gen changes whenever the session ends, so a reply to a request made
	// under an earlier session is dropped.
	gen int
	// unsaved: the last save of the session failed, and the user was told.
	unsaved bool
}

func New(cfg Config) *Account { return &Account{cfg: cfg} }

// Token is the session token; empty when signed out.
func (a *Account) Token() string { return a.token }

// Me is the account signed in; the zero Me when signed out.
func (a *Account) Me() protocol.Me { return a.me.Clone() }

// Start looks for a session, then for a guest identity (product doc §4.1):
// a session signs in at once and refreshes the account; a guest identity
// logs in as that guest; otherwise the module stays signed out. It also does when
// the session could not be read: it may be there next time, and a guest's would
// take its place.
func (a *Account) Start() {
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
	} else if !errors.Is(err, platform.ErrNotFound) {
		a.publish()
		return
	}
	if _, err := a.cfg.Secure.Load(KeyGuest); err == nil {
		a.state = Starting
		a.LoginGuest()
		return
	}
	a.publish()
}

// LoginGuest logs in with the guest identity of this device, creating it the
// first time.
func (a *Account) LoginGuest() {
	id, err := a.guestID()
	if err != nil {
		if a.state == Starting {
			a.state = SignedOut
			a.publish()
		}
		a.toast(err)
		return
	}
	a.login("/v1/auth/guest", protocol.GuestRequest{GuestID: id})
}

// SendSmsCode asks for an SMS code for purpose (protocol.PurposeLogin or
// PurposeBind).
func (a *Account) SendSmsCode(phone, purpose string) {
	var out protocol.SmsSent
	a.call("POST", "/v1/auth/sms/send", protocol.SmsSendRequest{Phone: phone, Purpose: purpose}, &out, func() {
		a.sms = a.cfg.Clock.Now().Add(time.Duration(out.RetryAfterMs) * time.Millisecond)
	})
}

func (a *Account) LoginSms(phone, code string) {
	a.login("/v1/auth/sms/login", protocol.SmsCodeRequest{Phone: phone, Code: code})
}

func (a *Account) LoginOneTap() {
	a.authorize(platform.LoginOneTap, func(cred string) {
		a.login("/v1/auth/one-tap", protocol.CredentialRequest{Credential: cred})
	})
}

func (a *Account) LoginWeChat() {
	a.authorize(platform.LoginWeChat, func(code string) {
		a.login("/v1/auth/wechat", protocol.WechatCodeRequest{Code: code})
	})
}

func (a *Account) LoginQQ() {
	a.authorize(platform.LoginQQ, func(cred string) {
		a.login("/v1/auth/qq", protocol.CredentialRequest{Credential: cred})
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

// SetName changes the nickname; SetAvatar chooses a preset avatar (m, f).
// Both serve the profile page.
func (a *Account) SetName(name string) {
	a.changeMe("PATCH", "/v1/me", protocol.UpdateMe{Name: &name})
}

func (a *Account) SetAvatar(code string) {
	a.changeMe("PATCH", "/v1/me", protocol.UpdateMe{Avatar: &code})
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

// Logout tells the server and signs out at once, whatever its answer. The
// guest identity stays on the device.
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
	if a.cfg.Secure.Delete(KeySession) != nil {
		_ = a.cfg.Secure.Save(KeySession, []byte("{}")) // no session either, to Start
	}
	a.gen++
	a.state, a.token, a.me, a.busy = SignedOut, "", protocol.Me{}, false
	a.publish()
}

// login posts a log-in and signs in with the session it returns. A guest
// may log in to another account, which replaces the guest session (API doc
// §3.2); until it succeeds the guest session stays as it was.
func (a *Account) login(path string, in any) {
	if a.state == SignedIn && !a.me.Guest {
		return
	}
	var s protocol.Session
	a.call("POST", path, in, &s, func() {
		if a.state == SignedIn {
			a.gen++ // the guest session ends here
		}
		a.codeUsed(in)
		a.token, a.me, a.state = s.Token, s.Account, SignedIn
		a.save()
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
		a.busy = false
		if err == nil {
			ok()
		} else if a.state == Starting {
			a.state = SignedOut // the guest log-in at start failed: show log-in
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

// guestID returns this device's guest identity, creating it the first time.
func (a *Account) guestID() (string, error) {
	data, err := a.cfg.Secure.Load(KeyGuest)
	if err == nil && len(data) > 0 {
		return string(data), nil
	}
	// A read that failed for another reason may work next time: a new id would
	// replace the guest's account for good.
	if err != nil && !errors.Is(err, platform.ErrNotFound) {
		return "", err
	}
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	id := hex.EncodeToString(b)
	if err := a.cfg.Secure.Save(KeyGuest, []byte(id)); err != nil {
		return "", err
	}
	return id, nil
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
	s := Snapshot{State: a.state, Busy: a.busy, SmsResendAt: a.sms,
		WeChat: a.cfg.Login.Installed(platform.LoginWeChat), QQ: a.cfg.Login.Installed(platform.LoginQQ)}
	if a.state == SignedIn {
		me := a.me.Clone()
		s.Me = &me
	}
	a.cfg.Publish(s)
}
