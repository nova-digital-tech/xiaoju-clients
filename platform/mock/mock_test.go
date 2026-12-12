package mock

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/nova-digital-tech/xiaoju-clients/platform"
)

func TestClockFiresInOrder(t *testing.T) {
	c := NewClock(time.Unix(0, 0))
	var got []string
	c.AfterFunc(2*time.Second, func() { got = append(got, "2s") })
	c.AfterFunc(time.Second, func() {
		got = append(got, "1s")
		c.AfterFunc(500*time.Millisecond, func() { got = append(got, "1.5s at "+c.Now().Format("05.000")) })
	})
	stopped := c.AfterFunc(time.Second, func() { got = append(got, "stopped") })
	if !stopped.Stop() || stopped.Stop() {
		t.Fatal("Stop should succeed once")
	}
	c.AfterFunc(3*time.Second, func() { got = append(got, "3s") })
	c.Advance(2 * time.Second)
	if want := []string{"1s", "1.5s at 01.500", "2s"}; !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
	if !c.Now().Equal(time.Unix(2, 0)) {
		t.Fatalf("now = %v", c.Now())
	}
}

func TestServer(t *testing.T) {
	s := NewServer()
	s.FailOpens = 1
	var log []string
	ev := platform.SocketEvents{
		Opened:  func() { log = append(log, "opened") },
		Message: func(d []byte) { log = append(log, string(d)) },
		Closed:  func(code int) { log = append(log, "closed", string(rune('0'+code%10))) },
	}
	s.Open("u", ev) // fails
	s.OnSend = func(c *ServerConn, d []byte) { c.Push([]byte("re " + string(d))) }
	conn := s.Open("u", ev)
	if err := conn.Send([]byte("ping")); err != nil {
		t.Fatal(err)
	}
	s.Last().CloseWith(4004)
	s.Last().Push([]byte("ignored"))
	if err := conn.Send([]byte("x")); !errors.Is(err, ErrClosed) {
		t.Fatalf("send after close: %v", err)
	}
	want := []string{"closed", "0", "opened", "re ping", "closed", "4"}
	if !slices.Equal(log, want) || len(s.Conns()) != 2 || !slices.Equal(s.Last().Sent()[0], []byte("ping")) {
		t.Fatalf("log %q", log)
	}
}

func TestStorage(t *testing.T) {
	for _, st := range []platform.Storage{NewStorage(), NewSecureStorage()} {
		if _, err := st.Load("k"); !errors.Is(err, platform.ErrNotFound) {
			t.Fatalf("missing key: %v", err)
		}
		d := []byte("v")
		st.Save("k", d)
		d[0] = 'x' // the stored copy is not the caller's
		got, _ := st.Load("k")
		if string(got) != "v" {
			t.Fatalf("got %q", got)
		}
		st.Delete("k")
		if _, err := st.Load("k"); !errors.Is(err, platform.ErrNotFound) {
			t.Fatal("not deleted")
		}
	}
}
