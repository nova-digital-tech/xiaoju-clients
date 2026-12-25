package core

import (
	"errors"
	"slices"
	"testing"
)

// TestVersionCheck: at sign-in the core learns from the server whether this client is
// below the minimum or a newer version exists, and where to get it.
func TestVersionCheck(t *testing.T) {
	for _, tc := range []struct {
		name  string
		reply any
		want  AppVersion
	}{
		{"newest", `{"platform":"android","minVersion":"0.0.0","latestVersion":"0.0.0","downloadUrl":null}`, AppVersion{}},
		{"newer", `{"platform":"android","minVersion":"0.0.0","latestVersion":"99.0.0","downloadUrl":"https://x/a"}`, AppVersion{Latest: "99.0.0", DownloadURL: "https://x/a"}},
		{"too old", `{"platform":"android","minVersion":"99.0.0","latestVersion":"99.1.0","downloadUrl":"https://x/a"}`, AppVersion{TooOld: true, Latest: "99.1.0", DownloadURL: "https://x/a"}},
		{"server down", errors.New("down"), AppVersion{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := newAccountEnv()
			e.http.set("GET /v1/app/version", tc.reply)
			e.http.set("POST /v1/auth/sms/login", testSession(false))
			c, _ := e.start(t)
			c.LoginSms("+8613800000000", "123456")
			c.Sync()
			if got := snapOf[AppVersion](c); got != tc.want {
				t.Errorf("version %+v, want %+v", got, tc.want)
			}
		})
	}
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
