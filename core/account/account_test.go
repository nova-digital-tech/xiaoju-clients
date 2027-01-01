package account

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/platform"
	"github.com/nova-digital-tech/xiaoju-clients/platform/mock"
)

const meJSON = `{"id":"u_1","name":"棋友1001","avatar":"m","bindings":["phone"],
	"ratings":{"xiangqi":{"placed":false,"placementGames":2,"placementTotal":5,"score":null,"level":null,"bestLevel":null,"games":2,"wins":1,"draws":0,"losses":1},
	"jieqi":{"placed":true,"placementGames":5,"placementTotal":5,"score":1520,"level":7,"bestLevel":8,"games":9,"wins":5,"draws":1,"losses":3}}}`

func session(token string, isNew bool) string {
	return fmt.Sprintf(`{"token":%q,"expiresAt":1799000000000,"account":%s,"isNew":%v}`, token, meJSON, isNew)
}

// server is a scripted HTTP server: replies maps "METHOD path" to a JSON
// reply or a *protocol.Error. It answers at once.
type server struct {
	replies map[string]any
	calls   []string // "METHOD path body"
	// hold keeps the replies back, in held, until a test lets them go.
	hold bool
	held []func()
}

func (s *server) do(method, path string, _ url.Values, in, out any, done func(error)) {
	body := ""
	if in != nil {
		b, _ := json.Marshal(in)
		body = string(b)
	}
	s.calls = append(s.calls, strings.TrimSpace(method+" "+path+" "+body))
	if s.hold {
		reply := s.replies[method+" "+path]
		s.held = append(s.held, func() { s.answer(reply, out, done) })
		return
	}
	s.answer(s.replies[method+" "+path], out, done)
}

func (s *server) answer(reply, out any, done func(error)) {
	switch r := reply.(type) {
	case string:
		if out != nil {
			if err := json.Unmarshal([]byte(r), out); err != nil {
				panic(err)
			}
		}
		done(nil)
	case error:
		done(r)
	default:
		done(errors.New("no route"))
	}
}

type fixture struct {
	a       *Account
	srv     *server
	secure  *mock.SecureStorage
	storage *mock.Storage
	login   *mock.Login
	clock   *mock.Clock
	last    Snapshot
	toasts  []string
	signins []string
	outs    int
}

func newFixture(secure *mock.SecureStorage) *fixture {
	f := &fixture{srv: &server{replies: map[string]any{}}, secure: secure, storage: mock.NewStorage(), login: mock.NewLogin(), clock: mock.NewClock(time.Unix(1000, 0))}
	f.a = New(Config{
		Secure: secure, Storage: f.storage, Login: f.login, Clock: f.clock, Do: f.srv.do,
		Publish: func(s Snapshot) { f.last = s },
		Events: Events{
			SignedIn: func(id string, isNew, restored bool) {
				// The event may open a page, which shows the last snapshot.
				if f.last.Me == nil || f.last.Me.ID != id {
					panic("SignedIn before the account's snapshot")
				}
				f.signins = append(f.signins, fmt.Sprintf("%s %v %v", id, isNew, restored))
			},
			SignedOut: func() { f.outs++ },
			Toast:     func(code string) { f.toasts = append(f.toasts, code) },
		},
	})
	return f
}

func (f *fixture) storedToken(t *testing.T) string {
	t.Helper()
	data, err := f.secure.Load(KeySession)
	if err != nil {
		return ""
	}
	var s stored
	if err := json.Unmarshal(data, &s); err != nil {
		t.Fatal(err)
	}
	return s.Token
}

func TestEveryLogin(t *testing.T) {
	for _, tc := range []struct {
		name, route, body string
		run               func(*Account)
	}{
		{"sms", "POST /v1/auth/sms/login", `{"phone":"+8613800000000","code":"123456"}`, func(a *Account) { a.LoginSms(testPhone, "123456", false) }},
		{"one-tap", "POST /v1/auth/one-tap", `{"credential":"mock-credential"}`, (*Account).LoginOneTap},
		{"wechat", "POST /v1/auth/wechat", `{"code":"mock-credential"}`, (*Account).LoginWeChat},
		{"qq", "POST /v1/auth/qq", `{"credential":"mock-credential"}`, (*Account).LoginQQ},
	} {
		f := newFixture(mock.NewSecureStorage())
		f.a.Start()
		if f.last.State != SignedOut {
			t.Fatalf("%s: state at start %v", tc.name, f.last.State)
		}
		f.srv.replies[tc.route] = session("tok-"+tc.name, true)
		tc.run(f.a)
		if len(f.srv.calls) != 1 || !strings.HasPrefix(f.srv.calls[0], tc.route+" "+tc.body) {
			t.Errorf("%s: calls %q", tc.name, f.srv.calls)
		}
		if f.last.State != SignedIn || f.last.Busy || f.last.Me == nil || f.last.Me.ID != "u_1" || f.a.Token() != "tok-"+tc.name {
			t.Errorf("%s: snapshot %+v token %q", tc.name, f.last, f.a.Token())
		}
		if got := f.storedToken(t); got != "tok-"+tc.name {
			t.Errorf("%s: stored token %q", tc.name, got)
		}
		if want := "u_1 true false"; len(f.signins) != 1 || f.signins[0] != want {
			t.Errorf("%s: signed in %q, want %q", tc.name, f.signins, want)
		}
	}
}

func TestLoginFailures(t *testing.T) {
	f := newFixture(mock.NewSecureStorage())
	f.a.Start()
	f.login.Err = errors.New("cancelled")
	f.a.LoginWeChat()
	f.login.Err = nil
	f.srv.replies["POST /v1/auth/sms/login"] = &protocol.Error{Code: "invalid-code"}
	f.a.LoginSms(testPhone, "000000", false)
	f.a.LoginQQ() // no route: the request never got an answer
	if want := "[login-failed invalid-code unavailable]"; fmt.Sprint(f.toasts) != want {
		t.Fatalf("toasts %v, want %s", f.toasts, want)
	}
	if f.last.State != SignedOut || f.last.Busy || f.storedToken(t) != "" || len(f.signins) != 0 {
		t.Fatalf("after failures: %+v", f.last)
	}
}

func TestStart(t *testing.T) {
	t.Run("session", func(t *testing.T) {
		secure := mock.NewSecureStorage()
		f := newFixture(secure)
		f.srv.replies["POST /v1/auth/sms/login"] = session("tok", false)
		f.a.Start()
		f.a.LoginSms(Phone{Number: "1"}, "2", false)

		g := newFixture(secure) // the app started again
		g.srv.replies["GET /v1/me"] = strings.Replace(meJSON, "棋友1001", "新名字", 1)
		g.a.Start()
		if g.a.Token() != "tok" || g.last.State != SignedIn || g.last.Me.Name != "新名字" {
			t.Fatalf("restored: token %q snapshot %+v", g.a.Token(), g.last)
		}
		if fmt.Sprint(g.signins) != "[u_1 false true]" || fmt.Sprint(g.srv.calls) != "[GET /v1/me]" {
			t.Fatalf("signins %q calls %q", g.signins, g.srv.calls)
		}
	})
	t.Run("corrupt session", func(t *testing.T) {
		secure := mock.NewSecureStorage()
		secure.Save(KeySession, []byte("{not json"))
		f := newFixture(secure)
		f.a.Start()
		if f.last.State != SignedOut || len(f.srv.calls) != 0 {
			t.Fatalf("snapshot %+v calls %q", f.last, f.srv.calls)
		}
		if _, err := secure.Load(KeySession); !errors.Is(err, platform.ErrNotFound) {
			t.Fatal("corrupt session kept")
		}
	})
}

func signedIn(t *testing.T) *fixture {
	f := newFixture(mock.NewSecureStorage())
	f.srv.replies["POST /v1/auth/sms/login"] = session("tok", false)
	f.a.Start()
	f.a.LoginSms(Phone{Number: "1"}, "2", false)
	f.srv.calls = nil
	return f
}

func TestProfileAndBindings(t *testing.T) {
	f := signedIn(t)
	renamed := strings.Replace(meJSON, "棋友1001", "小J", 1)
	bound := strings.Replace(renamed, `["phone"]`, `["phone","wechat"]`, 1)
	f.srv.replies["PATCH /v1/me"] = renamed
	f.srv.replies["POST /v1/me/bindings/wechat"] = bound
	f.srv.replies["DELETE /v1/me/bindings/wechat"] = renamed
	f.srv.replies["POST /v1/me/bindings/qq"] = &protocol.Error{Code: "binding-taken"}
	f.srv.replies["DELETE /v1/me/bindings/phone"] = &protocol.Error{Code: "last-binding"}

	f.a.SetProfile("", "f")
	f.a.SetProfile("小J", "f")
	f.a.SetProfile("小J", "")
	f.a.BindWeChat()
	if got := f.last.Me.Bindings; fmt.Sprint(got) != "[phone wechat]" {
		t.Fatalf("bindings after bind %v", got)
	}
	f.a.Unbind("wechat")
	f.a.BindQQ()
	f.a.Unbind("phone")
	want := []string{
		`PATCH /v1/me {"avatar":"f"}`,
		`PATCH /v1/me {"name":"小J","avatar":"f"}`,
		`PATCH /v1/me {"name":"小J"}`,
		`POST /v1/me/bindings/wechat {"code":"mock-credential"}`,
		`DELETE /v1/me/bindings/wechat`,
		`POST /v1/me/bindings/qq {"credential":"mock-credential"}`,
		`DELETE /v1/me/bindings/phone`,
	}
	if fmt.Sprint(f.srv.calls) != fmt.Sprint(want) {
		t.Fatalf("calls\n %q\nwant\n %q", f.srv.calls, want)
	}
	if f.last.Me.Name != "小J" || fmt.Sprint(f.last.Me.Bindings) != "[phone]" || fmt.Sprint(f.toasts) != "[binding-taken last-binding]" {
		t.Fatalf("snapshot %+v toasts %v", *f.last.Me, f.toasts)
	}
	// The saved session follows the account, for the next start.
	data, _ := f.secure.Load(KeySession)
	if !strings.Contains(string(data), "小J") {
		t.Fatalf("stored session %s", data)
	}
}

// A log-in uses the code up: the wait for another ends, so that logging in
// again right after logging out can ask for one.
func TestLoginEndsSmsWait(t *testing.T) {
	f := newFixture(mock.NewSecureStorage())
	f.a.Start()
	f.srv.replies["POST /v1/auth/sms/send"] = `{"retryAfterMs":60000}`
	f.srv.replies["POST /v1/auth/sms/login"] = session("tok", true)
	f.a.SendSmsCode("+8613800000000", protocol.PurposeLogin)
	if f.last.SmsResendAt.IsZero() {
		t.Fatal("no wait after a code was sent")
	}
	f.a.LoginSms(testPhone, "123456", false)
	if f.last.State != SignedIn || !f.last.SmsResendAt.IsZero() {
		t.Fatalf("state %v, resend at %v", f.last.State, f.last.SmsResendAt)
	}
}

func TestBindPhone(t *testing.T) {
	f := signedIn(t)
	f.srv.replies["POST /v1/auth/sms/send"] = `{"retryAfterMs":60000}`
	f.srv.replies["POST /v1/me/bindings/phone"] = meJSON
	f.a.SendSmsCode("13900000000", protocol.PurposeBind)
	if !f.last.SmsResendAt.Equal(f.clock.Now().Add(time.Minute)) {
		t.Fatalf("resend at %v", f.last.SmsResendAt)
	}
	f.a.BindPhone("13900000000", "654321")
	if !f.last.SmsResendAt.IsZero() { // the code is used: another may be asked for at once
		t.Fatalf("after the code was used, resend at %v", f.last.SmsResendAt)
	}
	f.a.BindPhoneOneTap()
	want := []string{
		`POST /v1/auth/sms/send {"phone":"13900000000","purpose":"bind"}`,
		`POST /v1/me/bindings/phone {"phone":"13900000000","code":"654321"}`,
		`POST /v1/me/bindings/phone {"credential":"mock-credential"}`,
	}
	if fmt.Sprint(f.srv.calls) != fmt.Sprint(want) {
		t.Fatalf("calls %q", f.srv.calls)
	}
}

func TestLogout(t *testing.T) {
	f := signedIn(t)
	f.srv.replies["POST /v1/auth/logout"] = ""
	f.a.Logout()
	if fmt.Sprint(f.srv.calls) != "[POST /v1/auth/logout]" || f.outs != 1 {
		t.Fatalf("calls %q signed out %d", f.srv.calls, f.outs)
	}
	if f.last.State != SignedOut || f.last.Me != nil || f.a.Token() != "" || f.storedToken(t) != "" {
		t.Fatalf("after logout: %+v token %q", f.last, f.a.Token())
	}
}

func TestInvalidate(t *testing.T) {
	f := signedIn(t)
	if !f.a.Invalidate() || f.storedToken(t) != "" || f.a.Token() != "" || f.last.State != SignedOut {
		t.Fatalf("after invalidate: %+v", f.last)
	}
	if f.a.Invalidate() {
		t.Fatal("second invalidate reported a session")
	}
}

// A reply to a request made before the session ended does not bring it back.
func TestLateReplyDropped(t *testing.T) {
	f := signedIn(t)
	var pending func(error)
	var out any
	f.a.cfg.Do = func(_, _ string, _ url.Values, _, o any, done func(error)) { out, pending = o, done }
	f.a.Refresh()
	f.a.cfg.Do = f.srv.do
	f.a.Logout()
	json.Unmarshal([]byte(meJSON), out)
	pending(nil)
	if f.last.State != SignedOut || f.last.Me != nil || f.last.Busy {
		t.Fatalf("late reply applied: %+v", f.last)
	}
}

func TestSnapshotClone(t *testing.T) {
	f := signedIn(t)
	s := f.last.Clone()
	s.Me.Bindings[0] = "x"
	*s.Me.Avatar = "x"
	*s.Me.Ratings.Jieqi.Level = 99
	if g := f.last; g.Me.Bindings[0] != "phone" || *g.Me.Avatar != "m" || *g.Me.Ratings.Jieqi.Level != 7 {
		t.Fatalf("clone shares data: %+v", *g.Me)
	}
}

// The snapshot says which log-in methods the device offers.
func TestMethodsOffered(t *testing.T) {
	f := newFixture(mock.NewSecureStorage())
	f.login.Missing = []platform.LoginMethod{platform.LoginQQ}
	f.a.Start()
	if !f.last.WeChat || f.last.QQ {
		t.Errorf("WeChat %v, QQ %v; want WeChat alone", f.last.WeChat, f.last.QQ)
	}
}

// brokenSecure fails to load the session, or to delete anything, while told to.
type brokenSecure struct {
	*mock.SecureStorage
	load, del bool
}

func (s *brokenSecure) Load(key string) ([]byte, error) {
	if s.load && key == KeySession {
		return nil, errors.New("locked")
	}
	return s.SecureStorage.Load(key)
}

func (s *brokenSecure) Delete(key string) error {
	if s.del {
		return errors.New("locked")
	}
	return s.SecureStorage.Delete(key)
}

func broken(secure *mock.SecureStorage, load, del bool) *fixture {
	f := newFixture(secure)
	f.a.cfg.Secure = &brokenSecure{secure, load, del}
	return f
}

// A session that could not be read once is kept, and one that could
// not be deleted at log-out does not sign in again.
func TestSecureStorageFailures(t *testing.T) {
	secure := mock.NewSecureStorage()
	kept, _ := json.Marshal(map[string]any{"token": "tok", "me": json.RawMessage(meJSON)})
	_ = secure.Save(KeySession, kept)
	f := broken(secure, true, false)
	f.a.Start()
	if d, _ := secure.Load(KeySession); string(d) != string(kept) || len(f.srv.calls) != 0 || f.last.State != SignedOut {
		t.Fatalf("session %s, calls %q, state %v", d, f.srv.calls, f.last.State)
	}

	f = broken(secure, false, true)
	f.a.Start()
	if f.last.State != SignedIn {
		t.Fatalf("not signed in: %+v", f.last)
	}
	f.a.Logout()
	f = newFixture(secure)
	f.a.Start()
	if f.last.State != SignedOut {
		t.Fatalf("signed in again after log-out: %+v", f.last)
	}
}

// What the device keeps of a user without an account: nothing is sent, it is
// there after a restart, and the invitation shows after the third game only.
func TestLocalUser(t *testing.T) {
	f := newFixture(mock.NewSecureStorage())
	f.a.Start()
	if f.last.State != SignedOut || f.last.Local != (Local{}) {
		t.Fatalf("a new device: %+v", f.last)
	}
	f.a.Agree()
	f.a.SetLocalProfile("老棋", "k")
	for i := 1; i <= InviteAfter+2; i++ {
		f.a.ComputerGameEnded()
		if got := f.last.Invite(); got != (i == InviteAfter) {
			t.Errorf("after %d games the invitation is %v", i, got)
		}
	}
	if len(f.srv.calls) != 0 || f.a.Name() != "老棋" {
		t.Fatalf("calls %q, name %q", f.srv.calls, f.a.Name())
	}
	want := Local{Agreed: true, Name: "老棋", Avatar: "k", Games: InviteAfter + 1}

	g := newFixture(mock.NewSecureStorage())
	g.a.cfg.Storage = f.a.cfg.Storage
	g.a.Start()
	if g.last.Local != want {
		t.Fatalf("after a restart %+v, want %+v", g.last.Local, want)
	}
	// Signed in, the account's name counts and its games do not.
	g.srv.replies["POST /v1/auth/sms/login"] = session("tok", false)
	g.a.setLocal(func(l *Local) { l.Games = InviteAfter - 1 })
	g.a.LoginSms(Phone{Number: "1"}, "2", false)
	g.a.ComputerGameEnded()
	if g.a.Name() != "棋友1001" || g.last.Local.Games != InviteAfter-1 || g.last.Invite() {
		t.Fatalf("signed in: %q %+v", g.a.Name(), g.last)
	}
}

func TestInviteClosedForGood(t *testing.T) {
	f := newFixture(mock.NewSecureStorage())
	f.a.Start()
	for range InviteAfter {
		f.a.ComputerGameEnded()
	}
	f.a.CloseInvite()
	f.a.ComputerGameEnded()
	if f.last.Invite() || f.last.Local.Games != InviteAfter+1 {
		t.Fatalf("%+v", f.last.Local)
	}
}

// A profile that cannot be kept lasts until the app quits, and the user is told.
func TestLocalNotSaved(t *testing.T) {
	f := newFixture(mock.NewSecureStorage())
	f.a.Start()
	f.a.cfg.Storage = fullStorage{f.a.cfg.Storage}
	f.a.SetLocalProfile("老棋", "m")
	if f.last.Local.Name != "老棋" || fmt.Sprint(f.toasts) != "[storage-failed]" {
		t.Fatalf("%+v, toasts %v", f.last.Local, f.toasts)
	}
}

type fullStorage struct{ platform.Storage }

func (fullStorage) Save(string, []byte) error { return errors.New("disk full") }

func TestDefaultName(t *testing.T) {
	if n := DefaultName(); !regexp.MustCompile(`^棋友\d{4}$`).MatchString(n) {
		t.Fatalf("%q", n)
	}
}

// withPhone is meJSON as a server that masks the bound phone sends it.
func withPhone(masked string) string {
	return strings.Replace(meJSON, `"bindings":["phone"],`, `"bindings":["phone"],"maskedPhone":"`+masked+`",`, 1)
}

// The masked phone is the last answer's: it comes with a log-in, a restored
// session, an edit and a binding, and goes with the reply that has none, the
// log-out and another account. Nothing of it is kept in plain storage.
func TestMaskedPhoneFollowsTheAccount(t *testing.T) {
	f := newFixture(mock.NewSecureStorage())
	masked := func(when, want string) {
		t.Helper()
		got := ""
		if f.last.Me != nil {
			got = f.last.Me.MaskedPhone
		}
		if got != want {
			t.Errorf("%s: masked phone %q, want %q", when, got, want)
		}
	}
	login := func(reply string) {
		f.srv.replies["POST /v1/auth/sms/login"] = fmt.Sprintf(`{"token":"tok","expiresAt":1799000000000,"account":%s,"isNew":false}`, reply)
		f.a.LoginSms(Phone{Number: "1"}, "2", false)
	}
	f.srv.replies["POST /v1/auth/logout"] = ""
	f.a.Start()
	login(withPhone("138****5678"))
	masked("log-in", "138****5678")

	// An edit and a refresh answer with the account again.
	f.srv.replies["PATCH /v1/me"] = withPhone("138****5678")
	f.a.SetProfile("小J", "")
	masked("after an edit", "138****5678")

	// Unbound: the reply has neither the method nor the number.
	wechat := strings.Replace(meJSON, `["phone"]`, `["wechat"]`, 1)
	f.srv.replies["DELETE /v1/me/bindings/phone"] = wechat
	f.a.Unbind(protocol.MethodPhone)
	masked("after unbinding", "")
	// Bound again, with a phone of Singapore.
	f.srv.replies["POST /v1/me/bindings/phone"] = strings.Replace(withPhone("+65 ****4567"), `["phone"]`, `["phone","wechat"]`, 1)
	f.a.BindPhone("1", "2")
	masked("after binding", "+65 ****4567")

	// An older server answers without the field: the number of before is not kept.
	f.srv.replies["GET /v1/me"] = meJSON
	f.a.Refresh()
	masked("an answer without it", "")

	// Logged out, then another account without a phone: nothing of the first one.
	login2 := func() {
		f.a.Logout()
		masked("logged out", "")
		login(strings.Replace(strings.Replace(meJSON, "u_1", "u_2", 1), `["phone"]`, `["qq"]`, 1))
	}
	f.srv.replies["GET /v1/me"] = withPhone("138****5678")
	f.a.Refresh()
	masked("refreshed", "138****5678")
	login2()
	masked("another account", "")
	if f.last.Me.ID != "u_2" {
		t.Fatalf("account %s", f.last.Me.ID)
	}

	// The plain storage of the device holds no part of any number.
	f.a.SetLocalProfile("棋友", "m")
	for _, key := range []string{KeyLocal} {
		if data, _ := f.storage.Load(key); strings.Contains(string(data), "****") || strings.Contains(string(data), "5678") {
			t.Errorf("plain storage %s holds the number: %s", key, data)
		}
	}
}

// A session restored shows the number it was saved with until the account is
// read again, and then what that answer says.
func TestMaskedPhoneRestored(t *testing.T) {
	for reply, want := range map[string]string{withPhone("+65 ****4567"): "+65 ****4567", meJSON: ""} {
		secure := mock.NewSecureStorage()
		f := newFixture(secure)
		f.srv.replies["POST /v1/auth/sms/login"] = fmt.Sprintf(`{"token":"tok","expiresAt":1799000000000,"account":%s,"isNew":false}`, withPhone("138****5678"))
		f.a.Start()
		f.a.LoginSms(Phone{Number: "1"}, "2", false)

		g := newFixture(secure)
		var pending func(error)
		var out any
		g.a.cfg.Do = func(_, _ string, _ url.Values, _, o any, done func(error)) { out, pending = o, done }
		g.a.Start()
		if g.last.Me == nil || g.last.Me.MaskedPhone != "138****5678" {
			t.Fatalf("restored: %+v", g.last.Me)
		}
		json.Unmarshal([]byte(reply), out)
		pending(nil)
		if g.last.Me.MaskedPhone != want {
			t.Errorf("after the refresh: %q, want %q", g.last.Me.MaskedPhone, want)
		}
	}
}

// A reply that comes after the log-out does not give the next session the
// number of the last one.
func TestMaskedPhoneLateReply(t *testing.T) {
	f := signedIn(t)
	f.srv.replies["POST /v1/auth/logout"] = ""
	var pending func(error)
	var out any
	f.a.cfg.Do = func(_, _ string, _ url.Values, _, o any, done func(error)) { out, pending = o, done }
	f.a.Refresh()
	f.a.cfg.Do = f.srv.do
	f.a.Logout()
	f.srv.replies["POST /v1/auth/sms/login"] = session("tok2", false) // the same account, from a server without the field
	f.a.LoginSms(Phone{Number: "1"}, "2", false)
	json.Unmarshal([]byte(withPhone("138****5678")), out)
	pending(nil)
	if f.last.Me == nil || f.last.Me.MaskedPhone != "" || f.a.Token() != "tok2" {
		t.Fatalf("late reply applied: %+v", f.last.Me)
	}
	if data, _ := f.secure.Load(KeySession); strings.Contains(string(data), "5678") {
		t.Errorf("stored session holds the late number: %s", data)
	}
}

// A log-out from a device without a nickname of its own keeps the account's to
// offer, also after a restart, until the device has one; a device that has one
// keeps nothing of the account.
func TestLogoutKeepsTheNameToOffer(t *testing.T) {
	f := newFixture(mock.NewSecureStorage())
	f.a.Start()
	f.srv.replies["POST /v1/auth/sms/login"] = session("tok", false)
	f.srv.replies["POST /v1/auth/logout"] = ""
	f.a.LoginSms(Phone{Number: "1"}, "2", false)
	f.a.Logout()
	if l := f.last.Local; l.WasName != "棋友1001" || l.Name != "" {
		t.Fatalf("after the log-out %+v", l)
	}
	g := newFixture(mock.NewSecureStorage())
	g.a.cfg.Storage = f.a.cfg.Storage
	g.a.Start()
	if g.last.Local.WasName != "棋友1001" {
		t.Fatalf("after a restart %+v", g.last.Local)
	}
	g.a.SetLocalProfile("老棋", "k")
	g.srv.replies["POST /v1/auth/sms/login"] = session("tok", false)
	g.srv.replies["POST /v1/auth/logout"] = ""
	g.a.LoginSms(Phone{Number: "1"}, "2", false)
	g.a.Logout()
	if l := g.last.Local; l.WasName != "" || l.WasAvatar != "" || l.Name != "老棋" {
		t.Fatalf("with a nickname of the device's own %+v", l)
	}
}

var testPhone = Phone{"+86", "13800000000"}
