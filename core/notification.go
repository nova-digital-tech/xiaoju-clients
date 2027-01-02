package core

// Notification is a one-off event the UI reacts to once: Navigate, Toast or StudyKept. Unlike snapshots, notifications are not replayed.
type Notification interface{ notification() }

// Navigate asks the UI to go to a page the core decided on (a match found,
// the session expired, an unfinished game at start). It names the page, never
// a route path.
type Navigate struct {
	To  Page
	Arg string // the page's argument, such as a game or room id; empty if none
}

// Toast asks the UI to show the text of a status code (spec/codes.md).
type Toast struct{ Code string }

// StudyKept answers a study left by CloseStudy with something to go on with:
// it is in its draft, said once the storage has it and not before; or, with
// Failed, it could not be written, and stays in memory to go on with and to
// be written later. Account is whose study it was: the UI shows it to no one
// else.
type StudyKept struct {
	Account string
	Failed  bool
}

func (Navigate) notification()  {}
func (Toast) notification()     {}
func (StudyKept) notification() {}

// Page is one of the routed pages (client doc §7).
type Page int

const (
	PageGuide        Page = iota + 1 // the first page of a new user
	PageLogin                        // log-in
	PageProfileSetup                 // nickname and avatar, before the first use or after the first log-in
	PageHome                         // home
	PageProfile                      // profile
	PageBindings                     // account binding and security
	PageSettings                     // settings
	PageXiangqi                      // xiangqi
	PageJieqi                        // jieqi
	PageMode                         // mode page (ranked and free play, with matching)
	PageFriend                       // friend play
	PageRoom                         // friend room
	PageGame                         // game
	PageRecords                      // game records
	PageSavedGames                   // saved games
	PageNearby                       // the Wi-Fi rooms open nearby
	PageJoinWifi                     // joining a Wi-Fi room: scanning or typing the host's address
	PageCreateRoom                   // the settings of a new friend room, online or with the argument "wifi" over Wi-Fi
	PageJoinRoom                     // joining an online room by its number
)
