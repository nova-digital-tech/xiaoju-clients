package page

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core/lan"
	"github.com/nova-digital-tech/xiaoju-clients/core/local"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// The settings of a friend room (Design System, RoomForm): the page that
// creates one (P14) and the panel that changes one (P16) show the same card.

// roomDraft is the settings of a room as they are being chosen.
type roomDraft struct {
	game       *ui.Signal[string]
	chosen     *ui.Signal[side]
	base, step *ui.Signal[int64]
	given      *ui.Signal[component.Handicap]
	password   *ui.Signal[string] // of a Wi-Fi room, "" for none
}

func newRoomDraft() roomDraft {
	d := roomDraft{ui.NewSignal(roomGames[0]), ui.NewSignal(sideRed), ui.NewSignal(int64(0)), ui.NewSignal(int64(0)),
		ui.NewSignal(component.Handicap{}), ui.NewSignal("")}
	// A game other than xiangqi gives no pieces: those chosen go with the
	// game, and are not back when xiangqi is. A room's own settings (of) are
	// not touched by this: a xiangqi room keeps its pieces, another has none.
	ui.Watch(d.game.Get, func(now, _ string) {
		if now != "xiangqi" && d.given.Peek().Count() > 0 {
			d.given.Set(component.Handicap{})
		}
	})
	return d
}

// of takes the settings of a room that exists.
func (d roomDraft) of(rs protocol.RoomSettings, password string) {
	d.game.Set(rs.Game)
	d.chosen.Set(sideOf(rs.HostSide))
	d.base.Set(rs.BaseMs)
	d.step.Set(rs.MoveLimitMs)
	d.given.Set(handicapOf(rs.Handicap))
	d.password.Set(password)
}

// settings is what the draft asks for; a jieqi room gives no pieces (ws.md 4.1).
func (d roomDraft) settings() protocol.RoomSettings {
	return roomSettings(d.game.Peek(), d.chosen.Peek(), d.base.Peek(), d.step.Peek(), d.given.Peek())
}

func (d roomDraft) xiangqi() bool { return d.game.Get() == "xiangqi" }

// host is the colour the host's pieces show in: the host's, and Red's while
// the side is left to chance, as the squares are named.
func (d roomDraft) host() rules.Color {
	if d.chosen.Get() == sideBlack {
		return rules.Black
	}
	return rules.Red
}

// times gives the times a room may have: the server's for an online room, read
// with the modes, and this device's for a Wi-Fi room. A choice of the draft
// that is not offered (none yet, or the modes read again) becomes the first.
func (d roomDraft) times(e Env, wifi bool) func() protocol.FriendOptions {
	friend := func() protocol.FriendOptions {
		if wifi {
			return protocol.FriendOptions{BaseMs: local.BaseMs[:], MoveLimitMs: local.MoveLimitMs[:]}
		}
		return e.Mode.Get().Friend
	}
	ui.WatchFunc(friend, func(f, _ protocol.FriendOptions) {
		if len(f.BaseMs) > 0 && !slices.Contains(f.BaseMs, d.base.Peek()) {
			d.base.Set(f.BaseMs[0])
		}
		if len(f.MoveLimitMs) > 0 && !slices.Contains(f.MoveLimitMs, d.step.Peek()) {
			d.step.Set(f.MoveLimitMs[0])
		}
	}, nil)
	return friend
}

// roomCardPad is between the card's border and its first and last lines.
const roomCardPad = 2 - theme.RuleWidth

// roomCardHeight is how high roomCard is with rows lines, each row high: the
// lines, the rules between them, and its padding and border. The page that
// creates a room lays the rest out by it.
func roomCardHeight(rows int, row float32) float32 {
	return float32(rows)*row + float32(rows-1)*theme.RuleWidth + 2*(roomCardPad+theme.RuleWidth)
}

// roomCard is the card of the settings: the game, the side, the two times and,
// for a Wi-Fi room, the line that opens the password. Its lines are row high.
func roomCard(d roomDraft, friend func() protocol.FriendOptions, wifi bool, row func() float32, openPassword func()) ui.Element {
	const inset, label = 13 - theme.RuleWidth, 60
	line := func(first bool, name func() string, control func()) {
		if !first {
			ui.Box().Style(s.Height(theme.RuleWidth), s.MarginX(inset), s.Background(theme.RoomCardLine))
		}
		ui.Row().Style(s.Dynamic(func() s.Attr { return s.Height(row()) }), s.NoShrink(true), s.Align(s.Center), s.PaddingX(inset)).Children(func() {
			text(name, theme.Text14, theme.Ink).Style(s.FontWeight(s.Medium), s.Width(label), s.NoShrink(true), s.SingleLine(true)).AccessHidden(true)
			ui.Box().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(control)
		})
	}
	return ui.Column().Style(s.NoShrink(true), s.PaddingY(roomCardPad), s.Radius(theme.RoomCardRadius), s.Background(theme.RoomCard),
		s.BorderWidth(theme.RuleWidth), s.BorderColor(theme.RoomCardBorder)).Children(func() {
		line(true, locales.RoomGameKind, func() { component.FormSegmented(locales.RoomGameKind, d.game, roomGames, roomGameName) })
		line(false, locales.ComputerSide, func() { component.FormSegmented(locales.ComputerSide, d.chosen, sides, side.String) })
		ui.Show(func() bool { return len(friend().BaseMs) > 0 }, func() {
			line(false, locales.GameTime, func() { component.FormSegmented(locales.GameTime, d.base, ui.Untrack(friend).BaseMs, minutes) })
		})
		ui.Show(func() bool { return len(friend().MoveLimitMs) > 0 }, func() {
			line(false, locales.MoveTime, func() { component.FormSegmented(locales.MoveTime, d.step, ui.Untrack(friend).MoveLimitMs, seconds) })
		})
		if wifi {
			line(false, locales.WifiPassword, func() {
				state := func() string {
					if d.password.Get() != "" {
						return locales.WifiPasswordSet()
					}
					return locales.WifiPasswordOptional()
				}
				// Named without the password itself.
				component.Key(openPassword).Label(locales.SetRoomPassword).Style(s.Height(44), s.Align(s.Center), s.Justify(s.End), s.Gap(theme.Space4)).Children(func() {
					component.PlainWash(s.Insets(theme.Space4, -theme.Space8))
					text(state, theme.Text14, theme.InkMuted).Style(component.Dip(), s.FontSize(13), s.FontWeight(s.Medium), s.SingleLine(true))
					ui.Icon(nextIcon).AccessHidden(true).Style(component.Dip(), s.Size(s.Px(theme.RoomNext), s.Px(theme.RoomNext)), s.NoShrink(true), s.TextColor(theme.InkMuted))
				})
			})
		}
	})
}

// givenText says how many pieces the host gives.
func givenText(h component.Handicap) string {
	if n := h.Count(); n > 0 {
		return locales.RoomGiven(n)
	}
	return locales.RoomGivenNone()
}

// handRow is the way to the pieces given where the handicap board has no room on
// the page: it says how many are given, and opens the panel that chooses them.
func handRow(given func() component.Handicap, open func()) ui.Element {
	return component.Key(open).Label(func() string { return locales.LabelPair(locales.HandicapTitle(), givenText(given())) }).
		Style(s.Height(46), s.NoShrink(true), s.MarginTop(10), s.Align(s.Stretch)).Children(func() {
		component.RowWash(false)
		ui.Row().Style(s.Grow(1), s.Align(s.Center), s.Gap(theme.Space4), s.PaddingX(13-theme.RuleWidth), s.Radius(7), s.Background(theme.Paper),
			s.BorderWidth(theme.RuleWidth), s.BorderColor(theme.RoomCardBorder)).Children(func() {
			text(locales.HandicapTitle, theme.Text16, theme.Ink).Style(s.FontSize(15), s.FontWeight(s.Semibold), s.Grow(1), s.SingleLine(true))
			text(func() string { return givenText(given()) }, theme.Text14, theme.InkMuted).Style(s.SingleLine(true), s.NoShrink(true))
			ui.Icon(nextIcon).AccessHidden(true).Style(s.Size(s.Px(theme.RoomNext), s.Px(theme.RoomNext)), s.NoShrink(true), s.TextColor(theme.InkMuted))
		})
	})
}

// handSheet is the panel of the pieces given (房主让子, and 让子设置 of a game
// against the computer), of side's colour: 完成 takes what was chosen in it
// into chosen, and closing it any other way leaves that as it was.
func handSheet(e Env, open *ui.Signal[bool], title, hint func() string, chosen *ui.Signal[component.Handicap], side func() rules.Color) {
	given := ui.NewSignal(component.Handicap{})
	ui.Watch(open.Get, func(now, _ bool) {
		if now {
			given.Set(chosen.Peek())
		}
	})
	component.Sheet(open, title, func() {
		ui.Column().Children(func() { handicapField(given, hint, side, e.Skin.Get) })
	}, func() {
		component.PrimaryButton(component.Normal, locales.Finish, once(open, func() { chosen.Set(given.Peek()) })).Style(s.MarginTop(theme.Space16))
	})
}

// aside lets smaller panels take the place of the panel main while they are
// open: the key other makes for one shuts main and opens it, and main comes
// back when it shuts. away says main is gone only for that.
func aside(main *ui.Signal[bool]) (other func(panel *ui.Signal[bool]) func(), away *bool) {
	away = new(bool)
	return func(panel *ui.Signal[bool]) func() {
		ui.Watch(panel.Get, func(now, _ bool) {
			if !now && *away {
				main.Set(true)
			}
		})
		return func() {
			if main.Peek() {
				*away = true
				main.Set(false)
				panel.Set(true)
			}
		}
	}, away
}

// passwordCells is the input of a room's password in a panel, under a hint and
// over why it will not do: four cells that show no digit.
func passwordCells(value *ui.Signal[string], hint func() string, wrong func() string, busy func() bool, onSubmit func()) component.Digits {
	var d component.Digits
	ui.Column().Style(s.PaddingTop(theme.Space16), s.Align(s.Center), s.Gap(theme.Space12)).Children(func() {
		text(hint, theme.Text14, theme.InkMuted).Style(s.TextAlign(s.Center))
		ui.Box().Style(s.Width(theme.PasswordCells), s.MaxWidth(s.Percent(100))).Children(func() {
			d = component.DigitInput(value, lan.PasswordLen, true, locales.WifiPassword, func() bool { return wrong() != "" }, busy, onSubmit)
			d.Input.Error(wrong)
		})
		// Assistive technology has the text from the input already.
		text(wrong, theme.Text12, theme.Danger).AccessHidden(true).Hidden(func() bool { return wrong() == "" }).Style(s.FontSize(13), s.TextAlign(s.Center))
	})
	return d
}

// passwordSheet sets the password of a Wi-Fi room (设置房间密码): four digits,
// or none for a room without one. 完成 takes it; closing leaves the draft.
func passwordSheet(open *ui.Signal[bool], d roomDraft) {
	password, short := ui.NewSignal(""), ui.NewSignal(false)
	ui.Watch(open.Get, func(now, _ bool) {
		if now {
			password.Set(d.password.Peek())
			short.Set(false)
		}
	})
	ui.Watch(password.Get, func(_, _ string) { short.Set(false) })
	done := func() {
		if !open.Peek() {
			return
		}
		if n := len(password.Peek()); n != 0 && n != lan.PasswordLen {
			short.Set(true)
			return
		}
		open.Set(false)
		d.password.Set(password.Peek())
	}
	component.Sheet(open, locales.SetRoomPassword, func() {
		passwordCells(password, locales.SetRoomPasswordHint, func() string {
			if short.Get() {
				return locales.WifiPasswordShort()
			}
			return ""
		}, func() bool { return false }, done)
	}, func() {
		component.PrimaryButton(component.Normal, locales.Finish, done).KeepFocus().Style(s.MarginTop(theme.Space16))
	})
}

// editSheet changes the settings of the room the host is in (P16), in a panel:
// the card, and for a xiangqi room the way to the pieces given. The two
// smaller panels take its place while they are open, and it comes back with
// what was chosen so far.
func editSheet(e Env, open *ui.Signal[bool], wifi bool) {
	d := newRoomDraft()
	friend := d.times(e, wifi)
	hand, password := ui.NewSignal(false), ui.NewSignal(false)
	other, away := aside(open) // gone only for one of the smaller panels
	ui.Watch(open.Get, func(now, _ bool) {
		if !now {
			return
		}
		if r := e.Room.Peek().Room; !*away && r != nil {
			d.of(r.Settings, e.Wifi.Peek().Password)
		}
		*away = false
	})
	openHand, openPassword := other(hand), other(password)
	handSheet(e, hand, locales.HostHandicap, locales.RoomHandicapHint, d.given, d.host)
	if wifi {
		passwordSheet(password, d)
	}
	ready := func() bool { return len(friend().BaseMs) > 0 && len(friend().MoveLimitMs) > 0 && !e.Room.Get().Busy }
	save := func() {
		if !open.Peek() || !ui.Untrack(ready) {
			return
		}
		// The room shows the change once the server has made it.
		open.Set(false)
		if wifi && d.password.Peek() != e.Wifi.Peek().Password {
			e.Core.SetWifiPassword(d.password.Peek())
		}
		e.Core.UpdateRoom(d.settings())
	}
	component.Sheet(open, locales.EditRoom, func() {
		ui.Column().Style(s.PaddingTop(theme.Space8)).Children(func() {
			roomCard(d, friend, wifi, func() float32 { return theme.RoomEditRow }, openPassword)
			ui.Show(d.xiangqi, func() { handRow(d.given.Get, openHand) })
		})
	}, func() {
		component.PrimaryButton(component.Normal, locales.Save, save).Disabled(func() bool { return !ready() }).Style(s.MarginTop(theme.Space16))
	})
}
