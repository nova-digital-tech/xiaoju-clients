package component

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestDigitInput(t *testing.T) {
	value, wrong, busy := ui.NewSignal(""), ui.NewSignal(false), ui.NewSignal(false)
	sent := 0
	var d Digits
	tt := ui.NewTester(func() {
		d = DigitInput(value, 7, false, func() string { return "room" }, wrong.Get, busy.Get, func() { sent++ })
	}, 360, 200)
	defer tt.Close()
	box, ok := tt.Find("room")
	if !ok || box.H != digitHeight {
		t.Fatalf("the input: %v %v", box, ok)
	}
	cell := func(i int) ui.Point { return ui.Point{X: box.X + (float32(i)+0.5)*box.W/7, Y: box.Y + box.H/2} }
	is := func(want string) {
		t.Helper()
		tt.Frame()
		if got := value.Peek(); got != want {
			t.Fatalf("value %q, want %q", got, want)
		}
	}
	tt.ClickAt(cell(0))
	if !tt.Focused("room") {
		t.Fatal("a press on the cells does not focus the one input")
	}
	tt.Type("0a1 2")
	is("012") // digits only, the leading zero kept
	tt.Type("34567")
	is("0123456")
	tt.Type("9")
	is("0123456") // full
	tt.Key(0, ui.KeyBackspace)
	is("012345")
	tt.Type("6")
	tt.ClickAt(cell(2)) // selects the third digit
	tt.Type("8")
	is("0183456")
	tt.Type("7") // and goes on after it
	is("0187456")
	tt.SetClipboard("room 55-66 777 and more 9")
	tt.Key(ui.Cmd, ui.KeyV)
	is("5566777")
	tt.Key(0, ui.KeyEnter)
	if sent != 1 {
		t.Fatalf("Enter sent %d times", sent)
	}
	d.Set("12x")
	is("12")
	tt.Type("3")
	is("123")
	busy.Set(true)
	tt.Frame()
	tt.ClickAt(cell(0))
	tt.Type("4")
	is("123")
	if !tt.Focused("room") && sent != 1 {
		t.Fatal("busy")
	}
}
