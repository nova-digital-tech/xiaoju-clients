package component

import (
	"os/exec"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

func start(t *testing.T, view func()) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Background(theme.Page)).Children(view)
	}, 360, 700)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	return tt
}

func find(t *testing.T, tt *ui.Tester, label string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(label)
	if !ok {
		t.Fatalf("no %q; the window shows %q", label, tt.Texts())
	}
	return r
}

// wantColour checks the pixel at x, y.
func wantColour(t *testing.T, tt *ui.Tester, what string, x, y float32, want s.Color) {
	t.Helper()
	got := tt.Image().RGBAAt(int(x), int(y))
	near := func(a, b uint8) bool { return max(a, b)-min(a, b) <= 2 }
	if !near(got.R, want.R) || !near(got.G, want.G) || !near(got.B, want.B) {
		t.Errorf("%s: colour %v, want %v", what, got, want)
	}
}

// wantCalls does what a user does to press once and checks that calls rises
// by n.
func wantCalls(t *testing.T, what string, calls *int, n int, press func()) {
	t.Helper()
	before := *calls
	press()
	if got := *calls - before; got != n {
		t.Errorf("%s: %d calls, want %d", what, got, n)
	}
}

func centre(r ui.Rect) ui.Point { return ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2} }

// pressEach presses the element at r by pointer, by finger and by keys.
func pressEach(t *testing.T, tt *ui.Tester, label string, r ui.Rect, calls *int, n int) {
	t.Helper()
	wantCalls(t, label+" clicked", calls, n, func() { tt.ClickAt(centre(r)) })
	// At the top edge, which the look leaves as it sinks.
	wantCalls(t, label+" clicked at its edge", calls, n, func() {
		p := ui.Point{X: r.X + r.W/2, Y: r.Y + 0.5}
		tt.Press(p, 0)
		tt.Advance(200 * time.Millisecond)
		tt.Release(p)
	})
	if n == 0 {
		return
	}
	for _, k := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		wantCalls(t, label+" by a key held down", calls, n, func() {
			if err := tt.Focus(label); err != nil {
				t.Fatal(err)
			}
			tt.KeyPress(0, k)
			tt.KeyRepeat(0, k)
			tt.KeyRepeat(0, k)
			tt.KeyRelease(0, k)
		})
	}
}

func TestButtons(t *testing.T) {
	type look struct{ face, edge, offFace, offEdge s.Color }
	primary := look{theme.Ink, theme.BtnEdge, theme.BtnDisabled, theme.BtnDisabledEdge}
	secondary := look{theme.Paper, theme.BtnSecondaryEdge, theme.Paper, theme.BtnSecondaryDisabledEdge}
	danger := look{theme.Danger, theme.BtnDangerEdge, theme.BtnDangerDisabled, theme.BtnDangerDisabledEdge}
	for name, c := range map[string]struct {
		make   func(size ButtonSize, onClick func()) ui.Element
		size   ButtonSize
		height float32
		look
	}{
		"primary":         {func(z ButtonSize, f func()) ui.Element { return PrimaryButton(z, "OK", f) }, Normal, 44, primary},
		"small primary":   {func(z ButtonSize, f func()) ui.Element { return PrimaryButton(z, "OK", f) }, Small, 36, primary},
		"secondary":       {func(z ButtonSize, f func()) ui.Element { return SecondaryButton(z, "OK", f) }, Normal, 44, secondary},
		"small secondary": {func(z ButtonSize, f func()) ui.Element { return SecondaryButton(z, "OK", f) }, Small, 36, secondary},
		"step secondary":  {func(z ButtonSize, f func()) ui.Element { return SecondaryButton(z, "OK", f) }, Step, 40, secondary},
		"danger":          {func(z ButtonSize, f func()) ui.Element { return button(dangerLook, z, "OK", f) }, Normal, 44, danger},
	} {
		t.Run(name, func(t *testing.T) {
			calls, off := 0, ui.NewSignal(false)
			tt := start(t, func() {
				ui.Column().Style(s.Padding(20)).Children(func() {
					c.make(c.size, func() { calls++ }).Label("button").Disabled(off)
				})
			})
			r := find(t, tt, "button")
			if r.H != c.height || r.W != 320 {
				t.Errorf("size %v × %v, want 320 × %v", r.W, r.H, c.height)
			}
			// Inside the face, left of the text; and the solid edge below.
			x, face, edge := r.X+20, r.Y+10, r.Y+r.H+1.5
			wantColour(t, tt, "face", x, face, c.face)
			wantColour(t, tt, "edge", x, edge, c.edge)
			wantColour(t, tt, "below the edge", x, edge+2, theme.Page)

			tt.Press(centre(r), 0)
			tt.Advance(200 * time.Millisecond)
			wantColour(t, tt, "pressed, above the face", x, r.Y+0.5, theme.Page)
			wantColour(t, tt, "pressed, edge", x, edge+2, c.edge)
			tt.Release(centre(r))
			tt.Advance(200 * time.Millisecond)
			wantColour(t, tt, "released, below the edge", x, edge+2, theme.Page)
			calls = 0

			pressEach(t, tt, "button", r, &calls, 1)
			off.Set(true)
			tt.Advance(200 * time.Millisecond)
			wantColour(t, tt, "disabled face", x, face, c.offFace)
			wantColour(t, tt, "disabled edge", x, edge, c.offEdge)
			pressEach(t, tt, "button", r, &calls, 0)
		})
	}
}

func TestHeader(t *testing.T) {
	backs, saves, off := 0, 0, ui.NewSignal(false)
	tt := start(t, func() {
		Header("个人资料", func() { backs++ }, func() { HeaderAction("保存", func() { saves++ }).Label("save").Disabled(off) })
		Header("首页", nil, nil)
	})
	title := find(t, tt, "个人资料")
	if x := title.X + title.W/2; x < 179 || x > 181 {
		t.Errorf("the title's middle is at %v, want 180", x)
	}
	back, save := find(t, tt, "返回"), find(t, tt, "save")
	if back.H != 44 || back.W < 44 || save.H != 44 || save.W < 44 {
		t.Errorf("too small to tap: back %v, action %v", back, save)
	}
	if back.Y != 0 || save.X+save.W != 360 {
		t.Errorf("back at %v, action at %v", back, save)
	}
	pressEach(t, tt, "返回", back, &backs, 1)
	pressEach(t, tt, "save", save, &saves, 1)

	// Pressed, the icon is 2 lower: its ink, over the round base the mouse shows.
	tt.MoveTo(ui.Point{X: 180, Y: 600})
	tt.Advance(200 * time.Millisecond)
	released := tt.Image()
	tt.Press(centre(back), 0)
	tt.Advance(200 * time.Millisecond)
	pressed := tt.Image()
	ink, n := released.RGBAAt(0, 0), 0
	ink.R, ink.G, ink.B = theme.Ink.R, theme.Ink.G, theme.Ink.B
	for y := 8; y < 36; y++ {
		for x := range 52 {
			if released.RGBAAt(x, y) != ink {
				continue
			}
			if n++; pressed.RGBAAt(x, y+2) != ink {
				t.Fatalf("pressed, the icon is not 2 lower at %d, %d", x, y)
			}
		}
	}
	if n == 0 {
		t.Fatal("no ink of the icon found")
	}
	tt.Release(centre(back))

	off.Set(true)
	tt.Frame()
	pressEach(t, tt, "save", save, &saves, 0)
	if n := len(tt.AccessAll()); n == 0 {
		t.Error("nothing for assistive technology")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "返回"); !ok {
		t.Error("the back button has no name")
	}
}

func TestTextInput(t *testing.T) {
	value, err, off, submits := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal(false), 0
	tt := start(t, func() {
		ui.Column().Style(s.Padding(20), s.Gap(8)).Children(func() {
			TextInput(value, "手机号", err.Get, func() { submits++ }).Label("phone").Disabled(off)
			ui.Text("after")
		})
	})
	r := find(t, tt, "phone")
	if r.W != 320 || r.H != 44 {
		t.Errorf("size %v × %v, want 320 × 44", r.W, r.H)
	}
	after := find(t, tt, "after")
	if after.Y != r.Y+44+8 {
		t.Errorf("without an error, what follows is at %v, want %v", after.Y, r.Y+52)
	}
	border := func(what string, first, second s.Color) {
		t.Helper()
		wantColour(t, tt, what+", border", r.X+160, r.Y+0.5, first)
		wantColour(t, tt, what+", inside the border", r.X+160, r.Y+1.5, second)
	}
	border("normal", theme.Line, theme.Paper)

	tt.ClickAt(centre(r))
	tt.Advance(time.Second)
	if !tt.Focused("phone") {
		t.Fatal("a click does not focus the input")
	}
	border("focused", theme.Ink, theme.Ink)
	tt.Type("138")
	if value.Peek() != "138" {
		t.Errorf("value %q after typing 138", value.Peek())
	}
	wantCalls(t, "Enter held down", &submits, 1, func() {
		tt.KeyPress(0, ui.KeyEnter)
		tt.KeyRepeat(0, ui.KeyEnter)
		tt.KeyRelease(0, ui.KeyEnter)
	})

	err.Set("手机号有误")
	tt.Advance(time.Second)
	border("with an error", theme.Danger, theme.Danger)
	msg := find(t, tt, "手机号有误")
	if msg.Y < r.Y+44 || msg.H != 18 {
		t.Errorf("the error is at %v, want a line of 18 below %v", msg, r)
	}
	if a, ok := tt.AccessNamed("phone"); !ok || !strings.Contains(a.Description, "手机号有误") {
		t.Errorf("assistive technology reads %+v", a)
	}
	err.Set("")
	tt.Advance(time.Second)
	if tt.HasText("手机号有误") || find(t, tt, "after") != after {
		t.Error("the error is still there")
	}

	off.Set(true)
	tt.Advance(time.Second)
	wantColour(t, tt, "disabled", r.X+160, r.Y+10, theme.SurfaceSoft)
	tt.ClickAt(centre(r))
	tt.Type("9")
	tt.Key(0, ui.KeyEnter)
	if value.Peek() != "138" || submits != 1 {
		t.Errorf("disabled, the input took keys: value %q, %d submits", value.Peek(), submits)
	}
}

func TestToast(t *testing.T) {
	var c *ui.Context
	clicks := 0
	tt := start(t, func() {
		c = ui.Current()
		Toasts()
		PrimaryButton(Normal, "behind", func() { clicks++ })
	})
	show := func(text string) { ShowToast(c, text); tt.Frame(); tt.Advance(300 * time.Millisecond) }

	show("已保存")
	text := find(t, tt, "已保存")
	if p := centre(text); p.X < 179 || p.X > 181 || p.Y < 349 || p.Y > 351 {
		t.Errorf("the toast's middle is at %v, want 180, 350", p)
	}
	bg := theme.Toast.Over(theme.Page)
	wantColour(t, tt, "top of the toast", 180, 350-17, bg)
	wantColour(t, tt, "bottom of the toast", 180, 350+17, bg)
	wantColour(t, tt, "above the toast", 180, 350-19.5, theme.Page)
	if err := tt.Click("behind"); err != nil || clicks != 1 {
		t.Errorf("a toast keeps the page from being pressed: %v, %d clicks", err, clicks)
	}

	// One at a time, each for its own 2 seconds.
	tt.Advance(time.Second)
	long := strings.Repeat("暂时连不上服务器", 4)
	show(long)
	if tt.HasText("已保存") {
		t.Error("two toasts at once")
	}
	if r := find(t, tt, long); r.W > 280 || r.H < 44 {
		t.Errorf("a long toast is %v × %v, want two lines within 280", r.W, r.H)
	}
	tt.Advance(1500 * time.Millisecond)
	if !tt.HasText(long) {
		t.Error("the second toast went with the first one's time")
	}
	tt.Advance(time.Second)
	if tt.HasText(long) {
		t.Error("the toast is still shown")
	}
}

func TestConfirmDialog(t *testing.T) {
	open, off := ui.NewSignal(false), ui.NewSignal(false)
	cancels, confirms := 0, 0
	say := func(text string) func() string { return func() string { return text } }
	tt := start(t, func() {
		ConfirmDialog(open, Confirm{
			Title: say("退出登录？"), Text: say("退出后需要重新登录"), Cancel: say("取消"), Confirm: say("退出"),
			Danger: true, Disabled: off.Get,
			OnCancel: func() { cancels++ }, OnConfirm: func() { confirms++ },
		})
	})
	ask := func() {
		t.Helper()
		open.Set(true)
		tt.Frame()
		tt.Advance(time.Second)
		find(t, tt, "退出后需要重新登录")
	}
	// closed waits for the dialog to go and checks the calls so far.
	closed := func(what string, wantCancels, wantConfirms int) {
		t.Helper()
		tt.Advance(time.Second)
		if open.Peek() || tt.HasText("退出登录？") {
			t.Errorf("%s: the dialog is still open", what)
		}
		if cancels != wantCancels || confirms != wantConfirms {
			t.Errorf("%s: %d cancels and %d confirms, want %d and %d", what, cancels, confirms, wantCancels, wantConfirms)
		}
	}

	ask()
	if a, ok := tt.AccessByRole(ui.RoleAlertDialog, "退出登录？"); !ok {
		t.Errorf("no alert dialog: %+v", a)
	}
	wantColour(t, tt, "behind the dialog", 10, 10, theme.Scrim.Over(theme.Page))
	label := centre(find(t, tt, "退出"))
	wantColour(t, tt, "confirm button", label.X-40, label.Y, theme.Danger)
	tt.ClickAt(ui.Point{X: 10, Y: 10})
	tt.Advance(time.Second)
	if !open.Peek() {
		t.Error("a press outside closed the dialog")
	}

	tt.ClickAt(label)
	tt.ClickAt(label) // a double tap, while the dialog fades out
	closed("confirm", 0, 1)

	ask()
	tt.Click("取消")
	closed("cancel", 1, 1)

	ask()
	tt.Key(0, ui.KeyEscape)
	closed("Escape", 2, 1)

	off.Set(true)
	ask()
	wantColour(t, tt, "disabled confirm button", label.X-40, label.Y, theme.BtnDangerDisabled)
	tt.ClickAt(label)
	if !open.Peek() || confirms != 1 {
		t.Error("the disabled button confirmed")
	}
}

// Whatever the labels, the buttons keep inside the dialog and hold their text:
// side by side where both fit, else one above the other.
func TestConfirmDialogLabels(t *testing.T) {
	say := func(text string) func() string { return func() string { return text } }
	for _, c := range []struct {
		cancel, confirm string
		stacked         bool
	}{
		{"取消", "退出", false},
		{"不同意", "同意并登录", false},
		{"Cancel", "Log out", false},
		{"Disagree", "Agree and log in", true},
		{"Cancel", "Verify and confirm", true},
		{"Cancel", "Delete this account and all of its games", true},
	} {
		t.Run(c.confirm, func(t *testing.T) {
			tt := start(t, func() {
				ConfirmDialog(ui.NewSignal(true), Confirm{Title: say("Title"), Cancel: say(c.cancel), Confirm: say(c.confirm)})
			})
			tt.Advance(time.Second)
			const left, right = (360-dialogWidth)/2 + 1 + theme.Space20, (360+dialogWidth)/2 - 1 - theme.Space20
			var buttons [2]ui.Rect
			for i, label := range []string{c.cancel, c.confirm} {
				a, ok := tt.AccessByRole(ui.RoleButton, label)
				if !ok {
					t.Fatalf("no button %q", label)
				}
				b, text := a.Bounds, find(t, tt, label)
				if b.X < left-0.1 || b.X+b.W > right+0.1 {
					t.Errorf("button %q spans %v to %v, want within %v to %v", label, b.X, b.X+b.W, left, right)
				}
				if text.X < b.X || text.X+text.W > b.X+b.W {
					t.Errorf("text %q spans %v to %v, its button %v to %v", label, text.X, text.X+text.W, b.X, b.X+b.W)
				}
				buttons[i] = b
			}
			l, r := buttons[0], buttons[1]
			if c.stacked {
				if r.Y < l.Y+l.H+buttonEdge || l.W < right-left-0.1 || r.W < right-left-0.1 {
					t.Errorf("want full-width buttons one above the other, got %v and %v", l, r)
				}
			} else if l.Y != r.Y || l.W < 92 || l.W > 92.1 || r.X < l.X+l.W+theme.Space12-0.1 {
				t.Errorf("want 92 and the rest side by side, got %v and %v", l, r)
			}
		})
	}
}

// Components take values and callbacks: nothing of the core but the board data
// Board draws, and what view/skin needs for the skins' ids.
func TestNoCore(t *testing.T) {
	const module = "github.com/nova-digital-tech/xiaoju-clients/"
	allowed := map[string]bool{
		module + "core/board":    true,
		module + "core/settings": true,
		module + "platform":      true, // the interfaces core/settings takes
	}
	out, err := exec.Command("go", "list", "-deps", ".").Output()
	if err != nil {
		t.Fatal(err)
	}
	for _, dep := range strings.Fields(string(out)) {
		if !allowed[dep] && (strings.HasPrefix(dep, module+"core") || strings.HasPrefix(dep, module+"platform")) {
			t.Errorf("imports %s", dep)
		}
	}
}
