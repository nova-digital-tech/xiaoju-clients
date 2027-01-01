package view

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/account"
	"github.com/nova-digital-tech/xiaoju-clients/core/local"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/core/record"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
)

// fakeCore lets a test send what the core would publish, and records what the
// pages call.
type fakeCore struct {
	imported protocol.RecordInput // the game last sent by SaveImportedGame
	l        core.Listener
	calls    []string
	asks     int                    // requests for a sandbox, numbered as the core does
	chatOpen []bool                 // every SetChatOpen, apart from calls
	counted  int                    // by CountSavedGames, which asks quietly
	started  []local.Config         // by StartLocalGame
	remember bool                   // of the last LoginSms
	tag      int                    // of the last work on many saved games
	batch    []protocol.RecordInput // the games last sent by ImportGames
}

func (f *fakeCore) Subscribe(l core.Listener) func() { f.l = l; return func() {} }
func (f *fakeCore) SetForeground(bool)               {}
func (f *fakeCore) Agree()                           { f.calls = append(f.calls, "agree") }
func (f *fakeCore) CloseInvite()                     { f.calls = append(f.calls, "close invite") }
func (f *fakeCore) SetLocalProfile(name, avatar string) {
	f.calls = append(f.calls, "local profile "+name+" "+avatar)
}
func (f *fakeCore) LoginSms(phone account.Phone, code string, remember bool) {
	f.calls = append(f.calls, "sms "+phone.Full()+" "+code)
	f.remember = remember
}
func (f *fakeCore) ForgetPhone(p account.Phone) { f.calls = append(f.calls, "forget "+p.Full()) }
func (f *fakeCore) ForgetPhones()               { f.calls = append(f.calls, "forget all") }
func (f *fakeCore) ReadHistory()                { f.calls = append(f.calls, "read history") }
func (f *fakeCore) SendSmsCode(phone, purpose string) {
	f.calls = append(f.calls, "send "+phone+" "+purpose)
}
func (f *fakeCore) SetProfile(name, avatar string) {
	f.calls = append(f.calls, "profile "+name+" "+avatar)
}
func (f *fakeCore) Logout() { f.calls = append(f.calls, "logout") }

func (f *fakeCore) SetSkin(id string)      { f.calls = append(f.calls, "skin "+id) }
func (f *fakeCore) SetMoveSound(on bool)   { f.calls = append(f.calls, fmt.Sprint("sound ", on)) }
func (f *fakeCore) SetPieceVoice(on bool)  { f.calls = append(f.calls, fmt.Sprint("voice ", on)) }
func (f *fakeCore) SetVibrate(on bool)     { f.calls = append(f.calls, fmt.Sprint("vibrate ", on)) }
func (f *fakeCore) SetCoordinates(on bool) { f.calls = append(f.calls, fmt.Sprint("coordinates ", on)) }

func (f *fakeCore) LoadModes() { f.calls = append(f.calls, "modes") }
func (f *fakeCore) StartMatch(game, mode string) {
	f.calls = append(f.calls, "match "+game+" "+mode)
}
func (f *fakeCore) CancelMatch() { f.calls = append(f.calls, "cancel match") }
func (f *fakeCore) CreateRoom(s protocol.RoomSettings) {
	f.calls = append(f.calls, fmt.Sprintf("create %s %s %d %d %v", s.Game, s.HostSide, s.BaseMs, s.MoveLimitMs, s.Handicap))
}
func (f *fakeCore) JoinRoom(code string) { f.calls = append(f.calls, "join "+code) }
func (f *fakeCore) SetReady(ready bool)  { f.calls = append(f.calls, fmt.Sprint("ready ", ready)) }
func (f *fakeCore) UpdateRoom(s protocol.RoomSettings) {
	f.calls = append(f.calls, fmt.Sprintf("update %s %s %d %d %v", s.Game, s.HostSide, s.BaseMs, s.MoveLimitMs, s.Handicap))
}
func (f *fakeCore) HostWifi(s protocol.RoomSettings, password string) {
	f.calls = append(f.calls, strings.TrimSpace(fmt.Sprintf("host wifi %s %s %d %d %v %s", s.Game, s.HostSide, s.BaseMs, s.MoveLimitMs, s.Handicap, password)))
}
func (f *fakeCore) JoinWifi(addrs []string, password string, wait bool) {
	call := strings.TrimSpace(fmt.Sprint("join wifi ", addrs, " ", password))
	if wait {
		call += " wait"
	}
	f.calls = append(f.calls, call)
}
func (f *fakeCore) LookNearby()              { f.calls = append(f.calls, "look nearby") }
func (f *fakeCore) StopNearby()              { f.calls = append(f.calls, "stop nearby") }
func (f *fakeCore) SetWifiPassword(p string) { f.calls = append(f.calls, "wifi password "+p) }
func (f *fakeCore) CancelJoinWifi()          { f.calls = append(f.calls, "cancel wifi") }
func (f *fakeCore) StartRoom()               { f.calls = append(f.calls, "start room") }
func (f *fakeCore) LeaveRoom()               { f.calls = append(f.calls, "leave room") }
func (f *fakeCore) CloseRoom()               { f.calls = append(f.calls, "close room") }
func (f *fakeCore) PlayAgain()               { f.calls = append(f.calls, "play again") }

func (f *fakeCore) StartLocalGame(cfg local.Config) error {
	f.calls = append(f.calls, "start "+string(cfg.Level))
	f.started = append(f.started, cfg)
	return nil
}
func (f *fakeCore) LocalTap(sq rules.Square) { f.calls = append(f.calls, "tap "+sq.String()) }
func (f *fakeCore) LocalUndo()               { f.calls = append(f.calls, "undo") }
func (f *fakeCore) LocalRestart()            { f.calls = append(f.calls, "restart") }
func (f *fakeCore) LocalResign()             { f.calls = append(f.calls, "resign") }
func (f *fakeCore) CloseLocalGame()          { f.calls = append(f.calls, "close") }

func (f *fakeCore) OpenStudy() { f.calls = append(f.calls, "study") }
func (f *fakeCore) StudyPlace(p rules.Piece, sq rules.Square) {
	f.calls = append(f.calls, "place "+p.String()+" "+sq.String())
}
func (f *fakeCore) StudyMove(from, to rules.Square) {
	f.calls = append(f.calls, "move "+from.String()+" "+to.String())
}
func (f *fakeCore) StudyRemove(sq rules.Square) { f.calls = append(f.calls, "remove "+sq.String()) }
func (f *fakeCore) StudySetSide(c rules.Color)  { f.calls = append(f.calls, "side "+c.String()) }
func (f *fakeCore) StudyStandard()              { f.calls = append(f.calls, "standard") }
func (f *fakeCore) StudyClear()                 { f.calls = append(f.calls, "clear") }
func (f *fakeCore) StudyReplace(fen string)     { f.calls = append(f.calls, "study replace "+fen) }
func (f *fakeCore) StudyUndo()                  { f.calls = append(f.calls, "study undo") }
func (f *fakeCore) StudyFlip()                  { f.calls = append(f.calls, "study flip") }
func (f *fakeCore) StudyStart()                 { f.calls = append(f.calls, "study start") }
func (f *fakeCore) StudyTap(sq rules.Square)    { f.calls = append(f.calls, "study tap "+sq.String()) }
func (f *fakeCore) StudyJump(n int)             { f.calls = append(f.calls, fmt.Sprint("study jump ", n)) }
func (f *fakeCore) StudyStep(d int)             { f.calls = append(f.calls, fmt.Sprint("study step ", d)) }
func (f *fakeCore) StudyBranch(replace bool) {
	f.calls = append(f.calls, fmt.Sprint("study branch ", replace))
}
func (f *fakeCore) StudyEnd()     { f.calls = append(f.calls, "study end") }
func (f *fakeCore) StudyRestart() { f.calls = append(f.calls, "study restart") }
func (f *fakeCore) StudySave(name string, whole bool, then local.StudyThen) {
	f.calls = append(f.calls, fmt.Sprintf("study save %s %v %d", name, whole, then))
}
func (f *fakeCore) StudyToSandbox()            { f.calls = append(f.calls, "study sandbox") }
func (f *fakeCore) CloseStudy()                { f.calls = append(f.calls, "close study") }
func (f *fakeCore) LocalToSandbox() int        { return f.askSandbox("local sandbox") }
func (f *fakeCore) OnlineToSandbox() int       { return f.askSandbox("online sandbox") }
func (f *fakeCore) SandboxTap(sq rules.Square) { f.calls = append(f.calls, "sandbox tap "+sq.String()) }
func (f *fakeCore) SandboxUndo()               { f.calls = append(f.calls, "sandbox undo") }
func (f *fakeCore) SandboxJump(n int)          { f.calls = append(f.calls, fmt.Sprintf("sandbox jump %d", n)) }
func (f *fakeCore) SandboxStep(d int)          { f.calls = append(f.calls, fmt.Sprint("sandbox step ", d)) }
func (f *fakeCore) SandboxReset()              { f.calls = append(f.calls, "sandbox reset") }
func (f *fakeCore) CloseSandbox() int          { return f.askSandbox("close sandbox") }

func (f *fakeCore) ShowRecords(n int)   { f.calls = append(f.calls, fmt.Sprint("records ", n)) }
func (f *fakeCore) ReplayRecord(id int) { f.calls = append(f.calls, fmt.Sprint("replay ", id)) }
func (f *fakeCore) ReplayRecordLike(g record.Game) {
	f.calls = append(f.calls, fmt.Sprint("replay like ", g.PlayedAt))
}
func (f *fakeCore) ReplayFirst()     { f.calls = append(f.calls, "replay first") }
func (f *fakeCore) ReplayJump(n int) { f.calls = append(f.calls, fmt.Sprint("replay jump ", n)) }
func (f *fakeCore) ReplayStep(d int) { f.calls = append(f.calls, fmt.Sprint("replay step ", d)) }
func (f *fakeCore) ReplayToSandbox() { f.calls = append(f.calls, "replay sandbox") }
func (f *fakeCore) ReplayToStudy()   { f.calls = append(f.calls, "replay study") }

// CloseReplay publishes the empty replay, as the core does: a page that still
// shows the replay then has no game.
func (f *fakeCore) CloseReplay() {
	f.calls = append(f.calls, "close replay")
	if f.l != nil {
		f.l.Snapshot(local.ReplaySnapshot{})
	}
}

func (f *fakeCore) SaveRecord(id int, name string) {
	f.calls = append(f.calls, fmt.Sprintf("save record %d %s", id, name))
}
func (f *fakeCore) SaveLocalGame(name string) { f.calls = append(f.calls, "save local "+name) }
func (f *fakeCore) SaveImportedGame(in protocol.RecordInput) {
	f.imported = in
	f.calls = append(f.calls, "save import "+in.Name)
}
func (f *fakeCore) SaveOnlineGame(name string) { f.calls = append(f.calls, "save online "+name) }
func (f *fakeCore) CountSavedGames()           { f.counted++ }
func (f *fakeCore) ListSavedGames()            { f.calls = append(f.calls, "saved list") }
func (f *fakeCore) MoreSavedGames()            { f.calls = append(f.calls, "saved more") }
func (f *fakeCore) OpenSavedGame(id string)    { f.calls = append(f.calls, "saved open "+id) }
func (f *fakeCore) RenameSavedGame(id, name string) {
	f.calls = append(f.calls, "saved rename "+id+" "+name)
}
func (f *fakeCore) DeleteSavedGame(id string) { f.calls = append(f.calls, "saved delete "+id) }
func (f *fakeCore) ExportSavedGames(tag int, ids []string) {
	f.tag = tag
	f.calls = append(f.calls, "saved export "+strings.Join(ids, " "))
}
func (f *fakeCore) CheckImport(tag int, games []protocol.RecordInput) {
	f.tag = tag
	f.calls = append(f.calls, "saved check "+gameNames(games))
}
func (f *fakeCore) ImportGames(tag int, games []protocol.RecordInput) {
	f.tag, f.batch = tag, games
	f.calls = append(f.calls, "saved import "+gameNames(games))
}
func (f *fakeCore) StopSavedGames() { f.calls = append(f.calls, "saved stop") }

func gameNames(games []protocol.RecordInput) string {
	var names []string
	for _, g := range games {
		names = append(names, g.Name)
	}
	return strings.Join(names, " ")
}

func (f *fakeCore) OnlineTap(sq rules.Square) { f.calls = append(f.calls, "online tap "+sq.String()) }
func (f *fakeCore) OnlineAsk(kind string)     { f.calls = append(f.calls, "ask "+kind) }
func (f *fakeCore) OnlineWithdrawAsk()        { f.calls = append(f.calls, "withdraw") }
func (f *fakeCore) OnlineAnswer(accept bool) {
	f.calls = append(f.calls, fmt.Sprint("answer ", accept))
}
func (f *fakeCore) OnlineResign() { f.calls = append(f.calls, "online resign") }
func (f *fakeCore) OnlineLeave()  { f.calls = append(f.calls, "online leave") }
func (f *fakeCore) Reconnect()    { f.calls = append(f.calls, "reconnect") }

func (f *fakeCore) SendChat(kind, content string) {
	f.calls = append(f.calls, "chat "+kind+" "+content)
}
func (f *fakeCore) MuteChat(on bool)     { f.calls = append(f.calls, fmt.Sprint("mute ", on)) }
func (f *fakeCore) SetChatOpen(on bool)  { f.chatOpen = append(f.chatOpen, on) }
func (f *fakeCore) ShowPlayer(id string) { f.calls = append(f.calls, "player "+id) }
func (f *fakeCore) HidePlayer()          { f.calls = append(f.calls, "hide player") }
func (f *fakeCore) ReportOpponent(reason, note string) {
	f.calls = append(f.calls, "report "+reason)
}

// testLanguage is the device's language in the tests: the choice MyGo keeps
// ("" follows the system) and the system's. What MyGo would show goes to the
// Tester of start, not to the device.
var testLanguage = struct {
	chosen, system string
	tester         *ui.Tester
}{system: "zh-Hans"}

// shown is the language MyGo shows for the choice tag.
func shown(tag string) string {
	if tag == "" {
		return testLanguage.system
	}
	return tag
}

func init() {
	language.set = func(tag string) {
		testLanguage.chosen = tag
		if testLanguage.tester != nil {
			testLanguage.tester.SetLocale(shown(tag))
		}
	}
}

func start(t *testing.T) (*fakeCore, *App, *ui.Tester) {
	t.Helper()
	return startKept(t, "")
}

// startKept starts the app on a device where MyGo kept the language chosen.
func startKept(t *testing.T, chosen string) (*fakeCore, *App, *ui.Tester) {
	t.Helper()
	f := &fakeCore{}
	var tt *ui.Tester
	testLanguage.chosen, testLanguage.tester = chosen, nil
	a := New(f)
	tt = ui.NewTester(a.View, 360, 740)
	testLanguage.tester = tt
	t.Cleanup(func() { testLanguage.tester = nil; tt.Close() })
	tt.SetLocale(shown(chosen))
	return f, a, tt
}

// notify sends n and lets the page transition end.
func notify(f *fakeCore, tt *ui.Tester, n core.Notification) {
	f.l.Notify(n)
	tt.Frame()
	tt.Advance(time.Second)
}

func wantPath(t *testing.T, a *App, want string) {
	t.Helper()
	if got := ui.Untrack(a.Router.Path); got != want {
		t.Fatalf("page %s, want %s", got, want)
	}
}

func wantText(t *testing.T, tt *ui.Tester, want string) {
	t.Helper()
	if !tt.HasText(want) && !hasLabel(tt, want) { // a line drawn in parts has it as its label
		t.Errorf("no text %q; the window shows %q", want, tt.Texts())
	}
}

func TestNavigate(t *testing.T) {
	type step struct {
		to   core.Page
		arg  string
		path string // after the notification
	}
	home := step{core.PageHome, "", "/home"}
	room := step{core.PageRoom, "1234567", "/room/1234567"}
	for name, c := range map[string]struct {
		steps []step
		back  string // the page Back shows then; empty when there is none
	}{
		"log in":            {[]step{{core.PageLogin, "", "/login"}, home}, ""},
		"log out of a room": {[]step{home, room, {core.PageLogin, "", "/login"}}, ""},
		"match":             {[]step{home, {core.PageMode, "xiangqi/rated", "/mode/xiangqi/rated"}, {core.PageGame, "g1", "/game/g1"}}, "/mode/xiangqi/rated"},
		"another game":      {[]step{home, {core.PageGame, "g1", "/game/g1"}, {core.PageGame, "g2", "/game/g2"}}, "/home"},
		"room again":        {[]step{home, {core.PageFriend, "", "/friend"}, room, {core.PageGame, "g1", "/game/g1"}, room}, "/friend"},
		"room closed":       {[]step{home, room, {core.PageFriend, "", "/friend"}}, "/home"},
	} {
		t.Run(name, func(t *testing.T) {
			f, a, tt := start(t)
			for _, s := range c.steps {
				notify(f, tt, core.Navigate{To: s.to, Arg: s.arg})
				wantPath(t, a, s.path)
				if got, want := ui.Untrack(a.Router.Title), pages[s.to].title(); got != want {
					t.Errorf("page title %q, want %q", got, want)
				}
			}
			last := c.steps[len(c.steps)-1].path
			tt.Key(0, ui.KeyBack)
			tt.Advance(time.Second)
			if c.back == "" {
				wantPath(t, a, last)
			} else {
				wantPath(t, a, c.back)
			}
			// No page that was left comes back with the keys for "forward".
			here := ui.Untrack(a.Router.Path)
			tt.Key(0, ui.KeyForward)
			tt.Key(ui.Cmd, ui.KeyBracketRight)
			tt.Key(ui.Alt, ui.KeyRight)
			wantPath(t, a, here)
		})
	}
}

// Every page of the core has its row in the table.
func TestPages(t *testing.T) {
	for p := core.PageLogin; p <= core.PageSavedGames; p++ {
		if _, ok := pages[p]; !ok {
			t.Errorf("page %d has no row", p)
		}
	}
}

// What the core sends before the window exists arrives once it does.
func TestBeforeWindow(t *testing.T) {
	f := &fakeCore{}
	a := New(f)
	f.l.Snapshot(account.Snapshot{State: account.SignedIn, Me: &protocol.Me{ID: "u1"}})
	f.l.Notify(core.Navigate{To: core.PageHome})
	tt := ui.NewTester(a.View, 360, 740)
	defer tt.Close()
	tt.Frame()
	wantPath(t, a, "/home")
	if got := a.Account.Peek(); got.Me == nil || got.Me.ID != "u1" {
		t.Errorf("account signal holds %+v", got)
	}
}

// Switching the language changes a page's text and a toast's, and leaves the
// page stack alone.
func TestLanguage(t *testing.T) {
	f, a, tt := start(t)
	notify(f, tt, core.Navigate{To: core.PageHome})
	notify(f, tt, core.Navigate{To: core.PageFriend})
	for _, c := range []struct{ lang, page, toast string }{
		{"zh-Hans", "好友对战", "你已经在好友房间里"},
		{"en", "Play a friend", "You are already in a friend room."},
		{"zh-Hant", "好友對戰", "你已經在好友房間裡"},
	} {
		tt.SetLocale(c.lang)
		wantText(t, tt, c.page)
		f.l.Notify(core.Toast{Code: "already-in-room"})
		tt.Frame()
		wantText(t, tt, c.toast)
		wantPath(t, a, "/friend")
	}
	tt.SetLocale("en") // while the toast still shows
	wantText(t, tt, "You are already in a friend room.")
	tt.Advance(3 * time.Second)
	if tt.HasText("You are already in a friend room.") {
		t.Error("the toast is still shown")
	}
	a.Router.Back()
	tt.Frame()
	wantPath(t, a, "/home")
}

// Every code the core may put in a Toast has its text in the three languages:
// the status codes of codes.md §1 and the close codes that end the
// connection, except 4003, which leads to log-in.
func TestCodes(t *testing.T) {
	doc, err := os.ReadFile("../spec/codes.md")
	if err != nil {
		t.Fatal(err)
	}
	_, part, _ := strings.Cut(string(doc), "## 1. ")
	part, _, _ = strings.Cut(part, "\n## ")
	codes := []string{"4002", "4005", protocol.CodeStorageFailed}
	for _, m := range regexp.MustCompile("(?m)^\\| `([a-z-]+)`").FindAllStringSubmatch(part, -1) {
		codes = append(codes, m[1])
	}
	if len(codes) < 40 {
		t.Fatalf("read only %d codes from codes.md", len(codes))
	}
	for _, lang := range []string{"zh-Hans", "en", "zh-Hant"} {
		for _, code := range codes {
			if _, got, ok := locales.Catalog.Message(lang, codeKey(code)); !ok || got != lang {
				t.Errorf("%s has no text for %s", lang, code)
			}
		}
	}
	if got := codeText("no-such-code"); got != locales.CodeInternal() {
		t.Errorf("an unknown code reads %q", got)
	}
}

// The window is never zoomed: a page is as wide as the window, in DIP.
func TestNoZoom(t *testing.T) {
	var c *ui.Context
	a := New(&fakeCore{})
	tt := ui.NewTester(func() { c = ui.Current(); a.View() }, 430, 900)
	defer tt.Close()
	for _, width := range []float32{320, 360, 430, 1280} {
		tt.Resize(width, 800)
		tt.Frame()
		if got, zoom := c.Size().Peek(), c.Zoom(); got.Width != width || zoom != 1 {
			t.Errorf("window %v wide: page %v wide, zoom %v", width, got.Width, zoom)
		}
	}
}

// askSandbox numbers a request for a sandbox, or a closing, as the core does. The fake core
// answers none by itself: a test publishes the answer with answer, when it
// wants it to arrive.
func (f *fakeCore) askSandbox(call string) int {
	f.calls = append(f.calls, call)
	f.asks++
	return f.asks
}

// answer publishes sb as the core's answer to the latest request for a
// sandbox, or closing of one.
func (f *fakeCore) answer(tt interface{ Frame() }, sb local.SandboxSnapshot) {
	sb.Ask = f.asks
	f.l.Snapshot(sb)
	tt.Frame()
}

// reply publishes sb as what the core has after the request or closing ask.
func (f *fakeCore) reply(tt interface{ Frame() }, sb local.SandboxSnapshot, ask int) {
	sb.Ask = ask
	f.l.Snapshot(sb)
	tt.Frame()
}
