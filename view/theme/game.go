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

// ResultSeals are the sizes of the result's seal in a phone's window, a wider
// upright one and a wide one: the draft's 47, 55 and 68, over the 0.76 of its
// box that the seal fills.
var ResultSeals = [3]float32{62, 72, 89}

// The result of a finished game over each skin's scene.
// shortcut: these colours are the visual draft's and not yet in the Design
// System; move them to tokens.json once it takes them.
var (
	ResultShantingWash     = style.Hex("#211e18")
	ResultShantingText     = style.Hex("#fff3d5")
	ResultShantingSub      = style.Hex("#e8dabe")
	ResultShantingAccent   = style.Hex("#ebce91")
	ResultShantingEdge     = style.Hex("#bd985b")
	ResultShantingTrack    = style.Hex("#625438")
	ResultShantingBar      = style.Hex("#e9c87e")
	ResultShantingSilkTop  = style.Hex("#fdf9ec")
	ResultShantingSilk     = style.Hex("#ecd19a")
	ResultShantingSilkInk  = style.Hex("#1e322a")
	ResultShantingKey      = style.Hex("#243d37")
	ResultShantingKeyEdge  = style.Hex("#b5935a")
	ResultQingxiWash       = style.Hex("#fcfbf2")
	ResultQingxiText       = style.Hex("#183e37")
	ResultQingxiSub        = style.Hex("#455f56")
	ResultQingxiAccent     = style.Hex("#a23823")
	ResultQingxiEdge       = style.Hex("#95b5a9")
	ResultQingxiTrack      = style.Hex("#dbe3d9")
	ResultQingxiBar        = style.Hex("#35796d")
	ResultQingxiPrimary    = style.Hex("#225c54")
	ResultQingxiPrimaryInk = style.Hex("#fbf8ed")
	ResultQingxiKey        = style.Hex("#faf7eb")
	ResultQingxiKeyEdge    = style.Hex("#c4c8b6")
	ResultDanger           = style.Hex("#fff1e7") // 退出, in both skins
	ResultDangerEdge       = style.Hex("#ca7561")
	ResultDangerInk        = style.Hex("#a42b1d")
)
