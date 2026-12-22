package theme

import s "github.com/egoist/mygo/style"

// The replay of a game (P27) from the visual draft, whose upright page is 360
// by 700 and wide one WideWidth by WideHeight. The Design System has no tokens
// for it yet.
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

	ReplayRow       = 44 // a round in the list of moves
	ReplayRound     = 40 // the width of its number
	ReplayCell      = 8  // the radius of a move's face
	ReplayListShare = 5.0 / 7

	ReplayDialog = 324
)

// Text of the replay between the steps of the type scale.
var (
	ReplayMove    = TextStyle{Family: Title28.Family, Size: 32, LineHeight: 44, Weight: 600}
	ReplayTitle   = TextStyle{Family: Title22.Family, Size: 21, LineHeight: 30, Weight: 600}
	ReplayHeading = TextStyle{Family: "hei", Size: 18, LineHeight: 26, Weight: 600} // of the moves
	ReplayLabel   = TextStyle{Family: Text14.Family, Size: 15, LineHeight: 22, Weight: 600}
	ReplayNote    = TextStyle{Family: Text14.Family, Size: 13, LineHeight: 20, Weight: 500}
)

// ReplayColors are a skin's colours of the replay.
type ReplayColors struct {
	Panel, Edge, Wash s.Color
	Text, Sub, Accent s.Color
	Pick              s.Color // under the move shown in the list
	Primary, OnMain   s.Color // the main keys and their text
	Red               s.Color // Red's moves in the list
	Scrim             s.Color // under the list and the dialog
	Veil              s.Color // over the scene; none in a light skin
}

var (
	ReplayShanting = ReplayColors{
		Panel: s.Hex("#142927f5"), Edge: s.Hex("#c8ac6b96"), Wash: s.Hex("#e8d0a519"),
		Text: s.Hex("#feeecd"), Sub: s.Hex("#bbc9bd"), Accent: s.Hex("#efcc85"),
		Pick: s.Hex("#664b2c"), Primary: s.Hex("#edd092"), OnMain: s.Hex("#28352d"),
		Red: s.Hex("#ffa891"), Scrim: s.Hex("#091b1a80"), Veil: s.Hex("#071f2147"),
	}
	ReplayChunxiao = ReplayColors{
		Panel: s.Hex("#fffdf5f2"), Edge: s.Hex("#80b4aeaa"), Wash: s.Hex("#8ccabc30"),
		Text: s.Hex("#254c4d"), Sub: s.Hex("#507270"), Accent: s.Hex("#a33852"),
		Pick: s.Hex("#ffded9"), Primary: s.Hex("#23645f"), OnMain: s.Hex("#fffdf5"),
		Red: s.Hex("#ac324e"), Scrim: s.Hex("#091b1a80"),
	}
)
