package theme

import "github.com/egoist/mygo/style"

// The sizes of matching and of the room pages (一亭候友), from the visual
// draft at a window 360 wide: heights are from the top of the page, its header
// included. The Design System has no tokens for them.
const (
	RoomBar = 44 // the header over the page

	// The pavilion, drawn in a box of PavilionBox around its middle.
	PavilionBoxW    = 370
	PavilionBoxH    = 290
	PavilionOvalW   = 183 // the half axes of the oval it is cut to
	PavilionOvalH   = 139
	PavilionInk     = 0.56 // of the whole drawing: paper at 60% as a mask
	PavilionFade    = 0.15 // of the oval's height, at its top and its bottom
	PavilionMost    = 1.19 // the largest it is drawn
	PavilionMist    = 0.68 // the mist's share, PavilionMistLow in the middle of its way
	PavilionMistLow = 0.48
	PavilionMistWay = 14 // how far it drifts

	MatchCaption   = 62  // the line of the game and the mode, its middle
	MatchPlate     = 314 // what the page holds besides the pavilion
	MatchPavilionH = 267
	MatchFoot      = 66  // the key at the foot, from the end of the page
	MatchVerse     = 37  // the saying over it
	MatchBotW      = 140 // 改为人机对战
	MatchBotH      = 34  // around its line; 36 reaches into the line above where the system's font sets lines lower (Android, Linux)
	MatchAvatar    = 26  // the radius of an avatar on 匹配成功, at most
	MatchAvatarGap = 148
	MatchSeal      = 10 // the radius of the seal of a side
	MatchRing      = 3  // the paper around an avatar

	RoomPlateTop    = 47 // the room number
	RoomPlateHeight = 54
	RoomCopyW       = 56
	RoomRuleOnline  = 118 // the line of the rules, its baseline
	RoomRuleWifi    = 64
	RoomVerse       = 154 // the saying, from the end of the page
	RoomPavilionH   = 232
	RoomInvite      = 118 // the second key, from the end of the page
	RoomKeyTop      = 60  // the main key
	RoomWaitHost    = 88  // 等待房主开始, and the host's 等待好友准备
	// The host's 解散房间 in the header starts this much left of the page's
	// margin. The title keeps RoomDissolveRoom free from there on both sides:
	// the key's icon and words in Chinese, though not the last of its 94, which
	// the longest title in Latin letters needs in a window 320 wide.
	RoomDissolveLeft = 8
	RoomDissolveRoom = 88
	RoomTitleSide    = 72
	RoomAvatar       = 23 // a seated player's avatar, its radius; RoomAvatarSmall in a low window
	RoomAvatarSmall  = 19
	RoomLow          = 600 // a window lower than this is a low one

	VerseRule     = 136 // the saying's rules, from the middle of the page
	VerseTracking = 3
	// A saying in Latin letters: closer set, and no wider than the page
	// between its margins, by a smaller size where it must.
	VerseTrackingLatin = 0.3
	VerseLeast         = 11 // the smallest a saying is set
	VerseRuleLeast     = 12 // a rule shorter than this is left out
	// The room number makes room for a longer label and button: first by its
	// spacing, then by its size, down to this.
	RoomCodeLeast = 22
	// The room number's letter spacing, and in a window under RoomLow high.
	RoomCodeTracking      = 4
	RoomCodeTrackingSmall = 2
	// A seat's texts, the nickname over the role: they begin RoomSeatText
	// right of the avatar; this account's, on the left, end RoomSeatEnd short
	// of the page's middle, the other's at the page's margin.
	RoomSeatText = 13
	RoomSeatEnd  = 6
	RoleLeast    = 10 // the smallest a seat's role and state are set; wider still, the state shows alone
)

// The settings of a room and the ways into one (Design System, RoomForm and
// DigitInput), at a page 548 high and at one 840 high or more.
const (
	RoomCardRadius = 10
	RoomEditRow    = 48  // a line of the card in the panel that changes a room
	RoomNext       = 14  // the arrow of a line that opens a panel
	RoomBoardLeast = 276 // the handicap board on the page is this wide at least; with less room it is in a panel
	RoomBoardGap   = 20  // between the board and the key that creates the room, at least
	HandicapOver   = 66  // the title and the hint over a handicap board, down to the board's top
	FootKey        = 44  // the main key at the foot of a page or a panel
	PasswordCells  = 248 // the four cells of a password
	JoinCells      = 65  // from the cells of a room number to the key that joins
	JoinSceneLeast = 60  // with less room than this the pavilion is left out
	JoinPasteLeast = 240 // under the header; with less the key that pastes is left out, and then the hint
	JoinHintLeast  = 185
)

// Wi-Fi play.
const (
	NearbyAvatar = 38  // of a host in the list of nearby rooms, in a ring NearbyFrame wide
	QRSize       = 200 // the QR code of a room
	QRModule     = 16  // pixels of one of its modules in the picture, which is scaled down
	ScanHeight   = 280 // the camera's picture, at least
)

// The text styles of matching that the type scale has no step for.
var (
	MatchClock = TextStyle{Family: FamilySong, Size: 28, LineHeight: 36, Weight: 500} // the time waited
	VerseSmall = TextStyle{Family: FamilyKai, Size: 14, LineHeight: 22, Weight: 400}  // the saying in a low window
	// The saying in Latin letters, which the 楷 font does not have: the serif of the titles.
	VerseLatin      = TextStyle{Family: FamilySong, Size: 15, LineHeight: 24, Weight: 400}
	VerseLatinSmall = TextStyle{Family: FamilySong, Size: 13, LineHeight: 22, Weight: 400}
)

// The colours of the pavilion's drawing, which no other drawing uses.
var (
	PavilionSun     = style.Hex("#e6a078")
	PavilionRidges  = [3]style.Color{style.Hex("#d8d9c6"), style.Hex("#adbdb0"), style.Hex("#81988b")}
	PavilionWater   = style.Hex("#e4e6d7")
	PavilionRipple  = style.Hex("#94a795")
	PavilionBank    = style.Hex("#566e61")
	PavilionNeedles = [2]style.Color{style.Hex("#304e43"), style.Hex("#526953")}
	PavilionBase    = style.Hex("#473e31")
	PavilionPillar  = style.Hex("#634636")
	PavilionRoof    = [2]style.Color{style.Hex("#324c45"), style.Hex("#617269")}
	PavilionTile    = style.Hex("#b2ac86")
	PavilionEave    = style.Hex("#c0a16b")
	PavilionString  = style.Hex("#ae3926")
	PavilionLantern = style.Hex("#b65438")
	PavilionTable   = style.Hex("#523d2a")
	PavilionPlayers = [2]style.Color{style.Hex("#293f3b"), style.Hex("#9d3c29")}
	PavilionReeds   = style.Hex("#d1d3ae")
)
