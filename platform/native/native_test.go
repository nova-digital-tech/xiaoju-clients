package native

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"runtime/debug"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/apptest"

	"github.com/nova-digital-tech/xiaoju-clients/platform"
)

// TestMain runs the tests on MyGo's fake system, so none touches the real keychain.
func TestMain(m *testing.M) { os.Exit(apptest.Run(m)) }

func TestStorage(t *testing.T) {
	dir := t.TempDir()
	mygo.App.SetPath(mygo.PathUserData, dir)
	defer mygo.App.SetPath(mygo.PathUserData, "")
	files, err := NewStorage()
	if err != nil {
		t.Fatal(err)
	}
	// In this order: "secure" checks that no secrets directory exists, which
	// "secure-nostore" makes.
	stores := []struct {
		name string
		st   platform.Storage
	}{
		{"files", files},
		{"secure", NewSecureStorage()},
		{"secure-nostore", newSecureStorage(noStore{})},
	}
	for _, s := range stores {
		name, st := s.name, s.st
		t.Run(name, func(t *testing.T) {
			keys := []string{"settings/", "settings/a_1", "../../out", "records-guest"}
			for _, k := range keys {
				if _, err := st.Load(k); !errors.Is(err, platform.ErrNotFound) {
					t.Fatalf("load missing %q: %v", k, err)
				}
				if err := st.Delete(k); err != nil {
					t.Fatalf("delete missing %q: %v", k, err)
				}
				for _, v := range []string{"old " + k, k} { // the second save replaces the first
					if err := st.Save(k, []byte(v)); err != nil {
						t.Fatal(err)
					}
				}
			}
			for _, k := range keys {
				if got, err := st.Load(k); err != nil || string(got) != k {
					t.Fatalf("load %q: %q, %v", k, got, err)
				}
			}
			// Every file is in its directory, and no temporary one is left.
			sub := map[string]string{"files": "storage", "secure-nostore": "secrets"}[name]
			in, _ := filepath.Glob(filepath.Join(dir, sub, "*.dat"))
			all, _ := os.ReadDir(filepath.Join(dir, sub))
			switch {
			case sub == "":
				// The credential store keeps the secrets: no directory is made.
				if _, err := os.Stat(filepath.Join(dir, "secrets")); !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("secrets directory made: %v", err)
				}
			case len(in) != len(keys) || len(all) != len(keys):
				t.Fatalf("files: %v", all)
			case sub == "secrets":
				for _, f := range in {
					if fi, err := os.Stat(f); err != nil || fi.Mode().Perm() != 0o600 {
						t.Fatalf("%s: %v, %v", f, fi.Mode(), err)
					}
				}
				if fi, err := os.Stat(filepath.Join(dir, sub)); err != nil || fi.Mode().Perm() != 0o700 {
					t.Fatalf("secrets directory: %v, %v", fi.Mode(), err)
				}
			}
			for _, k := range keys {
				if err := st.Delete(k); err != nil {
					t.Fatal(err)
				}
				if _, err := st.Load(k); !errors.Is(err, platform.ErrNotFound) {
					t.Fatalf("%q not deleted: %v", k, err)
				}
			}
		})
	}
}

// noStore is mygo.Secrets where the system has no credential store.
type noStore struct{}

var errNoStore = fmt.Errorf("mygo: secrets: no Secret Service: %w", errors.ErrUnsupported)

func (noStore) Get(string) ([]byte, error)                      { return nil, errNoStore }
func (noStore) Set(string, []byte, ...mygo.SecretOptions) error { return errNoStore }
func (noStore) Delete(string) error                             { return errNoStore }

// serve starts a WebSocket server that runs h on each connection.
func serve(t *testing.T, h func(ctx context.Context, ws *websocket.Conn)) string {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer ws.CloseNow()
		h(r.Context(), ws)
	}))
	t.Cleanup(srv.Close)
	return "ws" + strings.TrimPrefix(srv.URL, "http")
}

type events struct {
	opened chan struct{}
	msgs   chan string
	closed chan int
}

func open(url string) (platform.Conn, events) {
	e := events{make(chan struct{}, 9), make(chan string, 9), make(chan int, 9)}
	return Socket{}.Open(url, platform.SocketEvents{
		Opened:  func() { e.opened <- struct{}{} },
		Message: func(d []byte) { e.msgs <- string(d) },
		Closed:  func(code int) { e.closed <- code },
	}), e
}

func next[T any](t *testing.T, what string, ch chan T) (v T) {
	t.Helper()
	select {
	case v = <-ch:
	case <-time.After(5 * time.Second):
		t.Fatalf("no %s", what)
	}
	return v
}

func TestSocket(t *testing.T) {
	big := strings.Repeat("x", 200<<10) // over the library's default limit
	url := serve(t, func(ctx context.Context, ws *websocket.Conn) {
		typ, d, err := ws.Read(ctx)
		if err != nil || typ != websocket.MessageText {
			return
		}
		_ = ws.Write(ctx, typ, append([]byte("re "), d...))
		_ = ws.Write(ctx, typ, []byte(big))
		_ = ws.Close(4002, "replaced")
	})
	c, e := open(url)
	next(t, "opened", e.opened)
	buf := []byte("ping")
	if err := c.Send(buf); err != nil {
		t.Fatal(err)
	}
	copy(buf, "xxxx") // the caller's buffer is its own again
	if got := next(t, "reply", e.msgs); got != "re ping" {
		t.Fatalf("got %q", got)
	}
	if got := next(t, "big message", e.msgs); got != big {
		t.Fatalf("big message: %d bytes", len(got))
	}
	if code := next(t, "closed", e.closed); code != 4002 {
		t.Fatalf("close code %d", code)
	}
	<-c.(*conn).ctx.Done()
	if err := c.Send([]byte("late")); err == nil {
		t.Fatal("send after close succeeded")
	}
	c.Close()
	time.Sleep(50 * time.Millisecond)
	if len(e.closed)+len(e.opened) != 0 {
		t.Fatal("opened or closed reported twice")
	}
}

// TestSocketClose: closing sends what is queued, then reports code 0.
func TestSocketClose(t *testing.T) {
	got, code := make(chan string, 99), make(chan websocket.StatusCode, 1)
	url := serve(t, func(ctx context.Context, ws *websocket.Conn) {
		for {
			_, d, err := ws.Read(ctx)
			if err != nil {
				code <- websocket.CloseStatus(err)
				return
			}
			got <- string(d)
		}
	})
	c, e := open(url)
	next(t, "opened", e.opened)
	for range 20 {
		if err := c.Send([]byte("m")); err != nil {
			t.Fatal(err)
		}
	}
	c.Close()
	if n := next(t, "closed", e.closed); n != 0 {
		t.Fatalf("close code %d", n)
	}
	if s := next(t, "server's close", code); s != websocket.StatusNormalClosure || len(got) != 20 {
		t.Fatalf("server saw code %d after %d messages", s, len(got))
	}
}

func TestSocketWithoutCode(t *testing.T) {
	drop := serve(t, func(_ context.Context, ws *websocket.Conn) { _ = ws.CloseNow() })
	noCode := serve(t, func(_ context.Context, ws *websocket.Conn) { _ = ws.Close(websocket.StatusNoStatusRcvd, "") })
	for _, url := range []string{drop, noCode} {
		_, e := open(url)
		next(t, "opened", e.opened)
		if code := next(t, "closed", e.closed); code != 0 {
			t.Fatalf("close code %d", code)
		}
	}

	refused := httptest.NewServer(http.NotFoundHandler())
	defer refused.Close()
	_, e := open("ws" + strings.TrimPrefix(refused.URL, "http"))
	if code := next(t, "closed", e.closed); code != 0 || len(e.opened) != 0 {
		t.Fatalf("failed open: code %d, opened %d", code, len(e.opened))
	}

	// Close while still connecting: the server never answers.
	release := make(chan struct{})
	slow := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-release }))
	defer slow.Close()
	defer close(release)
	c, e := open("ws" + strings.TrimPrefix(slow.URL, "http"))
	c.Close()
	if code := next(t, "closed", e.closed); code != 0 || len(e.opened) != 0 {
		t.Fatalf("closed while opening: code %d, opened %d", code, len(e.opened))
	}
}

func TestDevice(t *testing.T) {
	fired := make(chan struct{})
	Clock{}.AfterFunc(time.Millisecond, func() { close(fired) })
	next(t, "timer", fired)
	if !(Clock{}).AfterFunc(time.Hour, func() {}).Stop() {
		t.Fatal("pending timer not stopped")
	}

	for _, m := range []platform.LoginMethod{platform.LoginOneTap, platform.LoginWeChat, platform.LoginQQ} {
		calls := 0
		Login{}.Authorize(m, func(cred string, err error) {
			calls++
			if cred != "" || !errors.Is(err, ErrLoginUnavailable) {
				t.Errorf("authorize %d: %q, %v", m, cred, err)
			}
		})
		if calls != 1 || (Login{}).Installed(m) {
			t.Errorf("method %d: done called %d times, installed %v", m, calls, Login{}.Installed(m))
		}
	}

	info := &debug.BuildInfo{Deps: []*debug.Module{{Path: "x", Version: "v9"}, {Path: "github.com/nova-digital-tech/xiaoju-core", Version: "v0.1.0"}}}
	if a, b := rulesVersion(info), rulesVersion(nil); a != "v0.1.0" || b != "unknown" {
		t.Errorf("rules version %q, %q", a, b)
	}
	for goos, want := range map[string]string{"darwin": "macos", "linux": "linux", "windows": "windows", "android": "android", "ios": "ios"} {
		if got := platformName(goos); got != want {
			t.Errorf("platform of %s: %q, want %q", goos, got, want)
		}
		if api, _ := os.ReadFile("../../spec/ws.md"); !bytes.Contains(api, []byte("`"+want+"`")) {
			t.Errorf("platform %q is not one of the protocol's", want)
		}
	}
	api, err := os.ReadFile("../../spec/ws.md")
	if err != nil || !bytes.Contains(api, []byte("`"+App{}.Platform()+"`")) {
		t.Errorf("platform %q is not one of the protocol's (%v)", App{}.Platform(), err)
	}
}

// switchStore is a credential store that can disappear and come back, as a
// Secret Service that is stopped and started.
type switchStore struct {
	off  bool
	data map[string][]byte
}

func (s *switchStore) Get(key string) ([]byte, error) {
	if s.off {
		return nil, errNoStore
	}
	if v, ok := s.data[key]; ok {
		return v, nil
	}
	return nil, mygo.ErrSecretNotFound
}

func (s *switchStore) Set(key string, value []byte, _ ...mygo.SecretOptions) error {
	if s.off {
		return errNoStore
	}
	s.data[key] = value
	return nil
}

func (s *switchStore) Delete(key string) error {
	if s.off {
		return errNoStore
	}
	delete(s.data, key)
	return nil
}

func TestSecureStorageStoreComesAndGoes(t *testing.T) {
	dir := t.TempDir()
	mygo.App.SetPath(mygo.PathUserData, dir)
	defer mygo.App.SetPath(mygo.PathUserData, "")
	store := &switchStore{data: map[string][]byte{}}
	const k = "session"
	// Each step opens the storage again, as after a restart.
	open := func(off bool) platform.SecureStorage {
		store.off = off
		return newSecureStorage(store)
	}
	load := func(off bool, want string) {
		t.Helper()
		got, err := open(off).Load(k)
		if want == "" {
			if !errors.Is(err, platform.ErrNotFound) {
				t.Fatalf("store off=%v: %q, %v; want none", off, got, err)
			}
			return
		}
		if err != nil || string(got) != want {
			t.Fatalf("store off=%v: %q, %v; want %q", off, got, err, want)
		}
	}
	save := func(off bool, v string) {
		t.Helper()
		if err := open(off).Save(k, []byte(v)); err != nil {
			t.Fatal(err)
		}
	}
	file := filepath.Join(dir, "secrets", k+".dat")
	exists := func() bool { _, err := os.Stat(file); return err == nil }

	save(true, "a") // signed in without a store
	load(true, "a")
	load(false, "a") // the store comes back: the session moves into it
	if exists() || string(store.data[k]) != "a" {
		t.Fatalf("not moved: file %v, store %q", exists(), store.data[k])
	}
	load(true, "") // and is not read from a file again

	save(true, "b") // replaced while the store is away: newer than the store's
	load(false, "b")
	if exists() || string(store.data[k]) != "b" {
		t.Fatalf("not replaced: file %v, store %q", exists(), store.data[k])
	}

	save(true, "c")
	save(false, "d") // a save to the store leaves no older file behind
	if exists() {
		t.Fatal("file left after a save to the store")
	}
	load(true, "")
	load(false, "d")

	save(true, "e")
	if err := open(false).Delete(k); err != nil { // log-out with the store back
		t.Fatal(err)
	}
	load(true, "")
	load(false, "")
	if err := open(true).Delete(k); err != nil { // log-out without a store
		t.Fatal(err)
	}

	save(false, "f")                             // signed in with the store, which then goes away
	if err := open(true).Delete(k); err != nil { // log-out without it
		t.Fatal(err)
	}
	load(true, "")
	load(false, "") // the store's old session does not come back
	if _, ok := store.data[k]; ok {
		t.Fatal("old session left in the store")
	}
	load(false, "")

	save(false, "g")
	if err := open(true).Delete(k); err != nil {
		t.Fatal(err)
	}
	save(true, "h") // signed in again without the store: the new session counts
	load(false, "h")
	save(false, "i")
	if err := open(true).Delete(k); err != nil {
		t.Fatal(err)
	}
	save(false, "j") // or with it
	load(false, "j")
	load(true, "")
}

// TestSecureStorageNoFiles checks that a working credential store needs no
// files: "secrets" here is a file, so no directory can be made there.
func TestSecureStorageNoFiles(t *testing.T) {
	dir := t.TempDir()
	mygo.App.SetPath(mygo.PathUserData, dir)
	defer mygo.App.SetPath(mygo.PathUserData, "")
	if err := os.WriteFile(filepath.Join(dir, "secrets"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	s := newSecureStorage(&switchStore{data: map[string][]byte{}})
	if err := s.Save("session", []byte("a")); err != nil {
		t.Fatal(err)
	}
	if got, err := s.Load("session"); err != nil || string(got) != "a" {
		t.Fatalf("load: %q, %v", got, err)
	}
	if err := s.Delete("session"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Load("session"); !errors.Is(err, platform.ErrNotFound) {
		t.Fatalf("not deleted: %v", err)
	}
}

// TestSecureStorageFailedSaveKeepsDeletion checks that a log-out the store
// missed holds until a new session is written: a save that fails without the
// store leaves the deletion, across a restart; one that succeeds counts.
func TestSecureStorageFailedSaveKeepsDeletion(t *testing.T) {
	dir := t.TempDir()
	mygo.App.SetPath(mygo.PathUserData, dir)
	defer mygo.App.SetPath(mygo.PathUserData, "")
	store := &switchStore{data: map[string][]byte{}}
	const k = "session"

	store.off = false
	if err := newSecureStorage(store).Save(k, []byte("old")); err != nil {
		t.Fatal(err)
	}
	store.off = true
	if err := newSecureStorage(store).Delete(k); err != nil { // log-out without the store
		t.Fatal(err)
	}
	rename = func(string, string) error { return errors.New("disk full") } // the save fails as it commits
	err := newSecureStorage(store).Save(k, []byte("new"))
	rename = os.Rename
	if err == nil {
		t.Fatal("save succeeded with a failing rename")
	}
	for _, off := range []bool{true, false} { // restart, without and with the store
		store.off = off
		if got, err := newSecureStorage(store).Load(k); !errors.Is(err, platform.ErrNotFound) {
			t.Fatalf("store off=%v after the failed save: %q, %v; want none", off, got, err)
		}
	}
	if _, ok := store.data[k]; ok {
		t.Fatal("logged-out session left in the store")
	}

	store.off = true
	if err := newSecureStorage(store).Save(k, []byte("new")); err != nil {
		t.Fatal(err)
	}
	for _, off := range []bool{true, false, true} {
		store.off = off
		if got, err := newSecureStorage(store).Load(k); err != nil || string(got) != "new" {
			if off && err != nil && string(store.data[k]) == "new" {
				continue // moved into the store, which is away again
			}
			t.Fatalf("store off=%v after the save: %q, %v; want new", off, got, err)
		}
	}
	if string(store.data[k]) != "new" {
		t.Fatalf("store holds %q, want new", store.data[k])
	}
}

// TestListener: a host over a real local connection, by the core's own socket.
func TestListener(t *testing.T) {
	type peer struct {
		c platform.Conn
		e events
	}
	peers := make(chan peer, 9)
	accept := func(c platform.Conn) platform.SocketEvents {
		e := events{nil, make(chan string, 9), make(chan int, 9)}
		peers <- peer{c, e}
		return platform.SocketEvents{Message: func(d []byte) { e.msgs <- string(d) }, Closed: func(code int) { e.closed <- code }}
	}
	port := func(l platform.Listening) string { return l.(*listening).port }
	first, err := Listener{}.Listen(0, accept)
	if err != nil {
		t.Fatal(err)
	}
	n, _ := strconv.Atoi(port(first))
	l, err := Listener{}.Listen(n, accept) // taken: another one
	if err != nil || port(l) == port(first) {
		t.Fatalf("second listener: %v", err)
	}
	first.Close()
	for _, a := range l.Addrs() {
		if ap, err := netip.ParseAddrPort(a); err != nil || !ap.Addr().IsPrivate() {
			t.Errorf("address %q", a)
		}
	}

	url := "ws://127.0.0.1:" + port(l) + "/ws"
	c, e := open(url)
	next(t, "open", e.opened)
	p := next(t, "peer", peers)
	c.Send([]byte("hello"))
	if got := next(t, "message", p.e.msgs); got != "hello" {
		t.Fatalf("got %q", got)
	}
	l.Close() // no more connections; this one stays
	p.c.Send([]byte("last"))
	p.c.Close() // what is queued still goes out
	if got := next(t, "reply", e.msgs); got != "last" {
		t.Fatalf("got %q", got)
	}
	next(t, "close", e.closed)
	next(t, "close at the host", p.e.closed)
	_, e = open(url)
	next(t, "refusal", e.closed)

	// Too long a message ends the connection.
	l, _ = Listener{}.Listen(0, accept)
	defer l.Close()
	c, _ = open("ws://127.0.0.1:" + port(l) + "/ws")
	p = next(t, "peer", peers)
	c.Send([]byte(strings.Repeat("x", hostReadLimit+1)))
	next(t, "close", p.e.closed)
}

// A port taken away, as from a phone's app in the background, is listened on again.
func TestListenAgain(t *testing.T) {
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	_, port, _ := net.SplitHostPort(ln.Addr().String())
	l := &listening{port: port, srv: &http.Server{}}
	done := make(chan struct{})
	go func() { l.serve(ln); close(done) }()
	ln.Close()
	for end := time.Now().Add(10 * time.Second); ; time.Sleep(50 * time.Millisecond) {
		if c, err := net.Dial("tcp4", "127.0.0.1:"+port); err == nil {
			c.Close()
			break
		}
		if time.Now().After(end) {
			t.Fatal("not listening again")
		}
	}
	l.Close()
	next(t, "end", done)
}
