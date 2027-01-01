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
// seats, and the guest's 准备 or the host's 开始对局. The host's header has
// 解散房间 in the back button's place and 修改设置 on the right; the guest's
// has the back button alone. Dissolving asks first, from the key or from the
// system's Back; Back leaves the guest's seat. The core moves to the game, or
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
	edit, dissolve := ui.NewSignal(false), ui.NewSignal(false)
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

	editSheet(e, edit, wifi)
	component.ConfirmDialog(dissolve, component.Confirm{Title: locales.DissolveTitle, Text: dissolveText(wifi),
		Cancel: locales.Cancel, Confirm: locales.DissolveRoom, Danger: true, OnConfirm: e.Core.CloseRoom})

	title := locales.PageRoom
	invite := ui.NewSignal(false)
	if wifi {
		title = locales.PageWifiRoom
		inviteSheet(e, invite)
	} else {
		shareSheet(e, invite, func() string {
			if r := room.Get(); r != nil {
				return r.Code
			}
			return ""
		})
	}
	ui.Watch(func() bool { return guest() != nil }, func(sits, _ bool) {
		if sits {
			invite.Set(false)
		}
	})
	hills(func(w, u float32) hillsLook { return matchHills(w, u, true) })
	// The host's key starts 8 left of the page's margin, and the title keeps
	// clear of it on both sides so that it stays in the window's middle.
	width := pageRoom()
	keyLeft := func() float32 { return max(0, pageSide(width().Width)-theme.RoomDissolveLeft) }
	component.HeaderWith(title, func() float32 {
		if host() {
			return keyLeft() + theme.RoomDissolveRoom
		}
		return theme.RoomTitleSide
	}, func() {
		ui.Show(host, func() {
			ui.Box().Style(s.Dynamic(func() s.Attr { return s.Width(keyLeft()) }), s.NoShrink(true))
			// The header's words are short where a language's are long; the key's name is whole.
			component.HeaderRisk(locales.RoomDissolveKey, func() { dissolve.Set(true) }).Label(locales.DissolveRoom).Disabled(busy)
		}, func() { component.HeaderBack(back) })
	}, func() {
		ui.Show(host, func() {
			component.HeaderAction(locales.RoomEditKey, func() { edit.Set(true) }).Label(locales.EditRoom).Disabled(busy)
		})
	})
	ui.Show(func() bool { return room.Get() != nil }, func() {
		// The room and its guest, empty while a Show takes away what showed them.
		r := func() protocol.Room {
			if p := room.Get(); p != nil {
				return *p
			}
			return protocol.Room{}
		}
		sat := func() protocol.RoomGuest {
			if g := guest(); g != nil {
				return *g
			}
			return protocol.RoomGuest{}
		}
		joined := func() bool { return guest() != nil }
		ready := func() bool { g := guest(); return g != nil && g.Ready }
		size, seen := pageRoom(), e.seen()
		l := ui.NewMemo(func() roomLayout { z := size(); return roomLayoutOf(z.Width, z.Height, wifi) }).Get
		y := func(of func(l roomLayout) float32) func() float32 {
			return func() float32 { return of(l()) - theme.RoomBar }
		}
		ui.Box().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
			if !wifi {
				// The room number with its copy button.
				ui.Box().AccessHidden(true).Style(s.Radius(theme.RadiusMd), s.Background(theme.Paper), s.BorderWidth(theme.RuleWidth), s.BorderColor(theme.LineCard), at(func() ui.Rect {
					l := l()
					return ui.Rect{X: l.side, Y: theme.RoomPlateTop - theme.RoomBar, W: l.w - 2*l.side, H: theme.RoomPlateHeight}
				}))
				// Three parts: the label, the number, the button. The label and the
				// button are as wide as their words; the number has the room between
				// them, its middle 6 left of the page's where that fits (the draft's
				// place, for 房间号 and 复制), and closer set or smaller where it does not.
				label := text(locales.RoomCode, theme.Text12, theme.InkMuted).Style(s.NoWrap(true), s.Position(s.Absolute), s.Top(78-theme.RoomBar-baseline(theme.Text12)),
					s.Dynamic(func() s.Attr { return s.Left(l().side + theme.Space12) })).Size()
				copyW := ui.NewSignal(float32(theme.RoomCopyW)) // the button's width, once it is laid out
				type numberLook struct{ x, size, tracking float32 }
				number := ui.NewMemo(func() numberLook {
					l, code := l(), r().Code
					from := l.side + theme.Space12 + label.Get().Width + theme.Space8
					to := l.w - l.side - (theme.Space12 - 2) - copyW.Get() - theme.Space8
					v := numberLook{size: theme.Numeral30.Size, tracking: theme.RoomCodeTracking}
					if l.small {
						v.tracking = theme.RoomCodeTrackingSmall
					}
					measure := func() float32 {
						return wide(code, component.TextStyle(theme.Numeral30), s.FontSize(v.size), s.LetterSpacing(v.tracking))
					}
					w := measure()
					for w > to-from && (v.tracking > 0 || v.size > theme.RoomCodeLeast) {
						if v.tracking > 0 {
							v.tracking--
						} else {
							v.size--
						}
						w = measure()
					}
					v.x = max(from, min(l.cx-6-w/2, to-w))
					return v
				}).Get
				text(func() string { return r().Code }, theme.Numeral30, theme.Ink).Style(s.NoWrap(true), s.Position(s.Absolute), s.Dynamic(func() s.Attr {
					v := number()
					return s.Of(s.Left(v.x), s.FontSize(v.size), s.LetterSpacing(v.tracking),
						s.Top(84-theme.RoomBar-baseline(theme.Numeral30, s.FontSize(v.size))))
				}))
				copied := component.SecondaryButton(component.Small, locales.Copy, func() {
					c.WriteClipboard(ui.Untrack(r).Code)
					component.ShowToast(c, locales.RoomCodeCopied())
				}).Style(s.Position(s.Absolute), s.Top(56-theme.RoomBar), s.MinWidth(theme.RoomCopyW), s.Dynamic(func() s.Attr { return s.Right(l().side + theme.Space12 - 2) })).Size()
				ui.Watch(func() float32 { return copied.Get().Width }, func(w, _ float32) { copyW.Set(max(theme.RoomCopyW, w)) })
			}
			// Every rule shows: a line too long for the window goes on a second.
			ui.Row().Style(s.Position(s.Absolute), s.Justify(s.Center), s.Dynamic(func() s.Attr {
				l := l()
				return s.Of(s.Left(l.side), s.Right(l.side), s.Top(l.ruleY-theme.RoomBar-baseline(theme.Text12)))
			})).Children(func() {
				text(func() string { return roomRules(r().Settings) }, theme.Text12, theme.InkMuted).Style(s.TextAlign(s.Center), s.MaxLines(2), s.MinWidth(0))
			})
			pavilion(func() (float32, float32, float32) { l := l(); return l.cx, l.pavilionY - theme.RoomBar, l.k }, joined, seen)
			ui.Show(joined, func() {
				ui.Box().Style(s.Position(s.Absolute), s.Insets(0), arrive).Children(func() {
					// This account on the left, the other on the right.
					roomPlayer(l, true, func() roomSeat { return seatOf(r(), sat(), host(), wifi) })
					roomPlayer(l, false, func() roomSeat { return seatOf(r(), sat(), !host(), wifi) })
				})
			}, func() {
				lineAt(locales.WaitFriend, theme.Text16, theme.Ink, y(func(l roomLayout) float32 { return l.infoY - 8 }), s.FontWeight(s.Medium))
				lineAt(func() string {
					switch {
					case !wifi:
						return locales.RoomWaitNote()
					case e.Nearby.Get().Can:
						return locales.RoomWaitNoteWifi()
					}
					return locales.WifiRoomOpenNote() // rooms cannot be looked for here: only the address gets a friend in
				}, theme.Text14, theme.InkMuted, y(func(l roomLayout) float32 { return l.infoY + 18 }))
			})
			bar := footBar()
			verse(locales.ProverbFriend, func() (float32, float32, bool) { l := l(); return l.cx, l.verseY - theme.RoomBar, l.small }, func() ui.Rect {
				l := l()
				b := birdsOf(l.w, matchHills(l.w, l.u, true), l.u, bar())
				b.Y -= theme.RoomBar
				return b
			})
			key := func(from float32) s.Attr {
				return s.Of(s.Align(s.Stretch), at(func() ui.Rect {
					l := l()
					return ui.Rect{X: l.side, Y: l.u - from - theme.RoomBar, W: l.w - 2*l.side, H: 44}
				}))
			}
			ui.Show(func() bool { return host() && !joined() }, func() {
				label := locales.ShareInvite
				if wifi {
					label = locales.InviteFriend
				}
				ui.Column().Style(key(theme.RoomInvite)).Children(func() {
					component.SecondaryButton(component.Normal, label, func() { invite.Set(true) })
				})
			})
			ui.Show(func() bool { return !host() && ready() }, func() {
				lineAt(locales.WaitHost, theme.Text14, theme.InkMuted, y(func(l roomLayout) float32 { return l.u - theme.RoomWaitHost }))
			})
			// Why the host cannot start yet.
			ui.Show(func() bool { return host() && joined() && !ready() }, func() {
				lineAt(locales.WaitReady, theme.Text14, theme.InkMuted, y(func(l roomLayout) float32 { return l.u - theme.RoomWaitHost }))
			})
			ui.Column().Style(key(theme.RoomKeyTop)).Children(func() {
				// The server starts a room once its guest is ready (start-room); the host has no ready of its own.
				ui.Show(func() bool { return host() && ready() }, func() {
					component.PrimaryButton(component.Normal, locales.StartGame, e.Core.StartRoom).Disabled(busy)
				})
				ui.Show(func() bool { return host() && !ready() }, func() { component.UnreadyButton(locales.StartGame) })
				ui.Show(func() bool { return !host() && ready() }, func() {
					component.SecondaryButton(component.Normal, locales.CancelReady, func() { e.Core.SetReady(false) }).Disabled(busy)
				})
				ui.Show(func() bool { return !host() && !ready() }, func() {
					component.PrimaryButton(component.Normal, locales.Ready, func() { e.Core.SetReady(true) }).Disabled(busy)
				})
			})
		})
	})
}

// roomLayout is where a room page has its parts in a page w wide and u high,
// its header included (visual draft, room). The pavilion, the saying and the
// keys stay where they are whoever sits down or gets ready; the lines of an
// empty seat and of the two seated share the middle between the pavilion's
// water and the saying, infoY.
type roomLayout struct {
	w, u, cx, side float32
	ruleY          float32 // the rules' baseline
	k, pavilionY   float32
	infoY, verseY  float32
	small          bool
}

func roomLayoutOf(w, u float32, wifi bool) roomLayout {
	l := roomLayout{w: w, u: u, cx: w / 2, side: pageSide(w), ruleY: theme.RoomRuleOnline, verseY: u - theme.RoomVerse, small: u < theme.RoomLow}
	if wifi {
		l.ruleY = theme.RoomRuleWifi
	}
	base := l.ruleY + 12
	space := l.verseY - 113 - base
	l.k = max(0.1, min(w/360, space/theme.RoomPavilionH, theme.PavilionMost))
	l.pavilionY = base + space/2
	sceneBottom, verseTop := l.pavilionY+105*l.k, l.verseY-8
	if l.small {
		verseTop = l.verseY - 7
	}
	l.infoY = (sceneBottom + verseTop) / 2
	return l
}

// roomSeat is one of the two seated in a room.
type roomSeat struct {
	player protocol.Player
	host   bool
	side   string // red or black once the sides are settled, else ""
	ready  bool
	status bool // the seat shows whether it is ready
}

// seatOf is the host's seat or the guest's. A side is settled in xiangqi with
// the host on Red or on Black. Only a guest gets ready (ws.md, set-ready): the
// host's seat shows its role alone.
func seatOf(r protocol.Room, g protocol.RoomGuest, isHost, wifi bool) roomSeat {
	v := roomSeat{player: r.Host.Player, host: true}
	if !isHost {
		v = roomSeat{player: g.Player, ready: g.Ready, status: true}
	}
	if side := r.Settings.HostSide; r.Settings.Game == "xiangqi" && (side == "red" || side == "black") {
		if v.side = "black"; (side == "red") == isHost {
			v.side = "red"
		}
	}
	return v
}

// roomPlayer is one of the two seated: the avatar with the side's seal, the
// nickname cut to the room it has, and the role with the seat's state.
func roomPlayer(l func() roomLayout, me bool, of func() roomSeat) {
	v := of
	where := func() (x, y, r float32) {
		l := l()
		x, r = l.cx+10, theme.RoomAvatar
		if me {
			x = l.side
		}
		if l.small {
			r = theme.RoomAvatarSmall
		}
		return x + r + 3, l.infoY - theme.RoomBar, r
	}
	seated(where, func() *string { return v().player.Avatar }, func() string { return v().side })
	// span is where the seat's two lines of text begin, the width they have,
	// never less than none, and the avatar's middle they are set about.
	span := func() (from, width, at float32) {
		l := l()
		x, at, r := where()
		from = x + r + theme.RoomSeatText
		to := l.w - l.side
		if me {
			to = l.cx - theme.RoomSeatEnd
		}
		return from, max(0, to-from), at
	}
	lines := func(y float32) s.Attr {
		return s.Of(s.Position(s.Absolute), s.SingleLine(true), s.Dynamic(func() s.Attr {
			from, width, at := span()
			return s.Of(s.Left(from), s.Width(width), s.Top(at+y))
		}))
	}
	text(func() string { return v().player.Name }, theme.Text16, theme.Ink).Style(lines(-4 - baseline(theme.Text16)))
	// The role and the state of the seat, and the state alone.
	role := func() (whole, state string) {
		v, role := v(), locales.RoomGuest()
		if v.host {
			role = locales.RoomHost()
		}
		switch {
		case !v.status:
			return role, role
		case v.ready:
			return locales.RoleReady(role), locales.SeatReady()
		}
		return locales.RoleNotReady(role), locales.SeatNotReady()
	}
	// They always show whole, the nickname above being the one text that is
	// cut. Where a language's words are wider than the seat they are set a
	// little smaller; wider still, the state shows without the role, which
	// the other seat's 房主 leaves no doubt about.
	type line struct {
		words        string
		size, x, top float32
		ready        bool
	}
	set := ui.NewMemo(func() line {
		v := v()
		tx, width, at := span()
		look := component.TextStyle(theme.Text12)
		if v.status && v.ready {
			look = s.Of(look, s.FontWeight(s.Semibold))
		}
		whole, state := role()
		out := line{words: whole, x: tx, ready: v.status && v.ready}
		if out.size = fitted(whole, width, theme.Text12.Size, theme.RoleLeast, look); wide(whole, look, s.FontSize(out.size)) > width {
			out.words, out.size = state, fitted(state, width, theme.Text12.Size, theme.RoleLeast, look)
		}
		out.top = at + 17 - baseline(theme.Text12, s.FontSize(out.size))
		return out
	}).Get
	text(func() string { return set().words }, theme.Text12, theme.InkMuted).Style(s.Position(s.Absolute), s.NoWrap(true), s.Dynamic(func() s.Attr {
		v := set()
		look := s.Of(s.FontSize(v.size), s.Left(v.x), s.Top(v.top))
		if v.ready {
			look = s.Of(look, s.TextColor(theme.Ink), s.FontWeight(s.Semibold))
		}
		return look
	}))
}

// shareSheet is 分享邀请 of an online room: the number, to hand to the system's
// share sheet or to copy.
func shareSheet(e Env, open *ui.Signal[bool], code func() string) {
	c := ui.Current()
	copyCode := func() {
		c.WriteClipboard(ui.Untrack(code))
		component.ShowToast(c, locales.RoomCodeCopied())
		open.Set(false)
	}
	component.Sheet(open, locales.InviteFriend, func() {
		text(func() string { return locales.RoomNumberIs(code()) }, theme.Title18, theme.Ink).Style(s.PaddingTop(theme.Space24), s.PaddingBottom(theme.Space8), s.TextAlign(s.Center))
	}, func() {
		ui.Column().Style(s.MarginTop(theme.Space16), s.Gap(theme.Space12)).Children(func() {
			component.PrimaryButton(component.Normal, locales.ShareToFriend, func() {
				// Where the system has no sheet to share with, the number is copied.
				if e.Share == nil || !e.Share(locales.ShareRoomText(ui.Untrack(code))) {
					copyCode()
					return
				}
				open.Set(false)
			})
			component.SecondaryButton(component.Normal, locales.CopyRoomCode, copyCode)
		})
	})
}

// dissolveText is what dissolving the room does to the one invited.
func dissolveText(wifi bool) func() string {
	if wifi {
		return locales.WifiDissolveText
	}
	return locales.DissolveText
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
