package skin

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// pavilion is 山亭夜弈: a wooden board on a dark table, in a pavilion at dusk.
func pavilion() *Skin {
	colors := theme.Skins["shanting"] // the Design System's id of this skin
	lacquer := down(theme.ShantingLacquerLight, theme.ShantingLacquerDark)
	gilt := theme.ShantingGilt
	cream := theme.ShantingCream
	black := theme.ShantingShade

	piece := func(text, ring, hiddenRing s.Color) Piece {
		return Piece{
			Side:       theme.ShantingPieceSide,
			Rim:        ui.LinearGradient{Angle: 140, Stops: even([]s.Color{theme.ShantingPieceRimLight, theme.ShantingPieceRimMid, theme.ShantingPieceRimDark})},
			RimEdge:    theme.ShantingPieceRimEdge,
			Face:       lit(ui.GradientStop{Color: theme.ShantingPieceFaceLight}, ui.GradientStop{Color: theme.ShantingPieceFaceDark, At: 1}),
			HiddenFace: lit(ui.GradientStop{Color: theme.ShantingPieceHiddenLight}, ui.GradientStop{Color: theme.ShantingPieceHiddenDark, At: 1}),
			FaceEdge:   theme.ShantingPieceFaceEdge,
			Ring:       ring,
			HiddenRing: hiddenRing,
			Text:       text,
			TextLight:  theme.ShantingPieceTextLight.Alpha(0.55),
			Shadow:     theme.ShadowPiece,
		}
	}
	tool := Button{
		Face: down(cream, theme.ShantingToolFaceDark), Edge: theme.ShantingToolBorder, Base: black.Alpha(0.45),
		Inner: gilt.Alpha(0.7), Ink: theme.Ink,
	}
	key := Button{
		Face: flat(theme.Ink), Edge: theme.PlaqueGold, Base: theme.ShantingKeyBase,
		Inner: theme.PlaqueText.Alpha(0.3), Ink: theme.PlaqueText,
	}

	return &Skin{
		SkinColors: colors,
		Scene: Scene{
			// The average colours of the sketch bg-game-pavilion.jpg where it shows.
			Back: ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
				{Color: theme.ShantingSceneTop}, {Color: theme.ShantingSceneSky, At: 0.13},
				{Color: theme.ShantingSceneGround, At: 0.89}, {Color: theme.ShantingSceneBottom, At: 1},
			}},
			Mode: Label{Face: lacquer, Edge: theme.PlaqueGold, Text: theme.PlaqueText},
		},
		Table: Table{
			Top: down(theme.ShantingTableDark, theme.ShantingTableLight, theme.ShantingTableDark),
			Light: ui.RadialGradient{Center: ui.Point{X: 0.5, Y: 0.42}, Stops: []ui.GradientStop{
				{Color: theme.ShantingTableGlow.Alpha(0.26)}, {Color: theme.ShantingTableGlow.Alpha(0.07), At: 0.6}, {Color: black.Alpha(0.28), At: 1},
			}},
			Edge:      theme.ShantingTableEdge,
			Highlight: theme.ShantingTableHighlight.Alpha(0.7),
			Inlay:     theme.ShantingTableInlay.Alpha(0.5),
			Apron:     down(theme.ShantingApronDark, theme.ShantingApronLight),
			Leg:       ui.LinearGradient{Angle: 90, Stops: even([]s.Color{theme.ShantingLegLight, theme.ShantingLegMid, theme.ShantingLegDark})},
			LegEdge:   theme.ShantingLegEdge,
		},
		Board: Board{
			Face:        ui.LinearGradient{From: theme.BoardWoodLight, To: theme.BoardWoodDark, Angle: 135},
			Edge:        theme.ShantingBoardEdge,
			Highlight:   theme.ShantingBoardHighlight.Alpha(0.7),
			Side:        down(theme.ShantingBoardSideLight, theme.ShantingBoardSideDark),
			Frame:       theme.Gold,
			Corner:      theme.ShantingCorner,
			CornerEdge:  theme.ShantingCornerEdge,
			CornerLight: theme.ShantingCornerHighlight.Alpha(0.8),
			LineLight:   theme.ShantingBoardHighlight.Alpha(0.5),
			River:       theme.ShantingRiver,
			Coordinate:  theme.ShantingCoordinate,
			Shadow:      black.Alpha(0.55),
		},
		Red:   piece(colors.PieceRed, colors.PieceRed, colors.PieceRed),
		Black: piece(colors.PieceBlack, theme.ShantingPieceRingBlack, theme.PieceHiddenBlack),
		Marks: Marks{
			Last:       theme.Danger,
			Selected:   theme.ShantingMarkSelected,
			Target:     theme.Ink,
			TargetEdge: theme.ShantingMarkTargetEdge,
			Check:      theme.ShantingMarkCheck,
			CheckLabel: Label{Face: flat(theme.SealRed), Text: theme.ShantingMarkText},
		},
		Plate: Plate{
			Face: lacquer, Edge: theme.PlaqueGold,
			Avatar: theme.ShantingPlaqueRing, AvatarEdge: gilt,
			Name: theme.PlaqueText, Rank: theme.ShantingPlaqueSub, Step: theme.ShantingPlaqueSub,
			Clock: Label{Face: flat(theme.ShantingClock), Edge: theme.ShantingClockBorder, Text: theme.ShantingClockText},
		},
		PlateTurn: Plate{
			Face: down(theme.ShantingPlaqueTurnLight, theme.ShantingPlaqueTurnDark), Edge: theme.ShantingPlaqueTurnBorder, Glow: theme.ShantingPlaqueTurnGlow.Alpha(0.5),
			Avatar: theme.ShantingPlaqueTurnRing, AvatarEdge: theme.ShantingPlaqueTurnRingEdge, Halo: theme.ShantingMarkSelected.Alpha(0.9),
			Name: theme.BtnEdge, Rank: theme.ShantingPlaqueTurnSub, Step: theme.ShantingPlaqueTurnStep,
			Clock: Label{Face: flat(theme.BtnEdge), Edge: theme.ShantingClockTurnBorder, Text: theme.ShantingMarkTargetEdge},
		},
		Mine:   Label{Face: flat(theme.Ink), Edge: theme.PlaqueGold, Text: theme.PlaqueText},
		Theirs: Label{Face: flat(cream), Edge: gilt, Text: theme.Ink},
		Tool:   tool, ToolOn: tool,
		Key: key, KeyOn: key,
		Unread:    Label{Face: flat(theme.SealRed), Edge: theme.ShantingMarkText},
		Overlay:   Overlay{Scrim: theme.Scrim, Face: theme.Paper, Edge: theme.ShantingOverlayBorder, Text: theme.Ink},
		Primary:   Button{Face: flat(theme.Ink), Base: theme.BtnEdge, Inner: theme.BtnInnerLine, Ink: theme.BtnText},
		Secondary: Button{Face: flat(theme.Paper), Edge: theme.BtnSecondaryBorder, Base: theme.BtnSecondaryEdge, Ink: theme.Ink},
		Danger:    Button{Face: flat(theme.Danger), Base: theme.BtnDangerEdge, Inner: theme.BtnInnerLine, Ink: theme.BtnText},
	}
}
