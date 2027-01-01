package view

import (
	"fmt"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core"
	"github.com/nova-digital-tech/xiaoju-clients/core/account"
	"github.com/nova-digital-tech/xiaoju-clients/core/local"
	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/core/settings"
	"github.com/nova-digital-tech/xiaoju-clients/view/page"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// everyKeyAnswers moves the mouse onto each key the window shows that can be
// pressed: the hand shows and the picture changes; a key that is off keeps the
// arrow and changes nothing.
func everyKeyAnswers(t *testing.T, tt *ui.Tester, what string) {
	t.Helper()
	tt.MoveTo(ui.Point{X: 1, Y: 1})
	tt.Advance(time.Second)
	prepared(t, tt)
	rest := tt.Image()
	found := keys(tt)
	if len(found) < 2 {
		t.Fatalf("%s: %d keys", what, len(found))
	}
	for _, a := range found {
		tt.MoveTo(middle(a.Bounds))
		if got := tt.Cursor(); got != s.CursorPointer {
			t.Errorf("%s: cursor %v on %q", what, got, a.Name)
		}
		tt.Advance(400 * time.Millisecond)
		if string(tt.Image().Pix) == string(rest.Pix) {
			t.Errorf("%s: %q does not answer the mouse", what, a.Name)
		}
	}
	for _, a := range tt.AccessAll() {
		if a.Role != ui.RoleButton || !a.Disabled || a.Bounds.W == 0 {
			continue
		}
		tt.MoveTo(ui.Point{X: 1, Y: 1})
		tt.Advance(400 * time.Millisecond)
		tt.MoveTo(middle(a.Bounds))
		tt.Advance(400 * time.Millisecond)
		if tt.Cursor() == s.CursorPointer || string(tt.Image().Pix) != string(rest.Pix) {
			t.Errorf("%s: %q is off and answers the mouse", what, a.Name)
		}
	}
	tt.MoveTo(ui.Point{X: 1, Y: 1})
	tt.Advance(400 * time.Millisecond)
	if string(tt.Image().Pix) != string(rest.Pix) {
		t.Errorf("%s: something of a hover is left", what)
	}
}

// The pages without an opponent (visual spec 3.6.2), in both skins, upright
// and wide: the keys of a simulation under way, of setting a position up, and
// of a game against the computer answer the mouse.
func TestResearchKeysAnswer(t *testing.T) {
	for _, look := range []string{settings.SkinPavilion, settings.SkinChunxiao} {
		for _, size := range [][2]float32{{390, 760}, {1280, 800}} {
			what := fmt.Sprintf("%s %v", look, size[0])
			f, _, tt := openStudy(t)
			publishSettings(f, tt, settings.Snapshot{Skin: look, Coordinates: true})
			tt.Resize(size[0], size[1])
			everyKeyAnswers(t, tt, what+" simulation")
			gameShot(t, tt, fmt.Sprintf("study-%s-%v", look, size[0]))

			f, _, tt = start(t)
			notify(f, tt, core.Navigate{To: core.PageHome})
			f.l.Snapshot(account.Snapshot{State: account.SignedIn, Me: &protocol.Me{ID: "u_1"}})
			st := local.NewStudy()
			st.Edit((*local.Editor).Standard)
			st.Edit(func(e *local.Editor) { e.Remove(parseMove(t, "a0a1").From) })
			f.l.Snapshot(st.Snapshot())
			notify(f, tt, core.Navigate{To: core.PageGame, Arg: page.EditorArg})
			publishSettings(f, tt, settings.Snapshot{Skin: look, Coordinates: true})
			tt.Resize(size[0], size[1])
			tt.Advance(time.Second)
			everyKeyAnswers(t, tt, what+" editor")

			// Setting up: a piece of the box that is left, a piece of the
			// board, and with one picked an empty point answer; an empty point
			// alone and a piece that is used up do not.
			board := mustFind(t, tt, "棋盘")
			point := func(col, row float32) ui.Point {
				k := board.W / 350
				return ui.Point{X: board.X + (35+col*35)*k, Y: board.Y + board.H/2 + (row-4.5)*35*k}
			}
			tt.MoveTo(point(4, 4.5))
			if got := tt.Cursor(); got != s.CursorDefault {
				t.Errorf("%s: cursor %v on the river with nothing picked", what, got)
			}
			tt.MoveTo(point(4, 9))
			if got := tt.Cursor(); got != s.CursorPointer {
				t.Errorf("%s: cursor %v on a piece of the board being set up", what, got)
			}
			tt.Advance(32 * time.Millisecond)
			part := tt.Image()
			tt.Advance(200 * time.Millisecond)
			if up := tt.Image(); string(up.Pix) == string(part.Pix) || tt.FrameRequested() {
				t.Errorf("%s: the piece of the board does not rise over 95 ms and rest", what)
			}
			tt.MoveTo(point(4, 4.5))
			tt.Advance(32 * time.Millisecond)
			part = tt.Image()
			tt.Advance(200 * time.Millisecond)
			if down := tt.Image(); string(down.Pix) == string(part.Pix) || tt.FrameRequested() {
				t.Errorf("%s: the piece of the board does not come down over 95 ms and rest", what)
			}
			var left, gone ui.AccessInfo
			for _, a := range tt.AccessAll() {
				if strings.HasPrefix(a.Name, "红方車，") {
					left = a
				}
				if strings.HasPrefix(a.Name, "红方馬") {
					gone = a
				}
			}
			if left.Bounds.W == 0 || gone.Bounds.W == 0 {
				t.Fatalf("%s: no tray: %q", what, tt.Texts())
			}
			tt.MoveTo(middle(gone.Bounds))
			if got := tt.Cursor(); got != s.CursorDefault {
				t.Errorf("%s: cursor %v on a piece that is used up", what, got)
			}
			tt.MoveTo(middle(left.Bounds))
			if got := tt.Cursor(); got != s.CursorPointer {
				t.Errorf("%s: cursor %v on a piece of the box", what, got)
			}
			tt.ClickAt(middle(left.Bounds))
			tt.Frame()
			tt.MoveTo(ui.Point{X: 1, Y: 1})
			tt.Advance(400 * time.Millisecond)
			picked := tt.Image()
			tt.MoveTo(point(4, 4.5))
			tt.Advance(400 * time.Millisecond)
			if tt.Cursor() != s.CursorPointer || string(tt.Image().Pix) == string(picked.Pix) {
				t.Errorf("%s: an empty point does not answer with a piece picked", what)
			}
			gameShot(t, tt, fmt.Sprintf("editor-%s-%v", look, size[0]))
			f.calls = nil
			tt.MoveTo(point(3, 4.5))
			tt.MoveTo(point(5, 5.5))
			if len(f.calls) != 0 {
				t.Errorf("%s: moving the mouse called %q", what, f.calls)
			}

			f, _, tt = openGame(t, userGame())
			publishSettings(f, tt, settings.Snapshot{Skin: look, Coordinates: true})
			tt.Resize(size[0], size[1])
			everyKeyAnswers(t, tt, what+" computer")
		}
	}
}

// In Wi-Fi play and against the computer a plate opens nothing: the hand does
// not show on it and it does not answer.
func TestPlateWithoutCard(t *testing.T) {
	_, _, wifi := openWifiGame(t, true)
	_, _, bot := openGame(t, userGame())
	for what, tt := range map[string]*ui.Tester{"wifi": wifi, "computer": bot} {
		tt.Resize(1280, 800)
		tt.MoveTo(ui.Point{X: 1, Y: 1})
		tt.Advance(time.Second)
		prepared(t, tt)
		rest := tt.Image()
		for _, a := range tt.AccessAll() {
			if strings.HasSuffix(a.Name, " 资料") {
				t.Errorf("%s offers %q", what, a.Name)
			}
		}
		// The avatars are at the left of the plates, in the left column.
		for _, y := range []float32{190, 560} {
			tt.MoveTo(ui.Point{X: 95, Y: y})
			tt.Advance(400 * time.Millisecond)
			if tt.Cursor() != s.CursorDefault || string(tt.Image().Pix) != string(rest.Pix) {
				t.Errorf("%s: the plate at %v answers the mouse", what, y)
			}
		}
	}
}

// The half board of a handicap: the hand on a piece that can be given, which
// rises; not on the king, nor on an empty point.
func TestHandicapHover(t *testing.T) {
	_, _, tt := openFriend(t)
	click(t, tt, "创建房间")
	box := mustFind(t, tt, "让子棋盘")
	const sides = theme.BoardSides / theme.BoardPitch
	pitch := box.W / (8 + 2*sides)
	at := func(file, rank float32) ui.Point {
		return ui.Point{X: box.X + (sides+file)*pitch, Y: box.Y + (sides+4-rank)*pitch}
	}
	tt.MoveTo(ui.Point{X: 180, Y: 60}) // the line over the card, which answers nothing
	tt.Advance(time.Second)
	rest := tt.Image()
	tt.MoveTo(at(0, 0))
	tt.Advance(32 * time.Millisecond)
	part := tt.Image()
	if tt.Cursor() != s.CursorPointer || string(part.Pix) == string(rest.Pix) {
		t.Error("a piece that can be given does not answer the mouse")
	}
	tt.Advance(200 * time.Millisecond)
	up := tt.Image()
	if string(up.Pix) == string(part.Pix) {
		t.Error("the piece is up at once: it does not rise over 95 ms")
	}
	if tt.Advance(200 * time.Millisecond); string(tt.Image().Pix) != string(up.Pix) || tt.FrameRequested() {
		t.Error("the piece does not come to rest")
	}
	for what, p := range map[string]ui.Point{"the king": at(4, 0), "an empty point": at(4, 1)} {
		tt.MoveTo(p)
		tt.Advance(200 * time.Millisecond)
		if tt.Cursor() != s.CursorDefault || string(tt.Image().Pix) != string(rest.Pix) {
			t.Errorf("%s answers the mouse", what)
		}
	}
}
