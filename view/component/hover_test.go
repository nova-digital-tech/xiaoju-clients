package component

import (
	"image"
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nova-digital-tech/xiaoju-clients/core/settings"
	"github.com/nova-digital-tech/xiaoju-clients/view/skin"
	"github.com/nova-digital-tech/xiaoju-clients/view/theme"
)

// The mouse's feedback off the game pages (visual spec 3.6.1).

var away = ui.Point{X: 350, Y: 690} // where the test windows show nothing

func text(v string) func() string { return func() string { return v } }

// named is the middle of what assistive technology knows as label.
func named(t *testing.T, tt *ui.Tester, label string) ui.Point {
	t.Helper()
	a, ok := tt.AccessNamed(label)
	if !ok {
		t.Fatalf("no %q", label)
	}
	return centre(a.Bounds)
}

// equal says whether two pictures of the window are the same to the pixel.
func equal(a, b *image.RGBA) bool { return string(a.Pix) == string(b.Pix) }

// settle lets every fade end.
func settle(tt *ui.Tester) { tt.Advance(400 * time.Millisecond) }

func wantCursor(t *testing.T, tt *ui.Tester, what string, want s.CursorShape) {
	t.Helper()
	if got := tt.Cursor(); got != want {
		t.Errorf("%s: cursor %v, want %v", what, got, want)
	}
}

// A row shows the hand at once, takes its ink in 120 ms and loses it in 150,
// darkens while pressed, and its arrow goes 2 to the right and back.
func TestRowFeedback(t *testing.T) {
	calls := 0
	tt := start(t, func() {
		ListRow(Row{Label: text("一"), Arrow: true}, func() { calls++ })
		ListRow(Row{Label: text("二"), Arrow: true}, func() {})
		ListRow(Row{Label: text("三")}, nil)
		ListRow(Row{Label: text("四")}, func() {}).Disabled(true)
		ListRow(Row{Label: text("五"), Danger: true}, func() {})
	})
	one, two := named(t, tt, "一"), named(t, tt, "二")
	top := one.Y - theme.RowHeight/2 + 3 // over the row's text
	label := find(t, tt, "一")
	rest := tt.Image()
	lit := theme.Ink.Alpha(theme.HoverRowPeak).Over(theme.Page)
	arrow := func(img *image.RGBA) int { // the leftmost ink of the first row's arrow
		for x := 330; x < 360; x++ {
			if c := img.RGBAAt(x, int(one.Y)); c.R < 80 {
				return x
			}
		}
		t.Fatal("no arrow")
		return 0
	}

	tt.MoveTo(one)
	wantCursor(t, tt, "on a row", s.CursorPointer)
	tt.Advance(20 * time.Millisecond)
	if mid := tt.Image().RGBAAt(180, int(top)); mid == rest.RGBAAt(180, int(top)) || mid.G <= lit.G {
		t.Errorf("20 ms in, the ink is %v: between %v and %v", mid, rest.RGBAAt(180, int(top)), lit)
	}
	tt.Advance(theme.HoverIn - 20*time.Millisecond)
	over := tt.Image()
	wantColour(t, tt, "the middle of the row", 180, top, lit)
	wantColour(t, tt, "the end of the row", 1, top, theme.Page)
	wantColour(t, tt, "the row below", 180, two.Y, theme.Page)
	if got, want := arrow(over), arrow(rest)+theme.HoverArrowShift; got != want {
		t.Errorf("the arrow is at %d, want %d", got, want)
	}
	if got := find(t, tt, "一"); got != label {
		t.Errorf("the label is at %v, was at %v", got, label)
	}

	tt.Press(one, 0)
	tt.Advance(theme.HoverPress)
	wantColour(t, tt, "pressed", 1, top, theme.Ink.Alpha(theme.HoverRowPress).Over(theme.Page))
	tt.Release(one)
	if calls != 1 {
		t.Errorf("%d calls of the row, want 1", calls)
	}

	// Across the rows, only the one under the mouse is lit.
	tt.MoveTo(two)
	tt.Advance(theme.HoverOut)
	wantColour(t, tt, "the row left", 180, top, theme.Page)
	wantColour(t, tt, "the row entered", 180, two.Y, lit)
	if arrow(tt.Image()) != arrow(rest) {
		t.Error("the arrow of the row left stays moved")
	}

	// A row that only shows something, and a disabled one, take nothing.
	for _, l := range []string{"三", "四"} {
		p := ui.Point{X: 180, Y: find(t, tt, l).Y + 10}
		tt.MoveTo(p)
		settle(tt)
		if tt.Cursor() == s.CursorPointer {
			t.Errorf("%s: the hand on a row that takes no press", l)
		}
		wantColour(t, tt, l, 180, p.Y, theme.Page)
	}

	five := named(t, tt, "五")
	tt.MoveTo(five)
	tt.Press(five, 0)
	settle(tt)
	red := theme.HoverDanger.Alpha(theme.HoverRowPress).Over(theme.Page)
	wantColour(t, tt, "a pressed row of danger", 1, five.Y-theme.RowHeight/2+3, red)
	tt.MoveTo(away) // dragged off, then let go
	tt.Release(away)
	settle(tt)
	if !equal(tt.Image(), rest) {
		t.Error("something stays after the mouse left")
	}
}

// A finger leaves no hover, a window that is not the active one shows none,
// and with less motion nothing fades or moves.
func TestFeedbackByDevice(t *testing.T) {
	tt := start(t, func() {
		ListRow(Row{Label: text("一"), Arrow: true}, func() {})
		Key(func() {}).Label("头像").Style(s.Margin(theme.Space20), s.AlignSelf(s.Start)).Children(func() {
			AvatarFace(func() { Avatar(48, func() *string { return nil }) })
		})
	})
	one, face := named(t, tt, "一"), named(t, tt, "头像")
	rest := tt.Image()
	lit := theme.Ink.Alpha(theme.HoverRowPeak).Over(theme.Page)

	tt.FingerDown(one)
	tt.Advance(50 * time.Millisecond)
	tt.FingerUp(one)
	settle(tt)
	if !equal(tt.Image(), rest) {
		t.Error("a tap leaves a hover")
	}
	tt.MoveTo(one)
	settle(tt)
	tt.FingerDown(face)
	tt.FingerUp(face)
	settle(tt)
	if !equal(tt.Image(), rest) {
		t.Error("the mouse's hover stays after a finger touched elsewhere")
	}

	tt.MoveTo(one)
	settle(tt)
	tt.SetWindowActive(false)
	settle(tt)
	if !equal(tt.Image(), rest) {
		t.Error("the hover stays in a window that is not the active one")
	}
	tt.SetWindowActive(true)
	settle(tt)
	wantColour(t, tt, "back in the active window", 180, one.Y, lit)
	tt.MoveTo(away)
	settle(tt)

	// The avatar: a warm light outside its edge, and smaller while pressed.
	out := ui.Point{X: face.X + 24 + 4, Y: face.Y}
	tt.MoveTo(face)
	settle(tt)
	if c := tt.Image().RGBAAt(int(out.X), int(out.Y)); c.R <= c.B+20 || c == rest.RGBAAt(int(out.X), int(out.Y)) {
		t.Errorf("no warm light around the avatar: %v", c)
	}
	lit0 := tt.Image()
	tt.Press(face, 0)
	settle(tt)
	if equal(tt.Image(), lit0) {
		t.Error("pressed, the avatar is no smaller")
	}
	tt.Release(face)
	tt.MoveTo(away)
	settle(tt)

	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	tt.MoveTo(one)
	tt.Frame()
	wantColour(t, tt, "less motion: lit at once", 180, one.Y, lit)
	ink := func(img *image.RGBA) (n int) { // the arrow's ink, where it stands at rest
		for x := 330; x < 360; x++ {
			if rest.RGBAAt(x, int(one.Y)).R < 80 && img.RGBAAt(x, int(one.Y)).R < 80 {
				n++
			}
		}
		return n
	}
	if ink(tt.Image()) != ink(rest) || ink(rest) == 0 {
		t.Error("less motion: the arrow moved")
	}
	tt.MoveTo(face)
	tt.Frame()
	wantColour(t, tt, "less motion: unlit at once", 180, one.Y, theme.Page)
	lit0 = tt.Image()
	tt.Press(face, 0)
	tt.Frame()
	if !equal(tt.Image(), lit0) {
		t.Error("less motion: pressed, the avatar is smaller")
	}
	tt.Release(face)
}

// Under a dialog nothing of the page answers the mouse; the dialog's own keys
// do, and so do those of a dialog over a sheet.
func TestFeedbackUnderDialogs(t *testing.T) {
	sheet, asking := ui.NewSignal(false), ui.NewSignal(false)
	tt := start(t, func() {
		ListRow(Row{Label: text("一"), Arrow: true}, func() { sheet.Set(true) })
		Sheet(sheet, text("面板"), func() {
			ListRow(Row{Label: text("删除"), Danger: true}, func() { asking.Set(true) })
		})
		ConfirmDialog(asking, Confirm{Title: text("确定吗"), Cancel: text("取消"), Confirm: text("确定")})
	})
	one := named(t, tt, "一")
	tt.MoveTo(one)
	settle(tt)
	tt.ClickAt(one)
	tt.Advance(time.Second)
	under := tt.Image()
	tt.MoveTo(ui.Point{X: one.X + 3, Y: one.Y})
	settle(tt)
	wantCursor(t, tt, "on the page under a sheet", s.CursorDefault)
	if !equal(tt.Image(), under) {
		t.Error("the page under a sheet answers the mouse")
	}
	closeKey := named(t, tt, "关闭")
	tt.MoveTo(closeKey)
	wantCursor(t, tt, "on the sheet's close key", s.CursorPointer)
	settle(tt)
	if equal(tt.Image(), under) {
		t.Error("the sheet's close key does not answer the mouse")
	}

	row := named(t, tt, "删除")
	tt.MoveTo(row)
	settle(tt)
	tt.ClickAt(row)
	tt.Advance(time.Second)
	under = tt.Image()
	tt.MoveTo(ui.Point{X: row.X + 3, Y: row.Y})
	settle(tt)
	wantCursor(t, tt, "on the sheet under a dialog", s.CursorDefault)
	if !equal(tt.Image(), under) {
		t.Error("the sheet under a dialog answers the mouse")
	}
	ok := named(t, tt, "确定")
	tt.MoveTo(ok)
	wantCursor(t, tt, "on the dialog's button", s.CursorPointer)
	settle(tt)
	wantColour(t, tt, "the dialog's button under the mouse", ok.X+40, ok.Y, theme.Lit(theme.Ink, theme.LitPrimary))
}

// Buttons, options, icons, cards and inputs each answer in their own way;
// what is disabled does not.
func TestFeedbackByKind(t *testing.T) {
	on, seg := ui.NewSignal(true), ui.NewSignal("a")
	bad := ui.NewSignal("")
	tt := start(t, func() {
		Header("页", func() {}, func() { HeaderAction("保存", func() {}).Label("保存") })
		ui.Column().Style(s.Padding(theme.Space20), s.Gap(theme.Space12)).Children(func() {
			PrimaryButton(Normal, "主", func() {})
			SecondaryButton(Normal, "次", func() {})
			PrimaryButton(Normal, "停", func() {}).Disabled(true)
			Switch(text("开关"), on.Get, text("开"), text("关"), on.Set)
			Segmented(text("分段"), seg, []string{"a", "b"}, func(v string) string { return "选" + v })
			TextInput(ui.NewSignal(""), "输入", nil, nil).Label("输入")
			TextInput(ui.NewSignal(""), "错", bad.Get, nil).Label("错")
			TextInput(ui.NewSignal(""), "禁", nil, nil).Label("禁").Disabled(true)
			ChoiceCard(Choice{Picture: func() { ui.Box().Style(s.Size(s.Px(120), s.Px(65))) }, Title: text("卡"), Text: text("说明"), Note: text("使用"), Selected: func() bool { return false }}, func() {})
		})
	})
	rest := tt.Image()
	over := func(label string) (ui.Point, ui.Rect) {
		t.Helper()
		a, ok := tt.AccessNamed(label)
		if !ok {
			t.Fatalf("no %q", label)
		}
		tt.MoveTo(centre(a.Bounds))
		settle(tt)
		return centre(a.Bounds), a.Bounds
	}
	p, r := over("主")
	wantCursor(t, tt, "a button", s.CursorPointer)
	wantColour(t, tt, "the main button", r.X+20, p.Y, theme.Lit(theme.Ink, theme.LitPrimary))
	tt.Press(p, 0)
	settle(tt)
	wantColour(t, tt, "the main button pressed", r.X+20, p.Y+2, theme.Lit(theme.Ink, theme.LitPrimary*theme.LitPressed))
	tt.Release(p)
	p, r = over("次")
	wantColour(t, tt, "the other button", r.X+20, p.Y, theme.Lit(theme.Paper, theme.LitSecondary))
	p, r = over("停")
	wantCursor(t, tt, "a disabled button", s.CursorDefault)
	wantColour(t, tt, "a disabled button", r.X+20, p.Y, theme.BtnDisabled)

	p, r = over("开")
	wantColour(t, tt, "the option chosen", r.X+10, p.Y, theme.HoverOptionWashOnInk.Over(theme.Ink))
	p, r = over("关")
	wantColour(t, tt, "another option", r.X+10, p.Y, theme.HoverOptionWash.Over(theme.SurfaceSoft))
	wantCursor(t, tt, "an option", s.CursorPointer)

	p, _ = over("返回")
	wantColour(t, tt, "the round base of the back key", p.X-12, p.Y, theme.HoverIconWash.Over(theme.Page))
	wantColour(t, tt, "outside the round base", p.X-24, p.Y, theme.Page)
	p, r = over("保存")
	wantColour(t, tt, "the wash of the header's action", r.X+r.W-14, p.Y-10, theme.HoverOptionWash.Over(theme.Page))

	p, r = over("输入")
	wantCursor(t, tt, "an input", s.CursorText)
	wantColour(t, tt, "an input's edge", p.X, r.Y+0.5, theme.HoverEdge)
	tt.ClickAt(p)
	settle(tt)
	wantColour(t, tt, "the edge of the input with the focus", p.X, r.Y+0.5, theme.Ink)
	bad.Set("不对")
	p, r = over("错")
	wantColour(t, tt, "the edge of an input that is wrong", p.X, r.Y+0.5, theme.Danger)
	p, r = over("禁")
	wantColour(t, tt, "the edge of a disabled input", p.X, r.Y+0.5, theme.Line)

	p, r = over("卡")
	wantCursor(t, tt, "a card", s.CursorPointer)
	wantColour(t, tt, "a card's edge", p.X, r.Y+0.5, theme.HoverEdge)
	if got, want := tt.Image().RGBAAt(int(p.X+60), int(p.Y)), rest.RGBAAt(int(p.X+60), int(p.Y)); got == want {
		t.Error("no wash on the card")
	}
	if title := find(t, tt, "卡"); tt.Image().RGBAAt(int(title.X)+2, int(r.Y)+5) != tt.Image().RGBAAt(int(p.X+60), int(p.Y)) {
		t.Error("the card moved under the mouse")
	}
}

// On a game's panels everything that takes a press answers the mouse (visual
// spec 3.6.2): the hand, and a look that differs; a key that ends or destroys
// is in the skin's red, lighter under the mouse and darker while pressed,
// whatever the skin; a disabled one answers nothing.
func TestGamePanelsAnswer(t *testing.T) {
	for _, id := range []string{settings.SkinPavilion, settings.SkinChunxiao} {
		look := func() skin.Overlay { return skin.Of(id).Overlay }
		keys := skin.Of(id).Keys
		tt := start(t, func() {
			ui.Column().Style(s.Padding(theme.Space20), s.Gap(theme.Space12)).Children(func() {
				SkinButton(look, Primary, Normal, text("主"), func() {})
				SkinButton(look, Secondary, Normal, text("次"), func() {})
				SkinButton(look, Danger, Normal, text("险"), func() {})
				SkinButton(look, Danger, Normal, text("禁"), func() {}).Disabled(true)
				Switch(text("开关"), func() bool { return true }, text("开"), text("关"), func(bool) {})
				ListRow(Row{Label: text("行"), Arrow: true}, func() {})
			})
		})
		settle(tt)
		rest := tt.Image()
		for _, l := range []string{"主", "次", "险", "关", "行"} {
			tt.MoveTo(named(t, tt, l))
			settle(tt)
			wantCursor(t, tt, id+" "+l, s.CursorPointer)
			if equal(tt.Image(), rest) {
				t.Errorf("%s: %s does not answer the mouse on a game's panel", id, l)
			}
		}
		risk := named(t, tt, "险")
		at := func() color.RGBA { return tt.Image().RGBAAt(int(risk.X)-40, int(risk.Y)) }
		same := func(what string, want s.Color) {
			t.Helper()
			if got := at(); got.R != want.R || got.G != want.G || got.B != want.B {
				t.Errorf("%s: the key that ends is %v %s, want %v", id, got, what, want)
			}
		}
		tt.MoveTo(away)
		settle(tt)
		same("at rest", keys.Risk)
		tt.MoveTo(risk)
		settle(tt)
		same("under the mouse", keys.RiskHover)
		tt.Press(risk, 0)
		settle(tt)
		same("pressed", keys.RiskPressed)
		tt.Release(away)
		tt.MoveTo(away)
		settle(tt)
		rest = tt.Image()
		tt.MoveTo(named(t, tt, "禁"))
		settle(tt)
		if tt.Cursor() == s.CursorPointer || !equal(tt.Image(), rest) {
			t.Errorf("%s: a disabled key answers the mouse", id)
		}
	}

	// A sheet and a dialog over a game.
	look := func() skin.Overlay { return skin.Of("").Overlay }
	open := ui.NewSignal(true)
	sheet := start(t, func() {
		FixedSheet(open, look, text("面板"), func() { ui.Box().Style(s.Height(80)) })
	})
	sheet.Advance(time.Second)
	rest := sheet.Image()
	sheet.MoveTo(named(t, sheet, "关闭"))
	settle(sheet)
	if sheet.Cursor() != s.CursorPointer || equal(sheet.Image(), rest) {
		t.Error("the close key of a game's sheet does not answer the mouse")
	}
	dialog := start(t, func() {
		ConfirmDialog(open, Confirm{Title: text("确定吗"), Cancel: text("取消"), Confirm: text("确定"), Look: look})
	})
	dialog.Advance(time.Second)
	rest = dialog.Image()
	for _, l := range []string{"取消", "确定"} {
		dialog.MoveTo(named(t, dialog, l))
		settle(dialog)
		if dialog.Cursor() != s.CursorPointer || equal(dialog.Image(), rest) {
			t.Errorf("%s of a game's dialog does not answer the mouse", l)
		}
	}
}

// Nothing is drawn while the mouse rests, on a key or off it, and a fade ends.
func TestFeedbackRests(t *testing.T) {
	tt := start(t, func() {
		for _, l := range []string{"一", "二", "三"} {
			ListRow(Row{Label: text(l), Arrow: true}, func() {})
		}
	})
	one := named(t, tt, "一")
	settle(tt)
	idle := tt.Stats()
	tt.Advance(time.Second)
	if got := tt.Stats(); got.Painted != idle.Painted || got.Restyled != idle.Restyled {
		t.Errorf("at rest: %+v, then %+v", idle, got)
	}
	tt.MoveTo(one)
	settle(tt)
	idle = tt.Stats()
	tt.Advance(time.Second)
	if got := tt.Stats(); got.Painted != idle.Painted || got.Restyled != idle.Restyled {
		t.Errorf("resting on a row: %+v, then %+v", idle, got)
	}
	if n := tt.Timers(); n != 0 {
		t.Errorf("%d timers left running", n)
	}
}

// BenchmarkHover is the mouse going down a list, a row a step, each fading in
// and the one left fading out.
func BenchmarkHover(b *testing.B) {
	for _, name := range []string{"feedback"} {
		b.Run(name, func(b *testing.B) {
			tt := ui.NewTester(func() {
				ui.Column().Style(s.Size(s.Fill, s.Fill), s.Background(theme.Page)).Children(func() {
					for range 12 {
						ListRow(Row{Label: text("行"), Value: text("值"), Arrow: true}, func() {})
					}
				})
			}, 360, 700)
			defer tt.Close()
			tt.Frame()
			b.ReportAllocs()
			b.ResetTimer()
			for i := range b.N {
				tt.MoveTo(ui.Point{X: 180, Y: float32(i%12)*theme.RowHeight + 20})
				tt.Advance(theme.HoverOut)
			}
		})
	}
}

// inkBox is the box around what is in the ink colour (text, an icon) in r of
// img. Softer text is left out: the ink a press lays under it would take its
// edges over the line, more or fewer of them by the font.
func inkBox(img *image.RGBA, r image.Rectangle) image.Rectangle {
	box := image.Rectangle{}
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if img.RGBAAt(x, y).R < 60 {
				box = box.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return box
}

// A pressed row says so by its ink alone: its text, its icon, its note and its
// line stay where they are, with less motion asked for or not.
func TestRowHoldsStill(t *testing.T) {
	for _, still := range []bool{false, true} {
		tt := start(t, func() {
			ListRow(Row{Icon: nextIcon, Label: text("一"), Value: text("值"), Arrow: true}, func() {})
		})
		tt.SetPreferences(ui.Preferences{ReduceMotion: still})
		tt.Frame()
		label := find(t, tt, "一")
		one := ui.Point{X: 180, Y: label.Y + label.H/2}
		row := image.Rect(0, int(one.Y)-theme.RowHeight/2, 360, int(one.Y)+theme.RowHeight/2)
		tt.MoveTo(one)
		settle(tt)
		over := tt.Image()
		tt.Press(one, 0)
		settle(tt)
		down := tt.Image()
		// The icon and the label at the left, the note and the arrow at the right.
		for _, part := range []image.Rectangle{image.Rect(0, row.Min.Y, 120, row.Max.Y-3), image.Rect(240, row.Min.Y, 360, row.Max.Y-3)} {
			was, is := inkBox(over, part), inkBox(down, part)
			if was.Empty() || was != is {
				t.Errorf("less motion %v: pressed, what the row shows is at %v, was at %v", still, is, was)
			}
		}
		if got, want := down.RGBAAt(1, row.Min.Y+3), theme.Ink.Alpha(theme.HoverRowPress).Over(theme.Page); max(got.R, want.R)-min(got.R, want.R) > 2 { // at its end, where the mouse's ink is none
			t.Errorf("less motion %v: pressed, the row's ground is %v, want about %v", still, got, want)
		}
		line := func(img *image.RGBA) (y int) { // the row's line, the last of it that is not the page
			for y = row.Max.Y + 2; y > row.Min.Y && img.RGBAAt(4, y) == img.RGBAAt(4, row.Max.Y+2); y-- {
			}
			return y
		}
		if line(down) != line(over) {
			t.Errorf("less motion %v: the row's line went from %d to %d", still, line(over), line(down))
		}
		tt.Release(one)
		tt.MoveTo(away)
		settle(tt)
	}
}

// A button and a card sink while pressed, and stay with less motion asked for.
func TestSinkByMotion(t *testing.T) {
	for _, still := range []bool{false, true} {
		tt := start(t, func() {
			ui.Column().Style(s.Padding(theme.Space20), s.Gap(theme.Space12)).Children(func() {
				PrimaryButton(Normal, "主", func() {})
				SecondaryButton(Normal, "次", func() {})
				ChoiceCard(Choice{Picture: func() { ui.Box().Style(s.Size(s.Px(120), s.Px(65))) }, Title: text("卡"), Text: text("说明"), Note: text("使用"), Selected: func() bool { return false }}, func() {})
				Header("页", func() {}, nil)
			})
		})
		tt.SetPreferences(ui.Preferences{ReduceMotion: still})
		tt.Frame()
		for _, l := range []string{"主", "次"} {
			a, _ := tt.AccessNamed(l)
			p := centre(a.Bounds)
			tt.MoveTo(p)
			tt.Press(p, 0)
			settle(tt)
			left := tt.Image().RGBAAt(int(a.Bounds.X)+20, int(a.Bounds.Y)) == tt.Image().RGBAAt(2, 2) // its top is the page's
			if left == still {
				t.Errorf("less motion %v: %s pressed, sunk %v", still, l, left)
			}
			tt.Release(p)
		}
		// What a card and the back key show, by where their ink is.
		for _, l := range []string{"卡", "返回"} {
			p := named(t, tt, l)
			tt.MoveTo(p)
			settle(tt)
			box := image.Rect(int(p.X)-20, int(p.Y)-30, int(p.X)+20, int(p.Y)+30)
			was := inkBox(tt.Image(), box)
			tt.Press(p, 0)
			settle(tt)
			if is := inkBox(tt.Image(), box); (is == was) != still || was.Empty() || is.Empty() {
				t.Errorf("less motion %v: what %s shows went from %v to %v", still, l, was, is)
			}
			tt.Release(p)
		}
	}
}

// The gold edge of an input under the mouse goes with the window's being the
// active one, and comes back with it; the focus and a mistake keep their own.
func TestInputEdgeByWindow(t *testing.T) {
	bad := ui.NewSignal("")
	tt := start(t, func() {
		ui.Column().Style(s.Padding(theme.Space20), s.Gap(theme.Space12)).Children(func() {
			TextInput(ui.NewSignal(""), "输入", nil, nil).Label("输入")
			TextInput(ui.NewSignal(""), "错", bad.Get, nil).Label("错")
			TextInput(ui.NewSignal(""), "禁", nil, nil).Label("禁").Disabled(true)
		})
	})
	edge := func(what, label string, want s.Color) {
		t.Helper()
		a, _ := tt.AccessNamed(label)
		wantColour(t, tt, what, a.Bounds.X+a.Bounds.W/2, a.Bounds.Y+0.5, want)
	}
	in := named(t, tt, "输入")
	text0 := find(t, tt, "输入")
	tt.MoveTo(in)
	settle(tt)
	edge("under the mouse", "输入", theme.HoverEdge)
	wantCursor(t, tt, "an input", s.CursorText)
	if got := find(t, tt, "输入"); got != text0 {
		t.Errorf("under the mouse the input's text is at %v, was at %v", got, text0)
	}
	tt.SetWindowActive(false)
	settle(tt)
	edge("the window not active", "输入", theme.Line)
	tt.SetWindowActive(true)
	settle(tt)
	edge("the window active again", "输入", theme.HoverEdge)
	tt.ClickAt(in)
	settle(tt)
	edge("with the focus", "输入", theme.Ink)
	bad.Set("不对")
	for _, on := range []bool{true, false} {
		tt.SetWindowActive(on)
		tt.MoveTo(named(t, tt, "错"))
		settle(tt)
		edge("wrong", "错", theme.Danger)
	}
	tt.SetWindowActive(true)
	tt.MoveTo(named(t, tt, "禁"))
	settle(tt)
	edge("disabled", "禁", theme.Line)
}
