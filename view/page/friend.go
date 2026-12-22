package page

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-core/rules"

	"github.com/nova-digital-tech/xiaoju-clients/core/account"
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

// Friend is the friend page (P13): two tickets that open, in place, the
// settings of a new room (P14) and the input of a room number (P15). The core
// opens the room once it is created or joined.
func Friend(e Env) {
	create, join := ui.NewSignal(false), ui.NewSignal(false)
	// Entering the room leaves this page below it; the sheets are shut for the
	// way back.
	ui.WatchFunc(func() bool { return e.Room.Get().Room != nil }, func(in, _ bool) {
		if in {
			create.Set(false)
			join.Set(false)
		}
	}, nil)
	createSheet(e, create, false)
	joinSheet(e, join)
	component.Header(locales.PageFriend, e.Router.Back, nil)
	scroll(func() {
		ui.Column().Style(s.Grow(1), s.Padding(theme.Space24, theme.Space20, theme.Space16)).Children(func() {
			ticket(locales.CreateRoom, locales.CreateRoomNote, func() { ticketIcon(homeIcon) }, locales.RoomGameKind, locales.RoomGameKinds, func() { create.Set(true) })
			ticket(locales.JoinRoom, locales.JoinRoomNote, func() { ticketIcon(enterIcon) }, locales.RoomCode, locales.RoomCodeDigits, func() {
				e.JoinFailed.Set("")
				join.Set(true)
			})
			proverb(locales.ProverbFriend)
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
// settings of the room the host is in, starting from them (P16).
func createSheet(e Env, open *ui.Signal[bool], edit bool) {
	game := ui.NewSignal(roomGames[0])
	chosen := ui.NewSignal(sideRed)
	base, step := ui.NewSignal(int64(0)), ui.NewSignal(int64(0))
	given := ui.NewSignal(component.Handicap{})
	friend := func() protocol.FriendOptions { return e.Mode.Get().Friend }
	// The choices come with the modes, read once at sign-in; when that failed,
	// opening the settings reads them again.
	ui.Watch(open.Get, func(now, _ bool) {
		if r := e.Room.Peek().Room; now && edit && r != nil {
			game.Set(r.Settings.Game)
			chosen.Set(sideOf(r.Settings.HostSide))
			base.Set(r.Settings.BaseMs)
			step.Set(r.Settings.MoveLimitMs)
			given.Set(handicapOf(r.Settings.Handicap))
		}
		if now && !e.Mode.Peek().Loaded && e.Account.Peek().State == account.SignedIn {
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
	ready := func() bool { return len(friend().BaseMs) > 0 && len(friend().MoveLimitMs) > 0 && !e.Room.Get().Busy }
	title, label := locales.CreateRoom, locales.CreateRoom
	if edit {
		title, label = locales.EditRoom, locales.Save
	}
	submit := func() {
		if !open.Peek() || !ui.Untrack(ready) {
			return
		}
		rs := roomSettings(game.Peek(), chosen.Peek(), base.Peek(), step.Peek(), given.Peek())
		if edit {
			// The room shows the change once the server has made it.
			open.Set(false)
			e.Core.UpdateRoom(rs)
			return
		}
		e.Core.CreateRoom(rs)
	}
	line := func(label func() string, control func()) {
		ui.Row().Style(s.Height(theme.RowHeight), s.Align(s.Center), s.Gap(theme.Space16), s.NoShrink(true)).Children(func() {
			text(label, theme.Text14, theme.Ink).Style(s.FontWeight(s.Semibold), s.NoShrink(true)).AccessHidden(true)
			ui.Box().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(control)
		})
	}
	component.Sheet(open, title, func() {
		ui.Column().Style(s.PaddingTop(theme.Space8)).Children(func() {
			line(locales.RoomGameKind, func() { component.Segmented(locales.RoomGameKind, game, roomGames, roomGameName) })
			line(locales.ComputerSide, func() { component.Segmented(locales.ComputerSide, chosen, sides, side.String) })
			ui.Show(func() bool { return len(friend().BaseMs) > 0 }, func() {
				line(locales.GameTime, func() {
					component.Segmented(locales.GameTime, base, ui.Untrack(friend).BaseMs, minutes)
				})
			})
			ui.Show(func() bool { return len(friend().MoveLimitMs) > 0 }, func() {
				line(locales.MoveTime, func() {
					component.Segmented(locales.MoveTime, step, ui.Untrack(friend).MoveLimitMs, seconds)
				})
			})
			// A jieqi room gives no pieces (ws.md 4.1).
			ui.Show(func() bool { return game.Get() == "xiangqi" }, func() {
				ui.Row().Style(s.MarginTop(theme.Space12), s.Align(s.Center), s.Gap(theme.Space8)).Children(func() {
					text(locales.HandicapTitle, theme.Text16, theme.Ink).Style(s.FontWeight(s.Semibold))
					text(func() string {
						if n := given.Get().Count(); n > 0 {
							return locales.HandicapCount(n)
						}
						return locales.HandicapNone()
					}, theme.Text12, theme.InkMuted).Style(s.Grow(1))
					ui.Show(func() bool { return given.Get().Count() > 0 }, func() {
						component.Pressable(func() { given.Set(component.Handicap{}) }).Label(locales.ClearHandicap).Children(func() {
							text(locales.ClearHandicap, theme.Text14, theme.Ink).Style(component.Sink, s.FontWeight(s.Semibold))
						})
					})
				})
				text(locales.RoomHandicapHint, theme.Text12, theme.InkMuted).Style(s.MarginBottom(theme.Space12))
				// The host's pieces in the host's colour; Red's while the side
				// is left to chance, as the squares are named.
				host := func() rules.Color {
					if chosen.Get() == sideBlack {
						return rules.Black
					}
					return rules.Red
				}
				component.HandicapBoard(host, given.Get, e.Skin.Get, func(sq rules.Square) {
					given.Update(func(h component.Handicap) component.Handicap { h[sq] = !h[sq]; return h })
				})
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

// ticketIcon is the mark of a friend ticket: a line icon on a soft disc
// (visual draft, gameCard's icon mark).
func ticketIcon(svg *ui.SVG) {
	ui.Row().AccessHidden(true).Style(s.Size(s.Px(theme.TicketIconDisc), s.Px(theme.TicketIconDisc)), s.NoShrink(true), s.Radius(theme.RadiusFull),
		s.Background(theme.SurfaceSoft), s.BorderWidth(theme.RuleWidth), s.BorderColor(theme.Line), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		ui.Icon(svg).Style(s.Size(s.Px(theme.TicketIcon), s.Px(theme.TicketIcon)), s.TextColor(theme.Ink))
	})
}

var (
	homeIcon  = icon("M2 10l9-8 9 8M5 9v11h12V9")       // the draft's home
	enterIcon = icon("M9 3h8v16H9M2 11h10M8 7l4 4-4 4") // its 退出, entering
)
