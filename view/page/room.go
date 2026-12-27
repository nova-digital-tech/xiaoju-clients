package page

import (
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
		scroll(func() {
			ui.Column().Style(s.Grow(1), s.Padding(theme.Space24, theme.Space20, theme.Space16), s.Gap(theme.Space16)).Children(func() {
				if wifi {
					wifiPlaque(e, host, func() bool { return guest() != nil })
				} else {
					plaque(func() string { return r().Code }, func() {
						c.WriteClipboard(ui.Untrack(r).Code)
						component.ShowToast(c, locales.RoomCodeCopied())
					})
				}
				ui.Row().Style(s.AlignSelf(s.Center), s.Height(theme.RoomTagHeight), s.PaddingX(theme.Space16), s.Align(s.Center),
					s.Radius(theme.RadiusFull), s.Background(theme.Paper), s.BorderWidth(theme.RuleWidth), s.BorderColor(theme.LineCard)).Children(func() {
					text(func() string { return roomRules(r().Settings) }, theme.Text12, theme.InkMuted).Style(s.SingleLine(true))
				})
				// This account's seat on the left, as on matching.
				ui.Row().Style(s.Align(s.Center), s.Justify(s.SpaceBetween), s.MarginTop(theme.Space8)).Children(func() {
					ui.Show(host, func() { hostSeat(r) })
					ui.Show(func() bool { return !host() }, func() { guestSeat(r) })
					ui.Text("VS").AccessHidden(true).Style(component.TextStyle(theme.Vs22), s.TextColor(theme.SealRed))
					ui.Show(func() bool { return host() && guest() != nil }, func() { guestSeat(r) })
					ui.Show(func() bool { return host() && guest() == nil }, func() {
						if wifi {
							emptySeat(func() { invite.Set(true) })
						} else {
							emptySeat(nil)
						}
					})
					ui.Show(func() bool { return !host() }, func() { hostSeat(r) })
				})
				proverb(locales.ProverbFriend)
			})
		})
		ui.Column().Style(s.Padding(theme.Space12, theme.Space20, theme.Space24), s.Gap(theme.Space8), s.Align(s.Center)).Children(func() {
			if wifi {
				ui.Show(func() bool { return host() && guest() == nil }, func() {
					component.SecondaryButton(component.Normal, locales.InviteFriend, func() { invite.Set(true) }).Style(s.Width(s.Fill))
				})
			}
			ui.Show(host, func() {
				component.PrimaryButton(component.Normal, locales.StartGame, e.Core.StartRoom).Style(s.Width(s.Fill)).
					Disabled(func() bool { g := guest(); return busy() || g == nil || !g.Ready })
			})
			ui.Show(func() bool { g := guest(); return !host() && g != nil && g.Ready }, func() {
				text(locales.WaitHost, theme.Text12, theme.InkMuted)
				component.SecondaryButton(component.Normal, locales.CancelReady, func() { e.Core.SetReady(false) }).Style(s.Width(s.Fill)).Disabled(busy)
			})
			ui.Show(func() bool { g := guest(); return !host() && (g == nil || !g.Ready) }, func() {
				component.PrimaryButton(component.Normal, locales.Ready, func() { e.Core.SetReady(true) }).Style(s.Width(s.Fill)).Disabled(busy)
			})
		})
	})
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
func plaque(code func() string, onCopy func()) {
	ui.Row().Style(plaqueLook).Children(func() {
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

func hostSeat(r func() protocol.Room) {
	seat(func() protocol.Player { return r().Host.Player }, func() string { return seatRole(locales.RoomHost, r().Settings.HostSide, true) }, nil)
}

func guestSeat(r func() protocol.Room) {
	// The memo keeps the seat while the guest leaves, until the Show takes it away.
	g := ui.NewMemo(func() protocol.RoomGuest {
		if p := r().Guest; p != nil {
			return *p
		}
		return protocol.RoomGuest{}
	})
	seat(func() protocol.Player { return g.Get().Player }, func() string { return seatRole(locales.RoomGuest, r().Settings.HostSide, false) },
		func() bool { return g.Get().Ready })
}

// seatCard is the frame of a seat (对阵卡).
func seatCard(body func()) {
	ui.Column().Style(s.Size(s.Px(theme.RoomSeatWidth), s.Px(theme.RoomSeatHeight)), s.NoShrink(true), s.Padding(theme.Space24, theme.Space8, theme.Space16),
		s.Align(s.Center), s.Gap(theme.Space4), s.Radius(theme.RadiusMd), s.Background(theme.Paper),
		s.BorderWidth(theme.RuleWidth), s.BorderColor(theme.LineCard), s.Shadow(theme.ShadowCard)).Children(body)
}

// seat is a player's seat: avatar, name, role and side, and for the guest
// the 已准备 stamp or 未准备; ready is nil for the host, who has no such mark.
func seat(player func() protocol.Player, role func() string, ready func() bool) {
	seatCard(func() {
		framedAvatar(theme.ModeAvatar, theme.ModeFrame, func() *string { return player().Avatar })
		text(func() string { return player().Name }, theme.Text16, theme.Ink).Style(s.SingleLine(true), s.MarginTop(theme.Space8))
		text(role, theme.Text12, theme.InkMuted).Style(s.SingleLine(true))
		ui.Box().Style(s.Grow(1))
		if ready == nil {
			return
		}
		ui.Show(ready, func() {
			ui.Row().Style(s.Size(s.Px(theme.RoomStampW), s.Px(theme.RoomStampH)), s.Align(s.Center), s.Justify(s.Center), s.Rotate(theme.RoomStampTilt),
				s.Radius(theme.RadiusSm), s.BorderWidth(theme.RuleWidth), s.BorderColor(theme.Gold)).Children(func() {
				text(locales.ReadyMark, theme.Kai12, theme.GoldText).Style(s.FontWeight(s.Bold), s.LetterSpacing(theme.RoomStampTracking), s.NoWrap(true))
			})
		})
		ui.Show(func() bool { return !ready() }, func() { text(locales.NotReady, theme.Text14, theme.InkMuted) })
	})
}

// emptySeat is the guest's seat before anyone sits down.
// emptySeat is the seat nobody has taken yet, with 邀请 where the host can invite from here.
func emptySeat(onInvite func()) {
	seatCard(func() {
		ui.Row().Style(s.Size(s.Px(theme.ModeAvatar+2*theme.ModeFrame), s.Px(theme.ModeAvatar+2*theme.ModeFrame)), s.Align(s.Center), s.Justify(s.Center),
			s.Radius(theme.RadiusFull), s.BorderWidth(theme.RuleWidth), s.BorderColor(theme.InkMuted)).Children(func() {
			text("?", theme.Text16, theme.InkMuted).AccessHidden(true)
		})
		text(locales.WaitFriend, theme.Text14, theme.InkMuted).Style(s.MarginTop(theme.Space8), s.TextAlign(s.Center))
		if onInvite != nil {
			ui.Box().Style(s.Grow(1))
			component.SecondaryButton(component.Small, locales.Invite, onInvite)
		}
	})
}
