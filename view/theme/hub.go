package theme

// The cards that choose a way to play on the pages of xiangqi and jieqi
// (对战模式卡 D; Design System, HubPage and ModeCard). What grows with the
// page grows with q, how far its height is from 548 to 840.
const (
	HubLow        = 548 // the page's height at which q is 0
	HubGrow       = 292 // and over how much it comes to 1
	HubGap        = 10  // between cards, and 7 more at q = 1
	HubGapUp      = 7
	HubFirst      = 72  // the first card's top is this and a gap under the page's top
	HubCard       = 101 // a card's height on the page of xiangqi, and 43 more
	HubCardUp     = 43
	HubPair       = 111 // on the page of jieqi, which has two, and 58 more
	HubPairUp     = 58
	HubTitle      = 19 // the title's size, one more from q = 0.5
	HubSmall      = 12 // the two lines under it in a page narrower than HubWide
	HubLarge      = 13
	HubWide       = 360
	HubLabel      = 15 // the base line of 选择对战模式 over the first card's top
	HubRule       = 22 // the rule before it
	HubLabelSpace = 2  // between its letters

	ModeRadius  = 10
	ModeFlat    = 0.42 // of the width: the ground is the paper's colour so far, then turns to the card's own
	ModeText    = 0.07 // of the width: where the text starts
	ModeArt     = 0.55 // of the width: the picture, at the right
	ModeArtFade = 0.36 // of the picture's width: it comes out of nothing over this much
	// Where the words are longer than the design's the picture starts further
	// right: a line may lie on this much of its fade, and this much of the
	// card's width is the picture's at least.
	ModeArtUnder   = 0.4
	ModeArtLeast   = 0.3
	ModeTailGap    = 0.27 // of the size: between the third line and its tail, a space
	ModeArrow      = 10   // the disc's radius
	ModeArrowRight = 23   // from its middle to the card's right edge
	ModeArrowHalf  = 4    // the arrow is two wide and twice this high
	ModeArrowIn    = 2    // and this far each side of the disc's middle
	ModeArrowLine  = 1.6
	ModeTextEnd    = 46 // the text keeps this far from the right edge, clear of the arrow
	// The base lines of the three lines from the card's middle: 15 over it,
	// 9 and 30 under it.
	ModeTitleUp  = 15
	ModeNoteDown = 9
	ModeSumDown  = 30
	// How far under its base line the foot of a line's box is, in sizes, the
	// box 1.4 sizes high: 宋体 sits lower in its box than 黑体.
	ModeLine     = 1.4
	ModeSongFoot = 0.27
	ModeHeiFoot  = 0.34
)
