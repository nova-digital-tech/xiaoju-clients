package component

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

func say(text string) func() string { return func() string { return text } }

// shows tells whether colour want is drawn anywhere in r.
func shows(tt *ui.Tester, r ui.Rect, want s.Color) bool {
	img := tt.Image()
	near := func(a, b uint8) bool { return max(a, b)-min(a, b) <= 3 }
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if c := img.RGBAAt(x, y); near(c.R, want.R) && near(c.G, want.G) && near(c.B, want.B) {
				return true
			}
		}
	}
	return false
}

func wantShown(t *testing.T, tt *ui.Tester, what string, r ui.Rect, c s.Color, want bool) {
	t.Helper()
	if shows(tt, r, c) != want {
		t.Errorf("%s: colour %v shown is %v, want %v", what, c, !want, want)
	}
}

func clean(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if u, d := tt.Untracked(), tt.DisposedMemos(); len(u) > 0 || len(d) > 0 {
		t.Errorf("untracked reads %v, disposed memos %v", u, d)
	}
}

func TestListRow(t *testing.T) {
	calls, off := 0, ui.NewSignal(false)
	long := "a value much too long to stand beside the label in one line of the list"
	tt := start(t, func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			ListRow(Row{Icon: closeIcon, Label: say("手机号"), Value: say("已绑定"), Arrow: true}, func() { calls++ }).Label("row").Disabled(off)
			ListRow(Row{Label: say("退出登录"), Danger: true}, func() {}).Label("plain")
			ListRow(Row{Label: say("界面语言"), Value: say(long), Arrow: true}, func() {}).Label("long")
		})
	})
	r, plain := find(t, tt, "row"), find(t, tt, "plain")
	if r.W != 320 || r.H != 52 || plain.H != 52 || plain.Y != r.Y+52 {
		t.Errorf("rows at %v and %v, want 320 × 52 one below the other", r, plain)
	}
	label, value := find(t, tt, "手机号"), find(t, tt, "已绑定")
	arrow := func(r ui.Rect) ui.Rect { return ui.Rect{X: r.X + r.W - 16, Y: r.Y + 10, W: 16, H: 32} }
	wantColour(t, tt, "line below", r.X+160, r.Y+51.5, theme.Line)
	wantShown(t, tt, "label", label, theme.Ink, true)
	wantShown(t, tt, "value", value, theme.InkMuted, true)
	wantShown(t, tt, "arrow", arrow(r), theme.Ink, true)
	wantShown(t, tt, "no arrow", arrow(plain), theme.Ink, false)
	wantShown(t, tt, "danger", find(t, tt, "退出登录"), theme.Danger, true)
	if l, v := find(t, tt, "界面语言"), find(t, tt, long); l.W < label.W || v.X < l.X+l.W || v.X+v.W > 340-16 {
		t.Errorf("label at %v, long value at %v", l, v)
	}

	tt.Press(centre(r), 0)
	tt.Advance(200 * time.Millisecond)
	if got := find(t, tt, "手机号"); got != label { // its ink says it is pressed (visual spec 3.6.1)
		t.Errorf("pressed, the label is at %v, was at %v", got, label)
	}
	tt.Release(centre(r))
	tt.Advance(200 * time.Millisecond)
	calls = 0
	pressEach(t, tt, "row", r, &calls, 1)

	off.Set(true)
	tt.Advance(200 * time.Millisecond)
	for what, at := range map[string]ui.Rect{"label": label, "value": value, "arrow": arrow(r)} {
		wantShown(t, tt, "disabled "+what, at, theme.BtnSecondaryDisabledText, true)
		wantShown(t, tt, "disabled "+what, at, theme.Ink, false)
	}
	pressEach(t, tt, "row", r, &calls, 0)
	clean(t, tt)
}

// A row without an onClick shows the same and is no button.
func TestListRowStatic(t *testing.T) {
	tt := start(t, func() { ListRow(Row{Label: say("手机号"), Value: say("已绑定")}, nil) })
	if label, value := find(t, tt, "手机号"), find(t, tt, "已绑定"); label.Y+label.H > 52 || value.X+value.W != 360 {
		t.Errorf("label at %v, value at %v", label, value)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "手机号"); ok {
		t.Error("the row is a button")
	}
	clean(t, tt)
}

func TestSwitch(t *testing.T) {
	on := ui.NewSignal(true)
	var got []bool
	tt := start(t, func() {
		Switch(say("落子音效"), on.Get, say("开启"), say("关闭"), func(v bool) { got = append(got, v); on.Set(v) })
	})
	if r := find(t, tt, "落子音效"); r.W != 180 || r.H != 36 {
		t.Errorf("size %v × %v, want 180 × 36", r.W, r.H)
	}
	look := func(chosen, other string) {
		t.Helper()
		tt.MoveTo(ui.Point{X: 180, Y: 600}) // off the switch, which the mouse lights
		tt.Advance(200 * time.Millisecond)
		for name, want := range map[string]s.Color{chosen: theme.Ink, other: theme.SurfaceSoft} {
			a, ok := tt.AccessByRole(ui.RoleRadio, name)
			if !ok || tt.Checked(name) != (name == chosen) {
				t.Fatalf("%q: found %v, checked %v", name, ok, tt.Checked(name))
			}
			wantColour(t, tt, name, a.Bounds.X+10, a.Bounds.Y+a.Bounds.H/2, want)
		}
	}
	look("开启", "关闭")
	tt.Click("开启") // on already
	if len(got) != 0 {
		t.Errorf("reported %v for the value it has", got)
	}
	tt.Click("关闭")
	look("关闭", "开启")
	tt.Click("开启")
	look("开启", "关闭")
	if len(got) != 2 || got[0] || !got[1] {
		t.Errorf("reported %v, want false, true", got)
	}
	clean(t, tt)
}

func TestChoiceCard(t *testing.T) {
	calls, off, chosen := 0, ui.NewSignal(false), ui.NewSignal(false)
	tt := start(t, func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			ChoiceCard(Choice{
				Picture: func() { ui.Box().Style(s.Size(s.Px(120), s.Px(65)), s.Background(theme.SealRed)) },
				Title:   say("山亭夜弈"), Text: say("暮色亭台"), Selected: chosen.Get,
				Note: func() string {
					if chosen.Get() {
						return "使用中"
					}
					return "使用"
				},
			}, func() { calls++ }).Disabled(off)
		})
	})
	a, ok := tt.AccessByRole(ui.RoleRadio, "山亭夜弈")
	if !ok {
		t.Fatal("no card")
	}
	r := a.Bounds
	if r.W != 320 || r.H != 85 {
		t.Errorf("size %v × %v, want 320 × 85", r.W, r.H)
	}
	wantColour(t, tt, "border", r.X+160, r.Y+0.5, theme.Line)
	wantColour(t, tt, "face", r.X+160, r.Y+5, theme.Paper)
	wantColour(t, tt, "picture", r.X+12, r.Y+42, theme.SealRed)
	title := find(t, tt, "暮色亭台")
	wantShown(t, tt, "note", find(t, tt, "使用"), theme.InkMuted, true)

	pressEach(t, tt, "山亭夜弈", r, &calls, 1)
	if tt.Checked("山亭夜弈") {
		t.Error("a press selected the card by itself")
	}
	chosen.Set(true)
	tt.MoveTo(ui.Point{X: 180, Y: 600}) // off the card, whose edge the mouse turns gold
	tt.Advance(200 * time.Millisecond)
	if got := find(t, tt, "暮色亭台"); !tt.Checked("山亭夜弈") || got.X != title.X || got.Y != title.Y {
		t.Errorf("selected, checked is %v, the text at %v, want %v", tt.Checked("山亭夜弈"), got, title)
	}
	wantColour(t, tt, "selected border", r.X+160, r.Y+0.5, theme.Ink)
	wantShown(t, tt, "selected note", find(t, tt, "使用中"), theme.GoldText, true)

	off.Set(true)
	tt.Advance(200 * time.Millisecond)
	wantShown(t, tt, "disabled text", title, theme.BtnSecondaryDisabledText, true)
	wantShown(t, tt, "disabled note", find(t, tt, "使用中"), theme.GoldText, false)
	pressEach(t, tt, "山亭夜弈", r, &calls, 0)
	clean(t, tt)
}

func TestMenu(t *testing.T) {
	for name, top := range map[string]float32{"below": 40, "above": 600} {
		t.Run(name, func(t *testing.T) {
			open, behind, chosen := ui.NewSignal(false), 0, 0
			tt := start(t, func() {
				ui.Column().Style(s.PaddingX(20), s.PaddingTop(top)).Children(func() {
					anchor := PrimaryButton(Normal, "anchor", func() { open.Set(true) }).Style(s.Width(100))
					Menu(anchor, open, say("账户"), func() {
						ListRow(Row{Label: say("个人资料")}, func() { chosen++; open.Set(false) })
						ListRow(Row{Label: say("系统设置")}, func() {}).Disabled(true)
					})
				})
				ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(300), s.Height(60)).Children(func() {
					PrimaryButton(Normal, "behind", func() { behind++ }).Style(s.Width(s.Fill))
				})
			})
			anchor, outside := find(t, tt, "anchor"), centre(find(t, tt, "behind"))
			show := func() {
				t.Helper()
				tt.ClickAt(centre(anchor))
				tt.Frame()
				tt.Advance(time.Second)
				find(t, tt, "个人资料")
			}
			closed := func(what string) {
				t.Helper()
				tt.Frame()
				tt.Advance(time.Second)
				if open.Peek() || tt.HasText("个人资料") {
					t.Errorf("%s: the menu is still open", what)
				}
				wantColour(t, tt, what+", the page", 5, 5, theme.Page)
			}

			show()
			p := find(t, tt, "账户")
			if name == "below" && p.Y < anchor.Y+anchor.H || name == "above" && p.Y+p.H > anchor.Y || p.X < 19 || p.X > 21 {
				t.Errorf("menu at %v, anchor text at %v", p, anchor)
			}
			wantColour(t, tt, "scrim", 5, 5, theme.Scrim.Over(theme.Page))
			wantColour(t, tt, "panel", p.X+6, p.Y+20, theme.Paper)

			tt.ClickAt(outside)
			closed("a tap outside")
			show()
			tt.FingerDown(outside)
			tt.FingerUp(outside)
			closed("a finger outside")
			if behind != 0 {
				t.Errorf("a tap outside reached the page %d times", behind)
			}
			tt.ClickAt(outside)
			if behind != 1 {
				t.Errorf("once closed, the page took %d taps, want 1", behind)
			}

			show()
			tt.ClickAt(centre(anchor))
			closed("a tap on the anchor")
			show()
			tt.Key(0, ui.KeyEscape)
			closed("Escape")

			show()
			tt.Click("系统设置")
			tt.Advance(time.Second)
			if !open.Peek() {
				t.Error("a disabled row closed the menu")
			}
			for range 8 { // Tab stays in the menu
				tt.Key(0, ui.KeyTab)
				if tt.Focused("behind") || tt.Focused("anchor") {
					t.Fatal("Tab left the menu")
				}
			}
			tt.Click("个人资料")
			closed("a row")
			if chosen != 1 {
				t.Errorf("%d calls of the row, want 1", chosen)
			}
			clean(t, tt)
		})
	}
}

// A log-in method's mark sits on a round base 30 wide, the picture 22 wide
// and in its own colours.
func TestListRowRound(t *testing.T) {
	pic := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 22 22"><rect width="22" height="22" fill="#e02020"/></svg>`))
	tt := start(t, func() {
		ListRow(Row{Picture: pic, Round: true, Label: say("微信")}, nil)
		ListRow(Row{Icon: closeIcon, Round: true, Label: say("手机号")}, nil)
	})
	for _, y := range []float32{26, 78} {
		wantColour(t, tt, "base", 2, y, theme.Paper)
		wantColour(t, tt, "base edge", 15, y-14.5, theme.Line)
	}
	wantColour(t, tt, "picture", 15, 26, s.Hex("#e02020"))
	wantColour(t, tt, "beside the picture", 3.5, 26, theme.Paper)
	clean(t, tt)
}

// An option of a list is a radio, with a check mark while it is chosen.
func TestListRowChecked(t *testing.T) {
	chosen := ui.NewSignal("a")
	tt := start(t, func() {
		for _, o := range []string{"a", "b"} {
			ListRow(Row{Label: say(o), Checked: func() bool { return chosen.Get() == o }}, func() { chosen.Set(o) })
		}
	})
	mark := func(y float32) ui.Rect { return ui.Rect{X: 360 - 22, Y: y + 15, W: 22, H: 22} }
	wantShown(t, tt, "mark of a", mark(0), theme.Ink, true)
	wantShown(t, tt, "mark of b", mark(52), theme.Ink, false)
	if err := tt.Click("b"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	wantShown(t, tt, "mark of a", mark(0), theme.Ink, false)
	wantShown(t, tt, "mark of b", mark(52), theme.Ink, true)
	clean(t, tt)
}
