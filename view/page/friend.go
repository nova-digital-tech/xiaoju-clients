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
	createSheet(e, create)
	joinSheet(e, join)
	component.Header(locales.PageFriend, e.Router.Back, nil)
	scroll(func() {
		ui.Column().Style(s.Grow(1), s.Padding(theme.Space24, theme.Space20, theme.Space16)).Children(func() {
			ticket(locales.CreateRoom, locales.CreateRoomNote, func() { roomArt(false) }, locales.RoomGameKind, locales.RoomGameKinds, func() { create.Set(true) })
			ticket(locales.JoinRoom, locales.JoinRoomNote, func() { roomArt(true) }, locales.RoomCode, locales.RoomCodeDigits, func() {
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

var roomGames = []string{"xiangqi", "jieqi"}

func roomGameName(g string) string {
	if g == "jieqi" {
		return locales.PageJieqi()
	}
	return locales.PageXiangqi()
}

// createSheet is the settings of a new room (P14): the game, the side, the
// base time and the move limit from the choices of the modes, and for xiangqi
// the pieces the host gives, on the host's half.
func createSheet(e Env, open *ui.Signal[bool]) {
	game := ui.NewSignal(roomGames[0])
	chosen := ui.NewSignal(sideRed)
	base, step := ui.NewSignal(int64(0)), ui.NewSignal(int64(0))
	given := ui.NewSignal(component.Handicap{})
	friend := func() protocol.FriendOptions { return e.Mode.Get().Friend }
	// The choices come with the modes, read once at sign-in; when that failed,
	// opening the settings reads them again.
	ui.Watch(open.Get, func(now, _ bool) {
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
	submit := func() {
		if open.Peek() && ui.Untrack(ready) {
			e.Core.CreateRoom(roomSettings(game.Peek(), chosen.Peek(), base.Peek(), step.Peek(), given.Peek()))
		}
	}
	line := func(label func() string, control func()) {
		ui.Row().Style(s.Height(theme.RowHeight), s.Align(s.Center), s.Gap(theme.Space16), s.NoShrink(true)).Children(func() {
			text(label, theme.Text14, theme.Ink).Style(s.FontWeight(s.Semibold), s.NoShrink(true)).AccessHidden(true)
			ui.Box().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(control)
		})
	}
	component.Sheet(open, locales.CreateRoom, func() {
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
			component.PrimaryButton(component.Normal, locales.CreateRoom, submit).Disabled(func() bool { return !ready() }).Style(s.MarginTop(theme.Space20))
		})
	})
}

// joinSheet is the input of a room number (P15). The server's answer to a
// wrong number, a full room or a closed one shows below the input, which keeps
// what was typed until it is edited.
func joinSheet(e Env, open *ui.Signal[bool]) {
	code := ui.NewSignal("")
	short := ui.NewSignal(false) // 加入 was pressed with fewer digits
	failure := func() string {
		if short.Get() {
			return locales.RoomCodeShort()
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
		e.Core.JoinRoom(code.Peek())
	}
	component.Sheet(open, locales.JoinRoom, func() {
		ui.Column().Style(s.PaddingTop(theme.Space20), s.Gap(theme.Space20)).Children(func() {
			in := component.TextInput(code, locales.RoomCodePlaceholder, failure, submit)
			in.Label(locales.RoomCode)
			in.Keyboard(ui.KeyboardNumber).OnChange(func() {
				short.Set(false)
				e.JoinFailed.Set("")
				code.Set(digits(code.Peek(), roomCodeLen))
			})
			component.PrimaryButton(component.Normal, locales.Join, submit).Disabled(func() bool { return e.Room.Get().Busy })
		})
	})
}

// roomArt is the mark of a friend ticket on a dark disc: a house with a plus
// for creating a room, an open door for joining one (visual draft, roomArt).
func roomArt(door bool) {
	ui.Box().AccessHidden(true).Style(s.Size(s.Px(cardPiece+8), s.Px(cardPiece+8)), s.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		disc := ui.Rect{X: cx - 28, Y: cy - 28, W: 56, H: 56}
		p.Fill(disc, theme.Ink, 28)
		p.Border(disc, theme.BtnSecondaryBorder, 1.2, 28)
		fill := func(c s.Color, pts ...[2]float32) {
			path := &ui.Path{}
			for i, pt := range pts {
				if i == 0 {
					path.MoveTo(cx+pt[0], cy+pt[1])
				} else {
					path.LineTo(cx+pt[0], cy+pt[1])
				}
			}
			p.FillPath(path.Close(), c)
		}
		light := theme.LogoPaperOnDark
		if !door {
			fill(light, [2]float32{-18, -3.5}, [2]float32{-1, -16.5}, [2]float32{16, -3.5}, [2]float32{13.4, -0.6}, [2]float32{-1, -11.6}, [2]float32{-15.4, -0.6})
			fill(light, [2]float32{-12, -1.2}, [2]float32{-1, -9.6}, [2]float32{10, -1.2}, [2]float32{10, 12.5}, [2]float32{3.2, 12.5}, [2]float32{3.2, 3.5}, [2]float32{-5.2, 3.5}, [2]float32{-5.2, 12.5}, [2]float32{-12, 12.5})
			plus := ui.Rect{X: cx + 7, Y: cy + 5, W: 18, H: 18}
			p.Fill(plus, theme.PlaqueGold, 9)
			p.Border(plus, theme.Ink, 2, 9)
			p.Line(cx+11.6, cy+14, cx+20.4, cy+14, 2, theme.Ink)
			p.Line(cx+16, cy+9.6, cx+16, cy+18.4, 2, theme.Ink)
			return
		}
		p.Fill(ui.Rect{X: cx - 10, Y: cy - 15, W: 22, H: 30}, theme.PlaqueGold, 1.5)
		p.StrokePolyline([][2]float32{{cx - 10, cy + 15}, {cx - 10, cy - 15}, {cx + 12, cy - 15}, {cx + 12, cy + 15}}, 2.4, light)
		p.Line(cx-16, cy+15, cx+17, cy+15, 2.4, light)
		fill(light, [2]float32{-10, -15}, [2]float32{3.5, -10.5}, [2]float32{3.5, 19}, [2]float32{-10, 15})
		knob := ui.Rect{X: cx - 1.5, Y: cy + 2.5, W: 3.4, H: 3.4}
		p.Fill(knob, theme.Ink, 1.7)
	})
}
