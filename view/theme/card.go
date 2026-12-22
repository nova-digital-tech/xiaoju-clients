package theme

import s "github.com/egoist/mygo/style"

// The avatar of a player's plate and the player card over a game (P18, P19),
// from the visual draft. The Design System has no tokens for them yet; their
// colours move to tokens.json once it does.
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
)

// The text of the player card between the steps of the type scale.
var (
	PlayerCardNameText  = TextStyle{Family: Text14.Family, Size: 22, LineHeight: PlayerCardName, Weight: 600}
	PlayerCardRankText  = TextStyle{Family: Text14.Family, Size: 14, LineHeight: 22, Weight: 600}
	PlayerCardCount     = TextStyle{Family: FamilyVs, Size: 22, LineHeight: 26, Weight: 600}
	PlayerCardCountLong = TextStyle{Family: FamilyVs, Size: 14, LineHeight: 26, Weight: 600}
)

// ShadowPlayerCard lies under the player card.
var ShadowPlayerCard = s.BoxShadow{Y: 7, Blur: 16, Color: s.Hex("#06151466")}

// PlateAvatarColors are a skin's colours of the avatar on a plate.
type PlateAvatarColors struct {
	Face, Edge, Inner, Light, Shadow s.Color
	Badge, BadgeEdge, BadgeInk       s.Color
}

var (
	PlateAvatarShantingColors = PlateAvatarColors{
		Face: s.Hex("#5a4025"), Edge: s.Hex("#f3d58e"), Inner: s.Hex("#d1a563"), Light: s.Hex("#fff2be"), Shadow: s.Hex("#101b1e52"),
		Badge: s.Hex("#123634"), BadgeEdge: s.Hex("#f6d383"), BadgeInk: s.Hex("#ffe6a3"),
	}
	PlateAvatarChunxiaoColors = PlateAvatarColors{
		Face: s.Hex("#fafff8"), Edge: s.Hex("#267270"), Inner: s.Hex("#7bb4a9"), Light: s.Hex("#f9ffff"), Shadow: s.Hex("#101b1e52"),
		Badge: s.Hex("#fffef4"), BadgeEdge: s.Hex("#317775"), BadgeInk: s.Hex("#17605d"),
	}
)

// PlayerCardColors are a skin's colours of the player card. Branch, Leaf,
// Petal and PetalLight are the crab apple beside the avatar; a skin without
// them has frets there, in the colour of Edge.
type PlayerCardColors struct {
	Scrim                             s.Color
	From, To, Edge, Inner             s.Color // the face, and its two lines
	Text, Sub, Rank, Line             s.Color
	Won, Drawn, Lost                  s.Color
	Frame, Ring, Close                s.Color // behind and around the avatar; the close key's ring
	Mute, MuteEdge                    s.Color
	Report, ReportEdge, ReportInk     s.Color
	Branch, Leaf, Petal, PetalLight   s.Color
	Eye                               s.Color
	Radius, ButtonRadius, InnerRadius float32
}

var (
	PlayerCardShanting = PlayerCardColors{
		Scrim: s.Hex("#05121188"),
		From:  s.Hex("#23413e"), To: s.Hex("#102423"), Edge: s.Hex("#d6b278"), Inner: s.Hex("#978864"),
		Text: s.Hex("#fff0d1"), Sub: s.Hex("#bacec0"), Rank: s.Hex("#f7d18c"), Line: s.Hex("#6a7058"),
		Won: s.Hex("#ffab94"), Drawn: s.Hex("#90d6c5"), Lost: s.Hex("#bacec0"),
		Frame: s.Hex("#152723"), Ring: s.Hex("#efcf91"), Close: s.Hex("#889e8f"),
		Mute: s.Hex("#233e3a"), MuteEdge: s.Hex("#819a89"),
		Report: s.Hex("#372e2a"), ReportEdge: s.Hex("#986258"), ReportInk: s.Hex("#ffb09b"),
		Radius: 12, InnerRadius: 8, ButtonRadius: 7,
	}
	PlayerCardChunxiao = PlayerCardColors{
		Scrim: s.Hex("#183c3d63"),
		From:  s.Hex("#fffdf6"), To: s.Hex("#fcf9ec"), Edge: s.Hex("#8dbbb4"), Inner: s.Hex("#d6e6d8"),
		Text: s.Hex("#214a4c"), Sub: s.Hex("#547774"), Rank: s.Hex("#a73754"), Line: s.Hex("#bcd6cb"),
		Won: s.Hex("#b0334b"), Drawn: s.Hex("#267970"), Lost: s.Hex("#547774"),
		Frame: s.Hex("#f2edd8"), Ring: s.Hex("#83b6af"), Close: s.Hex("#afcfc3"),
		Mute: s.Hex("#edf6ef"), MuteEdge: s.Hex("#8dbbb4"),
		Report: s.Hex("#fff7f0"), ReportEdge: s.Hex("#dfaaa4"), ReportInk: s.Hex("#a93650"),
		Branch: s.Hex("#bc9676"), Leaf: s.Hex("#91bab0"), Petal: s.Hex("#dc8994"), PetalLight: s.Hex("#ebb4a7"), Eye: s.Hex("#ffcf80"),
		Radius: 16, InnerRadius: 12, ButtonRadius: 11,
	}
)
