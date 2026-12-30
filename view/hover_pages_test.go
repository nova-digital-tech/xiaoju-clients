package view

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/account"
)

// keys are what takes a press among what the window shows now.
func keys(tt *ui.Tester) (found []ui.AccessInfo) {
	for _, a := range tt.AccessAll() {
		switch a.Role {
		case ui.RoleButton, ui.RoleRadio, ui.RoleCheckBox:
			if !a.Disabled && a.Bounds.W > 0 && a.Bounds.H > 0 {
				found = append(found, a)
			}
		}
	}
	return found
}

// Off the game pages the mouse shows a hand on everything that takes a press
// (visual spec 3.6.1), with an account and without one.
func TestHandOnEveryKey(t *testing.T) {
	pages := []struct {
		page core.Page
		arg  string
	}{
		{core.PageHome, ""}, {core.PageXiangqi, ""}, {core.PageJieqi, ""}, {core.PageFriend, ""}, {core.PageRecords, ""},
		{core.PageSavedGames, ""}, {core.PageProfile, ""}, {core.PageBindings, ""}, {core.PageSettings, ""}, {core.PageLogin, ""},
		{core.PageProfileSetup, ""}, {core.PageMode, "xiangqi/rated"}, {core.PageMode, "xiangqi/free"}, {core.PageMode, "jieqi/rated"}, {core.PageGuide, ""}, {core.PageNearby, ""}, {core.PageJoinWifi, ""},
	}
	for _, signedIn := range []bool{true, false} {
		f, _, tt := start(t)
		if signedIn {
			publish(f, tt, account.Snapshot{State: account.SignedIn, Me: newMe})
		}
		notify(f, tt, core.Navigate{To: core.PageHome})
		tt.Resize(1280, 800) // a desktop's window
		for _, p := range pages {
			notify(f, tt, core.Navigate{To: p.page, Arg: p.arg})
			tt.Advance(time.Second)
			found := keys(tt)
			if len(found) == 0 {
				t.Errorf("%v %s: nothing to press", p.page, p.arg)
			}
			for _, a := range found {
				tt.MoveTo(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
				if got := tt.Cursor(); got != s.CursorPointer {
					t.Errorf("%v %s, account %v: cursor %v on %q", p.page, p.arg, signedIn, got, a.Name)
				}
			}
		}
	}
}

// On a game's page the mouse changes nothing of what shows.
func TestMouseLeavesTheGameAlone(t *testing.T) {
	_, _, tt := openGame(t, userGame())
	tt.Resize(1280, 800)
	tt.Advance(2 * time.Second)
	rest := tt.Image()
	found := keys(tt)
	if len(found) < 3 {
		t.Fatalf("the game page has %d keys", len(found))
	}
	for _, a := range found {
		tt.MoveTo(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
		tt.Advance(400 * time.Millisecond)
		if string(tt.Image().Pix) != string(rest.Pix) {
			t.Errorf("the mouse on %q changes the game page", a.Name)
		}
	}
}
