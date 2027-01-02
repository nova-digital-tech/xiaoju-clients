package core

import (
	"errors"
	"net/url"

	"github.com/nova-digital-tech/xiaoju-clients/core/account"
	"github.com/nova-digital-tech/xiaoju-clients/core/local"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
)

// The UI's calls into the account module. Each publishes a new
// account.Snapshot; a failure raises a Toast with its status code.

func (c *Core) LoginOneTap() { c.post(c.account.LoginOneTap) }
func (c *Core) LoginWeChat() { c.post(c.account.LoginWeChat) }
func (c *Core) LoginQQ()     { c.post(c.account.LoginQQ) }

// LoginSms logs in with an SMS code; remember keeps the number for the next
// log-in on this device (account.Remembered), and false removes it.
func (c *Core) LoginSms(phone account.Phone, code string, remember bool) {
	c.post(func() { c.account.LoginSms(phone, code, remember) })
}

// ForgetPhone removes one remembered number, ForgetPhones all of them, and
// ReadHistory reads them again after a read that failed.
func (c *Core) ForgetPhone(p account.Phone) { c.post(func() { c.account.ForgetPhone(p) }) }
func (c *Core) ForgetPhones()               { c.post(c.account.ForgetPhones) }
func (c *Core) ReadHistory()                { c.post(c.account.ReadHistory) }

// SendSmsCode asks for an SMS code; purpose is protocol.PurposeLogin or PurposeBind.
func (c *Core) SendSmsCode(phone, purpose string) {
	c.post(func() { c.account.SendSmsCode(phone, purpose) })
}

// Agree keeps that the user agreed to the two agreements, SetLocalProfile the
// nickname and the avatar used without an account, and CloseInvite that the
// hint of account.Snapshot.Invite was closed. They stay on the device.
func (c *Core) Agree() { c.post(func() { c.account.Agree(); c.checkVersion() }) }
func (c *Core) SetLocalProfile(name, avatar string) {
	c.post(func() { c.account.SetLocalProfile(name, avatar) })
}
func (c *Core) CloseInvite() { c.post(c.account.CloseInvite) }

func (c *Core) SetProfile(name, avatar string) {
	c.post(func() { c.account.SetProfile(name, avatar) })
}
func (c *Core) BindPhone(phone, code string) { c.post(func() { c.account.BindPhone(phone, code) }) }
func (c *Core) BindPhoneOneTap()             { c.post(c.account.BindPhoneOneTap) }
func (c *Core) BindWeChat()                  { c.post(c.account.BindWeChat) }
func (c *Core) BindQQ()                      { c.post(c.account.BindQQ) }
func (c *Core) Unbind(method string)         { c.post(func() { c.account.Unbind(method) }) }
func (c *Core) Logout()                      { c.post(c.account.Logout) }

func (c *Core) newAccount() *account.Account {
	return account.New(account.Config{
		Secure:  c.p.Secure,
		Storage: c.p.Storage,
		Login:   c.login,
		Clock:   c.p.Clock,
		Do:      c.request,
		Publish: func(s account.Snapshot) {
			publish(c, s)
			c.accountChanged(s)
		},
		Events: account.Events{
			SignedIn:  c.signedIn,
			SignedOut: c.signedOut,
			Toast:     func(code string) { c.notify(Toast{code}) },
		},
	})
}

// signedIn loads the account's settings and connects; after a log-in it also
// sends the UI home, or to the first-log-in profile for a new account. A study
// opened from a replay just before (ReplayToStudy) stays open.
func (c *Core) signedIn(id string, isNew, restored bool) {
	c.session++
	c.drafts.tell = nil // a study left before belongs to the session before
	c.endWifi("")
	c.useAccount(id)
	kept, _, _ := c.keptStudy()
	publish(c, kept.Summary())
	c.connect(c.p.URL, c.account.Token)
	c.checkVersion()
	switch {
	case restored:
	case isNew:
		c.notify(Navigate{To: PageProfileSetup})
	default:
		c.notify(Navigate{To: PageHome})
	}
	c.mode.Load()
}

// signedOut goes on without an account: home, or, when this device has no
// nickname and avatar of its own, the guide, as at the first start: who logs
// out mostly logs in again, as another or for another. The account's records
// and drafts stay on the device for its next log-in.
func (c *Core) signedOut() {
	c.session++
	c.drafts.tell = nil // its write goes on; nobody is told of it
	c.endWifi("")
	c.setStudy(nil, "", false, false)
	publish(c, local.DraftSnapshot{})
	c.closeLocal() // its result would go to the next account's records
	c.online.Close()
	// Before the connection closes, so no pending request reports a failure.
	c.match.Reset()
	c.room.Reset()
	c.useAccount("")
	if c.conn != nil {
		c.conn.Shutdown()
	}
	c.setDown(false)
	if c.account.Name() == "" {
		c.notify(Navigate{To: PageGuide})
	} else {
		c.notify(Navigate{To: PageHome})
	}
}

// sessionInvalid handles a token the server refused, over HTTP or with close
// code 4003: the session ends, the UI goes on without an account and says so.
func (c *Core) sessionInvalid() {
	if c.account.Invalidate() {
		c.signedOut()
		c.notify(Toast{protocol.CodeUnauthorized})
	}
}

// request is the HTTP request every module makes. An unauthorized reply ends
// the session it was made under, before done sees it; a later session stays.
func (c *Core) request(method, path string, query url.Values, in, out any, done func(error)) {
	tok := c.account.Token()
	c.httpDo(method, path, query, in, out, func(err error) {
		var pe *protocol.Error
		if errors.As(err, &pe) && pe.Code == protocol.CodeUnauthorized && tok != "" && tok == c.account.Token() {
			c.sessionInvalid()
		}
		done(err)
	})
}
