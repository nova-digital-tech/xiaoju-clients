package view

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/account"
	"github.com/nova-digital-tech/xiaoju-clients/core/local"
	"github.com/nova-digital-tech/xiaoju-clients/core/settings"
)

// sandboxShut is the key that leaves a game's sandbox.
const sandboxShut = "返回实战"

// BenchmarkSandbox is a round of a game's sandbox, in and out again, with the
// frames each takes, in an upright and a wide window of both skins. Run with
// -benchmem: what a round allocates is what going in and out costs, and it
// must not grow with the rounds.
func BenchmarkSandbox(b *testing.B) {
	for _, look := range []string{settings.SkinPavilion, settings.SkinChunxiao} {
		for _, size := range [][2]float32{{360, 740}, {1280, 800}} {
			b.Run(fmt.Sprintf("%s-%.0fx%.0f", look, size[0], size[1]), func(b *testing.B) {
				f := &fakeCore{}
				testLanguage.chosen, testLanguage.tester = "", nil
				a := New(f)
				tt := ui.NewTester(a.View, size[0], size[1])
				testLanguage.tester = tt
				b.Cleanup(func() { testLanguage.tester = nil; tt.Close() })
				g := onlineGame()
				publish(f, tt, account.Snapshot{State: account.SignedIn, Me: newMe})
				notify(f, tt, core.Navigate{To: core.PageHome})
				notify(f, tt, core.Navigate{To: core.PageMode, Arg: g.Game + "/" + g.Mode})
				publishOnline(f, tt, g)
				notify(f, tt, core.Navigate{To: core.PageGame, Arg: g.GameID})
				publishSettings(f, tt, settings.Snapshot{Skin: look, Coordinates: true})
				tt.Advance(time.Second)
				on := local.SandboxSnapshot{Active: true, Board: startBoard()}
				b.ReportAllocs()
				for b.Loop() {
					for _, step := range []struct {
						key  string
						then local.SandboxSnapshot
					}{{"沙盘", on}, {sandboxShut, local.SandboxSnapshot{}}} {
						if err := tt.Click(step.key); err != nil {
							b.Fatal(err)
						}
						f.l.Snapshot(step.then)
						tt.Frame()
						tt.Advance(300 * time.Millisecond)
					}
				}
			})
		}
	}
}
