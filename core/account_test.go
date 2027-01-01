package core

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nova-digital-tech/xiaoju-clients/core/account"
	"github.com/nova-digital-tech/xiaoju-clients/core/conn"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/core/record"
	"github.com/nova-digital-tech/xiaoju-clients/platform"
	"github.com/nova-digital-tech/xiaoju-clients/platform/mock"
	"github.com/nova-digital-tech/xiaoju-core/rules"
)

const testToken = "tok-secret-1"

const testMe = `{"id":"u_1","name":"棋友1001","avatar":"m","bindings":["phone"],
	"ratings":{"xiangqi":{"placed":false,"placementGames":0,"placementTotal":5,"score":null,"level":null,"bestLevel":null,"games":0,"wins":0,"draws":0,"losses":0},
	"jieqi":{"placed":false,"placementGames":0,"placementTotal":5,"score":null,"level":null,"bestLevel":null,"games":0,"wins":0,"draws":0,"losses":0}}}`

const testModes = `{"modes":[{"game":"xiangqi","mode":"rated","baseMs":600000,"moveLimitMs":60000,"takeback":false},
	{"game":"xiangqi","mode":"free","baseMs":600000,"moveLimitMs":0,"takeback":true}],
	"friend":{"baseMs":[300000,600000],"moveLimitMs":[0,60000]}}`

func testSession(isNew bool) string {
	return fmt.Sprintf(`{"token":%q,"expiresAt":1799000000000,"account":%s,"isNew":%v}`, testToken, testMe, isNew)
}

// fakeHTTP answers HTTP requests from replies ("METHOD path" to a JSON reply
// or an error) at once, on the queue.
type fakeHTTP struct {
	mu      sync.Mutex
	replies map[string]any
	sent    map[string]any // the body last sent to each route
	// held is the answer to a request whose reply was set as heldReply; a
	// test runs it on the queue to answer.
	held func()
}

// heldReply answers only when the test runs fakeHTTP.held.
type heldReply struct{ reply any }

func (f *fakeHTTP) set(route string, reply any) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.replies[route] = reply
}

func (f *fakeHTTP) last(route string) any {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.sent[route]
}

func (f *fakeHTTP) do(method, path string, _ url.Values, in, out any, done func(error)) {
	f.mu.Lock()
	if f.sent == nil {
		f.sent = map[string]any{}
	}
	f.sent[method+" "+path] = in
	r := f.replies[method+" "+path]
	f.mu.Unlock()
	if h, ok := r.(heldReply); ok {
		f.mu.Lock()
		f.held = func() { f.answer(h.reply, out, done) }
		f.mu.Unlock()
		return
	}
	f.answer(r, out, done)
}

func (f *fakeHTTP) answer(r, out any, done func(error)) {
	switch r := r.(type) {
	case string:
		if out != nil {
			json.Unmarshal([]byte(r), out)
		}
		done(nil)
	case error:
		done(r)
	default:
		done(errors.New("no route"))
	}
}

// savingStorage is plain storage that keeps everything ever saved.
type savingStorage struct {
	*mock.Storage
	mu    sync.Mutex
	saved []string
	err   error // what Save returns without saving, when not nil
}

func (s *savingStorage) Save(key string, data []byte) error {
	s.mu.Lock()
	s.saved = append(s.saved, key+"="+string(data))
	err := s.err
	s.mu.Unlock()
	if err != nil {
		return err
	}
	return s.Storage.Save(key, data)
}

type accountEnv struct {
	secure  *mock.SecureStorage
	storage *savingStorage
	http    *fakeHTTP
	server  *mock.Server
	clock   *mock.Clock
	login   *mock.Login
}

func newAccountEnv() *accountEnv {
	e := &accountEnv{
		secure:  mock.NewSecureStorage(),
		storage: &savingStorage{Storage: mock.NewStorage()},
		http:    &fakeHTTP{replies: map[string]any{"GET /v1/me": testMe, "GET /v1/modes": testModes}},
		server:  mock.NewServer(),
		clock:   mock.NewClock(time.Unix(0, 0)),
		login:   mock.NewLogin(),
	}
	pongs := true
	connScript(e.server, &pongs)
	return e
}

// start builds a core on the environment, as the app does at each start.
func (e *accountEnv) start(t *testing.T) (*Core, *recorder) {
	c := newCore(Platform{
		Storage: e.storage, Secure: e.secure, Clock: e.clock, Socket: e.server,
		Login: e.login, App: mock.App{}, URL: "wss://test/ws",
	}, e.http.do)
	t.Cleanup(c.Close)
	rec := &recorder{}
	c.Subscribe(rec)
	c.Sync()
	return c, rec
}

func accountSnap(c *Core) account.Snapshot {
	var s account.Snapshot
	c.post(func() {
		for _, sn := range c.snaps {
			if v, ok := sn.clone().(account.Snapshot); ok {
				s = v
			}
		}
	})
	c.Sync()
	return s
}

func notes(rec *recorder) (out []string) {
	for _, l := range rec.log {
		if strings.HasPrefix(l, "note ") {
			out = append(out, l)
		}
	}
	return out
}

var (
	toHome    = fmt.Sprintf("note %#v", Navigate{To: PageHome})
	toProfile = fmt.Sprintf("note %#v", Navigate{To: PageProfileSetup})
	toGuide   = fmt.Sprintf("note %#v", Navigate{To: PageGuide})
)

// helloToken is the token the newest connection said hello with.
func helloToken(t *testing.T, s *mock.Server) string {
	t.Helper()
	sc := s.Last()
	if sc == nil || len(sc.Sent()) == 0 {
		t.Fatal("no connection said hello")
	}
	var h protocol.Hello
	json.Unmarshal(sc.Sent()[0], &h)
	return h.Token
}

func TestEveryLoginWithFakes(t *testing.T) {
	for _, tc := range []struct {
		route string
		run   func(*Core)
	}{
		{"POST /v1/auth/sms/login", func(c *Core) { c.LoginSms(testPhone, "123456", false) }},
		{"POST /v1/auth/one-tap", (*Core).LoginOneTap},
		{"POST /v1/auth/wechat", (*Core).LoginWeChat},
		{"POST /v1/auth/qq", (*Core).LoginQQ},
	} {
		for _, isNew := range []bool{false, true} {
			e := newAccountEnv()
			e.http.set(tc.route, testSession(isNew))
			c, rec := e.start(t)
			tc.run(c)
			c.Sync()
			want := toHome
			if isNew {
				want = toProfile
			}
			if got := notes(rec); len(got) != 1 || got[0] != want {
				t.Errorf("%s new=%v: notes %q", tc.route, isNew, got)
			}
			if s := accountSnap(c); s.State != account.SignedIn || s.Me.ID != "u_1" {
				t.Errorf("%s: snapshot %+v", tc.route, s)
			}
			if connState(c) != conn.Ready || helloToken(t, e.server) != testToken {
				t.Errorf("%s: not connected with the session token", tc.route)
			}
		}
	}
}

func TestRebuiltCoreStillLoggedIn(t *testing.T) {
	e := newAccountEnv()
	e.http.set("POST /v1/auth/sms/login", testSession(false))
	c, _ := e.start(t)
	c.LoginSms(testPhone, "123456", false)
	c.Sync()
	c.Close()

	c2, rec := e.start(t)
	if s := accountSnap(c2); s.State != account.SignedIn || s.Me == nil || s.Me.ID != "u_1" {
		t.Fatalf("rebuilt core: %+v", s)
	}
	if len(notes(rec)) != 0 {
		t.Fatalf("rebuilt core navigated: %q", notes(rec))
	}
	if connState(c2) != conn.Ready || helloToken(t, e.server) != testToken {
		t.Fatal("rebuilt core did not connect with the stored token")
	}
}

func signedInCore(t *testing.T) (*Core, *recorder, *accountEnv) {
	e := newAccountEnv()
	e.http.set("POST /v1/auth/sms/login", testSession(false))
	c, rec := e.start(t)
	c.LoginSms(testPhone, "123456", false)
	c.Sync()
	rec.log = nil
	return c, rec, e
}

func checkSignedOut(t *testing.T, c *Core, rec *recorder, e *accountEnv) {
	t.Helper()
	if rec != nil {
		if got := notes(rec); len(got) == 0 || got[0] != toGuide {
			t.Errorf("notes %q, want %s first", got, toGuide)
		}
	}
	if _, err := e.secure.Load(account.KeySession); !errors.Is(err, platform.ErrNotFound) {
		t.Error("token still in secure storage")
	}
	if s := accountSnap(c); s.State != account.SignedOut || s.Me != nil {
		t.Errorf("snapshot %+v", s)
	}
	if !e.server.Last().Closed() {
		t.Error("connection left open")
	}
}

func TestInvalidTokenOverHTTP(t *testing.T) {
	c, rec, e := signedInCore(t)
	e.http.set("GET /v1/me", &protocol.Error{Code: protocol.CodeUnauthorized})
	c.post(c.account.Refresh)
	c.Sync()
	checkSignedOut(t, c, rec, e)
}

func TestInvalidTokenCloseCode(t *testing.T) {
	c, rec, e := signedInCore(t)
	e.server.Last().CloseWith(protocol.CloseUnauthorized)
	c.Sync()
	step(c, e.clock, 2*time.Minute)
	checkSignedOut(t, c, rec, e)
	if len(e.server.Conns()) != 1 {
		t.Error("reconnected after 4003")
	}
}

func TestInvalidTokenAtStart(t *testing.T) {
	_, _, e := signedInCore(t)
	e.http.set("GET /v1/me", &protocol.Error{Code: protocol.CodeUnauthorized})
	// The fake answers before anyone subscribes, so the notification has no
	// listener yet; the UI picks its first page from the account snapshot.
	c, _ := e.start(t)
	checkSignedOut(t, c, nil, e)
}

func TestLogout(t *testing.T) {
	c, rec, e := signedInCore(t)
	e.http.set("POST /v1/auth/logout", "")
	c.Logout()
	c.Sync()
	checkSignedOut(t, c, rec, e)
}

// The token is kept in secure storage only: nothing saved in plain storage,
// published or notified carries it. The core writes no log.
func TestTokenOnlyInSecureStorage(t *testing.T) {
	c, rec, e := signedInCore(t)
	e.http.set("PATCH /v1/me", testMe)
	c.SetProfile("小J", "")
	c.SetSkin("chunxiao")
	c.Sync()
	all := strings.Join(append(e.storage.saved, rec.log...), "\n")
	if strings.Contains(all, testToken) {
		t.Fatalf("token outside secure storage:\n%s", all)
	}
	if len(e.storage.saved) == 0 {
		t.Fatal("nothing saved in plain storage; the check proves nothing")
	}
	if data, _ := e.secure.Load(account.KeySession); !strings.Contains(string(data), testToken) {
		t.Fatal("token not in secure storage")
	}
}

// An unauthorized reply to a request made under an earlier session leaves
// the current session alone.
func TestLateUnauthorizedKeepsNewSession(t *testing.T) {
	c, rec, e := signedInCore(t)
	var late func(error)
	c.post(func() {
		c.httpDo = func(_, _ string, _ url.Values, _, _ any, done func(error)) { late = done }
		c.request("GET", "/v1/me", nil, nil, nil, func(error) {})
		c.httpDo = e.http.do
	})
	c.Sync()
	e.http.set("POST /v1/auth/logout", "")
	e.http.set("POST /v1/auth/sms/login", strings.Replace(testSession(false), testToken, "tok-2", 1))
	c.Logout()
	c.LoginSms(testPhone, "123456", false)
	c.Sync()
	rec.log = nil
	c.post(func() { late(&protocol.Error{Code: protocol.CodeUnauthorized}) })
	c.Sync()
	if s := accountSnap(c); s.State != account.SignedIn || len(notes(rec)) != 0 {
		t.Fatalf("late unauthorized ended the new session: %+v %q", s, notes(rec))
	}
}

// What cannot be kept on this device is said: a setting each time, a finished game once.
func TestStorageFailureShown(t *testing.T) {
	e := newAccountEnv()
	e.http.set("POST /v1/auth/sms/login", testSession(false))
	c, rec := e.start(t)
	c.LoginSms(testPhone, "123456", false)
	c.Sync()
	e.storage.err = errors.New("disk full")
	shown := func() (n int) {
		c.Sync()
		for _, l := range rec.log {
			if l == note(Toast{"storage-failed"}) {
				n++
			}
		}
		rec.log = nil
		return n
	}
	shown()
	c.SetMoveSound(false)
	if n := shown(); n != 1 {
		t.Errorf("a setting: shown %d times", n)
	}
	g := record.Game{Side: "red", GameID: "g_1", RecordInput: protocol.RecordInput{Source: "free", StartFEN: rules.StartFEN}}
	c.post(func() { c.records.Add(g); c.records.Add(g) })
	if n := shown(); n != 1 {
		t.Errorf("a game added twice: shown %d times", n)
	}
	e.storage.err = nil
	c.post(func() { c.records.Add(g) })
	if n := shown(); n != 0 || len(snapOf[record.Snapshot](c).Games) != 1 {
		t.Errorf("once it can be kept: shown %d times, games %+v", n, snapOf[record.Snapshot](c).Games)
	}
}

// Without an account the app goes on: a log-out leads home as the user of this
// device, a refused session says so too, and a new log-in brings the records back.
func TestSignedOutGoesOnLocally(t *testing.T) {
	c, rec, e := signedInCore(t)
	e.http.set("POST /v1/auth/logout", "")
	g := record.Game{Side: "red", GameID: "g_1", RecordInput: protocol.RecordInput{Source: "free", StartFEN: rules.StartFEN}}
	c.post(func() { c.records.Add(g) })
	c.SetLocalProfile("老棋", "k")
	c.Sync()
	rec.log = nil
	c.Logout()
	c.Sync()
	if got := notes(rec); len(got) != 1 || got[0] != toHome {
		t.Fatalf("after a log-out %q", got)
	}
	if s := snapOf[record.Snapshot](c); s.Total != 0 {
		t.Fatal("the account's records show without it")
	}
	c.LoginSms(testPhone, "123456", false)
	c.Sync()
	if s := snapOf[record.Snapshot](c); s.Total != 1 {
		t.Fatal("the account's records are gone")
	}
	rec.log = nil
	e.server.Last().CloseWith(protocol.CloseUnauthorized)
	c.Sync()
	if got := notes(rec); len(got) != 2 || got[0] != toHome || got[1] != note(Toast{protocol.CodeUnauthorized}) {
		t.Fatalf("after a refused session %q", got)
	}
}

var testPhone = account.Phone{Code: "+86", Number: "13800000000"}
