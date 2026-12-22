package theme

// The sizes of the game page around the board and of the controls it shares,
// from the visual spec (3.1, 3.4, 3.5) and the visual draft, at the width the
// pages are designed for. The Design System has no tokens for them, as for the
// board's.
const (
	PlateHeight = 60

	// An avatar's diameter with its ring, and how wide the ring is.
	PlateAvatarShanting     = 55
	PlateAvatarRingShanting = 4.5
	// The wide plate of 海棠春晓, across the page or a side column.
	PlateHeightLong     = 46
	PlateRadiusLong     = 17
	PlateInsetLong      = 6 // from the board's edges to its own
	PlateBaseLong       = 1 // the thickness seen below it
	PlateAvatarLong     = 42
	PlateAvatarRingLong = 1.6
	PlateNameLong       = 17
	PlateClockLong      = 21
	PlateNoteLong       = 11
	// 走 on it.
	PlateTurnWidth  = 34
	PlateTurnHeight = 22
	// The same in the panel of a wide window: the player over the clocks.
	PlateCardHeight     = 118
	PlateCardRadius     = 16
	PlateCardHead       = 68 // down to the line between the two
	PlateCardClock      = 23
	PlateCardStep       = 18
	PlateCardTurnWidth  = 36
	PlateCardTurnHeight = 23

	PlateHaloGap = 3 // between the ring and the halo of the player to move
	PlateHalo    = 1.6

	ToolHeight = 40
	// The panel of the sandbox (P24) over a game, as high as the draft draws it.
	SandboxHeight = 446
	// The pieces each side has taken, in a row: one's diameter, and how much
	// of it the next covers.
	CapturedPiece   = 20
	CapturedOverlap = 4
	// The same in 海棠春晓, in a row as high as CapturedGroups: how far the
	// next piece is from the last, of its kind and of another, and where the
	// first one's middle is from the row's end.
	CapturedGroups     = 24
	CapturedGroupPiece = 18.8
	CapturedSame       = 9
	CapturedOther      = 22
	CapturedInset      = 12
	MenuKeyIcon        = 22 // on the menu key at the lower left, ToolHeight across

	// The result of a finished game, in the page itself (visual draft,
	// resultPane). The board's size then, of its own: ResultBoard, or
	// ResultBoardWide in a wide window.
	ResultBoard     = 0.8
	ResultBoardWide = 0.96
	ResultWidth     = 424 // the text and the keys at most
	ResultMargin    = 14  // beside them in a phone's window, past the page's own
	// The seal (胜, 负, 和): its character, of its size (ResultSeals); how
	// much it leans, in degrees; and where its middle is, in columns and rows
	// of the view: at the board's lower right edge, lower when something
	// stands on the corner there.
	ResultSealText    = 0.52
	ResultSealTilt    = -4
	ResultSealCol     = 9.03
	ResultSealRow     = 8.87
	ResultSealRowLow  = 10.19
	ResultKeyHeight   = 46 // the main key; the others are Normal buttons' 44
	ResultKey2Height  = 44
	ResultBackWidth   = 134 // 回到结算 and 复盘 under the enlarged board
	ResultReviewWidth = 92
	ResultProgress    = 5    // the height of the bar of the score in its rank
	ResultOrnament    = 88   // the line beside the result, at most
	ResultWash        = 0.56 // from where down the window the ground is calmed
	ResultWashFull    = 0.44 // and how far down that it is densest
	ResultKeyOff      = 0.55 // the opacity of a key that cannot be used

	// The tool keys of the game menu (visual spec 3, 工具键菜单): a key's
	// height and least width, its icon, the gap between keys and between the
	// two groups, the tray's padding, and the grey tag's height and rise.
	ToolKey         = 46
	ToolKeyIcon     = 16
	ToolKeyGap      = 6
	ToolGroupGap    = 10
	ToolTrayPadding = 7
	ToolNoteHeight  = 15
	ToolNoteRise    = 8
	ToolBase        = 3 // the thickness seen below a button
	ToolInset       = 2 // from a button's edge to the thin line inside it

	// The round keys and the sandbox's of 海棠春晓.
	KeyLong       = 44 // what takes a press; the key is drawn KeyLongInset inside
	KeyLongInset  = 4
	KeyLongBase   = 1
	ToolSmall     = 28 // the sandbox's, drawn in the middle of its ToolKey
	ToolSmallHigh = 30
	ToolSmallIcon = 16
	ToolRadius    = 5
	OverlayRadius = 12 // of the buttons on its panels
	OverlayEdge   = 1.6
	CardRadius    = 18 // its panels in a wide window

	// Its upright page, from top to bottom: between the parts around the board,
	// over the board, the height the row under it takes, and what that leaves
	// free over the user's plate.
	StackGap      = 5
	StackAbove    = 2
	StackBelow    = 26
	StackBelowGap = 6

	SegmentedHeight = 36
	SegmentedInset  = 2
)

// How a page with a board is laid out for the window's size (product doc §19,
// the visual draft's 桌面窗口与横屏三栏): from MediumWidth on the portrait
// layout spreads; a window wider than high that holds the draft's wide window,
// WideWidth by WideHeight, at WideLeast of its size or more has three columns,
// scaled with the window up to WideMost.
const (
	MinWidth    = 360 // the narrowest window the pages are laid out for
	MediumWidth = 600
	WideWidth   = 1280
	WideHeight  = 800
	WideLeast   = 0.85
	WideMost    = 1.5
	SideColumn  = 260 // the least a side column has
	SideKey     = 44  // 退出棋局 and the settings at its top: what takes a press,
	SideKeyRing = 30  // and the ring drawn
	// The panels of 海棠春晓 at both sides of a window of WideWidth, how far
	// they are from the window's edges and from the board, and in the left one
	// the room over the first plate, between the plates and around the actions.
	PanelColumn = 292
	PanelEdge   = 25
	PanelGap    = 26
	PanelTop    = 76
	PanelBottom = 56
	PanelPlate  = 36
	PanelStatus = 149
	PanelAction = 24
	StatusRule  = 55  // the short lines beside the status
	PlateMax    = 210 // a plate's width from MediumWidth on
	BoardColumn = 720 // the most a page without the scene gives its board and controls
	SandboxMax  = 480
	SheetMax    = 480 // a sheet's width in a wide window
	SheetEdge   = 10  // from a sheet to the window's edges, the keyboard's too
	SheetInset  = 16  // inside it
	SheetTop    = 49  // from its top to the line under the title
	SheetBar    = 8   // from its top to the bar at its middle
	SheetClose  = 26
	ImportKey   = 74 // 导入 in the header of the saved games, at least
	ImportIcon  = 18
	ImportBoard = 306 // the board of the game to import, where the window has the height
	ImportLow   = 320 // a height too low for that board
	PasteBoard  = 322 // that of the position to set up
)

// The chat (P35) and the player card, from the visual draft.
const (
	ChatBubbleHeight = 26 // a message at its sender's plate
	ChatBubbleChars  = 9  // a longer message is cut there; the chat has it in full
	ChatBubbleRise   = 4  // from the plate down to its bubble
	ChatMessage      = 30 // a message in the chat
	ChatList         = 168
	ChatUnreadDot    = 9
	ChatCount        = 50  // the width of the 0/50 count
	ChatRefused      = 0.6 // the opacity of a text that was not sent

	CardAvatar = 46
	CardBadge  = 26
)

// ResultSeals are the sizes of the result's seal in a phone's window, a wider
// upright one and a wide one: the draft's 47, 55 and 68, over the 0.76 of its
// box that the seal fills.
var ResultSeals = [3]float32{62, 72, 89}

// StatusPanel is the game's status in the left panel of 海棠春晓.
var StatusPanel = TextStyle{Family: Text14.Family, Size: 15, LineHeight: 22, Weight: 600}
