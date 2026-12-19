// The entry point of the client: it builds the platform implementations, the
// core and the UI (docs/architecture.md §8).
package main

import (
	"log"
	"os"
	"runtime"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/platform/native"
	"github.com/nova-digital-tech/xiaoju-clients/view"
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

func main() {
	mygo.App.WhenReady(func() {
		storage, err := native.NewStorage()
		if err != nil {
			log.Fatal(err)
		}
		secure, err := native.NewSecureStorage()
		if err != nil {
			log.Fatal(err)
		}
		url := server()
		if url == "" {
			log.Printf("no server address: build with SERVER or set %s", EnvServerURL)
		}
		app := view.New(core.New(core.Platform{
			Storage: storage,
			Secure:  secure,
			Clock:   native.Clock{},
			Socket:  native.Socket{},
			Login:   native.Login{},
			App:     native.App{},
			URL:     url,
		}))
		// shortcut: the sample's portrait window; its final size is judged on devices.
		window := mygo.NewWindow(mygo.WindowOptions{
			Title: "小J对弈", Width: 400, Height: 820, MinWidth: 320, MinHeight: 560,
			// GTK has no aspect lock that maximizing or a Wayland compositor
			// keeps, so on Linux the window keeps its portrait size and cannot
			// be maximized.
			DisableResize: runtime.GOOS == "linux",
			Content:       ui.View(app.View),
		})
		window.OnClose(func(e *mygo.CloseEvent) {
			if !app.MayClose() {
				e.PreventDefault()
			}
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
