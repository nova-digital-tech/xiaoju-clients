package core

import (
	"errors"
	"slices"
	"testing"
)

// TestVersionCheck: once the user agreed the core learns from the server whether this
// client is below the minimum or a newer version exists, and where to get it.
func TestVersionCheck(t *testing.T) {
	for _, tc := range []struct {
		name  string
		reply any
		want  AppVersion
	}{
		{"newest", `{"platform":"android","minVersion":"0.0.0","latestVersion":"0.0.0","downloadUrl":null}`, AppVersion{}},
		{"newer", newerReply, AppVersion{Latest: "99.0.0", DownloadURL: "https://x/a"}},
		{"too old", `{"platform":"android","minVersion":"99.0.0","latestVersion":"99.1.0","downloadUrl":"https://x/a"}`, AppVersion{TooOld: true, Latest: "99.1.0", DownloadURL: "https://x/a"}},
		{"server down", errors.New("down"), AppVersion{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := newAccountEnv()
			e.http.set(versionRoute, tc.reply)
			c, _ := e.start(t)
			c.Agree()
			c.Sync()
			if got := snapOf[AppVersion](c); got != tc.want {
				t.Errorf("version %+v, want %+v", got, tc.want)
			}
		})
	}
}

const (
	versionRoute = "GET /v1/app/version"
	newerReply   = `{"platform":"android","minVersion":"0.0.0","latestVersion":"99.0.0","downloadUrl":"https://x/a"}`
)

// TestVersionCheckTimes: nothing is asked before the user agreed; then once per start,
// and after a failure again each time the app comes back, until one check has worked.
func TestVersionCheckTimes(t *testing.T) {
	e := newAccountEnv()
	e.http.set(versionRoute, errors.New("down"))
	c, rec := e.start(t)
	asked := func(want bool, when string) {
		t.Helper()
		c.Sync()
		e.http.mu.Lock()
		_, got := e.http.sent[versionRoute]
		delete(e.http.sent, versionRoute)
		e.http.mu.Unlock()
		if got != want {
			t.Errorf("%s: asked %v, want %v", when, got, want)
		}
	}
	comeBack := func() { c.SetForeground(false); c.SetForeground(true) }
	comeBack()
	asked(false, "before the consent")
	c.Agree()
	asked(true, "at the consent")
	comeBack()
	asked(true, "back after a failure")
	if n := notes(rec); len(n) > 0 {
		t.Errorf("a failure is told: %q", n)
	}
	e.http.set(versionRoute, newerReply)
	comeBack()
	asked(true, "back after another failure")
	comeBack()
	asked(false, "back after a success")
	e.http.set("POST /v1/auth/sms/login", testSession(false))
	c.LoginSms(testPhone, "123456", false)
	asked(false, "at a log-in after a success")

	c, _ = e.start(t)
	asked(true, "at the next start")
}

// TestTooOldRefusal: a refusal as too old, from any module, shows as TooOld and not as a toast.
func TestTooOldRefusal(t *testing.T) {
	e := newAccountEnv()
	c, rec := e.start(t)
	c.post(func() { c.notify(Toast{"client-too-old"}) })
	c.Sync()
	if !snapOf[AppVersion](c).TooOld {
		t.Error("not too old after the refusal")
	}
	if slices.ContainsFunc(notes(rec), func(n string) bool { return n == `note core.Toast{Code:"client-too-old"}` }) {
		t.Errorf("toasted: %q", notes(rec))
	}
}
