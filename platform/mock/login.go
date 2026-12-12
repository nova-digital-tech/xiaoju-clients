package mock

import "github.com/nova-digital-tech/xiaoju-clients/platform"

// Login is a platform.Login that answers at once with a fake credential.
type Login struct {
	Credential string
	Err        error // when set, Authorize fails with it
	// Missing lists the methods whose app is not installed.
	Missing []platform.LoginMethod
}

func NewLogin() *Login { return &Login{Credential: "mock-credential"} }

func (l *Login) Installed(m platform.LoginMethod) bool {
	for _, x := range l.Missing {
		if x == m {
			return false
		}
	}
	return true
}

func (l *Login) Authorize(m platform.LoginMethod, done func(string, error)) {
	if l.Err != nil {
		done("", l.Err)
		return
	}
	done(l.Credential, nil)
}

// App is a platform.App with fixed values.
type App struct{}

func (App) Version() string      { return "0.0.0-test" }
func (App) Platform() string     { return "test" }
func (App) RulesVersion() string { return "test" }

var (
	_ platform.Login = (*Login)(nil)
	_ platform.App   = App{}
)
