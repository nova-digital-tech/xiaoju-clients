package component

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// The mouse's feedback off the game pages (visual spec 3.6.1): a hand on what
// takes a press, and a look by what it is: a list row, an option, an icon, a
// card, an avatar, a button. A game's pages and panels have their own, in
// gamehover.go. Everything here is a style of the Pressable's group: MyGo tells
// a mouse from a finger, drops the hover under a dialog and as the mouse
// leaves, and draws again only while a look changes.

// Hand is the mouse's shape on what takes a press.
var Hand = s.Of(s.Cursor(s.CursorPointer), s.Disabled(s.Cursor(s.CursorDefault)))

// Key is a Pressable: the name the pages off the game use.
func Key(onClick func()) ui.Element { return Pressable(onClick) }

// Dip is Sink off the game pages: with less motion asked for, what is inside
// stays where it is. A list row takes neither: its ink says it is pressed.
func Dip() s.Attr {
	c := ui.Current()
	return s.Dynamic(func() s.Attr {
		if c.Preferences().ReduceMotion {
			return s.Of()
		}
		return Sink
	})
}

func fade(d ui.Animation) s.Attr {
	return ui.Animate(&ui.Transition{Opacity: true, Colors: true, Shadow: true, Pose: true, Animation: d})
}

var (
	fadeIn    = fade(ui.Animation{Duration: theme.HoverIn})
	fadeOut   = fade(ui.Animation{Duration: theme.HoverOut})
	fadePress = fade(ui.Animation{Duration: theme.HoverPress})
)

// Feedback is a style of something inside a Key: over while the mouse is on
// the Key, pressed while it is pressed, in the times of the visual spec. A
// window that is not the active one shows no hover. With less motion asked for
// nothing fades, and what moves (moves true) stays where it is.
func Feedback(moves bool, over, pressed s.Attr) s.Attr {
	return feedback(fadeIn, fadeOut, moves, over, pressed)
}

func feedback(fadeIn, fadeOut s.Attr, moves bool, over, pressed s.Attr) s.Attr {
	c := ui.Current()
	active := c.WindowActive()
	return s.Dynamic(func() s.Attr {
		still, on := c.Preferences().ReduceMotion, active.Get()
		switch {
		case still && moves:
			return s.Of()
		case still && !on:
			return s.GroupPressed(pressed)
		case still:
			return s.Of(s.GroupHover(over), s.GroupPressed(pressed))
		case !on:
			return s.Of(fadeOut, s.GroupPressed(pressed, fadePress))
		}
		return s.Of(fadeOut, s.GroupHover(over, fadeIn), s.GroupPressed(pressed, fadePress))
	})
}

var (
	layer = s.Of(s.Position(s.Absolute), s.Insets(0))
	shown = s.Opacity(1)
)

// wash is a layer under what a Key holds, seen while the mouse is on it (over)
// or while it is pressed.
func wash(over bool, look ...s.Attr) ui.Element {
	on := s.Of()
	if over {
		on = shown
	}
	return ui.Box().AccessHidden(true).Style(layer, s.Opacity(0), s.Of(look...), Feedback(false, on, shown))
}

func rowInk(c s.Color) ui.LinearGradient {
	return ui.LinearGradient{Angle: 90, Stops: []ui.GradientStop{
		{Color: c.Alpha(0)}, {Color: c.Alpha(theme.HoverRowSide), At: 0.27}, {Color: c.Alpha(theme.HoverRowPeak), At: 0.5},
		{Color: c.Alpha(theme.HoverRowSide), At: 0.73}, {Color: c.Alpha(0), At: 1},
	}}
}

// The gradients are made once: a layer only refers to them.
var (
	rowWash = ui.GradientFill(rowInk(theme.Ink))
	// The stops of the visual draft are along a radius to the light's edge;
	// MyGo's reach the box's corner, √2 times as far.
	avatarGlow = ui.GradientFill(ui.RadialGradient{Stops: []ui.GradientStop{
		{Color: theme.HoverAvatarGlowInner.Alpha(0), At: 0.61 / math.Sqrt2},
		{Color: theme.HoverAvatarGlowInner.Alpha(0.72), At: 0.62 / math.Sqrt2},
		{Color: theme.HoverAvatarGlowMid.Alpha(0.55), At: 0.77 / math.Sqrt2},
		{Color: theme.HoverAvatarGlowOuter.Alpha(0.17), At: 0.92 / math.Sqrt2},
		{Color: theme.HoverAvatarGlowEdge.Alpha(0), At: 1 / math.Sqrt2},
	}})
)

// RowWash makes the feedback of a list row (功能行): ink across the whole
// line, and more of it while pressed, in red for what cannot be undone. It is
// the first thing made inside the row's Key. The arrow at the row's end takes
// NextShift.
func RowWash(danger bool) {
	wash(true, rowWash)
	ink := theme.Ink
	if danger {
		ink = theme.HoverDanger
	}
	wash(false, s.Background(ink.Alpha(theme.HoverRowPress)))
}

// NextShift moves a row's arrow right while the mouse is on the row.
func NextShift() s.Attr { return Feedback(true, s.X(theme.HoverArrowShift), s.Of()) }

// OptionWash makes the feedback of an option or a text key: a light wash under
// it, c one of theme.HoverOptionWash, HoverOptionWashOnInk and
// HoverOptionWashDanger.
func OptionWash(c func() s.Color, look ...s.Attr) ui.Element {
	return wash(true, s.Radius(theme.HoverOption), s.Dynamic(func() s.Attr { return s.Background(c()) }), s.Of(look...))
}

// PlainWash is OptionWash on the page's own ground.
func PlainWash(look ...s.Attr) ui.Element {
	return OptionWash(func() s.Color { return theme.HoverOptionWash }, look...)
}

// IconWash makes the feedback of a key that is an icon alone: a round base
// under it, side wide at most, in the Key's middle.
func IconWash(side float32) ui.Element {
	side = min(side, theme.HoverIconDisc)
	return ui.Box().AccessHidden(true).Style(s.Position(s.Absolute), s.Left(s.Percent(50)), s.Top(s.Percent(50)), s.Margin(-side/2, 0, 0, -side/2),
		s.Size(s.Px(side), s.Px(side)), s.Radius(theme.RadiusFull), s.Background(theme.HoverIconWash), s.Opacity(0), Feedback(false, shown, shown))
}

// AvatarFace holds an avatar that takes a press, made by face inside a Key: a
// warm light around it and the face lighter under the mouse, and the face
// smaller while pressed. What stands beside the avatar stays outside.
func AvatarFace(face func()) ui.Element {
	return ui.Box().Children(func() {
		ui.Box().AccessHidden(true).Style(s.Position(s.Absolute), s.Insets(-theme.HoverAvatarReach), avatarGlow, s.Opacity(0), Feedback(false, shown, shown))
		ui.Box().Style(Feedback(true, s.Of(), s.Scale(theme.HoverAvatarPress))).Children(func() {
			face()
			ui.Box().AccessHidden(true).Style(layer, s.Radius(theme.RadiusFull), s.Background(theme.Paper.Alpha(theme.HoverAvatarLight)), s.Opacity(0), Feedback(false, shown, s.Of()))
		})
	})
}

// CardEdge makes the feedback of a card: its edge in gold and a light wash
// under the mouse, darker while pressed. It is made inside the card's face,
// over what else that holds, whose border is out wide and whose corners are radius; cut,
// when not nil, draws what the face's shape lacks, as a ticket's notches. The
// face itself takes CardLift.
func CardEdge(out, radius float32, cut func(p *ui.Painter, r ui.Rect)) {
	ui.Box().AccessHidden(true).Style(s.Position(s.Absolute), s.Insets(-out), s.ZIndex(1), s.Opacity(0), Feedback(false, shown, shown)).Draw(func(p *ui.Painter, r ui.Rect) {
		p.Fill(r, theme.HoverCardWash, radius)
		p.Border(r, theme.HoverEdge, theme.HoverCardEdge, radius)
		if cut != nil {
			cut(p, r)
		}
	})
	wash(false, s.Insets(-out), s.ZIndex(1), s.Radius(radius), s.Background(theme.Ink.Alpha(1-theme.LitPressed)))
}

// CardLift is the shadow of a card's face under the mouse, over those it has.
func CardLift(has ...s.BoxShadow) s.Attr {
	return Feedback(false, s.Shadow(theme.HoverCardLift, has...), s.Of())
}

// FaceLit lights the face of a key that looks like a button, whose ground is
// c, by k under the mouse (theme.LitPrimary and the like), and darkens it
// while pressed.
func FaceLit(c s.Color, k float32) s.Attr {
	return Feedback(false, s.Background(theme.Lit(c, k)), s.Background(theme.Lit(c, k*theme.LitPressed)))
}
