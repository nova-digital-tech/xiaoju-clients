// The entry point of the client. For now it opens a placeholder page: the
// pages, the core and the platform implementations are wired here in the UI
// stage (docs/architecture.md §8).
package main

import (
	"log"
	"os"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// serverURL is the server's long connection, ws(s)://<host>/ws. A build writes
// it in (make build-* SERVER=…, through MYGO_LDFLAGS); there is no default
// while the production host is not decided.
var serverURL string

// EnvServerURL gives the address when the build wrote none: mygo dev on a
// desktop builds without MYGO_LDFLAGS.
const EnvServerURL = "XIAOJU_SERVER_URL"

func server() string {
	if serverURL != "" {
		return serverURL
	}
	return os.Getenv(EnvServerURL)
}

// placeholder is the one page until the UI stage: it shows that the app
// starts, which version it is and which server it was built for.
func placeholder() {
	ink, muted := s.TextColor(theme.Ink), s.TextColor(theme.InkMuted)
	ui.Column().Style(s.Grow(1), s.Padding(24), s.Gap(12), s.Align(s.Center), s.Justify(s.Center), s.Background(theme.Page)).Children(func() {
		ui.Text("小J对弈").Style(s.FontSize(theme.Title18.Size), s.FontWeight(theme.Title18.Weight), ink)
		ui.Text("version "+mygo.App.Version()).Label("version").Style(s.FontSize(theme.Text14.Size), muted)
		addr := server()
		if addr == "" {
			addr = "not set"
		}
		ui.Text("server "+addr).Label("server").Style(s.FontSize(theme.Text14.Size), muted)
	})
}

func main() {
	mygo.App.WhenReady(func() {
		// shortcut: the sample's portrait window, the design's base width and the scaling come in the UI stage (docs/architecture.md §7).
		mygo.NewWindow(mygo.WindowOptions{
			Title: "小J对弈", Width: 400, Height: 820, MinWidth: 320, MinHeight: 560,
			Content: ui.View(placeholder),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
