package page

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// roomCodeLen is how many digits a room number has (ws.md 4.1).
const roomCodeLen = 7

// JoinFailures are the status codes of join-room that show at the room-number
// input instead of as a toast (product doc §7.2): a wrong number or a closed
// room (both room-not-found), a full room, and one whose game is on.
var JoinFailures = []string{protocol.CodeRoomNotFound, "room-full", "room-playing"}

var joinFailureText = map[string]func() string{
	protocol.CodeRoomNotFound: locales.CodeRoomNotFound,
	"room-full":               locales.CodeRoomFull,
	"room-playing":            locales.CodeRoomPlaying,
}

// Friend is the friend page (P13): a scene with the choice between playing online
// and over Wi-Fi, and the two ways into a room, each a page of its own. Online
// they are the settings of a new room (P14) and the input of a room number
// (P15), and need an account, asked for when one is pressed; over Wi-Fi they are
// the settings and the list of nearby rooms, and need neither account nor server. Changing the
// choice asks for nothing. The core opens the room once it is created or joined.
func Friend(e Env) {
	// The way shown first is what the user can do; the page stays under the
	// pages it opens, so the way chosen is the one come back to.
	wifi := ui.NewSignal(e.Account.Peek().Me == nil)
	login := ui.NewSignal(false)
	// After the log-in the page comes again, under the page that asked for it.
	wanted := core.PageCreateRoom
	loginSheet(login, nil, locales.LoginFriendTitle, locales.LoginFriendText, func() {
		e.LogIn(func() {
			e.Open(core.PageFriend, "")
			e.Open(wanted, "")
		})
	})
	account := func(to core.Page) func() {
		do := e.online(login, func() { e.Open(to, "") })
		return func() {
			wanted = to
			do()
		}
	}
	// off: the way chosen needs the server, which cannot be reached.
	off := func() bool { return !wifi.Get() && e.Link.Get().Down }
	// either is the text or the press of the way chosen.
	either := func(online, near func() string) func() string {
		return func() string {
			if wifi.Get() {
				return near()
			}
			return online()
		}
	}
	press := func(online, near func()) func() {
		return func() {
			if wifi.Peek() {
				near()
			} else {
				online()
			}
		}
	}
	// Where rooms nearby cannot be looked for the address is typed at once.
	joinNote := func() string {
		switch {
		case !e.Nearby.Get().Can:
			return byAddress(e)()
		case e.Phone():
			return locales.JoinNearbyNote()
		}
		return locales.JoinNearbyTypeNote()
	}
	openNearby := func() {
		if e.Nearby.Peek().Can {
			e.Open(core.PageNearby, "")
		} else {
			e.Open(core.PageJoinWifi, "")
		}
	}
	by := byHeight()
	way := func(mark *ui.SVG, disc, ink s.Color, title, note func() string, onClick func()) {
		component.Key(onClick).Label(title).Disabled(off).Style(s.Align(s.Stretch), by(func(f float32) s.Attr { return s.Height(76 + 34*f) }), s.Dynamic(func() s.Attr {
			if off() {
				return s.Opacity(theme.FriendsOff)
			}
			return s.Opacity(1)
		})).Children(func() {
			component.RowWash(false)
			ui.Row().Style(s.Grow(1), s.Align(s.Center), s.PaddingRight(theme.Space16), by(func(f float32) s.Attr { return s.Of(s.PaddingLeft(15+f), s.Gap(13+f)) })).Children(func() {
				ui.Row().AccessHidden(true).Style(s.NoShrink(true), s.Radius(theme.RadiusFull), s.Background(disc), s.Align(s.Center), s.Justify(s.Center),
					by(func(f float32) s.Attr { return s.Size(s.Px(38+10*f), s.Px(38+10*f)) })).Children(func() {
					ui.Icon(mark).Style(s.Size(s.Px(theme.TicketIcon), s.Px(theme.TicketIcon)), s.TextColor(ink))
				})
				ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(theme.Space4)).Children(func() {
					text(title, theme.Title18, theme.Ink).Style(s.SingleLine(true), by(func(f float32) s.Attr { return s.FontSize(17 + 2*f) }))
					text(note, theme.Text12, theme.InkMuted)
				})
				ui.Icon(nextIcon).Style(s.Size(s.Px(theme.RowArrow), s.Px(theme.RowArrow)), s.NoShrink(true), s.TextColor(theme.Ink), component.NextShift())
			})
		})
	}
	rest := hillsOver(false, theme.Space16)
	component.Header(locales.PageFriend, e.Router.Back, nil)
	scroll(func() {
		column(func() {
			ui.Column().Style(s.Grow(1), s.Padding(0, theme.Space20, theme.Space16), by(func(f float32) s.Attr { return s.Of(s.PaddingTop(11+12*f), s.Gap(12+10*f)) })).Children(func() {
				friendScene(wifi, by(func(f float32) s.Attr { return s.Height(170 + 100*f) }))
				ui.Column().Style(s.NoShrink(true), s.Radius(theme.FriendsCardRadius), s.Background(theme.FriendsCard), s.BorderWidth(theme.RuleWidth), s.BorderColor(theme.FriendsCardBorder)).Children(func() {
					way(homeIcon, theme.FriendsCreate, theme.FriendsCreateIcon, locales.CreateRoom, either(e.orDown(locales.CreateRoomNote), locales.CreateWifiNote),
						press(account(core.PageCreateRoom), func() { e.Open(core.PageCreateRoom, WifiArg) }))
					ui.Box().Style(s.Height(theme.RuleWidth), s.MarginX(theme.FriendsRowInset), s.Background(theme.FriendsCardLine))
					way(enterIcon, theme.FriendsJoin, theme.FriendsJoinIcon, locales.JoinRoom, either(e.orDown(locales.JoinRoomNote), joinNote),
						press(account(core.PageJoinRoom), openNearby))
				})
				// While the server cannot be reached the line under the ways is the way to the other.
				ui.Show(off, func() {
					component.Key(func() { wifi.Set(true) }).Label(locales.WifiInstead).Style(s.AlignSelf(s.Center), s.MinHeight(44), s.Align(s.Center)).Children(func() {
						component.PlainWash(s.Insets(theme.Space8, -theme.Space8))
						text(locales.WifiInstead, theme.Text12, theme.InkMuted).Style(component.Dip(), s.TextAlign(s.Center))
					})
				}, func() {
					text(either(locales.FriendHintOnline, locales.FriendHintWifi), theme.Text12, theme.InkMuted).Style(s.TextAlign(s.Center))
				})
				// The hills take what is left under the ways, to the foot of the page.
				rest(ui.Column().Style(s.Grow(1)).Children(func() {
					proverb(locales.ProverbFriend)
				}))
			})
		})
	})
}

// friendScene is the scene at the top of the friend page, which follows the way
// chosen, and over its foot the choice itself.
func friendScene(wifi *ui.Signal[bool], high s.Attr) {
	over := s.Of(s.Position(s.Absolute), s.Insets(0))
	ui.Box().Style(high, s.NoShrink(true), s.Radius(theme.FriendsSceneRadius), s.Overflow(s.Clip)).Children(func() {
		ui.Show(wifi.Get, func() { landscape(sceneWifi).Style(over) }, func() { landscape(sceneOnline).Style(over) })
		ui.Box().AccessHidden(true).Style(over, s.Radius(theme.FriendsSceneRadius), s.BorderWidth(theme.RuleWidth), s.BorderColor(theme.FriendsSceneBorder))
		ui.Column().Style(s.Position(s.Absolute), s.Left(theme.Space16), s.Top(theme.Space12), s.Gap(theme.Space4)).Children(func() {
			text(func() string {
				if wifi.Get() {
					return locales.WayWifiTitle()
				}
				return locales.WayOnlineTitle()
			}, theme.Title18, theme.Ink)
			text(func() string {
				if wifi.Get() {
					return locales.WayWifiNote()
				}
				return locales.WayOnlineNote()
			}, theme.Text12, theme.InkMuted)
		})
		ui.Row().Role(ui.RoleRadioGroup).Label(locales.WayLabel).Style(s.Position(s.Absolute), s.Left(theme.FriendsSwitchInset), s.Right(theme.FriendsSwitchInset), s.Bottom(theme.FriendsSwitchInset),
			s.Height(theme.FriendsSwitchHeight), s.Padding(theme.FriendsSwitchPad-theme.RuleWidth), s.Radius(theme.RadiusMd+theme.FriendsSwitchPad), s.Background(theme.FriendsSwitch),
			s.BorderWidth(theme.RuleWidth), s.BorderColor(theme.FriendsSwitchBorder)).Children(func() {
			for _, near := range []bool{false, true} {
				on := func() bool { return wifi.Get() == near }
				title, mark := locales.WayOnline, globeIcon
				if near {
					title, mark = locales.WayWifi, wifiIcon
				}
				component.Key(func() { wifi.Set(near) }).Role(ui.RoleRadio).Checked(on).Label(title).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(s.Fill),
					s.Align(s.Center), s.Justify(s.Center), s.Gap(theme.Space8), s.Radius(theme.RadiusMd), s.Dynamic(func() s.Attr {
						if on() {
							return s.Of(s.Background(theme.FriendsSwitchOn), s.TextColor(theme.Paper))
						}
						return s.TextColor(theme.Ink)
					})).Children(func() {
					component.OptionWash(func() s.Color {
						if on() {
							return theme.HoverOptionWashOnInk
						}
						return theme.HoverOptionWash
					}, s.Radius(theme.RadiusMd))
					ui.Icon(mark).Style(s.Size(s.Px(theme.WifiMarkIcon), s.Px(theme.WifiMarkIcon)), s.NoShrink(true))
					ui.Text(title).Style(component.TextStyle(theme.Text14), s.FontSize(15), s.FontWeight(s.Semibold), s.SingleLine(true))
				})
			}
		})
	})
}

// roomSettings is what the settings of a new room ask for. The handicap is
// the host's, named on Red's half whatever side the host takes (ws.md 4.1);
// only a xiangqi room has one.
func roomSettings(game string, c side, base, step int64, given component.Handicap) protocol.RoomSettings {
	rs := protocol.RoomSettings{Game: game, HostSide: [...]string{sideRed: "red", sideRandom: "random", sideBlack: "black"}[c], BaseMs: base, MoveLimitMs: step, Handicap: []string{}}
	if game == "xiangqi" {
		for _, sq := range given.Squares() {
			rs.Handicap = append(rs.Handicap, sq.String())
		}
	}
	return rs
}

// sideOf is the choice of a room's hostSide.
func sideOf(hostSide string) side {
	switch hostSide {
	case "black":
		return sideBlack
	case "random":
		return sideRandom
	}
	return sideRed
}

// handicapOf is the handicap of a room's settings, as roomSettings names it.
func handicapOf(squares []string) component.Handicap {
	var h component.Handicap
	for _, name := range squares {
		if sq, err := rules.ParseSquare(name); err == nil {
			h[sq] = true
		}
	}
	return h
}

var roomGames = []string{"xiangqi", "jieqi"}

func roomGameName(g string) string {
	if g == "jieqi" {
		return locales.PageJieqi()
	}
	return locales.PageXiangqi()
}

var (
	homeIcon  = icon("M1 10L11 1L21 10M4 8V20H18V8M11 10V17M7.5 13.5H14.5") // the draft's house, with a plus
	enterIcon = icon("M10 2H19V20H10M1 11H14M9 6L14 11L9 16")               // its door, entering
	globeIcon = icon("M1 11a10 10 0 1 0 20 0a10 10 0 1 0-20 0M11 1a4.5 10 0 1 0 0 20a4.5 10 0 1 0 0-20M1 11h20M2.5 6h17M2.5 16h17")
	wifiIcon  = icon("M0 5a15.6 15.6 0 0 1 22 0M4 9.4a10 10 0 0 1 14 0M8 13.8a4.3 4.3 0 0 1 6 0M10.4 18a.6 .6 0 1 0 1.2 0a.6 .6 0 1 0-1.2 0")
	scanIcon  = icon("M3 8V3h5M14 3h5v5M19 14v5h-5M8 19H3v-5M6 11h10")
)
