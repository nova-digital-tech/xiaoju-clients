package core

import "github.com/nova-digital-tech/xiaoju-clients/core/board"

// Notification is a one-off event the UI reacts to once: Navigate, Toast,
// BoardEvent or DealCheckFailed. Unlike snapshots, notifications are not replayed.
type Notification interface{ notification() }

// Navigate asks the UI to go to a page the core decided on (a match found,
// the session expired, an unfinished game at start). It names the page, never
// a route path.
type Navigate struct {
	To  Page
	Arg string // the page's argument, such as a game or room id; empty if none
}

// Toast asks the UI to show the text of a status code (api/codes.md).
type Toast struct{ Code string }

// BoardEvent tells the UI something happened on the board, for sound and animation.
type BoardEvent struct{ Kind BoardEventKind }

// DealCheckFailed tells the UI that the end-of-game check of a jieqi game
// failed: the deal the server published is not the one the game was played
// from (api.md 2.2).
type DealCheckFailed struct{ GameID string }

func (Navigate) notification()        {}
func (Toast) notification()           {}
func (BoardEvent) notification()      {}
func (DealCheckFailed) notification() {}

// Page is one of the routed pages (client doc §7).
type Page int

const (
	PageLogin        Page = iota + 1 // log-in
	PageProfileSetup                 // profile set-up after first log-in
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
)

// BoardEventKind is what happened on the board; core/board reports it.
type BoardEventKind = board.Event

const (
	BoardMove    = board.EventMove
	BoardCapture = board.EventCapture
	BoardCheck   = board.EventCheck
	BoardEnd     = board.EventEnd
)
