package page

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/account"
	"github.com/nova-digital-tech/xiaoju-clients/core/lan"
	"github.com/nova-digital-tech/xiaoju-clients/core/local"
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
// and over Wi-Fi, and the two ways into a room. Online they open, in place, the
// settings of a new room (P14) and the input of a room number (P15), and need an
// account, asked for when one is pressed; over Wi-Fi they open the settings and
// the list of nearby rooms, and need neither account nor server. Changing the
// choice asks for nothing. The core opens the room once it is created or joined.
func Friend(e Env) {
	// Each visit starts from what the user can do: the choice is not kept.
	wifi := ui.NewSignal(e.Account.Peek().Me == nil)
	create, createWifi, join := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	// Entering the room leaves this page below it; the sheets are shut for the
	// way back.
	ui.WatchFunc(func() bool { return e.Room.Get().Room != nil }, func(in, _ bool) {
		if in {
			create.Set(false)
			createWifi.Set(false)
			join.Set(false)
		}
	}, nil)
	createSheet(e, create, false, false)
	createSheet(e, createWifi, false, true)
	joinSheet(e, join)
	login := ui.NewSignal(false)
	// After the log-in the page comes again with the panel that asked for it.
	wanted := ""
	loginSheet(login, component.AppOverlay, locales.LoginFriendTitle, locales.LoginFriendText, func() {
		e.LogIn(func() {
			e.goOn(wanted, 0)
			e.Open(core.PageFriend, "")
		})
	})
	openCreate := func() { create.Set(true) }
	openJoin := func() {
		e.JoinFailed.Set("")
		join.Set(true)
	}
	account := func(name string, open func()) func() {
		do := e.online(login, open)
		return func() {
			wanted = name
			do()
		}
	}
	if e.Account.Peek().Me != nil {
		switch {
		case e.goesOn(pendingCreate, 0):
			openCreate()
		case e.goesOn(pendingJoin, 0):
			openJoin()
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
		component.Pressable(onClick).Label(title).Disabled(off).Style(s.Align(s.Stretch), by(func(f float32) s.Attr { return s.Height(76 + 34*f) }), s.Dynamic(func() s.Attr {
			if off() {
				return s.Opacity(theme.FriendsOff)
			}
			return s.Opacity(1)
		})).Children(func() {
			ui.Row().Style(component.Sink, s.Grow(1), s.Align(s.Center), s.PaddingRight(theme.Space16), by(func(f float32) s.Attr { return s.Of(s.PaddingLeft(15+f), s.Gap(13+f)) })).Children(func() {
				ui.Row().AccessHidden(true).Style(s.NoShrink(true), s.Radius(theme.RadiusFull), s.Background(disc), s.Align(s.Center), s.Justify(s.Center),
					by(func(f float32) s.Attr { return s.Size(s.Px(38+10*f), s.Px(38+10*f)) })).Children(func() {
					ui.Icon(mark).Style(s.Size(s.Px(theme.TicketIcon), s.Px(theme.TicketIcon)), s.TextColor(ink))
				})
				ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(theme.Space4)).Children(func() {
					text(title, theme.Title18, theme.Ink).Style(s.SingleLine(true), by(func(f float32) s.Attr { return s.FontSize(17 + 2*f) }))
					text(note, theme.Text12, theme.InkMuted)
				})
				ui.Icon(nextIcon).Style(s.Size(s.Px(theme.RowArrow), s.Px(theme.RowArrow)), s.NoShrink(true), s.TextColor(theme.Ink))
			})
		})
	}
	component.Header(locales.PageFriend, e.Router.Back, nil)
	scroll(func() {
		column(func() {
			ui.Column().Style(s.Grow(1), s.Padding(0, theme.Space20, theme.Space16), by(func(f float32) s.Attr { return s.Of(s.PaddingTop(11+12*f), s.Gap(12+10*f)) })).Children(func() {
				friendScene(wifi, by(func(f float32) s.Attr { return s.Height(170 + 100*f) }))
				ui.Column().Style(s.NoShrink(true), s.Radius(theme.FriendsCardRadius), s.Background(theme.FriendsCard), s.BorderWidth(theme.RuleWidth), s.BorderColor(theme.FriendsCardBorder)).Children(func() {
					way(homeIcon, theme.FriendsCreate, theme.FriendsCreateIcon, locales.CreateRoom, either(e.orDown(locales.CreateRoomNote), locales.CreateWifiNote),
						press(account(pendingCreate, openCreate), func() { createWifi.Set(true) }))
					ui.Box().Style(s.Height(theme.RuleWidth), s.MarginX(theme.FriendsRowInset), s.Background(theme.FriendsCardLine))
					way(enterIcon, theme.FriendsJoin, theme.FriendsJoinIcon, locales.JoinRoom, either(e.orDown(locales.JoinRoomNote), joinNote),
						press(account(pendingJoin, openJoin), openNearby))
				})
				// While the server cannot be reached the line under the ways is the way to the other.
				ui.Show(off, func() {
					component.Pressable(func() { wifi.Set(true) }).Label(locales.WifiInstead).Style(s.AlignSelf(s.Center), s.MinHeight(44), s.Align(s.Center)).Children(func() {
						text(locales.WifiInstead, theme.Text12, theme.InkMuted).Style(component.Sink, s.TextAlign(s.Center))
					})
				}, func() {
					text(either(locales.FriendHintOnline, locales.FriendHintWifi), theme.Text12, theme.InkMuted).Style(s.TextAlign(s.Center))
				})
				// The hills take what is left under the ways, to the foot of the page.
				ui.Column().Style(s.Grow(1)).Children(func() {
					ui.Box().AccessHidden(true).Style(s.Position(s.Absolute), s.Top(0), s.Left(-theme.Space20), s.Right(-theme.Space20), s.Bottom(-theme.Space16)).Draw(func(p *ui.Painter, r ui.Rect) {
						if h := min(r.H, theme.FootHills); h >= theme.FootHillsLeast {
							drawHills(p, ui.Rect{X: r.X, Y: r.Y + r.H - h, W: r.W, H: h})
						}
					})
					proverb(locales.ProverbFriend)
				})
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
				component.Pressable(func() { wifi.Set(near) }).Role(ui.RoleRadio).Checked(on).Label(title).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(s.Fill),
					s.Align(s.Center), s.Justify(s.Center), s.Gap(theme.Space8), s.Radius(theme.RadiusMd), s.Dynamic(func() s.Attr {
						if on() {
							return s.Of(s.Background(theme.FriendsSwitchOn), s.TextColor(theme.Paper))
						}
						return s.TextColor(theme.Ink)
					})).Children(func() {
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

// createSheet is the settings of a new room (P14): the game, the side, the
// base time and the move limit from the choices of the modes, and for xiangqi
// the pieces the host gives, on the host's half. With edit it changes the
// settings of the room the host is in, starting from them (P16). A wifi room takes its
// times from the client's own lists: there is no server to ask. It may have a password.
func createSheet(e Env, open *ui.Signal[bool], edit, wifi bool) {
	game := ui.NewSignal(roomGames[0])
	chosen := ui.NewSignal(sideRed)
	base, step := ui.NewSignal(int64(0)), ui.NewSignal(int64(0))
	given := ui.NewSignal(component.Handicap{})
	password, short := ui.NewSignal(""), ui.NewSignal(false) // short: sent with too few digits
	friend := func() protocol.FriendOptions {
		if wifi {
			return protocol.FriendOptions{BaseMs: local.BaseMs[:], MoveLimitMs: local.MoveLimitMs[:]}
		}
		return e.Mode.Get().Friend
	}
	// The choices come with the modes, read once at sign-in; when that failed,
	// opening the settings reads them again.
	ui.Watch(open.Get, func(now, _ bool) {
		if r := e.Room.Peek().Room; now && edit && r != nil {
			game.Set(r.Settings.Game)
			chosen.Set(sideOf(r.Settings.HostSide))
			base.Set(r.Settings.BaseMs)
			step.Set(r.Settings.MoveLimitMs)
			given.Set(handicapOf(r.Settings.Handicap))
			password.Set(e.Wifi.Peek().Password)
			short.Set(false)
		}
		if now && !wifi && !e.Mode.Peek().Loaded && e.Account.Peek().State == account.SignedIn {
			e.Core.LoadModes()
		}
	})
	// A choice not offered (none yet, or the modes read again) becomes the first.
	ui.WatchFunc(friend, func(f, _ protocol.FriendOptions) {
		if len(f.BaseMs) > 0 && !slices.Contains(f.BaseMs, base.Peek()) {
			base.Set(f.BaseMs[0])
		}
		if len(f.MoveLimitMs) > 0 && !slices.Contains(f.MoveLimitMs, step.Peek()) {
			step.Set(f.MoveLimitMs[0])
		}
	}, nil)
	ready := func() bool {
		return len(friend().BaseMs) > 0 && len(friend().MoveLimitMs) > 0 && !e.Room.Get().Busy && (edit || !e.Wifi.Get().Active)
	}
	title, label := locales.CreateRoom, locales.CreateRoom
	send := e.Core.CreateRoom
	if wifi {
		title = locales.CreateWifiRoom
		send = func(rs protocol.RoomSettings) { e.Core.HostWifi(rs, password.Peek()) }
	}
	if edit {
		title, label = locales.EditRoom, locales.Save
	}
	submit := func() {
		if !open.Peek() || !ui.Untrack(ready) {
			return
		}
		if n := len(password.Peek()); wifi && n != 0 && n != lan.PasswordLen {
			short.Set(true)
			return
		}
		rs := roomSettings(game.Peek(), chosen.Peek(), base.Peek(), step.Peek(), given.Peek())
		if edit {
			// The room shows the change once the server has made it.
			open.Set(false)
			if wifi && password.Peek() != e.Wifi.Peek().Password {
				e.Core.SetWifiPassword(password.Peek())
			}
			e.Core.UpdateRoom(rs)
			return
		}
		send(rs)
	}
	component.Sheet(open, title, func() {
		ui.Column().Style(s.PaddingTop(theme.Space8)).Children(func() {
			setupLine(locales.RoomGameKind, func() { component.Segmented(locales.RoomGameKind, game, roomGames, roomGameName) })
			setupLine(locales.ComputerSide, func() { component.Segmented(locales.ComputerSide, chosen, sides, side.String) })
			ui.Show(func() bool { return len(friend().BaseMs) > 0 }, func() {
				setupLine(locales.GameTime, func() {
					component.Segmented(locales.GameTime, base, ui.Untrack(friend).BaseMs, minutes)
				})
			})
			ui.Show(func() bool { return len(friend().MoveLimitMs) > 0 }, func() {
				setupLine(locales.MoveTime, func() {
					component.Segmented(locales.MoveTime, step, ui.Untrack(friend).MoveLimitMs, seconds)
				})
			})
			if wifi {
				setupLine(locales.WifiPassword, func() {
					passwordInput(password, locales.WifiPasswordOptional, nil, submit).Label(locales.WifiPassword).OnChange(func() {
						short.Set(false)
						password.Set(digits(password.Peek(), lan.PasswordLen))
					})
				})
				ui.Show(short.Get, func() { text(locales.WifiPasswordShort, theme.Text12, theme.Danger) })
			}
			// A jieqi room gives no pieces (ws.md 4.1).
			ui.Show(func() bool { return game.Get() == "xiangqi" }, func() {
				// The host's pieces in the host's colour; Red's while the side
				// is left to chance, as the squares are named.
				host := func() rules.Color {
					if chosen.Get() == sideBlack {
						return rules.Black
					}
					return rules.Red
				}
				handicapField(given, locales.RoomHandicapHint, host, e.Skin.Get)
			})
		})
	}, func() {
		component.PrimaryButton(component.Normal, label, submit).Disabled(func() bool { return !ready() }).Style(s.MarginTop(theme.Space16))
	})
}

// joinSheet is the input of a room number (P15). The server's answer to a
// wrong number, a full room or a closed one shows below the input, which keeps
// what was typed until it is edited.
func joinSheet(e Env, open *ui.Signal[bool]) {
	code := ui.NewSignal("")
	short := ui.NewSignal(false) // 加入 was pressed with fewer digits
	// sent is the number last sent: a refusal is about it, and shows only
	// while the input still holds it, however late the reply.
	sent := ui.NewSignal("")
	failure := func() string {
		if short.Get() {
			return locales.RoomCodeShort()
		}
		if code.Get() != sent.Get() {
			return ""
		}
		if f := joinFailureText[e.JoinFailed.Get()]; f != nil {
			return f()
		}
		return ""
	}
	submit := func() {
		if !open.Peek() || e.Room.Peek().Busy {
			return
		}
		if len(code.Peek()) != roomCodeLen {
			short.Set(true)
			return
		}
		e.JoinFailed.Set("")
		sent.Set(code.Peek())
		e.Core.JoinRoom(code.Peek())
	}
	component.Sheet(open, locales.JoinRoom, func() {
		ui.Column().Style(s.PaddingTop(theme.Space20)).Children(func() {
			in := component.TextInput(code, locales.RoomCodePlaceholder, failure, submit)
			in.Label(locales.RoomCode)
			in.Keyboard(ui.KeyboardNumber).OnChange(func() {
				short.Set(false)
				e.JoinFailed.Set("")
				code.Set(digits(code.Peek(), roomCodeLen))
			})
		})
	}, func() {
		component.PrimaryButton(component.Normal, locales.Join, submit).KeepFocus().Style(s.MarginTop(theme.Space20)).Disabled(func() bool { return e.Room.Get().Busy })
	})
}

var (
	homeIcon  = icon("M1 10L11 1L21 10M4 8V20H18V8M11 10V17M7.5 13.5H14.5") // the draft's house, with a plus
	enterIcon = icon("M10 2H19V20H10M1 11H14M9 6L14 11L9 16")               // its door, entering
	globeIcon = icon("M1 11a10 10 0 1 0 20 0a10 10 0 1 0-20 0M11 1a4.5 10 0 1 0 0 20a4.5 10 0 1 0 0-20M1 11h20M2.5 6h17M2.5 16h17")
	wifiIcon  = icon("M0 5a15.6 15.6 0 0 1 22 0M4 9.4a10 10 0 0 1 14 0M8 13.8a4.3 4.3 0 0 1 6 0M10.4 18a.6 .6 0 1 0 1.2 0a.6 .6 0 1 0-1.2 0")
	scanIcon  = icon("M3 8V3h5M14 3h5v5M19 14v5h-5M8 19H3v-5M6 11h10")
)
