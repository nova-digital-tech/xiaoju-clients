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
	PlateAvatarQingxi       = 36
	PlateAvatarRingQingxi   = 1.4
	// A plate that is a card (青溪石枰): its height and corners, its name's
	// size, and that of the characters before its times.
	PlateCardHeight = 57
	PlateCardRadius = 12
	PlateCardName   = 17
	PlateCardMark   = 11
	// The strip under such plates that says whose move it is.
	StatusStripWidth  = 144
	StatusStripHeight = 20
	StatusStripText   = 13
	// 青溪石枰's flat buttons and panels: their corners, a button's opacity
	// when it cannot be used, and how far a round key's face is from its edge.
	ButtonQingxiRadius = 12
	PanelQingxiRadius  = 14
	SkinButtonOff      = 0.45
	RoundKeyInset      = 1
	// The pieces taken, side by side: from one's middle to the next's, and
	// the most a row takes of its width.
	CapturedStep = 22
	ModeKaiText  = 14 // the name of the mode in 楷体

	PlateHaloGap = 3 // between the ring and the halo of the player to move
	PlateHalo    = 1.6

	ToolHeight = 40
	// The panel of the sandbox (P24) over a game, as high as the draft draws it.
	SandboxHeight = 446
	// The pieces each side has taken, in a row: one's diameter, and how much
	// of it the next covers.
	CapturedPiece   = 20
	CapturedOverlap = 4
	MenuKeyIcon     = 22 // on the menu key at the lower left, ToolHeight across
	ResultCard      = 300
	// The seal of the result card (胜, 负, 和): its size, its character and
	// how much it leans, in degrees.
	ResultSeal     = 68
	ResultSealText = 40
	ResultSealTilt = -4
	// The new rank in the result of a rated game: its badge's width; and the
	// opacity of the card's lesser text.
	ResultBadge = 26
	ResultFaint = 0.7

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
	// A tool beside the board drawn as an ink circle (青溪石枰): the circle's
	// diameter and line.
	ToolRing     = 25
	ToolRingLine = 1.6

	SegmentedHeight = 36
	SegmentedInset  = 2
)

// How a page with a board is laid out for the window's size (product doc §19,
// the visual draft's 桌面窗口与横屏三栏): from MediumWidth on the portrait
// layout spreads; from WideWidth on, which holds a board WideBoard wide between
// two columns, a window has three columns.
const (
	MinWidth    = 360 // the narrowest window the pages are laid out for
	MediumWidth = 600
	WideWidth   = 1080
	WideBoard   = 512 // the most the board's place takes of a wide window, in a skin with a wide look
	// The board itself, of its place: the draft fits the phone's stone, 358 wide
	// with its board of 312.8, into the place.
	WideBoardPhone = 312.8 // that board's width on the phone
	WideBoardPart  = WideBoardPhone / 358
	WideStone      = 504.0 / 358 // that stone's height to its width
	WideGridRise   = 3.0         // how far that board's grid stands above the stone's middle, on the phone
	WideSide       = 304         // such a skin's side column, at most
	WideEdge       = 24          // around its columns and between them

	// Such a skin's wide window (the visual draft's 青溪石枰 · 横屏).
	WideTitle        = 21 // the game's name, and the chat's
	WidePlateHeight  = 114
	WidePlateRadius  = 18
	WidePlateFoot    = 37 // the rule over a plate's times, from its bottom
	WidePlateAvatar  = 50
	WidePlateName    = 21
	WidePlateWho     = 13
	WideTagWidth     = 22 // a side's tag on a plate
	WideTagHeight    = 24
	WideTagRadius    = 5
	WideTagText      = 15
	WideClock        = 22 // the large time on a plate
	WideStatus       = 26
	WideFoamX        = 162 // the light behind the status, half its width and height
	WideFoamY        = 128
	WideEnso         = 1.1 // the ink ring there, of the draft's
	WideAction       = 46  // a key of the action row
	WideActionRadius = 14
	WideActionLeft   = 11
	WidePanelRadius  = 24 // the chat's veil

	// The same skin from MediumWidth on, below WideWidth (the draft's 中屏):
	// smaller plates at the two ends, the game's name and status between.
	MidPlateWidth  = 204
	MidPlateHeight = 88
	MidPlateAvatar = 38
	MidPlateName   = 18
	MidClock       = 17
	MidTitle       = 17
	MidStatus      = 21
	SideColumn     = 260
	SideMax        = 340 // a side column grows up to this

	// Beside the board on the scene's stone, of the page's width: the draft's
	// board, 312.8 wide with its sides, in its page of 360.
	StoneMargin = (360 - 312.8) / 2 / 360
	SceneVeil   = 0.15 // of the scene's height, each veil

	// A wide window's scene (skin.Scene.Mist): the picture's top and bottom
	// show over the ground, each so high for the window's width, so strong,
	// and fading out over its last SceneFade toward the middle.
	SceneHills      = 0.278
	SceneWater      = 0.27
	SceneHillsAlpha = 0.48
	SceneWaterAlpha = 0.57
	SceneFade       = 0.28

	ModeSpacing = 4   // between the characters of a mode's name in 楷体
	PlateMax    = 210 // a plate's width from MediumWidth on
	BoardColumn = 720 // the most a page without the scene gives its board and controls
	SandboxMax  = 480
	SheetMax    = 480 // a sheet's width in a wide window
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
