package theme

// The sizes of the entry tickets (入口票据卡, visual spec 3.2) on the home page
// and the pages of xiangqi and jieqi, and of the short rules around a
// section's title and the proverb, from the visual draft at a window 360 wide.
// The Design System has no tokens for them.
const (
	TicketBorder = 1
	TicketTop    = 92  // a ticket's part above its dashed line
	TicketTopRow = 120 // the same, of a ticket with a line of rank and score
	TicketStub   = 36
	TicketNotch  = 8  // the radius of the cuts at the ends of the dashed line
	TicketInset  = 14 // from the ticket's sides to the dashed line
	TicketDash   = 4  // a dash of the line, and the gap after it

	// The place of the rank badge on the rated ticket, dashed while empty.
	TicketMark        = 60
	TicketMarkDash    = 4
	TicketMarkGap     = 3
	TicketMarkOpacity = 0.6 // of the dashed line
	// The disc of a ticket's icon mark (好友对战's tickets) and its line icon.
	TicketIconDisc = 56
	TicketIcon     = 22
	// How much the game's small seal (象, 揭) leans, in degrees.
	SealTilt = -4

	SectionRule = 20 // the line before a section's title (对 弈, 练 习)
	ProverbRule = 34 // the lines at either side of the proverb
	// ProverbTracking is the letter spacing of the proverb (the draft's 3).
	ProverbTracking = 3
	RuleWidth       = 1
)
