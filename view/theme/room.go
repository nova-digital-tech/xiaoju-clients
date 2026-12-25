package theme

// The sizes of the friend room (P16), from the visual draft at a window 360
// wide. The Design System has no tokens for them.
const (
	RoomTagHeight  = 26  // the line of the room's rules
	RoomSeatWidth  = 130 // a seat card
	RoomSeatHeight = 178
	RoomStampW     = 52 // the 已准备 stamp
	RoomStampH     = 24
	RoomStampTilt  = -6 // degrees
	// Letter spacing: of 房间号 above the number, of the number, of 已准备.
	RoomLabelTracking = 4
	RoomCodeTracking  = 5
	RoomStampTracking = 2
)

// Wi-Fi play, plain until it is designed.
const (
	NearbyAvatar = 44  // of a host in the list of nearby rooms
	QRSize       = 200 // the QR code of a room
	QRModule     = 16  // pixels of one of its modules in the picture, which is scaled down
	ScanHeight   = 280 // the camera's picture, at least
)
