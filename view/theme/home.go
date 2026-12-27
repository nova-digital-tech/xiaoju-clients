package theme

// The sizes of the home page (P04) that do not follow the window, from the
// visual draft. Those that do are in view/page/home.go.
const (
	HomeColumn = 432 // the widest the column gets

	HomeAvatarRim  = 4  // the wooden ring around the picture and its border
	HomeAvatarGap  = 9  // from the ring to the name
	HomeLogInGap   = 10 // from the name to 登录 / 注册 beside it
	HomeLogInKey   = 31
	HomeKey        = 44
	HomeKeyDisc    = 34
	HomeArrow      = 16
	HomeArrowEnd   = 15  // from a ticket's arrow to its right side
	HomeTicketText = 104 // from a ticket's left side to its title, at most
	HomeStubInset  = 18

	// The card of 模拟棋局 and its drawing, which is laid out in a box of
	// HomeStudyArtWidth by HomeStudyArtHeight.
	HomeStudyRadius     = 9
	HomeStudyRise       = 3 // the solid edge under it
	HomeStudyArtWidth   = 176
	HomeStudyArtHeight  = 112
	HomeStudyText       = 140  // left of the drawing, at least
	HomeStudyActionSize = 13   // the size of its letters
	HomeStudyFlat       = 0.32 // of the card's width, before its face turns to the celadon
	HomeStudyWashShare  = 0.46 // the opacity of what lies under the lines of its board
	HomeStudyLineShare  = 0.48 // of the lines
	HomeStudyCrossShare = 0.42 // of the diagonals of the palace
	HomeStudyGo         = 20   // the length of the arrow after it
	HomeStudyGoWidth    = 1.4

	HomeRowIcon = 26 // the place of a row's icon
	HomeRowGap  = 8

	// The ink hills at the foot, drawn in a box of HomeHillsBox by HomeHillsRise.
	HomeHillsWidth   = 480
	HomeHillsHeight  = 172
	HomeHillsGap     = 14 // under the last row's line and over the end of the page
	HomeHillsBox     = 360
	HomeHillsRise    = 100
	HomeHillsOpacity = 0.73
	HomeHillsInk     = 0.75 // of a hill's top, before its own share
	HomeBirds        = 0.5
)
