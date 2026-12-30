package skin

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/assets"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// chunxiao is 海棠春晓: a porcelain board with jade-like pieces over a lake in
// spring. It has no table; its plates lie over and under the board.
func chunxiao() *Skin {
	colors := theme.Skins["chunxiao"]
	ink, crimson, porcelain := theme.ChunxiaoInk, theme.ChunxiaoCrimson, theme.ChunxiaoPorcelain
	across := func(from, to s.Color) ui.LinearGradient { return ui.LinearGradient{Angle: 90, From: from, To: to} }
	mint := across(theme.GameChunxiaoPlateLeft, theme.GameChunxiaoPlateRight)
	peach := across(theme.GameChunxiaoPlateLeftTurn, theme.GameChunxiaoPlateRightTurn)
	peachClear := across(theme.GameChunxiaoPlateLeftTurn.Alpha(0.89), theme.GameChunxiaoPlateRightTurn.Alpha(0.89))

	piece := func(text, center, mid, edge, side, ring s.Color) Piece {
		// The draft's gradient ends at 0.78 of the piece's width from its
		// centre; this one at the farthest corner, 0.97 away.
		face := ui.RadialGradient{Center: ui.Point{X: 0.38, Y: 0.25}, Stops: []ui.GradientStop{{Color: center}, {Color: mid, At: 0.51}, {Color: edge, At: 0.8}}}
		return Piece{
			Thickness: theme.PorcelainSide, Side: side,
			Face: face, HiddenFace: face,
			Ring: ring, HiddenRing: ring, HiddenDot: side,
			Text:   text,
			Shadow: s.BoxShadow{Y: 4.2, Blur: 2.8, Color: theme.PieceChunxiaoShadow.Alpha(0.18)},
			Line:   text.Alpha(0.74), Sheen: theme.ChunxiaoPorcelain.Alpha(0.85),
			Blossom: text.Alpha(0.82), BlossomLight: porcelain,
		}
	}
	plate := Plate{
		Long: true,
		Face: mint, Edge: theme.GameChunxiaoPlateBorder, Base: theme.GameChunxiaoPlateBorder,
		Avatar: plateAvatar(colors), AvatarSize: theme.PlateAvatarLong, AvatarRing: theme.PlateAvatarRingLong,
		Badge: ui.Rect{X: theme.PlateBadgeLongX, Y: theme.PlateBadgeLongY, W: 2 * theme.PlateBadgeLong, H: 2 * theme.PlateBadgeLong},
		Name:  colors.GamePlateName, Rank: colors.GamePlateSub, Step: colors.GamePlateStep,
		Clock: Label{Text: colors.GamePlateClock},
	}
	turn := plate
	turn.Face, turn.Edge, turn.Base = peachClear, theme.GameChunxiaoPlateBorderTurn, s.Color{}
	turn.Rank, turn.Step, turn.Clock.Text = colors.GamePlateStepTurn, colors.GamePlateStepTurn, colors.GamePlateClockTurn
	turn.Turn = Label{Face: flat(theme.ChunxiaoCrimsonDeep), Text: porcelain}
	card, cardTurn := plate, turn
	card.Base, card.Line = s.Color{}, theme.GameChunxiaoCardLine
	cardTurn.Face, cardTurn.Edge, cardTurn.Line = peach, theme.GameChunxiaoCardBorderTurn, theme.GameChunxiaoCardLineTurn
	cardTurn.Rank, cardTurn.Step, cardTurn.Clock.Text = theme.GameChunxiaoCardTextTurn, theme.GameChunxiaoCardTextTurn, theme.GameChunxiaoCardTextTurn
	cardTurn.Turn.Face = flat(theme.GameChunxiaoCardStamp)

	outlined := Button{Face: flat(porcelain), Edge: ink, Ink: ink, Radius: theme.OverlayRadius}
	filled := Button{Face: flat(ink), Edge: ink, Ink: theme.ChunxiaoWhite, Radius: theme.OverlayRadius}
	danger := Button{Face: flat(theme.ChunxiaoCrimsonDeep), Edge: theme.ChunxiaoCrimsonEdge, Ink: theme.ChunxiaoWhite, Radius: theme.OverlayRadius}
	tool := Button{Face: peach, Edge: colors.GameToolBorder, Ink: colors.GameToolInk, Label: theme.GameChunxiaoToolText,
		Base: theme.GameChunxiaoToolShadow.Alpha(0.55), Depth: theme.KeyLongBase, Radius: theme.ToolRadius}
	key := Button{Face: mint, Edge: colors.GameKeyBorder, Base: theme.GameChunxiaoKeyShadow, Depth: theme.KeyLongBase, Ink: colors.GameKeyIcon, Radius: theme.RadiusFull}
	keyOn := key
	keyOn.Face, keyOn.Ink = flat(colors.GameKeyBgOpen), colors.GameKeyIconOpen

	profile := playerCard(colors, theme.PlayerCardRadiusLong, theme.PlayerCardButtonRadiusLong)
	profile.Branch, profile.Leaf = theme.PlayerCardChunxiaoBranch, theme.PlayerCardChunxiaoLeaf
	profile.Petal, profile.PetalLight, profile.Eye = theme.PlayerCardChunxiaoPetal, theme.PlayerCardChunxiaoPetalLight, theme.BoardChunxiaoBlossomEye
	return &Skin{
		SkinColors: colors,
		Stacked:    true,
		Scene: Scene{Picture: &Picture{data: assets.SceneChunxiao}, Wide: &Picture{data: assets.SceneChunxiaoWide}, Preview: &Picture{data: assets.PreviewChunxiao},
			Rough: &Picture{data: assets.RoughChunxiao}, WideRough: &Picture{data: assets.RoughChunxiaoWide}, Back: flat(theme.ChunxiaoMint),
			Mode: Label{Text: colors.GameTitleText}},
		Board: Board{
			Sides: theme.PorcelainSides, Top: theme.PorcelainSides, Bottom: theme.PorcelainBottom, Thickness: theme.PorcelainBase,
			Numbers: theme.PorcelainNumbers, Radius: theme.PorcelainRadius,
			Porcelain: &Porcelain{
				Base: theme.BoardChunxiaoBase,
				Gold: ui.LinearGradient{Angle: 141, Stops: []ui.GradientStop{{Color: theme.BoardChunxiaoRim1}, {Color: theme.BoardChunxiaoRim2, At: 0.45}, {Color: theme.BoardChunxiaoRim3, At: 0.72}, {Color: theme.BoardChunxiaoRim4, At: 1}}},
				Band: theme.BoardChunxiaoBand,
				Face: ui.RadialGradient{Stops: []ui.GradientStop{{Color: theme.BoardChunxiaoFaceCenter}, {Color: theme.BoardChunxiaoFaceMid, At: 0.7}, {Color: theme.BoardChunxiaoFaceEdge, At: 1}}},

				Frame:   theme.BoardChunxiaoFrame,
				Blossom: theme.BoardChunxiaoBlossom, BlossomEye: theme.BoardChunxiaoBlossomEye,
				Veil: theme.BoardChunxiaoVeil, Badge: theme.GameChunxiaoChatAccent, Mark: theme.ChunxiaoMint,
			},
			LineLight:  porcelain.Alpha(0.45),
			River:      colors.BoardRiver,
			Coordinate: colors.BoardCoord,
		},
		Red:   piece(colors.PieceRed, theme.PieceChunxiaoRedCenter, theme.PieceChunxiaoRedMid, theme.PieceChunxiaoRedEdge, theme.PieceChunxiaoRedSide, theme.PieceChunxiaoRedRing),
		Black: piece(colors.PieceBlack, theme.PieceChunxiaoBlackCenter, theme.PieceChunxiaoBlackMid, theme.PieceChunxiaoBlackEdge, theme.PieceChunxiaoBlackSide, theme.PieceChunxiaoBlackRing),
		Hold:  Hold{Unit: theme.BoardPitch / float32(theme.PorcelainPitch), Radius: theme.PorcelainPieceRadius, Top: theme.PorcelainHoldTop, Shade: theme.PorcelainShadowOpacity},
		Marks: Marks{
			Last:       colors.GameMarkLast,
			Selected:   colors.GameMarkSelect,
			Target:     theme.MarkMoveDot,
			TargetEdge: theme.MarkMoveDotEdge,
			Capture:    colors.MarkCapture,
			Check:      colors.GameMarkCheck,
			PickRing:   theme.MarkPickRing,
			Glow:       glow(),
			Shadow:     theme.BoardPieceShadow,
		},
		Side: Side{Face: porcelain.Alpha(0.9), Edge: theme.GameChunxiaoPlateBorder, Text: theme.GameChunxiaoChatText, Sub: theme.ChunxiaoInkMuted, Radius: theme.CardRadius,
			Line: theme.GameChunxiaoSideLine, Rule: theme.GameChunxiaoSideRule,
			Action: Button{Face: flat(theme.GameChunxiaoActionBg), Edge: theme.GameChunxiaoActionBorder, Ink: ink, Radius: theme.OverlayRadius},
			End:    danger},
		Chat: Chat{Text: theme.GameChunxiaoChatText, Sub: theme.ChunxiaoInkMuted, Line: theme.GameChunxiaoChatAccent.Alpha(0.35),
			Theirs: theme.GameChunxiaoChatTheirs, Mine: theme.GameChunxiaoPlateRightTurn, MineText: theme.GameChunxiaoChatMineText,
			Phrase: porcelain.Alpha(0), PhraseEdge: theme.GameChunxiaoChatAccent.Alpha(0.8)},
		Plate: plate, PlateTurn: turn, Card: card, CardTurn: cardTurn,
		Mine:    Label{Face: flat(colors.GameBubbleBgMe), Edge: colors.GameBubbleBorderMe, Text: colors.GameBubbleTextMe},
		Theirs:  Label{Face: flat(colors.GameBubbleBg), Edge: colors.GameBubbleBorder, Text: colors.GameBubbleText},
		Grouped: true,
		Tool:    tool, ToolOn: tool, ToolSmall: true,
		Key: key, KeyOn: keyOn,

		KeySize: theme.KeyLong, KeyInset: theme.KeyLongInset,
		Unread: Label{Face: flat(colors.GameKeyDot), Edge: colors.GameKeyDotEdge},
		Overlay: Overlay{Scrim: theme.Scrim, Face: porcelain, Edge: ink, Text: ink,
			Own: true, Sub: theme.ChunxiaoInkMuted, Line: theme.GameChunxiaoPlateBorder.Alpha(0.6),
			SheetEdge: theme.ChunxiaoSheetBorder, SheetRadius: theme.RadiusSheetChunxiao,
			Primary: filled, Secondary: outlined, Danger: danger,
			Won: crimson, Drawn: colors.AzureText, Lost: theme.ChunxiaoInkMuted},
		Result: Result{
			Wash: colors.GameResultWash, Text: colors.GameResultText, Sub: colors.GameResultSub, Score: colors.GameResultAccent,
			Edge: colors.GameResultEdge, Track: colors.GameResultTrack, Bar: colors.GameResultBar,
			Primary:   Button{Face: down(colors.GameResultPrimaryTop, colors.GameResultPrimaryBottom), Edge: ink, Ink: colors.GameResultPrimaryText},
			Secondary: Button{Face: flat(colors.GameResultKeyBg), Edge: colors.GameResultKeyBorder, Ink: colors.GameResultText},
			Danger:    resultDanger(colors), Radius: theme.OverlayRadius,
		},
		Research: Research{theme.ResearchOf(colors), 13},
		Replay:   Replay{theme.ReplayOf(colors), theme.RadiusPanelChunxiao},
		// Ink keys on the porcelain tray, without faces of their own.
		Menu: ToolMenu{
			Tray: porcelain, TrayEdge: ink, Line: ink.Alpha(0.3),
			Key: Button{Ink: ink}, KeyOff: Button{Ink: theme.ToolOffText},
			Danger: crimson,
			Note:   Label{Face: flat(porcelain), Edge: ink.Alpha(0.55), Text: theme.ToolOffText},
		},
		Seals: [3]s.Color{crimson, ink, colors.Azure},
		Seal:  porcelain,

		PlayerCard: profile,
	}
}
