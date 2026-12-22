package skin

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// qingxi is 青溪石枰: an ink painting, whose board is a flat stone by a stream.
// It has no table and no plates.
func qingxi() *Skin {
	colors := theme.Skins["qingxi"]
	ink, red, paper := theme.QingxiInk, theme.QingxiCinnabar, theme.QingxiPaper
	white := theme.QingxiWhite // on ink and cinnabar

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
	plate := Plate{
		Avatar: ink.Alpha(0.9), AvatarSize: theme.PlateAvatarQingxi, AvatarRing: theme.PlateAvatarRingQingxi,
		Name: ink, Rank: ink, Step: ink,
		Clock: Label{Text: ink},
	}
	turn := plate
	turn.AvatarRing = theme.PlateAvatarRingTurn
	turn.Step = red
	turn.Stamp = Label{Face: flat(red), Text: white}
	bubble := Label{Face: flat(paper), Edge: ink, Text: ink}
	outlined := Button{Face: flat(paper.Alpha(0.6)), Edge: ink.Alpha(0.9), Ink: ink}
	filled := Button{Face: flat(ink), Edge: ink, Ink: white}

	k := &Skin{
		SkinColors: colors,
		Scene: Scene{Picture: sceneQingxi, Back: flat(paper), Mode: Label{Text: ink.Alpha(0.7)},
			Mist:  ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{{Color: theme.QingxiWideMistTop}, {At: 0.52, Color: theme.QingxiWideMistMid}, {At: 1, Color: theme.QingxiWideMistBottom}}},
			Faded: fadedQingxi, Grid: ui.Rect{X: 159.4, Y: 438.3, W: 570.4, H: 641.7}},
		Board: Board{
			Face:       flat(theme.BoardQingxiStone.Alpha(0.95)),
			Edge:       ink,
			River:      ink.Alpha(0.5),
			Coordinate: ink.Alpha(0.55),
			Shadow:     ink.Alpha(0.25),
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
		Side: Side{Face: paper.Alpha(0.93), Edge: ink, Text: ink, Sub: theme.QingxiInkMuted},
		Chat: Chat{Text: ink, Sub: theme.QingxiInkMuted, Line: colors.Azure.Alpha(0.3),
			Theirs: ink.Alpha(0.08), Mine: colors.Azure, MineText: paper,
			Phrase: paper.Alpha(0), PhraseEdge: colors.Azure.Alpha(0.8)},
		Plate: plate, PlateTurn: turn,
		Mine: bubble, Theirs: bubble,
		Tool: outlined, ToolOn: filled, ToolRing: true,
		Key: outlined, KeyOn: filled,
		Unread:  Label{Face: flat(red), Edge: paper},
		Overlay: Overlay{Scrim: paper.Alpha(0.7), Face: paper, Edge: ink, Text: ink},
		Result: Result{
			Wash: theme.ResultQingxiWash, Text: theme.ResultQingxiText, Sub: theme.ResultQingxiSub, Score: theme.ResultQingxiAccent,
			Edge: theme.ResultQingxiEdge, Track: theme.ResultQingxiTrack, Bar: theme.ResultQingxiBar,
			Primary:   Button{Face: flat(theme.ResultQingxiPrimary), Edge: theme.ResultQingxiEdge, Ink: theme.ResultQingxiPrimaryInk},
			Secondary: Button{Face: flat(theme.ResultQingxiKey), Edge: theme.ResultQingxiKeyEdge, Ink: theme.ResultQingxiText},
			Danger:    resultDanger, Radius: 12,
		},
		// Ink keys drawn on the paper tray, without faces of their own.
		Menu: ToolMenu{
			Tray: theme.QingxiPanel, TrayEdge: ink, Line: ink.Alpha(0.3),
			Key: Button{Ink: ink}, KeyOff: Button{Ink: theme.ToolOffText},
			Danger: red,
			Note:   Label{Face: flat(theme.QingxiPanel), Edge: ink.Alpha(0.55), Text: theme.ToolOffText},
		},
		Seals: [3]s.Color{red, ink, colors.Azure},
		Seal:  white,
	}
	bare := *k
	bare.Board.Face, bare.Board.Side, bare.Board.Edge, bare.Board.Shadow = ui.LinearGradient{}, ui.LinearGradient{}, s.Color{}, s.Color{}
	bare.Board.Highlight, bare.Board.Frame = s.Color{}, s.Color{}
	k.OnStone = &bare
	return k
}
