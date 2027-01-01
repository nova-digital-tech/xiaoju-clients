package theme

import "github.com/egoist/mygo/style"

// The sizes of the game page around the board and of the controls it shares,
// from the visual spec (3.1, 3.4, 3.5) and the visual draft, at the width the
// pages are designed for. The Design System has no tokens for them, as for the
// board's.
const (
	PlateWidth  = 168 // of a plate beside the other, laid out at this size
	PlateHeight = 60
	TitleRow    = 24 // the name of the mode at the top
	TitleTag    = 90 // its tag at least

	// An avatar's diameter with its ring, and how wide the ring is.
	PlateAvatarShanting     = 55
	PlateAvatarRingShanting = 3.5
	// The wide plate of 海棠春晓, across the page or a side column.
	PlateRadiusLong     = 17
	PlateBaseLong       = 1 // the thickness seen below it
	PlateAvatarLong     = 42
	PlateAvatarRingLong = 3
	PlateNameLong       = 17
	PlateClockLong      = 21
	PlateNoteLong       = 11
	// 走 on it.
	PlateTurnWidth  = 34
	PlateTurnHeight = 22
	// The same in the panel of a wide window: the player over the clocks.
	PlateCardHeight = 118
	PlateCardRadius = 16
	PlateCardHead   = 68 // down to the line between the two
	PlateCardClock  = 20
	PlateCardStep   = 59 // the room of the move's time, at the right

	PlateHaloGap = 3 // between the ring and the halo of the player to move
	PlateHalo    = 1.6

	ToolHeight = 40
	// The sandbox on a game's board (P24): its strip under the board of an
	// upright window, the bar that the opponent moved, the plaque and the rows
	// of the trial moves in a wide one.
	TrialStripMost    = 196
	TrialStripRoom    = 112 // of the board's width, left to the captured pieces
	TrialStrip        = 30
	TrialStripLong    = 26 // on a Stacked skin
	TrialStripText    = 13 // at most: a fifteenth of the strip's width
	TrialStripLeast   = 10 // and at least, with the short form of the line
	TrialStripPad     = 6  // from the strip's sides to its line
	TrialNoticeWidth  = 184
	TrialNoticeHeight = 22
	TrialRadius       = 6
	TrialPlaqueWidth  = 162
	TrialPlaqueHeight = 43
	TrialRow          = 45
	TrialNumber       = 50
	TrialSide         = 69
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
	// resultPane, whose sizes for a layout are in view/page).
	ResultPlate = 162. / PlateWidth // a plate's part of its size
	// The seal (胜, 负, 和): its character, of its size (ResultSeals); how
	// much it leans, in degrees; and where its middle is, in columns and rows
	// of the view: at the board's lower right edge, lower when something
	// stands on the corner there.
	ResultSealText     = 0.52
	ResultSealTilt     = -4
	ResultSealCol      = 9.03
	ResultSealRow      = 8.87
	ResultSealRowLow   = 10.19
	ResultSealEdge     = 30 // from its middle to the edge of the page at least
	ResultKeyHeight    = 46 // the main key; the others are Normal buttons' 44
	ResultKey2Height   = 44
	ResultSealOverKeys = 0.62 // of its size, from its middle up from the keys under the enlarged board
	ResultProgress     = 5    // the height of the bar of the score in its rank
	ResultOrnament     = 88   // the line beside the result, at most
	ResultWash         = 0.56 // from where down the window the ground is calmed
	ResultWashFull     = 0.44 // and how far down that it is densest
	ResultKeyOff       = 0.55 // the opacity of a key that cannot be used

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
	KeyInset      = 2 // the same of 山亭夜弈's square ones
	KeyLongBase   = 1
	ToolSmall     = 28 // the sandbox's, drawn in the middle of its ToolKey
	ToolSmallHigh = 30
	ToolSmallIcon = 16
	ToolRadius    = 5
	OverlayRadius = 12 // of the buttons on its panels
	OverlayEdge   = 1.6
	CardRadius    = 18 // its panels in a wide window

	// The pieces taken, from the board's edge, and what the user's leave to
	// the tools at the row's other end.
	CapturedLeft  = 3
	CapturedTools = 72

	SegmentedHeight = 36
	SegmentedInset  = 2
)

// How a page with a board is laid out for the window's size (product doc
// §15.1.1, the layout spec): from MediumWidth on upright with more room; a
// window wider than high and at least WideLeastWidth by WideLeastHeight has
// three columns.
const (
	MinWidth        = 320 // the narrowest window the pages are laid out for
	MediumWidth     = 600
	WideLeastWidth  = 1088
	WideLeastHeight = 680
	WideWidth       = 1280 // the draft's wide window
	WideHeight      = 800
	SideKey         = 44  // 退出棋局 and the settings at its top: what takes a press,
	SideKeyRing     = 30  // and the ring drawn
	PanelWidth      = 292 // the panels at both sides, before they grow with the window
	PanelHeight     = 636
	StatusRule      = 55  // the short lines beside the status
	SheetMax        = 480 // a sheet's width in a wide window
	SheetEdge       = 10  // from a sheet to the window's edges, the keyboard's too
	SheetInset      = 16  // inside it
	SheetTop        = 49  // from its top to the line under the title
	SheetBar        = 8   // from its top to the bar at its middle
	SheetClose      = 26
	ImportBoard     = 306 // the board of the game to import, where the window has the height
	ImportLow       = 320 // a height too low for that board
	PasteBoard      = 322 // that of the position to set up
)

// The chat (P35), from the visual draft.
const (
	ChatBubbleHeight = 24 // a message at the board's corner on its sender's side
	ChatBubbleChars  = 9  // a longer message is cut there; the chat has it in full
	ChatBubbleTools  = 52 // from the board's edge to the user's, clear of the tools
	ChatMessage      = 30 // a message in the chat
	ChatList         = 168
	ChatHead         = 42 // the title's row in the chat of a wide window
	ChatKeyRadius    = 7  // of a quick phrase, the field and the send key there
	ChatEntry        = 64
	ChatSendWidth    = 68
	ChatSendHeight   = 36
	ChatUnreadDot    = 9
	ChatCount        = 50  // the width of the 0/50 count
	ChatRefused      = 0.6 // the opacity of a text that was not sent
)

// ResultSeals are the sizes of the result's seal in a phone's window, a wider
// upright one and a wide one: the draft's 47, 55 and 68, over the 0.76 of its
// box that the seal fills.
var ResultSeals = [3]float32{62, 72, 89}

// StatusPanel is the game's status in the left panel of 海棠春晓.
var StatusPanel = TextStyle{Family: Text14.Family, Size: 15, LineHeight: 22, Weight: 600}

// The shade over the scene of a finished game in 山亭夜弈, from the visual
// draft's resultPane; the Design System has no tokens for it.
var (
	ResultShadeTop    = style.Hex("#091d1d").Alpha(0.38)
	ResultShadeMid    = style.Hex("#102023").Alpha(0.04)
	ResultShadeBottom = style.Hex("#100e0b").Alpha(0.8)
)
