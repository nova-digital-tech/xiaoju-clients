package theme

import "github.com/egoist/mygo/style"

// The colours of the rank badge (等级徽章, visual spec 3.7) besides the base
// colours of its tiers, which are tokens: those of its sample page,
// materials/design/ui/badge.html in the workspace. The Design System has no
// tokens for them.
var (
	// RankBase is the base colour of each tier, lowest first.
	RankBase = [8]style.Color{Rank1, Skins["shanting"].Azure, Rank3, Rank4, QingxiCinnabar, Rank6, Rank7, SealRed}
	RankMute = style.Hex("#6b6455") // mixed into a base, 18%, to dull it
	// RankMetal is the frame's metal, light to dark: bronze (tiers 1–2),
	// white bronze (3–5) and old gold (6–8).
	RankMetal = [3][3]style.Color{
		{style.Hex("#c2a66c"), style.Hex("#8f7742"), style.Hex("#5f4c26")},
		{style.Hex("#e4d6b0"), style.Hex("#b9a57c"), style.Hex("#7b6842")},
		{style.Hex("#ecca6e"), style.Hex("#c0922e"), style.Hex("#7d5a14")},
	}
	// RankLine is the colour of the fine lines on each metal; on old gold
	// it is also the object's.
	RankLine   = [3]style.Color{style.Hex("#d2bd88"), style.Hex("#eee0bc"), style.Hex("#f0d58c")}
	RankAccent = style.Hex("#e9d9a0") // the coloured line of tier 5's opening
	RankObject = style.Hex("#f1e9d2") // the object on bronze and white bronze
	RankShade  = style.Hex("#000000") // mixed in for shadows
	RankShine  = style.Hex("#ffffff")
	RankGem    = style.Hex("#b3261c")
	RankJade   = style.Hex("#6f9c86")
	RankCord   = style.Hex("#3a2a1c")
	RankKnot   = style.Hex("#2a1c10")
	RankTassel = style.Hex("#a8321f")
	// RankNail is the plum nail of a sub-rank: dark, gold, light gold and its
	// shine.
	RankNail = [4]style.Color{style.Hex("#33200a"), style.Hex("#b98c2c"), style.Hex("#e2bf62"), style.Hex("#fff6d0")}
	// The empty badge of an account not rated yet: its metal, light to dark,
	// its edge, face and dashed ring.
	RankUnratedMetal = [3]style.Color{style.Hex("#b9a78c"), style.Hex("#8f7c61"), style.Hex("#66553f")}
	RankUnratedEdge  = style.Hex("#4f402c")
	RankUnratedFace  = style.Hex("#d6cbb4")
	RankUnratedDash  = style.Hex("#8a775c")
)
