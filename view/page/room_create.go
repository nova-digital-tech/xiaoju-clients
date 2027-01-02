package page

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core/account"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// WifiArg is the argument of the page that creates a room for a Wi-Fi room.
const WifiArg = "wifi"

// wayMark is the way of playing at the right of the header of the pages that
// create and join a room.
func wayMark(wifi bool, side func() float32) func() {
	way := locales.WayOnlineShort
	if wifi {
		way = locales.WayWifiShort
	}
	return func() {
		text(way, theme.Text12, theme.InkMuted).Style(s.SingleLine(true), s.Dynamic(func() s.Attr { return s.PaddingRight(side()) }))
	}
}

// createLayout is how the page that creates a room divides a window w wide
// and u high, header included (Design System, RoomForm): everything follows
// the room there is, and no size is kept for a device.
type createLayout struct {
	side    float32
	lead    float32 // the line over the card
	row     float32 // a line of the card
	board   float32 // the handicap board's width
	compact bool    // no room for the board: a line opens it in a panel
}

func createLayoutOf(w, u float32, rows int) createLayout {
	l := createLayout{side: pageSide(w), lead: min(65, max(24, 31+(u-548)*0.116)), row: clamp(46+(u-548)*0.053, 44, 61)}
	width := w - 2*l.side
	end := theme.RoomBar + l.lead + roomCardHeight(rows, l.row)
	// Over the handicap board its title and its hint, under it the least
	// distance to the key and the key at the foot; the board is 9.2 pitches
	// wide and 4.3 high, and no wider than designed (visual spec, 四行让子盘).
	const over, under = theme.HandicapOver, theme.RoomBoardGap + theme.FootKey + theme.Space16
	l.board = max(0, min(component.HandicapWidth, width-4, float32(math.Floor(float64((u-end-over-under)*theme.HandicapWide/theme.HandicapHigh)))))
	l.compact = l.board < theme.RoomBoardLeast
	return l
}

// CreateRoom is the page that creates a friend room (P14), online or over
// Wi-Fi: the card of the settings, the pieces the host gives in a xiangqi
// room, and the key that creates it. The core opens the room once it exists;
// when it does not, the page stays with what was chosen.
func CreateRoom(e Env, arg string) {
	wifi := arg == WifiArg
	d := newRoomDraft()
	friend := d.times(e, wifi)
	// The choices come with the modes, read once at sign-in; when that failed,
	// the page reads them again.
	if !wifi && !e.Mode.Peek().Loaded && e.Account.Peek().State == account.SignedIn {
		e.Core.LoadModes()
	}
	hand, password := ui.NewSignal(false), ui.NewSignal(false)
	handSheet(e, hand, locales.HostHandicap, locales.RoomHandicapHint, d.given, d.host)
	if wifi {
		passwordSheet(password, d)
	}
	ready := func() bool {
		return len(friend().BaseMs) > 0 && len(friend().MoveLimitMs) > 0 && !e.Room.Get().Busy && !e.Wifi.Get().Active
	}
	create := func() {
		switch {
		case !ui.Untrack(ready):
		case wifi:
			e.Core.HostWifi(d.settings(), d.password.Peek())
		default:
			e.Core.CreateRoom(d.settings())
		}
	}
	size := pageRoom()
	l := ui.NewMemo(func() createLayout {
		rows := 2
		if len(friend().BaseMs) > 0 {
			rows++
		}
		if len(friend().MoveLimitMs) > 0 {
			rows++
		}
		if wifi {
			rows++
		}
		v := size()
		return createLayoutOf(v.Width, v.Height, rows)
	}).Get
	side := func() float32 { return l().side }
	component.Header(locales.CreateRoom, e.Router.Back, wayMark(wifi, side))
	scroll(func() {
		hills(func(w, u float32) hillsLook {
			return hillsUnder(w, u, (u+theme.RoomBar)*0.77-theme.RoomBar-theme.HillsGap, true)
		})
		ui.Column().Style(s.Grow(1), s.PaddingBottom(theme.Space16), s.Dynamic(func() s.Attr { return s.PaddingX(side()) })).Children(func() {
			ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Dynamic(func() s.Attr { return s.Height(l().lead) })).Children(func() {
				lead := locales.CreateOnlineLead
				if wifi {
					lead = locales.CreateWifiLead
				}
				text(lead, theme.Text12, theme.InkMuted).Style(s.FontSize(13), s.TextAlign(s.Center))
			})
			roomCard(d, friend, wifi, func() float32 { return l().row }, func() { password.Set(true) })
			ui.Show(d.xiangqi, func() {
				ui.Show(func() bool { return l().compact }, func() {
					handRow(d.given.Get, func() { hand.Set(true) })
				}, func() {
					ui.Column().Style(s.AlignSelf(s.Center), s.Width(s.Fill), s.Dynamic(func() s.Attr { return s.MaxWidth(l().board) })).Children(func() {
						handicapField(d.given, locales.RoomHandicapHint, d.host, e.Skin.Get)
					})
				})
				ui.Box().Style(s.Grow(1), s.MinHeight(theme.RoomBoardGap))
			}, func() {
				// A jieqi room gives no pieces: the pavilion has the room.
				text(locales.JieqiNoHandicap, theme.Text12, theme.InkMuted).Style(s.TextAlign(s.Center), s.MarginTop(theme.Space16))
				pavilionIn(e, func() bool { return true }, theme.Space16)
			})
			component.PrimaryButton(component.Normal, locales.CreateRoom, create).Disabled(func() bool { return !ready() }).Busy(func() bool { return e.Room.Get().Busy }).Style(s.NoShrink(true))
		})
	})
}

// pavilionIn is the pavilion in what room the column leaves, left out where that
// is too little; joined says a second player sits in it.
func pavilionIn(e Env, joined func() bool, least float32) {
	box := ui.Box().Style(s.Grow(1), s.Basis(0), s.MinHeight(least))
	size, seen := box.Size(), e.seen()
	box.Children(func() {
		ui.Show(func() bool { return size.Get().Height > theme.JoinSceneLeast }, func() {
			pavilion(func() (cx, cy, k float32) {
				v := size.Get()
				return v.Width / 2, v.Height / 2, min(v.Width/theme.PavilionBoxW, v.Height/theme.PavilionBoxH)
			}, joined, seen)
		})
	})
}
