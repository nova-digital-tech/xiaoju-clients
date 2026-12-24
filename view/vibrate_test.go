package view

import (
	"testing"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/settings"
	"github.com/nova-digital-tech/xiaoju-core/rules"
)

// A phone vibrates in three places while the switch is on: the piece picked
// told to go where it cannot, the seal of a check or a stalemate coming down, and each of the last
// three seconds. The switch is in the settings of a phone only.
func TestVibrate(t *testing.T) {
	n := 0
	old := vibrate
	vibrate = func() { n++ }
	oldS := moveSounds
	moveSounds = &fakeSounds{}
	t.Cleanup(func() { vibrate, moveSounds = old, oldS })
	f, a, tt := start(t)
	all := func() {
		a.env.Refused()
		a.env.Landed(true, rules.ReasonNone)
		a.env.Landed(false, rules.ReasonStalemate)
		a.env.Countdown(3)
		a.env.Landed(false, rules.ReasonNone) // no seal
		a.env.Countdown(4)                    // not yet
	}
	publishSettings(f, tt, settings.Snapshot{Vibrate: true})
	if all(); n != 4 {
		t.Errorf("vibrated %d times with the switch on, want 4", n)
	}
	n = 0
	publishSettings(f, tt, settings.Snapshot{Vibrate: false})
	if all(); n != 0 {
		t.Errorf("vibrated %d times with the switch off", n)
	}

	notify(f, tt, core.Navigate{To: core.PageHome})
	notify(f, tt, core.Navigate{To: core.PageSettings})
	wantText(t, tt, "振动")
	a.desk = &desk{}
	if a.env.Phone() {
		t.Error("an app with a desktop window is a phone")
	}
}
