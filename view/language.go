package view

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core"
)

// The interface language belongs to the device (product doc §15.3): the user
// chooses it on the settings page, and the log-in pages show the system's
// whatever was chosen. MyGo keeps only the language it shows, which is the
// system's while a log-in page is shown, so the choice is kept here, in a
// file of MyGo's user data, and survives the app being closed on a log-in page.
type languageKeeper struct {
	load func() string // the choice kept, "" to follow the system
	save func(tag string) error
	show func(tag string) // what MyGo shows; "" follows the system
}

var language = languageKeeper{load: loadLanguage, save: saveLanguage, show: mygo.App.SetLocale}

const languageFile = "language"

func languagePath() (string, error) {
	dir, err := mygo.App.Path(mygo.PathUserData)
	return filepath.Join(dir, languageFile), err
}

// loadLanguage reads the choice; nothing kept, or nothing readable, follows
// the system.
func loadLanguage() string {
	p, err := languagePath()
	if err != nil {
		return ""
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

func saveLanguage(tag string) error {
	p, err := languagePath()
	if err != nil {
		return err
	}
	if tag == "" {
		if err := os.Remove(p); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	return os.WriteFile(p, []byte(tag), 0o600)
}

// showLanguage makes MyGo show the language chosen, or the system's on a
// log-in page, as the page shown changes. Call it in the view.
func (a *App) showLanguage() {
	shown, first := "", true
	ui.Effect(func() {
		tag := a.language.Get()
		if onLogin(a.Router.Path()) {
			tag = ""
		}
		if first || tag != shown {
			first, shown = false, tag
			language.show(tag)
		}
	})
}

// setLanguage keeps the user's choice and shows it.
func (a *App) setLanguage(tag string) {
	// shortcut: a choice that cannot be saved still shows, for this run only; tell the user once a text for it exists.
	_ = language.save(tag)
	a.language.Set(tag)
}

// onLogin tells whether path is a log-in page.
func onLogin(path string) bool {
	p := pages[core.PageLogin].path
	return path == p || strings.HasPrefix(path, p+"/")
}
