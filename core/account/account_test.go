package account

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/platform"
	"github.com/nova-digital-tech/xiaoju-clients/platform/mock"
)

const meJSON = `{"id":"u_1","name":"棋友1001","avatar":"m","guest":false,"bindings":["phone"],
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
}

func (s *server) do(method, path string, _ url.Values, in, out any, done func(error)) {
	body := ""
	if in != nil {
		b, _ := json.Marshal(in)
		body = string(b)
	}
	s.calls = append(s.calls, strings.TrimSpace(method+" "+path+" "+body))
	switch r := s.replies[method+" "+path].(type) {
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
	login   *mock.Login
	clock   *mock.Clock
	last    Snapshot
	toasts  []string
	signins []string
	outs    int
}

func newFixture(secure *mock.SecureStorage) *fixture {
	f := &fixture{srv: &server{replies: map[string]any{}}, secure: secure, login: mock.NewLogin(), clock: mock.NewClock(time.Unix(1000, 0))}
	f.a = New(Config{
		Secure: secure, Login: f.login, Clock: f.clock, Do: f.srv.do,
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
		{"guest", "POST /v1/auth/guest", `{"guestId":`, (*Account).LoginGuest},
		{"sms", "POST /v1/auth/sms/login", `{"phone":"13800000000","code":"123456"}`, func(a *Account) { a.LoginSms("13800000000", "123456") }},
		{"one-tap", "POST /v1/auth/one-tap", `{"credential":"mock-credential"}`, (*Account).LoginOneTap},
		{"wechat", "POST /v1/auth/wechat", `{"code":"mock-credential"}`, (*Account).LoginWeChat},
		{"qq", "POST /v1/auth/qq", `{"credential":"mock-credential"}`, (*Account).LoginQQ},
	} {
		f := newFixture(mock.NewSecureStorage())
		f.a.Start()
		if f.last.State != SignedOut {
			t.Fatalf("%s: state at start %v", tc.name, f.last.State)
		}
		f.srv.replies[tc.route] = session("tok-"+tc.name, tc.name != "guest")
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
		if want := fmt.Sprintf("u_1 %v false", tc.name != "guest"); len(f.signins) != 1 || f.signins[0] != want {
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
	f.a.LoginSms("13800000000", "000000")
	f.a.LoginQQ() // no route: the request never got an answer
	if want := "[login-failed invalid-code unavailable]"; fmt.Sprint(f.toasts) != want {
		t.Fatalf("toasts %v, want %s", f.toasts, want)
	}
	if f.last.State != SignedOut || f.last.Busy || f.storedToken(t) != "" || len(f.signins) != 0 {
		t.Fatalf("after failures: %+v", f.last)
	}
}

func TestGuestIdentityKept(t *testing.T) {
	secure := mock.NewSecureStorage()
	f := newFixture(secure)
	f.srv.replies["POST /v1/auth/guest"] = session("tok", false)
	f.a.Start()
	f.a.LoginGuest()
	f.a.Logout()
	f.a.LoginGuest()
	if f.srv.calls[0] != f.srv.calls[2] {
		t.Fatalf("guest identity changed: %q", f.srv.calls)
	}
	if _, err := secure.Load(KeyGuest); err != nil {
		t.Fatal("guest identity not in secure storage")
	}
}

func TestStart(t *testing.T) {
	t.Run("session", func(t *testing.T) {
		secure := mock.NewSecureStorage()
		f := newFixture(secure)
		f.srv.replies["POST /v1/auth/sms/login"] = session("tok", false)
		f.a.Start()
		f.a.LoginSms("1", "2")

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
	t.Run("guest identity", func(t *testing.T) {
		secure := mock.NewSecureStorage()
		secure.Save(KeyGuest, []byte("g-1"))
		f := newFixture(secure)
		f.srv.replies["POST /v1/auth/guest"] = session("tok", false)
		var states []State
		f.a.cfg.Publish = func(s Snapshot) { states = append(states, s.State); f.last = s }
		f.a.Start()
		if fmt.Sprint(f.srv.calls) != `[POST /v1/auth/guest {"guestId":"g-1"}]` || f.last.State != SignedIn {
			t.Fatalf("calls %q snapshot %+v", f.srv.calls, f.last)
		}
		if states[0] != Starting {
			t.Fatalf("states %v: the log-in page shown before the guest log-in", states)
		}
	})
	t.Run("guest identity refused", func(t *testing.T) {
		secure := mock.NewSecureStorage()
		secure.Save(KeyGuest, []byte("g-1"))
		f := newFixture(secure)
		f.srv.replies["POST /v1/auth/guest"] = &protocol.Error{Code: "unavailable"}
		f.a.Start()
		if f.last.State != SignedOut || fmt.Sprint(f.toasts) != "[unavailable]" {
			t.Fatalf("snapshot %+v toasts %v", f.last, f.toasts)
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
	f.a.LoginSms("1", "2")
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

	f.a.SetName("小J")
	f.a.SetAvatar("f")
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
		`PATCH /v1/me {"name":"小J"}`,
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
	f.a.SendSmsCode("13800000000", protocol.PurposeLogin)
	if f.last.SmsResendAt.IsZero() {
		t.Fatal("no wait after a code was sent")
	}
	f.a.LoginSms("13800000000", "123456")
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

// A guest logs in to a formal account without logging out (API doc §3.2);
// a failed log-in leaves the guest session as it was.
func TestGuestLogsInToFormalAccount(t *testing.T) {
	for _, tc := range []struct {
		route string
		run   func(*Account)
	}{
		{"POST /v1/auth/sms/login", func(a *Account) { a.LoginSms("13800000000", "123456") }},
		{"POST /v1/auth/one-tap", (*Account).LoginOneTap},
		{"POST /v1/auth/wechat", (*Account).LoginWeChat},
		{"POST /v1/auth/qq", (*Account).LoginQQ},
	} {
		f := newFixture(mock.NewSecureStorage())
		f.srv.replies["POST /v1/auth/guest"] = strings.NewReplacer(`"id":"u_1"`, `"id":"g_1"`, `"guest":false`, `"guest":true`).Replace(session("tok-guest", false))
		f.a.Start()
		f.a.LoginGuest()

		f.srv.replies[tc.route] = &protocol.Error{Code: "login-failed"}
		tc.run(f.a)
		if f.a.Token() != "tok-guest" || f.storedToken(t) != "tok-guest" || f.last.Me.ID != "g_1" || f.last.State != SignedIn {
			t.Errorf("%s failed: guest session changed: %+v", tc.route, f.last)
		}

		f.srv.replies[tc.route] = session("tok-formal", false)
		tc.run(f.a)
		if f.a.Token() != "tok-formal" || f.storedToken(t) != "tok-formal" || f.last.Me.ID != "u_1" {
			t.Errorf("%s: token %q snapshot %+v", tc.route, f.a.Token(), f.last)
		}
		if want := "[g_1 false false u_1 false false]"; fmt.Sprint(f.signins) != want {
			t.Errorf("%s: signed in %v, want %s", tc.route, f.signins, want)
		}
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

// failingSecure fails Load while fail is set, as a keychain that cannot be read.
type failingSecure struct {
	platform.SecureStorage
	fail bool
}

func (s *failingSecure) Load(key string) ([]byte, error) {
	if s.fail {
		return nil, errors.New("keychain locked")
	}
	return s.SecureStorage.Load(key)
}

// A guest identity that cannot be read for a moment is not replaced: the next
// guest log-in uses the same one.
func TestGuestIdentityReadFails(t *testing.T) {
	secure := mock.NewSecureStorage()
	f := newFixture(secure)
	f.srv.replies["POST /v1/auth/guest"] = session("tok", false)
	f.a.Start()
	f.a.LoginGuest()
	f.a.Logout()
	before, _ := secure.Load(KeyGuest)
	flaky := &failingSecure{SecureStorage: secure, fail: true}
	f.a.cfg.Secure = flaky
	f.a.LoginGuest()
	if after, _ := secure.Load(KeyGuest); string(after) != string(before) || len(f.srv.calls) != 2 { // the log-in and the log-out
		t.Fatalf("identity %q, was %q; calls %q", after, before, f.srv.calls)
	}
	flaky.fail = false
	f.a.LoginGuest()
	if len(f.srv.calls) != 3 || f.srv.calls[0] != f.srv.calls[2] {
		t.Fatalf("guest identity changed: %q", f.srv.calls)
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

// A session that could not be read once is not replaced by the guest's, and one that could
// not be deleted at log-out does not sign in again.
func TestSecureStorageFailures(t *testing.T) {
	secure := mock.NewSecureStorage()
	kept, _ := json.Marshal(map[string]any{"token": "tok", "me": json.RawMessage(meJSON)})
	_ = secure.Save(KeySession, kept)
	_ = secure.Save(KeyGuest, []byte("0123"))
	f := broken(secure, true, false)
	f.srv.replies["POST /v1/auth/guest"] = session("guest-tok", false)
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
	_ = secure.Storage.Delete(KeyGuest)
	f = newFixture(secure)
	f.a.Start()
	if f.last.State != SignedOut {
		t.Fatalf("signed in again after log-out: %+v", f.last)
	}
}
