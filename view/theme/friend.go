package theme

// The sizes of the guide, of the profile this device keeps, and of the pages of
// playing with a friend (P01, P02, P13, P15) that do not follow the window, from
// the visual draft. Those that do are in view/page.
const (
	SceneWidth     = 360 // the box the two scenes are drawn in
	SceneHeight    = 204
	GuideScene     = 96 // the least height of the guide's
	FootHills      = 165
	FootHillsLeast = 30 // with less room there are none

	PickRing  = 5   // from an avatar to choose to the outside of its ring
	PickGap   = 108 // between the middles of two, at most
	PickCheck = 22

	FriendsSceneRadius  = 13
	FriendsSwitchHeight = 48 // the height of 在线对战 / Wi-Fi 对战
	FriendsSwitchInset  = 10 // from the scene's sides and bottom
	FriendsSwitchPad    = 3
	FriendsCardRadius   = 12
	FriendsRowInset     = 15
	FriendsOff          = 0.52 // the opacity of a way that cannot be taken now

	NearbyRow    = 76
	NearbyFrame  = 3.5
	NearbyTaken  = 0.55 // the opacity of the host of a room that cannot be joined
	StateDisc    = 68   // the disc of an empty or refused state, and the ring in it
	StateRing    = 58
	StateIcon    = 28
	StateButton  = 180
	WifiMark     = 32 // the disc before a Wi-Fi room's state
	WifiMarkIcon = 18
)
