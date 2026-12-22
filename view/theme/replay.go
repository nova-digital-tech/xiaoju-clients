package theme

import s "github.com/egoist/mygo/style"

// The replay of a game (P27) from the visual draft, whose upright page is 360
// by 700 and wide one WideWidth by WideHeight. Its colours and radii are
// tokens of the Design System; these sizes are in its ReplayPage and MoveList.
const (
	ReplayEdge      = 10 // from the window's edges to the panels of an upright page
	ReplayTop       = 74 // the panel over the board, and in a low window
	ReplayTopLow    = 66
	ReplayBottom    = 195 // the panel under it
	ReplayBottomLow = 168
	ReplayLow       = 640 // a window lower than this is a low one

	ReplaySideEdge   = 26 // a wide page's side panels: from the window's edges,
	ReplaySideTop    = 79 // from its top and bottom,
	ReplaySide       = 286
	ReplaySideGap    = 12  // the least left between them and the middle
	ReplayMiddle     = 590 // the board's room, with the panel under it
	ReplayWideBottom = 108
	ReplayWideInset  = 6  // from that room's sides to the panel
	ReplayWideFoot   = 21 // below the panel

	ReplayKey       = 44 // what takes a press
	ReplayKeyRadius = 10
	ReplayPlay      = 110 // the play key's width, and in a wide window
	ReplayPlayWide  = 128
	ReplayMovesKey  = 58
	ReplayStepKey   = 84
	ReplaySpeedKey  = 50
	ReplayIcon      = 20
	ReplayPlayIcon  = 14
	ReplayOff       = 0.38 // the opacity of a key that cannot be used

	ReplayTrack = 5 // the progress: its height, its knob's radius and rim
	ReplayKnob  = 8
	ReplayRim   = 2

	ReplayAvatar = 58
	ReplayNow    = 152 // the box of the move shown in the left panel
	ReplayNowR   = 12

	ReplayRow           = 44 // a round in the list of moves, and in a wide window
	ReplayRowWide       = 43
	ReplayRound         = 42  // the width of its number
	ReplayCell          = 8   // the radius of a move's face, and from it to its half of the row
	ReplayPick          = 32  // the face's height
	ReplayList          = 481 // the list over an upright page, and the room over it
	ReplayListTop       = 105 // from its top to the first round, and in a wide window
	ReplayListTopWide   = 106
	ReplayListInset     = 16
	ReplayListInsetWide = 20
	ReplayListFoot      = 24 // under the last round
	ReplayListFootWide  = 20
	ReplayEmpty         = 64 // the board drawn in an empty list

	// A game without moves: the panel under the board, what is below it, and
	// from the window's top and bottom to the board of a wide window.
	ReplayBottomEmpty = 115
	ReplayUnderEmpty  = 31
	ReplayWideEmpty   = 31

	ReplayDialog = 324

	// A saved game: its book in a wide window, and the dialogs that manage it.
	ReplayBookWide  = 204
	ReplayBookHigh  = 72
	ReplayLongName  = 9 // a name longer than this is written smaller, on two lines
	ReplayLongWidth = 200
	ReplaySeal      = 11 // the label on the book
	ManageDialog    = 330
	ManageRow       = 52
	ManageIcon      = 24
)

// Text of the replay between the steps of the type scale.
var (
	ReplayName     = TextStyle{Family: Title28.Family, Size: 24, LineHeight: 34, Weight: 600} // of a saved game
	ReplayLong     = TextStyle{Family: Title28.Family, Size: 18, LineHeight: 26, Weight: 600} // a long one
	ReplaySealText = TextStyle{Family: Title28.Family, Size: 9, LineHeight: 10, Weight: 600}
	ReplayMove     = TextStyle{Family: Title28.Family, Size: 32, LineHeight: 44, Weight: 600}
	ReplayTitle    = TextStyle{Family: Title22.Family, Size: 21, LineHeight: 30, Weight: 600}
	ReplayHeading  = TextStyle{Family: "hei", Size: 18, LineHeight: 26, Weight: 600} // of the moves
	ReplayLabel    = TextStyle{Family: Text14.Family, Size: 15, LineHeight: 22, Weight: 600}
	ReplayNote     = TextStyle{Family: Text14.Family, Size: 13, LineHeight: 20, Weight: 500}
)

// ReplayColors are a skin's colours of the replay.
type ReplayColors struct {
	Panel, Edge, Wash s.Color
	Text, Sub, Accent s.Color
	Pick              s.Color // under the move shown in the list
	Primary, OnMain   s.Color // the main keys and their text
	Red               s.Color // Red's moves in the list
	Scrim             s.Color // under the dialog
	List, ListScrim   s.Color // the list over an upright page, and what is under it
	Manage            s.Color // under the dialogs that manage a saved game
	Veil              s.Color // over the scene; none in a light skin
}

// ReplayOf is the skin's colours of the replay.
func ReplayOf(c SkinColors) ReplayColors {
	return ReplayColors{
		Panel: c.ReplayPanel, Edge: c.ReplayEdge, Wash: c.ReplayWash,
		Text: c.ReplayText, Sub: c.ReplaySub, Accent: c.ReplayAccent,
		Pick: c.ReplayPick, Primary: c.ReplayPrimary, OnMain: c.ReplayOnPrimary,
		Red: c.ReplayRed, Scrim: ReplayScrim, Veil: c.ReplayVeil,
		List: c.ReplayList, ListScrim: ReplayListScrim, Manage: ReplayManageScrim,
	}
}
