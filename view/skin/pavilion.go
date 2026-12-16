package skin

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// pavilion is 山亭夜弈: a wooden board on a dark table, in a pavilion at dusk.
func pavilion() *Skin {
	colors := theme.Skins["shanting"] // the Design System's id of this skin
	lacquer := down(s.Hex("#27413c"), s.Hex("#15292a"))
	gilt := s.Hex("#c9a45a")
	cream := s.Hex("#fbf6e6")
	black := s.Hex("#000000")

	piece := func(text, ring, hiddenRing s.Color) Piece {
		return Piece{
			Side:       s.Hex("#b47a42"),
			Rim:        ui.LinearGradient{Angle: 140, Stops: even([]s.Color{s.Hex("#f8dfb5"), s.Hex("#e6b679"), s.Hex("#c38a4f")})},
			RimEdge:    s.Hex("#a8743f"),
			Face:       lit(ui.GradientStop{Color: s.Hex("#f4d8ab")}, ui.GradientStop{Color: s.Hex("#e9c48e"), At: 1}),
			HiddenFace: lit(ui.GradientStop{Color: s.Hex("#e3b97c")}, ui.GradientStop{Color: s.Hex("#cf9d5e"), At: 1}),
			FaceEdge:   s.Hex("#b88450"),
			Ring:       ring,
			HiddenRing: hiddenRing,
			Text:       text,
			TextLight:  s.Hex("#fff6e2").Alpha(0.55),
			Shadow:     theme.ShadowPiece,
		}
	}
	tool := Button{
		Face: down(cream, s.Hex("#e2d6b4")), Edge: s.Hex("#b89a5c"), Base: black.Alpha(0.45),
		Inner: gilt.Alpha(0.7), Ink: theme.Ink,
	}
	key := Button{
		Face: flat(theme.Ink), Edge: theme.PlaqueGold, Base: s.Hex("#06100f"),
		Inner: theme.PlaqueText.Alpha(0.3), Ink: theme.PlaqueText,
	}

	return &Skin{
		SkinColors: colors,
		Scene: Scene{
			// The average colours of the sketch bg-game-pavilion.jpg where it shows.
			Back: ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
				{Color: s.Hex("#525856")}, {Color: s.Hex("#838178"), At: 0.13},
				{Color: s.Hex("#252a2b"), At: 0.89}, {Color: s.Hex("#1f2426"), At: 1},
			}},
			Mode: Label{Face: lacquer, Edge: theme.PlaqueGold, Text: theme.PlaqueText},
		},
		Table: Table{
			Top: down(s.Hex("#2a1c16"), s.Hex("#412c22"), s.Hex("#2a1c16")),
			Light: ui.RadialGradient{Center: ui.Point{X: 0.5, Y: 0.42}, Stops: []ui.GradientStop{
				{Color: s.Hex("#ffdca0").Alpha(0.26)}, {Color: s.Hex("#ffdca0").Alpha(0.07), At: 0.6}, {Color: black.Alpha(0.28), At: 1},
			}},
			Edge:      s.Hex("#120c0a"),
			Highlight: s.Hex("#c9a585").Alpha(0.7),
			Inlay:     s.Hex("#b8935a").Alpha(0.5),
			Apron:     down(s.Hex("#231712"), s.Hex("#3a271e")),
			Leg:       ui.LinearGradient{Angle: 90, Stops: even([]s.Color{s.Hex("#4a3226"), s.Hex("#2e1f18"), s.Hex("#170f0c")})},
			LegEdge:   s.Hex("#0d0907"),
		},
		Board: Board{
			Face:        ui.LinearGradient{From: theme.BoardWoodLight, To: theme.BoardWoodDark, Angle: 135},
			Edge:        s.Hex("#8a6a3c"),
			Highlight:   s.Hex("#fff6dc").Alpha(0.7),
			Side:        down(s.Hex("#b08a52"), s.Hex("#7c5c31")),
			Frame:       theme.Gold,
			Corner:      s.Hex("#5c3d1e"),
			CornerEdge:  s.Hex("#2a1a0b"),
			CornerLight: s.Hex("#c9a05a").Alpha(0.8),
			LineLight:   s.Hex("#fff6dc").Alpha(0.5),
			River:       s.Hex("#4a3520"),
			Coordinate:  s.Hex("#fbeecb"),
			Shadow:      black.Alpha(0.55),
		},
		Red:   piece(colors.PieceRed, colors.PieceRed, colors.PieceRed),
		Black: piece(colors.PieceBlack, s.Hex("#6b4a33"), theme.PieceHiddenBlack),
		Marks: Marks{
			Last:       theme.Danger,
			Selected:   s.Hex("#ffd98a"),
			Target:     theme.Ink,
			TargetEdge: s.Hex("#ffe9b8"),
			Check:      s.Hex("#ff5a44"),
			CheckLabel: Label{Face: flat(theme.SealRed), Text: s.Hex("#fff3d6")},
		},
		Plate: Plate{
			Face: lacquer, Edge: theme.PlaqueGold,
			Avatar: s.Hex("#8a6b33"), AvatarEdge: gilt,
			Name: theme.PlaqueText, Rank: s.Hex("#a9b8a8"), Step: s.Hex("#a9b8a8"),
			Clock: Label{Face: flat(s.Hex("#0d1c1b")), Edge: s.Hex("#3c5852"), Text: s.Hex("#cfd8cc")},
		},
		PlateTurn: Plate{
			Face: down(s.Hex("#fff6dd"), s.Hex("#ecd9a8")), Edge: s.Hex("#b98f3e"), Glow: s.Hex("#ffcf7a").Alpha(0.5),
			Avatar: s.Hex("#e9c26c"), AvatarEdge: s.Hex("#fff3cf"), Halo: s.Hex("#ffd98a").Alpha(0.9),
			Name: theme.BtnEdge, Rank: s.Hex("#5c6b5a"), Step: s.Hex("#8a5a1e"),
			Clock: Label{Face: flat(theme.BtnEdge), Edge: s.Hex("#0b1815"), Text: s.Hex("#ffe9b8")},
		},
		Mine:   Label{Face: flat(theme.Ink), Edge: theme.PlaqueGold, Text: theme.PlaqueText},
		Theirs: Label{Face: flat(cream), Edge: gilt, Text: theme.Ink},
		Tool:   tool, ToolOn: tool,
		Key: key, KeyOn: key,
		Unread:    Label{Face: flat(theme.SealRed), Edge: s.Hex("#fff3d6")},
		Overlay:   Overlay{Scrim: theme.Scrim, Face: theme.Paper, Edge: s.Hex("#cdbf9c"), Text: theme.Ink},
		Primary:   Button{Face: flat(theme.Ink), Base: theme.BtnEdge, Inner: theme.BtnInnerLine, Ink: theme.BtnText},
		Secondary: Button{Face: flat(theme.Paper), Edge: theme.BtnSecondaryBorder, Base: theme.BtnSecondaryEdge, Ink: theme.Ink},
		Danger:    Button{Face: flat(theme.Danger), Base: theme.BtnDangerEdge, Inner: theme.BtnInnerLine, Ink: theme.BtnText},
	}
}
