package native

import (
	"errors"
	"runtime"
	"runtime/debug"
	"time"

	"github.com/egoist/mygo"

	"github.com/nova-digital-tech/xiaoju-clients/platform"
)

// Clock is the system clock.
type Clock struct{}

func (Clock) Now() time.Time { return time.Now() }

func (Clock) AfterFunc(d time.Duration, f func()) platform.Timer { return time.AfterFunc(d, f) }

// ErrLoginUnavailable is the result of every authorization for now.
var ErrLoginUnavailable = errors.New("native: log-in method not available")

// Login reports every method as missing until the native modules for WeChat,
// QQ and one-tap log-in exist.
type Login struct{}

func (Login) Installed(platform.LoginMethod) bool { return false }

func (Login) Authorize(_ platform.LoginMethod, done func(string, error)) {
	done("", ErrLoginUnavailable)
}

// App describes the running app.
type App struct{}

// Version is the version in mygo.json, which MyGo's tool writes into the
// build; it is empty under plain go run.
func (App) Version() string { return mygo.App.Version() }

// Platform is the build target, by the protocol's name for it (spec/ws.md 2.1).
func (App) Platform() string { return platformName(runtime.GOOS) }

func platformName(goos string) string {
	if goos == "darwin" {
		return "macos"
	}
	return goos // android, ios, linux, windows
}

func (App) RulesVersion() string {
	info, _ := debug.ReadBuildInfo()
	return rulesVersion(info)
}

// rulesVersion is the version of xiaoju-core that go.mod required at build time.
func rulesVersion(info *debug.BuildInfo) string {
	if info != nil {
		for _, m := range info.Deps {
			if m.Path == "github.com/nova-digital-tech/xiaoju-core" {
				return m.Version
			}
		}
	}
	return "unknown" // the protocol requires a value
}

var (
	_ platform.Clock = Clock{}
	_ platform.Login = Login{}
	_ platform.App   = App{}
)
