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

func (c *Core) LoginGuest()                 { c.post(c.account.LoginGuest) }
func (c *Core) LoginOneTap()                { c.post(c.account.LoginOneTap) }
func (c *Core) LoginWeChat()                { c.post(c.account.LoginWeChat) }
func (c *Core) LoginQQ()                    { c.post(c.account.LoginQQ) }
func (c *Core) LoginSms(phone, code string) { c.post(func() { c.account.LoginSms(phone, code) }) }

// SendSmsCode asks for an SMS code; purpose is protocol.PurposeLogin or PurposeBind.
func (c *Core) SendSmsCode(phone, purpose string) {
	c.post(func() { c.account.SendSmsCode(phone, purpose) })
}

func (c *Core) RefreshAccount() { c.post(c.account.Refresh) }
func (c *Core) SetProfile(name, avatar string) {
	c.post(func() { c.account.SetProfile(name, avatar) })
}
func (c *Core) SetName(name string)          { c.post(func() { c.account.SetName(name) }) }
func (c *Core) SetAvatar(code string)        { c.post(func() { c.account.SetAvatar(code) }) }
func (c *Core) BindPhone(phone, code string) { c.post(func() { c.account.BindPhone(phone, code) }) }
func (c *Core) BindPhoneOneTap()             { c.post(c.account.BindPhoneOneTap) }
func (c *Core) BindWeChat()                  { c.post(c.account.BindWeChat) }
func (c *Core) BindQQ()                      { c.post(c.account.BindQQ) }
func (c *Core) Unbind(method string)         { c.post(func() { c.account.Unbind(method) }) }
func (c *Core) Logout()                      { c.post(c.account.Logout) }

func (c *Core) newAccount() *account.Account {
	return account.New(account.Config{
		Secure: c.p.Secure,
		Login:  c.login,
		Clock:  c.p.Clock,
		Do:     c.request,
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
// sends the UI home, or to the first-log-in profile for a new account
// that is no guest.
func (c *Core) signedIn(id string, isNew, restored bool) {
	wasGuest := c.guest
	c.guest = c.account.Me().Guest
	c.useAccount(id)
	c.studyAccount(wasGuest)
	kept, _ := c.keptStudy()
	publish(c, kept.Summary())
	c.online.Close() // a game of the account signed in before
	// A guest who logs in to an account leaves the guest's queue and room behind.
	c.match.Reset()
	c.room.Reset()
	c.connect(c.p.URL, c.account.Token)
	switch {
	case restored:
	case isNew && !c.account.Me().Guest: // the server calls a new guest new, too
		c.notify(Navigate{To: PageProfileSetup})
	default:
		c.notify(Navigate{To: PageHome})
	}
	c.mode.Load()
}

func (c *Core) signedOut() {
	c.setStudy(nil, "")
	publish(c, local.DraftSnapshot{})
	c.closeLocal() // its result would go to the next account's records
	c.online.Close()
	// Before the connection closes, so no pending request reports a failure.
	c.match.Reset()
	c.room.Reset()
	c.records.Load("", false) // the account's records leave the snapshot
	if c.conn != nil {
		c.conn.Shutdown()
	}
	c.notify(Navigate{To: PageLogin})
}

// sessionInvalid handles a token the server refused, over HTTP or with close
// code 4003: the session ends and the UI goes back to log-in.
func (c *Core) sessionInvalid() {
	if c.account.Invalidate() {
		c.signedOut()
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
