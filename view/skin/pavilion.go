package skin

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/assets"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// pavilion is 山亭夜弈: a wooden board on a dark table, in a pavilion at dusk.
func pavilion() *Skin {
	colors := theme.Skins["shanting"] // the Design System's id of this skin
	lacquer := down(theme.GameShantingLacquerTop, theme.GameShantingLacquerBottom)

	piece := func(text, ring, hiddenRing s.Color) Piece {
		return Piece{
			Thickness:  theme.PieceThickness,
			Foot:       theme.PieceSideEdge,
			Side:       theme.PieceShantingSide,
			SideEdge:   theme.PieceShantingBevelDark,
			Rim:        ui.LinearGradient{Angle: 140, Stops: even([]s.Color{theme.PieceShantingRimTop, theme.PieceShantingRimMid, theme.PieceShantingRimBottom})},
			RimEdge:    theme.PieceShantingRimEdge,
			Face:       lit(ui.GradientStop{Color: theme.PieceShantingFaceCenter}, ui.GradientStop{Color: theme.PieceShantingFaceEdge, At: 1}),
			HiddenFace: lit(ui.GradientStop{Color: theme.PieceShantingBackCenter}, ui.GradientStop{Color: theme.PieceShantingBackEdge, At: 1}),
			FaceEdge:   theme.PieceShantingFaceBorder,
			FaceDark:   theme.PieceShantingBevelDark.Alpha(0.35),
			FaceLight:  theme.PieceShantingBevelLight.Alpha(0.55),
			Ring:       ring,
			HiddenRing: hiddenRing,
			Text:       text,
			TextLight:  theme.PieceShantingEmboss.Alpha(0.55),
			Shadow:     theme.ShadowPiece,
		}
	}
	tool := Button{
		Face: down(theme.GameShantingToolBgTop, theme.GameShantingToolBgBottom), Edge: colors.GameToolBorder, Base: theme.GameShantingToolShadow.Alpha(0.45),
		Inner: theme.GameShantingToolInner.Alpha(0.7), Ink: theme.Ink,
	}
	badge := ui.Rect{X: theme.PlateBadgeX, Y: theme.PlateBadgeY, W: 2 * theme.PlateBadge, H: 2 * theme.PlateBadge}
	key := Button{
		Face: flat(theme.Ink), Edge: theme.PlaqueGold, Base: theme.GameShantingKeyShadow,
		Inner: theme.PlaqueText.Alpha(0.3), Ink: theme.PlaqueText,
	}

	// The plate of a wide window: one ink for all it says.
	card := Plate{
		Face: flat(theme.GameShantingCardBg), Edge: theme.GameShantingCardBorder, Line: theme.GameShantingCardBorder,
		Avatar: plateAvatar(colors), AvatarSize: theme.PlateAvatarLong, AvatarRing: theme.PlateAvatarRingLong,
		Badge: ui.Rect{X: theme.PlateBadgeLongX, Y: theme.PlateBadgeLongY, W: 2 * theme.PlateBadgeLong, H: 2 * theme.PlateBadgeLong},
		Name:  theme.GameShantingCardText, Rank: theme.GameShantingCardText, Step: theme.GameShantingCardText,
		Clock: Label{Text: theme.GameShantingCardText},
	}
	cardTurn := card
	cardTurn.Face = flat(theme.GameShantingCardBgTurn)
	cardTurn.Name, cardTurn.Rank, cardTurn.Step, cardTurn.Clock.Text = theme.GameShantingCardTextTurn, theme.GameShantingCardTextTurn, theme.GameShantingCardTextTurn, theme.GameShantingCardTextTurn

	return &Skin{
		SkinColors: colors,
		Card:       card, CardTurn: cardTurn, CardRadius: theme.PlayerCardRadius,
		Sandbox: sandboxOf(colors, 6),
		Scene: Scene{
			Picture: &Picture{data: assets.ScenePavilion},
			Preview: &Picture{data: assets.PreviewPavilion},
			Rough:   &Picture{data: assets.RoughPavilion},
			Mode:    Label{Face: lacquer, Edge: theme.PlaqueGold, Text: theme.PlaqueText},
			Fade:    theme.GameShantingSceneFade, Lamp: theme.GameShantingSceneLamp,
		},
		Side: Side{Face: theme.GameShantingTableSide.Alpha(0.86), Edge: theme.PlaqueGold, Text: theme.PlaqueText, Sub: colors.GamePlateSub, Radius: theme.RadiusMd},
		Chat: chatOf(colors),
		Table: Table{
			Top: down(theme.GameShantingTableTopEdge, theme.GameShantingTableTopMid, theme.GameShantingTableTopEdge),
			Light: ui.RadialGradient{Center: ui.Point{X: 0.5, Y: 0.42}, Stops: []ui.GradientStop{
				{Color: theme.GameShantingTableLight.Alpha(0.26)}, {Color: theme.GameShantingTableLight.Alpha(0.07), At: 0.6}, {Color: theme.GameShantingTableVignette.Alpha(0.28), At: 1},
			}},
			Edge:      theme.GameShantingTableTopBorder,
			Highlight: theme.GameShantingTableHighlight.Alpha(0.7),
			Inlay:     theme.GameShantingTableGold.Alpha(0.5),
			Groove:    theme.GameShantingTableGroove,
			Seam:      theme.GameShantingTableSeamLight.Alpha(0.16),
			Side:      theme.GameShantingTableSide,
			Apron: ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
				{Color: theme.GameShantingTableApronTop}, {Color: theme.GameShantingTableApronLip, At: 0.13}, {Color: theme.GameShantingTableApronFace, At: 0.21},
				{Color: theme.GameShantingTableApronMid, At: 0.66}, {Color: theme.GameShantingTableApronLower, At: 0.94}, {Color: theme.GameShantingTableApronBottom, At: 1}}},
			Leg:      ui.LinearGradient{Angle: 90, Stops: even([]s.Color{theme.GameShantingTableLegLight, theme.GameShantingTableLegMid, theme.GameShantingTableLegDark})},
			LegEdge:  theme.GameShantingTableOutline,
			LegLight: theme.GameShantingTableLegHighlight.Alpha(0.55),
			Floor:    theme.GameShantingSceneFloorShadow.Alpha(0.5),
		},
		Board: Board{
			Sides: theme.BoardSides, Top: theme.BoardTop, Bottom: theme.BoardBottom, Thickness: theme.BoardThickness, Drop: theme.BoardShadowDrop,
			Numbers: theme.BoardBottom + theme.BoardThickness/2, Radius: theme.BoardRadius,

			Face:        ui.LinearGradient{From: theme.BoardWoodLight, To: theme.BoardWoodDark, Angle: 135},
			Edge:        theme.BoardShantingEdge,
			Highlight:   theme.BoardShantingHighlight.Alpha(0.7),
			Side:        down(theme.BoardShantingSideTop, theme.BoardShantingSideBottom),
			Frame:       theme.Gold,
			Corner:      theme.BoardShantingBrass,
			CornerEdge:  theme.BoardShantingBrassEdge,
			CornerLight: theme.BoardShantingBrassHighlight.Alpha(0.8),
			LineLight:   theme.BoardShantingHighlight.Alpha(0.5),
			River:       colors.BoardRiver,
			Coordinate:  colors.BoardCoord,
			Shadow:      theme.BoardShantingShadow.Alpha(0.55),
		},
		Red:   piece(colors.PieceRed, colors.PieceRed, colors.PieceRed),
		Black: piece(colors.PieceBlack, theme.PieceShantingRingBlack, theme.PieceHiddenBlack),
		Hold:  Hold{Unit: 1, Radius: theme.PieceRadius, Top: theme.PieceHoldTop, Shade: theme.PieceShadowOpacity},
		Marks: Marks{
			Last:       theme.Danger,
			Selected:   colors.GameMarkSelect,
			Target:     theme.MarkMoveDot,
			TargetEdge: theme.MarkMoveDotEdge,
			Capture:    colors.MarkCapture,
			Check:      colors.GameMarkCheck,
			PickRing:   theme.MarkPickRing,
			Glow:       glow(),
			Shadow:     theme.BoardPieceShadow,
		},
		Plate: Plate{
			Face: lacquer, Edge: theme.PlaqueGold,
			Avatar: plateAvatar(colors), Badge: badge, AvatarSize: theme.PlateAvatarShanting, AvatarRing: theme.PlateAvatarRingShanting,
			Name: theme.PlaqueText, Rank: colors.GamePlateSub, Step: colors.GamePlateStep,
			Clock: Label{Face: flat(theme.GameShantingPlateClockBg), Edge: theme.GameShantingPlateClockBorder, Text: colors.GamePlateClock},
		},
		PlateTurn: Plate{
			Face: down(theme.GameShantingPlateBgTurnTop, theme.GameShantingPlateBgTurnBottom), Edge: theme.GameShantingPlateBorderTurn, Glow: theme.GameShantingPlateGlow.Alpha(0.5),
			Avatar: plateAvatar(colors), Badge: badge, AvatarSize: theme.PlateAvatarShanting, AvatarRing: theme.PlateAvatarRingShanting, Halo: theme.GameShantingPlateHalo.Alpha(0.9),
			Name: theme.BtnEdge, Rank: colors.GamePlateSubTurn, Step: colors.GamePlateStepTurn,
			Clock: Label{Face: flat(theme.BtnEdge), Edge: theme.GameShantingPlateClockBorderTurn, Text: colors.GamePlateClockTurn},
		},
		Mine:   Label{Face: flat(theme.Ink), Edge: theme.Ink, Text: theme.Paper},
		Theirs: Label{Face: flat(theme.Paper), Edge: theme.Gold, Text: theme.Ink},
		Tool:   tool, ToolOn: tool, ToolSmall: true,
		Key: key, KeyOn: key, KeySize: theme.KeyLong, KeyInset: theme.KeyInset,
		Unread:  Label{Face: flat(theme.Danger), Edge: theme.Paper},
		Overlay: Overlay{Scrim: theme.Scrim, Face: theme.Paper, Edge: theme.DialogBorder, Text: theme.Ink},
		Result: Result{
			Shade: ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{{Color: theme.ResultShadeTop}, {Color: theme.ResultShadeMid, At: 0.35}, {Color: theme.ResultShadeBottom, At: 1}}},
			Wash:  colors.GameResultWash, Text: colors.GameResultText, Sub: colors.GameResultSub, Score: colors.GameResultAccent,
			Edge: colors.GameResultEdge, Track: colors.GameResultTrack, Bar: colors.GameResultBar,
			Primary:   Button{Face: down(colors.GameResultPrimaryTop, colors.GameResultPrimaryBottom), Edge: colors.GameResultEdge, Ink: colors.GameResultPrimaryText},
			Secondary: Button{Face: flat(colors.GameResultKeyBg), Edge: colors.GameResultKeyBorder, Ink: colors.GameResultText},
			Danger:    resultDanger(colors), Radius: 6,
		},
		Research: Research{theme.ResearchOf(colors), 9},
		Replay:   Replay{theme.ReplayOf(colors), theme.RadiusSheet},
		Menu: ToolMenu{
			Tray: theme.ToolTray, TrayEdge: theme.ToolTrayBorder, Line: theme.ToolTrayLine,
			Key: Button{Face: down(theme.ToolKeyTop, theme.ToolKeyBottom), Edge: theme.ToolKeyBorder, Base: theme.ToolKeyEdge,
				Inner: theme.Gold.Alpha(0.6), Ink: theme.Ink},
			KeyOff: Button{Face: flat(theme.ToolKeyOff), Edge: theme.ToolKeyBorder, Base: theme.ToolKeyOffEdge,
				Inner: theme.ToolKeyOffEdge.Alpha(0.6), Ink: theme.ToolOffText},
			Danger: theme.Danger,
			Note:   Label{Face: flat(theme.ToolNoteBg), Edge: theme.ToolKeyBorder, Text: theme.ToolOffText},
		},
		Seals: [3]s.Color{theme.SealRed, theme.Ink, colors.Azure},
		Seal:  theme.Paper,

		PlayerCard: playerCard(colors, theme.PlayerCardRadius),
	}
}
