package page

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/account"
)

// Start shows while the core looks for a session or a guest identity (P01).
func Start() {
	ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center)).Children(logo)
}

// AfterStart is the page that follows Start, given the core's account; false
// while the core is still logging the guest in.
func AfterStart(a account.Snapshot) (core.Page, bool) {
	switch a.State {
	case account.SignedIn:
		return core.PageHome, true
	case account.SignedOut:
		return core.PageLogin, true
	}
	return 0, false
}
