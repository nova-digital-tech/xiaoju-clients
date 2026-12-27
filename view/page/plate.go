package page

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// clockTick is how often a running clock's text changes.
const clockTick = 250 * time.Millisecond

// clockString shows ms left as minutes and seconds, rounded up: 0:00 only
// when the time is out.
func clockString(ms int64) string {
	sec := max(0, (ms+999)/1000)
	return fmt.Sprintf("%d:%02d", sec/60, sec%60)
}

func sideName(c rules.Color) string {
	if c == rules.Red {
		return locales.SideRed()
	}
	return locales.SideBlack()
}

// modeLabel is the label of the kind of game at the top of a game page. On a
// skin without a face for it the text stands by itself, larger, more so in a
// wide window.
func modeLabel(e Env, title func() string, wide func() bool) {
	mode := ui.Row().Style(s.AlignSelf(s.Center), s.Justify(s.Center), s.MinWidth(theme.TitleTag), s.PaddingX(theme.Space16), s.Radius(theme.RadiusFull))
	paint(mode, func() skin.Label { return e.Skin.Get().Scene.Mode }, func(p *ui.Painter, r ui.Rect, l skin.Label) {
		p.FillGradient(r, l.Face, r.H/2)
		p.Border(r, l.Edge, 1, r.H/2)
	})
	mode.Children(func() {
		ui.Text(title).Style(s.Dynamic(func() s.Attr {
			l, size := e.Skin.Get().Scene.Mode, theme.Title12
			switch {
			case l.Edge.A > 0:
			case wide():
				size = theme.Text16
			default:
				size = theme.Text14
			}
			return s.Of(component.TextStyle(size), s.FontWeight(s.Semibold), s.TextColor(l.Text))
		}))
	})
}

// paint draws el from what look reads of signals, again when it changes.
func paint[T any](el ui.Element, look func() T, draw func(*ui.Painter, ui.Rect, T)) {
	var now T
	el.Draw(func(p *ui.Painter, r ui.Rect) { draw(p, r, now) })
	ui.Effect(func() {
		now = look()
		el.Repaint()
	})
}

// grow is r with d more on every side.
func grow(r ui.Rect, d float32) ui.Rect {
	return ui.Rect{X: r.X - d, Y: r.Y - d, W: r.W + 2*d, H: r.H + 2*d}
}

// lastSeconds is how many whole seconds of ms are left, counted up, while a
// player is in the last ten; 0 before, and once the time is out.
func lastSeconds(ms int64) int {
	if ms <= 0 || ms > 10_000 {
		return 0
	}
	return int((ms + 999) / 1000)
}

// countdown returns how many of the user's last ten seconds are left, 0
// outside them, and makes each of them heard while the page is seen
// (Env.seen): a second that came while it was not is never made up for.
func countdown(e Env, seen func() bool, clock func() (main, step string, low int)) func() int {
	urgent := func() int { _, _, low := clock(); return low }
	ui.Watch(urgent, func(now, _ int) {
		if now > 0 && ui.Untrack(seen) {
			e.Countdown(now)
		}
	})
	return urgent
}

// plateForm is the room a plate has.
type plateForm int

const (
	plateShort plateForm = iota // half a row
	plateLong                   // a whole row
	plateCard                   // a card in the left panel of a Stacked skin
)

// plate is a player's name plate, lit while turn says it is the player's.
//
// clock gives the main time and the move time shown at its right, "" for
// none; they keep their room, and the name and note give way. low, above
// zero, is how many of the player's last ten seconds are left: the times are
// red then. onAvatar, which may be nil, opens the player's card: the avatar,
// the name and the note are then one button, with a badge that says so. tight,
// nil for never, lowers a plateCard to one row while a card is open.
func plate(e Env, form plateForm, tight, turn func() bool, avatar func() *string, name, note func() string, clock func() (main, step string, low int), onAvatar func()) {
	tightly := func() bool { return tight != nil && tight() }
	look := func() skin.Plate {
		tightly() // what is drawn changes with it
		k := e.Skin.Get()
		switch {
		case form == plateCard && turn():
			return k.CardTurn
		case form == plateCard:
			return k.Card
		case turn():
			return k.PlateTurn
		}
		return k.Plate
	}
	large := func() bool { return form == plateLong && look().Long }
	// size is a step of the type scale, or on a large plate its own size.
	size := func(t theme.TextStyle, own float32) s.Attr {
		return s.Dynamic(func() s.Attr {
			t := t
			if large() {
				t.LineHeight += own - t.Size
				t.Size = own
			}
			return component.TextStyle(t)
		})
	}
	// ink is a time's colour: the plate's own, red in the last seconds.
	ink := func(own func() s.Color) s.Attr {
		return s.Dynamic(func() s.Attr {
			if _, _, low := clock(); low > 0 {
				return s.TextColor(e.Skin.Get().Marks.Check)
			}
			return s.TextColor(own())
		})
	}
	mainTime := func() string { main, _, _ := clock(); return main }
	stepTime := func() string { _, step, _ := clock(); return step }
	rank := func() s.Attr { return s.TextColor(look().Rank) }

	box := ui.Row()
	if form == plateCard {
		box = ui.Column()
	}
	box.Label(func() string {
		if turn() {
			return name() + " " + locales.ToMove()
		}
		return name()
	})
	paint(box, look, func(p *ui.Painter, r ui.Rect, k skin.Plate) {
		radius := float32(theme.RadiusMd)
		switch {
		case form == plateCard:
			radius = theme.PlateCardRadius
		case k.Long:
			radius = theme.PlateRadiusLong
		}
		if k.Glow.A > 0 {
			p.Shadow(r, radius, 0, 0, theme.Space8, 0, k.Glow)
		}
		p.Fill(ui.Rect{X: r.X, Y: r.Y + theme.PlateBaseLong, W: r.W, H: r.H}, k.Base, radius)
		p.FillGradient(r, k.Face, radius)
		p.Border(r, k.Edge, 1, radius)
		if form == plateCard && !tightly() && mainTime() != "" {
			y := r.Y + theme.PlateCardHead
			p.Line(r.X+theme.Space16, y, r.X+r.W-theme.Space16, y, 1, k.Line)
		}
	})
	face := func() {
		frame := func(r ui.Rect) ui.Rect { return grow(r, theme.PlateAvatarOut) }
		ring := ui.Box().Style(s.NoShrink(true), s.Dynamic(func() s.Attr { return s.Padding(look().AvatarRing) }))
		if onAvatar != nil {
			ring.Style(s.GroupPressed(s.Scale(theme.PlateAvatarDown)))
		}
		paint(ring, look, func(p *ui.Painter, r ui.Rect, k skin.Plate) {
			component.DrawAvatarFrame(p, frame(r), k.Avatar)
			halo := grow(r, theme.PlateHaloGap)
			p.Border(halo, k.Halo, theme.PlateHalo, halo.H/2)
		})
		over := s.Of(s.Position(s.Absolute), s.Insets(0))
		ring.Children(func() {
			component.AvatarSized(func() float32 { return look().AvatarSize - 2*look().AvatarRing }, avatar)
			if onAvatar != nil {
				ui.Box().AccessHidden(true).Style(over, s.Radius(theme.RadiusFull), s.Opacity(0), s.GroupHover(s.Opacity(1)),
					s.Dynamic(func() s.Attr { return s.Background(look().Avatar.Light.Alpha(theme.PlateAvatarHint)) }))
			}
			paint(ui.Box().AccessHidden(true).Style(over), look, func(p *ui.Painter, r ui.Rect, k skin.Plate) {
				component.DrawAvatarLight(p, frame(r), k.Avatar)
				if onAvatar != nil {
					component.DrawInfoBadge(p, r.X+r.W/2+k.Badge.X, r.Y+r.H/2+k.Badge.Y, k.Badge.W/2, k.Avatar)
				}
			})
		})
	}
	// identity is the avatar with names beside it: one button where a press
	// opens the player's card. It is no wider than what it shows.
	identity := func(gap float32, names func()) {
		who := ui.Row()
		if onAvatar != nil {
			who = component.Pressable(onAvatar).Label(func() string { return locales.PlayerOf(name()) }).Style(s.Cursor(s.CursorPointer), s.MinHeight(theme.SideKey), s.Radius(theme.RadiusMd))
		}
		who.Style(s.NoShrink(false), s.Shrink(1), s.MinWidth(0), s.Align(s.Center), s.Justify(s.Start), s.Gap(gap)).Children(func() {
			face()
			ui.Column().Style(s.Shrink(1), s.MinWidth(0)).Children(names)
		})
	}
	// stamp marks the turn on a plate that does not light up.
	stamp := func(w, h float32, size theme.TextStyle) {
		mark := ui.Row().AccessHidden(true).Style(s.NoShrink(true), s.Size(s.Px(w), s.Px(h)), s.Align(s.Center), s.Justify(s.Center))
		paint(mark, func() skin.Label { return look().Turn }, func(p *ui.Painter, r ui.Rect, l skin.Label) { p.FillGradient(r, l.Face, r.H/2) })
		mark.Children(func() {
			ui.Text(locales.TurnStamp).Style(component.TextStyle(size), s.FontWeight(s.Semibold), s.Dynamic(func() s.Attr { return s.TextColor(look().Turn.Text) }))
		})
	}

	if form == plateCard {
		of := func(t theme.TextStyle, size float32) s.Attr {
			t.LineHeight += size - t.Size
			t.Size = size
			return component.TextStyle(t)
		}
		serif := s.Of(component.Font(theme.FamilyVs), s.NoWrap(true))
		// The same button stays as a card opens and closes, and has the focus again.
		box.Style(s.NoShrink(true), s.Dynamic(func() s.Attr {
			if tightly() {
				return s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Height(theme.PlateTight), s.Padding(0, 19, 0, theme.Space12), s.Gap(theme.Space4))
			}
			return s.Of(s.Direction(s.Vertical), s.Height(theme.PlateCardHeight), s.PaddingX(theme.Space16))
		}))
		label := func(text func() string) {
			// The times keep their room; in a narrow column this gives way.
			ui.Text(text).Style(component.TextStyle(theme.Text12), s.SingleLine(true), s.MinWidth(0), s.Shrink(1), s.Dynamic(rank))
		}
		own := func() s.Color { return look().Clock.Text }
		box.Children(func() {
			ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.MarginLeft(-2)).Children(func() {
				identity(theme.Space12-2, func() {
					ui.Text(name).Style(of(theme.Text14, theme.PlateNameLong), s.FontWeight(s.Semibold), s.SingleLine(true), s.Dynamic(func() s.Attr { return s.TextColor(look().Name) }))
					ui.Text(note).Style(component.TextStyle(theme.Text12), s.SingleLine(true), s.Dynamic(rank))
				})
				ui.Show(func() bool { return !tightly() }, func() { ui.Box().Style(s.Grow(1)) })
				ui.Show(turn, func() {
					ui.Show(tightly, func() {
						ui.Box().Style(s.NoShrink(true), s.AlignSelf(s.Start), s.MarginLeft(theme.Space4)).Children(func() { stamp(theme.PlateTightTurn, theme.PlateTightTurn, theme.Text12) })
					}, func() { stamp(theme.PlateCardTurnWidth, theme.PlateCardTurnHeight, theme.Text14) })
				})
			})
			ui.Show(func() bool { return mainTime() != "" }, func() {
				ui.Show(tightly, func() {
					line := func(what, time func() string, size float32, weight s.Weight) {
						ui.Row().Style(s.Height(theme.PlateTightRow), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
							label(what)
							ui.Text(time).Style(s.NoShrink(true), of(theme.Text14, size), serif, s.FontWeight(weight), ink(own))
						})
					}
					ui.Column().Style(s.NoShrink(true), s.Width(theme.PlateTightClocks)).Children(func() {
						line(locales.GameTime, mainTime, theme.PlateTightClock, s.Bold)
						ui.Show(func() bool { return stepTime() != "" }, func() { line(locales.MoveTime, stepTime, theme.PlateTightStep, s.Semibold) })
					})
				}, func() {
					ui.Row().Style(s.NoShrink(true), s.Height(theme.PlateCardHeight-theme.PlateCardHead), s.Align(s.Center), s.Gap(theme.Space8)).Children(func() {
						label(locales.GameTime)
						ui.Text(mainTime).Style(s.NoShrink(true), of(theme.Text14, theme.PlateCardClock), serif, s.FontWeight(s.Bold), ink(own))
						ui.Box().Style(s.Grow(1))
						ui.Show(func() bool { return stepTime() != "" }, func() {
							label(locales.MoveTime)
							ui.Text(stepTime).Style(s.NoShrink(true), of(theme.Text14, theme.PlateCardStep), serif, s.FontWeight(s.Semibold), ink(own))
						})
					})
				})
			})
		})
		return
	}

	box.Style(s.NoShrink(true), s.Align(s.Center), s.Gap(theme.Space8), s.Dynamic(func() s.Attr {
		if look().Long {
			return s.Of(s.Height(s.Fill), s.Padding(0, theme.Space12, 0, theme.Space4))
		}
		return s.Of(s.Height(s.Fill), s.Padding(0, theme.Space8, 0, theme.Space4))
	}))
	box.Children(func() {
		ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
			identity(theme.Space8, func() {
				ui.Text(name).Style(size(theme.Text14, theme.PlateNameLong), s.FontWeight(s.Semibold), s.SingleLine(true), s.Dynamic(func() s.Attr { return s.TextColor(look().Name) }))
				ui.Text(note).Style(size(theme.Text10, theme.PlateNoteLong), s.SingleLine(true), s.Dynamic(rank))
			})
		})
		ui.Show(func() bool { return large() && look().Turn.Text.A > 0 }, func() { stamp(theme.PlateTurnWidth, theme.PlateTurnHeight, theme.Text14) })
		ui.Show(func() bool { return mainTime() != "" }, func() {
			ui.Column().Style(s.NoShrink(true), s.Align(s.End)).Children(func() {
				ui.Text(mainTime).Style(size(theme.Text14, theme.PlateClockLong), s.FontWeight(s.Semibold), s.NoWrap(true), s.Dynamic(func() s.Attr {
					if large() {
						return s.Of(component.Font(theme.FamilyVs), s.FontWeight(s.Bold))
					}
					return s.Of()
				}), ink(func() s.Color {
					if k := look(); k.Long {
						return k.Clock.Text
					}
					return look().Name
				}))
				ui.Text(func() string {
					if step := stepTime(); step != "" {
						return locales.MoveClock(step)
					}
					return ""
				}).Style(size(theme.Text10, theme.PlateNoteLong), s.NoWrap(true), ink(func() s.Color { return look().Rank }))
			})
		})
	})
}
