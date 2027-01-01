// Package skin holds how each skin looks, as data (client doc §7): the colours
// of everything on the game page. The core gives the id of the chosen skin; Of
// looks it up.
//
// Every colour comes from view/theme; here they are put together, with their
// opacity.
// The scenes are pictures; the boards and the pieces are drawn in code.
package skin

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core/settings"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// Skin is the look of one skin. A part the skin does not have is zero, which
// is transparent and draws nothing.
type Skin struct {
	theme.SkinColors // 石青, the board's lines, the two sides' colours

	Scene Scene
	// Stacked puts the players' plates over and under the board of an upright
	// window, each across the page, and one under the other in a wide one,
	// larger, with the clocks in a row of their own (海棠春晓). Once a game ended the
	// plates are side by side in every skin.
	Stacked bool
	Table   Table
	Side    Side
	Chat    Chat
	Board   Board
	Hold    Hold

	Red, Black Piece
	Marks      Marks

	Plate, PlateTurn Plate // a player's, and that of the player to move
	Card, CardTurn   Plate // the same in the left panel of a wide window
	CardRadius       float32
	Mine, Theirs     Label // the bubbles of the chat

	// Grouped has the captured pieces of a kind lie together, close.
	Grouped bool

	Tool, ToolOn Button  // sandbox and the like, beside the board; On is pressed or open
	ToolSmall    bool    // its key is drawn smaller than what takes a press
	KeySize      float32 // of menu and chat: what takes a press
	KeyInset     float32 // from there to the key drawn
	Key, KeyOn   Button  // menu and chat, at the bottom
	Unread       Label   // the dot on the chat key; no text

	Overlay  Overlay
	Result   Result
	Research Research
	Replay   Replay

	Menu ToolMenu
	// Seals are the colours of the result's seal: a win, a loss and a draw.
	Seals [3]s.Color
	Seal  s.Color // its character and inner frame

	PlayerCard PlayerCard
	Keys       Keys
	Sandbox    Sandbox
}

// Sandbox is the look of a game's sandbox on its own board (visual spec
// 3.6.2): what tells the trial from the game. The board itself does not change.
type Sandbox struct {
	Accent, AccentText    s.Color // the plaque, the strip, 返回实战 and the current trial move
	AccentEdge, StripEdge s.Color // around the plaque, and around the strip
	Key, KeyEdge          s.Color // 撤回 and 重置; the edge is 返回实战's too
	Text, Sub             s.Color
	Notice, NoticeText    s.Color // that the opponent moved: the bar's face, and the line in a wide window
	Radius                float32 // of the three keys
	// Of the key that opens it: the shadow and the glow it always has, and
	// the glow under the mouse.
	Shadow, Glow, GlowOver s.Color
}

func sandboxOf(c theme.SkinColors, radius float32) Sandbox {
	return Sandbox{Accent: c.GameSandboxAccent, AccentText: theme.GameSandboxAccentText, AccentEdge: theme.GameSandboxAccentEdge, StripEdge: theme.GameSandboxStripEdge,
		Key: c.GameSandboxKeyBg, KeyEdge: c.GameSandboxKeyBorder, Text: c.GameSandboxText, Sub: c.GameSandboxSub,
		Notice: theme.GameSandboxNoticeBg, NoticeText: c.GameSandboxNoticeText, Radius: radius,
		Shadow: theme.GameSandboxGlowShadow, Glow: theme.GameSandboxGlow, GlowOver: theme.GameSandboxGlowHover}
}

// Keys are the faces a skin's keys take under the mouse and while pressed
// (visual spec 3.6.2): of a key that ends or destroys, which has them whatever
// its own look, and of 求和, 悔棋 and a quick phrase.
type Keys struct {
	Risk, RiskHover, RiskPressed s.Color
	RiskEdge, RiskEdgeHover      s.Color
	ActionHover, ActionPressed   s.Color
}

// chatOf is the chat of a wide window's right column (visual spec 3.6.2).
func chatOf(c theme.SkinColors) Chat {
	return Chat{Text: c.GameChatText, Sub: c.PlayerCardSub, Line: c.GameChatEdge,
		Theirs: c.GameChatTheirs, TheirsText: c.GameChatTheirsText, Mine: c.GameChatMine, MineText: c.GameChatMineText,
		Phrase: c.GameChatQuick, PhraseEdge: c.GameChatEdge}
}

func keysOf(c theme.SkinColors) Keys {
	return Keys{Risk: c.GameRisk, RiskHover: c.GameRiskHover, RiskPressed: c.GameRiskPressed, RiskEdge: c.GameRiskEdge, RiskEdgeHover: c.GameRiskEdgeHover,
		ActionHover: c.GameActionHover, ActionPressed: c.GameActionPressed}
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
	Picture *Picture // drawn over Back, when the skin has one
	Back    ui.LinearGradient
	Mode    Label    // the name of the mode, at the top
	Wide    *Picture // the picture of a wide window, nil for Picture
	// Preview is the middle of Picture, small: what the preview of the skin in
	// the settings shows, so that it decodes no whole scene. nil for none.
	Preview *Picture
	// Rough and WideRough are Picture and Wide whole, at a quarter of their
	// size: what a page draws for the frames in which the picture itself is
	// still being decoded. Same skin, same picture, so nothing jumps.
	Rough, WideRough *Picture
	// Over the picture in the upright layouts: the shade at the top and the
	// bottom, and the light of its two lamps. Clear for none.
	Fade, Lamp s.Color
}

// Side is the panel of a wide window's side column, over the scene.
type Side struct {
	Face, Edge s.Color
	Text, Sub  s.Color // the game's status, and the line under it
	Radius     float32

	// Of a Stacked skin: the lines under the title and over the actions, those
	// beside the status, and the actions, End ending the game.
	Line, Rule  s.Color
	Action, End Button
}

// Chat is the chat in a wide window's right column, on the Side panel.
type Chat struct {
	Text, Sub          s.Color // the title and the phrases' ink; the smaller notes
	Line               s.Color // the rules under the title and above the quick phrases
	Theirs, TheirsText s.Color // the opponent's bubble
	Mine, MineText     s.Color // the user's bubble
	Phrase, PhraseEdge s.Color // a quick phrase; its ink is Text
}

// Table is the table the board lies on.
type Table struct {
	Top       ui.LinearGradient
	Light     ui.RadialGradient // over Top
	Edge      s.Color
	Highlight s.Color // along the far edge
	Inlay     s.Color // the thin frame in the top
	Groove    s.Color // the line inside it, and between the planks
	Seam      s.Color // the light along those
	Side      s.Color // the top's thickness
	Apron     ui.LinearGradient
	Leg       ui.LinearGradient
	LegEdge   s.Color // the apron's too
	LegLight  s.Color // along the leg
	Floor     s.Color // the shadow under the table
}

// Board is the board without its lines, which are SkinColors.BoardLine. The
// sizes are in the units of theme.BoardPitch.
type Board struct {
	// From the outermost lines to the edges of its face, what is seen below
	// that, and the shadow's drop.
	Sides, Top, Bottom, Thickness, Drop float32

	Numbers float32 // from the last line to the middle of the files' numbers
	Radius  float32

	// Porcelain is what the board of 海棠春晓 is drawn with, in place of the
	// wood's Face to CornerLight; nil for a wooden one.
	Porcelain *Porcelain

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

// Porcelain is a glazed board in a crimson band between two gold lines.
type Porcelain struct {
	Base       s.Color           // seen below it
	Gold       ui.LinearGradient // the two lines
	Band       s.Color
	Face       ui.RadialGradient
	Frame      s.Color // the thin line inside
	Blossom    s.Color // on the river, between 楚河 and 漢界
	BlossomEye s.Color
	// Of the half board of a handicap: the veil on a piece given, its badge
	// and the badge's text.
	Veil, Badge, Mark s.Color
}

// Piece is a piece of one side. One without a Rim is porcelain, whose face
// is the whole piece.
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

	// Of porcelain alone: the line around the face and the side, the light
	// at the upper left, and on a dark one the blossom over its light.
	Line                  s.Color
	Sheen                 s.Color
	Blossom, BlossomLight s.Color
}

// Hold is how a skin's pieces stand on a board and how the one selected is
// held over it.
type Hold struct {
	Unit   float32 // the skin's own unit, of the board's: its draft's pitch is BoardPitch/Unit
	Radius float32 // a piece off the board, in its own units, from which the character's size is taken
	Top    float32 // how far up the piece goes in the top row of the screen, in its own units
	Shade  float32 // the opacity of a piece's shadow on the board
}

// Marks are drawn over the board and the pieces.
type Marks struct {
	Last       s.Color // the last move: the corners around its end, the ring at its start
	Selected   s.Color // the ring on the point a piece set up would be dropped on
	Target     s.Color // the dot of a point it can go to
	TargetEdge s.Color
	Capture    s.Color // the corners around a piece it can take
	Check      s.Color // the rings around a king in check
	PickRing   s.Color // the thin ring of the glow under the piece picked
	Glow       ui.RadialGradient
	Shadow     s.Color // of a piece on the board
}

// glow is the jade glow under the piece picked, the same in every skin.
func glow() ui.RadialGradient {
	return ui.RadialGradient{Stops: []ui.GradientStop{
		{Color: theme.MarkPickGlowCore.Alpha(0.34)}, {Color: theme.MarkPickGlowInner.Alpha(0.74), At: 0.34}, {Color: theme.MarkPickGlowPeak, At: 0.58},
		{Color: theme.MarkPickGlowBright.Alpha(0.95), At: 0.72}, {Color: theme.MarkPickGlowOuter.Alpha(0.62), At: 0.82}, {Color: theme.MarkPickGlowEdge.Alpha(0), At: 1},
	}}
}

// Plate is a player's name plate.
type Plate struct {
	Long       bool // the plate of 海棠春晓: lower, with larger names and clocks
	Face       ui.LinearGradient
	Edge       s.Color
	Base       s.Color // the thickness, below
	Glow       s.Color // around the plate
	Avatar     PlateAvatar
	AvatarSize float32 // its diameter, with the frame
	AvatarRing float32 // how wide the frame is
	Badge      ui.Rect // the badge that the player's card can be opened: its middle from the avatar's, and its size
	Halo       s.Color // around the frame
	Name       s.Color
	Rank       s.Color // a level in words
	Clock      Label
	Step       s.Color // the time for the move
	Turn       Label   // 走, on the plate of the player to move
	Line       s.Color // over the clocks of a Card
}

// Label is a small face with text.
type Label struct {
	Face ui.LinearGradient
	Edge s.Color
	Text s.Color
}

// Button is a button or a key.
type Button struct {
	Face   ui.LinearGradient
	Edge   s.Color
	Base   s.Color // the thickness, below
	Inner  s.Color // the thin frame inside
	Ink    s.Color // text and icon
	Label  s.Color // text when not Ink
	Depth  float32 // how much of Base is seen, 0 for theme.ToolBase
	Radius float32 // 0 for theme.RadiusSm
}

// Result is how a game ended, on the scene under the board, or on the Side
// panel in a wide window.
type Result struct {
	Shade     ui.LinearGradient // over the whole scene; none for a light one
	Wash      s.Color           // calms the scene under the text and the keys
	Text, Sub s.Color
	Score     s.Color
	Edge      s.Color // the ornaments beside the result
	Track     s.Color // the bar of the score in its rank
	Bar       s.Color // and its filled part

	Primary, Secondary, Danger Button
	Radius                     float32 // of the keys
}

// Research is the panels and the keys round the board of a page without an
// opponent.
type Research struct {
	theme.ResearchColors
	Radius float32
}

// Replay is the dialogs and the menu over such a page.
type Replay struct {
	theme.ReplayColors
	Radius float32
}

// Spot is how a sheet or a dialog lies in the window where the page has it other
// than at its own size, and a sheet at the window's foot.
type Spot struct {
	Zoom float32 // how large it is shown; 0 for its own size
	High float32 // the most a sheet takes of the window's height, with Zoom
	// A sheet lies in the middle of the window, or in the column Width wide
	// that begins at Left, Foot from the window's.
	Middle            bool
	Left, Foot, Width float32
}

// Attr shows a panel at the spot's size, about the point x, y of its box.
func (v Spot) Attr(x, y float32) s.Attr {
	if v.Zoom == 0 {
		return s.Of()
	}
	return s.Of(s.Scale(v.Zoom), s.Origin(x, y))
}

// Overlay is a sheet or a dialog over the game.
type Overlay struct {
	Scrim s.Color
	Face  s.Color
	Edge  s.Color
	Text  s.Color
	Spot  Spot

	// The rest is of a skin whose panels have a look of their own; zero for
	// the app's, and then only Scrim and what the sandbox reads count.
	Own                        bool
	Sub                        s.Color
	Line                       s.Color
	SheetEdge                  s.Color // the thin edge of a sheet, and its corners
	SheetRadius                float32
	Primary, Secondary, Danger Button
	Won, Drawn, Lost           s.Color // the player card's record
	Keys                       Keys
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
	settings.SkinPavilion: keyed(pavilion()),
	settings.SkinChunxiao: keyed(chunxiao()),
}

func keyed(k *Skin) *Skin {
	k.Keys = keysOf(k.SkinColors)
	k.Overlay.Keys = k.Keys
	return k
}

// resultDanger is 退出 in a result: light on the red of the skin's danger buttons.
func resultDanger(c theme.SkinColors) Button {
	return Button{Face: flat(c.GameResultDangerBg), Edge: c.GameResultDangerBorder, Ink: c.GameResultDangerText}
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

// PlateAvatar are the colours of the framed avatar on a plate, and of its
// badge.
type PlateAvatar struct {
	Face, Edge, Inner, Light, Shadow s.Color
	Badge, BadgeEdge, BadgeInk       s.Color
}

// PlayerCard is the player card over a game (visual spec 3.16). Rank is the
// ink of its title, Line its thin lines; the key that reports has the skin's
// Keys but for its edge.
type PlayerCard struct {
	Bg, Edge, Line   s.Color
	Text, Sub, Rank  s.Color
	Won, Drawn       s.Color
	Mute, ReportEdge s.Color
	Radius           float32
}

func plateAvatar(c theme.SkinColors) PlateAvatar {
	return PlateAvatar{
		Face: c.GamePlateAvatarFace, Edge: c.GamePlateAvatarEdge, Inner: c.GamePlateAvatarInner, Light: c.GamePlateAvatarLight, Shadow: theme.GamePlateAvatarShadow,
		Badge: c.GamePlateBadge, BadgeEdge: c.GamePlateBadgeEdge, BadgeInk: c.GamePlateBadgeInk,
	}
}

func playerCard(c theme.SkinColors, radius float32) PlayerCard {
	return PlayerCard{
		Bg: c.PlayerCardBg, Edge: c.PlayerCardEdge, Line: c.PlayerCardLine,
		Text: c.PlayerCardText, Sub: c.PlayerCardSub, Rank: c.PlayerCardRank,
		Won: c.PlayerCardWon, Drawn: c.PlayerCardDrawn,
		Mute: c.PlayerCardMute, ReportEdge: c.PlayerCardReportEdge,
		Radius: radius,
	}
}
