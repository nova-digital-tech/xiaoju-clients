// Package platform defines the seven interfaces through which the client core
// reaches the device: plain storage, secure storage, time and timers, the long
// connection, connections from the same network, log-in, and app information; and the desktop window, which the
// UI sizes. Real implementations live in
// platform/native, fakes for tests in platform/mock.
//
// Callbacks passed to these interfaces may run on any goroutine; the core
// moves them onto its queue before acting on them.
package platform

import (
	"errors"
	"time"
)

// ErrNotFound is returned by Load when nothing is stored under the key.
var ErrNotFound = errors.New("platform: not found")

// Storage is plain storage: settings and local game records.
type Storage interface {
	// Load returns the data stored under key, or ErrNotFound.
	Load(key string) ([]byte, error)
	Save(key string, data []byte) error
	// Delete removes key; deleting a missing key is not an error.
	Delete(key string) error
}

// SecureStorage is storage for secrets: the session token.
type SecureStorage interface {
	// Load returns the data stored under key, or ErrNotFound.
	Load(key string) ([]byte, error)
	Save(key string, data []byte) error
	// Delete removes key; deleting a missing key is not an error.
	Delete(key string) error
}

// Clock gives the current time and timers (heartbeat, reconnect, request time-outs).
type Clock interface {
	Now() time.Time
	// AfterFunc calls f once, after d.
	AfterFunc(d time.Duration, f func()) Timer
}

// Timer is a pending AfterFunc call.
type Timer interface {
	// Stop prevents the call; it reports false if the call already happened or was stopped.
	Stop() bool
}

// Socket opens the long connection to the server.
type Socket interface {
	// Open starts connecting to url and returns at once. Then Opened is called
	// once if the connection is established, Message for each message
	// received, and Closed exactly once, also when opening fails.
	Open(url string, ev SocketEvents) Conn
}

// Listener lets other devices of the same network connect to this one: the
// host of a Wi-Fi room.
type Listener interface {
	// Listen accepts connections on port, or on another free one when it is
	// taken. accept is called for each connection, already open, and returns
	// its callbacks; Opened is not used.
	Listen(port int, accept func(Conn) SocketEvents) (Listening, error)
}

// Listening is a Listen under way.
type Listening interface {
	// Addrs are the addresses this device may be reached at, "ip:port", as of now.
	Addrs() []string
	// Close stops accepting; the connections accepted stay open.
	Close()
}

// Nearby announces a room in the local network and finds those of other devices, by
// mDNS. What it carries is a room's text record (lan.Card).
type Nearby interface {
	// Announce shows text to the devices that browse, until stop, which may be called
	// again.
	Announce(port int, text map[string]string) (stop func())
	// Browse calls found with all the texts now announced each time they change,
	// until stop, and denied when the user does not let the app use the local network.
	Browse(found func(texts []map[string]string), denied func()) (stop func())
}

// SocketEvents are the callbacks of one connection.
type SocketEvents struct {
	Opened func()
	// Message receives one message. data is valid only until Message
	// returns; the adapter may reuse it.
	Message func(data []byte)
	// Closed reports the server's close code, or 0 when the connection failed
	// or dropped without one.
	Closed func(code int)
}

// Conn is one long connection.
type Conn interface {
	// Send sends one message (a UTF-8 JSON object).
	Send(data []byte) error
	// Close closes the connection; Closed is still called.
	Close()
}

// LoginMethod is a log-in that needs the device: an SDK or the carrier.
type LoginMethod int

const (
	LoginOneTap LoginMethod = iota + 1 // one-tap log-in with the phone's own number
	LoginWeChat
	LoginQQ
)

// Login runs the third-party authorisations.
type Login interface {
	// Installed reports whether the app for m (WeChat or QQ) is installed.
	Installed(m LoginMethod) bool
	// Authorize asks the provider for a credential: the one-tap or QQ
	// credential, or the WeChat code. done is called exactly once, with an
	// error when the user cancels or leaves the provider's app without
	// returning; the core waits for it before any other log-in.
	Authorize(m LoginMethod, done func(credential string, err error))
}

// App describes the running app.
type App interface {
	Version() string
	Platform() string
	// RulesVersion is the version of the rule package built in.
	RulesVersion() string
}

// Window is the app's window on a desktop, which the UI sizes for the page
// shown (product doc §19). A phone has none. Sizes are in DIPs.
type Window interface {
	// WorkArea is the room the window's display has for windows.
	WorkArea() (width, height int)
	// External says the window's display is not the device's own, as a
	// monitor is and a notebook's screen is not; scale is how many pixels
	// the display has to a DIP.
	External() (external bool, scale float64)
	// ContentSize is the size of the page area.
	ContentSize() (width, height int)
	SetContentSize(width, height int)
	// Position is the window's corner among the displays; MoveTo puts it
	// there, or as near as a display shows the whole window.
	Position() (x, y int)
	MoveTo(x, y int)
	// SetResizable says whether the user may resize and maximize the window.
	SetResizable(on bool)
	// SetFullScreenable says whether the window may fill the screen, and takes
	// it out when it may not. A window that got in without leave does not get
	// it there.
	SetFullScreenable(on bool)
	// FullScreen reports whether the window is in full screen.
	FullScreen() bool
	// LeaveFullScreen gives the window back the size it had before.
	LeaveFullScreen()
	// Zoomed reports whether the window is maximized or in full screen.
	Zoomed() bool
	// Unzoom leaves full screen and the maximized state and then calls then,
	// at once when the window is in neither.
	Unzoom(then func())
}
