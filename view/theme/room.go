package theme

// The sizes of the friend room (P16), from the visual draft at a window 360
// wide. The Design System has no tokens for them.
const (
	RoomTagHeight  = 26  // the line of the room's rules, when it is one line
	RoomSeatWidth  = 150 // a seat card, at most: two share the width with RoomVs
	RoomSeatHeight = 178
	RoomVs         = 48 // the room of VS between the seats
	RoomEmptySeat  = 42 // the ring of the seat nobody has taken
	RoomKey        = 44 // a key at the foot of the page
	RoomBar        = 44 // the header over the page: the draft's heights are the whole window's
	RoomStampW     = 52 // the 已准备 stamp
	RoomStampH     = 24
	RoomStampTilt  = -6 // degrees
	// Letter spacing: of 房间号 above the number, of the number, of 已准备.
	RoomLabelTracking = 4
	RoomCodeTracking  = 5
	RoomStampTracking = 2
)

// The spaces of the room page down its height, as the draft has them and the
// least each is pressed to when a window is too low for the texts of a language.
// The draft's own page is the first of each pair at every height it is drawn for.
var (
	RoomTagGap   = [2]float32{18, 6}  // under the plaque
	RoomSeatGap  = [2]float32{20, 8}  // under the rules
	RoomSayGap   = [2]float32{20, 6}  // over the saying, in the lowest window
	RoomFootGap  = [2]float32{12, 4}  // over the keys
	RoomKeyGap   = [2]float32{14, 8}  // between two keys
	RoomEndGap   = [2]float32{16, 10} // under the keys
	RoomSeatHead = [2]float32{24, 14} // a seat's padding at the top
	RoomSeatFoot = [2]float32{16, 10} // and at the bottom
)

const (
	RoomTopLeast = 2    // under the header, in the lowest window: the plaque is then at 46
	RoomTopFrom  = 648  // the height at which the draft has RoomTopAt under the header
	RoomTopAt    = 26   // (the plaque at 70)
	RoomTopRise  = 0.38 // and how much of any more height goes there
	RoomSayRise  = 30   // more over the saying, come in over RoomSayOver of height
	RoomSayOver  = 100
)

// Wi-Fi play, plain until it is designed.
const (
	NearbyAvatar = 44  // of a host in the list of nearby rooms
	QRSize       = 200 // the QR code of a room
	QRModule     = 16  // pixels of one of its modules in the picture, which is scaled down
	ScanHeight   = 280 // the camera's picture, at least
)
