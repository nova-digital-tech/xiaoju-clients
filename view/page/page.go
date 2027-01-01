// Package page holds the routed pages (client doc §7). A page gets an Env from
// package view, which keeps the table of pages and moves between them.
package page

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/assets"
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
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// Core is what the pages call of *core.Core.
type Core interface {
	Agree()
	SetLocalProfile(name, avatar string)
	CloseInvite()
	LoginSms(phone, code string)
	SendSmsCode(phone, purpose string)
	SetProfile(name, avatar string)
	Logout()

	SetSkin(id string)
	SetMoveSound(on bool)
	SetPieceVoice(on bool)
	SetCoordinates(on bool)
	SetVibrate(on bool)

	LoadModes()
	StartMatch(game, mode string)
	CancelMatch()
	CreateRoom(protocol.RoomSettings)
	JoinRoom(code string)
	SetReady(ready bool)
	UpdateRoom(protocol.RoomSettings)
	HostWifi(s protocol.RoomSettings, password string)
	SetWifiPassword(string)
	JoinWifi(addrs []string, password string, wait bool)
	CancelJoinWifi()
	LookNearby()
	StopNearby()
	StartRoom()
	LeaveRoom()
	CloseRoom()
	PlayAgain()

	StartLocalGame(local.Config) error
	LocalTap(rules.Square)
	LocalUndo()
	LocalRestart()
	LocalResign()
	CloseLocalGame()

	OpenStudy()
	StudyPlace(rules.Piece, rules.Square)
	StudyMove(from, to rules.Square)
	StudyRemove(rules.Square)
	StudySetSide(rules.Color)
	StudyStandard()
	StudyClear()
	StudyReplace(fen string)
	StudyUndo()
	StudyFlip()
	StudyStart()
	StudyTap(rules.Square)
	StudyJump(n int)
	StudyStep(d int)
	StudyBranch(replace bool)
	StudyEnd()
	StudyRestart()
	StudySave(name string, whole bool, then local.StudyThen)
	StudyToSandbox()
	CloseStudy()

	LocalToSandbox()
	OnlineToSandbox()
	SandboxTap(rules.Square)
	SandboxUndo()
	SandboxJump(n int)
	SandboxStep(d int)
	SandboxReset()
	CloseSandbox()

	ShowRecords(n int)
	ReplayRecord(id int)
	ReplayRecordLike(g record.Game)
	ReplayFirst()
	ReplayJump(n int)
	ReplayStep(d int)
	ReplayToSandbox()
	ReplayToStudy()
	CloseReplay()

	SaveRecord(id int, name string)
	SaveLocalGame(name string)
	SaveImportedGame(in protocol.RecordInput)
	SaveOnlineGame(name string)
	ListSavedGames()
	CountSavedGames()
	MoreSavedGames()
	OpenSavedGame(id string)
	RenameSavedGame(id, name string)
	DeleteSavedGame(id string)
	ExportSavedGames(tag int, ids []string)
	CheckImport(tag int, games []protocol.RecordInput)
	ImportGames(tag int, games []protocol.RecordInput)
	StopSavedGames()

	OnlineTap(rules.Square)
	OnlineAsk(kind string)
	OnlineWithdrawAsk()
	OnlineAnswer(accept bool)
	OnlineResign()
	OnlineLeave()
	Reconnect()

	SendChat(kind, content string)
	MuteChat(on bool)
	SetChatOpen(open bool)
	ReportOpponent(reason, note string)
	ShowPlayer(id string)
	HidePlayer()
}

// Env is what the pages work with.
type Env struct {
	Core     Core
	Router   *ui.Router
	Account  *ui.Signal[account.Snapshot]
	Settings *ui.Signal[settings.Snapshot]
	Mode     *ui.Signal[mode.Snapshot]
	Match    *ui.Signal[match.Snapshot]
	Room     *ui.Signal[room.Snapshot]
	Local    *ui.Signal[local.Snapshot]
	Study    *ui.Signal[local.StudySnapshot]
	Draft    *ui.Signal[local.DraftSnapshot]
	Sandbox  *ui.Signal[local.SandboxSnapshot]
	Online   *ui.Signal[online.Snapshot]
	Chat     *ui.Signal[chat.Snapshot]
	Record   *ui.Signal[record.Snapshot]
	Replay   *ui.Signal[local.ReplaySnapshot]
	Link     *ui.Signal[core.Link]
	Wifi     *ui.Signal[core.Wifi]
	Nearby   *ui.Signal[core.Nearby]
	Skin     *ui.Signal[*skin.Skin]
	// Suspends counts how often the app went to the background, or the
	// computer to sleep: what plays by itself stops then.
	Suspends *ui.Signal[int]
	// Away is whether the app is in the background (or the computer asleep),
	// which the window's own state does not always say. nil means never.
	Away *ui.Signal[bool]

	// Starting: a start of matching was asked of the core, which has not
	// published a match snapshot since. The call reaches the core later, so
	// until then the mode page waits and its Back must cancel too.
	Starting *ui.Signal[bool]

	// Agreed is the check box for the two agreements, which the guide and the
	// log-in pages share; it starts as the device keeps it.
	Agreed *ui.Signal[bool]
	// WrongCode is true after the server refused the SMS code of PhoneArg's
	// page, until the code is edited.
	WrongCode *ui.Signal[bool]
	// JoinFailed is the status code of JoinFailures the server answered the
	// last room number with on the friend page, "" for none.
	JoinFailed *ui.Signal[string]

	// SetLanguage chooses the interface's language, at once, and keeps it.
	// Until it is called the app follows the system's.
	SetLanguage func(tag string)

	// BeforeClose sets what a page asks when the window's close button is
	// pressed, which quits the app; false keeps the window open. A page with a
	// game under way asks first (closing). nil, which a page sets as it goes,
	// is the default: to close.
	BeforeClose func(func() bool)
	// Quit ends the app, without asking again.
	Quit func()
	// LeaveFullScreen takes the desktop window out of full screen, which is
	// what Escape does on a page with nothing over it; false when it is not
	// in it.
	LeaveFullScreen func() bool
	// spot is where the page has its sheets and dialogs; nil for their own.
	spot func() skin.Spot

	// Open puts a page over this one; Go shows one as the core's own
	// navigation does, leaving the pages as deep.
	Open func(to core.Page, arg string)
	Go   func(to core.Page, arg string)
	// LogIn opens the log-in page; once the user has logged in, then runs over
	// the home page, to go on with what needed the account.
	LogIn func(then func())

	// Pending is what a log-in goes on with, on the page it opens next (goOn).
	Pending *Pending

	// Shown is whether the router shows the page being built, read as a signal
	// is: false while another page lies over it or it waits in the history. A
	// page takes it as it is built; nil means always.
	Shown func() bool

	// SaveFile has the user choose where the file name with data goes, by the
	// system's own dialog; then hears on the UI thread whether it was saved,
	// false with no error when the user canceled.
	SaveFile func(name string, data []byte, then func(saved bool, err error))
	// PickGame has the user choose a PGN file, by the system's own dialog, and
	// reads it; then hears on the UI thread of the games in it or of why there
	// are none (record.Import), of neither when the user canceled.
	PickGame func(then func(games []*record.Imported, err error))
	// CodeText is the text of a status code.
	CodeText func(code string) string

	// Landed is called as a moved piece comes down on the board: it plays the
	// move sound while the switch is on, and with the piece voice on one line
	// just after the knock: 绝杀 after a checkmate, 困毙 after a stalemate,
	// 将军 after a check, the move's call otherwise.
	Landed func(check bool, mate rules.Reason)
	// Lifted is called as a moved piece goes up: it tells the piece voice
	// what the move is called, said once the piece lands.
	Lifted func(board.Call)
	// Countdown is called once for each of the last ten seconds the user has
	// for a move, with how many are left: it ticks every two seconds while the move sound is on,
	// and in the last three a phone vibrates.
	Countdown func(left int)
	// Refused is called when the piece picked is told to go where it cannot:
	// it sounds while the move sound is on, and a phone vibrates once, lightly,
	// while the switch 振动 is on.
	Refused func()
	// Scan opens a phone's camera, whose picture view shows, and tells onCode, on
	// the main thread, of each QR code that comes into it; stop shuts it. The
	// system asks the user first, and does not say when they refuse.
	Scan func(onCode func(text string)) (view ui.NativeWebView, stop func(), err error)
	// NetworkSettings is the address of the system's page where the user lets the
	// app use the local network; "" where the system has no such page.
	NetworkSettings string
	// Phone says whether the app runs on a phone, which can vibrate and scan.
	Phone func() bool
	// Found is a game found by matching that waits to open, shown by the mode
	// page as 匹配成功 with its countdown. The core opens a game the moment the
	// server starts it and gives none: nil but where the state is shown alone.
	Found func() *MatchFound
	// Share offers text to the system's share sheet and reports whether the
	// sheet shows; nil where there is none.
	Share func(text string) bool
}

// Pending names the panel a page opens once, after the log-in that panel asked
// for: the user goes on where they were, and nothing is sent for them. at tells
// the games of one page apart. Package view drops it after the next page made,
// so that a page opened later never takes it.
type Pending struct {
	name string
	at   int64
}

const (
	pendingCreate = "create" // the settings of a new room
	pendingJoin   = "join"   // the input of a room number
	pendingSave   = "save"   // 录入棋谱
)

// goOn has the page opened next open the panel name.
func (e Env) goOn(name string, at int64) { *e.Pending = Pending{name, at} }

// goesOn says, once, whether the page being made is to open the panel name.
func (e Env) goesOn(name string, at int64) bool {
	if *e.Pending != (Pending{name, at}) {
		return false
	}
	*e.Pending = Pending{}
	return true
}

// keys are the skin's faces of a key under the mouse.
func (e Env) keys() skin.Keys { return e.Skin.Get().Keys }

// keyRound is the radius of a key in the look k.
func keyRound(k func() skin.Button) s.Attr {
	return s.Dynamic(func() s.Attr {
		if r := k().Radius; r > 0 {
			return s.Radius(r)
		}
		return s.Radius(theme.RadiusSm)
	})
}

// overlay is the skin's look of the panels over a game.
func (e Env) overlay() skin.Overlay {
	o := e.Skin.Get().Overlay
	if e.spot != nil {
		o.Spot = e.spot()
	}
	return o
}

// me is the account signed in; without one it has only the nickname and the
// avatar this device keeps.
func (e Env) me() protocol.Me {
	a := e.Account.Get()
	if a.Me != nil {
		return *a.Me
	}
	return protocol.Me{Name: a.Local.Name, Avatar: &a.Local.Avatar}
}

func (e Env) signedIn() bool { return e.Account.Get().Me != nil }

// online is the press of what needs an account and the server: it asks to log
// in without the first, by opening login, and says so without the second.
func (e Env) online(login *ui.Signal[bool], do func()) func() {
	c := ui.Current()
	return func() {
		switch {
		case e.Account.Peek().Me == nil:
			login.Set(true)
		case e.Link.Peek().Down:
			component.ShowToast(c, locales.ServerDownWait())
		default:
			do()
		}
	}
}

// orDown is note, or while the server cannot be reached that it cannot.
func (e Env) orDown(note func() string) func() string {
	return func() string {
		if e.Link.Get().Down {
			return locales.ServerDown()
		}
		return note()
	}
}

// scroll makes a page's content: as high as the window, scrolling when it
// needs more.
func scroll(body func()) {
	// The scroll view itself goes on under the insets at the top and the
	// bottom of the screen, so the height to fill is that of the box around it.
	box := ui.Column()
	size := box.Size()
	box.Style(s.Grow(1), s.MinHeight(0)).Children(func() {
		ui.ScrollView().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Dynamic(func() s.Attr { return s.MinHeight(size.Get().Height) })).Children(body)
		})
	})
}

// text is a line or more of text in a step of the type scale.
func text[T ui.StringValue](t T, step theme.TextStyle, c s.Color) ui.Element {
	return ui.Text(t).Style(component.TextStyle(step), s.TextColor(c))
}

// icon parses the drawing of one of the visual draft's 22-unit line icons.
func icon(path string) *ui.SVG { return component.LineIcon(22, 1.55, path) }

// backKeys has the system's Back, the swipe on a phone and the router's own keys do back, on a
// page that has something to ask or shut first.
func backKeys(back func()) {
	ui.Shortcut(0, ui.KeyBack, back)
	ui.Shortcut(ui.Cmd, ui.KeyBracketLeft, back)
	ui.Shortcut(ui.Alt, ui.KeyLeft, back)
}

// once is the press of a row or a key in what open shows: it shuts that and does do. Pressed
// again while that goes, it does nothing.
func once(open *ui.Signal[bool], do func()) func() {
	return func() {
		if open.Peek() {
			open.Set(false)
			do()
		}
	}
}

// blank is the middle of a page that has nothing to list, of what content makes.
func blank(content func()) {
	ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(theme.Space8), s.PaddingX(theme.Space20)).Children(content)
}

var (
	logoImage   = bitmap(assets.Logo)
	wordmark    = ui.MustParseSVG(assets.Wordmark)
	sceneOnline = ui.MustParseSVG(assets.SceneOnline)
	sceneWifi   = ui.MustParseSVG(assets.SceneWifi)
)

// landscape is one of the two scenes of playing with a friend, stretched over
// its box as the visual draft stretches it.
func landscape(scene *ui.SVG) ui.Element {
	return ui.Box().AccessHidden(true).Draw(func(p *ui.Painter, r ui.Rect) {
		p.Transform(ui.Matrix{A: r.W / theme.SceneWidth, D: r.H / theme.SceneHeight, X: r.X, Y: r.Y}, func() {
			p.Image(scene, ui.Rect{W: theme.SceneWidth, H: theme.SceneHeight}, ui.Contain)
		})
	})
}

// column is a page's content in the middle of a wide window, as wide as the
// home page's at most.
func column(body func()) ui.Element {
	return ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MaxWidth(theme.HomeColumn+2*theme.Space20), s.AlignSelf(s.Center)).Children(body)
}

// logo is the upright lockup of the log-in and the start page (visual spec 3.9).
func logo() {
	ui.Column().Style(s.Align(s.Center), s.Gap(theme.Space8)).Children(func() {
		ui.Image(logoImage).AccessHidden(true).Style(s.Size(s.Px(92), s.Px(92)))
		ui.Image(wordmark).Label("小J对弈").Style(s.Size(s.Px(106.4), s.Px(34.7)))
	})
}

func bitmap(data []byte) *ui.Bitmap {
	b, err := ui.DecodeBitmap(data)
	if err != nil {
		panic(err) // an embedded file
	}
	return b
}
