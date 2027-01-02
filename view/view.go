// Package view is the UI. App connects it to the core: each snapshot of the
// core in a signal, the router and its pages, the core's notifications, and
// the scaling every page shares (client doc §6, §7).
package view

import (
	"log"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/account"
	"github.com/nova-digital-tech/xiaoju-clients/core/board"
	"github.com/nova-digital-tech/xiaoju-clients/core/chat"
	"github.com/nova-digital-tech/xiaoju-clients/core/local"
	"github.com/nova-digital-tech/xiaoju-clients/core/match"
	"github.com/nova-digital-tech/xiaoju-clients/core/mode"
	"github.com/nova-digital-tech/xiaoju-clients/core/online"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/core/record"
	"github.com/nova-digital-tech/xiaoju-clients/core/room"
	"github.com/nova-digital-tech/xiaoju-clients/core/settings"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/page"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
	"github.com/nova-digital-tech/xiaoju-core/rules"
)

// Core is what the UI calls of *core.Core; tests give a fake one.
type Core interface {
	Subscribe(core.Listener) (unsubscribe func())
	SetForeground(bool)
	page.Core
}

// App is the UI's state. The signals hold the core's latest snapshots, zero
// before the first; read them on the main thread and never change a value.
type App struct {
	Router *ui.Router
	// accountNow is the id of the account the core last published, "" for
	// none: set on the core's goroutine, ahead of the Account signal.
	accountNow atomic.Value

	Account  *ui.Signal[account.Snapshot]
	Settings *ui.Signal[settings.Snapshot]
	Mode     *ui.Signal[mode.Snapshot]
	Match    *ui.Signal[match.Snapshot]
	Room     *ui.Signal[room.Snapshot]
	Online   *ui.Signal[online.Snapshot]
	Chat     *ui.Signal[chat.Snapshot]
	Record   *ui.Signal[record.Snapshot]
	Local    *ui.Signal[local.Snapshot]
	Study    *ui.Signal[local.StudySnapshot]
	Draft    *ui.Signal[local.DraftSnapshot]
	Sandbox  *ui.Signal[local.SandboxSnapshot]
	Replay   *ui.Signal[local.ReplaySnapshot]
	Version  *ui.Signal[core.AppVersion]
	Link     *ui.Signal[core.Link]
	Wifi     *ui.Signal[core.Wifi]
	Nearby   *ui.Signal[core.Nearby]

	// Skin is the look of the skin chosen in Settings.
	Skin *ui.Signal[*skin.Skin]

	env page.Env // what the pages get

	beforeClose func() bool      // of the page shown, nil when it lets the window close
	closePath   string           // that page's: it may still be there, going, after the route left it
	outdated    *ui.Signal[bool] // too old to log in: tell the user, who has no account
	replaced    *ui.Signal[bool] // the account connected elsewhere: ask whether to come back
	quitting    bool             // the user said yes to it: the window closes without asking

	desk *desk  // the desktop window, nil on a phone
	rest func() // cancels the home page's rest before it prepares a scene, nil for none

	awake func() // lets the screen turn off again; nil while it may

	// resume goes on after a log-in, over the home page the core sends the UI
	// to; nil for nothing.
	resume func()

	// replaying: a replay's route was shown and the flow it began, the
	// editor opened from it included, has not been left (leftReplay).
	replaying bool

	set map[reflect.Type]func(any) // sets the signal of a snapshot type

	mu      sync.Mutex
	window  *ui.Context // nil until the view is made
	waiting []func()    // what the core sent before that
}

// New subscribes to c. Call it right after creating the core, which does not
// repeat the notifications sent before.
func New(c Core) *App {
	a := &App{Router: ui.NewRouter(startPath), set: map[reflect.Type]func(any){}}
	a.Account = signal[account.Snapshot](a)
	a.Settings = signal[settings.Snapshot](a)
	a.Mode = signal[mode.Snapshot](a)
	a.Match = signal[match.Snapshot](a)
	a.Room = signal[room.Snapshot](a)
	a.Online = signal[online.Snapshot](a)
	a.Chat = signal[chat.Snapshot](a)
	a.Record = signal[record.Snapshot](a)
	a.Local = signal[local.Snapshot](a)
	a.Study = signal[local.StudySnapshot](a)
	a.Draft = signal[local.DraftSnapshot](a)
	a.Sandbox = signal[local.SandboxSnapshot](a)
	a.Replay = signal[local.ReplaySnapshot](a)
	a.Version = signal[core.AppVersion](a)
	a.Link = signal[core.Link](a)
	a.Wifi = signal[core.Wifi](a)
	a.Nearby = signal[core.Nearby](a)
	a.Skin = ui.NewSignal(skin.Of(""))
	a.outdated, a.replaced = ui.NewSignal(false), ui.NewSignal(false)
	a.env = page.Env{
		Core: c, Router: a.Router, Account: a.Account, Settings: a.Settings, Mode: a.Mode, Match: a.Match, Room: a.Room, Local: a.Local, Study: a.Study, Draft: a.Draft, Sandbox: a.Sandbox, Online: a.Online, Chat: a.Chat, Record: a.Record, Replay: a.Replay, Link: a.Link, Wifi: a.Wifi, Nearby: a.Nearby, Skin: a.Skin, Suspends: ui.NewSignal(0), Away: ui.NewSignal(false),
		Starting: ui.NewSignal(false), Agreed: ui.NewSignal(false), WrongCode: ui.NewSignal(false), JoinFailed: ui.NewSignal(""),
		Pending:         &page.Pending{},
		SetLanguage:     language.set,
		BeforeClose:     func(ask func() bool) { a.beforeClose, a.closePath = ask, ui.Untrack(a.Router.Path) },
		Quit:            func() { a.quitting = true; quit() },
		LeaveFullScreen: func() bool { return a.desk.leaveFull() },
		Open: func(to core.Page, arg string) {
			if to == core.PageLogin && a.tooOld() {
				return
			}
			if to == core.PageLogin && arg == "" {
				a.resume = nil // a log-in of its own, after which home is the place
			}
			a.Router.Push(target(pages[to].path, arg))
		},
		LogIn: func(then func()) {
			if a.tooOld() {
				return
			}
			a.Router.Push(target(pages[core.PageLogin].path, ""))
			a.resume = then
		},
		Go: func(to core.Page, arg string) { a.navigate(core.Navigate{To: to, Arg: arg}) },
		SaveFile: func(name string, data []byte, then func(saved bool, err error)) {
			go func() {
				saved, err := saveFile(name, data)
				a.post(func() { then(saved, err) })
			}()
		},
		CodeText: codeText,
		PickGame: func(then func([]*record.Imported, error)) {
			go func() {
				var games []*record.Imported
				name, data, err := openFile()
				if err == nil && name != "" {
					games, err = record.Import(name, data)
				}
				a.post(func() { then(games, err) })
			}()
		},
		Landed: func(check bool, mate rules.Reason) {
			if check || mate != rules.ReasonNone {
				a.buzz() // the seal of a check, a checkmate or a stalemate comes down with the piece
			}
			if s := a.Settings.Peek(); s.MoveSound {
				moveSounds.move()
				if s.PieceVoice {
					moveVoices.land(check, mate)
				}
			}
		},
		Countdown: func(left int) {
			// Every other second, at 10, 8, 6, 4 and 2.
			if left%2 == 0 && a.Settings.Peek().MoveSound {
				moveSounds.count()
			}
			if left <= 3 {
				a.buzz()
			}
		},
		Refused: func() {
			if a.Settings.Peek().MoveSound {
				moveSounds.refuse()
			}
			a.buzz()
		},
		Phone:           func() bool { return a.desk == nil },
		Share:           func(text string) bool { return mygo.Share(mygo.ShareOptions{Text: text}) == nil },
		NetworkSettings: networkSettings,
		Scan:            func(onCode func(string)) (ui.NativeWebView, func(), error) { return scan(onCode) },
		Lifted: func(c board.Call) {
			if s := a.Settings.Peek(); s.MoveSound && s.PieceVoice {
				moveVoices.lift(c)
			}
		},
	}
	c.Subscribe(listener{a})
	// On phones these are the background and the foreground; on desktops the
	// computer's sleep and wake, after which the connection needs the same check.
	mygo.Power.OnSuspend(func() {
		c.SetForeground(false)
		a.post(a.suspended)
	})
	mygo.Power.OnResume(func() {
		c.SetForeground(true)
		a.post(a.resumed)
	})
	return a
}

// suspended and resumed run on the UI thread.
func (a *App) suspended() {
	a.env.Suspends.Set(a.env.Suspends.Peek() + 1)
	a.env.Away.Set(true)
}

func (a *App) resumed() { a.env.Away.Set(false) }

// language is where the interface language comes from: MyGo keeps the user's
// choice on the device and follows the system's languages without one. Every
// page shows it, the log-in pages too (product doc §15.3). Tests replace it,
// so as to keep nothing.
var language = struct {
	set func(tag string)
}{mygo.App.SetLocale}

// signal makes the signal of snapshot type T. Every Set wakes its readers:
// snapshots are not comparable, so a page takes the part it shows with NewMemo.
func signal[T any](a *App) *ui.Signal[T] {
	var zero T
	sig := ui.NewSignalFunc(zero, nil)
	a.set[reflect.TypeFor[T]()] = func(v any) { sig.Set(v.(T)) }
	return sig
}

// View makes the window's content.
func (a *App) View() {
	c := ui.Current()
	a.attach(c)
	// One look, light, whatever the system's appearance. Phones show the
	// theme's background behind their bars, outside the pages.
	look := *ui.LightTheme()
	look.Background = theme.Page
	c.SetTheme(&look)
	component.Toasts()
	ui.Watch(a.Router.Path, a.leftReplay)
	ui.Watch(a.Router.Path, func(path, _ string) { a.prepare(c, path) })
	// What the piece voice still had to say belongs to the game it was said in:
	// it ends when the page with that board is left for another page, when the
	// game on the page is closed and when another one begins there. A game that
	// ends stays on its page, and its last line is said. A panel or a dialog
	// over the board changes none of these.
	ui.Watch(a.Router.Path, func(path, was string) {
		if boardPath(was) {
			moveVoices.clear()
		}
	})
	ui.WatchFunc(a.Local.Get, func(g, was local.Snapshot) {
		if g.Active != was.Active || g.Plies == 0 && was.Plies > 0 {
			moveVoices.clear()
		}
	}, nil)
	ui.WatchFunc(a.Online.Get, func(g, was online.Snapshot) {
		if g.GameID != was.GameID {
			moveVoices.clear()
		}
	}, nil)
	// The simulation stays on one page from the position set up to the game
	// played, ended and begun again. Beginning again empties the main line,
	// which going back to the start or branching never does.
	ui.WatchFunc(a.Study.Get, func(g, was local.StudySnapshot) {
		if g.Active != was.Active || g.Playing != was.Playing || g.Total == 0 && was.Total > 0 {
			moveVoices.clear()
		}
	}, nil)
	// A sandbox opens and closes over its page; reset, it has no trial move
	// (as when its only one is taken back, whose line need not be said either).
	ui.WatchFunc(a.Sandbox.Get, func(g, was local.SandboxSnapshot) {
		if g.Active != was.Active || g.Total == 0 && was.Total > 0 {
			moveVoices.clear()
		}
	}, nil)
	ui.Watch(func() bool { return boardPath(a.Router.Path()) }, func(now, _ bool) { a.desk.show(now) })
	ui.Effect(func() {
		v := c.Size().Get()
		a.desk.fill(boardPath(a.Router.Path()) && page.Wide(v.Width, v.Height))
	})
	ui.Column().Style(s.Grow(1)).Children(func() {
		a.Router.View(a.page)
		// The app has no "forward": without these, a page the user or the core
		// left (after logging out, say) could be shown again from the keyboard.
		ui.Shortcut(0, ui.KeyForward, func() {})
		ui.Shortcut(ui.Cmd, ui.KeyBracketRight, func() {})
		ui.Shortcut(ui.Alt, ui.KeyRight, func() {})
	})
	page.Update(c, a.Version.Get, func() bool { return a.Account.Get().State == account.SignedIn }, a.outdated, a.leaveLogIn)
	component.ConfirmDialog(a.replaced, component.Confirm{Title: locales.Code4002, Text: locales.ReplacedText,
		Cancel: locales.Cancel, Confirm: locales.Reconnect, OnConfirm: a.env.Core.Reconnect})
}

// tooOld says whether the server takes no log-in from this version, and tells
// the user so.
func (a *App) tooOld() bool {
	old := a.Version.Peek().TooOld
	if old {
		a.outdated.Set(true)
	}
	return old
}

// leaveLogIn goes back from the log-in pages, where this version gets no further.
func (a *App) leaveLogIn() {
	for strings.HasPrefix(a.Router.Path(), pages[core.PageLogin].path) && a.Router.CanGoBack() {
		a.resume = nil
		a.Router.Back()
	}
}

// vibrate makes a phone vibrate once, lightly; desktops have nothing to
// vibrate, and MyGo does nothing there. Tests replace it.
var vibrate = func() { mygo.Haptics.Light() }

// buzz vibrates while the user's switch 振动 is on.
func (a *App) buzz() {
	if a.Settings.Peek().Vibrate {
		vibrate()
	}
}

// quit ends the app. Tests replace it.
var quit = func() { mygo.App.Quit() }

// MayClose says whether the window may close now, which quits the app: at once
// but on a page with a game under way, which asks the user first. It never
// goes back, resigns or leaves a game. Call it on the main thread.
func (a *App) MayClose() bool {
	if a.quitting || a.beforeClose == nil || a.closePath != a.Router.Path() {
		return true
	}
	return a.beforeClose()
}

// attach gives the app its window and hands it what the core sent so far.
func (a *App) attach(c *ui.Context) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.window = c
	for _, f := range a.waiting {
		c.Post(f)
	}
	a.waiting = nil
}

// post runs f on the main thread, in order, once there is a window.
func (a *App) post(f func()) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.window == nil {
		a.waiting = append(a.waiting, f)
		return
	}
	a.window.Post(f)
}

// listener moves what the core publishes from its goroutine to the main thread.
type listener struct{ a *App }

func (l listener) Snapshot(v any) {
	if v, ok := v.(account.Snapshot); ok {
		// Known here, on the core's goroutine, before the window takes it:
		// a note of the account before is then already out of date.
		id := ""
		if v.Me != nil {
			id = v.Me.ID
		}
		l.a.accountNow.Store(id)
	}
	set, ok := l.a.set[reflect.TypeOf(v)]
	if !ok {
		log.Printf("view: no signal for snapshot %T", v)
		return
	}
	l.a.post(func() {
		was := l.a.Wifi.Peek()
		set(v)
		switch v := v.(type) {
		case account.Snapshot:
			l.a.leaveStart(v)
		case match.Snapshot:
			l.a.env.Starting.Set(false)
		case core.Wifi:
			l.a.wifi(v, was)
		case settings.Snapshot:
			l.a.Skin.Set(skin.Of(v.Skin))
			if !v.MoveSound {
				moveSounds.clear()
			}
			if !v.MoveSound || !v.PieceVoice {
				moveVoices.clear()
			}
		}
	})
}

func (l listener) Notify(n core.Notification) {
	switch n := n.(type) {
	case core.Navigate:
		l.a.post(func() { l.a.navigate(n) })
	case core.Toast:
		l.a.post(func() { l.a.toast(n.Code) })
	case core.StudyKept:
		l.a.post(func() { l.a.studyLeft(n) })
	}
}

// leaveStart ends the start check (P01) once the core knows the account; the
// core sends no page notification then.
func (a *App) leaveStart(s account.Snapshot) {
	if a.Router.Path() != startPath {
		return
	}
	if s.Local.Agreed {
		a.env.Agreed.Set(true)
	}
	a.navigate(core.Navigate{To: page.AfterStart(s)})
}

// studyLeft says how the study the user left ended: kept, or not. It is said
// to the account that left it only: by the time the window gets to it, the
// user may have logged out, or in as another.
func (a *App) studyLeft(n core.StudyKept) {
	if now, _ := a.accountNow.Load().(string); now != n.Account {
		return
	}
	if n.Failed {
		a.toast(protocol.CodeStorageFailed)
		return
	}
	component.ShowToast(a.window, locales.StudyKept())
}

// toast shows the text of a status code. A wrong SMS code and a room number
// refused show at their input instead, on the page that has it; an account
// connected elsewhere asks whether to connect here again.
func (a *App) toast(code string) {
	if code == protocol.CodeInvalidCode && a.Router.Path() == target(pages[core.PageLogin].path, page.PhoneArg) {
		a.env.WrongCode.Set(true)
		return
	}
	// A new user who cannot log in now can still play.
	if code == protocol.CodeUnavailable && strings.HasPrefix(a.Router.Path(), pages[core.PageLogin].path) && a.Account.Peek().Local.Name == "" {
		component.ShowToast(a.window, locales.GuideOffline())
		return
	}
	if slices.Contains(page.JoinFailures, code) && a.Router.Path() == pages[core.PageJoinRoom].path {
		a.env.JoinFailed.Set(code)
		return
	}
	if code == strconv.Itoa(protocol.CloseReplaced) {
		a.replaced.Set(true)
		return
	}
	component.ShowToast(a.window, codeText(code))
}
