package page

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/locales"
	"github.com/nova-digital-tech/xiaoju-clients/view/component"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// JoinRoom is the page that joins an online room by its number (P15): seven
// cells over one input, the key that pastes or clears, and the key that joins,
// which nothing presses for the user. The server's answer to a wrong number, a
// full room or one whose game is on shows under the cells, which keep what was
// typed until it is edited. As the keyboard comes up the saying goes and the
// pavilion gives way, so that the cells and the keys stay in sight.
func JoinRoom(e Env) {
	c := ui.Current()
	code := ui.NewSignal("")
	// sent is the number last sent: a refusal is about it, and shows only
	// while the cells still hold it, however late the reply.
	sent := ui.NewSignal("")
	failure := func() string {
		// Nothing sent from this page yet: an older refusal is not its.
		if sent.Get() == "" || code.Get() != sent.Get() {
			return ""
		}
		if f := joinFailureText[e.JoinFailed.Get()]; f != nil {
			return f()
		}
		return ""
	}
	busy := func() bool { return e.Room.Get().Busy }
	whole := func() bool { return len(code.Get()) == roomCodeLen }
	submit := func() {
		if e.Room.Peek().Busy || len(code.Peek()) != roomCodeLen {
			return
		}
		e.JoinFailed.Set("")
		sent.Set(code.Peek())
		e.Core.JoinRoom(code.Peek())
	}
	ui.Watch(code.Get, func(now, _ string) {
		if now != sent.Peek() {
			e.JoinFailed.Set("")
			sent.Set("")
		}
	})
	size, bar := pageRoom(), footBar()
	keyboard := func() bool { return c.SafeArea().Get().Bottom >= keyboardLeast }
	side := func() float32 { return pageSide(size().Width) }
	// What the keyboard leaves under the header. The cells, the refusal and the
	// key that joins are kept in it: the hint and the key that pastes go first.
	left := ui.NewMemo(func() float32 {
		v, in := c.Size().Get(), c.SafeArea().Get()
		return v.Height - in.Top - in.Bottom - theme.RoomBar
	}).Get
	noHint, noPaste := func() bool { return left() < theme.JoinHintLeast }, func() bool { return left() < theme.JoinPasteLeast }
	component.Header(locales.JoinRoom, e.Router.Back, wayMark(false, side))
	scroll(func() {
		hills(func(w, u float32) hillsLook {
			if keyboard() {
				return hillsLook{}
			}
			return hillsUnder(w, u, (u+theme.RoomBar)*0.76-theme.RoomBar-theme.HillsGap, true)
		})
		ui.Column().Style(s.Grow(1), s.Dynamic(func() s.Attr { return s.PaddingX(side()) })).Children(func() {
			pavilionIn(e, func() bool { return false }, 0)
			text(locales.JoinRoomNote, theme.Text14, theme.Ink).Style(s.FontSize(15), s.TextAlign(s.Center), s.MarginY(theme.Space8), s.NoShrink(true)).Hidden(noHint)
			var cells component.Digits
			ui.Box().Style(s.NoShrink(true)).Children(func() {
				cells = component.DigitInput(code, roomCodeLen, false, locales.RoomCodePlaceholder, func() bool { return failure() != "" }, busy, submit)
			})
			cells.Input.Error(failure)
			if !e.Phone() {
				cells.Input.AutoFocus() // a phone's keyboard comes when the cells are pressed
			}
			// Assistive technology has the text from the input already.
			text(failure, theme.Text12, theme.Danger).AccessHidden(true).Hidden(func() bool { return failure() == "" }).
				Style(s.FontSize(13), s.TextAlign(s.Center), s.MarginTop(theme.Space8), s.NoShrink(true))
			// One key: it pastes while there is nothing, and clears what there is.
			some := func() bool { return code.Get() != "" }
			label := func() string {
				if some() {
					return locales.Clear()
				}
				return locales.PasteRoomCode()
			}
			paste := component.Key(func() {
				if code.Peek() != "" {
					cells.Set("")
					return
				}
				// The clipboard is read only here, when the user asks for it.
				if v := component.OnlyDigits(c.Clipboard().Text(), roomCodeLen); v != "" {
					cells.Set(v)
				} else {
					component.ShowToast(c, locales.ClipboardNoRoomCode())
				}
			}).Label(label).KeepFocus().Disabled(busy).Style(s.AlignSelf(s.Center), s.Height(44), s.MinWidth(120), s.MarginTop(10), s.NoShrink(true),
				s.Align(s.Center), s.Justify(s.Center), s.Dynamic(func() s.Attr {
					if busy() {
						return s.Opacity(0)
					}
					return s.Opacity(1)
				})).Children(func() {
				component.PlainWash(s.Insets(theme.Space8, 0))
				text(label, theme.Text14, theme.Ink).Style(component.Dip(), s.FontWeight(s.Medium))
			})
			paste.Hidden(noPaste)
			component.PrimaryButton(component.Normal, locales.JoinRoom, submit).KeepFocus().Disabled(func() bool { return !whole() || busy() }).Busy(busy).
				Style(s.MarginTop(theme.JoinCells-10-44-theme.Space8), s.NoShrink(true))
			// Under the key: the saying, in a foot that follows the page's
			// height; with the keyboard up, only the page's margin.
			ui.Show(keyboard, func() {
				ui.Box().Style(s.Height(theme.Space16), s.NoShrink(true))
			}, func() {
				ui.Column().Style(s.NoShrink(true), s.Justify(s.End), s.PaddingBottom(theme.Space16), s.Dynamic(func() s.Attr {
					return s.Height(float32(math.Round(float64((size().Height+bar())*0.09))) + 60)
				})).Children(func() { proverbLine(locales.ProverbFriend) })
			})
		})
	})
}
