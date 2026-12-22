package theme

import "github.com/egoist/mygo/style"

// The sizes of the game page around the board and of the controls it shares,
// from the visual spec (3.1, 3.4, 3.5) and the visual draft, at the width the
// pages are designed for. The Design System has no tokens for them, as for the
// board's.
const (
	PlateHeight = 60

	// An avatar's diameter with its ring, and how wide the ring is.
	PlateAvatarShanting     = 55
	PlateAvatarRingShanting = 4.5
	PlateAvatarQingxi       = 42
	PlateAvatarRingQingxi   = 2.2
	PlateAvatarRingTurn     = 3.2 // in 青溪石枰, of the player to move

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

// A wide window's scene in 青溪石枰 (skin.Scene.Mist): the ground's colours,
// and the picture's top and bottom over it, each SceneHills and SceneWater of
// the window's height, at SceneHillsAlpha and SceneWaterAlpha, fading out over
// its last SceneFade toward the middle.
// shortcut: these colours are on trial and not yet in the Design System; move
// them to tokens.json once the visual spec takes them.
var (
	QingxiWideMistTop    = style.Hex("#e6ebe1")
	QingxiWideMistMid    = style.Hex("#f2efe2")
	QingxiWideMistBottom = style.Hex("#bfd4c8")
	Untinted             = style.Hex("#ffffff") // a picture's tint that keeps its colours
)

const (
	// The stone of 青溪石枰's picture, about a board in a wide window: it
	// takes at most StonePlace of the width, is StoneAspect as high as wide,
	// and the board is StoneBoard of its width.
	StonePlace  = 512
	StoneAspect = 504.0 / 358
	StoneBoard  = 312.8 / 358
	// how far the board's grid stands above the stone's middle, where the
	// stone is 358 wide
	StoneGridRise = 3.0

	SceneHills      = 0.278
	SceneWater      = 0.27
	SceneHillsAlpha = 0.48
	SceneWaterAlpha = 0.57
	SceneFade       = 0.28
)
