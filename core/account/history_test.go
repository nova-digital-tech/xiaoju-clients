package account

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/platform"
	"github.com/nova-digital-tech/xiaoju-clients/platform/mock"
)

func number(i int) Phone { return Phone{"+86", fmt.Sprintf("1380000%04d", i)} }

// visitAs logs in with p as the account named name, and out again.
func (f *fixture) visitAs(p Phone, name string, remember bool) {
	f.srv.replies["POST /v1/auth/sms/login"] = strings.Replace(session("tok-"+name, false), "棋友1001", name, 1)
	f.a.LoginSms(p, "052381", remember)
	f.a.Logout()
}

func (f *fixture) numbers() string {
	var out []string
	for _, r := range f.last.History {
		out = append(out, r.Number[len(r.Number)-1:]+r.Name)
	}
	return strings.Join(out, " ")
}

func (f *fixture) kept() string {
	fail := f.storage.Fail
	f.storage.Fail = nil
	defer func() { f.storage.Fail = fail }()
	data, _ := f.storage.Load(KeyHistory)
	return string(data)
}

func wantToasts(t *testing.T, f *fixture, want ...string) {
	t.Helper()
	if strings.Join(f.toasts, " ") != strings.Join(want, " ") {
		t.Fatalf("toasts %v, want %v", f.toasts, want)
	}
	f.toasts = nil
}

// The history holds the last five numbers that logged in, the last first, each
// once; only plain storage has it, and it has no code and no token.
func TestHistory(t *testing.T) {
	secure := mock.NewSecureStorage()
	var secrets []string
	secure.Fail = func(op, key string) error { secrets = append(secrets, key); return nil }
	f := newFixture(secure)
	f.a.Start()
	if len(f.last.History) != 0 || f.last.HistoryUnread {
		t.Fatalf("at first %+v", f.last)
	}
	for i, want := range []string{"1a", "2b 1a", "3c 2b 1a", "4d 3c 2b 1a", "5e 4d 3c 2b 1a", "6f 5e 4d 3c 2b"} {
		f.visitAs(number(i+1), string(rune('a'+i)), true)
		if got := f.numbers(); got != want {
			t.Fatalf("after %d log-ins %q, want %q", i+1, got, want)
		}
	}
	f.visitAs(number(4), "D", true) // again: first, once, as the account is now
	if got := f.numbers(); got != "4D 6f 5e 3c 2b" {
		t.Fatal(got)
	}
	if f.outs != 7 || f.last.State != SignedOut {
		t.Fatalf("logged out %d times, state %v", f.outs, f.last.State)
	}
	kept := f.kept()
	if !strings.HasPrefix(kept, `[{"code":"+86","number":"13800000004","name":"D","avatar":"m"},`) {
		t.Fatal(kept)
	}
	for _, secret := range []string{"tok", "052381", "token", "u_1"} {
		if strings.Contains(kept, secret) {
			t.Fatalf("%q in the history: %s", secret, kept)
		}
	}
	for _, key := range secrets {
		if key != KeySession {
			t.Fatalf("secure storage was asked for %q", key)
		}
	}
	if _, err := secure.Load(KeyHistory); !errors.Is(err, platform.ErrNotFound) {
		t.Fatal("the history is in secure storage")
	}

	// The next start of the app has it, and the session is where it was.
	f.srv.replies["POST /v1/auth/sms/login"] = session("tok", false)
	f.a.LoginSms(number(9), "052381", true)
	g := newFixture(secure)
	g.storage = f.storage
	g.a.cfg.Storage = f.storage
	g.srv.replies["GET /v1/me"] = meJSON
	g.a.Start()
	if g.last.State != SignedIn || g.storedToken(t) != "tok" || len(g.last.History) != HistoryMax || g.last.History[0].Phone != number(9) {
		t.Fatalf("after a restart %+v", g.last)
	}
	if strings.Contains(g.kept(), "tok") {
		t.Fatal("the token is in plain storage")
	}
}

// Nothing but a log-in that succeeded changes the history; one that is not
// to be remembered takes its number out.
func TestHistoryOnlyAfterLogin(t *testing.T) {
	f := newFixture(mock.NewSecureStorage())
	f.a.Start()
	f.visitAs(number(1), "a", true)
	f.visitAs(number(2), "b", true)
	f.srv.replies["POST /v1/auth/sms/send"] = `{"retryAfterMs":60000}`
	f.a.SendSmsCode(number(3).Full(), protocol.PurposeLogin)
	f.srv.replies["POST /v1/auth/sms/login"] = &protocol.Error{Code: protocol.CodeInvalidCode}
	f.a.LoginSms(number(3), "000000", true)
	f.srv.replies["POST /v1/auth/sms/login"] = errors.New("no answer")
	f.a.LoginSms(number(3), "052381", true)
	if got := f.numbers(); got != "2b 1a" {
		t.Fatal(got)
	}
	f.visitAs(number(3), "c", false) // never remembered: nothing to take out
	f.visitAs(number(1), "a", false)
	if got := f.numbers(); got != "2b" {
		t.Fatal(got)
	}
	f.visitAs(number(2), "b", false)
	if f.numbers() != "" || f.kept() != "" {
		t.Fatalf("history %q, kept %q", f.numbers(), f.kept())
	}
}

// A new account's number takes the nickname and the avatar of its first
// profile; a session found at start changes no number's.
func TestHistoryFollowsProfile(t *testing.T) {
	f := newFixture(mock.NewSecureStorage())
	f.a.Start()
	f.visitAs(number(1), "a", true)
	f.srv.replies["POST /v1/auth/sms/login"] = session("tok", true)
	f.a.LoginSms(number(2), "052381", true)
	f.srv.replies["PATCH /v1/me"] = strings.Replace(strings.Replace(meJSON, "棋友1001", "小J", 1), `"avatar":"m"`, `"avatar":"f"`, 1)
	f.a.SetProfile("小J", "f")
	if r := f.last.History[0]; r.Name != "小J" || r.Avatar != "f" || f.numbers() != "2小J 1a" {
		t.Fatalf("%+v", f.last.History)
	}
	if !strings.Contains(f.kept(), "小J") {
		t.Fatal(f.kept())
	}
	// Removed while logged in: a later change of the profile does not put it back.
	f.a.ForgetPhone(number(2))
	f.srv.replies["PATCH /v1/me"] = strings.Replace(meJSON, "棋友1001", "又改", 1)
	f.a.SetProfile("又改", "")
	if got := f.numbers(); got != "1a" {
		t.Fatal(got)
	}

	g := newFixture(f.secure)
	g.a.cfg.Storage = f.storage
	g.srv.replies["GET /v1/me"] = strings.Replace(meJSON, "棋友1001", "别人", 1)
	g.a.Start()
	if got := g.numbers(); got != "1a" {
		t.Fatal(got)
	}
}

// Removing numbers touches nothing else: the session, what the device keeps
// of its user, and the other numbers.
func TestHistoryForget(t *testing.T) {
	f := newFixture(mock.NewSecureStorage())
	f.a.Start()
	f.a.SetLocalProfile("本机", "k")
	for i := 1; i <= 3; i++ {
		f.visitAs(number(i), string(rune('a'+i-1)), true)
	}
	local, _ := f.storage.Load(KeyLocal)
	f.a.ForgetPhone(number(2))
	if got := f.numbers(); got != "3c 1a" {
		t.Fatal(got)
	}
	f.a.ForgetPhone(number(2)) // twice
	f.a.ForgetPhone(number(3))
	if got := f.numbers(); got != "1a" {
		t.Fatal(got)
	}
	f.a.ForgetPhone(number(1))
	if f.numbers() != "" || f.kept() != "" {
		t.Fatalf("history %q, kept %q", f.numbers(), f.kept())
	}
	f.visitAs(number(1), "a", true)
	f.visitAs(number(2), "b", true)
	f.srv.replies["POST /v1/auth/sms/login"] = session("tok", false)
	f.a.LoginSms(number(3), "052381", true)
	f.a.ForgetPhones()
	if f.numbers() != "" || f.kept() != "" {
		t.Fatalf("history %q, kept %q", f.numbers(), f.kept())
	}
	if now, _ := f.storage.Load(KeyLocal); string(now) != string(local) || f.last.State != SignedIn || f.storedToken(t) != "tok" || f.last.Local.Name != "本机" {
		t.Fatalf("local %s, was %s; state %v", now, local, f.last.State)
	}
	wantToasts(t, f)
}

// A reply that comes after its number was removed does not put it back.
func TestHistoryLateReply(t *testing.T) {
	f := newFixture(mock.NewSecureStorage())
	f.a.Start()
	f.visitAs(number(1), "a", true)
	f.visitAs(number(2), "b", true)
	f.srv.replies["POST /v1/auth/sms/login"] = session("tok", false)
	f.srv.hold = true
	f.a.LoginSms(number(1), "052381", true)
	f.a.LoginSms(number(2), "052381", true) // one at a time: not sent
	f.a.ForgetPhone(number(1))
	if len(f.srv.held) != 1 {
		t.Fatalf("%d requests", len(f.srv.held))
	}
	f.srv.held[0]()
	if f.last.State != SignedIn || f.numbers() != "2b" {
		t.Fatalf("state %v, history %q", f.last.State, f.numbers())
	}
	f.a.Logout()

	f.srv.held = nil
	f.a.LoginSms(number(3), "052381", true)
	f.a.ForgetPhones()
	f.srv.held[0]()
	if f.last.State != SignedIn || f.numbers() != "" {
		t.Fatalf("state %v, history %q", f.last.State, f.numbers())
	}
	f.a.Logout()

	// Removing another number changes nothing for the one logging in.
	f.srv.held = nil
	f.a.LoginSms(number(4), "052381", true)
	f.a.ForgetPhone(number(9))
	f.srv.held[0]()
	if f.numbers() != "4棋友1001" {
		t.Fatal(f.numbers())
	}
}

// Storage that fails never stops a log-in, and never costs the numbers kept.
func TestHistoryStorageFails(t *testing.T) {
	broken := errors.New("disk")
	f := newFixture(mock.NewSecureStorage())
	f.a.Start()
	f.visitAs(number(1), "a", true)
	f.visitAs(number(2), "b", true)
	was := f.kept()

	// It cannot be read: empty, and a log-in neither fails nor writes over it.
	f.storage.Fail = func(op, key string) error {
		if op == "load" && key == KeyHistory {
			return broken
		}
		return nil
	}
	g := newFixture(mock.NewSecureStorage())
	g.storage, g.a.cfg.Storage = f.storage, f.storage
	g.a.Start()
	if len(g.last.History) != 0 || !g.last.HistoryUnread {
		t.Fatalf("%+v", g.last)
	}
	g.visitAs(number(3), "c", true)
	if g.outs != 1 || g.kept() != was {
		t.Fatalf("logged out %d times; kept %s", g.outs, g.kept())
	}
	wantToasts(t, g, protocol.CodeHistoryUnsaved)
	g.visitAs(number(1), "a", false) // cannot be taken out either, and says so
	wantToasts(t, g, protocol.CodeHistoryKept)
	f.storage.Fail = nil
	g.a.ReadHistory()
	if g.numbers() != "2b 1a" || g.last.HistoryUnread {
		t.Fatalf("read again: %q", g.numbers())
	}
	g.visitAs(number(3), "c", true) // read again by itself before a save
	if g.numbers() != "3c 2b 1a" {
		t.Fatal(g.numbers())
	}

	// It cannot be saved: the log-in stands, the history stays.
	f.storage.Fail = func(op, key string) error {
		if op != "load" && key == KeyHistory {
			return broken
		}
		return nil
	}
	g.visitAs(number(4), "d", true)
	if g.outs != 4 || g.numbers() != "3c 2b 1a" {
		t.Fatalf("logged out %d times, history %q", g.outs, g.numbers())
	}
	wantToasts(t, g, protocol.CodeHistoryUnsaved)
	g.a.ForgetPhone(number(2))
	wantToasts(t, g, protocol.CodeHistoryKept)
	g.a.ForgetPhones()
	wantToasts(t, g, protocol.CodeHistoryUncleared)
	if g.numbers() != "3c 2b 1a" {
		t.Fatal(g.numbers())
	}
	f.storage.Fail = nil
	g.a.ForgetPhone(number(2)) // again
	g.a.ForgetPhones()
	if g.numbers() != "" || g.kept() != "" {
		t.Fatalf("history %q, kept %q", g.numbers(), g.kept())
	}
	wantToasts(t, g)

	// It makes no sense: empty, and the next log-in replaces it.
	for _, bad := range []string{"{", `"x"`, `[{"code":"","number":"1"},{"code":"+86","number":"13800000005","name":"e"},{"code":"+86","number":"13800000005"}]`} {
		_ = f.storage.Save(KeyHistory, []byte(bad))
		h := newFixture(mock.NewSecureStorage())
		h.storage, h.a.cfg.Storage = f.storage, f.storage
		h.a.Start()
		if strings.HasPrefix(bad, "[") {
			if h.numbers() != "5e" || h.last.HistoryUnread {
				t.Fatalf("%s: %q", bad, h.numbers())
			}
			continue
		}
		if h.numbers() != "" || !h.last.HistoryUnread {
			t.Fatalf("%s: %+v", bad, h.last)
		}
		h.visitAs(number(6), "f", true)
		if h.numbers() != "6f" || h.last.HistoryUnread || !strings.HasPrefix(h.kept(), "[{") {
			t.Fatalf("%s: history %q, kept %s", bad, h.numbers(), h.kept())
		}
		wantToasts(t, h)
	}
}

// Without secure storage (Linux without a Secret Service, before the
// fallback of platform/native) the history works as ever.
func TestHistoryWithoutSecureStorage(t *testing.T) {
	secure := mock.NewSecureStorage()
	secure.Fail = func(string, string) error { return errors.ErrUnsupported }
	f := newFixture(secure)
	f.a.Start()
	f.visitAs(number(1), "a", true)
	f.visitAs(number(2), "b", true)
	if f.numbers() != "2b 1a" || f.outs != 2 {
		t.Fatalf("history %q, logged out %d times", f.numbers(), f.outs)
	}
	for _, code := range f.toasts {
		if code != protocol.CodeStorageFailed { // the session, as before
			t.Fatalf("toasts %v", f.toasts)
		}
	}
	f.a.ForgetPhone(number(1))
	f.a.ForgetPhones()
	if f.numbers() != "" || f.kept() != "" {
		t.Fatal(f.numbers())
	}
}
