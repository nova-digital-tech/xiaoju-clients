// Package skin holds how each skin looks, as data (client doc §7): the colours
// of everything on the game page. The core gives the id of the chosen skin; Of
// looks it up.
//
// Every colour comes from view/theme; here they are put together, with their
// opacity.
// The scene of 山亭夜弈 is a picture; the pictures of the other scene, the boards
// and the pieces join this data once the final ones exist, and until then those
// are drawn in code.
package skin

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/assets"
	"github.com/nova-digital-tech/xiaoju-clients/core/settings"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// Skin is the look of one skin. A part the skin does not have is zero, which
// is transparent and draws nothing.
type Skin struct {
	theme.SkinColors // 石青, the board's lines, the two sides' colours

	Scene Scene
	Table Table
	Side  Side
	Chat  Chat
	Board Board
	Hold  Hold

	Red, Black Piece
	Marks      Marks

	Plate, PlateTurn Plate // a player's, and that of the player to move
	Mine, Theirs     Label // the bubbles of the chat

	Tool, ToolOn Button // sandbox and the like, beside the board; On is pressed or open
	// ToolRing: the tools are ink circles around their icons, the label below
	// (青溪石枰), rather than keys with the label on them.
	ToolRing   bool
	Key, KeyOn Button // menu and chat, at the bottom
	Unread     Label  // the dot on the chat key; no text

	Overlay                    Overlay
	Primary, Secondary, Danger Button // in the overlays

	Menu ToolMenu
	// Seals are the colours of the result's seal: a win, a loss and a draw.
	Seals [3]s.Color
	Seal  s.Color // its character and inner frame
}

// ToolMenu is the column of tool keys that rises from the menu key (工具键菜单,
// visual spec 3).
type ToolMenu struct {
	Tray, TrayEdge s.Color
	Line           s.Color // along the tray's top, and between the groups of keys
	Key, KeyOff    Button  // a key, and one that cannot be used now
	Danger         s.Color // the icon and label of a key that ends the game
	Note           Label   // the grey tag of a key that cannot be used
}

// Scene is what lies behind everything.
type Scene struct {
	Picture *ui.Bitmap // drawn over Back, when the skin has one
	Back    ui.LinearGradient
	Mode    Label // the name of the mode, at the top
}

// Side is the panel of a wide window's side column, over the scene.
type Side struct {
	Face, Edge s.Color
	Text, Sub  s.Color // the game's status, and the line under it
}

// Chat is the chat in a wide window's right column, on the Side panel.
type Chat struct {
	Text, Sub          s.Color // the title and the messages' ink; the smaller notes
	Line               s.Color // the rule above the quick phrases
	Theirs             s.Color // the opponent's bubble; its ink is Text
	Mine, MineText     s.Color // the user's bubble
	Phrase, PhraseEdge s.Color // a quick phrase; its ink is Text
}

// Table is the table the board lies on.
type Table struct {
	Top       ui.LinearGradient
	Light     ui.RadialGradient // over Top
	Edge      s.Color
	Highlight s.Color // along the far edge
	Inlay     s.Color // the thin frame in the top, the clouds on the apron
	Apron     ui.LinearGradient
	Leg       ui.LinearGradient
	LegEdge   s.Color // the apron's too
}

// Board is the board without its lines, which are SkinColors.BoardLine.
type Board struct {
	Face        ui.LinearGradient
	Edge        s.Color
	Highlight   s.Color // along the edge the light falls on
	Side        ui.LinearGradient
	Frame       s.Color // the thin frame inside the edge
	Corner      s.Color // the metal corners
	CornerEdge  s.Color
	CornerLight s.Color
	LineLight   s.Color // the light along each line
	River       s.Color // 楚河漢界
	Coordinate  s.Color
	Shadow      s.Color
}

// Piece is a piece of one side.
type Piece struct {
	Thickness  float32 // of the radius: the side below the face
	Foot       float32 // of the radius: the dark foot of the side, 0 for none
	Side       s.Color // the thickness, below the rim
	SideEdge   s.Color // the foot of the thickness
	Rim        ui.LinearGradient
	RimEdge    s.Color
	Face       ui.RadialGradient
	HiddenFace ui.RadialGradient // of a piece of jieqi not yet turned
	FaceEdge   s.Color
	FaceDark   s.Color // inside the face's edge: the shade at the upper left
	FaceLight  s.Color // and the light at the lower right, which sink it
	Ring       s.Color // the rings around the character
	HiddenRing s.Color
	HiddenDot  s.Color // in the middle, in place of the character
	Text       s.Color
	TextLight  s.Color // the light below the character
	Shadow     s.BoxShadow
}

// Hold is how the piece selected is held over the board.
type Hold struct {
	Lift             float32
	Scale            float32
	ShadowX, ShadowY float32 // of the shadow that stays on the board
	Ring             float32 // the width of its ring, on the edge of its face
}

// Marks are drawn over the board and the pieces.
type Marks struct {
	Last       s.Color // the last move: the corners around its end, the ring at its start
	Selected   s.Color // the ring of the piece picked, and of those it can take
	Target     s.Color // the dot of a point it can go to
	TargetEdge s.Color
	Check      s.Color // the rings around a king in check
}

// Plate is a player's name plate.
type Plate struct {
	Face       ui.LinearGradient
	Edge       s.Color
	Glow       s.Color // around the plate
	Avatar     s.Color // the ring around the avatar
	AvatarEdge s.Color
	AvatarSize float32 // its diameter, with the ring
	AvatarRing float32 // how wide the ring is
	Halo       s.Color // around that ring
	Name       s.Color
	Rank       s.Color // a level in words
	Clock      Label
	Step       s.Color // the time for the move
	Stamp      Label   // 走
}

// Label is a small face with text.
type Label struct {
	Face ui.LinearGradient
	Edge s.Color
	Text s.Color
}

// Button is a button or a key.
type Button struct {
	Face  ui.LinearGradient
	Edge  s.Color
	Base  s.Color // the thickness, below
	Inner s.Color // the thin frame inside
	Ink   s.Color // text and icon
}

// Overlay is a sheet, a dialog or the result card over the game.
type Overlay struct {
	Scrim s.Color
	Faint s.Color // below the result card, which leaves the final board in sight
	Face  s.Color
	Edge  s.Color
	Text  s.Color
}

// Of gives the look of the skin with the id the core gives. An id without one,
// as before the first snapshot, gets the default's.
func Of(id string) *Skin {
	if k, ok := skins[id]; ok {
		return k
	}
	return skins[settings.DefaultSkin]
}

var skins = map[string]*Skin{
	settings.SkinPavilion: pavilion(),
	settings.SkinQingxi:   qingxi(),
}

var scenePavilion, sceneQingxi = scene(assets.ScenePavilion), scene(assets.SceneQingxi)

func scene(picture []byte) *ui.Bitmap {
	b, err := ui.DecodeBitmap(picture)
	if err != nil {
		panic(err) // an embedded file
	}
	return b
}

func flat(c s.Color) ui.LinearGradient { return ui.LinearGradient{From: c, To: c} }

// down goes from top to bottom, evenly through colours.
func down(colours ...s.Color) ui.LinearGradient {
	return ui.LinearGradient{Angle: 180, Stops: even(colours)}
}

func even(colours []s.Color) []ui.GradientStop {
	stops := make([]ui.GradientStop, len(colours))
	for i, c := range colours {
		stops[i] = ui.GradientStop{Color: c, At: float32(i) / float32(len(colours)-1)}
	}
	return stops
}

// lit is the face of a piece, lit from the upper left.
func lit(stops ...ui.GradientStop) ui.RadialGradient {
	return ui.RadialGradient{Center: ui.Point{X: 0.42, Y: 0.38}, Stops: stops}
}
