package theme

import s "github.com/egoist/mygo/style"

// The replay of a game (P27) and what its dialogs share with the other pages
// round one board. The colours and radii are tokens of the Design System; the
// sizes are in its ReplayPage and SavedGame. The page's own are in study.go.
const (
	ReplayEdge      = 10 // from the window's edges to the menu and the list
	ReplayKey       = 44 // what takes a press
	ReplayKeyRadius = 10
	ReplayPlayIcon  = 14
	ReplayOff       = 0.38 // the opacity of a dialog's key that cannot be used

	ReplayDialog = 324

	// The dialogs that manage a saved game.
	ManageDialog = 330
	ManageRow    = 52
	ManageIcon   = 24
)

// Text of the replay between the steps of the type scale.
var (
	ReplayLabel = TextStyle{Family: Text14.Family, Size: 15, LineHeight: 22, Weight: 600}
	ReplayNote  = TextStyle{Family: Text14.Family, Size: 13, LineHeight: 20, Weight: 500}
)

// ReplayColors are a skin's colours of the dialogs and the menu over these
// pages.
type ReplayColors struct {
	Panel, Edge, Wash s.Color
	Text, Sub, Accent s.Color
	Primary, OnMain   s.Color // the main keys and their text
	Red               s.Color // what deletes
}

// ReplayOf is the skin's colours of the replay.
func ReplayOf(c SkinColors) ReplayColors {
	return ReplayColors{
		Panel: c.ReplayPanel, Edge: c.ReplayEdge, Wash: c.ReplayWash,
		Text: c.ReplayText, Sub: c.ReplaySub, Accent: c.ReplayAccent,
		Primary: c.ReplayPrimary, OnMain: c.ReplayOnPrimary, Red: c.ReplayRed,
	}
}
