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
	"bytes"
	"image"
	"image/draw"
	"image/jpeg"
	"sync"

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
	// Page is the ground of a page with a board but without the scene (the
	// replay, a saved game, the editor), the scene's picture showing at its
	// top and bottom; unset for the app's own ground.
	Page s.Color
	// Wide is the look of a wide window's side columns, in a skin that has
	// one of its own; nil for the panels of Side.
	Wide *Wide
	// OnStone is the skin with its board bare, lying on the stone of the
	// scene's picture (Scene.Grid); nil when the scene has no stone.
	OnStone *Skin

	Red, Black Piece
	Marks      Marks

	Plate, PlateTurn Plate // a player's, and that of the player to move
	// PlateRed is the red player's plate in a skin whose plates tell the
	// sides apart, not the turn: Plate is the black player's then.
	PlateRed *Plate
	// Status is the strip under the plates that says whose move it is, and
	// for a moment each new message; a skin without one hangs the messages
	// under the plates as bubbles.
	Status       Label
	Mine, Theirs Label // the bubbles of the chat

	Tool, ToolOn Button // sandbox and the like, beside the board; On is pressed or open
	// ToolRing: the tools are ink circles around their icons, the label below
	// (青溪石枰), rather than keys with the label on them.
	ToolRing   bool
	Key, KeyOn Button  // menu and chat, at the bottom
	Unread     Label   // the dot on the chat key; no text
	Draft      s.Color // the dot of a text written and not sent; none when transparent
	// CapturedApart: the pieces taken lie side by side, not over each other.
	CapturedApart bool
	// Corner is the radius of the panels over the game: the tray, the cards.
	Corner float32

	Overlay                    Overlay
	Primary, Secondary, Danger Button // in the overlays, where Overlay.Own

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
	// Grid is where, in Picture's pixels, the board's lines belong: the
	// picture is laid so that the board lies there, on its stone.
	Grid ui.Rect
	Back ui.LinearGradient
	// Mist and Faded are a wide window's scene, when the skin has one of its
	// own: the ground, with Picture's top and bottom fading into it, and
	// Picture fading out toward its edges, laid by Grid under the board.
	// Faded makes its picture when first asked.
	Mist  ui.LinearGradient
	Faded func() *ui.Bitmap
	// Veil lies over the picture's top and its bottom, each fading out
	// toward the middle, so that what is written there can be read.
	Veil [2]s.Color
	Mode Label // the name of the mode, at the top
	// ModeKai: the name is written in 楷体, its characters apart.
	ModeKai bool
}

// Wide is a wide window's side columns without panels: plates and keys of
// silk on the scene, the status on an ink ring, the chat on a veil.
type Wide struct {
	Silk           ui.LinearGradient // a plate, a key of the action row
	Edge, EdgeMine s.Color           // their edge; the user's plate's
	Shadow         s.Color
	Text, Sub      s.Color
	Rule           s.Color // over a plate's times
	Ring, RingMine s.Color // around the avatars
	TagRed         s.Color // a side's tag on its plate
	TagBlack       s.Color
	TagText        s.Color
	Danger         s.Color           // a key that ends the game
	Enso, Foam     s.Color           // the ink ring behind the status, the light under it
	Veil           ui.LinearGradient // the chat lies on it
	Bubble         s.Color           // the opponent's message
	Input          s.Color           // the box a message is written in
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
	// Stone, when the skin has one, is drawn over Face: the part StoneAt, in
	// its pixels, of a picture, cut to the board's shape about its middle.
	Stone   *ui.Bitmap
	StoneAt ui.Rect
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
	Who        s.Color // on a card in a friend game: who the player is, and the side; unset for Rank
	Clock      Label
	Step       s.Color // the time for the move
	Stamp      Label   // 走
	Radius     float32
	// Card: the times are one line under the name, each after its character
	// (局, 步), with two digits of minutes, and the user's own plate is turned
	// the other way, its avatar at the right.
	Card bool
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
	Round bool    // a circle
	// Radius is that of a flat button of the overlays; a key's is the theme's.
	Radius float32
}

// Overlay is a sheet, a dialog or the result card over the game.
type Overlay struct {
	Scrim s.Color
	Faint s.Color // below the result card, which leaves the final board in sight
	Face  s.Color
	Edge  s.Color
	Text  s.Color
	Sub   s.Color // the lesser text
	// Own: the dialogs and sheets over the game, and their buttons, are in
	// the skin's look (Primary, Secondary, Danger); otherwise in the app's.
	Own bool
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

// fadedQingxi is 青溪石枰's picture fading out toward its four edges, for a
// wide window, where the stone and the water around it lie on a plain ground.
// Made from the picture when a wide window first shows, so that no second
// file is carried.
var fadedQingxi = sync.OnceValue(func() *ui.Bitmap {
	img, err := jpeg.Decode(bytes.NewReader(assets.SceneQingxi))
	if err != nil {
		panic("skin: " + err.Error())
	}
	b := img.Bounds()
	out := image.NewNRGBA(b)
	draw.Draw(out, b, img, b.Min, draw.Src)
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			out.Pix[out.PixOffset(b.Min.X+x, b.Min.Y+y)+3] = uint8(fadeAlpha(float32(x)/float32(b.Dx()), float32(y)/float32(b.Dy()))*255 + 0.5)
		}
	}
	return ui.NewBitmap(out)
})

// fadeAlpha is how much of the faded picture shows at x and y, each from 0 to
// 1 across it: all of it in the middle, less toward the edges (the visual
// draft's masks "banks" and "water").
func fadeAlpha(x, y float32) float32 {
	ramp := func(at float32, stops ...[2]float32) float32 {
		for i := 1; i < len(stops); i++ {
			if a, b := stops[i-1], stops[i]; at <= b[0] {
				return a[1] + (b[1]-a[1])*(at-a[0])/(b[0]-a[0])
			}
		}
		return stops[len(stops)-1][1]
	}
	return ramp(x, [2]float32{0, 0}, [2]float32{0.08, 1}, [2]float32{0.945, 1}, [2]float32{1, 0}) *
		ramp(y, [2]float32{0, 0}, [2]float32{0.10, 0.18}, [2]float32{0.154, 1}, [2]float32{0.843, 1}, [2]float32{1, 0})
}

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
