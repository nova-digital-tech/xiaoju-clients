package theme

// The sizes of the list row, the switch, the choice card, the menu and the
// account's framed avatar (visual spec 3.2, 3.3 and 3.12), in DIPs of a window
// 360 wide. Where the spec gives none they are those of the visual draft, which
// has no menu: its are our own.
const (
	RowHeight = 52
	RowIcon   = 22
	RowArrow  = 16
	RowLine   = 1  // below the row
	RowBase   = 30 // the round base of a log-in method's icon

	SwitchWidth = 180

	ChoiceHeight         = 85
	ChoiceInset          = 11 // from the card's edge to the picture
	ChoiceBorder         = 1
	ChoiceBorderSelected = 1.6
	ChoicePictureOff     = 0.4 // the opacity of a disabled card's picture

	// The small board on a skin's card: the top of the board, in the skin.
	SkinPreviewWidth  = 120
	SkinPreviewHeight = 65
	SkinPreviewBoard  = 150 // the height the whole board is laid out in, of which the top shows
	SkinPreviewRise   = 12  // how far that rises above the preview

	MenuMinWidth = 240
	MenuBorder   = 1
	MenuRise     = 8 // how far above its place the menu starts as it opens

	AccountAvatar      = 38 // the picture's diameter, on the home page and in its menu
	AccountFrame       = 3  // the wooden ring around it
	AccountFrameBorder = 1
)

// The rows of the records page (P26) and their result seal (visual spec 3.2,
// 结果印), and the rows of the saved games page (P28), as the visual draft
// draws them.
const (
	RecordSeal      = 26
	RecordSealText  = 15
	RecordSealInset = 2.5 // from the seal's edge to its light inner frame
	RecordSealTilt  = -4  // degrees

	SavedRowHeight = 64 // a row of the saved games page (P28)
	SavedMonth     = 32 // the line of a month, and the bar before it
	SavedMonthBar  = 3
	SavedMonthMark = 12
	SavedBook      = 26 // the book's width and height, and from it to the name
	SavedBookHigh  = 32
	SavedBookGap   = 10
	SavedCheck     = 20 // the circle of a row to choose, and from it to what follows
	SavedCheckGap  = 15
	SavedCheckEdge = 1.3
	SavedPick      = 10 // how far the face of a row chosen reaches past it, and its inset
	SavedPickInset = 2
	SavedKey       = 44 // the least of what takes a press
	SavedSearch    = 36 // the height of the search field
	SavedMenu      = 170
	SavedMenuRow   = 46
	SavedMenuIcon  = 18
	SavedMenuEdge  = 10 // from the menu to the window's edge
	SavedFact      = 40 // a line of the panels that confirm
	SavedFile      = 66 // the panel over the games of a file
	SavedEmptyKey  = 244
	SavedFootEdge  = 18 // from the bar's key to the window's edges
)
