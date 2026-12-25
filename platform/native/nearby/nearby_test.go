package nearby

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo"
)

// The callbacks of a module run on the main thread, which the app keeps.
func TestMain(m *testing.M) {
	if os.Getenv("NEARBY") == "" {
		os.Exit(m.Run()) // no app where there may be no screen
	}
	code := 0
	mygo.App.WhenReady(func() {
		go func() {
			code = m.Run()
			mygo.App.Quit()
		}()
	})
	if err := mygo.App.Run(); err != nil {
		fmt.Println(err)
	}
	os.Exit(code)
}

// The system finds what it announced, with its text, and forgets it. It takes a real
// network and a build for this machine: NEARBY=1, after
// go tool mygo native build -target host ./platform/native/nearby
func TestDiscovery(t *testing.T) {
	if os.Getenv("NEARBY") == "" {
		t.Skip("NEARBY is not set")
	}
	d, err := NewDiscovery()
	if err != nil {
		t.Fatal(err)
	}
	kind := fmt.Sprintf("_xj%d._tcp", os.Getpid())
	seen := make(chan []map[string]string, 20)
	browse := d.Browse(kind, func(texts []map[string]string) { seen <- texts }, func() { t.Error("denied") })
	defer browse.Close()
	wait := func(want ...map[string]string) {
		t.Helper()
		var last []map[string]string
		for end := time.After(10 * time.Second); ; {
			select {
			case last = <-seen:
				if len(last) == len(want) && !slices.ContainsFunc(want, func(w map[string]string) bool {
					return !slices.ContainsFunc(last, func(g map[string]string) bool { return maps.Equal(g, w) })
				}) {
					return
				}
			case <-end:
				t.Fatalf("got %v, want %v", last, want)
			}
		}
	}
	one, two := map[string]string{"name": "松风", "at": "192.168.1.8:17890"}, map[string]string{"name": "竹影"}
	a := d.Advertise(kind, "a", 17890, one)
	wait(one)
	b := d.Advertise(kind, "b", 17890, two)
	wait(one, two)
	a.Close()
	wait(two)
	b.Close()
	wait()
}
