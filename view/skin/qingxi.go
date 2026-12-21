package skin

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// qingxi is 青溪石枰: an ink painting, whose board is a flat stone by a stream.
// It has no table. Its controls are in the greens of the picture.
func qingxi() *Skin {
	colors := theme.Skins["qingxi"]
	ink, red, paper := theme.QingxiInk, theme.QingxiCinnabar, theme.QingxiPaper
	white := theme.QingxiWhite // on ink and cinnabar
	teal, green, line, surface := theme.QingxiTeal, theme.QingxiGreen, theme.QingxiLine, theme.QingxiSurface

	piece := func(light, colour, dark, side s.Color) Piece {
		face := lit(ui.GradientStop{Color: light}, ui.GradientStop{Color: colour, At: 0.7}, ui.GradientStop{Color: dark, At: 1})
		return Piece{
			Thickness: theme.PieceThinSide, Side: side,
			Face: face, HiddenFace: face,
			Ring: white.Alpha(0.75), HiddenRing: white.Alpha(0.75), HiddenDot: white.Alpha(0.85),
			Text:   white,
			Shadow: s.BoxShadow{X: 2.4, Y: 4.9, Blur: 3, Color: theme.PieceQingxiShadow.Alpha(0.34)},
		}
	}
	// A card for each side: the black player's cool, the red player's warm.
	plate := Plate{
		Face: flat(theme.GameQingxiPlateBlackBg), Edge: theme.GameQingxiPlateBlackBorder, Radius: theme.PlateCardRadius,
		Avatar: theme.GameQingxiPlateBlackRing, AvatarSize: theme.PlateAvatarQingxi, AvatarRing: theme.PlateAvatarRingQingxi,
		Name: teal, Rank: theme.QingxiTealMuted, Step: teal,
		Clock: Label{Text: teal}, Card: true,
	}
	plateRed := plate
	plateRed.Face, plateRed.Edge = flat(theme.GameQingxiPlateRedBg), theme.GameQingxiPlateRedBorder
	plateRed.Avatar, plateRed.Who = theme.GameQingxiPlateRedRing, theme.GameQingxiPlateRedText
	outlined := Button{Face: flat(paper.Alpha(0.6)), Edge: ink.Alpha(0.9), Ink: ink}
	filled := Button{Face: flat(ink), Edge: ink, Ink: white}
	key := Button{Face: flat(theme.QingxiKey), Edge: teal, Ink: teal, Round: true}
	soft := Button{Face: flat(theme.QingxiButton), Edge: line, Ink: teal, Radius: theme.ButtonQingxiRadius}

	k := &Skin{
		SkinColors: colors,
		Scene: Scene{Picture: sceneQingxi, Grid: ui.Rect{X: 159.4, Y: 438.3, W: 570.4, H: 641.7}, Back: flat(paper),
			Mist:  ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{{At: 0, Color: theme.GameQingxiWideMistTop}, {At: 0.52, Color: theme.GameQingxiWideMistMid}, {At: 1, Color: theme.GameQingxiWideMistBottom}}},
			Faded: fadedQingxi,
			Veil:  [2]s.Color{theme.QingxiMist.Alpha(0.64), theme.QingxiMistDeep.Alpha(0.58)}, Mode: Label{Text: teal}, ModeKai: true},
		Board: Board{
			Face:       flat(theme.BoardQingxiStone.Alpha(0.95)),
			Edge:       ink,
			River:      ink.Alpha(0.5),
			Coordinate: ink.Alpha(0.55),
			Shadow:     ink.Alpha(0.25),
			Stone:      sceneQingxi, StoneAt: ui.Rect{X: 115, Y: 370, W: 610, H: 820},
		},
		Red:   piece(theme.PieceQingxiRedCenter, colors.PieceRed, theme.PieceQingxiRedEdge, theme.QingxiCinnabarEdge),
		Black: piece(theme.PieceQingxiBlackCenter, colors.PieceBlack, theme.PieceQingxiBlackEdge, theme.PieceQingxiBlackEdge),
		Hold:  Hold{Lift: theme.PieceThinHold, Scale: 1, ShadowX: theme.PieceThinHoldShadowX, ShadowY: theme.PieceThinHoldShadowY, Ring: theme.MarkHeldWidth},
		Marks: Marks{
			Last:       red,
			Selected:   colors.Azure,
			Target:     colors.Azure,
			TargetEdge: white,
			Check:      red,
		},
		Page: theme.QingxiPage,
		Wide: &Wide{
			Silk: ui.LinearGradient{Angle: 174, From: theme.GameQingxiWideSilkTop.Alpha(0.98), To: theme.GameQingxiWideSilkBottom.Alpha(0.89)},
			Edge: line, EdgeMine: theme.GameQingxiWidePlateMeBorder, Shadow: theme.QingxiScrim.Alpha(0.21),
			Text: teal, Sub: theme.GameQingxiWideSub, Rule: theme.GameQingxiWideRule,
			Ring: theme.GameQingxiWideRingOpp, RingMine: theme.QingxiDanger,
			TagRed: theme.GameQingxiWideTagRed, TagBlack: theme.GameQingxiWideTagBlack, TagText: theme.GameQingxiWideTagText,
			Danger: theme.QingxiDanger, Enso: theme.GameQingxiWideEnso.Alpha(0.15), Foam: theme.GameQingxiWideFoam,
			Veil:   ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{{Color: theme.GameQingxiWideVeil.Alpha(0.86)}, {At: 0.51, Color: theme.GameQingxiWideVeil.Alpha(0.08)}, {At: 1, Color: theme.GameQingxiWideVeil.Alpha(0.96)}}},
			Bubble: theme.GameQingxiWideBubble, Input: theme.GameQingxiWideInput,
		},
		Side: Side{Face: surface.Alpha(0.9), Edge: line, Text: teal, Sub: theme.GameQingxiWideSub},
		Chat: Chat{Text: teal, Sub: theme.GameQingxiWideSub, Line: theme.QingxiRule,
			Theirs: theme.QingxiMist, Mine: green, MineText: theme.QingxiGreenText,
			Phrase: theme.GameQingxiWideQuick, PhraseEdge: line},
		Plate: plate, PlateTurn: plate, PlateRed: &plateRed,
		Status: Label{Face: flat(theme.QingxiStrip.Alpha(0.78)), Text: teal},
		Tool:   outlined, ToolOn: filled, ToolRing: true,
		Key: key, KeyOn: Button{Face: flat(teal), Edge: teal, Ink: theme.QingxiGreenText, Round: true},
		Unread:        Label{Face: flat(red), Edge: theme.QingxiKey},
		Draft:         theme.QingxiDraft,
		CapturedApart: true,
		Corner:        theme.PanelQingxiRadius,
		Overlay:       Overlay{Scrim: theme.QingxiScrim.Alpha(0.22), Faint: theme.QingxiScrim.Alpha(0.22), Face: surface, Edge: line, Text: teal, Sub: theme.QingxiTealMuted, Own: true},
		Primary:       Button{Face: flat(green), Edge: green, Ink: theme.QingxiGreenText, Radius: theme.ButtonQingxiRadius},
		Secondary:     soft,
		Danger:        Button{Face: soft.Face, Edge: theme.QingxiDanger, Ink: theme.QingxiDanger, Radius: theme.ButtonQingxiRadius},
		// Keys drawn on the tray, without faces of their own.
		Menu: ToolMenu{
			Tray: surface, TrayEdge: line, Line: theme.QingxiRule,
			Key: Button{Ink: teal}, KeyOff: Button{Ink: theme.ToolOffText},
			Danger: theme.QingxiDanger,
			Note:   Label{Face: flat(surface), Edge: line, Text: theme.ToolOffText},
		},
		Seals: [3]s.Color{red, ink, colors.Azure},
		Seal:  white,
	}
	// On the stone the lines lie on the picture: no slab, edge or shadow.
	bare := *k
	bare.Board.Face, bare.Board.Edge, bare.Board.Shadow = ui.LinearGradient{}, s.Color{}, s.Color{}
	bare.Board.Stone = nil
	k.OnStone = &bare
	return k
}
