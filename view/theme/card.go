package theme

import "time"

// The avatar of a player's plate and the player card over a game (P18, P19),
// from the visual spec (3.16). Their colours are in the tokens.
const (
	PlateAvatarOut  = 1    // how far the frame reaches past the avatar's room in the plate
	PlateAvatarEdge = 1.5  // the width of both rings of the frame
	PlateAvatarIn   = 2.5  // from the outer edge to the inner ring
	PlateAvatarArc  = 1.75 // and to the middle of the light on it
	PlateAvatarDrop = 2    // the shadow below

	// The badge with an i at its lower right, on the plate of a player whose
	// card can be opened: how far from the avatar's middle, and its radius.
	PlateBadgeX, PlateBadgeY         = 18, 18
	PlateBadge                       = 8
	PlateBadgeLongX, PlateBadgeLongY = 15, 14
	PlateBadgeLong                   = 7

	// The player card (visual spec 3.16), in its own units: 274 wide as a card
	// of its own (C), as wide as the plate where it goes on from it (B).
	PlayerCardWidth      = 274
	PlayerCardHeight     = 118  // the record alone
	PlayerCardHeightKeys = 168  // with the keys under it
	PlayerCardName       = 30   // more, for the whole of a name the plate cuts
	PlayerCardMost       = 1.16 // how large C is shown at most
	PlayerCardEdge       = 8    // the least from it to the window's sides
	PlayerCardAway       = 9    // from the plate to C, which its arrow bridges
	PlayerCardJoin       = 1    // how far B reaches into the plate's edge
	PlayerCardJoined     = 13   // the height of B's square end at the plate
	PlayerCardArrow      = 8
	PlayerCardArrowEdge  = 18 // the arrow's middle from the card's sides, at least
	PlayerCardRadius     = 10
	PlayerCardRadiusLong = 15 // that of 海棠春晓
	PlayerCardKeyRadius  = 8
	PlayerCardClose      = 42 // the close key
	PlayerCardTitleTop   = 16
	PlayerCardHead       = 43 // the line under the title
	PlayerCardCountsTop  = 56
	PlayerCardColumns    = 12 // from its sides to the four counts
	PlayerCardKeysTop    = 111
	PlayerCardLongCount  = 4 // a count of more digits is written smaller

	// It comes in 205 ms and goes in 150: B out of the plate, C from its arrow.
	PlayerCardIn    = 205 * time.Millisecond
	PlayerCardOut   = 150 * time.Millisecond
	PlayerCardFrom  = 0.84
	PlayerCardStays = 0.999 // the panel's opacity as it leaves: it only waits for the card
	PlayerCardTo    = 0.86
)

// The text of the player card between the steps of the type scale.
var (
	PlayerCardTitle     = TextStyle{Family: Text14.Family, Size: 15, LineHeight: 20, Weight: 600}
	PlayerCardCount     = TextStyle{Family: FamilyVs, Size: 22, LineHeight: 26, Weight: 600}
	PlayerCardCountLong = TextStyle{Family: FamilyVs, Size: 14, LineHeight: 26, Weight: 600}
)
