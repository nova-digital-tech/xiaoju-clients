package theme

// The simulation (P22–P24) from the visual draft, whose upright page is 360 by
// 700 and wide one WideWidth by WideHeight: setting up a position, the game on
// it and the sandbox, round one board that keeps its place. Its panels have
// the replay's colours and side columns.
const (
	StudyTop      = 75  // the panel over the board of an upright page
	StudyBottom   = 191 // what is under it: the box of pieces and StudySetup, or one panel
	StudySetup    = 78
	StudyFoot     = 18 // under that
	StudyWideTop  = 40 // over and under the board of a wide window
	StudyWideFoot = 57

	StudySegment     = 32 // 红方 and 黑方: the height, and what takes a press
	StudySegmentTap  = 40
	StudySegmentR    = 7
	StudySegments    = 120
	StudySegmentWide = 208

	StudyMenuKey     = 46
	StudyTrial       = 73 // 沙盘, and in a wide window at the board's lower right corner
	StudyTrialWide   = 88
	StudyTrialRight  = 26
	StudyTrialBottom = 10
	StudyTrialR      = 8
	StudyNow         = 122 // the box of the last move in a wide window

	StudyList      = 355 // the list of moves over an upright page, and from the page's foot to it
	StudyListFoot  = 98
	StudyListScrim = 86
	StudyRow       = 37 // a round in it, and in a wide window
	StudyRowWide   = 39
	StudyRound     = 68
	StudyPick      = 33
	StudyPickWidth = 96
	StudyPickR     = 6

	StudyMenuRow  = 47
	StudyMenuWide = 268
	StudyMenuLeft = 36 // in a wide window
	StudyMenuFoot = 96
	StudyMenuIcon = 19
	StudyDialog   = 320
)

// Text of the simulation between the steps of the type scale.
var (
	StudyMove    = TextStyle{Family: Title28.Family, Size: 27, LineHeight: 38, Weight: 600}
	StudyConfirm = TextStyle{Family: Title22.Family, Size: 20, LineHeight: 28, Weight: 600}
	StudyItem    = TextStyle{Family: Text14.Family, Size: 15, LineHeight: 22, Weight: 500}
)
