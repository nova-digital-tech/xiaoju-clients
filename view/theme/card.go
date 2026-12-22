package theme

// The avatar of a player's plate and the player card over a game (P18, P19),
// from the visual spec (3.16). Their colours are in the tokens.
const (
	PlateAvatarOut  = 1    // how far the frame reaches past the avatar's room in the plate
	PlateAvatarEdge = 1.5  // the width of both rings of the frame
	PlateAvatarIn   = 2.5  // from the outer edge to the inner ring
	PlateAvatarArc  = 1.75 // and to the middle of the light on it
	PlateAvatarDrop = 2    // the shadow below
	PlateAvatarHint = 0.12 // the light over it under a pointer
	PlateAvatarDown = 0.96 // its size while pressed

	// The badge with an i at its lower right, on the plate of a player whose
	// card can be opened: how far from the avatar's middle, and its radius.
	PlateBadgeX, PlateBadgeY         = 18, 18
	PlateBadge                       = 8
	PlateBadgeLongX, PlateBadgeLongY = 15, 14
	PlateBadgeLong                   = 7

	// The plates of the wide panel while a card is open between them.
	PlateTight       = 70
	PlateTightClock  = 19
	PlateTightStep   = 16
	PlateTightClocks = 95 // the width of the times with their labels
	PlateTightTurn   = 20
	PlateTightRow    = 21
	PanelPlateTight  = 12  // the room over the first plate then
	PanelCard        = 322 // and between the two

	PlayerCardWidth     = 288
	PlayerCardWide      = 244 // in a wide window's left column
	PlayerCardWideLong  = 260 // that of 海棠春晓
	PlayerCardEdge      = 10  // the least from it to the window's edges
	PlayerCardTop       = 24  // down to the avatar
	PlayerCardInset     = 20
	PlayerCardColumns   = 13 // from its sides to the four counts
	PlayerCardFrame     = 80 // the avatar with its frame, and in a low window
	PlayerCardFrameLow  = 56
	PlayerCardRim       = 4 // the frame's width
	PlayerCardName      = 28
	PlayerCardRank      = 30
	PlayerCardRule      = 8
	PlayerCardCounts    = 43
	PlayerCardCountRule = 31
	PlayerCardFoot      = 18
	PlayerCardGap       = 19 // over the keys, and in the wide panel of 海棠春晓
	PlayerCardGapLong   = 6
	PlayerCardClose     = 12.5 // the radius of the ring of the close key
	PlayerCardLow       = 340  // a window with less height for it is a low one
	PlayerCardLowWide   = 772  // the same for the wide panel of 海棠春晓
	PlayerCardBadge     = 28
	PlayerCardLongCount = 4 // a count of more digits is written smaller

	PlayerCardRadius           = 12
	PlayerCardRadiusLong       = 16 // those of 海棠春晓
	PlayerCardInnerInset       = 4  // the inner line's corner is this much less
	PlayerCardButtonRadius     = 7
	PlayerCardButtonRadiusLong = 11
)

// The text of the player card between the steps of the type scale.
var (
	PlayerCardNameText  = TextStyle{Family: Text14.Family, Size: 22, LineHeight: PlayerCardName, Weight: 600}
	PlayerCardRankText  = TextStyle{Family: Text14.Family, Size: 14, LineHeight: 22, Weight: 600}
	PlayerCardCount     = TextStyle{Family: FamilyVs, Size: 22, LineHeight: 26, Weight: 600}
	PlayerCardCountLong = TextStyle{Family: FamilyVs, Size: 14, LineHeight: 26, Weight: 600}
)
