package page

import (
	"math"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core/lan"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// Room is the friend room (P16): the room number with 复制, or in a Wi-Fi room,
// whose code is lan.RoomCode, how it stands with 邀请; the rules, the two
// seats, and the guest's 准备 or the host's 开始对局. The host changes the
// settings or dissolves the room from 管理; Back leaves the guest's seat and
// asks the host whether to dissolve the room. The core moves to the game, or
// back to the friend page, as the server answers.
func Room(e Env, code string) {
	wifi := code == lan.RoomCode
	c := ui.Current()
	room := ui.NewMemo(func() *protocol.Room { return e.Room.Get().Room })
	host := func() bool { return e.Room.Get().Host }
	busy := func() bool { return e.Room.Get().Busy }
	guest := func() *protocol.RoomGuest {
		if r := room.Get(); r != nil {
			return r.Guest
		}
		return nil
	}
	manage, edit, dissolve := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	back := func() {
		switch {
		case ui.Untrack(room.Get) == nil:
			e.Router.Back()
		case ui.Untrack(host):
			dissolve.Set(true)
		default:
			e.Core.LeaveRoom()
		}
	}
	backKeys(back)

	createSheet(e, edit, true, wifi)
	component.Sheet(manage, locales.RoomManageTitle, func() {
		ui.Column().Style(s.PaddingTop(theme.Space8)).Children(func() {
			component.ListRow(component.Row{Label: locales.EditRoom, Arrow: true}, func() {
				manage.Set(false)
				edit.Set(true)
			})
			component.ListRow(component.Row{Label: locales.DissolveRoom, Danger: true}, func() {
				manage.Set(false)
				dissolve.Set(true)
			})
		})
	})
	component.ConfirmDialog(dissolve, component.Confirm{Title: locales.DissolveTitle, Text: dissolveText(wifi),
		Cancel: locales.Cancel, Confirm: locales.DissolveRoom, Danger: true, OnConfirm: e.Core.CloseRoom})

	title := locales.PageRoom
	invite := ui.NewSignal(false)
	if wifi {
		title = locales.PageWifiRoom
		inviteSheet(e, invite)
		ui.Watch(func() bool { return guest() != nil }, func(sits, _ bool) {
			if sits {
				invite.Set(false)
			}
		})
	}
	component.Header(title, back, func() {
		ui.Show(host, func() {
			component.HeaderAction(locales.RoomManage, func() { manage.Set(true) }).Disabled(busy)
		})
	})
	ui.Show(func() bool { return room.Get() != nil }, func() {
		r := func() protocol.Room {
			if p := room.Get(); p != nil {
				return *p
			}
			return protocol.Room{} // the room just went; the Show takes this away
		}
		// The spaces follow the height left under the header (roomFit).
		area := ui.Column()
		var plate, tag, seats, say, wait ui.Element
		high := func(el ui.Element) float32 { return el.Size().Get().Height }
		keys := func() float32 { // what the foot of the page holds, without its spaces
			g := guest()
			switch {
			case wifi && host() && g == nil:
				return 2 * theme.RoomKey
			case !host() && g != nil && g.Ready:
				return theme.RoomKey + high(wait)
			}
			return theme.RoomKey
		}
		gave := float32(0) // the padding the seats gave up in the layout measured
		fit := ui.NewMemo(func() roomFit {
			two := float32(0) // a second thing at the foot, and the space before it
			if keys() > theme.RoomKey {
				two = 1
			}
			// The seats are as high as the draft's, or as their texts need in this
			// language: their height with all their padding, whatever of it they gave
			// up for the layout measured.
			seat := max(theme.RoomSeatHeight, high(seats)+gave)
			f := fitRoom(high(area), high(plate)+high(tag)+high(say)+keys(), seat, two)
			gave = f.seat
			return f
		}).Get
		gap := func(of func(roomFit) float32) ui.Element {
			return ui.Box().Style(s.NoShrink(true), s.Dynamic(func() s.Attr { return s.Height(of(fit())) }))
		}
		area.Style(s.Grow(1), s.MinHeight(0)).Children(func() {
			scroll(func() {
				// As wide as the home page's column at most, in the middle of a wide window.
				ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MaxWidth(theme.HomeColumn+2*theme.Space20), s.AlignSelf(s.Center), s.PaddingX(theme.Space20)).Children(func() {
					gap(func(f roomFit) float32 { return f.top })
					if wifi {
						plate = wifiPlaque(e, host, func() bool { return guest() != nil })
					} else {
						plate = plaque(func() string { return r().Code }, func() {
							c.WriteClipboard(ui.Untrack(r).Code)
							component.ShowToast(c, locales.RoomCodeCopied())
						})
					}
					gap(func(f roomFit) float32 { return f.of(theme.RoomTagGap) })
					// Every rule shows: a line too long for the window goes on a second.
					tag = ui.Row().Style(s.AlignSelf(s.Center), s.NoShrink(true), s.MinHeight(theme.RoomTagHeight), s.Padding(theme.Space4, theme.Space12), s.Align(s.Center),
						s.Radius(theme.RoomTagHeight/2), s.Background(theme.Paper), s.BorderWidth(theme.RuleWidth), s.BorderColor(theme.LineCard)).Children(func() {
						text(func() string { return roomRules(r().Settings) }, theme.Text12, theme.InkMuted).Style(s.TextAlign(s.Center), s.MaxLines(2))
					})
					gap(func(f roomFit) float32 { return f.of(theme.RoomSeatGap) })
					// This account's seat on the left, as on matching.
					seats = ui.Row().Style(s.NoShrink(true), s.Align(s.Stretch), s.Justify(s.Center)).Children(func() {
						ui.Show(host, func() { hostSeat(r, fit) })
						ui.Show(func() bool { return !host() }, func() { guestSeat(r, fit) })
						ui.Row().Style(s.Width(theme.RoomVs), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
							ui.Text("VS").AccessHidden(true).Style(component.TextStyle(theme.Vs22), s.TextColor(theme.SealRed))
						})
						ui.Show(func() bool { return host() && guest() != nil }, func() { guestSeat(r, fit) })
						ui.Show(func() bool { return host() && guest() == nil }, func() {
							if wifi {
								emptySeat(fit, func() { invite.Set(true) })
							} else {
								emptySeat(fit, nil)
							}
						})
						ui.Show(func() bool { return !host() }, func() { hostSeat(r, fit) })
					})
					gap(func(f roomFit) float32 { return f.say })
					say = ui.Column().Style(s.NoShrink(true)).Children(func() { proverbLine(locales.ProverbFriend) })
				})
			})
			ui.Column().Style(s.NoShrink(true), s.Width(s.Fill), s.MaxWidth(theme.HomeColumn+2*theme.Space20), s.AlignSelf(s.Center), s.PaddingX(theme.Space20), s.Align(s.Center), s.Dynamic(func() s.Attr {
				f := fit()
				return s.Of(s.PaddingTop(f.of(theme.RoomFootGap)), s.PaddingBottom(f.of(theme.RoomEndGap)), s.Gap(f.of(theme.RoomKeyGap)))
			})).Children(func() {
				if wifi {
					ui.Show(func() bool { return host() && guest() == nil }, func() {
						component.SecondaryButton(component.Normal, locales.InviteFriend, func() { invite.Set(true) }).Style(s.Width(s.Fill))
					})
				}
				ui.Show(host, func() {
					component.PrimaryButton(component.Normal, locales.StartGame, e.Core.StartRoom).Style(s.Width(s.Fill)).
						Disabled(func() bool { g := guest(); return busy() || g == nil || !g.Ready })
				})
				// Kept while hidden, for its height.
				wait = text(locales.WaitHost, theme.Text12, theme.InkMuted).Style(s.TextAlign(s.Center)).
					Hidden(func() bool { g := guest(); return host() || g == nil || !g.Ready })
				ui.Show(func() bool { g := guest(); return !host() && g != nil && g.Ready }, func() {
					component.SecondaryButton(component.Normal, locales.CancelReady, func() { e.Core.SetReady(false) }).Style(s.Width(s.Fill)).Disabled(busy)
				})
				ui.Show(func() bool { g := guest(); return !host() && (g == nil || !g.Ready) }, func() {
					component.PrimaryButton(component.Normal, locales.Ready, func() { e.Core.SetReady(true) }).Style(s.Width(s.Fill)).Disabled(busy)
				})
			})
		})
	})
}

// roomFit is how the room page shares out the height under its header: k is 1
// where the draft's spaces fit and falls to 0 as they are pressed to their least,
// and only then do the seats give up padding, up to their own least.
type roomFit struct {
	k, top, say, seat float32 // seat: what a seat gives up, of its head and foot together
}

// of is the space between its draft's and its least. Pressed, it is rounded down
// to an eighth of a pixel: the spaces together must never come to a hair more than the
// height they share, which would let the page scroll by that hair.
func (f roomFit) of(pair [2]float32) float32 {
	if f.k >= 1 {
		return pair[0] // the draft's own, with height to spare
	}
	return float32(math.Floor(float64(pair[1]+f.k*(pair[0]-pair[1]))*roomGrain)) / roomGrain
}

// roomGrain is the part of a pixel the room page's spaces are rounded to.
const roomGrain = 8

// seatGive is how much padding a seat can give up, head and foot together.
func seatGive() float32 {
	return theme.RoomSeatHead[0] - theme.RoomSeatHead[1] + theme.RoomSeatFoot[0] - theme.RoomSeatFoot[1]
}

// seatPad is a seat's padding: what it gives up is taken from both in step.
func (f roomFit) seatPad(pair [2]float32) float32 {
	all := seatGive()
	if all <= 0 {
		return pair[0]
	}
	return pair[0] - f.seat*(pair[0]-pair[1])/all
}

// fitRoom shares out the height h, of which blocks is taken by what has its own
// height (the plaque, the rules, the saying, the keys); two is 1 when the foot
// holds two things, with a space between them. seat is the seats' height with all
// their padding.
func fitRoom(h, blocks, seat, two float32) roomFit {
	// The draft places the plaque by the height of the whole page.
	top := float32(theme.RoomTopAt) + max(theme.RoomTopLeast-theme.RoomTopAt, (h+theme.RoomBar-theme.RoomTopFrom)*theme.RoomTopRise)
	say := theme.RoomSayGap[0] + theme.RoomSayRise*clamp((h+theme.RoomBar-homeLeast)/theme.RoomSayOver, 0, 1)
	pairs := [][2]float32{{top, theme.RoomTopLeast}, theme.RoomTagGap, theme.RoomSeatGap, {say, theme.RoomSayGap[1]}, theme.RoomFootGap, theme.RoomEndGap,
		{two * theme.RoomKeyGap[0], two * theme.RoomKeyGap[1]}}
	var most, least float32
	for _, p := range pairs {
		most += p[0]
		least += p[1]
	}
	left := h - blocks - seat // for the spaces
	f := roomFit{k: 1}
	if h > 0 && most > least { // before the first layout nothing is known
		f.k = clamp((left-least)/(most-least), 0, 1)
	}
	f.top = f.of([2]float32{top, theme.RoomTopLeast})
	f.say = f.of([2]float32{say, theme.RoomSayGap[1]})
	if h > 0 {
		// Rounded up, as the spaces are rounded down.
		f.seat = clamp(float32(math.Ceil(float64(least-left)*roomGrain))/roomGrain, 0, seatGive())
	}
	return f
}

var plaqueLook = s.Of(s.Padding(theme.Space16), s.Align(s.Center), s.Radius(theme.RadiusMd), s.Background(theme.Paper),
	s.BorderWidth(theme.RuleWidth), s.BorderColor(theme.LineCard), s.Shadow(theme.ShadowCard))

// dissolveText is what dissolving the room does to the one invited.
func dissolveText(wifi bool) func() string {
	if wifi {
		return locales.WifiDissolveText
	}
	return locales.DissolveText
}

// plaque is the room number with its copy button.
func plaque(code func() string, onCopy func()) ui.Element {
	return ui.Row().Style(plaqueLook, s.NoShrink(true)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Gap(theme.Space4)).Children(func() {
			text(locales.RoomCode, theme.Text12, theme.InkMuted).Style(s.LetterSpacing(theme.RoomLabelTracking))
			text(code, theme.Numeral30, theme.Ink).Style(s.LetterSpacing(theme.RoomCodeTracking))
		})
		component.SecondaryButton(component.Small, locales.Copy, onCopy)
	})
}

// roomRules is the line of a room's rules: the game, the host's side, the
// times and, in xiangqi, the pieces given.
func roomRules(rs protocol.RoomSettings) string {
	side := locales.HostRandom
	switch rs.HostSide {
	case "red":
		side = locales.HostRed
	case "black":
		side = locales.HostBlack
	}
	parts := []string{roomGameName(rs.Game), side(), minutes(rs.BaseMs), locales.MoveLimitRule(seconds(rs.MoveLimitMs))}
	if rs.Game == "xiangqi" {
		if n := len(rs.Handicap); n > 0 {
			parts = append(parts, locales.RoomHandicap(n))
		} else {
			parts = append(parts, locales.RoomNoHandicap())
		}
	}
	return strings.Join(parts, " · ")
}

// seatRole is a seat's role with its side, none while it is left to chance.
func seatRole(role func() string, hostSide string, isHost bool) string {
	switch {
	case hostSide == "random":
		return role()
	case (hostSide == "red") == isHost:
		return locales.SeatRed(role())
	}
	return locales.SeatBlack(role())
}

func hostSeat(r func() protocol.Room, fit func() roomFit) {
	seat(fit, func() protocol.Player { return r().Host.Player }, func() string { return seatRole(locales.RoomHost, r().Settings.HostSide, true) }, nil)
}

func guestSeat(r func() protocol.Room, fit func() roomFit) {
	// The memo keeps the seat while the guest leaves, until the Show takes it away.
	g := ui.NewMemo(func() protocol.RoomGuest {
		if p := r().Guest; p != nil {
			return *p
		}
		return protocol.RoomGuest{}
	})
	seat(fit, func() protocol.Player { return g.Get().Player }, func() string { return seatRole(locales.RoomGuest, r().Settings.HostSide, false) },
		func() bool { return g.Get().Ready })
}

// seatCard is the frame of a seat (对阵卡): the two share the width, and are as
// high as the higher needs, the draft's height at least.
func seatCard(fit func() roomFit, body func()) {
	ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.MaxWidth(theme.RoomSeatWidth), s.PaddingX(theme.Space8),
		s.Align(s.Center), s.Gap(theme.Space4), s.Radius(theme.RadiusMd), s.Background(theme.Paper),
		s.BorderWidth(theme.RuleWidth), s.BorderColor(theme.LineCard), s.Shadow(theme.ShadowCard), s.Dynamic(func() s.Attr {
			f := fit()
			return s.Of(s.MinHeight(theme.RoomSeatHeight-f.seat), s.PaddingTop(f.seatPad(theme.RoomSeatHead)), s.PaddingBottom(f.seatPad(theme.RoomSeatFoot)))
		})).Children(body)
}

// seat is a player's seat: avatar, name, role and side, and for the guest
// the 已准备 stamp or 未准备; ready is nil for the host, who has no such mark.
// A long nickname is cut short inside the card.
func seat(fit func() roomFit, player func() protocol.Player, role func() string, ready func() bool) {
	seatCard(fit, func() {
		framedAvatar(theme.ModeAvatar, theme.ModeFrame, func() *string { return player().Avatar })
		text(func() string { return player().Name }, theme.Text16, theme.Ink).Style(s.AlignSelf(s.Stretch), s.TextAlign(s.Center), s.SingleLine(true))
		text(role, theme.Text12, theme.InkMuted).Style(s.AlignSelf(s.Stretch), s.TextAlign(s.Center), s.SingleLine(true))
		if ready == nil {
			return
		}
		ui.Column().Style(s.Grow(1), s.Justify(s.End), s.Align(s.Center)).Children(func() {
			ui.Show(ready, func() {
				ui.Row().Style(s.Size(s.Px(theme.RoomStampW), s.Px(theme.RoomStampH)), s.Align(s.Center), s.Justify(s.Center), s.Rotate(theme.RoomStampTilt),
					s.Radius(theme.RadiusSm), s.BorderWidth(theme.RuleWidth), s.BorderColor(theme.Gold)).Children(func() {
					text(locales.ReadyMark, theme.Kai12, theme.GoldText).Style(s.FontWeight(s.Bold), s.LetterSpacing(theme.RoomStampTracking), s.NoWrap(true))
				})
			})
			ui.Show(func() bool { return !ready() }, func() { text(locales.NotReady, theme.Text14, theme.InkMuted) })
		})
	})
}

// emptySeat is the seat nobody has taken yet, with 邀请 where the host can invite from here.
func emptySeat(fit func() roomFit, onInvite func()) {
	seatCard(fit, func() {
		ui.Row().Style(s.Size(s.Px(theme.RoomEmptySeat), s.Px(theme.RoomEmptySeat)), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
			s.Radius(theme.RadiusFull), s.BorderWidth(theme.RuleWidth), s.BorderColor(theme.InkMuted)).Children(func() {
			text("?", theme.Text16, theme.InkMuted).AccessHidden(true)
		})
		text(locales.WaitFriend, theme.Text14, theme.InkMuted).Style(s.AlignSelf(s.Stretch), s.MarginTop(theme.Space8), s.TextAlign(s.Center))
		if onInvite != nil {
			ui.Column().Style(s.Grow(1), s.Justify(s.End), s.Align(s.Center)).Children(func() {
				component.SecondaryButton(component.Small, locales.Invite, onInvite)
			})
		}
	})
}
