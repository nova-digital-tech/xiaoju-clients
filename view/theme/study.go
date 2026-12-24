package theme

import s "github.com/egoist/mygo/style"

// The pages of one board without an opponent, setting up a position, the game
// on it, the sandbox and the replays, from the visual draft: a head and a foot
// over and under the board, or in a wide window a column at each side. Their
// places are in view/page's studyLayout and the sizes in the draft's own units.
const (
	ResearchInset     = 4 // from a panel's edge to the line inside
	ResearchKey       = 44
	ResearchKeyRadius = 7 // of a key, of the main one, and of the chosen 红方
	ResearchMain      = 10
	ResearchRed       = 8
	ResearchKeyGap    = 6
	ResearchKeyEdge   = 0.588 // the opacity of its edge
	ResearchIcon      = 17    // beside a label, and alone
	ResearchIconAlone = 21
	ResearchOff       = 0.43 // the opacity of a key that cannot be used
	ResearchTag       = 4    // the radius and the padding of the red 红方 of an upright page
	ResearchFirst     = 110  // the two keys of who moves first in the head

	ResearchList     = 360 // the list of moves over an upright page: its most
	ResearchListHigh = 654
	ResearchListTop  = 84 // from its top to the first round
	ResearchListEnd  = 12 // under the last
	ResearchRow      = 44 // a round in it, and at most in a wide window
	ResearchRowMost  = 58
	ResearchRound    = 42 // the width of its number

	ResearchTrack = 4 // the progress: its height, its knob's radius and the target's
	ResearchKnob  = 7
	ResearchStop  = 4
	ResearchStep  = 83 // the keys at both its ends
	ResearchSpeed = 46

	// The panels over the page, in the units of a page PopupWidth wide.
	PopupWidth    = 360
	PopupHeight   = 565 // the lowest page that shows them at their size
	PopupMost     = 1.2
	PopupSheet    = 340
	StudyMenuRow  = 47
	StudyMenuEdge = 8 // from the left column's sides, and from its foot
	StudyMenuFoot = 10
	StudyMenuIcon = 19
	StudyDialog   = 320
)

// Text of the simulation between the steps of the type scale.
var (
	StudyConfirm = TextStyle{Family: Title22.Family, Size: 20, LineHeight: 28, Weight: 600}
	StudyItem    = TextStyle{Family: Text14.Family, Size: 15, LineHeight: 22, Weight: 500}
)

// ResearchColors are a skin's colours of these pages.
type ResearchColors struct {
	Panel, Edge, Inner s.Color
	Text, Sub, Accent  s.Color
	Wash               s.Color // the face of a key
	Primary, OnPrimary s.Color // the main keys and their text
	Red, OnRed         s.Color // under 红方 and its letters
	RedText            s.Color // 红方 in a wide window
	RedIdle            s.Color // on its key while Black moves first
	Shadow             s.Color // under the board
}

// ResearchOf is the skin's colours of these pages.
func ResearchOf(c SkinColors) ResearchColors {
	return ResearchColors{
		Panel: c.ResearchPanel, Edge: c.ResearchEdge, Inner: c.ResearchInner,
		Text: c.ResearchText, Sub: c.ResearchSub, Accent: c.ResearchAccent, Wash: c.ResearchWash,
		Primary: c.ResearchPrimary, OnPrimary: c.ResearchOnPrimary,
		Red: c.ResearchRed, OnRed: s.Hex("#ffffff"), RedText: c.ResearchRedText, RedIdle: c.ResearchRedIdle,
		Shadow: c.ResearchBoardShadow,
	}
}
