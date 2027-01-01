package component

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// The mouse's feedback on the pages with a board and on their panels (visual
// spec 3.6.2). A key there is a Key, and inside its face, before anything
// else, it makes the layers of what it is. As off those pages, MyGo tells a
// mouse from a finger and drops the hover under a dialog; a disabled key has
// neither hand nor hover.

var gameFade = fade(ui.Animation{Duration: theme.GameHoverTime})

// GameFeedback is Feedback in the times of the game pages.
func GameFeedback(moves bool, over, pressed s.Attr) s.Attr {
	return feedback(gameFade, gameFade, moves, over, pressed)
}

// gameWash is a layer under what a key holds: seen while the mouse is on the
// key (over), or while it is pressed.
func gameWash(over bool, look ...s.Attr) ui.Element {
	on := s.Of()
	if over {
		on = shown
	}
	return ui.Box().AccessHidden(true).Style(layer, s.Opacity(0), s.Of(look...), GameFeedback(false, on, shown))
}

var pressDark = s.Background(theme.Ink.Alpha(theme.GameKeyDark))

// KeyLit makes the feedback of a key with a face of its own: lighter under the
// mouse, darker while pressed. look is the face's radius.
func KeyLit(look ...s.Attr) {
	gameWash(true, s.Background(theme.Paper.Alpha(theme.GameKeyLight)), s.Of(look...))
	gameWash(false, pressDark, s.Of(look...))
}

// IconLit makes the feedback of a key that is an icon alone: a warm base with
// a light edge.
func IconLit(look ...s.Attr) {
	gameWash(true, s.Radius(theme.GameIconRadius), s.Background(theme.GameHoverWash), s.BorderWidth(1), s.BorderColor(theme.GameHoverGlow), s.Of(look...))
	gameWash(false, s.Radius(theme.GameIconRadius), pressDark, s.Of(look...))
}

// RowLit makes the feedback of a row on a game's panel: a menu's line, a move
// of the list.
func RowLit(look ...s.Attr) {
	gameWash(true, s.Background(theme.GameHoverWash), s.Of(look...))
	gameWash(false, pressDark, s.Of(look...))
}

// GoldEdge makes the feedback of 沙盘 and the like beside the board: a gold
// edge, and nothing grows.
func GoldEdge(look ...s.Attr) { GlowEdge(s.Of(), look...) }

// GlowEdge is GoldEdge for a key that glows: glow is its light under the mouse.
func GlowEdge(glow s.Attr, look ...s.Attr) {
	gameWash(true, s.Background(theme.Paper.Alpha(theme.GameKeyLight/2)), s.BorderWidth(1.5), s.BorderColor(theme.GameHoverGold), glow, s.Of(look...))
	gameWash(false, pressDark, s.Of(look...))
}

// ActionLit makes the feedback of 求和, 悔棋 and a quick phrase: the skin's own
// two faces, with the light edge.
func ActionLit(keys func() skin.Keys, look ...s.Attr) {
	gameWash(true, s.BorderWidth(1), s.Dynamic(func() s.Attr {
		k := keys()
		return s.Of(s.Background(k.ActionHover), s.BorderColor(k.RiskEdgeHover))
	}), s.Of(look...))
	gameWash(false, s.Dynamic(func() s.Attr { return s.Background(keys().ActionPressed) }), s.Of(look...))
}

// RiskLit makes the face of a key that ends or destroys (认输, 退出, 举报,
// 删除, a danger confirm), whatever the key's own colours: the skin's red, under
// the mouse lighter with a light edge, darker while pressed. The face itself
// takes RiskOff.
func RiskLit(keys func() skin.Keys, look ...s.Attr) {
	ui.Box().AccessHidden(true).Style(layer, s.BorderWidth(1), s.Of(look...), s.Dynamic(func() s.Attr {
		k := keys()
		return s.Of(s.Background(k.Risk), s.BorderColor(k.RiskEdge))
	}))
	gameWash(true, s.BorderWidth(1), s.Dynamic(func() s.Attr {
		k := keys()
		return s.Of(s.Background(k.RiskHover), s.BorderColor(k.RiskEdgeHover))
	}), s.Of(look...))
	gameWash(false, s.Dynamic(func() s.Attr { return s.Background(keys().RiskPressed) }), s.Of(look...))
}

// RiskOff is the style of the face of a RiskLit key: its ink, and disabled
// its own colour, fainter.
var RiskOff = s.Of(s.TextColor(theme.GameRiskText), s.Disabled(s.Opacity(theme.GameKeyOff)))
